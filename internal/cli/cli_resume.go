package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/live"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
	"github.com/lfeagan/claude-sitrep/internal/tui"
)

const resumeUsage = "usage: sitrep resume <id> [--print]\n       sitrep resume --crashed [--since <duration>] [--print] [-y]"

// cmdResume resumes an ended session in this terminal, from the folder its conversation was started in, or, with --crashed, opens a tab for
// every session that a crash ended (docs/RESUME.md).
func cmdResume(e Env, args []string) error {
	var words []string
	var print, crashed, yes, sinceSet bool
	since, sinceText := 24*time.Hour, "24h"
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--print":
			print = true
		case a == "--crashed":
			crashed = true
		case a == "-y":
			yes = true
		case a == "--since":
			if i+1 >= len(args) {
				return usageError(resumeUsage)
			}
			i++
			d, err := parseSince(args[i])
			if err != nil {
				return usageError(resumeUsage)
			}
			since, sinceText, sinceSet = d, args[i], true
		case strings.HasPrefix(a, "-"):
			return usageError(resumeUsage)
		default:
			words = append(words, a)
		}
	}
	if crashed {
		if len(words) != 0 {
			return usageError(resumeUsage)
		}
		return resumeCrashed(e, since, sinceText, print, yes)
	}
	if len(words) != 1 || yes || sinceSet {
		return usageError(resumeUsage)
	}
	if !print && (e.Interactive == nil || !e.Interactive()) {
		return errors.New("a resume takes over a terminal, and this is none; run 'sitrep resume --print' and paste the command into one")
	}
	running := func(id state.ID) error {
		if e.lazyRegistry()().Has(string(id)) { // a second process would write the same transcript
			return fmt.Errorf("%s is running; it cannot be resumed twice", e.label(id))
		}
		return nil
	}
	id, dir, err := e.conversation(words[0], e.resumeFollow(), "resume", "resumed", running)
	if err != nil {
		return err
	}
	if print {
		fmt.Fprintln(e.Stdout, resumePrintLine(dir, id))
		return nil
	}
	if e.FindClaude != nil && e.FindClaude() != nil {
		return errors.New("claude is not on the PATH of this terminal")
	}
	fmt.Fprintf(e.Stderr, "sitrep: resuming %s in %s\n", e.label(id), dir)
	if e.ExecClaude == nil {
		return errors.New("cannot start claude from here")
	}
	return e.ExecClaude(dir, []string{"--resume", string(id)})
}

// resumeFollow follows only Claude Code's own link: an adopt link leads to the conversation that a /clear started, which is not this one.
func (e Env) resumeFollow() func(id string) (string, bool) {
	return func(id string) (string, bool) { return live.ContinuedIn(e.configDir(), id) }
}

func resumePrintLine(dir string, id state.ID) string {
	return fmt.Sprintf("cd %s && claude --resume %s", shellQuote(dir), id)
}

// parseSince reads a duration such as 24h, 90m or 4d.
func parseSince(s string) (time.Duration, error) {
	n, days := strings.CutSuffix(s, "d")
	if days {
		n += "h"
	}
	d, err := time.ParseDuration(n)
	switch {
	case err != nil:
	case d <= 0:
		err = errors.New("not positive")
	case days && d > maxSince/24, !days && d > maxSince:
		err = errors.New("too long")
	case days:
		d *= 24
	}
	return d, err
}

// maxSince is ten years, which no session reaches, and far from the overflow of a Duration.
const maxSince = 10 * 365 * 24 * time.Hour

// crash is a Crashed Session that can be resumed, or why it cannot.
type crash struct {
	id      state.ID
	dir     string
	changed int64
	why     string
}

// crashedSessions are the sessions that a crash ended within since, oldest first: those that live.Crashed and live.Resumable pick, as the
// listing's count does. A session that a resume moved on is left out, as its successor is listed when it crashed too.
func (e Env) crashedSessions(since time.Duration) []crash {
	st := e.store()
	set := e.lazyRegistry()()
	var boot time.Time
	if e.BootTime != nil {
		if b, ok := e.BootTime(); ok {
			boot = b
		}
	}
	now := e.Clock.Now().Unix()
	var out []crash
	for _, id := range st.Sessions() {
		changed, ok := live.Changed(st, string(id))
		if !ok || now-changed >= int64(since/time.Second) || !live.Crashed(set, string(id), live.Word(st, string(id)), changed, now, boot) || !live.Resumable(e.configDir(), string(id)) {
			continue
		}
		c := crash{id: id, changed: changed}
		if _, dir, err := e.conversation(string(id), func(string) (string, bool) { return "", false }, "resume", "resumed", nil); err != nil {
			c.why = err.Error()
		} else {
			c.dir = dir
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].changed != out[j].changed {
			return out[i].changed < out[j].changed
		}
		return out[i].id < out[j].id
	})
	return out
}

// resumeCrashed lists the Crashed Sessions, asks, and opens a tab for each beside this terminal's own.
func resumeCrashed(e Env, since time.Duration, sinceText string, print, yes bool) error {
	list := e.crashedSessions(since)
	var ready []crash
	for _, c := range list {
		if c.why == "" {
			ready = append(ready, c)
		}
	}
	if len(list) == 0 {
		w := e.Stdout
		if print { // standard output holds only lines to run
			w = e.Stderr
		}
		fmt.Fprintf(w, "No session stopped without ending in the last %s.\n", sinceText)
		return nil
	}
	now := e.Clock.Now().Unix()
	if print {
		for _, c := range ready {
			fmt.Fprintln(e.Stdout, resumePrintLine(c.dir, c.id))
		}
		for _, c := range list {
			if c.why != "" {
				fmt.Fprintf(e.Stderr, "sitrep: %s\n", c.why)
			}
		}
		return nil
	}
	fmt.Fprintf(e.Stdout, "Stopped without ending:\n")
	for _, c := range list {
		if c.why != "" {
			fmt.Fprintf(e.Stdout, "  %s  cannot be resumed: %s\n", e.label(c.id), c.why)
			continue
		}
		fmt.Fprintf(e.Stdout, "  %s  %s  stopped %s ago\n", e.label(c.id), textsafe.Clean(c.dir, 200), live.Age(now-c.changed))
	}
	if len(ready) == 0 {
		return nil
	}
	if e.OpenTab == nil || e.ResumeLine == nil {
		return errors.New("tabs cannot be opened from here; run 'sitrep resume --crashed --print' and paste each line into a terminal")
	}
	if !yes {
		var tty *bufio.Reader
		if e.TTY != nil {
			if r, err := e.TTY(); err == nil {
				defer r.Close()
				tty = bufio.NewReader(r)
			}
		}
		if tty == nil {
			return errors.New("there is no terminal to ask in; use -y, or --print")
		}
		fmt.Fprintf(e.Stderr, "Open %d tab(s) to resume them? [y/N] ", len(ready))
		line, err := tty.ReadString('\n')
		if err != nil || !isYes(line) {
			return nil
		}
	}
	pid := os.Getpid()
	if e.PID != nil {
		pid = e.PID()
	}
	for i, c := range ready {
		err := e.OpenTab(context.Background(), pid, e.ResumeLine(string(c.id)))
		switch {
		case err == nil:
			fmt.Fprintf(e.Stdout, "opened %s\n", e.label(c.id))
		case tui.TabMayHaveOpened(err):
			fmt.Fprintf(e.Stdout, "%s may have opened in a tab; look before you run: %s\n", e.label(c.id), resumePrintLine(c.dir, c.id))
		case tui.TabHalfOpened(err):
			fmt.Fprintf(e.Stdout, "a tab opened for %s, but the command could not be typed into it; run there: %s\n", e.label(c.id), resumePrintLine(c.dir, c.id))
		case errors.Is(err, tui.ErrNoPlace) && i == 0:
			return errors.New("no tmux pane, cmux tab or iTerm2 tab shows this terminal; run 'sitrep resume --crashed --print' and paste each line into a terminal")
		default: // the terminal's own words may be in another language (AGENTS.md: a command's answers stay English)
			fmt.Fprintf(e.Stdout, "not opened %s; run in a terminal: %s\n", e.label(c.id), resumePrintLine(c.dir, c.id))
		}
	}
	return nil
}
