package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/snapshot"
	"github.com/lfeagan/claude-sitrep/internal/tui"
)

// envOn says whether a switch (the environment, then sitrep.conf) is on: set, and not 0, false or no.
func envOn(get func(string) string, name string) bool {
	switch strings.ToLower(get(name)) {
	case "", "0", "false", "no":
		return false
	}
	return true
}

// envOffWord is envOff for a setting that also takes the word off: SITREP_TUI_HINTS=off.
func envOffWord(get func(string) string, name string) bool {
	return strings.ToLower(get(name)) == "off" || envOff(get, name)
}

// envOff says whether a switch (the environment, then sitrep.conf) is explicitly off: 0, false or no.
func envOff(get func(string) string, name string) bool {
	switch strings.ToLower(get(name)) {
	case "0", "false", "no":
		return true
	}
	return false
}

// tuiEngine gives the dashboard its data and its fixed commands, in this process: a snapshot is built directly, and a command is run by
// the same code `sitrep` runs, with its own buffers and no terminal to ask questions on.
func (e Env) tuiEngine() tui.Engine {
	return tui.Engine{
		Snapshot: func(ctx context.Context) (snapshot.Snapshot, error) {
			return e.builder().Build(ctx, snapshot.Options{All: true, Cap: -1}), nil
		},
		Command: func(ctx context.Context, args ...string) (string, error) {
			type result struct {
				out string
				err error
			}
			done := make(chan result, 1)
			go func() {
				var out, errb bytes.Buffer
				c := e
				c.Stdout, c.Stderr, c.Stdin, c.TTY = &out, &errb, nil, nil
				if code := Run(args, c); code != 0 {
					line, _, _ := strings.Cut(errb.String(), "\n")
					if line = strings.TrimSpace(strings.TrimPrefix(line, "sitrep: ")); line == "" {
						line = fmt.Sprintf("failed with status %d", code)
					}
					done <- result{err: errors.New(line)}
					return
				}
				done <- result{out: out.String()}
			}()
			select {
			case r := <-done:
				return r.out, r.err
			case <-ctx.Done(): // the dashboard's own time limit: the call finishes on its own, unheard
				return "", fmt.Errorf("took longer than the dashboard waits")
			}
		},
	}
}

// flags makes a flag set that reports to standard error. An unknown flag or a bad value is exit status 2.
func (e Env) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("sitrep "+name, flag.ContinueOnError)
	fs.SetOutput(e.Stderr)
	return fs
}

func parseFlags(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitError(0) // the usage was printed: nothing more to do
		}
		return exitError(2)
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(fs.Output(), "%s: unexpected argument %q\n", fs.Name(), fs.Arg(0))
		return exitError(2)
	}
	return nil
}

// cmdDash is the live dashboard. Without a terminal it prints one frame, as `status` does, never a loop of escape codes.
func cmdDash(e Env, args []string) error {
	fs := e.flags("dash")
	demo := fs.Bool("demo", false, "show made-up sessions, read-only, so the dashboard can be tried before sitrep is installed")
	tab := fs.String("tab", "cards", "the tab to start on: cards, table or wall")
	interval := fs.Duration("interval", e.conf().TUIInterval(), "how often to refresh (or set SITREP_TUI_INTERVAL)")
	once := fs.Bool("once", false, "print one frame as plain text and exit")
	readOnly := fs.Bool("read-only", envOn(e.conf().Get, "SITREP_TUI_READONLY"), "turn off every key that changes state (or set SITREP_TUI_READONLY)")
	noBell := fs.Bool("no-bell", envOff(e.conf().Get, "SITREP_TUI_BELL"), "do not ring the bell when a session starts needing you (or set SITREP_TUI_BELL=0)")
	noHints := fs.Bool("no-hints", envOffWord(e.conf().Get, "SITREP_TUI_HINTS"), "leave the bottom row empty until something happens, where it names the keys (or set SITREP_TUI_HINTS=off)")
	mouse := fs.Bool("mouse", envOn(e.conf().Get, "SITREP_TUI_MOUSE"), "a click selects a row and a double click jumps to its terminal (or set SITREP_TUI_MOUSE); the terminal then selects text only with shift or option held")
	quitOnJump := fs.Bool("quit-on-jump", false, "leave the dashboard after a good jump, for a tmux popup")
	width := fs.Int("width", 100, "the frame width for --once")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	e.chooseLanguage()
	eng := e.tuiEngine()
	if *demo {
		eng, *readOnly = e.demoEngine(), true
	} else if err := e.store().Check(); err != nil {
		return err
	}
	if *once || !e.isTerminal() {
		return e.printFrame(eng, *tab, *width, false)
	}
	opts := tui.Options{Tab: *tab, Interval: *interval, ReadOnly: *readOnly, NoBell: *noBell, NoHints: *noHints, Mouse: *mouse, QuitOnJump: *quitOnJump}
	if !*demo { // the demo reads no file, so it has no colours to change
		opts.Colors = &tui.ColorsOptions{File: colorsFile{e.conf(), e.Clock.Now}, Notes: e.colorNotes()}
	}
	err := tui.Run(opts, eng)
	if err != nil {
		return err
	}
	return nil
}

// chooseLanguage sets the language of the words the program shows a person: SITREP_LANG (the environment, then sitrep.conf), else the
// locale. A hook never calls it, and the machine formats are always English.
func (e Env) chooseLanguage() {
	i18n.Use(i18n.Choose(func(name string) string {
		if name == "SITREP_LANG" {
			return e.conf().Get(name)
		}
		return e.Getenv(name)
	}))
}

// cmdStatus prints one frame of the dashboard as plain text.
func cmdStatus(e Env, args []string) error {
	if err := e.store().Check(); err != nil {
		return err
	}
	e.chooseLanguage()
	fs := e.flags("status")
	tab := fs.String("tab", "cards", "the tab: cards, table or wall")
	width := fs.Int("width", 100, "the frame width")
	all := fs.Bool("a", false, "include ended sessions")
	fs.BoolVar(all, "all", false, "include ended sessions")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	return e.printFrame(e.tuiEngine(), *tab, *width, *all)
}

func (e Env) printFrame(eng tui.Engine, tab string, width int, all bool) error {
	frame, err := tui.Frame(context.Background(), eng, tab, width, all)
	if err != nil {
		return err
	}
	fmt.Fprintln(e.Stdout, frame)
	return nil
}

// isTerminal says whether standard output is a terminal that can take cursor movement.
func (e Env) isTerminal() bool {
	if t := e.Getenv("TERM"); t == "" || t == "dumb" {
		return false
	}
	if e.TermSize == nil {
		return false
	}
	_, _, ok := e.TermSize()
	return ok
}
