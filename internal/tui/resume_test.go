package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// resumeModel is branchModel with the selected session ended, and the dashboard as process 80000 in the cmux tab of shell 19568.
func resumeModel(t *testing.T, inCmux bool, program string) (model, *fakeCmux) {
	m := branchModel(t, inCmux, program)
	for i := range m.snap.Sessions {
		if m.snap.Sessions[i].ID == m.selID {
			m.snap.Sessions[i].Running = false
		}
	}
	f := &fakeCmux{psLines: "80000 19568 sitrep dash\n19568 1 bash\n", made: `{"surface_ref":"surface:1000000025"}`}
	m.run, m.pid, m.showEnded = f.run(t), 80000, true // ended sessions are on show after .
	return m, f
}

func TestRAsksAndThenOpensATabBesideTheDashboard(t *testing.T) {
	m, f := resumeModel(t, true, "/x/sitrep")
	x := *m.selected()
	m, cmd := press(t, m, "R")
	if m.ask == nil || m.ask.verb != "resume" || cmd != nil {
		t.Fatalf("R asks first: %+v", m.ask)
	}
	if out := ansi.Strip(m.View().Content); !strings.Contains(out, "resume "+x.Label()) || !strings.Contains(out, "in a new tab?") || strings.Contains(out, "ask.") {
		t.Errorf("the question shows:\n%s", out)
	}
	if n, _ := press(t, m, "n"); n.ask != nil {
		t.Error("n cancels")
	}
	m, cmd = press(t, m, "y")
	if cmd == nil || !m.acting {
		t.Fatalf("y opens: %v %v", cmd, m.acting)
	}
	msg := cmd()
	var typed string
	for _, c := range f.calls {
		if len(c) > 2 && c[2] == "new-surface" {
			typed = c[10]
		}
	}
	if typed != "'/x/sitrep' resume "+x.ID {
		t.Errorf("the tab runs %q; calls %q", typed, f.calls)
	}
	next, _ := m.Update(msg)
	if got := next.(model).statusText(); got != "resumed "+x.Label()+" in a new tab" || next.(model).acting {
		t.Errorf("after: %q", got)
	}
}

func TestROnARunningSessionPointsToEnter(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	x := *m.selected()
	m, cmd := press(t, m, "R")
	if m.ask != nil || cmd != nil || !strings.Contains(m.statusText(), x.Label()+" is running; enter jumps to it") {
		t.Errorf("ask %+v, status %q", m.ask, m.statusText())
	}
}

func TestRCopiesWhereNoTabCanBeOpened(t *testing.T) {
	for _, c := range []struct {
		name     string
		m        func() model
		why, cmd string
	}{
		{"read-only", func() model { m, _ := resumeModel(t, true, "/x/sitrep"); m.readOnly = true; return m }, "the dashboard is read-only", "'/x/sitrep' resume "},
		{"not in cmux", func() model { m, _ := resumeModel(t, false, "/x/sitrep"); return m }, "no terminal here can open a tab", "'/x/sitrep' resume "},
		{"a path no shell agrees on", func() model { m, _ := resumeModel(t, true, "/x/it's/sitrep"); return m }, "cannot be quoted", "sitrep resume "},
	} {
		m := c.m()
		x := *m.selected()
		m, cmd := press(t, m, "R")
		if m.ask != nil || cmd == nil || !strings.Contains(m.statusText(), c.why) || !strings.Contains(m.statusText(), c.cmd+x.ID) {
			t.Errorf("%s: ask %+v, status %q", c.name, m.ask, m.statusText())
		}
	}
}

func TestAResumeThatDidNotOpenCopiesAndOneThatMayHaveCopiesNothing(t *testing.T) {
	m, _ := resumeModel(t, true, "/x/sitrep")
	x := *m.selected()
	next, cmd := m.Update(resumeMsg{id: x.ID, err: ErrNoPlace})
	if got := next.(model).statusText(); cmd == nil || !next.(model).msgErr || !strings.Contains(got, "no tab of this dashboard was found") || !strings.Contains(got, "'/x/sitrep' resume "+x.ID) {
		t.Errorf("no place: %q", got)
	}
	next, cmd = m.Update(resumeMsg{id: x.ID, err: maybeOpened{"cmux"}})
	if got := next.(model).statusText(); cmd != nil || !strings.Contains(got, "a tab resuming "+x.Label()+" may have opened") {
		t.Errorf("maybe: %q %v", got, cmd)
	}
}

func TestARefreshThatFindsTheSessionRunningDropsTheQuestion(t *testing.T) {
	m, _ := resumeModel(t, true, "/x/sitrep")
	m, _ = press(t, m, "R")
	snap := m.snap
	snap.Sessions = append([]Session{}, snap.Sessions...)
	for i := range snap.Sessions {
		if snap.Sessions[i].ID == m.ask.qid {
			snap.Sessions[i].Running = true
		}
	}
	next, _ := m.Update(snapMsg{snap: snap})
	if m = next.(model); m.ask != nil || !strings.Contains(m.statusText(), "the sessions changed") {
		t.Errorf("ask %+v, status %q", m.ask, m.statusText())
	}
}

func TestRWorksInTheDetailViewWhoseFooterOffersIt(t *testing.T) {
	m, _ := resumeModel(t, true, "/x/sitrep")
	m, _ = press(t, m, "v")
	out := ansi.Strip(m.View().Content)
	if !strings.Contains(out, "R resume") || strings.Contains(out, "enter jump") || strings.Contains(out, "b branch") || strings.Contains(out, "dhint.") {
		t.Errorf("the footer of an ended session:\n%s", out)
	}
	if m, _ = press(t, m, "R"); m.ask == nil || m.ask.verb != "resume" {
		t.Errorf("R in the detail view: %+v", m.ask)
	}
}
