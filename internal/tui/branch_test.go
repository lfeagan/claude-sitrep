package tui

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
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
