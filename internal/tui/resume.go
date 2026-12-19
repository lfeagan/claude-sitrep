package tui

import (
	"context"
	"errors"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// R resumes an ended session in a new tab beside the dashboard's own (docs/RESUME.md), after a question; where no tab can be opened, it
// copies the command and says why, as b does.

// resumeMsg is the answer to opening a tab for a resume.
type resumeMsg struct {
	id  string
	err error
}

// resumeKey asks before it opens a tab, or copies the command at once when no tab can be opened, saying why.
func (m model) resumeKey() (tea.Model, tea.Cmd) {
	x := m.selected()
	switch {
	case x == nil:
		return m, nil
	case !state.SessionID(x.ID):
		return m.refuse("resume", whyText("unusual_copy"))
	case m.acting:
		return m.refuse("resume", whyText("busy"))
	case x.Running:
		return m.refuse("resume", whyText("running", "name", x.Label()))
	}
	env := m.jumpEnv()
	switch {
	case m.readOnly:
		return m.resumeCopy(x.ID, whyText("readonly"))
	case !env.Tmux && !env.Cmux && !(env.ITerm && m.appRunning(iterm2Process)):
		return m.resumeCopy(x.ID, whyText("branch_nowhere"))
	case !quotable(m.branchProgram()):
		return m.resumeCopy(x.ID, whyText("branch_path"))
	}
	m.msg = ""
	m.ask = &askState{verb: "resume", qid: x.ID}
	return m, nil
}

// resumeCopy copies the command, for the user to paste into a tab of their own, and says why no tab was opened.
func (m model) resumeCopy(id, why string) (tea.Model, tea.Cmd) {
	text := resumeCommand(m.resumeProgram(), id)
	m.say(sayText("branch_copied", "why", why, "text", text))
	return m, tea.SetClipboard(text)
}

// resumeRun opens the tab, after the question. The session is looked up again, as a refresh may have found it running.
func (m model) resumeRun(id string) (tea.Model, tea.Cmd) {
	x := m.session(id)
	switch {
	case x == nil:
		return m.refuse("resume", whyText("gone"))
	case m.acting:
		return m.refuse("resume", whyText("busy"))
	case x.Running:
		return m.refuse("resume", whyText("running", "name", x.Label()))
	}
	m.acting = true
	line, env, run, self := resumeCommand(m.branchProgram(), id), m.jumpEnv(), m.run, m.selfPID()
	return m, func() tea.Msg {
		err := openNear(context.Background(), line, env, run, func([]proc) []int { return []int{self} })
		return resumeMsg{id: id, err: err}
	}
}

// resumeDone shows how opening went; a tab that was not opened leaves the command copied.
func (m model) resumeDone(msg resumeMsg) (tea.Model, tea.Cmd) {
	m.acting = false
	label := msg.id
	if x := m.session(msg.id); x != nil {
		label = x.Label()
	}
	var maybe maybeOpened
	switch {
	case errors.As(msg.err, &maybe): // the tab may be running: a copy to paste would resume the session twice
		m.sayErr(sayText("resume_maybe", "app", maybe.app, "name", label))
		return m, nil
	case errors.Is(msg.err, ErrNoPlace):
		return m.resumeFailed(msg.id, whyText("resume_no_tab"))
	case msg.err != nil:
		return m.resumeFailed(msg.id, msg.err.Error())
	}
	m.say(sayText("resume_opened", "name", label))
	if m.quitJump {
		return m, tea.Quit
	}
	return m, nil
}

func (m model) resumeFailed(id, why string) (tea.Model, tea.Cmd) {
	mm, cmd := m.resumeCopy(id, why)
	out := mm.(model)
	out.msgErr = true // it did not open: drawn as a refusal is, though the command is copied
	return out, cmd
}

// resumeStatus is the question on the status bar.
func (m model) resumeStatus() string {
	name := m.ask.qid
	if x := m.session(name); x != nil {
		name = x.Label() + " " + x.Dir
	}
	return i18n.T("ask.resume", "name", name)
}

// selfPID is the dashboard's own process, beside whose tab a resumed session opens; a test sets m.pid.
func (m model) selfPID() int {
	if m.pid != 0 {
		return m.pid
	}
	return os.Getpid()
}
