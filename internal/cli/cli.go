// Package cli is the sitrep command line: it parses arguments, runs the commands and prints their answers.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/term"

	"github.com/lfeagan/claude-sitrep/internal/clock"
	"github.com/lfeagan/claude-sitrep/internal/histlog"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/live"
	"github.com/lfeagan/claude-sitrep/internal/notes"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/runner"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
	"github.com/lfeagan/claude-sitrep/internal/tui"
	"github.com/lfeagan/claude-sitrep/internal/version"
)

// Env is everything a command touches outside its arguments, so tests can replace it.
type Env struct {
	Home       string
	Getenv     func(string) string
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
	Clock      clock.Clock
	Runner     runner.Runner
	TTY        func() (io.ReadCloser, error)    // the controlling terminal, for questions; nil or an error means there is none
	Executable func() (string, error)           // the path of this program
	Spawn      func(args ...string) error       // starts this program again, detached; the hook uses it for the summarizer
	Alive      func(pid int) bool               // whether a process exists; nil means ask the system
	TermSize   func() (rows, cols int, ok bool) // the size of the terminal on standard output; nil or !ok means there is none
	Hostname   func() (string, error)           // the name of this machine, for the history log; nil means "host"
	// Interactive says whether standard input and output are a terminal; nil means they are not.
	Interactive func() bool
	// ExecClaude replaces this program with `claude <args>` run from dir, and returns only when it could not; nil means it cannot.
	ExecClaude func(dir string, args []string) error
	// FindClaude says whether claude can be run, before anything is written for it; nil does not look.
	FindClaude func() error
	// BootTime is when the system started, which tells a crashed session from one that is between turns; nil means unknown.
	BootTime func() (time.Time, bool)
	// OpenTab opens a tab beside the terminal of process pid and types line into its shell (tui.OpenTab); nil means it cannot.
	OpenTab func(ctx context.Context, pid int, line string) error
	// ResumeLine is the line that a new tab runs to resume a session (tui.ResumeLine).
	ResumeLine func(id string) string
	// PID is this process, beside whose terminal a tab opens; nil means os.Getpid.
	PID func() int

	located *state.Store // the state folder, as Run found it
}

// OSEnv is the real process environment.
func OSEnv() Env {
	home, _ := os.UserHomeDir()
	return Env{Home: home, Getenv: os.Getenv, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr, Clock: clock.Real{}, Runner: runner.Exec{}, TTY: openTTY, TermSize: termSize, Hostname: os.Hostname, Spawn: spawnSelf, Executable: os.Executable,
		Interactive: func() bool { return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) }, ExecClaude: execClaude,
		BootTime: bootTime, OpenTab: tui.OpenTab, ResumeLine: tui.ResumeLine,
		FindClaude: func() error { _, err := exec.LookPath("claude"); return err }}
}

// bootTime is when the system started. SITREP_BOOT_TIME (epoch seconds) stands in for it in the scenario tests, whose goldens must not
// depend on when the machine that runs them booted.
func bootTime() (time.Time, bool) {
	if v := os.Getenv("SITREP_BOOT_TIME"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		return time.Unix(n, 0), err == nil && n > 0
	}
	return live.BootTime()
}

func termSize() (int, int, bool) {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	return h, w, err == nil
}

func openTTY() (io.ReadCloser, error) { return os.Open("/dev/tty") }

func (e Env) configDir() string { return state.ConfigDir(e.Getenv, e.Home) }

// store is the state folder. Run has refused a bad SITREP_STATE_DIR before a command gets here, so the default below only serves a caller that
// does not go through Run.
func (e Env) store() state.Store {
	if e.located != nil {
		return *e.located
	}
	if s, err := state.Locate(e.Home, e.Getenv); err == nil {
		return s
	}
	return state.Open(e.Home)
}
func (e Env) queue() queue.Queue { return queue.Queue{Store: e.store(), Log: e.log()} }

// log is the history log of this host. It writes only when SITREP_LOG turns it on, but it can always be read and cleared.
func (e Env) log() histlog.Log {
	c := e.conf()
	l := histlog.Log{Dir: e.store().Dir, Host: e.host(), On: c.LogOn(), MaxMB: c.LogMaxMB(), Days: c.LogDays()}
	if e.Clock != nil {
		l.Now = e.Clock.Now
	}
	return l
}

// host is the name of this machine as the history log and the backups write it: letters, digits, underscore and hyphen.
func (e Env) host() string {
	if e.Hostname != nil {
		if h, err := e.Hostname(); err == nil {
			return histlog.Host(h)
		}
	}
	return "host"
}

func (e Env) notes() notes.Notes { return notes.Notes{Store: e.store()} }

// usageError is a wrong command line; its text is the usage line.
type usageError string

func (u usageError) Error() string { return string(u) }

// isYes says whether the answer to a question is yes: y or yes, in any case. Anything else, an empty line included, is no.
func isYes(line string) bool {
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true
	}
	return false
}

// exitError is a command that has already printed its own messages and only needs an exit status.
type exitError int

func (e exitError) Error() string { return "exit status " + strconv.Itoa(int(e)) }

// command runs with the arguments after its name.
type command func(e Env, args []string) error

var commands map[string]command

func init() {
	commands = map[string]command{
		"add": cmdAdd, "alias": cmdAlias, "edit": cmdEdit, "rm": cmdRm, "done": cmdDone, "top": cmdTop, "reorder": cmdReorder, "move": cmdMove, "adopt": cmdAdopt, "branch": cmdBranch, "resume": cmdResume, "report": cmdReport, "config": cmdConfig, "pin": cmdPin, "unpin": cmdUnpin, "ls": cmdLs, "snooze": cmdSnooze, "prune": cmdPrune, "log": cmdLog,
		"backup": cmdBackup, "restore": cmdRestore, "setup": cmdSetup, "migrate": cmdMigrate, "version": cmdVersion, "completion": cmdCompletion, "__complete": cmdComplete, "dash": cmdDash, "colors": cmdColors, "status": cmdStatus, "hook": cmdHook, "statusline": cmdStatusline, "hook-summarize": cmdHookSummarize, "update-check": cmdUpdateCheck, "help": cmdHelp, "-h": cmdHelp, "--help": cmdHelp,
	}
}

// Run runs one command line (without the program name) and returns the exit status.
func Run(args []string, e Env) int {
	if !filepath.IsAbs(e.Home) {
		return e.die(errors.New("cannot find your home folder"))
	}
	cmd := "ls"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
		if cmd == "" {
			cmd = "ls" // an empty word is no command, as in the shell's ${1:-ls}
		}
	}
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") && cmd != "help" && cmd != "-h" && cmd != "--help" {
		text, ok := help[cmd]
		if !ok {
			return e.die(fmt.Errorf("unknown command '%s'; run 'sitrep help'", textsafe.Clean(cmd, 200)))
		}
		fmt.Fprint(e.Stdout, text)
		return 0
	}
	run, ok := commands[cmd]
	if !ok {
		return e.die(fmt.Errorf("unknown command '%s'; run 'sitrep help'", textsafe.Clean(cmd, 200)))
	}
	st, err := state.Locate(e.Home, e.Getenv)
	switch {
	case err == nil:
		e.located = &st
	case usesState(cmd):
		return e.badStateDir(cmd, err)
	}
	if speaks[cmd] {
		e.speak()
	}
	if err := run(e, args); err != nil {
		var code exitError
		if errors.As(err, &code) {
			return int(code) // the command has said what there was to say
		}
		return e.die(err)
	}
	return 0
}

// speaks are the commands whose answer is a sentence for a person, from the catalog: the ones the dashboard runs, and shows the last line
// of. They answer in English unless SITREP_LANG says otherwise, so that a script that reads them is not changed by a locale.
var speaks = map[string]bool{"add": true, "alias": true, "edit": true, "rm": true, "done": true, "top": true, "reorder": true, "move": true, "pin": true, "unpin": true, "snooze": true, "prune": true, "config": true}

// speak sets the language of the answer when SITREP_LANG is set, in the environment or in sitrep.conf. It never goes back to English: in the
// dashboard's own process the language was chosen when it began (from SITREP_LANG or the locale), and a command that it runs must keep it.
func (e Env) speak() {
	if v := e.conf().Get("SITREP_LANG"); v != "" {
		i18n.Use(i18n.Choose(func(name string) string {
			if name == "SITREP_LANG" {
				return v
			}
			return ""
		}))
	}
}

// usesState says whether a command reads or writes the state folder.
func usesState(cmd string) bool {
	switch cmd {
	case "help", "-h", "--help", "version", "completion":
		return false
	}
	return true
}

// badStateDir answers a SITREP_STATE_DIR that cannot be used. A hook, the update check and the completion say nothing and succeed, as a hook
// must never fail or hold a prompt (invariant 4). The status line says what is wrong in place of the block. Every other command fails.
func (e Env) badStateDir(cmd string, err error) int {
	switch cmd {
	case "hook", "hook-summarize", "update-check", "__complete":
		return 0
	case "statusline":
		fmt.Fprintf(e.Stdout, "sitrep: %s\n", textsafe.Strip(err.Error()))
		return 0
	}
	return e.die(err)
}

// die prints `sitrep: <message>` to standard error and returns the exit status 1.
func (e Env) die(err error) int {
	fmt.Fprintf(e.Stderr, "sitrep: %s\n", textsafe.Strip(err.Error()))
	return 1
}

// itemNo reads a 1-based item number. A number too big for an int is a number that matches no item.
func itemNo(s string) (int, error) {
	if s == "" || s[0] == '0' {
		return 0, errors.New("item must be a number")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, errors.New("item must be a number")
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return int(^uint(0) >> 1), nil
	}
	return n, nil
}

// guarded splits a trailing `--item <text>` off the arguments. A second --item, or one anywhere else, is an error.
func guarded(args []string) (rest []string, guard *string, err error) {
	rest = args
	if n := len(args); n >= 2 && args[n-2] == "--item" {
		g := args[n-1]
		guard, rest = &g, args[:n-2]
	}
	for _, a := range rest {
		if a == "--item" {
			return nil, nil, errors.New("--item needs the text of the item, last")
		}
	}
	return rest, guard, nil
}

// label is the name a person is shown for a queue: its alias, or the first four characters of its id.
func (e Env) label(id state.ID) string { return queue.LabelFor(e.store(), id) }

func (e Env) resolve(prefix string) (state.ID, error) { return e.store().Resolve(prefix) }

func cmdAdd(e Env, args []string) error {
	if len(args) < 2 {
		return usageError("usage: sitrep add <id> <text>")
	}
	id, err := e.resolve(args[0])
	if err != nil {
		return err
	}
	text, err := e.itemText(args[1:])
	if err != nil {
		return err
	}
	n, err := e.queue().Add(id, text)
	if err != nil {
		return err
	}
	fmt.Fprintln(e.Stdout, i18n.T("cmd.queued", "label", e.label(id), "n", n))
	return nil
}

// maxItemInput is the most of standard input that `add -` reads: far more than an item of MaxItem characters of up to four bytes each, as
// cleaning removes indents, line ends and escapes. Whether the text fits is decided on what cleaning leaves.
const maxItemInput = 64 << 10

// itemText is the text of an item from the words of a command line, or from standard input when they are the one word "-". It is cleaned
// to one line, and text longer than an item is refused, not cut, as a cut report misleads.
func (e Env) itemText(words []string) (textsafe.Text, error) {
	raw := strings.Join(words, " ")
	if len(words) == 1 && words[0] == "-" && e.Stdin != nil { // the dashboard runs add with no standard input: there, - is the text
		if f, ok := e.Stdin.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			return textsafe.Text{}, errors.New("'-' reads the item from standard input; pipe the text in")
		}
		b, err := io.ReadAll(io.LimitReader(e.Stdin, maxItemInput+1))
		if err != nil {
			return textsafe.Text{}, err
		}
		if len(b) > maxItemInput {
			return textsafe.Text{}, fmt.Errorf("the input is larger than %d KB; an item is at most %d characters", maxItemInput>>10, queue.MaxItem)
		}
		raw = strings.Join(strings.Fields(string(b)), " ") // paragraphs become one line
	}
	text := textsafe.Clean(raw, 0)
	if n := utf8.RuneCountInString(text.String()); n > queue.MaxItem {
		return textsafe.Text{}, fmt.Errorf("an item is at most %d characters, and this has %d; shorten it (a Branch sends a longer text to its parent with sitrep report --send)", queue.MaxItem, n)
	}
	return text, nil
}

func cmdRm(e Env, args []string) error { return removeItem(e, "rm", args) }

// cmdDone is rm under the name that reads right when the work is finished.
func cmdDone(e Env, args []string) error { return removeItem(e, "done", args) }

func removeItem(e Env, name string, args []string) error {
	usage := "usage: sitrep " + name + " <id> [item=1] [--item <text>]"
	args, guard, err := guarded(args)
	if err != nil {
		return err
	}
	if len(args) < 1 {
		return usageError(usage)
	}
	id, err := e.resolve(args[0])
	if err != nil {
		return err
	}
	n := "1"
	if len(args) > 1 {
		n = args[1]
	}
	no, err := itemNo(n)
	if err != nil {
		return err
	}
	item, err := e.queue().Remove(id, no, guard)
	if err != nil {
		return err
	}
	fmt.Fprintln(e.Stdout, item)
	return nil
}

func cmdEdit(e Env, args []string) error {
	const usage = "usage: sitrep edit <id> <n> <text> [--item <old text>]"
	args, guard, err := guarded(args)
	if err != nil {
		return err
	}
	if len(args) < 3 {
		return usageError(usage)
	}
	id, err := e.resolve(args[0])
	if err != nil {
		return err
	}
	no, err := itemNo(args[1])
	if err != nil {
		return err
	}
	text, err := e.itemText(args[2:])
	if err != nil {
		return err
	}
	if _, err := e.queue().Edit(id, no, text, guard); err != nil {
		return err
	}
	fmt.Fprintln(e.Stdout, i18n.T("cmd.item", "n", no, "label", e.label(id), "text", text))
	return nil
}

func cmdTop(e Env, args []string) error {
	args, guard, err := guarded(args)
	if err != nil {
		return err
	}
	if len(args) < 2 {
		return usageError("usage: sitrep top <id> <n> [--item <text>]")
	}
	return e.reorder(args[0], args[1], "1", guard)
}

func cmdReorder(e Env, args []string) error {
	args, guard, err := guarded(args)
	if err != nil {
		return err
	}
	if len(args) < 3 {
		return usageError("usage: sitrep reorder <id> <from> <to> [--item <text>]")
	}
	return e.reorder(args[0], args[1], args[2], guard)
}

func (e Env) reorder(prefix, from, to string, guard *string) error {
	id, err := e.resolve(prefix)
	if err != nil {
		return err
	}
	f, err := itemNo(from)
	if err != nil {
		return err
	}
	t, err := itemNo(to)
	if err != nil {
		return err
	}
	item, err := e.queue().Reorder(id, f, t, guard)
	if err != nil {
		return err
	}
	fmt.Fprintln(e.Stdout, i18n.T("cmd.item", "n", t, "label", e.label(id), "text", item))
	return nil
}

func cmdMove(e Env, args []string) error {
	const usage = "usage: sitrep move <from> <to> [item=1] [--item <text>]"
	if len(args) < 2 {
		return usageError(usage)
	}
	from, err := e.resolve(args[0])
	if err != nil {
		return err
	}
	to, err := e.resolve(args[1])
	if err != nil {
		return err
	}
	rest := args[2:]
	n := "1"
	if len(rest) > 0 && isDigits(rest[0]) {
		n, rest = rest[0], rest[1:]
	}
	var guard *string
	if len(rest) > 0 && rest[0] == "--item" {
		if len(rest) != 2 {
			return usageError(usage)
		}
		g := rest[1]
		guard, rest = &g, nil
	}
	if len(rest) != 0 {
		return usageError(usage)
	}
	no, err := itemNo(n)
	if err != nil {
		return err
	}
	if from == to {
		return errors.New("from and to are the same queue")
	}
	item, err := e.queue().Move(from, to, no, guard)
	if err != nil {
		return err
	}
	fmt.Fprintln(e.Stdout, i18n.T("cmd.moved", "label", e.label(to), "item", item))
	return nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func cmdPin(e Env, args []string) error {
	if len(args) < 2 {
		return usageError("usage: sitrep pin <id> <text>")
	}
	id, err := e.resolve(args[0])
	if err != nil {
		return err
	}
	if id == state.Inbox {
		return errors.New("inbox has no objective")
	}
	text := textsafe.CleanMarked(strings.Join(args[1:], " "), queue.MaxTyped)
	if err := e.notes().Pin(id, text); err != nil {
		return err
	}
	e.log().Record(histlog.Entry{Op: histlog.Pin, ID: id, Text: text})
	fmt.Fprintln(e.Stdout, i18n.T("cmd.pinned", "label", e.label(id)))
	return nil
}

func cmdUnpin(e Env, args []string) error {
	if len(args) < 1 {
		return usageError("usage: sitrep unpin <id>")
	}
	id, err := e.resolve(args[0])
	if err != nil {
		return err
	}
	if id == state.Inbox {
		return errors.New("inbox has no objective")
	}
	was := state.IsRegular(e.store().Path(id, "pinned"))
	if err := e.notes().Unpin(id); err != nil {
		return err
	}
	if was {
		e.log().Record(histlog.Entry{Op: histlog.Unpin, ID: id})
	}
	fmt.Fprintln(e.Stdout, i18n.T("cmd.unpinned", "label", e.label(id)))
	return nil
}

func cmdHelp(e Env, args []string) error {
	switch {
	case len(args) == 0:
		fmt.Fprint(e.Stdout, helpAll)
	case args[0] == "-h" || args[0] == "--help":
		fmt.Fprint(e.Stdout, help["help"])
	default:
		text, ok := help[args[0]]
		if !ok {
			return fmt.Errorf("no help for '%s'; run 'sitrep help'", textsafe.Clean(args[0], 200))
		}
		fmt.Fprint(e.Stdout, text)
	}
	return nil
}

func cmdVersion(e Env, args []string) error {
	fmt.Fprintln(e.Stdout, version.Version)
	return nil
}
