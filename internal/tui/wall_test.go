package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

// wallSnap is n sessions in every state, with and without a queue, and with text of every length, in the order a snapshot has them.
func wallSnap(n int) Snapshot {
	s := Snapshot{Version: 1, Generated: 1_800_000_000, Registry: "ok", Inbox: Queue{Count: 2, Items: []string{"a", "b"}}}
	states := []struct {
		state, label string
		needs, snz   bool
	}{{"waiting", "waiting 3m", true, false}, {"working", "working 20s", false, false}, {"waiting", "waiting 40m", true, false}, {"waiting", "waiting 1h", false, true}}
	for i := 0; i < n; i++ {
		st := states[i%len(states)]
		x := Session{
			ID: fmt.Sprintf("s%03d-%03d", i, i), Short: fmt.Sprintf("s%03d", i), Dir: fmt.Sprintf("project-%d", i), Running: true,
			State: st.state, StateLabel: st.label, NeedsInput: st.needs, Snoozed: st.snz, Highlight: st.state == "working",
			Objective: fmt.Sprintf("Objective %d: a goal that is rather long, to see where it is cut %s", i, strings.Repeat("word ", i%7)),
			Progress:  fmt.Sprintf("progress %d", i), Now: fmt.Sprintf("now %d 日本語のテキスト", i),
		}
		if i%3 != 0 { // a queue for two sessions in three
			x.Queue = Queue{Count: i%5 + 1, Items: []string{fmt.Sprintf("the next item of %d, which is long enough to be cut", i)}}
		}
		if i%4 == 1 {
			x.Context = &Context{UsedPercent: 62, Window: 1_000_000}
		}
		if i%6 == 5 {
			x.Now = ""
		}
		s.Sessions = append(s.Sessions, x)
	}
	return s
}

func TestEveryTileOfASizeHasTheSameRows(t *testing.T) {
	s := wallSnap(24)
	for size := 0; size < wallSizes; size++ {
		for _, cw := range []int{1, 5, 12, 27, 60} {
			for _, x := range s.Sessions {
				rows := tileRows(x, size, cw)
				if len(rows) != wallRows[size] {
					t.Fatalf("size %s: %d rows for %s, want %d", wallSizeNames[size], len(rows), x.ID, wallRows[size])
				}
				for _, r := range rows {
					if ansi.StringWidth(r) > cw {
						t.Fatalf("size %s width %d: %q is %d wide", wallSizeNames[size], cw, r, ansi.StringWidth(r))
					}
				}
			}
		}
	}
	// a session with no queue and one with a long queue are as high as each other
	none, some := tileRows(Session{ID: "a", Running: true}, wallStandard, 30), tileRows(Session{ID: "b", Running: true, Queue: Queue{Count: 9, Items: []string{"x"}}}, wallStandard, 30)
	if len(none) != len(some) || none[2] != "no queue" || !strings.HasPrefix(some[2], "9 queued: x") {
		t.Errorf("queue row: %q and %q", none, some)
	}
}

func TestWallLayoutHoldsAtEverySize(t *testing.T) {
	s := wallSnap(25)
	ids := visibleIDs(s, tabWall, false, 0, "")
	for size := 0; size < wallSizes; size++ {
		for w := 1; w <= 150; w += 7 {
			for h := 3; h <= 40; h += 3 {
				for _, sel := range []string{ids[0], ids[len(ids)/2], ids[len(ids)-1]} {
					var cells []wallCell
					out := render(s, tabWall, "", viewOpts{Width: w, Height: h, Size: size, Sel: sel, Theme: plainTheme(), Cells: &cells})
					lines := strings.Split(out, "\n")
					if len(lines) > h {
						t.Fatalf("size %d %dx%d: %d lines", size, w, h, len(lines))
					}
					for _, l := range lines {
						if ansi.StringWidth(l) > w {
							t.Fatalf("size %d %dx%d: %q is %d wide", size, w, h, l, ansi.StringWidth(l))
						}
					}
					room := h - 2 - 1 - 1 - wallRows[size] // tab bar, rule, summary, status bar, one tile
					if room < 0 {
						continue
					}
					seen := map[string]bool{}
					for _, c := range cells {
						seen[c.ID] = true
						if c.Y1-c.Y0+1 != wallRows[size] || c.X1 < c.X0 {
							t.Fatalf("size %d %dx%d: cell %+v is not one tile", size, w, h, c)
						}
						if c.Y1 >= len(lines) {
							t.Fatalf("size %d %dx%d: cell %+v is below the screen", size, w, h, c)
						}
					}
					if !seen[sel] {
						t.Fatalf("size %d %dx%d: the selected tile %s is not on screen:\n%s", size, w, h, sel, out)
					}
				}
			}
		}
	}
}

func TestWallCountsTheTilesAboveAndBelow(t *testing.T) {
	s := wallSnap(25)
	ids := visibleIDs(s, tabWall, false, 0, "")
	var cells []wallCell
	o := viewOpts{Width: 100, Height: 14, Sel: ids[24], Theme: plainTheme(), Cells: &cells} // 3 columns, standard
	out := render(s, tabWall, "", o)
	cols := wallCols(100, 25)
	if cols != 3 {
		t.Fatalf("columns: %d", cols)
	}
	shown := map[string]bool{}
	for _, c := range cells {
		shown[c.ID] = true
	}
	first := -1
	for i, id := range ids {
		if shown[id] {
			first = i
			break
		}
	}
	if !strings.Contains(out, fmt.Sprintf("+%d above", first)) || strings.Contains(out, "more") {
		t.Errorf("the last tile is on screen, with %d tiles above and none below:\n%s", first, out)
	}
	o.Sel = ids[0]
	out = render(s, tabWall, "", o)
	want := len(ids) - len(cells)
	if !strings.Contains(out, fmt.Sprintf("+%d more", want)) || strings.Contains(out, "above") {
		t.Errorf("the first tile is on screen, with %d below:\n%s", want, out)
	}
}

func TestWallOrdersTheSessionsThatNeedYouFirst(t *testing.T) {
	s := wallSnap(12)
	ids := visibleIDs(s, tabWall, false, 0, "")
	need := true
	for _, id := range ids {
		x := byIDof(s, id)
		if !x.NeedsInput {
			need = false
		} else if !need {
			t.Fatalf("a session that needs you comes after one that does not: %v", ids)
		}
	}
}

func byIDof(s Snapshot, id string) Session {
	for _, x := range s.Sessions {
		if x.ID == id {
			return x
		}
	}
	return Session{}
}

func wallModel(t *testing.T, n int) model {
	t.Helper()
	m := newModel("x", 0, tabWall)
	m.width, m.height = 100, 40 // three columns
	next, _ := m.Update(snapMsg{snap: wallSnap(n)})
	return next.(model)
}

func TestWallKeysMoveAcrossAndDownTheGrid(t *testing.T) {
	m := wallModel(t, 7) // rows of 3, 3 and 1
	ids := m.visible()
	idx := func() int {
		for i, id := range ids {
			if id == m.selID {
				return i
			}
		}
		return -1
	}
	if idx() != 0 {
		t.Fatalf("the first tile is selected: %d", idx())
	}
	for _, step := range []struct {
		key  string
		want int
	}{{"l", 1}, {"right", 2}, {"j", 5}, {"down", 6}, {"h", 5}, {"left", 4}, {"k", 1}, {"up", 1}, {"h", 0}} {
		m, _ = press(t, m, step.key)
		if idx() != step.want {
			t.Fatalf("%s: tile %d, want %d", step.key, idx(), step.want)
		}
	}
	m, _ = press(t, m, "G")
	m, _ = press(t, m, "j")
	if idx() != 6 {
		t.Errorf("j at the last row stays: %d", idx())
	}
	m, _ = press(t, m, "g")
	m, _ = press(t, m, "g")
	if idx() != 0 {
		t.Errorf("gg: %d", idx())
	}
	// a short last row: down from the middle of the row above goes to the last tile there is
	m, _ = press(t, m, "j")
	m, _ = press(t, m, "l")
	m, _ = press(t, m, "j")
	if idx() != 6 {
		t.Errorf("down into a short row: %d", idx())
	}
	// tab, not h and l, changes tab
	if m2, _ := press(t, m, "tab"); m2.tab != tabCards {
		t.Errorf("tab leaves the Wall: %d", m2.tab)
	}
	if m2, _ := press(t, m, "h"); m2.tab != tabWall {
		t.Errorf("h stays on the Wall: %d", m2.tab)
	}
}

func TestShiftSSizesTheWallAndSSorts(t *testing.T) {
	m := wallModel(t, 7)
	for _, want := range []int{wallRoomy, wallCompact, wallStandard} {
		m, _ = press(t, m, "S")
		if m.wallSize != want {
			t.Fatalf("S: size %d, want %d", m.wallSize, want)
		}
	}
	if v := m.View().Content; !strings.Contains(v, "S size") || !strings.Contains(v, "s sort") {
		t.Errorf("the tab names both keys:\n%s", v)
	}
	// s sorts the Wall, as it sorts the Cards: they share the sort, and the Table has its own
	by := m.cardsBy
	m, _ = press(t, m, "s")
	if m.cardsBy != (by+1)%sortCount || m.wallSize != wallStandard {
		t.Errorf("s sorts and leaves the size: sort %d size %d", m.cardsBy, m.wallSize)
	}
	if note := strings.Split(m.View().Content, "\n")[2]; !strings.Contains(note, "sort: activity") || !strings.Contains(note, "size: standard") {
		t.Errorf("the Wall says how it is sorted and sized, on a line of its own: %q", note)
	}
	top := loaded(t, tabTable)
	if top2, _ := press(t, top, "s"); top2.wallSize != 0 || top2.sortBy == 0 || top2.cardsBy != 0 {
		t.Error("s on the Table sorts the Table alone")
	}
	if top3, _ := press(t, top, "S"); top3.statusText() != "the Table has no size" {
		t.Errorf("S on the Table says it has no size: %q", top3.statusText())
	}
}

func TestTheWallSortsByTheKeyAndKeepsItsDefaultOrder(t *testing.T) {
	m := wallModel(t, 7)
	first := m.visible()
	if strings.Contains(m.View().Content, "sort:") {
		t.Error("the default order says nothing: no row is spent")
	}
	for i := 0; i < sortCount; i++ {
		m, _ = press(t, m, "s")
	}
	if got := m.visible(); strings.Join(got, ",") != strings.Join(first, ",") {
		t.Error("five presses come back to where it began")
	}
	// sorted by activity the order is by the time of the last change
	m, _ = press(t, m, "s")
	if cardsSort(m.cardsBy) != sortActivity {
		t.Fatalf("the second sort of the cycle: %d", cardsSort(m.cardsBy))
	}
}

func TestWallClickSelectsATileAndDoubleClickJumps(t *testing.T) {
	m := wallModel(t, 7)
	m.mouse = true
	clock := time.Unix(1000, 0)
	m.now = func() time.Time { return clock }
	var cells []wallCell
	render(m.snap, m.tab, "", viewOpts{Width: m.width, Height: m.height, Size: m.wallSize, Sel: m.selID, Theme: plainTheme(), Cells: &cells})
	target := cells[4]
	click := tea.MouseClickMsg{X: target.X0 + 3, Y: target.Y0 + 1, Button: tea.MouseLeft}
	next, cmd := m.Update(click)
	m = next.(model)
	if m.selID != target.ID || cmd != nil {
		t.Fatalf("a click selects the tile: %q want %q", m.selID, target.ID)
	}
	next, cmd = m.Update(click)
	if cmd == nil || !next.(model).acting {
		t.Error("a second click on it jumps")
	}
	// the gap between tiles, and the summary line, select nothing
	m.selID = cells[0].ID
	gap := tea.MouseClickMsg{X: cells[0].X1 + 1, Y: cells[0].Y0, Button: tea.MouseLeft}
	if next, _ := m.Update(gap); next.(model).selID != cells[0].ID {
		t.Error("the gap between two tiles is no tile")
	}
}

func TestWallGolden(t *testing.T) {
	s := wallSnap(11)
	ids := visibleIDs(s, tabWall, false, 0, "")
	for size := 0; size < wallSizes; size++ {
		o := viewOpts{Width: 100, Height: 26, Size: size, Sel: ids[4], Theme: plainTheme()}
		golden(t, "wall_"+wallSizeNames[size]+"_100x26", render(s, tabWall, "", o))
	}
	golden(t, "wall_narrow_standard_40x24", render(s, tabWall, "", viewOpts{Width: 40, Height: 24, Sel: ids[1], Theme: plainTheme()}))
}

func TestWallTabByNameAndHelp(t *testing.T) {
	if n, err := tabByName("wall"); err != nil || n != tabWall {
		t.Errorf("--tab wall: %d %v", n, err)
	}
	if _, err := tabByName("bogus"); err == nil || !strings.Contains(err.Error(), "wall") {
		t.Errorf("the error names the tabs: %v", err)
	}
	h := helpScreen(100, 60, false, 0, plainTheme())
	for _, want := range []string{"Wall", "h, l, j, k"} {
		if !strings.Contains(h, want) {
			t.Errorf("the help should say %q", want)
		}
	}
}

func TestArrowsLeaveTheWallAtItsEnds(t *testing.T) {
	m := wallModel(t, 5)
	ids := m.visible()
	// walk in with the right arrow from Cards, and out the same way
	w := loaded(t, tabCards)
	w, _ = press(t, w, "right")
	w, _ = press(t, w, "right")
	if w.tab != tabWall {
		t.Fatalf("two right arrows reach the Wall: %d", w.tab)
	}
	for _, key := range []string{"left", "h"} {
		if x, _ := press(t, w, key); x.tab != tabTable {
			t.Errorf("%s on the first tile goes back to the tab it came from: %d", key, x.tab)
		}
	}
	// in the middle they move between tiles, and at the last tile they go on to the next tab
	m, _ = press(t, m, "right")
	if m.tab != tabWall || m.selID != ids[1] {
		t.Fatalf("right moves a tile: tab %d sel %q", m.tab, m.selID)
	}
	m, _ = press(t, m, "G")
	if x, _ := press(t, m, "right"); x.tab != tabCards {
		t.Errorf("right on the last tile goes to the next tab, which wraps to Cards: %d", x.tab)
	}
	// and the same from the other side: left from Cards wraps to the Wall, on its last tile, and right walks out again
	back, _ := press(t, loaded(t, tabCards), "left")
	if back.tab != tabWall || back.selID != back.visible()[len(back.visible())-1] {
		t.Fatalf("left from Cards lands on the last tile of the Wall: tab %d sel %q", back.tab, back.selID)
	}
	if x, _ := press(t, back, "right"); x.tab != tabCards {
		t.Errorf("right walks out again: %d", x.tab)
	}
	if x, _ := press(t, m, "left"); x.tab != tabWall || x.selID != ids[3] {
		t.Errorf("left on the last tile moves a tile: tab %d sel %q", x.tab, x.selID)
	}
	// an empty Wall has no tile to move to, so the arrows change tab
	e := newModel("x", 0, tabWall)
	if x, _ := press(t, e, "right"); x.tab != tabCards {
		t.Errorf("an empty Wall: %d", x.tab)
	}
}

func TestWallPicksCompactWhenTheTilesDoNotFit(t *testing.T) {
	size := func(n, h int, set bool, chosen int) int {
		return wallSizeFor(wallSnap(n), viewOpts{Width: 100, Height: h, Auto: !set, Size: chosen})
	}
	if got := size(4, 22, false, 0); got != wallStandard {
		t.Errorf("a few sessions get the standard tiles: %d", got)
	}
	if got := size(15, 22, false, 0); got != wallCompact {
		t.Errorf("sessions that do not fit get the compact tiles: %d", got)
	}
	if got := size(15, 22, true, wallRoomy); got != wallRoomy {
		t.Errorf("a chosen size is kept: %d", got)
	}
	m := loaded(t, tabWall)
	m.snap = wallSnap(15)
	m.width, m.height = 100, 26
	if m.wallNow() != wallCompact {
		t.Fatalf("the dashboard starts compact: %d", m.wallNow())
	}
	if m, _ = press(t, m, "S"); !m.wallSet || m.wallSize != wallStandard {
		t.Errorf("S moves on from the size shown: set %v size %d", m.wallSet, m.wallSize)
	}
}

func TestWallUpAndDownStayPutWhenThereIsNoRowThere(t *testing.T) {
	m := wallModel(t, 3) // one row of three
	m, _ = press(t, m, "l")
	mid := m.selID
	for _, k := range []string{"j", "k", "down", "up"} {
		m, _ = press(t, m, k)
		if m.selID != mid {
			t.Fatalf("%s moved the selection off the middle tile of the only row", k)
		}
	}
}

func TestFewSessionsOnAWideScreenGetWiderTiles(t *testing.T) {
	for _, c := range []struct{ width, n, cols, tile int }{
		{200, 2, 2, 80},  // two tiles, grown to the most a tile takes
		{200, 4, 4, 50},  // grown into the room
		{200, 7, 6, 33},  // six columns, as before
		{200, 1, 1, 80},  // one tile does not take the screen
		{100, 25, 3, 33}, // many sessions: as before
		{29, 5, 1, 29},   // narrower than a tile
		{120, 0, 1, 80},  // nothing to show
		{1000, 3, 3, 80}, // the cap holds
		{60, 2, 2, 30},   // the least a tile is
	} {
		cols := wallCols(c.width, c.n)
		if cols != c.cols || wallTileWidth(c.width, cols) != c.tile {
			t.Errorf("%d wide, %d sessions: %d columns of %d, want %d of %d", c.width, c.n, cols, wallTileWidth(c.width, cols), c.cols, c.tile)
		}
	}
	// drawn: two sessions at 200 wide fill 80 columns each, and the text is cut later than at 30
	s := wallSnap(2)
	var cells []wallCell
	out := render(s, tabWall, "", viewOpts{Width: 200, Height: 14, Theme: plainTheme(), Cells: &cells})
	if len(cells) != 2 || cells[1].X0 != 80 || cells[0].X1-cells[0].X0 < 70 {
		t.Errorf("tiles: %+v\n%s", cells, out)
	}
	for _, l := range strings.Split(out, "\n") {
		if ansi.StringWidth(l) > 200 {
			t.Errorf("a line is wider than the screen: %q", l)
		}
	}
}

func TestTheWallKeysFollowTheColumnsOfAFewSessions(t *testing.T) {
	m := wallModel(t, 2)
	m.width = 200
	m, _ = press(t, m, "l")
	first := m.selID
	m, _ = press(t, m, "j") // one row only: nothing below
	if m.selID != first {
		t.Errorf("j on a single row moved: %q", m.selID)
	}
}

// The queue line of a tile is in the language in use, so a Chinese tile has no English in it.
func TestTheWallTilesFollowTheLanguageInUse(t *testing.T) {
	defer i18n.Use("en")
	s := wallSnap(6)
	s.Sessions[1].Queue = Queue{Count: 3, Items: []string{"写迁移说明文档"}}
	s.Sessions[2].Queue = Queue{Count: 2}
	s.Sessions[3].Queue = Queue{}
	for _, c := range []struct {
		lang string
		want []string
		leak []string
	}{
		{"en", []string{"3 queued: 写迁移说明文档", "2 queued", "no queue"}, nil},
		{"zh-Hans", []string{"3 项排队：写迁移说明文档", "2 项排队", "无队列"}, []string{"queued", "no queue", "wall."}},
	} {
		i18n.Use(c.lang)
		var rows []string
		for _, x := range s.Sessions {
			rows = append(rows, tileRows(x, wallRoomy, 60)...)
		}
		out := strings.Join(rows, "\n")
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("%s: no %q in:\n%s", c.lang, w, out)
			}
		}
		for _, l := range c.leak {
			if strings.Contains(out, l) {
				t.Errorf("%s: %q shows in:\n%s", c.lang, l, out)
			}
		}
	}
}

// "more" of the items of a queue counts items (项), and "more" of the sessions counts sessions (个). The colour tool's empty line is a word too.
func TestMoreItemsAndNoneFollowTheLanguageInUse(t *testing.T) {
	defer i18n.Use("en")
	i18n.Use("zh-Hans")
	lines := queueLines("队列", Queue{Count: 5, Items: []string{"一", "二"}}, 60, 10, 2, 0)
	if out := strings.Join(lines, "\n"); !strings.Contains(out, "还有 5 项") || strings.Contains(out, "more") {
		t.Errorf("the items of a queue:\n%s", out)
	}
	if got := i18n.T("more", "n", 3); got != "还有 3 个" {
		t.Errorf("more sessions: %q", got)
	}
	if got := orNone(""); got != "（无）" {
		t.Errorf("orNone: %q", got)
	}
	i18n.Use("en")
	if got := orNone(""); got != "(none)" {
		t.Errorf("orNone in English: %q", got)
	}
}
