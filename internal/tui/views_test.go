package tui

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// golden compares got with testdata/<name>.golden, or rewrites it with -update.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden file %s (run go test -update): %v", path, err)
	}
	if strings.TrimRight(string(want), "\n") != got {
		t.Errorf("%s differs from the golden file; run go test -update and review the diff\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
	}
}

func opts(w, h int) viewOpts { return viewOpts{Width: w, Height: h, Theme: plainTheme()} }

func TestCardsGolden(t *testing.T) {
	s := loadFixture(t)
	golden(t, "cards_80x40", render(s, tabCards, "", opts(80, 40)))
	golden(t, "cards_48x40", render(s, tabCards, "", opts(48, 40)))
	golden(t, "cards_80x14_cut", render(s, tabCards, "", opts(80, 14)))
	o := opts(80, 40)
	o.ShowEnded = true
	golden(t, "cards_80x40_all", render(s, tabCards, "", o))
}

func TestTopGolden(t *testing.T) {
	s := loadFixture(t)
	golden(t, "table_80x12", render(s, tabTable, "", opts(80, 12)))
	golden(t, "table_50x12", render(s, tabTable, "", opts(50, 12)))
	o := opts(80, 12)
	o.ShowEnded = true
	golden(t, "table_80x12_all", render(s, tabTable, "", o))
}

func TestErrorShowsInStatusBar(t *testing.T) {
	s := loadFixture(t)
	out := render(s, tabCards, "error: sitrep took longer than 5s (showing data from 12s ago)", opts(100, 20))
	lines := strings.Split(out, "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, "showing data from 12s ago") {
		t.Errorf("the status bar should carry the error, got %q", last)
	}
	if !strings.Contains(out, "timescaledb") {
		t.Errorf("the last good data must stay on screen")
	}
}

// Whatever the size, no line may be wider than the screen, nor the frame taller.
func TestFramesFit(t *testing.T) {
	s := loadFixture(t)
	for _, tab := range []int{tabCards, tabTable} {
		for _, w := range []int{20, 30, 40, 60, 80, 120} {
			for _, h := range []int{5, 8, 12, 30} {
				for _, ended := range []bool{false, true} {
					o := opts(w, h)
					o.ShowEnded = ended
					out := render(s, tab, "", o)
					lines := strings.Split(out, "\n")
					if len(lines) > h {
						t.Errorf("tab %d %dx%d ended=%v: %d lines", tab, w, h, ended, len(lines))
					}
					for _, l := range lines {
						if ansi.StringWidth(l) > w {
							t.Errorf("tab %d %dx%d ended=%v: line wider than the screen (%d): %q", tab, w, h, ended, ansi.StringWidth(l), l)
						}
					}
				}
			}
		}
	}
}

func TestPlainThemeHasNoEscapes(t *testing.T) {
	out := render(loadFixture(t), tabCards, "", opts(80, 40))
	if strings.ContainsRune(out, 0x1b) {
		t.Errorf("the plain theme must not emit escape codes")
	}
}

func TestStyledMatchesPlainText(t *testing.T) {
	s := loadFixture(t)
	styled := viewOpts{Width: 80, Height: 40, Theme: newTheme(true, "48;5;238"), NoColor: true} // with color, a recent card has a bar and with none a ·
	got := render(s, tabCards, "", styled)
	if !strings.ContainsRune(got, 0x1b) {
		t.Fatalf("a styled frame should have escape codes")
	}
	var plain []string
	for _, l := range strings.Split(ansi.Strip(got), "\n") {
		plain = append(plain, strings.TrimRight(l, " "))
	}
	want := strings.Split(render(s, tabCards, "", opts(80, 40)), "\n")
	for i := range want {
		want[i] = strings.TrimRight(want[i], " ")
	}
	// the tab labels differ (brackets against padding), so compare from the rule down
	if strings.Join(plain[1:], "\n") != strings.Join(want[1:], "\n") {
		t.Errorf("color must only add style, not change the text")
	}
}

func TestHighlightOnlyForRecentRunning(t *testing.T) {
	s := loadFixture(t)
	th := newTheme(true, "48;5;238")
	lines := strings.Split(render(s, tabCards, "", viewOpts{Width: 60, Height: 0, Theme: th}), "\n")
	var recent, other int
	for _, l := range lines {
		if strings.Contains(l, sgrOf(th.Recent)+"┃") {
			recent++
		} else if strings.Contains(ansi.Strip(l), "idle?") || strings.Contains(ansi.Strip(l), "waiting 3m") {
			other++
		}
	}
	if recent == 0 {
		t.Errorf("the recent session should have its bar")
	}
	if other == 0 {
		t.Errorf("the other sessions should be drawn without it")
	}
}

func TestWrapText(t *testing.T) {
	if got := wrapText("alpha beta gamma delta", 11, 5); len(got) != 2 || got[0] != "alpha beta" {
		t.Errorf("simple wrap: %q", got)
	}
	got := wrapText(strings.Repeat("word ", 40), 20, 2)
	if len(got) != 2 || !strings.HasSuffix(got[1], "…") {
		t.Errorf("an overlong text keeps maxLines lines and ends in an ellipsis: %q", got)
	}
	for _, l := range wrapText("日本語のテキストが長い場合の折り返し", 10, 4) {
		if ansi.StringWidth(l) > 10 {
			t.Errorf("wide characters must count as two columns: %q (%d)", l, ansi.StringWidth(l))
		}
	}
	if got := wrapText("", 10, 3); len(got) != 1 || got[0] != "" {
		t.Errorf("empty text is one empty line: %q", got)
	}
	if got := wrapText(strings.Repeat("x", 50), 10, 9); len(got) != 5 {
		t.Errorf("a long word is broken: %q", got)
	}
}

func TestBgFromSGR(t *testing.T) {
	for in, ok := range map[string]bool{
		"48;5;238": true, "48;2;10;20;30": true, "44": true, "104": true,
		"": false, "x": false, "38;5;1": false, "48;5": false, "48;5;999": false, "1;2;3;4;5;6": false,
	} {
		if _, got := bgFromSGR(in); got != ok {
			t.Errorf("bgFromSGR(%q) ok = %v, want %v", in, got, ok)
		}
	}
}

func TestStatusBarKeepsTheKeysAt80Columns(t *testing.T) {
	s := loadFixture(t)
	lines := strings.Split(render(s, tabCards, "", opts(80, 20)), "\n")
	first, last := lines[0], lines[len(lines)-1]
	if !strings.Contains(first, "● 1 needs you") || !strings.Contains(last, "x exit") {
		t.Errorf("the top row should show who needs you and the bottom row the keys: %q, %q", first, last)
	}
}

func TestSummaryCounts(t *testing.T) {
	s := loadFixture(t)
	if got := shortSummary(s); !strings.HasPrefix(got, "● 1 needs you   3 running, 2 ended") {
		t.Errorf("the top row has the counts: %q", got)
	}
	if got := fitCluster(clusterItems(s, tabTable, 0), 1<<30); !strings.Contains(got, "inbox 3") {
		t.Errorf("the Table and the Wall have the inbox in the top row: %q", got)
	}
	if got := shortSummary(s); strings.Contains(got, "inbox") {
		t.Errorf("the Cards have a block for the inbox, and do not say it twice: %q", got)
	}
}

func TestTinyScreensNeverOverflow(t *testing.T) {
	s := loadFixture(t)
	for _, tab := range []int{tabCards, tabTable} {
		for w := 1; w <= 16; w++ {
			for h := 1; h <= 5; h++ {
				lines := strings.Split(render(s, tab, "", opts(w, h)), "\n")
				if len(lines) > h {
					t.Errorf("tab %d %dx%d: %d lines", tab, w, h, len(lines))
				}
				for _, l := range lines {
					if ansi.StringWidth(l) > w {
						t.Errorf("tab %d %dx%d: line wider than the screen: %q", tab, w, h, l)
					}
				}
			}
		}
	}
}

func TestHighlightClipsInsteadOfWrapping(t *testing.T) {
	o := viewOpts{Width: 20, Theme: newTheme(true, "48;5;238")}
	got := paint([]string{strings.Repeat("wide ", 20), "short"}, o.Theme.Hot, o.Width)
	for _, l := range got {
		if strings.Contains(l, "\n") || ansi.StringWidth(l) > 20 {
			t.Errorf("a highlighted line must be clipped to the width, not wrapped: %q", l)
		}
	}
}

func TestNeedsInputIsMarkedAndColored(t *testing.T) {
	s := loadFixture(t)
	if !s.Sessions[2].NeedsInput || s.Sessions[0].NeedsInput {
		t.Fatalf("the fixture's waiting session needs input, the working one does not")
	}
	plain := render(s, tabCards, "", opts(80, 40))
	if strings.Count(plain, "● waiting 3m") != 1 || strings.Contains(plain, "● working") {
		t.Errorf("only the waiting session carries the marker:\n%s", plain)
	}
	top := render(s, tabTable, "", opts(80, 12))
	if !strings.Contains(top, "● waiting 3m") {
		t.Errorf("the Table tab marks it too:\n%s", top)
	}
	th := newTheme(true, "48;5;238")
	var needLines, recentLines int
	for _, l := range strings.Split(render(s, tabCards, "", viewOpts{Width: 80, Height: 0, Theme: th}), "\n") {
		if strings.Contains(l, sgrOf(th.Need)+"┃") {
			needLines++
		}
		if strings.Contains(l, sgrOf(th.Recent)+"┃") {
			recentLines++
		}
	}
	if needLines < 2 || recentLines == 0 { // the bar runs down the whole card
		t.Errorf("both bars should appear: needs you %d, recent %d", needLines, recentLines)
	}
}

func TestSummaryLeavesOutCountsOfZero(t *testing.T) {
	if top := shortSummary(Snapshot{}); top != "0 running" {
		t.Errorf("empty: %q", top)
	}
	s := Snapshot{Sessions: []Session{{ID: "a", Running: true, State: "working"}}}
	if top := shortSummary(s); top != "1 running" {
		t.Errorf("one working: %q", top)
	}
}

func TestNeedsInputBeatsRecentActivity(t *testing.T) {
	s := loadFixture(t)
	s.Sessions[2].Highlight = true // recent as well as waiting
	th := newTheme(true, "48;5;238")
	found := false
	for _, l := range strings.Split(render(s, tabCards, "", viewOpts{Width: 80, Height: 0, Theme: th}), "\n") {
		if strings.Contains(ansi.Strip(l), "● waiting 3m") {
			found = true
			if !strings.HasPrefix(l, sgrOf(th.Need)+"┏") || strings.Contains(l, sgrOf(th.Recent)) {
				t.Errorf("a waiting session shows the attention color even when it is recent: %q", l)
			}
		}
	}
	if !found {
		t.Fatal("the session is not on screen")
	}
}

func TestAFadedSessionKeepsItsMarkerAndAWeakerColor(t *testing.T) {
	s := loadFixture(t)
	s.Sessions[2].AttnFaded = true
	th := newTheme(true, "48;5;238")
	found := false
	for _, l := range strings.Split(render(s, tabCards, "", viewOpts{Width: 80, Height: 0, Theme: th}), "\n") {
		if strings.Contains(ansi.Strip(l), "● waiting 3m") {
			found = true
			if !strings.HasPrefix(l, sgrOf(th.Fade)+"┏") || strings.Contains(l, sgrOf(th.Need)) {
				t.Errorf("a faded session has the weaker bar and no colored state, not the full one: %q", l)
			}
		}
	}
	if !found {
		t.Fatal("the session is not on screen")
	}
	if got := render(s, tabCards, "", opts(80, 40)); strings.Count(got, "● waiting 3m") != 1 {
		t.Errorf("the marker stays:\n%s", got)
	}
	if needYou(s) != 1 {
		t.Errorf("it still counts as needing you: %d", needYou(s))
	}
}

func TestEndedSessionsNeverNeedYou(t *testing.T) {
	s := loadFixture(t)
	s.Sessions[3].NeedsInput = true // an ended session, which the shell would never flag
	o := opts(80, 40)
	o.ShowEnded = true
	if got := render(s, tabCards, "", o); strings.Contains(got, "● ended") {
		t.Errorf("an ended session must not be marked:\n%s", got)
	}
	if needYou(s) != 1 {
		t.Errorf("only running sessions count: %d", needYou(s))
	}
}

func ids(list []Session) string {
	var out []string
	for _, x := range list {
		out = append(out, x.Short)
	}
	return strings.Join(out, " ")
}

func TestSortOrders(t *testing.T) {
	list, _ := shown(loadFixture(t), false)
	if got := ids(list); got != "15f1 2cd8 b1fb" {
		t.Fatalf("the fixture order is activity order: %s", got)
	}
	for _, c := range []struct {
		by   int
		want string
	}{
		{sortActivity, "15f1 2cd8 b1fb"},
		{sortState, "b1fb 15f1 2cd8"}, // needs you, then working, then idle
		{sortDir, "15f1 2cd8 b1fb"},   // claude-sitrep, savannah..., timescaledb...
		{sortQueue, "15f1 b1fb 2cd8"}, // 7 items, 1 item, empty
	} {
		if got := ids(sorted(list, c.by)); got != c.want {
			t.Errorf("sort %s: got %s, want %s", sortNames[c.by], got, c.want)
		}
	}
	if ids(list) != "15f1 2cd8 b1fb" {
		t.Errorf("sorting must not change the caller's slice")
	}
}

func TestSortByNameKeepsNamedSessionsFirst(t *testing.T) {
	list := []Session{
		{Short: "u1", Dir: "Beta"}, {Short: "n1", Alias: "zed", Dir: "a"}, {Short: "u2", Dir: "alpha"},
		{Short: "n2", Alias: "Mid", Dir: "z"}, {Short: "n3", Alias: "alpha", Dir: "m"}, {Short: "u3", Dir: "alpha"},
	}
	if got := ids(sorted(list, sortName)); got != "n3 n2 n1 u2 u3 u1" {
		t.Errorf("named by name (ignoring case), then the unnamed by directory, ties as sitrep sent them: %s", got)
	}
}

func TestSortTiesGoOnToTheNextKey(t *testing.T) {
	list := []Session{
		{Short: "u1", Dir: "api"}, {Short: "n1", Alias: "zed", Dir: "api"}, {Short: "n2", Alias: "Amy", Dir: "api"},
		{Short: "u2", Dir: "api"}, {Short: "u3", Dir: "web"}, {Short: "n3", Alias: "bob", Dir: "web"},
	}
	// one directory: the named by name, then the others as sitrep sent them
	if got := ids(sorted(list, sortDir)); got != "n2 n1 u1 u2 n3 u3" {
		t.Errorf("directory: %s", got)
	}
	for i := range list {
		list[i].Queue.Count = 1
	}
	list[0].Queue.Count = 3 // u1
	if got := ids(sorted(list, sortQueue)); got != "u1 n1 n2 u2 u3 n3" {
		t.Errorf("queue size, then directory, then as sent: %s", got)
	}
	if got := ids(sorted(list, sortName)); got != "n2 n3 n1 u1 u2 u3" {
		t.Errorf("name, then directory: %s", got)
	}
}

func TestSortTiesKeepSitrepOrder(t *testing.T) {
	list := []Session{{Short: "aaaa", Dir: "x"}, {Short: "bbbb", Dir: "x"}, {Short: "cccc", Dir: "x"}}
	for by := 0; by < sortCount; by++ {
		if got := ids(sorted(list, by)); got != "aaaa bbbb cccc" {
			t.Errorf("sort %s reshuffled equal rows: %s", sortNames[by], got)
		}
	}
}

func TestTopNamesItsSort(t *testing.T) {
	s := loadFixture(t)
	for by := 0; by < sortCount; by++ {
		o := opts(100, 12)
		o.Sort = by
		if got := render(s, tabTable, "", o); !strings.Contains(got, "sort: "+sortNames[by]) {
			t.Errorf("the Table view should say it is sorted by %s:\n%s", sortNames[by], got)
		}
	}
	o := opts(80, 12)
	o.Sort = sortState
	golden(t, "table_80x12_by_state", render(s, tabTable, "", o))
	if got := render(s, tabCards, "", opts(100, 40)); strings.Contains(got, "sort:") {
		t.Errorf("the Cards view has no sort")
	}
}

func TestStatusBarHints(t *testing.T) {
	last := func(w int) string {
		lines := strings.Split(render(loadFixture(t), tabCards, "", opts(w, 20)), "\n")
		return lines[len(lines)-1]
	}
	first := strings.Split(render(loadFixture(t), tabCards, "", opts(80, 20)), "\n")[0]
	if !strings.Contains(first, "● 1 needs you") || !strings.Contains(first, "3 running, 2 ended") || !strings.Contains(first, "4 stranded (p)") {
		t.Errorf("at 80 columns the top row has who needs you, the counts and the stranded items: %q", first)
	}
	if got := last(80); !strings.Contains(got, "x exit") || !strings.Contains(got, "enter jump") || !strings.Contains(got, "? help") {
		t.Errorf("at 80 columns the bottom row has the keys, which it has the room for now: %q", got)
	}
	if got := last(100); !strings.Contains(got, "s sort") {
		t.Errorf("with room, the Cards bar has the sort: %q", got)
	}
	top := strings.Split(render(loadFixture(t), tabTable, "", opts(100, 20)), "\n")
	if got := top[len(top)-1]; !strings.Contains(got, "s sort") || !strings.Contains(got, "? help") {
		t.Errorf("the Table bar has the sort: %q", got)
	}
}

func TestFooterHintsDropFromTheEndAndKeepTheHelp(t *testing.T) {
	hints := []string{"q quit", "enter jump", "/ filter", "n name", "? help"}
	for w, want := range map[int]string{60: " q quit  enter jump  / filter  n name  ? help ", 30: " q quit  enter jump  ? help ", 20: " q quit  ? help ", 12: " ? help ", 8: " ? help ", 6: ""} {
		if got := fitHints(hints, w); got != want {
			t.Errorf("width %d: %q, want %q", w, got, want)
		}
	}
	for _, tab := range []int{tabCards, tabTable} {
		for w := 1; w <= 120; w++ {
			last := func(out string) string { l := strings.Split(out, "\n"); return l[len(l)-1] }
			if got := last(render(loadFixture(t), tab, "", opts(w, 12))); ansi.StringWidth(got) > w {
				t.Fatalf("tab %d width %d: the bar is %d wide: %q", tab, w, ansi.StringWidth(got), got)
			}
		}
	}
}

func TestHelpScreen(t *testing.T) {
	out := helpScreen(80, 60, false, 0, plainTheme())
	for _, want := range []string{"Keys", "switch tab", "ended sessions", "sort of the sessions", "refresh", "exit", "Cards", "Table ", "pink-red", "gray", "any key closes"} {
		if !strings.Contains(out, want) {
			t.Errorf("the help should mention %q", want)
		}
	}
	golden(t, "help_80x60", out)
	for w := 1; w <= 100; w += 7 {
		for h := 1; h <= 40; h += 3 {
			lines := strings.Split(helpScreen(w, h, false, 0, plainTheme()), "\n")
			if len(lines) > h {
				t.Errorf("help %dx%d has %d lines", w, h, len(lines))
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > w {
					t.Errorf("help %dx%d: a line is wider than the screen: %q", w, h, l)
				}
			}
		}
	}
}

func TestVisibleIDsFollowTheTab(t *testing.T) {
	s := loadFixture(t)
	if got := strings.Join(visibleIDs(s, tabCards, false, sortState, ""), " "); !strings.HasPrefix(got, "b1fb") {
		t.Errorf("Cards ignores the sort and uses the Wall's order, needs you first: %s", got)
	}
	if got := visibleIDs(s, tabTable, false, sortState, ""); len(got) != 3 || !strings.HasPrefix(got[0], "b1fb") {
		t.Errorf("Table follows the sort: %v", got)
	}
	if got := visibleIDs(s, tabCards, true, sortActivity, ""); len(got) != 4 {
		t.Errorf("ended sessions appear when asked for: %v", got)
	}
}

func TestSelectionMarker(t *testing.T) {
	s := loadFixture(t)
	o := opts(80, 40)
	o.Sel = s.Sessions[2].ID
	for _, tab := range []int{tabCards, tabTable} {
		out := render(s, tab, "", o)
		if strings.Count(out, "▶ ") != 1 {
			t.Fatalf("tab %d: exactly one marker:\n%s", tab, out)
		}
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "▶ ") && !strings.Contains(l, "b1fb") {
				t.Errorf("tab %d: the marker is on the wrong row: %q", tab, l)
			}
		}
	}
	o.Sel = ""
	if strings.Contains(render(s, tabCards, "", o), "▶") {
		t.Errorf("no selection, no marker")
	}
	o.Sel, o.Width = s.Sessions[2].ID, 19
	if strings.Contains(render(s, tabTable, "", o), "▶") {
		t.Errorf("a narrow screen has no gutter")
	}
	golden(t, "cards_80x40_sel", render(s, tabCards, "", viewOpts{Width: 80, Height: 40, Sel: s.Sessions[1].ID, Theme: plainTheme()}))
	golden(t, "table_80x12_sel", render(s, tabTable, "", viewOpts{Width: 80, Height: 12, Sel: s.Sessions[1].ID, Theme: plainTheme()}))
}

func TestScrollingKeepsTheSelectionOnScreen(t *testing.T) {
	s := loadFixture(t)
	for _, tab := range []int{tabCards, tabTable} {
		minH := 10 // below this the chrome, the footers and one block cannot all fit
		if tab == tabTable {
			minH = 7
		}
		for _, sess := range s.Sessions[:3] {
			for h := minH; h <= 30; h++ {
				o := viewOpts{Width: 80, Height: h, Sel: sess.ID, Theme: plainTheme()}
				out := render(s, tab, "", o)
				if !strings.Contains(out, "▶ "+sess.Short) && !strings.Contains(out, "▶·"+sess.Short) { // a recent card has a · where the space is, without color
					t.Errorf("tab %d height %d: the selected session %s is not on screen:\n%s", tab, h, sess.Short, out)
				}
			}
		}
	}
	// the last session, in a short Cards frame: blocks above are scrolled off and counted
	o := viewOpts{Width: 80, Height: 15, Sel: s.Sessions[1].ID, Theme: plainTheme()}
	out := render(s, tabCards, "", o)
	if !strings.Contains(out, "+2 above") && !strings.Contains(out, "+1 above") {
		t.Errorf("scrolled-off blocks are counted:\n%s", out)
	}
	golden(t, "cards_80x15_scrolled", out)
}

func TestAliasInTheDashboard(t *testing.T) {
	s := loadFixture(t)
	if len(s.Sessions) < 2 {
		t.Fatal("the fixture needs two sessions")
	}
	s.Sessions[0].Alias = "sitrep"
	s.Sessions[1].Alias = "a-name-that-is-much-too-long"
	for _, tab := range []int{tabCards, tabTable} {
		for _, w := range []int{20, 40, 80, 120} {
			o := opts(w, 40)
			o.ShowEnded = true
			out := render(s, tab, "", o)
			for _, l := range strings.Split(out, "\n") {
				if ansi.StringWidth(l) > w {
					t.Errorf("tab %d width %d: wide line %q", tab, w, l)
				}
			}
			if w >= 80 && (!strings.Contains(out, "sitrep (15f1)") || !strings.Contains(out, "a-name-that… (2cd8)")) {
				t.Errorf("tab %d: the labels are not shown\n%s", tab, out)
			}
		}
	}
	// the column does not move while a filter is typed: it is as wide as the whole snapshot needs
	if w := idWidth(s); w != maxLabelWidth {
		t.Errorf("width %d", w)
	}
	only := render(s, tabTable, strings.ToLower(s.Sessions[0].ID[:4]), opts(80, 40))
	if !strings.Contains(only, "ID"+strings.Repeat(" ", 19)) {
		t.Errorf("the column narrowed with a filter:\n%s", only)
	}
	// the filter finds an alias
	if !matches(s.Sessions[0], "sitrep") || matches(s.Sessions[1], "sitrep") {
		t.Error("the filter does not search the alias")
	}
	s.Sessions[0].Alias = ""
	if w := idWidth(s); w != maxLabelWidth {
		t.Errorf("width %d", w)
	}
}

func TestHostileAliasIsDroppedOnDecode(t *testing.T) {
	doc := `{"version":1,"generated":1,"registry":"ok","settings":{},"hidden":{},"inbox":{"count":0,"items":[]},"sessions":[
	 {"id":"a1","short":"a1","alias":"ok-name","queue":{"count":0,"items":[]}},
	 {"id":"a2","short":"a2","alias":"bad\u001b[31m","queue":{"count":0,"items":[]}},
	 {"id":"a3","short":"a3","alias":"Upper","queue":{"count":0,"items":[]}},
	 {"id":"a4","short":"a4","alias":"x‮y","queue":{"count":0,"items":[]}},
	 {"id":"a5","short":"a5","alias":"inbox","queue":{"count":0,"items":[]}}]}`
	s, err := decode(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, x := range s.Sessions {
		got = append(got, x.Label())
	}
	if strings.Join(got, ",") != "ok-name,a2,a3,a4,a5" {
		t.Errorf("labels %v", got)
	}
}

func TestTheSelectionIsAnArrowAndARail(t *testing.T) {
	s := loadFixture(t)
	o := viewOpts{Width: 80, Height: 40, Theme: newTheme(true, "48;5;238"), Sel: s.Sessions[0].ID}
	lines := strings.Split(render(s, tabCards, "", o), "\n")
	rail, first := 0, -1
	for i, l := range lines {
		cols := []rune(ansi.Strip(l)) // the mark, the selection, a space
		switch {
		case len(cols) > 2 && cols[1] == '▶':
			first = i
		case len(cols) > 2 && cols[1] == '│':
			rail++
		}
	}
	if first < 0 || rail < 3 {
		t.Errorf("the selected block has %d rail lines, arrow at %d:\n%s", rail, first, strings.Join(lines, "\n"))
	}
	if !strings.Contains(ansi.Strip(lines[first]), s.Sessions[0].Short) {
		t.Errorf("the arrow is not on the session row: %q", ansi.Strip(lines[first]))
	}
}

func TestContextColumn(t *testing.T) {
	s := loadFixture(t)
	o := opts(100, 20)
	for want, x := range map[string]Context{"62%": {UsedPercent: 37.5, Window: 1}, "100%": {UsedPercent: 0, Window: 1}, "20%": {UsedPercent: 80, Window: 1}, "21%": {UsedPercent: 78.2, Window: 1}, "!10%": {UsedPercent: 90, Window: 1}, "!9%": {UsedPercent: 90.1, Window: 1}, "!0%": {UsedPercent: 100, Window: 1}} {
		x := x
		sess := Session{Running: true, Context: &x}
		if got := strings.TrimSpace(ansi.Strip(ctxCell(sess, o))); got != want {
			t.Errorf("%+v: %q, want %q", x, got, want)
		}
	}
	for name, sess := range map[string]Session{"no record": {Running: true}, "ended": {Running: false, Context: &Context{UsedPercent: 5, Window: 1}}} {
		if got := strings.TrimSpace(ctxCell(sess, o)); got != "-" {
			t.Errorf("%s: %q", name, got)
		}
	}
	for _, w := range []int{80, 100, 120} {
		top := render(s, tabTable, "", opts(w, 12))
		if !strings.Contains(top, "CTX") || !strings.Contains(top, "62%") || !strings.Contains(top, "!6%") {
			t.Errorf("width %d: the column and its values are drawn:\n%s", w, top)
		}
	}
	if w := ansi.StringWidth(ctxCell(Session{Running: true, Context: &Context{UsedPercent: 0}}, o)); w != ctxWidth {
		t.Errorf("width %d", w)
	}
}

func TestContextColumnDropsByTheRoomNowHas(t *testing.T) {
	s := loadFixture(t)
	for w := 1; w <= 140; w++ {
		top := render(s, tabTable, "", opts(w, 12))
		for _, l := range strings.Split(top, "\n") {
			if ansi.StringWidth(l) > w {
				t.Fatalf("width %d: a line is %d wide: %q", w, ansi.StringWidth(l), l)
			}
		}
		// when the column is there, the text of NOW keeps its room
		for _, l := range strings.Split(top, "\n") {
			if strings.Contains(l, "15f1") && strings.Contains(l, "62%") {
				i := strings.Index(l, "62%") + len("62%") + 2
				if room := w - ansi.StringWidth(l[:i]); room < minNow {
					t.Errorf("width %d: NOW has %d columns: %q", w, room, l)
				}
			}
		}
	}
	if top := render(s, tabTable, "", opts(50, 12)); strings.Contains(top, "CTX") {
		t.Errorf("a narrow screen has no CTX column:\n%s", top)
	}
	if top := render(s, tabTable, "", opts(80, 12)); !strings.Contains(top, "CTX") {
		t.Errorf("80 columns has it:\n%s", top)
	}
	// the column appears, and disappears, with a change of width: both are exercised
	seen := map[bool]bool{}
	for w := 40; w <= 120; w++ {
		seen[strings.Contains(render(s, tabTable, "", opts(w, 12)), "CTX")] = true
	}
	if !seen[true] || !seen[false] {
		t.Errorf("the sweep must cross the threshold: %v", seen)
	}
}

func TestContextBoldNeverInsideAColoredRow(t *testing.T) {
	th := newTheme(true, "48;5;238")
	o := viewOpts{Width: 100, Height: 20, Theme: th}
	low := &Context{UsedPercent: 85, Window: 1} // 15% left: bold
	plainRow := Session{Running: true, Context: low}
	if got := ctxCell(plainRow, o); !strings.Contains(got, "\x1b[1m") {
		t.Errorf("a plain row gets bold: %q", got)
	}
	for name, x := range map[string]Session{"needs you": {Running: true, NeedsInput: true, Context: low}, "recent": {Running: true, Highlight: true, Context: low}} {
		if got := ctxCell(x, o); strings.Contains(got, "\x1b") {
			t.Errorf("%s: a style inside a colored row would end its color: %q", name, got)
		}
	}
	ok := &Context{UsedPercent: 50, Window: 1}
	if got := ctxCell(Session{Running: true, Context: ok}, o); strings.Contains(got, "\x1b") {
		t.Errorf("no bold above 20%%: %q", got)
	}
	// the plain theme has no style, and the marker is still there
	if got := ctxCell(Session{Running: true, Context: &Context{UsedPercent: 95, Window: 1}}, opts(100, 20)); strings.TrimSpace(got) != "!5%" {
		t.Errorf("plain: %q", got)
	}
}

func TestContextAgeComesFromTheDocumentsOwnTime(t *testing.T) {
	doc := `{"version":1,"generated":2000,"registry":"ok","settings":{},"hidden":{},"inbox":{"count":0,"items":[]},"sessions":[
	 {"id":"a1","short":"a1","running":true,"queue":{"count":0,"items":[]},"context":{"used_percent":40,"window":200000,"tokens":80000,"at":1940}},
	 {"id":"a2","short":"a2","running":true,"queue":{"count":0,"items":[]},"context":{"used_percent":40,"window":200000,"tokens":80000,"at":5000}},
	 {"id":"a3","short":"a3","running":true,"queue":{"count":0,"items":[]},"context":{"used_percent":40,"window":200000,"tokens":80000,"at":0}}]}`
	s, err := decode(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	var ages []int64
	for _, x := range s.Sessions {
		ages = append(ages, x.Context.Age)
	}
	if want := []int64{60, 0, 0}; !reflect.DeepEqual(ages, want) { // a time after the listing's own (a clock that moved) is 0, not negative
		t.Errorf("ages %v, want %v", ages, want)
	}
}

func TestContextOfTheDocumentIsChecked(t *testing.T) {
	doc := `{"version":1,"generated":1,"registry":"ok","settings":{},"hidden":{},"inbox":{"count":0,"items":[]},"sessions":[
	 {"id":"a1","short":"a1","running":true,"queue":{"count":0,"items":[]},"context":{"used_percent":40,"window":200000,"tokens":80000,"at":1}},
	 {"id":"a2","short":"a2","running":true,"queue":{"count":0,"items":[]},"context":{"used_percent":150,"window":200000}},
	 {"id":"a3","short":"a3","running":true,"queue":{"count":0,"items":[]},"context":{"used_percent":-1,"window":200000}},
	 {"id":"a4","short":"a4","running":true,"queue":{"count":0,"items":[]},"context":{"used_percent":5,"window":0}},
	 {"id":"a5","short":"a5","running":true,"queue":{"count":0,"items":[]},"context":null},
	 {"id":"a6","short":"a6","running":true,"queue":{"count":0,"items":[]}}]}`
	s, err := decode(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	var got []bool
	for _, x := range s.Sessions {
		got = append(got, x.Context != nil)
	}
	if want := []bool{true, false, false, false, false, false}; !reflect.DeepEqual(got, want) {
		t.Errorf("records kept: %v, want %v", got, want)
	}
	if s.Sessions[0].Context.Left() != 60 {
		t.Errorf("left %d", s.Sessions[0].Context.Left())
	}
}

func TestTokenAndPercentText(t *testing.T) {
	for in, want := range map[int64]string{0: "0", 950: "950", 999: "999", 1000: "1k", 1500: "1.5k", 12_500: "12.5k", 186_800: "186.8k", 375_000: "375k", 999_999: "1000k", 1_000_000: "1M", 1_250_000: "1.25M", 2_000_000: "2M", 10_000_000_000: "10000M"} {
		if got := tokenText(in); got != want {
			t.Errorf("tokenText(%d) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[float64]string{0: "0", 37.5: "37.5", 56: "56", 56.04: "56", 93.45: "93.5", 100: "100", 6.6: "6.6"} {
		if got := percentText(in); got != want {
			t.Errorf("percentText(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestDetailShowsTheContextWindow(t *testing.T) {
	x := Session{ID: "a1", Running: true, Context: &Context{UsedPercent: 37.5, Window: 1_000_000, Tokens: 375_000, At: 1000, Age: 2}}
	if got := strings.Join(detailLines(x, 80), "\n"); !strings.Contains(got, "Context   375k / 1M tokens  (37.5% used, 62.5% left)  seen now") {
		t.Errorf("a running session:\n%s", got)
	}
	for age, want := range map[int64]string{4: "seen now", 5: "seen 5s ago", 59: "seen 59s ago", 60: "seen 1m ago", 3600: "seen 1h ago", 90000: "seen 25h ago"} {
		x.Context.Age = age
		if got := strings.Join(detailLines(x, 100), "\n"); !strings.Contains(got, "left)  "+want) {
			t.Errorf("age %d: want %q in\n%s", age, want, got)
		}
	}
	x.Context.At = 0 // a record with no time says nothing about it
	if got := strings.Join(detailLines(x, 100), "\n"); strings.Contains(got, "seen") {
		t.Errorf("no time:\n%s", got)
	}
	x.Context = &Context{UsedPercent: 37.5, Window: 1_000_000, Tokens: 375_000, At: 1000}
	x.Context = &Context{UsedPercent: 93.4, Window: 200_000, Tokens: 186_800}
	if got := strings.Join(detailLines(x, 80), "\n"); !strings.Contains(got, "186.8k / 200k tokens  (93.4% used, 6.6% left)") {
		t.Errorf("a nearly full window:\n%s", got)
	}
	x.Context = nil
	if got := strings.Join(detailLines(x, 80), "\n"); !strings.Contains(got, "Context   not reported yet") {
		t.Errorf("a running session that has not said:\n%s", got)
	}
	x.Running = false
	if got := strings.Join(detailLines(x, 80), "\n"); strings.Contains(got, "Context") {
		t.Errorf("an ended session has no line:\n%s", got)
	}
	x.Context = &Context{UsedPercent: 50, Window: 1000, Tokens: 500}
	if got := strings.Join(detailLines(x, 80), "\n"); strings.Contains(got, "Context") {
		t.Errorf("nor an ended one with an old record:\n%s", got)
	}
	// a narrow screen wraps the line and cuts nothing
	x.Running, x.Context = true, &Context{UsedPercent: 37.5, Window: 1_000_000, Tokens: 375_000}
	if got := strings.Join(strings.Fields(strings.Join(detailLines(x, 30), "\n")), " "); !strings.Contains(got, "375k / 1M tokens (37.5% used, 62.5% left)") {
		t.Errorf("narrow:\n%s", got)
	}
}

func TestBlockedSessionCountsAsWaitingAndShowsWhy(t *testing.T) {
	snap := Snapshot{Sessions: []Session{
		{ID: "a", Running: true, State: "working", StateLabel: "blocked 1m", NeedsInput: true, Blocked: "permission"},
		{ID: "b", Running: true, State: "working", StateLabel: "working 5s"},
	}}
	if _, working, waiting, _, _ := counts(snap); working != 1 || waiting != 1 {
		t.Errorf("working %d, waiting %d", working, waiting)
	}
	if got := stateText(snap.Sessions[0]); got != "● blocked 1m" {
		t.Errorf("state text %q", got)
	}
	snap.sanitize()
	bad := Snapshot{Sessions: []Session{{ID: "a", Blocked: "\x1b[31mx"}}}
	bad.sanitize()
	if bad.Sessions[0].Blocked != "" {
		t.Error("an unknown kind must be dropped")
	}
}

func TestHelpWrapsInsteadOfCuttingOnANarrowScreen(t *testing.T) {
	for _, w := range []int{50, 60, 70, 80, 100} {
		out := helpScreen(w, 140, false, 0, plainTheme())
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "…") {
				t.Errorf("width %d cuts a line: %q", w, l)
			}
			if ansi.StringWidth(l) > w {
				t.Errorf("width %d: %q is %d wide", w, l, ansi.StringWidth(l))
			}
		}
		flat := strings.Join(strings.Fields(out), " ")
		for _, want := range []string{"the selected session in full (esc closes; q, i: queues)", "snooze it until it changes; z again ends it", "the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays", "any key closes"} {
			if !strings.Contains(flat, want) {
				t.Errorf("width %d: the help lost %q", w, want)
			}
		}
	}
	// a screen too narrow for a description column still draws, cut
	if out := helpScreen(20, 30, false, 0, plainTheme()); !strings.Contains(out, "…") {
		t.Error("a very narrow screen cuts")
	}
}

func TestTheFilterSaysItsHelpBeforeTheText(t *testing.T) {
	m := loaded(t, tabCards)
	m.width, m.height = 110, 30
	m, _ = press(t, m, "/")
	for _, k := range []string{"a", "p", "i"} {
		m, _ = press(t, m, k)
	}
	if got := ansi.Strip(m.View().Content); !strings.Contains(got, "filter, enter keeps, esc cancels, ctrl+u clears: api ") {
		t.Errorf("typing: the help comes first and does not move as one types:\n%s", got)
	}
	m, _ = press(t, m, "enter")
	if got := m.View().Content; !strings.Contains(got, "/api  (") || !strings.Contains(got, "esc clears the filter") {
		t.Errorf("a filter that is on says how to clear it:\n%s", got)
	}
	m, _ = press(t, m, "esc")
	if got := m.View().Content; strings.Contains(got, "esc clears the filter") {
		t.Error("no filter, no hint")
	}
	n := loaded(t, tabCards)
	n.width, n.height = 30, 30
	n, _ = press(t, n, "/")
	n, _ = press(t, n, "a")
	if got := ansi.Strip(n.View().Content); !strings.Contains(got, "/a ") || strings.Contains(got, "esc cancels") {
		t.Errorf("a narrow screen gets less help:\n%s", got)
	}
}

func TestNoMatchSaysWhenEndedSessionsMatch(t *testing.T) {
	s := loadFixture(t)
	o := viewOpts{Width: 100, Height: 20, Filter: "ended", Theme: plainTheme()}
	var gone Session
	for _, x := range s.Sessions {
		if !x.Running {
			gone = x
		}
	}
	o.Filter = gone.Short
	if out := render(s, tabCards, "", o); !strings.Contains(out, "ended hidden, press .") {
		t.Errorf("a filter that matches only ended sessions says so:\n%s", out)
	}
	o.ShowEnded = true
	if out := render(s, tabCards, "", o); strings.Contains(out, "hidden") {
		t.Errorf("with ended sessions shown there is nothing hidden:\n%s", out)
	}
	o.ShowEnded, o.Filter = false, "zzzz-nothing"
	if out := render(s, tabCards, "", o); !strings.Contains(out, "no session matches the filter") || strings.Contains(out, "hidden") {
		t.Errorf("no match at all:\n%s", out)
	}
}

func TestTableColumnsDoNotChangeWithTheFilter(t *testing.T) {
	s := loadFixture(t)
	head := func(filter string) string {
		return strings.Split(render(s, tabTable, "", viewOpts{Width: 100, Height: 20, Filter: filter, Theme: plainTheme()}), "\n")[2]
	}
	if all, one := head(""), head("timescaledb"); all != one {
		t.Errorf("the header moves with the filter:\n%q\n%q", all, one)
	}
}

func TestHelpScrolls(t *testing.T) {
	long := helpScreen(60, 10, false, 0, plainTheme())
	if !strings.Contains(long, "j/k scroll") {
		t.Errorf("a cut list says it scrolls:\n%s", long)
	}
	end := helpScreen(60, 10, false, 1<<20, plainTheme())
	if !strings.Contains(end, "tiles") || end == long {
		t.Errorf("scrolled to the end the last tab shows:\n%s", end)
	}
	if !strings.Contains(long, "snoozed") {
		t.Errorf("the marks are above the fold:\n%s", long)
	}
	if tall := helpScreen(60, 100, false, 5, plainTheme()); !strings.Contains(tall, "any key closes") {
		t.Errorf("a list that fits does not scroll:\n%s", tall)
	}
}

func TestCardsUseSpareHeightForLongText(t *testing.T) {
	s := loadFixture(t)
	long := strings.Repeat("a long sentence that wraps ", 8)
	s.Sessions = s.Sessions[:1]
	s.Sessions[0].Objective = long
	s.Inbox = Queue{Count: 1, Items: []string{long}}
	count := func(h int) int {
		return len(strings.Split(render(s, tabCards, "", viewOpts{Width: 60, Height: h, Theme: plainTheme()}), "\n"))
	}
	roomy, tight := count(60), count(14)
	if roomy <= 14 || tight != 14 {
		t.Errorf("a tall screen shows the text whole, a short one is cut: %d lines at 60, %d at 14", roomy, tight)
	}
	out := render(s, tabCards, "", viewOpts{Width: 60, Height: 60, Theme: plainTheme()})
	if strings.Contains(out, "…") {
		t.Errorf("with room to spare nothing is cut:\n%s", out)
	}
}

func TestSnoozedMarkHasItsOwnColor(t *testing.T) {
	s := loadFixture(t)
	s.Sessions[2].NeedsInput, s.Sessions[2].Snoozed = false, true
	line := func(th Theme, tab int) string {
		for _, l := range strings.Split(render(s, tab, "", viewOpts{Width: 100, Theme: th}), "\n") {
			if strings.Contains(ansi.Strip(l), "○ waiting 3m") {
				return l
			}
		}
		t.Fatalf("tab %d: the snoozed session is not on screen", tab)
		return ""
	}
	for _, tab := range []int{tabCards, tabTable, tabWall} {
		def := line(themeFor(true, Settings{}), tab)
		own := line(themeFor(true, Settings{Colors: "snoozed=#ff0000"}), tab)
		if !strings.Contains(def, "\x1b[") || (tab != tabWall && strings.Contains(def, "48;")) { // a Wall row holds other tiles too
			t.Errorf("tab %d: the mark is colored, and the row is not painted: %q", tab, def)
		}
		if !strings.Contains(own, "38;2;255;0;0") || own == def {
			t.Errorf("tab %d: SITREP_COLORS sets it: %q", tab, own)
		}
		if got := line(plainTheme(), tab); strings.Contains(got, "\x1b") {
			t.Errorf("tab %d: no color in plain text: %q", tab, got)
		}
		if got := line(themeFor(true, Settings{Theme: "mono"}), tab); strings.Contains(got, "\x1b[3") {
			t.Errorf("tab %d: mono has no color: %q", tab, got)
		}
	}
}

func TestCardsAreCompactWhenManySessionsDoNotFit(t *testing.T) {
	s := wallSnap(15)
	s.Inbox = Queue{Count: 3, Items: []string{"one", "two", "three"}}
	out := render(s, tabCards, "", viewOpts{Width: 70, Height: 24, Theme: plainTheme()})
	rows := 0
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "waiting") || strings.Contains(l, "working") {
			rows++
		}
	}
	if rows < 6 || !strings.Contains(out, "Inbox: 3 items (i)") || strings.Contains(out, "Progress:") {
		t.Errorf("many sessions on a short screen: the inbox on a line, a short card each, %d rows:\n%s", rows, out)
	}
	if n := len(strings.Split(out, "\n")); n != 24 {
		t.Errorf("%d lines", n)
	}
	// few sessions keep the whole card, and scroll
	few := wallSnap(3)
	few.Inbox = s.Inbox
	if got := render(few, tabCards, "", viewOpts{Width: 70, Height: 12, Theme: plainTheme()}); !strings.Contains(got, " Obj:") || strings.Contains(got, "(i)") {
		t.Errorf("a few sessions keep whole cards:\n%s", got)
	}
	// and the selection stays on screen in the compact form
	o := viewOpts{Width: 70, Height: 24, Sel: s.Sessions[14].ID, Theme: plainTheme()}
	if got := render(s, tabCards, "", o); !strings.Contains(got, s.Sessions[14].Short) && !strings.Contains(got, s.Sessions[14].Label()) {
		t.Errorf("the selected session is on screen:\n%s", got)
	}
}

func TestDemoSaysSoBesideTheCounts(t *testing.T) {
	s := loadFixture(t)
	last := func(demo bool) string {
		lines := strings.Split(render(s, tabCards, "", viewOpts{Width: 100, Height: 20, Demo: demo, Theme: plainTheme()}), "\n")
		return lines[0]
	}
	if got := last(true); !strings.Contains(got, "DEMO: made-up sessions") || !strings.Contains(got, "needs you") {
		t.Errorf("%q", got)
	}
	if got := last(false); strings.Contains(got, "DEMO") {
		t.Errorf("%q", got)
	}
}

func TestAnErrorInTheStatusBarIsDrawnInTheErrorColor(t *testing.T) {
	s := loadFixture(t)
	bar := func(th Theme, errText string, isErr bool) string {
		lines := strings.Split(render(s, tabCards, errText, viewOpts{Width: 90, Height: 20, Error: isErr, Theme: th}), "\n")
		return lines[len(lines)-1]
	}
	th := themeFor(true, Settings{Colors: "error=#00ff00"})
	got := bar(th, "error: took too long", true)
	if !strings.Contains(got, "48;2;0;255;0") {
		t.Errorf("the error block has the error color: %q", got)
	}
	if plain := bar(th, "copied the session id: x", false); strings.Contains(plain, "48;2;0;255;0") {
		t.Errorf("a message that is not an error does not: %q", plain)
	}
	if text := ansi.Strip(got); !strings.Contains(text, "error: took too long") || strings.Contains(text, "? help") {
		t.Errorf("the error takes the place of the keys: %q", text)
	}
	if w := ansi.StringWidth(got); w != 90 {
		t.Errorf("the bar is %d wide", w)
	}
	if mono := bar(themeFor(true, Settings{Theme: "mono"}), "error: x", true); strings.Contains(mono, "38;") || strings.Contains(mono, "48;") {
		t.Errorf("mono has no color: %q", mono)
	}
}

func TestOnlyRefusalsAndFailuresAreErrors(t *testing.T) {
	m := loaded(t, tabCards)
	m.say("copied the session id: abc")
	if m.statusIsError() {
		t.Error("a success is not an error")
	}
	m.sayErr("snooze: nothing to snooze")
	if !m.statusIsError() {
		t.Error("a refusal is an error")
	}
	// a real refusal: z on a session that is only working
	w := loaded(t, tabCards)
	for _, x := range w.snap.Sessions {
		if x.State == "working" && !x.NeedsInput {
			w.selID = x.ID
		}
	}
	w, _ = press(t, w, "z")
	if !strings.Contains(w.statusText(), "nothing to snooze") || !w.statusIsError() {
		t.Errorf("a refused key is an error: %q", w.statusText())
	}
	m.err = errors.New("took too long")
	m.msg = ""
	if !m.statusIsError() {
		t.Error("a failed refresh is an error")
	}
}

func TestPreviewOfTheColorToolShowsTheErrorColor(t *testing.T) {
	m, _ := newColors(t, "SITREP_COLORS=error=#00ff00\n")
	for _, l := range strings.Split(m.body(), "\n") {
		if strings.Contains(ansi.Strip(l), "a sample error") {
			if !strings.Contains(l, "48;2;0;255;0") {
				t.Errorf("the sample error uses the error color: %q", l)
			}
			return
		}
	}
	t.Error("no sample error in the preview")
}

func TestHeaderNotesAreLeftOutNotCutInHalf(t *testing.T) {
	s := loadFixture(t)
	for _, w := range []int{50, 60, 80} {
		for _, tab := range []int{tabTable, tabWall} {
			out := ansi.Strip(render(s, tab, "", viewOpts{Width: w, Height: 20}))
			for _, l := range strings.Split(out, "\n")[:map[int]int{tabTable: 3, tabWall: 2}[tab]] { // the top row and, on the Table, its header
				if strings.Contains(l, "…") && !strings.Contains(l, "NOW") && !strings.HasPrefix(strings.TrimSpace(l), "15f1") {
					t.Errorf("tab %d width %d cuts a header line: %q", tab, w, l)
				}
			}
		}
	}
}

func TestNoMatchLineSitsUnderTheRowsIndent(t *testing.T) {
	s := loadFixture(t)
	for _, tab := range []int{tabCards, tabTable} {
		out := ansi.Strip(render(s, tab, "", viewOpts{Width: 80, Height: 20, Filter: "zzzz-no-such"}))
		found := false
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "no session matches") {
				found = true
				if !strings.HasPrefix(l, "  no session") {
					t.Errorf("tab %d: the line is not indented like the rows: %q", tab, l)
				}
			}
		}
		if !found {
			t.Errorf("tab %d: no message in\n%s", tab, out)
		}
	}
}

func TestRecentSessionGetsADotWhenThereIsNoColor(t *testing.T) {
	s := loadFixture(t)
	s.Sessions[0].Highlight = true // working and recent
	s.Sessions[2].NeedsInput = false
	mono := viewOpts{Width: 80, Height: 0, Theme: themeFor(true, Settings{Theme: "mono"})}
	for _, tab := range []int{tabCards, tabTable} {
		dots := 0
		for _, l := range strings.Split(ansi.Strip(render(s, tab, "", mono)), "\n") {
			if strings.HasPrefix(l, "· ") || strings.HasPrefix(l, "┏ ·") { // the Table's row, or the first line of a card
				dots++
			}
		}
		if dots == 0 {
			t.Errorf("tab %d: a recent session has no dot in the mono theme", tab)
		}
	}
	bare := viewOpts{Width: 80, Height: 0, NoColor: true, Theme: newTheme(true, "48;5;238")}
	if !strings.Contains(ansi.Strip(render(s, tabTable, "", bare)), "· ") {
		t.Error("no dot when the terminal shows no color")
	}
	if strings.Contains(ansi.Strip(render(s, tabTable, "", viewOpts{Width: 80, Theme: newTheme(true, "48;5;238")})), "\n· ") {
		t.Error("a dot where color does the job")
	}
}

func TestTheCountsArePlainOnTheTopRowAndTheHintsAreQuiet(t *testing.T) {
	s := loadFixture(t)
	th := newTheme(true, "48;5;238")
	const accent = "48;2;167;139;250"
	top := topRow(s, tabCards, viewOpts{Width: 110, Theme: th})[0]
	if strings.Contains(top, accent) || strings.Contains(top, "48;") {
		t.Errorf("the counts have no background: %q", top)
	}
	if need := sgrOf(th.Need.Bold(true)); !strings.Contains(top, need+"● 1 needs you") {
		t.Errorf("the count of what needs you is bold in its color: %q", top)
	}
	if dim := sgrOf(th.Dim); !strings.Contains(top, dim+"   3 running") {
		t.Errorf("the other counts are dim: %q", top)
	}
	bar := statusBar(110, "", false, tabCards, false, false, th)
	if !strings.HasPrefix(ansi.Strip(bar), " x exit") || strings.Contains(bar, accent) {
		t.Errorf("the hints start at the left edge and carry no accent: %q", bar)
	}
	if got := ansi.StringWidth(bar); got != 110 {
		t.Errorf("the bar is %d columns, want 110", got)
	}
}

func TestDemoIsSaidAtTheTopToo(t *testing.T) {
	s := loadFixture(t)
	for _, tab := range []int{tabCards, tabTable, tabWall} {
		out := render(s, tab, "", viewOpts{Width: 100, Height: 20, Demo: true, Theme: plainTheme()})
		if first := strings.Split(out, "\n")[0]; !strings.Contains(first, "DEMO: made-up sessions") {
			t.Errorf("tab %d: the top line does not say it is a demo: %q", tab, first)
		}
	}
	if out := render(s, tabCards, "", viewOpts{Width: 100, Height: 20, Theme: plainTheme()}); strings.Contains(strings.Split(out, "\n")[0], "DEMO") {
		t.Error("a demo label on real sessions")
	}
	if out := render(s, tabCards, "", viewOpts{Width: 30, Height: 20, Demo: true, Theme: plainTheme()}); strings.Contains(strings.Split(out, "\n")[0], "DEMO: made") {
		t.Errorf("the note is left out when it does not fit, not cut: %q", strings.Split(out, "\n")[0])
	}
}

func TestRowLabelKeepsTheIDBesideAName(t *testing.T) {
	x := Session{Short: "15f1"}
	if got := x.RowLabel(); got != "15f1" {
		t.Errorf("no name: %q", got)
	}
	x.Alias = "api"
	if got := x.RowLabel(); got != "api (15f1)" {
		t.Errorf("a name: %q", got)
	}
	x.Alias = "a-name-that-is-much-too-long"
	if got := x.RowLabel(); got != "a-name-that… (15f1)" || ansi.StringWidth(got) > maxLabelWidth {
		t.Errorf("a long name is cut and the id stays: %q", got)
	}
}

func TestAHugeFieldIsCutBeforeItIsKept(t *testing.T) {
	if got := clean(strings.Repeat("é", 1_000_000)); len([]rune(got)) != maxFieldRunes {
		t.Errorf("kept %d characters", len([]rune(got)))
	}
	if got := clean("a\x1b[31mb\tc"); got != "a[31mb c" {
		t.Errorf("the filtering is as it was: %q", got)
	}
}

func TestTheKeysAreInTheOrderOfWhatTheScreenDoesNotShow(t *testing.T) {
	for _, tab := range []int{tabCards, tabTable, tabWall} {
		h := hintsFor(tab, false)
		if h[0] != "x exit" || h[len(h)-1] != "? help" || h[len(h)-2] != "tab switch" {
			t.Errorf("tab %d: quit first, then the keys, tab switch last before help: %v", tab, h)
		}
		if got := strings.Join(h, " "); !strings.Contains(got, ". show ended") || strings.Contains(got, "hide ended") {
			t.Errorf("tab %d: the key says what it does while they are hidden: %v", tab, h)
		}
		if got := strings.Join(hintsFor(tab, true), " "); !strings.Contains(got, ". hide ended") || strings.Contains(got, "show ended") {
			t.Errorf("tab %d: and the other way when they are shown: %v", tab, got)
		}
	}
}

func TestOneRowSaysWhatIsHappeningOrElseTheCounts(t *testing.T) {
	s := loadFixture(t)
	o := viewOpts{Width: 60, Height: 1, Theme: plainTheme()}
	got := render(s, tabCards, "", o)
	if strings.Contains(got, "\n") || !strings.Contains(got, "● 1 needs you") || strings.Contains(got, "Cards") {
		t.Errorf("one row: the counts, no tabs: %q", got)
	}
	if got := render(s, tabCards, "snoozed api", o); !strings.Contains(got, "snoozed api") || strings.Contains(got, "need you") {
		t.Errorf("one row, with something to say: %q", got)
	}
	for w := 1; w <= 12; w++ {
		o.Width = w
		if got := render(s, tabCards, "", o); ansi.StringWidth(got) > w || strings.Contains(got, "\n") {
			t.Errorf("width %d: %q", w, got)
		}
	}
}

func TestAFrameForAPipeHasNoBottomRow(t *testing.T) {
	s := loadFixture(t)
	got := render(s, tabCards, "", viewOpts{Width: 100, Theme: plainTheme(), NoBottomRow: true})
	if strings.Contains(got, "x exit") || strings.Contains(got, "? help") {
		t.Errorf("a pipe has no keys:\n%s", got)
	}
	if !strings.Contains(got, "● 1 needs you") {
		t.Errorf("but it has the counts:\n%s", got)
	}
}

func TestOnlyNeedYouIsBoldOnTheTopRow(t *testing.T) {
	s := loadFixture(t)
	th := newTheme(true, "48;5;238")
	top := topRow(s, tabCards, viewOpts{Width: 110, Theme: th})[0]
	i, j := strings.Index(top, "● 1 needs you"), strings.Index(top, "3 running")
	if i < 0 || j < 0 || !strings.Contains(top[:i], "\x1b[1;") && !strings.Contains(top[:i], "\x1b[1m") {
		t.Fatalf("need you is bold: %q", top)
	}
	if strings.Contains(top[j-30:j], "\x1b[1") {
		t.Errorf("the other counts are not: %q", top[j-30:j])
	}
	if strings.Contains(sgrOf(th.TabActive), "1;") && strings.HasPrefix(sgrOf(th.TabActive), "1") {
		t.Errorf("the active tab is marked, and not bold: %q", sgrOf(th.TabActive))
	}
}

func TestOldDataIsSaidOnTheTopRowAndOutranksTheCounts(t *testing.T) {
	s := loadFixture(t)
	full := fitCluster(clusterItems(s, tabCards, 12), 1<<30)
	if !strings.HasPrefix(full, "● 1 needs you   3 running, 2 ended   ! data 12s old") {
		t.Errorf("the old-data item follows the counts: %q", full)
	}
	if got := fitCluster(clusterItems(s, tabCards, 12), 30); got != "● 1 needs you   ! data 12s old" {
		t.Errorf("with room for two items, old data is kept and running goes: %q", got)
	}
	if got := fitCluster(clusterItems(s, tabCards, 0), 30); got != "● 1 needs you   3 running" {
		t.Errorf("and with fresh data it is not there: %q", got)
	}
	for secs, want := range map[int]string{5: "! data 5s old", 59: "! data 59s old", 60: "! data 1m old", 3599: "! data 59m old", 3600: "! data 1h old"} {
		if got := staleText(secs); got != want {
			t.Errorf("%d: %q", secs, got)
		}
	}
	th := newTheme(true, "48;5;238")
	top := topRow(s, tabCards, viewOpts{Width: 120, Theme: th, StaleSecs: 12})[0]
	i := strings.Index(top, "! data")
	if i < 0 || !strings.Contains(top[max(i-40, 0):i], sgrOf(th.Err)) {
		t.Errorf("old data is in the error color: %q", top)
	}
}

func TestNothingIsCountedBeforeTheFirstSnapshot(t *testing.T) {
	top := ansi.Strip(topRow(Snapshot{}, tabCards, viewOpts{Width: 80, Theme: plainTheme(), NoData: true})[0])
	if !strings.Contains(top, "waiting for sitrep…") || strings.Contains(top, "running") {
		t.Errorf("no counts, no guess: %q", top)
	}
	if got := ansi.Strip(topRow(Snapshot{}, tabCards, viewOpts{Width: 80, Theme: plainTheme()})[0]); !strings.Contains(got, "0 running") {
		t.Errorf("with a snapshot that is empty, it is known: %q", got)
	}
}

func TestTheKeysCanBeLeftOut(t *testing.T) {
	th := plainTheme()
	if got := statusBar(80, "", false, tabCards, false, true, th); strings.TrimSpace(got) != "" || len(got) != 80 {
		t.Errorf("an empty row: %q", got)
	}
	if got := statusBar(80, "snoozed api", false, tabCards, false, true, th); !strings.Contains(got, "snoozed api") {
		t.Errorf("but not a message: %q", got)
	}
	if got := statusBar(80, "", false, tabCards, false, false, th); !strings.Contains(got, "x exit") {
		t.Errorf("by default they are there: %q", got)
	}
}

func TestTheFilterFindsASessionByTheItemsOfItsQueue(t *testing.T) {
	s := loadFixture(t)
	s.Sessions[1].Queue = Queue{Count: 2, Items: []string{"看一下夜间任务", "Check the CI Flake"}}
	list, _ := shown(s, false)
	for _, text := range []string{"夜间", "ci flake", "CHECK THE"} {
		got := filterSessions(list, text)
		if len(got) != 1 || got[0].ID != s.Sessions[1].ID {
			t.Errorf("%q finds %d sessions, want the one with the item", text, len(got))
		}
	}
	if got := filterSessions(list, "no such item anywhere"); len(got) != 0 {
		t.Errorf("an item that is nowhere: %d", len(got))
	}
}

func TestCardLabelsHaveThreeSizes(t *testing.T) {
	s := loadFixture(t)
	words := func(l cardLabels) []string { return []string{l.obj, l.prog, l.now, l.queue} }
	for _, c := range []struct {
		width int
		want  cardLabels
	}{{20, labelSet(".s")}, {narrowCards - 1, labelSet(".s")}, {narrowCards, labelSet(".m")}, {80, labelSet(".m")}, {mediumCards - 1, labelSet(".m")}, {mediumCards, labelSet("")}, {120, labelSet("")}, {0, labelSet("")}} {
		if got := labelsFor(c.width); got != c.want {
			t.Errorf("width %d: %v", c.width, words(got))
		}
	}
	for _, l := range []cardLabels{labelSet(".s"), labelSet(".m"), labelSet("")} {
		for _, w := range words(l) {
			if len(w)+1 > l.w {
				t.Errorf("%q does not fit the column of %d", w, l.w)
			}
		}
	}
	// drawn, the text of Objective, Progress and Now starts in one column, and the words are the set's
	for _, c := range []struct {
		width int
		l     cardLabels
	}{{narrowCards - 1, labelSet(".s")}, {80, labelSet(".m")}, {120, labelSet("")}} {
		out := render(s, tabCards, "", viewOpts{Width: c.width, Height: 0, Theme: plainTheme()})
		for _, w := range words(c.l) {
			if !strings.Contains(out, " "+w) {
				t.Errorf("width %d: no %s:\n%s", c.width, w, out)
			}
		}
		cols := map[int]bool{}
		text := regexp.MustCompile(`(?m)^(.{3} ?(?:` + regexp.QuoteMeta(c.l.obj) + `|` + regexp.QuoteMeta(c.l.prog) + `|` + regexp.QuoteMeta(c.l.now) + `) +)\S`)
		for _, m := range text.FindAllStringSubmatch(out, -1) {
			cols[len([]rune(m[1]))] = true
		}
		if len(cols) != 1 {
			t.Errorf("width %d: the text starts in one column: %v\n%s", c.width, cols, out)
		}
	}
	if once := render(s, tabCards, "", viewOpts{Width: 0, Height: 0, Theme: plainTheme()}); strings.Contains(once, "Obj:") {
		t.Error("no width, no limit: the words")
	}
}

func TestTheStateLabelIsSplitIntoItsWordAndItsAge(t *testing.T) {
	for label, want := range map[string][2]string{
		"waiting 3m": {"waiting", "3m"}, "idle? 12m": {"idle?", "12m"}, "ended 8m": {"ended", "8m"}, "blocked 40s": {"blocked", "40s"}, "-": {"-", ""}, "": {"", ""},
	} {
		if w, a := labelParts(label); w != want[0] || a != want[1] {
			t.Errorf("%q: %q, %q", label, w, a)
		}
		if got := stateLabelText(Session{StateLabel: label}); got != label {
			t.Errorf("shown as it is, in English: %q", got)
		}
	}
	// the state is found by its English word whatever the word shown is
	x := Session{ID: "a1", StateLabel: "waiting 3m", Running: true}
	if !matches(x, "waiting") || !matches(x, "3m") {
		t.Error("the filter finds the state by its word and its age")
	}
}

func TestTheWordsOnTheScreenFollowTheLanguageInUse(t *testing.T) {
	defer i18n.Use("en")
	s := loadFixture(t)
	for _, c := range []struct {
		tab  int
		want []string
	}{
		{tabCards, []string{"卡片", "表格", "总览", "目标：", "进度：", "现在：", "个待审核", "个运行中", "退出", "帮助"}},
		{tabTable, []string{"目录", "状态", "队列", "当前", "排序：", "收件箱 3", "显示已结束"}},
		{tabWall, []string{"总览", "移动"}},
	} {
		i18n.Use("zh-Hans")
		out := render(s, c.tab, "", viewOpts{Width: 120, Height: 30, Theme: plainTheme()})
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("tab %d: no %q:\n%s", c.tab, w, out)
			}
		}
		for _, leak := range []string{"tab.", "hint.", "cluster.", "col.", "label.", "sort.", "state."} {
			if strings.Contains(out, leak) {
				t.Errorf("tab %d: a key shows on the screen (%s):\n%s", c.tab, leak, out)
			}
		}
		for _, l := range strings.Split(out, "\n") {
			if ansi.StringWidth(l) > 120 {
				t.Errorf("tab %d: a line is wider than the screen: %q", c.tab, l)
			}
		}
	}
	// the state words are translated and their ages are not; English stays English
	i18n.Use("zh-Hans")
	if got := stateText(Session{StateLabel: "idle? 12m", Running: true}); got != "可能空闲 12m" {
		t.Errorf("%q", got)
	}
	if got := stateText(Session{StateLabel: "waiting 3m", Running: true, NeedsInput: true}); got != "● 等待中 3m" {
		t.Errorf("%q", got)
	}
	i18n.Use("en")
	if got := stateText(Session{StateLabel: "idle? 12m", Running: true}); got != "idle? 12m" {
		t.Errorf("%q", got)
	}
}

func TestTheJapaneseWordsFitTheScreenAtEverySize(t *testing.T) {
	defer i18n.Use("en")
	s := loadFixture(t)
	i18n.Use("ja")
	for _, c := range []struct {
		tab  int
		want []string
	}{
		{tabCards, []string{"カード", "表", "タイル", "目的：", "進捗：", "現在：", "要対応", "終了"}},
		{tabTable, []string{"ディレクトリ", "状態", "キュー", "現在", "並び順：", "受信トレイ 3"}},
		{tabWall, []string{"タイル", "移動"}},
	} {
		out := render(s, c.tab, "", viewOpts{Width: 120, Height: 30, Theme: plainTheme()})
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("tab %d: no %q:\n%s", c.tab, w, out)
			}
		}
		for _, leak := range []string{"tab.", "hint.", "cluster.", "col.", "label.", "sort.", "state."} {
			if strings.Contains(out, leak) {
				t.Errorf("tab %d: a key shows on the screen (%s):\n%s", c.tab, leak, out)
			}
		}
		for _, w := range []int{40, 60, 80, 120} {
			for _, l := range strings.Split(render(s, c.tab, "", viewOpts{Width: w, Height: 30, Theme: plainTheme()}), "\n") {
				if ansi.StringWidth(l) > w {
					t.Errorf("tab %d, %d wide: a line is wider than the screen: %q", c.tab, w, l)
				}
			}
		}
	}
	if got := stateText(Session{StateLabel: "idle? 12m", Running: true}); got != "アイドル？ 12m" {
		t.Errorf("%q", got)
	}
	if got := stateText(Session{StateLabel: "waiting 3m", Running: true, NeedsInput: true}); got != "● 待機中 3m" {
		t.Errorf("%q", got)
	}
}

func TestTheKoreanWordsFitTheScreenAtEverySize(t *testing.T) {
	defer i18n.Use("en")
	s := loadFixture(t)
	i18n.Use("ko")
	for _, c := range []struct {
		tab  int
		want []string
	}{
		{tabCards, []string{"카드", "표", "타일", "목표:", "진행:", "현재:", "응답 필요", "종료"}},
		{tabTable, []string{"디렉터리", "상태", "대기열", "현재", "정렬:", "받은 편지함 3"}},
		{tabWall, []string{"타일", "이동"}},
	} {
		out := render(s, c.tab, "", viewOpts{Width: 120, Height: 30, Theme: plainTheme()})
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("tab %d: no %q:\n%s", c.tab, w, out)
			}
		}
		for _, leak := range []string{"tab.", "hint.", "cluster.", "col.", "label.", "sort.", "state."} {
			if strings.Contains(out, leak) {
				t.Errorf("tab %d: a key shows on the screen (%s):\n%s", c.tab, leak, out)
			}
		}
		for _, w := range []int{40, 60, 80, 120} {
			for _, l := range strings.Split(render(s, c.tab, "", viewOpts{Width: w, Height: 30, Theme: plainTheme()}), "\n") {
				if ansi.StringWidth(l) > w {
					t.Errorf("tab %d, %d wide: a line is wider than the screen: %q", c.tab, w, l)
				}
			}
		}
	}
	if got := stateText(Session{StateLabel: "idle? 12m", Running: true}); got != "유휴? 12m" {
		t.Errorf("%q", got)
	}
	if got := stateText(Session{StateLabel: "waiting 3m", Running: true, NeedsInput: true}); got != "● 대기 중 3m" {
		t.Errorf("%q", got)
	}
}

func TestTheEuropeanWordsFitTheScreenAtEverySize(t *testing.T) {
	defer i18n.Use("en")
	s := loadFixture(t)
	for _, c := range []struct {
		tag  string
		want map[int][]string
	}{
		{"de", map[int][]string{tabCards: {"Karten", "Ziel:", "Fortschritt:", "Jetzt:", "für dich"}, tabTable: {"VERZEICHNIS", "STATUS", "Sortierung:"}, tabWall: {"Kacheln"}}},
		{"es", map[int][]string{tabCards: {"Tarjetas", "Objetivo:", "Progreso:", "Ahora:", "te esperan"}, tabTable: {"CARPETA", "ESTADO", "COLA", "orden:"}, tabWall: {"Mosaico"}}},
		{"pt-BR", map[int][]string{tabCards: {"Cartões", "Objetivo:", "Progresso:", "Agora:", "sua vez"}, tabTable: {"PASTA", "ESTADO", "FILA", "ordem:"}, tabWall: {"Mosaico"}}},
		{"fr", map[int][]string{tabCards: {"Cartes", "Objectif\u00a0:", "Avancement\u00a0:", "pour vous"}, tabTable: {"DOSSIER", "ÉTAT", "tri\u00a0:"}, tabWall: {"Mosaïque"}}},
		{"uk", map[int][]string{tabCards: {"Картки", "Мета:", "Поступ:", "Зараз:", "чекають на вас"}, tabTable: {"ТЕКА", "СТАН", "ЧЕРГА", "сортування:"}, tabWall: {"Плитки"}}},
		{"ru", map[int][]string{tabCards: {"Карточки", "Цель:", "Прогресс:", "Сейчас:", "ждут вас"}, tabTable: {"КАТАЛОГ", "СОСТОЯНИЕ", "сортировка:"}, tabWall: {"Плитки"}}},
	} {
		i18n.Use(c.tag)
		for tab, want := range c.want {
			out := render(s, tab, "", viewOpts{Width: 120, Height: 30, Theme: plainTheme()})
			for _, w := range want {
				if !strings.Contains(out, w) {
					t.Errorf("%s, tab %d: no %q:\n%s", c.tag, tab, w, out)
				}
			}
			for _, leak := range []string{"tab.", "hint.", "cluster.", "col.", "label.", "sort.", "state."} {
				if strings.Contains(out, leak) {
					t.Errorf("%s, tab %d: a key shows on the screen (%s):\n%s", c.tag, tab, leak, out)
				}
			}
			for _, w := range []int{40, 60, 72, 80, 120} {
				for _, l := range strings.Split(render(s, tab, "", viewOpts{Width: w, Height: 30, Theme: plainTheme()}), "\n") {
					if ansi.StringWidth(l) > w {
						t.Errorf("%s, tab %d, %d wide: a line is wider than the screen: %q", c.tag, tab, w, l)
					}
				}
			}
		}
	}
	i18n.Use("de")
	if got := stateText(Session{StateLabel: "waiting 3m", Running: true, NeedsInput: true}); got != "● wartet 3m" {
		t.Errorf("%q", got)
	}
	i18n.Use("fr")
	if got := stateText(Session{StateLabel: "idle? 12m", Running: true}); got != "inactive\u00a0? 12m" {
		t.Errorf("%q", got)
	}
}

// Every heading of the Table starts where its column does, in every language: a heading that is wider than its column pushes the later
// ones out of line.
func TestTheTableHeadingsLineUpInEveryLanguage(t *testing.T) {
	defer i18n.Use("en")
	s := loadFixture(t)
	for _, tag := range i18n.Shipped {
		i18n.Use(tag)
		for _, w := range []int{60, 120} {
			lines := strings.Split(render(s, tabTable, "", viewOpts{Width: w, Height: 30, Theme: plainTheme()}), "\n")
			head := -1
			for i, l := range lines {
				if strings.Contains(l, i18n.T("col.id")) && strings.Contains(l, i18n.T("col.now")) {
					head = i
					break
				}
			}
			if head < 0 {
				t.Fatalf("%s, %d wide: no heading line", tag, w)
			}
			at := ansi.StringWidth(lines[head][:strings.Index(lines[head], i18n.T("col.now"))])
			for _, x := range s.Sessions {
				text := []rune(x.Now)
				if len(text) < 12 || !x.Running {
					continue
				}
				first := string(text[:12]) // long enough not to be found in the state word
				for _, l := range lines[head+1:] {
					if i := strings.Index(l, first); i >= 0 && strings.Contains(l, x.Short) {
						if got := ansi.StringWidth(l[:i]); got != at {
							t.Errorf("%s, %d wide: %q starts at %d, its heading at %d:\n%s\n%s", tag, w, first, got, at, lines[head], l)
						}
					}
				}
			}
		}
	}
}

// A wider window never shows less text than a narrower one: the label column grows only where the loss is a small part of the line, and the
// text of a card gets no narrower by more than a tenth at a step.
func TestAWiderWindowNeverShowsMuchLessText(t *testing.T) {
	prev := 0
	for w := 30; w <= 140; w++ {
		l := labelsFor(w)
		text := w - 4 - l.w
		if prev > 0 && prev-text > text/10 {
			t.Errorf("width %d: the text goes from %d to %d columns", w, prev, text)
		}
		prev = text
	}
}

func TestTheHelpListFollowsTheLanguageAndKeepsItsKeys(t *testing.T) {
	defer i18n.Use("en")
	for _, tag := range []string{"en", "de", "es", "fr", "ja", "ko", "pt-BR", "ru", "uk", "zh-Hans"} {
		i18n.Use(tag)
		for _, w := range []int{40, 60, 80, 120} {
			for _, ro := range []bool{false, true} {
				lines := helpLines(w, ro)
				out := strings.Join(lines, "\n")
				if strings.Contains(out, "help.") {
					t.Errorf("%s %d: a key shows on the screen:\n%s", tag, w, out)
				}
				for _, l := range lines {
					if ansi.StringWidth(l) > w {
						t.Errorf("%s %d: a line is wider than the screen: %q", tag, w, l)
					}
				}
				for _, key := range []string{"gg", "ctrl+d", "x, ctrl+c", "shift+tab"} { // the keys are typed as they are, in every language
					if w >= 60 && !strings.Contains(out, key) {
						t.Errorf("%s %d: the key %s is missing", tag, w, key)
					}
				}
				if ro && strings.Contains(out, "1-9") {
					t.Errorf("%s %d: a read-only dashboard lists a key that changes state", tag, w)
				}
			}
		}
	}
	i18n.Use("ja")
	out := strings.Join(helpLines(100, false), "\n")
	for _, want := range []string{"キー", "タブ", "記号と色", "セッションを絞り込む", "アイドル"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q:\n%s", want, out)
		}
	}
	i18n.Use("zh-Hans")
	out = strings.Join(helpLines(100, false), "\n")
	for _, want := range []string{"键位", "标签页", "标记与颜色", "筛选会话", "可能空闲"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q:\n%s", want, out)
		}
	}
	if ro := strings.Join(helpLines(100, true), "\n"); !strings.Contains(ro, "此看板为只读。") {
		t.Errorf("read-only in Chinese:\n%s", ro)
	}
}

func TestTheHelpLegendIsDrawnInTheColorsOfTheMarks(t *testing.T) {
	th := newTheme(true, "48;5;238")
	th.Stock = true
	out := strings.Join(helpLinesFor(100, false, th), "\n")
	for _, c := range []struct {
		style Theme
		word  string
		sgr   string
	}{{th, "pink-red", sgrOf(th.Need)}, {th, "dim gray", sgrOf(th.Quiet)}} {
		i := strings.Index(out, c.word)
		if i < 0 || c.sgr == "" || !strings.Contains(out[max(i-30, 0):i], c.sgr) {
			t.Errorf("%s is drawn in its color %q: %q", c.word, c.sgr, out[max(i-30, 0):i+len(c.word)])
		}
	}
	if !strings.Contains(out, sgrOf(th.Snooze)+"○") || !strings.Contains(out, sgrOf(th.Recent)) {
		t.Errorf("the snoozed and recent marks have their colors:\n%s", out)
	}
	// a theme that is not the stock one does not call its colors pink-red
	th.Stock = false
	other := ansi.Strip(strings.Join(helpLinesFor(100, false, th), "\n"))
	if strings.Contains(other, "pink-red") || strings.Contains(other, "dim gray") || !strings.Contains(other, "┃ ● needs you") || !strings.Contains(other, "┃ recent") {
		t.Errorf("another theme names what the mark is for:\n%s", other)
	}
	// without color the words are the words, in the stock theme
	if plain := strings.Join(helpLines(100, false), "\n"); strings.Contains(plain, "\x1b") || !strings.Contains(plain, "pink-red") {
		t.Errorf("the plain legend:\n%s", plain)
	}
	// the colors never change the width of a line or where the text starts
	for _, l := range helpLinesFor(80, false, th) {
		if ansi.StringWidth(l) > 80 {
			t.Errorf("a line is too wide: %q", l)
		}
	}
}

func TestSChoosesHowMuchACardShows(t *testing.T) {
	s := loadFixture(t)
	s.Settings.QueueItems = 10
	s.Sessions[1].Queue = Queue{Count: 6, Items: []string{"one", "two", "three", "four", "five", "six"}}
	draw := func(size int) string {
		return render(s, tabCards, "", viewOpts{Width: 100, Height: 0, Theme: plainTheme(), CardsSize: size})
	}
	has := func(out string, what ...string) bool {
		for _, w := range what {
			if !strings.Contains(out, w) {
				return false
			}
		}
		return true
	}
	full, medium, short, compact := draw(1), draw(2), draw(3), draw(4)
	if !has(full, "6. six", "size: full") {
		t.Errorf("full lists every item up to the setting:\n%s", full)
	}
	if !has(medium, "3. three", "+3 more", "size: medium") || has(medium, "4. four") {
		t.Errorf("medium lists 3 items and says how many more:\n%s", medium)
	}
	if !has(short, "+5 more", "size: short") || has(short, "2. two") {
		t.Errorf("short lists 1 item:\n%s", short)
	}
	if !has(compact, "size: compact") || has(compact, "Queue:", "Progress", "1. one") {
		t.Errorf("compact is the header and the Now line:\n%s", compact)
	}
	// the setting is the most that any size lists
	s.Settings.QueueItems = 2
	if got := draw(2); !has(got, "2. two", "+4 more") || has(got, "3. three") {
		t.Errorf("SITREP_QUEUE_ITEMS=2 caps medium at 2:\n%s", got)
	}
	// 0 is what fits, as before, and says nothing
	if auto := draw(0); strings.Contains(auto, "size:") {
		t.Errorf("what fits needs no note:\n%s", auto)
	}
	// the sort and the size share the line
	both := render(s, tabCards, "", viewOpts{Width: 100, Height: 0, Theme: plainTheme(), CardsSize: 2, CardsSort: 2})
	if !strings.Contains(both, "sort: ") || !strings.Contains(both, "size: medium") {
		t.Errorf("both notes:\n%s", both)
	}
}

func TestSCyclesTheCardSizesAndComesBackToWhatFits(t *testing.T) {
	m := loaded(t, tabCards)
	var seen []int
	for i := 0; i < len(cardSizes)+1; i++ {
		m, _ = press(t, m, "S")
		seen = append(seen, m.cardSize)
	}
	if fmt.Sprint(seen) != "[1 2 3 4 0]" {
		t.Errorf("full, medium, short, compact, then what fits again: %v", seen)
	}
	m, _ = press(t, m, "S")
	if v := m.View().Content; !strings.Contains(v, "S size") {
		t.Errorf("the Cards name the key:\n%s", v)
	}
	// the size is its own: s still sorts, and the Table is not touched
	by := m.cardsBy
	m, _ = press(t, m, "s")
	if m.cardSize != 1 || m.cardsBy == by {
		t.Errorf("s sorts and keeps the size: size %d, sort %d", m.cardSize, m.cardsBy)
	}
}

func TestTheCountOfWhatNeedsYouIsBoldAndOldDataIsRedInEveryLanguage(t *testing.T) {
	defer i18n.Use("en")
	s := loadFixture(t)
	th := newTheme(true, "48;5;238")
	for _, tag := range i18n.Shipped {
		i18n.Use(tag)
		need, stale := i18n.N("cluster.need", 1), staleText(12)
		top := topRow(s, tabCards, viewOpts{Width: 140, Theme: th, StaleSecs: 12})[0]
		i, j := strings.Index(top, need), strings.Index(top, stale)
		if i < 0 || j < 0 {
			t.Fatalf("%s: the row lacks %q or %q: %q", tag, need, stale, top)
		}
		if !strings.Contains(top[:i], "\x1b[1;") && !strings.Contains(top[:i], "\x1b[1m") {
			t.Errorf("%s: the count of what needs you is not bold: %q", tag, top)
		}
		if got := th.Err.Render(stale); !strings.Contains(top, got) {
			t.Errorf("%s: old data is not in the error style %q: %q", tag, got, top)
		}
	}
}

func TestBritishEnglishSpellsTheHelpAndTheColorToolItsOwnWayAndNoKeyShows(t *testing.T) {
	defer i18n.Use("en")
	i18n.Use("en-GB")
	help := strings.Join(helpLines(120, false), "\n")
	for _, want := range []string{"Marks and colours", "┃ grey", "choose the colours"} {
		if !strings.Contains(help, want) {
			t.Errorf("the help lacks %q:\n%s", want, help)
		}
	}
	for _, bad := range []string{"colors", "gray", "help.", "setting."} {
		if strings.Contains(help, bad) {
			t.Errorf("the help holds %q in en-GB:\n%s", bad, help)
		}
	}
	// a text that the overlay does not have is English's, and no key shows
	if got := i18n.T("tab.cards"); got != "Cards" {
		t.Errorf("%q", got)
	}
	i18n.Use("en")
	if help := strings.Join(helpLines(120, false), "\n"); !strings.Contains(help, "Marks and colors") || strings.Contains(help, "colour") {
		t.Errorf("American by default:\n%s", help)
	}
}

func TestCardsHaveGapsOnlyWhereEveryCardFitsWithThem(t *testing.T) {
	s := loadFixture(t)
	cards := func(o viewOpts) (gaps, lines int) {
		out := cardsBody(s, o)
		for i, l := range out {
			if i > 0 && strings.TrimSpace(l) == "" && i+1 < len(out) && strings.HasPrefix(out[i+1], "┏") {
				gaps++
			}
		}
		return gaps, len(out)
	}
	roomy, _ := cards(opts(80, 60))
	if roomy == 0 {
		t.Fatal("a screen with room has no gap between cards")
	}
	if out := cardsBody(s, opts(80, 60)); !slices.ContainsFunc(out, func(l string) bool { return strings.HasPrefix(l, "    +1 more") }) {
		t.Fatal("the fixture's inbox has no +1 more line")
	} else if i := slices.IndexFunc(out, func(l string) bool { return strings.HasPrefix(l, "┏") }); i < 1 || out[i-1] != "" {
		t.Errorf("no gap between the inbox and the first card: %q", out[:max(i+1, 0)])
	}
	tight := opts(80, 20)
	if g, _ := cards(tight); g != 0 {
		t.Errorf("a screen with no room has %d gaps", g)
	}
	once := opts(80, 0)
	if g, _ := cards(once); g != 0 {
		t.Errorf("--once has %d gaps", g)
	}
	compact := opts(80, 60)
	compact.CardsSize = len(cardSizes) // the compact size
	if g, _ := cards(compact); g == 0 {
		t.Error("compact cards on a screen with room have no gaps")
	}
}

// TestSpareRowsGoToTheGapsInOrderOfWorth: the fixture lists the inbox, then b1fb (it needs you), 15f1 and 2cd8. A gap is a blank line before
// a card: before b1fb after the inbox, before 15f1 where the needs-you cards end, before 2cd8 between two of the others.
func TestSpareRowsGoToTheGapsInOrderOfWorth(t *testing.T) {
	s := loadFixture(t)
	o := opts(80, 0)
	o.CardsSize = 1 // one size at every height, so that only the free rows change
	head, blocks, _ := cardBlocks(s, o, cardSizes[0])
	base := len(head)
	for _, b := range blocks {
		base += len(b)
	}
	for free, want := range [][3]bool{{false, false, false}, {true, false, false}, {true, true, false}, {true, true, true}} {
		o.Height = base + free
		out := cardsBody(s, o)
		var got []bool
		for i, l := range out {
			if strings.HasPrefix(l, "┏") {
				got = append(got, i > 0 && out[i-1] == "")
			}
		}
		if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
			t.Errorf("%d free rows: gaps before the cards %v, want %v", free, got, want)
		}
	}
}

func TestACutFieldKeepsTheTextAsItIs(t *testing.T) {
	for _, tc := range []struct {
		text string
		w    int
	}{
		{"adjusting --fg-muted, then checking every button", 18},
		{"正在调整页脚的颜色变量 --fg-muted，然后检查所有按钮在深色背景下的可读性", 24},
		{"averyveryverylongwordwithnospaceatallthatmustbreak and more", 10},
	} {
		lines := wrapText(tc.text, tc.w, 1)
		got := strings.TrimSuffix(lines[0], "…")
		if !strings.HasPrefix(tc.text, got) {
			t.Errorf("%q cut to %q, which is not the start of the text", tc.text, lines[0])
		}
		two := wrapText(tc.text, tc.w, 2)
		if last := strings.TrimSuffix(two[1], "…"); !strings.Contains(tc.text, last) {
			t.Errorf("%q: the second line %q is not a part of the text", tc.text, two[1])
		}
	}
}

func TestTheCardsTryTheShortFormsBeforeCompact(t *testing.T) {
	s := wallSnap(10)
	s.Settings.QueueItems = 5
	for i := range s.Sessions {
		s.Sessions[i].Queue = Queue{Count: 5, Items: []string{"one item", "two items", "three items", "four items", "five items"}}
	}
	prog := i18n.T("label.progress.m") // compact shows no Progress
	for h := 12; h <= 90; h++ {
		o := opts(70, h)
		head, blocks, _ := cardBlocks(s, o, cardSizes[2]) // the short size of S
		if !fits(head, blocks, o) {
			continue
		}
		if out := strings.Join(cardsBody(s, o), "\n"); !strings.Contains(out, prog) {
			t.Fatalf("at 70x%d the short form fits, but the cards are compact:\n%s", h, out)
		}
	}
}

func TestTwoCardsAreBothShownWhenTheShortFormFits(t *testing.T) {
	s := wallSnap(2)
	s.Settings.QueueItems = 5
	for i := range s.Sessions {
		s.Sessions[i].Queue = Queue{Count: 5, Items: []string{"one item", "two items", "three items", "four items", "five items"}}
	}
	tested := false
	for h := 8; h <= 40; h++ {
		o := opts(70, h)
		head, blocks, _ := cardBlocks(s, o, cardSizes[2])
		if !fits(head, blocks, o) {
			continue
		}
		tested = true
		if out := strings.Join(cardsBody(s, o), "\n"); !strings.Contains(out, "s000") || !strings.Contains(out, "s001") {
			t.Fatalf("at 70x%d a card is hidden though the short form shows both:\n%s", h, out)
		}
	}
	if !tested {
		t.Fatal("the short form never fits")
	}
}

func TestTheFilterEditsAsTheOtherLinesDo(t *testing.T) {
	m := loaded(t, tabCards)
	m.width, m.height = 110, 30
	m, _ = press(t, m, "/")
	m = typed(t, m, "infr")
	m, _ = press(t, m, "left")
	m, _ = press(t, m, "left")
	m = typed(t, m, "X")
	if m.filter != "inXfr" {
		t.Errorf("← moves the cursor and a letter goes in there: %q", m.filter)
	}
	m, _ = press(t, m, "ctrl+a")
	m = typed(t, m, "Y")
	if m.filter != "YinXfr" {
		t.Errorf("ctrl+a goes to the start: %q", m.filter)
	}
	m, _ = press(t, m, "ctrl+k")
	if m.filter != "Y" {
		t.Errorf("ctrl+k deletes to the end: %q", m.filter)
	}
	m, _ = press(t, m, "ctrl+e")
	next, _ := m.Update(tea.PasteMsg{Content: "日本🇯🇵"})
	m = next.(model)
	m, _ = press(t, m, "backspace")
	if m.filter != "Y日本" {
		t.Errorf("backspace deletes a flag whole: %q", m.filter)
	}
	m, _ = press(t, m, "enter")
	m, _ = press(t, m, "/")
	m = typed(t, m, "!")
	if m.filter != "Y日本!" {
		t.Errorf("/ again opens the filter there is, at its end: %q", m.filter)
	}
}
