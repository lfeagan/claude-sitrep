package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"

	"github.com/lfeagan/claude-sitrep/internal/backup"
	"github.com/lfeagan/claude-sitrep/internal/histlog"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
	"github.com/lfeagan/claude-sitrep/internal/version"
)

// maxPlanLines is how many items the plan lists before it says how many more there are, when nobody is going to be asked about them.
const maxPlanLines = 50

// cmdRestore puts the contents of an archive made by sitrep backup back: the items that the queues lack, added at their ends, and the names
// of sessions that have none. With --replace the queues, and the history log, become what the archive has, after the present state has been
// saved. The archive is untrusted, so the plan shows the text of every item before it asks.
func cmdRestore(e Env, args []string) error {
	const usage = "usage: sitrep restore <archive | -> [--dry-run] [-y] [--only <session>] [--with-conf] [--replace [--yes-replace]]  or  sitrep restore --summary <archive | ->"
	var path, only string
	dry, yes, replace, yesReplace, withConf, summary := false, false, false, false, false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--only":
			if i++; i >= len(args) || args[i] == "" || strings.HasPrefix(args[i], "-") {
				return usageError(usage)
			}
			only = args[i]
		case a == "--summary":
			summary = true
		case a == "--dry-run":
			dry = true
		case a == "-y" || a == "--yes":
			yes = true
		case a == "--replace":
			replace = true
		case a == "--yes-replace":
			yesReplace = true
		case a == "--with-conf":
			withConf = true
		case path == "" && (a == "-" || !strings.HasPrefix(a, "-")):
			path = a
		default:
			return usageError(usage)
		}
	}
	if path == "" || dry && (yes || yesReplace) || yesReplace && !replace || summary && (dry || yes || yesReplace || replace || withConf || only != "") {
		return usageError(usage)
	}
	var r io.Reader = e.Stdin
	if path != "-" {
		f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0) // a named pipe with no writer would block an open
		if err != nil {
			return fmt.Errorf("cannot open %s", textsafe.Strip(path))
		}
		defer f.Close()
		if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("%s is not a file", textsafe.Strip(path))
		}
		r = f
	}
	a, err := backup.Read(r)
	if err != nil {
		return err
	}
	if summary {
		printSummary(e, a)
		return nil
	}
	st := e.store()
	plan, err := backup.MakePlanWith(st, a, backup.Options{Replace: replace, WithConf: withConf, Only: only})
	if err != nil {
		return err
	}
	// which sessions run now: a restore that changes the queue of one competes with the hooks of that session
	set := e.registry().Read(context.Background())
	plan.MarkRunning(func(id state.ID) bool { return set.Has(string(id)) }, set.OK)
	// A replace asks even with -y, so that a script told to merge cannot be turned into one that clears queues; --yes-replace says that it
	// means it. The plan lists every item when it is for someone to read before saying yes, and for --dry-run: a question is only worth
	// answering about what was shown. For a program that has chosen not to look, its log gets the first lines and the count.
	skipAsk := !replace && yes || replace && yesReplace
	printPlan(e, st, plan, !skipAsk)
	if dry {
		return nil
	}
	if !plan.Any() {
		switch {
		case withConf && len(plan.Conf) == 0 && len(plan.Queues) == 0 && len(plan.Aliases) == 0 && plan.Log == nil:
			fmt.Fprintln(e.Stdout, "the archive holds no queues or names, and no theme or colours that differ from yours")
		case len(plan.Queues) == 0 && len(plan.Aliases) == 0 && plan.Log == nil:
			fmt.Fprintln(e.Stdout, "the archive holds no queues or names to restore")
		default:
			fmt.Fprintln(e.Stdout, "nothing to restore: everything in the archive is here already")
		}
		return nil
	}
	if !skipAsk {
		var tty *bufio.Reader
		if e.TTY != nil {
			if t, err := e.TTY(); err == nil {
				defer t.Close()
				tty = bufio.NewReader(t)
			}
		}
		if tty == nil {
			if replace {
				return errors.New("nothing was changed: a replace always asks, and there is no terminal to ask on (--yes-replace says that you mean it), or use --dry-run to read the plan")
			}
			return errors.New("nothing was changed: there is no terminal to ask on, so use -y to say yes, or --dry-run to read the plan")
		}
		fmt.Fprint(e.Stderr, question(plan))
		line, err := tty.ReadString('\n')
		if err != nil {
			line = "n" // end of input before the end of the line is no answer
		}
		if answer := strings.ToLower(strings.TrimSpace(line)); answer != "y" && answer != "yes" {
			fmt.Fprintln(e.Stdout, "nothing was changed")
			return nil
		}
	}
	failed, done := 0, 0
	for _, o := range backup.ApplyWith(st, plan, backup.ApplyOptions{Now: e.Clock.Now(), Host: e.host(), Version: version.Version}) {
		if o.Err != nil {
			failed++
			fmt.Fprintf(e.Stdout, "failed: %s: %s\n", o.What, textsafe.Strip(o.Err.Error()))
			continue
		}
		done++
		fmt.Fprintln(e.Stdout, o.What)
	}
	if done > 0 { // one entry for the whole restore, with counts and no item text
		e.log().Record(histlog.Entry{Op: histlog.Restore, ID: state.Inbox,
			Text: textsafe.Clean(fmt.Sprintf("%s: %d items in %d queues, %d lost, %d names", plan.Verb(), plan.Adds(), plan.Changed(), plan.Lost(), plan.Names()), 200)})
	}
	if failed > 0 {
		return fmt.Errorf("%s not done: run the restore again, which adds nothing twice", countOf(failed, "part"))
	}
	return nil
}

// question is what the terminal is asked: all of what the plan above it would do.
func question(p backup.Plan) string {
	var also []string
	if p.Names() > 0 {
		also = append(also, "set "+countOf(p.Names(), "name"))
	}
	if len(p.Conf) > 0 {
		also = append(also, "change "+countOf(len(p.Conf), "setting")+" in sitrep.conf")
	}
	if p.Options.Replace && p.Changed() == 0 { // only the log, the names or the settings change: no queue is replaced
		if p.Log != nil {
			also = append([]string{"replace the history log with the archive's " + plural(p.Log.Kept, "entry", "entries")}, also...)
		}
		return "No queue changes. " + capital(strings.Join(also, ", ")) + "? The present state is saved first. [y/N] "
	}
	if p.Options.Replace {
		if p.Log != nil {
			also = append(also, "replace the history log")
		}
		rest := ""
		if len(also) > 0 {
			rest = ", " + strings.Join(also, ", ")
		}
		running := ""
		if n := p.RunningQueues(); n > 0 {
			running = fmt.Sprintf(" %s of them belong to running sessions, and an item that one of those adds while this runs is lost.", countOf(n, "queue"))
		} else if !p.RegistryOK {
			running = " The list of running sessions could not be read, so any of them may be running, and an item that one adds while this runs is lost."
		}
		return fmt.Sprintf("REPLACE %s with %s from the archive, which loses %s%s?%s The present state is saved first, and what is added to a queue since this was shown is lost with it. [y/N] ",
			countOf(p.Changed(), "queue"), countOf(p.Adds(), "item"), countOf(p.Lost(), "item"), rest, running)
	}
	s := fmt.Sprintf("Add %s to %s", countOf(p.Adds(), "item"), countOf(p.Changed(), "queue"))
	if len(also) > 0 {
		s += ", " + strings.Join(also, ", ")
	}
	return s + "? [y/N] "
}

// printPlan says what a restore would do, with the text of every item it would add (to maxPlanLines, unless full).
func printPlan(e Env, st state.Store, p backup.Plan, full bool) {
	m := p.Manifest
	// what the archive says of itself is quoted: it is text that the archive chose
	fmt.Fprintf(e.Stdout, "The archive says it was made on %q at %q by sitrep %q\n", textsafe.Clean(m.Host, 40).String(), textsafe.Clean(m.Time, 30).String(), textsafe.Clean(m.Sitrep, 12).String())
	if p.Vanished > 0 {
		verb, their := "are", "their"
		if p.Vanished == 1 {
			verb, their = "is", "its"
		}
		fmt.Fprintf(e.Stdout, "%s of the archive %s not here, so %s items go to the inbox, with where each came from\n", countOf(p.Vanished, "session"), verb, their)
	}
	if p.Options.Replace {
		fmt.Fprintln(e.Stdout, "REPLACE: the queues below become exactly what the archive has. The state as it is now is saved first, in the backups folder of the state folder.")
	}
	lines := 0
	list := func(sign string, t textsafe.Text, from string) bool {
		if !full && lines >= maxPlanLines {
			return false
		}
		lines++
		if from != "" {
			fmt.Fprintf(e.Stdout, "  %s %s   (the archive says it was on %s)\n", sign, t, from)
		} else {
			fmt.Fprintf(e.Stdout, "  %s %s\n", sign, t)
		}
		return true
	}
	for _, qp := range p.Queues {
		label := "Inbox"
		if qp.Dest != state.Inbox {
			label = "Queue " + planLabel(st, qp.Dest)
			if qp.Running {
				label += " (running now)"
			}
		}
		if p.Options.Replace {
			if qp.Same {
				fmt.Fprintf(e.Stdout, "%s: is the archive's already\n", label)
				continue
			}
			fmt.Fprintf(e.Stdout, "%s: becomes %s, loses %s\n", label, countOf(len(qp.Add), "item"), countOf(len(qp.Lost), "item"))
			if qp.NoRoom > 0 {
				fmt.Fprintf(e.Stdout, "  WARNING: %s would not fit in the queue file, and would not be written\n", countOf(qp.NoRoom, "item"))
			}
		} else {
			fmt.Fprintf(e.Stdout, "%s: add %s, %d there already\n", label, countOf(len(qp.Add), "item"), qp.Skipped)
		}
		for i, ad := range qp.Add {
			if !list("+", ad.Text, ad.From) {
				fmt.Fprintf(e.Stdout, "  … and %d more (drop -y, or use --dry-run, to read them all)\n", len(qp.Add)-i)
				break
			}
		}
		for i, t := range qp.Lost {
			if !list("-", t, "") {
				fmt.Fprintf(e.Stdout, "  … and %d more that would be lost\n", len(qp.Lost)-i)
				break
			}
		}
	}
	var gone []string
	for _, ap := range p.Aliases {
		switch {
		case ap.Set:
			fmt.Fprintf(e.Stdout, "Name: set %s on %s\n", ap.Name, backup.Label8(ap.ID))
		case ap.Why == backup.WhyNotHere: // one line for all of them, as it is the same reason for each
			gone = append(gone, textsafe.Strip(ap.Name).String())
		default:
			fmt.Fprintf(e.Stdout, "Name: skip %s (%s)\n", backup.Label8(ap.ID), ap.Why)
		}
	}
	if len(gone) > 0 {
		list := strings.Join(gone, ", ")
		if len(gone) > 8 {
			list = strings.Join(gone[:8], ", ") + fmt.Sprintf(", and %d more", len(gone)-8)
		}
		fmt.Fprintf(e.Stdout, "Names: %s skipped (%s), as those sessions are not here\n", countOf(len(gone), "name"), list)
	}
	for _, c := range p.Conf {
		fmt.Fprintf(e.Stdout, "Setting: %s\n      was %s\n", textsafe.Strip(c.New), textsafe.Strip(emptyAs(c.Old, "(not set)")))
	}
	if p.Log != nil {
		fmt.Fprintf(e.Stdout, "History log: replaced with %s (%d lines were not valid, or repeats, and are left out); the entries made since the backup are replaced too, and the present log is in the saved state\n", plural(p.Log.Kept, "entry", "entries"), p.Log.Dropped)
	}
}

func emptyAs(s, instead string) string {
	if s == "" {
		return instead
	}
	return s
}

// planLabel is how the plan names a queue: the name of the session if it has one, or the first eight characters of its id (four are
// often the same for several sessions).
func planLabel(st state.Store, id state.ID) string {
	if a := st.Alias(id); a != "" {
		return a + " (" + backup.Label8(id) + ")"
	}
	return backup.Label8(id)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// printSummary says what an archive holds, after it has been read and checked, without a plan: the date and the host, the inbox, and each
// session by its id, name, folder and Objective, with the number of items it holds.
func printSummary(e Env, a *backup.Archive) {
	m := a.Manifest
	fmt.Fprintf(e.Stdout, "The archive is whole: its %d files match its manifest.\n", len(a.Files))
	fmt.Fprintf(e.Stdout, "It says it was made on %q at %q by sitrep %q.\n", textsafe.Clean(m.Host, 40).String(), textsafe.Clean(m.Time, 30).String(), textsafe.Clean(m.Sitrep, 12).String())
	if data, ok := a.Files["inbox.queue"]; ok {
		fmt.Fprintf(e.Stdout, "inbox: %s\n", countOf(backup.CountItems(data), "item"))
	}
	for _, id := range backup.SessionIDs(a) {
		fmt.Fprintf(e.Stdout, "%s: %s\n", backup.Describe(a, id), countOf(backup.CountItems(a.Files["sessions/"+string(id)+"/queue"]), "item"))
	}
	fmt.Fprintf(e.Stdout, "history log: %s\n", yesNo(a.Files["log/current.jsonl"] != nil || a.Files["log/previous.jsonl"] != nil))
	fmt.Fprintf(e.Stdout, "sitrep.conf: %s\n", yesNo(a.Files["sitrep.conf"] != nil))
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
