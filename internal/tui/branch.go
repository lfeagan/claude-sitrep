package tui

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/lfeagan/claude-sitrep/internal/live"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// b starts a Branch of the selected session (docs/BRANCH.md): after a topic line, in a new tab or window beside the parent's, in tmux, cmux
// or iTerm2, typed into the shell there; where none can open one, it copies the command and says why.

// maybeOpened says that a terminal did not answer in time after it was asked for the tab, which it may have made.
type maybeOpened struct{ app string }

func (e maybeOpened) Error() string { return "the tab may have opened in " + e.app }

// halfOpened says that a terminal made the window but could not type the line into it: no other terminal is tried, as a second tab would
// follow, and the command is copied for the user to paste into the window that is there.
type halfOpened struct{ err error }

func (e halfOpened) Error() string { return e.err.Error() }

// branchTimeout is the time all the calls that open a tab have together, in every terminal that is tried.
const branchTimeout = 10 * time.Second

// branchMsg is the answer to opening a tab: text for the status bar, or why it was not opened, after which the command is copied.
type branchMsg struct {
	id, topic, text string
	err             error
}

// branchCommand is what the dashboard copies, and what a new tab runs. A topic goes as hex digits, which every shell reads as they are, so no
// text that the user typed reaches the shell.
func branchCommand(program, id, topic string) string {
	cmd := "'" + program + "' branch " + id
	if program == "sitrep" {
		cmd = "sitrep branch " + id
	}
	if topic != "" {
		cmd += " --topic-hex " + hex.EncodeToString([]byte(topic))
	}
	return cmd
}

// resumeCommand is the line that resumes a session from any folder (docs/RESUME.md): the installed program when a shell reads its path in one
// way, else sitrep on the PATH.
func resumeCommand(program, id string) string {
	if program == "" || program == "sitrep" || !quotable(program) {
		return "sitrep resume " + id
	}
	return "'" + program + "' resume " + id
}

// ResumeLine is the line that a new tab types to resume a session now: the program that runs, as a tab runs it at once.
func ResumeLine(id string) string { return resumeCommand(branchProgram(), id) }

// branchProgram is the sitrep that a new tab runs: the installed one when it is there, which a plugin update does not move, else this one. A
// path that a shell could read in more than one way is no answer: plain single quotes mean the same in sh, bash, zsh and fish only without
// ' or \ in them.
func branchProgram() string {
	if p := installedProgram(); p != "" {
		return p
	}
	if exe, err := os.Executable(); err == nil && runnable(exe) {
		return exe
	}
	return ""
}

// installedProgram is the sitrep that setup installs, or "" when there is none. Y copies only this one: a copy is pasted later, after a
// plugin update may have removed the program that is running now.
func installedProgram() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	if p := filepath.Join(home, ".claude", "sitrep", "bin", "sitrep"); runnable(p) {
		return p
	}
	return ""
}

func runnable(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0
}

// quotable says a path can go in plain single quotes in a line that a shell's line editor reads: no quote, no backslash, and no control or
// format character, which an editor may act on (invariant 1).
func quotable(path string) bool {
	if !filepath.IsAbs(path) || strings.ContainsAny(path, "'\\") {
		return false
	}
	for _, r := range path {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

// branchKey asks before it opens a tab, or copies the command at once when no tab can be opened, saying why.
func (m model) branchKey() (tea.Model, tea.Cmd) {
	x := m.selected()
	switch {
	case x == nil:
		return m, nil
	case !state.SessionID(x.ID):
		return m.refuse("branch", whyText("unusual_copy"))
	case m.acting:
		return m.refuse("branch", whyText("busy"))
	}
	program, env := m.branchProgram(), m.jumpEnv()
	switch {
	case m.readOnly:
		return m.branchCopy(x.ID, program, whyText("readonly"))
	case !x.Running:
		return m.branchCopy(x.ID, program, whyText("ended", "name", x.Label()))
	case x.Background && len(x.Clients) == 0:
		return m.branchCopy(x.ID, program, whyText("branch_no_tab", "name", x.Label()))
	case !env.Tmux && !env.Cmux && !(env.ITerm && m.appRunning(iterm2Process)):
		return m.branchCopy(x.ID, program, whyText("branch_nowhere"))
	case !quotable(program):
		return m.branchCopy(x.ID, "sitrep", whyText("branch_path"))
	}
	m.msg = "" // an older message would hide the line
	m.prompt = &promptState{verb: "branch", qid: x.ID}
	m.prompt.field = m.openField("", m.prompt.limit(), m.prompt.rows())
	return m, nil
}

// branchCopy copies the command, for the user to paste into a tab of their own, and says why no tab was opened.
func (m model) branchCopy(id, program, why string) (tea.Model, tea.Cmd) {
	return m.branchCopyTopic(id, program, "", why)
}

func (m model) branchCopyTopic(id, program, topic, why string) (tea.Model, tea.Cmd) {
	if !quotable(program) {
		program = "sitrep"
	}
	text := branchCommand(program, id, topic)
	m.say(sayText("branch_copied", "why", why, "text", text))
	return m, tea.SetClipboard(text)
}

// branchRun opens the tab, after the topic line. The session is looked up again: the line is about the id, and a refresh may have changed
// the rest.
func (m model) branchRun(id, topic string) (tea.Model, tea.Cmd) {
	x := m.session(id)
	switch {
	case x == nil:
		return m.refuse("branch", whyText("gone"))
	case m.acting:
		return m.refuse("branch", whyText("busy"))
	case !x.Running:
		return m.branchCopyTopic(id, m.branchProgram(), topic, whyText("ended", "name", x.Label()))
	}
	m.acting = true
	sess, run, program, env := *x, m.run, m.branchProgram(), m.jumpEnv()
	return m, func() tea.Msg {
		text, err := openBranch(context.Background(), sess, branchCommand(program, sess.ID, topic), env, run)
		return branchMsg{id: sess.ID, topic: topic, text: text, err: err}
	}
}

// branchDone shows how opening went; a tab that was not opened leaves the command copied.
func (m model) branchDone(msg branchMsg) (tea.Model, tea.Cmd) {
	m.acting = false
	var maybe maybeOpened
	if errors.As(msg.err, &maybe) { // the tab may be running: a copy to paste would start a second Branch
		label := msg.id
		if x := m.session(msg.id); x != nil {
			label = x.Label()
		}
		m.sayErr(sayText("branch_maybe", "app", maybe.app, "name", label))
		return m, nil
	}
	if msg.err != nil {
		mm, cmd := m.branchCopyTopic(msg.id, m.branchProgram(), msg.topic, msg.err.Error())
		out := mm.(model)
		out.msgErr = true // it did not open: drawn as a refusal is, though the command is copied
		return out, cmd
	}
	m.say(msg.text)
	if m.quitJump {
		return m, tea.Quit
	}
	return m, nil
}

// resumeProgram is the program that Y and a copy by R name; a test sets m.installed.
func (m model) resumeProgram() string {
	if m.installed != nil {
		return m.installed()
	}
	return installedProgram()
}

func (m model) branchProgram() string {
	if m.program != nil {
		return m.program()
	}
	return branchProgram()
}

func (m model) jumpEnv() jumpEnv {
	if m.env != nil {
		return m.env()
	}
	return currentEnv()
}

// iterm2Process is the name, in `ps -o comm=`, of a running iTerm2.
const iterm2Process = "iTerm2"

// appRunning says whether a process of that name runs, from one quick ps, for deciding whether b can open a tab at all.
func (m model) appRunning(name string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := m.run(ctx, "ps", "-A", "-o", "comm=")
	if err != nil {
		return false
	}
	for _, l := range strings.Split(out, "\n") {
		if filepath.Base(strings.TrimSpace(l)) == name {
			return true
		}
	}
	return false
}

// openBranch opens a tab or window beside the session's, running sitrep branch, in the first terminal that shows the session: tmux and cmux
// when the dashboard runs inside them, then iTerm2, in the jump's order. The place is found as a jump finds it, from the session's process
// or, for one in the background, its clients; any client's tab will do. When none opens one, the error is the last terminal's reason.
func openBranch(ctx context.Context, s Session, line string, env jumpEnv, run runner) (string, error) {
	err := openNear(ctx, line, env, run, func(procs []proc) []int {
		if s.Background {
			return s.Clients
		}
		if s.PID != nil && *s.PID > 1 {
			return append([]int{int(*s.PID)}, live.AttachClients(procs, s.ID)...)
		}
		return nil
	})
	if errors.Is(err, ErrNoPlace) {
		return "", errors.New(whyText("branch_no_tab", "name", s.Label()))
	}
	if err != nil {
		return "", err
	}
	return sayText("branch_opened", "name", s.Label()), nil
}

// ErrNoPlace says that no terminal that could be tried shows the process a tab was to open beside.
var ErrNoPlace = errors.New("no tmux pane, cmux tab or iTerm2 tab shows this process")

// OpenTab opens a tab beside the terminal of the process pid, in tmux or cmux when this process runs inside it, or in iTerm2, and types line
// into its shell (docs/RESUME.md). The line goes to a shell as it is, so the caller makes it of words that a shell reads in one way only.
// ErrNoPlace, and an error for which TabMayHaveOpened is true, are the answers a caller tells apart; any other names what failed.
func OpenTab(ctx context.Context, pid int, line string) error {
	return openNear(ctx, line, currentEnv(), realRunner, func([]proc) []int { return []int{pid} })
}

// TabHalfOpened says that a terminal made the tab but could not type the line into it.
func TabHalfOpened(err error) bool { return errors.As(err, new(halfOpened)) }

// HalfOpenedFor is the error of a tab that opened without its line, for the tests of a caller.
func HalfOpenedFor(err error) error { return halfOpened{err} }

// MaybeOpenedFor is the error of a terminal app that did not answer in time, for the tests of a caller.
func MaybeOpenedFor(app string) error { return maybeOpened{app} }

// TabMayHaveOpened says that a terminal did not answer in time after it was asked for the tab, which it may have made, so a second try would
// open a second one.
func TabMayHaveOpened(err error) bool { return errors.As(err, new(maybeOpened)) }

// openNear opens a tab beside the first of the processes that heads picks from the process table, in each terminal of env in the jump's order.
func openNear(ctx context.Context, line string, env jumpEnv, run runner, heads func(procs []proc) []int) error {
	ctx, cancel := context.WithTimeout(ctx, branchTimeout)
	defer cancel()
	snapshot, err := run(ctx, "ps", "-A", "-o", "pid=,ppid=,command=")
	if err != nil {
		return err
	}
	procs := parseProcs(snapshot)
	parents := parentMap(procs)
	hs := heads(procs)
	tries := []func() (bool, error){}
	if env.Tmux {
		tries = append(tries, func() (bool, error) { return branchTmux(ctx, hs, parents, line, run) })
	}
	if env.Cmux {
		tries = append(tries, func() (bool, error) { return branchCmux(ctx, hs, parents, line, run) })
	}
	if env.ITerm {
		tries = append(tries, func() (bool, error) { return branchITerm(ctx, hs, line, run) })
	}
	why := ErrNoPlace
	for _, try := range tries {
		ok, err := try()
		var maybe maybeOpened
		var half halfOpened
		switch {
		case ok:
			return nil
		case errors.As(err, &maybe), errors.As(err, &half):
			return err
		case err != nil:
			why = err
		}
		if ctx.Err() != nil {
			break
		}
	}
	return why
}

// branchTmux opens a window right after the window of the session's pane, in its tmux session, with the user's own shell, and types the line
// into it. A command given to new-window would run in a shell that reads no rc files, where claude may not be on the PATH.
func branchTmux(ctx context.Context, heads []int, parents map[int]int, line string, run runner) (bool, error) {
	listing, err := run(ctx, "tmux", "list-panes", "-a", "-F", listPanesFormat)
	if err != nil {
		return false, err
	}
	panes := parsePanes(listing)
	var p pane
	found := false
	for _, h := range heads {
		if p, found = findPane(panes, ancestors(h, parents)); found {
			break
		}
	}
	for _, h := range heads { // the walk failed: the one pane on the terminal of a process that shows the session, never the daemon's
		if found {
			break
		}
		p, found = paneByTTY(panes, ttyOf(ctx, h, run))
	}
	if !found {
		return false, nil
	}
	made, err := run(ctx, "tmux", "new-window", "-a", "-t", p.SessionID+":"+p.WindowID, "-P", "-F", "#{pane_id}")
	if err != nil && ctx.Err() != nil {
		return false, maybeOpened{"tmux"}
	}
	if err != nil {
		return false, err
	}
	np := strings.TrimSpace(made)
	if !paneRe.MatchString(np) {
		return false, halfOpened{errors.New(whyText("branch_no_pane", "app", "tmux"))}
	}
	// the line goes as one argument of -l, which tmux takes literally, except a ; at its very end, which it reads as a command separator; the
	// line ends in a session id, so it has none
	if _, err := run(ctx, "tmux", "send-keys", "-t", np, "-l", line); err != nil {
		return false, halfOpened{err}
	}
	if _, err := run(ctx, "tmux", "send-keys", "-t", np, "Enter"); err != nil {
		return false, halfOpened{err}
	}
	_, _ = run(ctx, "tmux", "switch-client", "-t", p.SessionID) // best effort: the window is open and running
	return true, nil
}

// branchCmux makes a tab in the pane of the session's cmux tab, typing the line into its shell, and moves it right after that tab.
func branchCmux(ctx context.Context, heads []int, parents map[int]int, line string, run runner) (bool, error) {
	out, err := run(ctx, "cmux", "top", "--all", "--processes", "--format", "tsv")
	if err != nil {
		return false, err // a cmux that refuses passes to the next terminal
	}
	top := parseCmuxTop(out)
	var p cmuxPlace
	found := false
	for _, h := range heads {
		if p, found = findCmuxPlace(top, ancestors(h, parents)); found {
			break
		}
	}
	if !found {
		return false, nil
	}
	for _, step := range cmuxSteps(p)[:3] { // the window, the workspace and the pane; the new tab takes the focus itself
		if _, err := run(ctx, "cmux", step...); err != nil {
			return false, err
		}
	}
	made, err := run(ctx, "cmux", "--json", "new-surface", "--window", p.Window, "--workspace", p.Workspace, "--pane", p.Pane,
		"--command", line, "--focus", "true")
	if err != nil && ctx.Err() != nil {
		return false, maybeOpened{"cmux"} // cmux may have made the tab before the time ran out
	}
	if err != nil {
		return false, err
	}
	if ref := newSurfaceRef(made); ref != "" {
		_, _ = run(ctx, "cmux", "reorder-surface", "--surface", ref, "--after", p.Surface, "--workspace", p.Workspace, "--window", p.Window) // best effort: the tab is open
	}
	return true, nil
}

// itermBranch is the script that makes a tab in the iTerm2 window of the session with the tty, and types the line into its shell. Both come
// as arguments, never into the script's text. iTerm2 adds the tab at the end of the window, and cannot move it.
const itermBranch = `on run argv
	set target to item 1 of argv
	set cmd to item 2 of argv
	if application id "com.googlecode.iterm2" is not running then return ""
	tell application id "com.googlecode.iterm2"
		repeat with w in windows
			repeat with t in tabs of w
				repeat with s in sessions of t
					if (tty of s) is target then
						tell w to set nt to (create tab with default profile)
						tell current session of nt to write text cmd
						tell w to select
						activate
						return "opened"
					end if
				end repeat
			end repeat
		end repeat
	end tell
	return ""
end run`

// branchITerm makes the tab in iTerm2, from the tty of a process that shows the session.
func branchITerm(ctx context.Context, heads []int, line string, run runner) (bool, error) {
	for _, h := range heads {
		tty := ttyOf(ctx, h, run)
		if tty == "" {
			continue
		}
		out, err := run(ctx, "osascript", "-e", itermBranch, tty, line)
		if err != nil && ctx.Err() != nil {
			return false, maybeOpened{"iTerm2"}
		}
		if err != nil {
			return false, appError(iterm2, err)
		}
		if strings.TrimSpace(out) == "opened" {
			return true, nil
		}
	}
	return false, nil
}

// newSurfaceRef is the ref of the tab that `cmux --json new-surface` made, or "" when its answer holds none that cmuxRefRe accepts.
func newSurfaceRef(out string) string {
	var made struct {
		Ref string `json:"surface_ref"`
	}
	if json.Unmarshal([]byte(out), &made) != nil || !strings.HasPrefix(made.Ref, "surface:") || !cmuxRefRe.MatchString(made.Ref) {
		return ""
	}
	return made.Ref
}

// branchStatus is the topic line on the status bar, and on the detail view's bar, in the longer form when it fits.
func (m model) branchStatus() string {
	label := m.prompt.qid
	if x := m.session(m.prompt.qid); x != nil {
		label = x.Label()
	}
	return m.lineStatus("prompt.branch", "name", label)
}
