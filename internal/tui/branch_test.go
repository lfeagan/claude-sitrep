package tui

import (
	"context"
	"errors"
	"github.com/charmbracelet/x/ansi"
	"reflect"
	"strings"
	"testing"
	"time"
)

// branchSnap has a parent, its Branch listed before it, a Branch of that Branch, and one whose parent is not listed.
func branchSnap(t *testing.T) Snapshot {
	t.Helper()
	doc := `{"version":1,"registry":"ok","sessions":[
		{"id":"kid0-1","short":"kid0","alias":"why-slow","running":true,"state":"working","parent":"mom0-1"},
		{"id":"othr-1","short":"othr","running":true,"state":"working"},
		{"id":"mom0-1","short":"mom0","alias":"mom","running":true,"state":"waiting"},
		{"id":"gkid-1","short":"gkid","running":true,"state":"working","parent":"kid0-1"},
		{"id":"orph-1","short":"orph","running":true,"state":"working","parent":"gone-1"},
		{"id":"bad0-1","short":"bad0","running":true,"state":"working","parent":"../x\u001b[31m"},
		{"id":"self-1","short":"self","running":true,"state":"working","parent":"self-1"}]}`
	s, err := decode(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestTheActivitySortListsABranchUnderItsParent(t *testing.T) {
	s := branchSnap(t)
	var got []string
	for _, x := range sorted(s.Sessions, sortActivity) {
		got = append(got, x.RowLabel())
	}
	want := "othr|mom (mom0)|└ why-slow (kid0)|  └ gkid|orph ⑂ gone|bad0|self"
	if strings.Join(got, "|") != want {
		t.Errorf("rows %q, want %q", strings.Join(got, "|"), want)
	}
	for _, x := range sorted(s.Sessions, sortName) {
		if x.Depth != 0 {
			t.Errorf("a sort by name marks %s as a Branch under its parent", x.Short)
		}
	}
	if s.Sessions[0].Depth != 0 {
		t.Error("sorting changed the snapshot")
	}
}

func TestADocumentCannotNameAHostileParent(t *testing.T) {
	s := branchSnap(t)
	for _, x := range s.Sessions {
		if (x.Short == "bad0" || x.Short == "self") && x.Parent != "" {
			t.Errorf("%s: parent %q", x.Short, x.Parent)
		}
	}
}

func TestTheDetailNamesTheParent(t *testing.T) {
	s := branchSnap(t)
	for i, want := range map[int]string{0: "Branch of mom", 3: "Branch of why-slow", 4: "Branch of gone"} {
		if out := strings.Join(detailLines(s.Sessions[i], 80), "\n"); !strings.Contains(out, want) {
			t.Errorf("%s: the detail should contain %q:\n%s", s.Sessions[i].Short, want, out)
		}
	}
	if out := strings.Join(detailLines(s.Sessions[1], 80), "\n"); strings.Contains(out, "Branch of") || strings.Contains(out, "detail.") {
		t.Errorf("a session that is no Branch:\n%s", out)
	}
}

func TestTheTableDrawsTheBranchMark(t *testing.T) {
	s := branchSnap(t)
	out := strings.Join(topBody(s, viewOpts{Width: 120, Height: 40, Theme: newTheme(true, "")}), "\n")
	if !strings.Contains(out, "└ why-slow (kid0)") || strings.Contains(out, "hint.") {
		t.Errorf("table:\n%s", out)
	}
}

func TestTheIDColumnHoldsTheDeepestBranchWithItsShortID(t *testing.T) {
	s := branchSnap(t)
	s.Sessions[3].Alias = "twelve-charz" // gkid, two parents deep
	iw := idWidth(s)
	for _, x := range sorted(s.Sessions, sortActivity) {
		if cell := idCell(x.RowLabel(), iw); !strings.Contains(cell, "("+x.Short+")") && !strings.Contains(cell, x.Short) {
			t.Errorf("the short id of %s is cut: %q (width %d)", x.Short, cell, iw)
		}
	}
}

func TestEveryTabMarksABranchWithItsParentInItsDefaultSort(t *testing.T) {
	s := branchSnap(t)
	o := viewOpts{Width: 100, Height: 60, Theme: newTheme(true, "")}
	cards := ansi.Strip(strings.Join(cardsBody(s, o), "\n"))
	for _, want := range []string{"why-slow (kid0) ⑂ mom", "gkid ⑂ why-slow", "orph ⑂ gone"} {
		if !strings.Contains(cards, want) {
			t.Errorf("the Cards lack %q:\n%s", want, cards)
		}
	}
	if wall := ansi.Strip(strings.Join(wallBody(s, o), "\n")); !strings.Contains(wall, "why-slow ⑂ mom") {
		t.Errorf("the Wall lacks the mark:\n%s", wall)
	}
	if strings.Contains(cards, "self ⑂") || strings.Contains(cards, "othr ⑂") {
		t.Errorf("a session that is no Branch is marked:\n%s", cards)
	}
}

func TestTheParentMarkLeavesTheShortIDWhole(t *testing.T) {
	s := branchSnap(t)
	s.Sessions[0].Alias, s.Sessions[0].ParentLabel = "twelve-charz", "another-long-name"
	iw := idWidth(s)
	for _, x := range s.Sessions {
		if cell := idCell(x.RowLabel(), iw); !strings.Contains(cell, x.Short) || strings.HasSuffix(strings.TrimSpace(cell), "…") && x.ParentMark() == "" {
			t.Errorf("cut: %q (width %d)", cell, iw)
		}
	}
	if got := idCell(s.Sessions[0].RowLabel(), iw); !strings.Contains(got, "(kid0) ⑂ another-lon…") {
		t.Errorf("label %q", got)
	}
}

func TestBOnEveryScreen(t *testing.T) {
	for _, inCmux := range []bool{false, true} {
		for name, open := range map[string]func(m model) model{
			"cards":  func(m model) model { return m },
			"table":  func(m model) model { m.tab = tabTable; return m },
			"wall":   func(m model) model { m.tab = tabWall; return m },
			"detail": func(m model) model { m, _ = press(t, m, "v"); return m },
		} {
			m := open(branchModel(t, inCmux, "/x/sitrep"))
			x := m.selected()
			m2, cmd := press(t, m, "b")
			switch {
			case inCmux && (m2.ask == nil || m2.ask.qid != x.ID):
				t.Errorf("%s in cmux: b asks about %s: %+v", name, x.ID, m2.ask)
			case !inCmux && (cmd == nil || !strings.Contains(m2.statusText(), "'/x/sitrep' branch "+x.ID)):
				t.Errorf("%s outside cmux: b copies: %q", name, m2.statusText())
			}
		}
	}
}

// fakeCmux answers ps, cmux top and new-surface as the real programs did, and records every call.
type fakeCmux struct {
	calls   [][]string
	made    string // what new-surface prints
	failOn  string // a cmux subcommand that fails
	psLines string
}

func (f *fakeCmux) run(t *testing.T) runner {
	return func(_ context.Context, name string, args ...string) (string, error) {
		f.calls = append(f.calls, append([]string{name}, args...))
		switch {
		case name == "ps":
			return f.psLines, nil
		case name == "cmux" && len(args) > 0 && args[0] == f.failOn,
			name == "cmux" && len(args) > 1 && args[0] == "--json" && args[1] == f.failOn:
			return "", errors.New("cmux said no")
		case name == "cmux" && args[0] == "top":
			return realTop(t), nil
		case name == "cmux" && len(args) > 1 && args[1] == "new-surface":
			return f.made, nil
		}
		return "", nil
	}
}

func cmuxSession() Session {
	pid := int64(70018)
	return Session{ID: "c5d05701-0000-4000-8000-000000000001", Short: "c5d0", Alias: "mom", Running: true, PID: &pid}
}

func TestOpenBranchMakesATabInTheParentsPaneAndMovesItBesideIt(t *testing.T) {
	f := &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n", made: `{"pane_ref" : "pane:1000000000", "surface_ref" : "surface:1000000025", "type" : "terminal"}`}
	text, err := openBranch(context.Background(), cmuxSession(), "/Users/x/.claude/sitrep/bin/sitrep", f.run(t))
	if err != nil || text != "opened a branch of mom in a new tab" {
		t.Fatalf("%q %v", text, err)
	}
	w, ws, p := "window:1000000000", "workspace:1000000000", "pane:1000000000"
	want := [][]string{
		{"ps", "-A", "-o", "pid=,ppid=,command="},
		{"cmux", "top", "--all", "--processes", "--format", "tsv"},
		{"cmux", "focus-window", "--window", w},
		{"cmux", "select-workspace", "--workspace", ws, "--window", w},
		{"cmux", "focus-pane", "--pane", p, "--workspace", ws, "--window", w},
		{"cmux", "--json", "new-surface", "--window", w, "--workspace", ws, "--pane", p, "--command", "'/Users/x/.claude/sitrep/bin/sitrep' branch c5d05701-0000-4000-8000-000000000001", "--focus", "true"},
		{"cmux", "reorder-surface", "--surface", "surface:1000000025", "--after", "surface:1000000000", "--workspace", ws, "--window", w},
	}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("calls:\n%q\nwant\n%q", f.calls, want)
	}
}

func TestOpenBranchWithoutARefLeavesTheTabWhereItIs(t *testing.T) {
	for _, made := range []string{"", "OK", `{"surface_ref":"surface:1; rm -rf /"}`, `{"surface_ref":"pane:3"}`} {
		f := &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n", made: made}
		if _, err := openBranch(context.Background(), cmuxSession(), "/bin/sitrep", f.run(t)); err != nil {
			t.Errorf("%q: %v", made, err)
		}
		for _, c := range f.calls {
			if len(c) > 1 && c[1] == "reorder-surface" {
				t.Errorf("%q: reordered with no good ref: %q", made, c)
			}
		}
	}
}

func TestOpenBranchFailures(t *testing.T) {
	// no tab: a process cmux does not know
	f := &fakeCmux{psLines: "4242 1 claude\n"}
	s := cmuxSession()
	*s.PID = 4242
	if _, err := openBranch(context.Background(), s, "/bin/sitrep", f.run(t)); err == nil || !strings.Contains(err.Error(), "no tab of mom") {
		t.Errorf("no tab: %v", err)
	}
	// cmux refuses: the error says so, and no tab is made
	f = &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n", failOn: "top"}
	if _, err := openBranch(context.Background(), cmuxSession(), "/bin/sitrep", f.run(t)); err == nil {
		t.Error("a refusal is an error")
	}
	f = &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n", failOn: "new-surface"}
	if _, err := openBranch(context.Background(), cmuxSession(), "/bin/sitrep", f.run(t)); err == nil {
		t.Error("a failed new-surface is an error")
	}
	// a background session is found through its client
	f = &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n", made: `{"surface_ref":"surface:9"}`}
	bg := cmuxSession()
	bg.PID, bg.Background, bg.Clients = nil, true, []int{70018}
	if _, err := openBranch(context.Background(), bg, "/bin/sitrep", f.run(t)); err != nil {
		t.Errorf("background: %v", err)
	}
}

// branchModel is a dashboard inside cmux with the fixture loaded, the given env and program.
func branchModel(t *testing.T, inCmux bool, program string) model {
	m := loaded(t, tabCards)
	m.env = func() jumpEnv { return jumpEnv{Cmux: inCmux} }
	m.program = func() string { return program }
	return m
}

func TestBAsksAndThenOpensATab(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	x := *m.selected()
	m, cmd := press(t, m, "b")
	if m.ask == nil || m.ask.verb != "branch" || cmd != nil {
		t.Fatalf("b asks first: %+v", m.ask)
	}
	if out := ansi.Strip(m.View().Content); !strings.Contains(out, "start a branch of "+x.Label()+" in a new tab beside it?") {
		t.Errorf("the question shows:\n%s", out)
	}
	n, _ := press(t, m, "n")
	if n.ask != nil {
		t.Error("n cancels")
	}
	m, cmd = press(t, m, "y")
	if cmd == nil || !m.acting {
		t.Fatalf("y opens: %v %v", cmd, m.acting)
	}
	m2, _ := m.Update(branchMsg{id: x.ID, text: "opened a branch of " + x.Label() + " in a new tab"})
	if got := m2.(model).statusText(); got != "opened a branch of "+x.Label()+" in a new tab" || m2.(model).acting {
		t.Errorf("after: %q", got)
	}
	m3, _ := m.Update(branchMsg{id: x.ID, err: errors.New("cmux said no")})
	if got := m3.(model).statusText(); !strings.Contains(got, "copied the command, as cmux said no: '/x/sitrep' branch "+x.ID) {
		t.Errorf("a failure copies: %q", got)
	}
}

func TestBCopiesWhereNoTabCanBeOpened(t *testing.T) {
	for _, c := range []struct {
		name     string
		m        func() model
		why, cmd string
	}{
		{"read-only", func() model { m := branchModel(t, true, "/x/sitrep"); m.readOnly = true; return m }, "the dashboard is read-only", "'/x/sitrep' branch "},
		{"not in cmux", func() model { return branchModel(t, false, "/x/sitrep") }, "the dashboard is not inside cmux", "'/x/sitrep' branch "},
		{"a path no shell agrees on", func() model { return branchModel(t, true, "/x/it's/sitrep") }, "cannot be quoted", "sitrep branch "},
		{"no program", func() model { return branchModel(t, true, "") }, "cannot be quoted", "sitrep branch "},
	} {
		m := c.m()
		x := *m.selected()
		m, cmd := press(t, m, "b")
		if m.ask != nil || cmd == nil || !strings.Contains(m.statusText(), c.why) || !strings.Contains(m.statusText(), c.cmd+x.ID) {
			t.Errorf("%s: ask %+v, status %q", c.name, m.ask, m.statusText())
		}
	}
}

func TestTheQuestionLastsThroughARefreshAndShowsOnTheDetailView(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	m, _ = press(t, m, "v")
	x := *m.selected()
	m, _ = press(t, m, "b")
	if out := ansi.Strip(m.View().Content); !strings.Contains(out, "start a branch of "+x.Label()) {
		t.Errorf("the detail view shows the question:\n%s", out)
	}
	// a refresh that reorders the sessions leaves the question, and it is still about x
	snap := m.snap
	snap.Sessions = append([]Session{snap.Sessions[len(snap.Sessions)-1]}, snap.Sessions[:len(snap.Sessions)-1]...)
	next, _ := m.Update(snapMsg{snap: snap})
	m = next.(model)
	if m.ask == nil || m.ask.qid != x.ID || !strings.Contains(m.branchStatus(), x.Label()) {
		t.Fatalf("a refresh dropped or moved the question: %+v, %q", m.ask, m.statusText())
	}
	// a refresh in which the session has ended takes the question away, and says so
	ended := snap
	ended.Sessions = append([]Session(nil), snap.Sessions...)
	for i := range ended.Sessions {
		if ended.Sessions[i].ID == x.ID {
			ended.Sessions[i].Running = false
		}
	}
	next, _ = m.Update(snapMsg{snap: ended})
	if g := next.(model); g.ask != nil || !strings.Contains(g.statusText(), "the session is gone") {
		t.Errorf("ended: %+v %q", g.ask, g.statusText())
	}
}

func TestAFailedOpeningIsDrawnAsAnErrorAndATimeoutCopiesNothing(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	x := *m.selected()
	next, cmd := m.Update(branchMsg{id: x.ID, err: errors.New("cmux said no")})
	if g := next.(model); !g.statusIsError() || cmd == nil {
		t.Errorf("a failure is an error and copies: %v %v", g.statusIsError(), cmd)
	}
	next, cmd = m.Update(branchMsg{id: x.ID, err: errMaybeOpened})
	if g := next.(model); !g.statusIsError() || cmd != nil || !strings.Contains(g.statusText(), "may have opened") {
		t.Errorf("a timeout copies nothing: %q %v", g.statusText(), cmd)
	}
	slow := &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n"}
	run := func(ctx context.Context, name string, args ...string) (string, error) {
		if len(args) > 1 && args[1] == "new-surface" {
			<-ctx.Done()
			return "", ctx.Err()
		}
		return slow.run(t)(ctx, name, args...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := openBranch(ctx, cmuxSession(), "/bin/sitrep", run); !errors.Is(err, errMaybeOpened) {
		t.Errorf("a new-surface that runs out of time: %v", err)
	}
}

func TestQuotable(t *testing.T) {
	for p, want := range map[string]bool{"/a/b/sitrep": true, "/a b/sitrep": true, "/a'b/sitrep": false, `/a\b/sitrep`: false, "sitrep": false, "": false, "/a\nb": false, "/a\tb": false, "/a\x1bb": false, "/a\u202eb": false} {
		if quotable(p) != want {
			t.Errorf("quotable(%q) = %v", p, !want)
		}
	}
}
