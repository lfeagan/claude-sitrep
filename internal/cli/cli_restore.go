package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"

	"github.com/lfeagan/claude-sitrep/internal/backup"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// maxPlanLines is how many items the plan lists before it says how many more there are, when nobody is going to be asked about them.
const maxPlanLines = 50

// cmdRestore puts the contents of an archive made by sitrep backup back: the items that the queues lack, added at their ends, and the names
// of sessions that have none. The archive is untrusted, so the plan shows the text of every item before it asks.
func cmdRestore(e Env, args []string) error {
	const usage = "usage: sitrep restore <archive | -> [--dry-run] [-y]"
	var path string
	dry, yes := false, false
	for _, a := range args {
		switch {
		case a == "--dry-run":
			dry = true
		case a == "-y" || a == "--yes":
			yes = true
		case path == "" && (a == "-" || !strings.HasPrefix(a, "-")):
			path = a
		default:
			return usageError(usage)
		}
	}
	if path == "" || dry && yes {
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
	st := e.store()
	plan, err := backup.MakePlan(st, a)
	if err != nil {
		return err
	}
	// the plan lists every item when it is for someone to read before saying yes, and for --dry-run: a question is only worth answering about
	// what was shown. -y is for a program that has chosen not to look, and its log gets the first lines and the count.
	printPlan(e, st, plan, !yes)
	if dry {
		return nil
	}
	if plan.Adds() == 0 && plan.Names() == 0 {
		if len(plan.Queues) == 0 && len(plan.Aliases) == 0 {
			fmt.Fprintln(e.Stdout, "the archive holds no queues or names to restore")
		} else {
			fmt.Fprintln(e.Stdout, "nothing to restore: everything in the archive is here already")
		}
		return nil
	}
	if !yes {
		var tty *bufio.Reader
		if e.TTY != nil {
			if t, err := e.TTY(); err == nil {
				defer t.Close()
				tty = bufio.NewReader(t)
			}
		}
		if tty == nil {
			return errors.New("nothing was changed: there is no terminal to ask on, so use -y to say yes, or --dry-run to read the plan")
		}
		fmt.Fprintf(e.Stderr, "Add %s to %s and set %s? [y/N] ", countOf(plan.Adds(), "item"), countOf(plan.Changed(), "queue"), countOf(plan.Names(), "name"))
		line, err := tty.ReadString('\n')
		if err != nil {
			line = "n" // end of input before the end of the line is no answer
		}
		if answer := strings.ToLower(strings.TrimSpace(line)); answer != "y" && answer != "yes" {
			fmt.Fprintln(e.Stdout, "nothing was changed")
			return nil
		}
	}
	failed := 0
	for _, o := range backup.Apply(st, plan) {
		if o.Err != nil {
			failed++
			fmt.Fprintf(e.Stdout, "failed: %s: %s\n", o.What, textsafe.Strip(o.Err.Error()))
			continue
		}
		fmt.Fprintln(e.Stdout, o.What)
	}
	if failed > 0 {
		return fmt.Errorf("%s not done: run the restore again, which adds nothing twice", countOf(failed, "part"))
	}
	return nil
}

// printPlan says what a restore would do, with the text of every item it would add (to maxPlanLines, unless full).
func printPlan(e Env, st state.Store, p backup.Plan, full bool) {
	m := p.Manifest
	fmt.Fprintf(e.Stdout, "Archive made on %s at %s by sitrep %s\n", textsafe.Clean(m.Host, 64), textsafe.Clean(m.Time, 40), textsafe.Clean(m.Sitrep, 20))
	lines := 0
	for _, qp := range p.Queues {
		label := "Inbox"
		if qp.Dest != state.Inbox {
			label = "Queue " + queue.LabelFor(st, qp.Dest)
		}
		fmt.Fprintf(e.Stdout, "%s: add %s, %d there already\n", label, countOf(len(qp.Add), "item"), qp.Skipped)
		for i, ad := range qp.Add {
			if !full && lines >= maxPlanLines {
				fmt.Fprintf(e.Stdout, "  … and %d more (drop -y, or use --dry-run, to read them all)\n", len(qp.Add)-i)
				break
			}
			lines++
			if ad.From != "" {
				fmt.Fprintf(e.Stdout, "  + %s   (from %s)\n", ad.Text, ad.From)
			} else {
				fmt.Fprintf(e.Stdout, "  + %s\n", ad.Text)
			}
		}
	}
	for _, ap := range p.Aliases {
		if ap.Set {
			fmt.Fprintf(e.Stdout, "Name: set %s on %s\n", ap.Name, queue.Label(ap.ID))
		} else {
			fmt.Fprintf(e.Stdout, "Name: skip %s (%s)\n", queue.Label(ap.ID), ap.Why)
		}
	}
}
