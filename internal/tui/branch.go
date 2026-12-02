package tui

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/live"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// b starts a Branch of the selected session (docs/BRANCH.md): after a y/n question, in a new cmux tab right after the parent's tab, running
// `sitrep branch <id>`; where that cannot be done, it copies the command and says why.

// errMaybeOpened says that cmux did not answer in time after it was asked for the tab, which it may have made.
var errMaybeOpened = errors.New("the tab may have opened")

// branchTimeout is the time the calls that open a tab have together: a ps, a cmux top, three focus steps, the new tab and the reorder.
const branchTimeout = 6 * time.Second

// branchMsg is the answer to opening a tab: text for the status bar, or why it was not opened, after which the command is copied.
type branchMsg struct {
	id, text string
	err      error
}

// branchCommand is what the dashboard copies, and what a new tab runs.
func branchCommand(program, id string) string { return "'" + program + "' branch " + id }

// branchProgram is the sitrep that a new tab runs: the installed one when it is there, which a plugin update does not move, else this one. A
// path that a shell could read in more than one way is no answer: plain single quotes mean the same in sh, bash, zsh and fish only without
// ' or \ in them.
func branchProgram() string {
	var cands []string
	if home, err := os.UserHomeDir(); err == nil {
		cands = append(cands, filepath.Join(home, ".claude", "sitrep", "bin", "sitrep"))
	}
	if exe, err := os.Executable(); err == nil {
		cands = append(cands, exe)
	}
	for _, p := range cands {
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			return p
		}
	}
	return ""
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
	program := m.branchProgram()
	switch {
	case m.readOnly:
		return m.branchCopy(x.ID, program, whyText("readonly"))
	case !m.jumpEnv().Cmux:
		return m.branchCopy(x.ID, program, whyText("branch_no_cmux"))
	case !x.Running:
		return m.branchCopy(x.ID, program, whyText("ended", "name", x.Label()))
	case !quotable(program):
		return m.branchCopy(x.ID, "sitrep", whyText("branch_path"))
	}
	m.ask = &askState{verb: "branch", qid: x.ID}
	return m, nil
}

// branchCopy copies the command, for the user to paste into a tab of their own, and says why no tab was opened.
func (m model) branchCopy(id, program, why string) (tea.Model, tea.Cmd) {
	if !quotable(program) {
		program = "sitrep"
	}
	text := "sitrep branch " + id
	if program != "sitrep" {
		text = branchCommand(program, id)
	}
	m.say(sayText("branch_copied", "why", why, "text", text))
	return m, tea.SetClipboard(text)
}

// branchRun opens the tab, after a y. The session is looked up again: what was asked about is the id, and a refresh may have changed the rest.
func (m model) branchRun(id string) (tea.Model, tea.Cmd) {
	x := m.session(id)
	switch {
	case x == nil:
		return m.refuse("branch", whyText("gone"))
	case m.acting:
		return m.refuse("branch", whyText("busy"))
	case !x.Running:
		return m.branchCopy(id, m.branchProgram(), whyText("ended", "name", x.Label()))
	}
	m.acting = true
	sess, run, program := *x, m.run, m.branchProgram()
	return m, func() tea.Msg {
		text, err := openBranch(context.Background(), sess, program, run)
		return branchMsg{id: sess.ID, text: text, err: err}
	}
}

// branchDone shows how opening went; a tab that was not opened leaves the command copied.
func (m model) branchDone(msg branchMsg) (tea.Model, tea.Cmd) {
	m.acting = false
	if errors.Is(msg.err, errMaybeOpened) { // the tab may be running: a copy to paste would start a second Branch
		label := msg.id
		if x := m.session(msg.id); x != nil {
			label = x.Label()
		}
		m.sayErr(sayText("branch_maybe", "name", label))
		return m, nil
	}
	if msg.err != nil {
		mm, cmd := m.branchCopy(msg.id, m.branchProgram(), msg.err.Error())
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

// openBranch makes a cmux tab in the pane of the session's tab, running sitrep branch, and moves it right after that tab. The place is found as
// a jump finds it, from the session's process or, for one in the background, its clients; any client's tab will do.
func openBranch(ctx context.Context, s Session, program string, run runner) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, branchTimeout)
	defer cancel()
	snapshot, err := run(ctx, "ps", "-A", "-o", "pid=,ppid=,command=")
	if err != nil {
		return "", err
	}
	procs := parseProcs(snapshot)
	parents := parentMap(procs)
	var heads []int
	if s.Background {
		heads = s.Clients
	} else if s.PID != nil && *s.PID > 1 {
		heads = append([]int{int(*s.PID)}, live.AttachClients(procs, s.ID)...)
	}
	out, err := run(ctx, "cmux", "top", "--all", "--processes", "--format", "tsv")
	if err != nil {
		return "", err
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
		return "", errors.New(whyText("branch_no_tab", "name", s.Label()))
	}
	for _, step := range cmuxSteps(p)[:3] { // the window, the workspace and the pane; the new tab takes the focus itself
		if _, err := run(ctx, "cmux", step...); err != nil {
			return "", err
		}
	}
	made, err := run(ctx, "cmux", "--json", "new-surface", "--window", p.Window, "--workspace", p.Workspace, "--pane", p.Pane,
		"--command", branchCommand(program, s.ID), "--focus", "true")
	if err != nil && ctx.Err() != nil {
		return "", errMaybeOpened // cmux may have made the tab before the time ran out
	}
	if err != nil {
		return "", err
	}
	if ref := newSurfaceRef(made); ref != "" {
		_, _ = run(ctx, "cmux", "reorder-surface", "--surface", ref, "--after", p.Surface, "--workspace", p.Workspace, "--window", p.Window) // best effort: the tab is open
	}
	return sayText("branch_opened", "name", s.Label()), nil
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

// branchStatus is the question on the status bar, and on the detail view's bar.
func (m model) branchStatus() string {
	label := m.ask.qid
	if x := m.session(m.ask.qid); x != nil {
		label = x.Label()
	}
	return i18n.T("ask.branch", "name", label)
}
