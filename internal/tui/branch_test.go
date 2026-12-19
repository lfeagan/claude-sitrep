package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"errors"
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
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
			case inCmux && (m2.prompt == nil || m2.prompt.verb != "branch" || m2.prompt.qid != x.ID):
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
	text, err := openBranch(context.Background(), cmuxSession(), branchCommand("/Users/x/.claude/sitrep/bin/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true}, f.run(t))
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
		if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/bin/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true}, f.run(t)); err != nil {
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
	if _, err := openBranch(context.Background(), s, branchCommand("/bin/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true}, f.run(t)); err == nil || !strings.Contains(err.Error(), "no tab of mom") {
		t.Errorf("no tab: %v", err)
	}
	// cmux refuses: the error says so, and no tab is made
	f = &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n", failOn: "top"}
	if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/bin/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true}, f.run(t)); err == nil {
		t.Error("a refusal is an error")
	}
	f = &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n", failOn: "new-surface"}
	if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/bin/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true}, f.run(t)); err == nil {
		t.Error("a failed new-surface is an error")
	}
	// a background session is found through its client
	f = &fakeCmux{psLines: "70018 19568 claude\n19568 1 bash\n", made: `{"surface_ref":"surface:9"}`}
	bg := cmuxSession()
	bg.PID, bg.Background, bg.Clients = nil, true, []int{70018}
	if _, err := openBranch(context.Background(), bg, branchCommand("/bin/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true}, f.run(t)); err != nil {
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

func TestBTakesATopicAndThenOpensATab(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	x := *m.selected()
	m, cmd := press(t, m, "b")
	if m.prompt == nil || m.prompt.verb != "branch" || cmd != nil {
		t.Fatalf("b opens the topic line first: %+v", m.prompt)
	}
	if out := ansi.Strip(m.View().Content); !strings.Contains(out, "branch of "+x.Label()) {
		t.Errorf("the line shows:\n%s", out)
	}
	n, _ := press(t, m, "esc")
	if n.prompt != nil {
		t.Error("esc cancels")
	}
	for _, k := range []string{"w", "h", "y", "space", "$", "(", "x", ")"} {
		m, _ = press(t, m, k)
	}
	if m.prompt.text != "why $(x)" {
		t.Fatalf("typed %q", m.prompt.text)
	}
	m, cmd = press(t, m, "enter")
	if cmd == nil || !m.acting {
		t.Fatalf("enter opens: %v %v", cmd, m.acting)
	}
	m2, _ := m.Update(branchMsg{id: x.ID, text: "opened a branch of " + x.Label() + " in a new tab"})
	if got := m2.(model).statusText(); got != "opened a branch of "+x.Label()+" in a new tab" || m2.(model).acting {
		t.Errorf("after: %q", got)
	}
	m3, _ := m.Update(branchMsg{id: x.ID, topic: "why $(x)", err: errors.New("cmux said no")})
	if got := m3.(model).statusText(); !strings.Contains(got, "copied the command, as cmux said no: '/x/sitrep' branch "+x.ID+" --topic-hex 77687920242878") {
		t.Errorf("a failure copies, with the topic as hex: %q", got)
	}
}

func TestTheTopicReachesTheShellOnlyAsHex(t *testing.T) {
	line := branchCommand("/x/sitrep", "c5d0", "a'b\"$(rm -rf /);`x`")
	if want := "'/x/sitrep' branch c5d0 --topic-hex 6127622224287"; !strings.HasPrefix(line, want) {
		t.Errorf("%q", line)
	}
	if rest := line[len("'/x/sitrep' branch c5d0 --topic-hex "):]; strings.Trim(rest, "0123456789abcdef") != "" {
		t.Errorf("more than hex reaches the shell: %q", rest)
	}
	if branchCommand("/x/sitrep", "c5d0", "") != "'/x/sitrep' branch c5d0" {
		t.Error("no topic, no flag")
	}
}

func TestBCopiesWhereNoTabCanBeOpened(t *testing.T) {
	for _, c := range []struct {
		name     string
		m        func() model
		why, cmd string
	}{
		{"read-only", func() model { m := branchModel(t, true, "/x/sitrep"); m.readOnly = true; return m }, "the dashboard is read-only", "'/x/sitrep' branch "},
		{"not in cmux", func() model { return branchModel(t, false, "/x/sitrep") }, "no terminal here can open a tab", "'/x/sitrep' branch "},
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

func TestTheTopicLineLastsThroughARefreshAndShowsOnTheDetailView(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	m, _ = press(t, m, "v")
	x := *m.selected()
	m, _ = press(t, m, "b")
	if out := ansi.Strip(m.View().Content); !strings.Contains(out, "branch of "+x.Label()) {
		t.Errorf("the detail view shows the line:\n%s", out)
	}
	snap := m.snap
	snap.Sessions = append([]Session{snap.Sessions[len(snap.Sessions)-1]}, snap.Sessions[:len(snap.Sessions)-1]...)
	next, _ := m.Update(snapMsg{snap: snap})
	m = next.(model)
	if m.prompt == nil || m.prompt.qid != x.ID {
		t.Fatalf("a refresh dropped or moved the line: %+v", m.prompt)
	}
	// the session ended meanwhile: enter copies, and says why
	for i := range m.snap.Sessions {
		if m.snap.Sessions[i].ID == x.ID {
			m.snap.Sessions[i].Running = false
		}
	}
	if m, _ = press(t, m, "enter"); !strings.Contains(m.statusText(), "has ended") {
		t.Errorf("ended: %q", m.statusText())
	}
}

func TestAFailedOpeningIsDrawnAsAnErrorAndATimeoutCopiesNothing(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	x := *m.selected()
	next, cmd := m.Update(branchMsg{id: x.ID, err: errors.New("cmux said no")})
	if g := next.(model); !g.statusIsError() || cmd == nil {
		t.Errorf("a failure is an error and copies: %v %v", g.statusIsError(), cmd)
	}
	next, cmd = m.Update(branchMsg{id: x.ID, err: maybeOpened{"cmux"}})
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
	if _, err := openBranch(ctx, cmuxSession(), branchCommand("/bin/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true}, run); !errors.As(err, new(maybeOpened)) {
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

// script answers each call by the first words of its command line, and records every call.
type callScript struct {
	calls   [][]string
	answers map[string]string // "tmux list-panes" -> output
	fail    map[string]error
}

func (sc *callScript) run(_ context.Context, name string, args ...string) (string, error) {
	sc.calls = append(sc.calls, append([]string{name}, args...))
	key := name
	if len(args) > 0 {
		key += " " + args[0]
	}
	if err := sc.fail[key]; err != nil {
		return "", err
	}
	return sc.answers[key], nil
}

func TestOpenBranchInTmuxOpensAWindowAfterTheParentsAndTypesTheLine(t *testing.T) {
	sc := &callScript{answers: map[string]string{
		"ps -A":           "70018 19568 claude\n19568 1 bash\n",
		"tmux list-panes": "%3 19568 /dev/ttys004 $1 @7\n%4 555 /dev/ttys005 $1 @8\n",
		"tmux new-window": "%9\n",
	}}
	text, err := openBranch(context.Background(), cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Tmux: true, Cmux: true, ITerm: true}, sc.run)
	if err != nil || text != "opened a branch of mom in a new tab" {
		t.Fatalf("%q %v", text, err)
	}
	want := [][]string{
		{"ps", "-A", "-o", "pid=,ppid=,command="},
		{"tmux", "list-panes", "-a", "-F", listPanesFormat},
		{"tmux", "new-window", "-a", "-t", "$1:@7", "-P", "-F", "#{pane_id}"},
		{"tmux", "send-keys", "-t", "%9", "-l", "'/x/sitrep' branch c5d05701-0000-4000-8000-000000000001"},
		{"tmux", "send-keys", "-t", "%9", "Enter"},
		{"tmux", "switch-client", "-t", "$1"},
	}
	if !reflect.DeepEqual(sc.calls, want) {
		t.Errorf("calls:\n%q\nwant\n%q", sc.calls, want)
	}
	// a pane id that tmux should never print is not typed into
	sc = &callScript{answers: map[string]string{"ps -A": "70018 19568 claude\n", "tmux list-panes": "%3 19568 /dev/ttys004 $1 @7\n", "tmux new-window": "%9; rm -rf /\n"}}
	if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Tmux: true}, sc.run); err == nil || !strings.Contains(err.Error(), "gave no pane") {
		t.Errorf("a bad pane id: %v", err)
	}
	for _, c := range sc.calls {
		if c[0] == "tmux" && c[1] == "send-keys" {
			t.Errorf("typed into a bad pane: %q", c)
		}
	}
}

func TestOpenBranchInITermPassesTheTtyAndTheLineAsArguments(t *testing.T) {
	sc := &callScript{answers: map[string]string{"ps -A": "70018 1 claude\n", "ps -o": "ttys012\n", "osascript -e": "opened\n"}}
	if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{ITerm: true}, sc.run); err != nil {
		t.Fatal(err)
	}
	last := sc.calls[len(sc.calls)-1]
	if len(last) != 5 || last[0] != "osascript" || last[2] != itermBranch || last[3] != "/dev/ttys012" || last[4] != "'/x/sitrep' branch c5d05701-0000-4000-8000-000000000001" {
		t.Errorf("osascript call %q", last)
	}
	// macOS refuses: what to allow is said
	sc = &callScript{answers: map[string]string{"ps -A": "70018 1 claude\n", "ps -o": "ttys012\n"}, fail: map[string]error{"osascript -e": errors.New("execution error: Not authorized to send Apple events (-1743)")}}
	if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{ITerm: true}, sc.run); err == nil || !strings.Contains(err.Error(), "iTerm2") {
		t.Errorf("refused: %v", err)
	}
}

func TestACmuxThatRefusesPassesToITerm(t *testing.T) {
	sc := &callScript{answers: map[string]string{"ps -A": "70018 1 claude\n", "ps -o": "ttys012\n", "osascript -e": "opened\n"},
		fail: map[string]error{"cmux top": errors.New("Access denied - only processes started inside cmux can connect")}}
	if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true, ITerm: true}, sc.run); err != nil {
		t.Errorf("iTerm2 after cmux: %v", err)
	}
	// none shows the session: the last reason is said
	sc = &callScript{answers: map[string]string{"ps -A": "70018 1 claude\n", "ps -o": "ttys012\n", "osascript -e": "\n"},
		fail: map[string]error{"cmux top": errors.New("Access denied")}}
	if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Cmux: true, ITerm: true}, sc.run); err == nil || !strings.Contains(err.Error(), "Access denied") {
		t.Errorf("the last reason: %v", err)
	}
}

func TestBCopiesAtOnceWhereNoTabCanOpen(t *testing.T) {
	m := branchModel(t, false, "/x/sitrep")
	m.env = func() jumpEnv { return jumpEnv{ITerm: true} }
	m.run = (&callScript{answers: map[string]string{"ps -A": "/usr/sbin/cfprefsd\n/Applications/Utilities/Terminal.app/Contents/MacOS/Terminal\n"}}).run
	if m2, _ := press(t, m, "b"); m2.prompt != nil || !strings.Contains(m2.statusText(), "no terminal here can open a tab") {
		t.Errorf("no iTerm2 running: %+v %q", m2.ask, m2.statusText())
	}
	m.run = (&callScript{answers: map[string]string{"ps -A": "/Applications/iTerm.app/Contents/MacOS/iTerm2\n"}}).run
	if m2, _ := press(t, m, "b"); m2.prompt == nil {
		t.Errorf("iTerm2 running: b opens the topic line")
	}
	m = branchModel(t, true, "/x/sitrep")
	sel := m.selected()
	for i := range m.snap.Sessions {
		if m.snap.Sessions[i].ID == sel.ID {
			m.snap.Sessions[i].Background, m.snap.Sessions[i].Clients = true, nil
		}
	}
	if m2, _ := press(t, m, "b"); m2.prompt != nil || !strings.Contains(m2.statusText(), "no tab of") {
		t.Errorf("background with no client: %+v %q", m2.ask, m2.statusText())
	}
}

// TestOpenBranchInARealTmux drives a private tmux server: the parent runs in a window, and the Branch's line must run in a new window right
// after it, typed into a shell. Nothing of the user's own setup takes part: no ~/.tmux.conf (-f /dev/null), a home folder of its own, and
// /bin/sh, so that no rc file runs and the typed line lands in no history file of theirs.
func TestOpenBranchInARealTmux(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("no tmux")
	}
	dir, err := os.MkdirTemp("", "sitrep-tmux") // short: a socket path has a length limit
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	t.Setenv("TMUX_TMPDIR", dir)
	t.Setenv("TMUX", "")
	t.Setenv("HOME", dir)
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("ENV", "")
	t.Setenv("HISTFILE", filepath.Join(dir, "history"))
	ctx := context.Background()
	defer realRunner(ctx, "tmux", "kill-server")
	if _, err := realRunner(ctx, "tmux", "-f", "/dev/null", "new-session", "-d", "-s", "parent", "sleep 600"); err != nil {
		t.Fatal(err)
	}
	if _, err := realRunner(ctx, "tmux", "set-option", "-g", "default-shell", "/bin/sh"); err != nil {
		t.Fatal(err)
	}
	realRunner(ctx, "tmux", "new-window", "-t", "parent", "sleep 600") // a later window, which the Branch goes before
	out, _ := realRunner(ctx, "tmux", "list-panes", "-a", "-F", "#{pane_pid}")
	pid, _ := strconv.ParseInt(strings.Fields(out)[0], 10, 64)
	stand := filepath.Join(dir, "sitrep")
	os.WriteFile(stand, []byte("#!/bin/sh\necho \"$@\" > "+filepath.Join(dir, "ran")+"\n"), 0o700)
	s := Session{ID: "c5d05701-0000-4000-8000-000000000001", Short: "c5d0", Running: true, PID: &pid}
	if _, err := openBranch(ctx, s, branchCommand(stand, s.ID, ""), jumpEnv{Tmux: true}, realRunner); err != nil {
		t.Fatal(err)
	}
	var got []byte
	for i := 0; i < 50 && len(got) == 0; i++ {
		time.Sleep(100 * time.Millisecond)
		got, _ = os.ReadFile(filepath.Join(dir, "ran"))
	}
	if string(got) != "branch c5d05701-0000-4000-8000-000000000001\n" {
		t.Errorf("the line ran as %q", got)
	}
	order, _ := realRunner(ctx, "tmux", "list-windows", "-t", "parent", "-F", "#{window_index} #{pane_current_command}")
	if lines := strings.Split(strings.TrimSpace(order), "\n"); len(lines) != 3 || strings.HasSuffix(lines[1], "sleep") {
		t.Errorf("the new window is not right after the parent's:\n%s", order)
	}
}

func TestASlowTerminalMayHaveOpenedAndStopsTheTries(t *testing.T) {
	for _, c := range []struct {
		env  jumpEnv
		slow string // the call that waits out the time
		app  string
	}{
		{jumpEnv{Tmux: true, ITerm: true}, "tmux new-window", "tmux"},
		{jumpEnv{ITerm: true}, "osascript -e", "iTerm2"},
	} {
		sc := &callScript{answers: map[string]string{"ps -A": "70018 19568 claude\n19568 1 bash\n", "tmux list-panes": "%3 19568 /dev/ttys004 $1 @7\n", "ps -o": "ttys012\n"}}
		run := func(ctx context.Context, name string, args ...string) (string, error) {
			if name+" "+args[0] == c.slow {
				<-ctx.Done()
				return "", ctx.Err()
			}
			return sc.run(ctx, name, args...)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		_, err := openBranch(ctx, cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), c.env, run)
		cancel()
		var maybe maybeOpened
		if !errors.As(err, &maybe) || maybe.app != c.app {
			t.Errorf("%s: %v", c.slow, err)
		}
		for _, call := range sc.calls {
			if call[0] == "osascript" && c.app == "tmux" {
				t.Errorf("a maybe in tmux went on to iTerm2: %q", call)
			}
		}
	}
}

func TestAWindowThatCouldNotBeTypedIntoStopsTheTries(t *testing.T) {
	sc := &callScript{answers: map[string]string{"ps -A": "70018 19568 claude\n19568 1 bash\n", "tmux list-panes": "%3 19568 /dev/ttys004 $1 @7\n", "tmux new-window": "%9\n", "ps -o": "ttys012\n", "osascript -e": "opened\n"},
		fail: map[string]error{"tmux send-keys": errors.New("no such pane")}}
	_, err := openBranch(context.Background(), cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Tmux: true, ITerm: true}, sc.run)
	if !errors.As(err, new(halfOpened)) {
		t.Errorf("err %v", err)
	}
	for _, call := range sc.calls {
		if call[0] == "osascript" {
			t.Errorf("a second tab was tried: %q", call)
		}
	}
}

func TestTmuxWithoutThePanePassesToCmux(t *testing.T) {
	sc := &callScript{answers: map[string]string{"ps -A": "70018 19568 claude\n19568 1 bash\n", "tmux list-panes": "%3 4242 /dev/ttys004 $1 @7\n", "ps -o": "ttys999\n",
		"cmux top": realTop(t), "cmux --json": `{"surface_ref":"surface:9"}`}}
	if _, err := openBranch(context.Background(), cmuxSession(), branchCommand("/x/sitrep", "c5d05701-0000-4000-8000-000000000001", ""), jumpEnv{Tmux: true, Cmux: true}, sc.run); err != nil {
		t.Errorf("cmux after tmux: %v", err)
	}
	var tried []string
	for _, c := range sc.calls {
		tried = append(tried, c[0]+" "+c[1])
	}
	if got := strings.Join(tried, ","); !strings.Contains(got, "tmux list-panes") || !strings.Contains(got, "cmux --json") || strings.Contains(got, "tmux new-window") {
		t.Errorf("calls %s", got)
	}
}

func TestTheDetailNamesTheAgent(t *testing.T) {
	s := branchSnap(t)
	x := s.Sessions[1]
	x.AgentName = "unifi-6d"
	if out := strings.Join(detailLines(x, 80), "\n"); !strings.Contains(out, "Agent") || !strings.Contains(out, "unifi-6d") {
		t.Errorf("detail:\n%s", out)
	}
	x.AgentName = ""
	if out := strings.Join(detailLines(x, 80), "\n"); strings.Contains(out, "Agent") {
		t.Errorf("no name, no row:\n%s", out)
	}
}

func TestTheTopicLineTakesKeysAsTextAndPastesUpToItsLimit(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	m, _ = press(t, m, "b")
	for _, k := range []string{"?", "y", "n", "q", "x"} {
		m, _ = press(t, m, k)
	}
	if m.prompt == nil || m.prompt.text != "?ynqx" || m.help {
		t.Fatalf("keys are text in the line: %+v help %v", m.prompt, m.help)
	}
	next, _ := m.Update(tea.PasteMsg{Content: strings.Repeat("p", 200)})
	m = next.(model)
	if n := len([]rune(m.prompt.text)); n != state.MaxTopic {
		t.Errorf("a paste fills the line to %d, got %d", state.MaxTopic, n)
	}
	m.width = 40
	if got := ansi.Strip(m.branchStatus()); !strings.Contains(got, "ppp") || ansi.StringWidth(got) > 40 {
		t.Errorf("the field fits beside its label, and shows what is typed: %q", got)
	}
}

func TestEnterAfterTheParentWentAwayRefuses(t *testing.T) {
	m := branchModel(t, true, "/x/sitrep")
	x := *m.selected()
	m, _ = press(t, m, "b")
	var left []Session
	for _, s := range m.snap.Sessions {
		if s.ID != x.ID {
			left = append(left, s)
		}
	}
	m.snap.Sessions = left
	if m, _ = press(t, m, "enter"); !strings.Contains(m.statusText(), "the session is gone") || m.acting {
		t.Errorf("%q", m.statusText())
	}
}

func TestOpenNearPlacesATabBesideTheCallersOwnTab(t *testing.T) {
	// sitrep resume --crashed, run in the shell of a cmux tab, opens one tab for each session; each goes right after the caller's
	f := &fakeCmux{psLines: "80000 19568 sitrep resume --crashed\n19568 1 bash\n", made: `{"surface_ref":"surface:1000000025"}`}
	self := func([]proc) []int { return []int{80000} }
	for _, id := range []string{"aaaa0001", "bbbb0002"} {
		if err := openNear(context.Background(), "sitrep resume "+id, jumpEnv{Cmux: true}, f.run(t), self); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	var made, after []string
	for _, c := range f.calls {
		switch {
		case len(c) > 2 && c[2] == "new-surface":
			made = append(made, c[10])
		case len(c) > 1 && c[1] == "reorder-surface":
			after = append(after, c[5])
		}
	}
	if !reflect.DeepEqual(made, []string{"sitrep resume aaaa0001", "sitrep resume bbbb0002"}) || !reflect.DeepEqual(after, []string{"surface:1000000000", "surface:1000000000"}) {
		t.Errorf("made %q after %q", made, after)
	}
}

func TestOpenNearSaysWhenNoTerminalShowsTheProcess(t *testing.T) {
	self := func([]proc) []int { return []int{4242} }
	f := &fakeCmux{psLines: "4242 1 sitrep\n"}
	if err := openNear(context.Background(), "sitrep resume aaaa0001", jumpEnv{Cmux: true}, f.run(t), self); !errors.Is(err, ErrNoPlace) {
		t.Errorf("a process cmux does not know: %v", err)
	}
	if err := openNear(context.Background(), "sitrep resume aaaa0001", jumpEnv{}, f.run(t), self); !errors.Is(err, ErrNoPlace) {
		t.Errorf("no terminal to try: %v", err)
	}
	f = &fakeCmux{psLines: "80000 19568 sitrep\n19568 1 bash\n", failOn: "top"}
	if err := openNear(context.Background(), "sitrep resume aaaa0001", jumpEnv{Cmux: true}, f.run(t), self); err == nil || errors.Is(err, ErrNoPlace) || TabMayHaveOpened(err) {
		t.Errorf("a refusal names what failed: %v", err)
	}
	if !TabMayHaveOpened(maybeOpened{"cmux"}) || TabMayHaveOpened(ErrNoPlace) {
		t.Error("TabMayHaveOpened")
	}
}
