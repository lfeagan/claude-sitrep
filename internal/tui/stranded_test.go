package tui

import (
	"strings"
	"testing"
)

func TestStrandedItemsAreThoseOfEndedSessions(t *testing.T) {
	s := Snapshot{Sessions: []Session{
		{ID: "a", Running: true, Queue: Queue{Count: 5}},
		{ID: "b", Running: false, Queue: Queue{Count: 2}},
		{ID: "c", Running: false, Queue: Queue{Count: 0}},
	}, Hidden: Hidden{StrandedItems: 3}}
	if got := strandedItems(s); got != 5 {
		t.Errorf("stranded items %d, want 5: the listed ended session's 2 and the 3 the listing leaves out", got)
	}
	if strandedItems(Snapshot{Sessions: s.Sessions[:1]}) != 0 {
		t.Error("a running session's items are not stranded")
	}
}

func TestTheStatusBarCountsStrandedItems(t *testing.T) {
	s := Snapshot{Sessions: []Session{{ID: "b", Running: false, Queue: Queue{Count: 2}}}}
	if got := shortSummary(s); !strings.Contains(got, "2 stranded (p)") {
		t.Errorf("the count is in the bar: %q", got)
	}
	if got := shortSummary(Snapshot{}); strings.Contains(got, "stranded") {
		t.Errorf("a count of zero is left out: %q", got)
	}
}

func TestNewlyEndedWithItems(t *testing.T) {
	running := func(r bool, n int) Snapshot {
		return Snapshot{Sessions: []Session{{ID: "a", Short: "a1b2", Running: r, Queue: Queue{Count: n}}}}
	}
	if n, items, first := newlyEndedWithItems(running(true, 3), running(false, 3)); n != 1 || items != 3 || first.ID != "a" {
		t.Errorf("ended with items: %d, %d, %q", n, items, first.ID)
	}
	for name, c := range map[string][2]Snapshot{
		"already ended": {running(false, 3), running(false, 3)},
		"no items":      {running(true, 0), running(false, 0)},
		"still running": {running(true, 3), running(true, 3)},
		"not seen yet":  {{}, running(false, 3)},
	} {
		if n, _, _ := newlyEndedWithItems(c[0], c[1]); n != 0 {
			t.Errorf("%s: counted", name)
		}
	}
}

func TestTheDashboardSaysOnceWhenASessionEndsWithItems(t *testing.T) {
	m := loaded(t, tabCards)
	snap := m.snap
	snap.Sessions = append([]Session(nil), snap.Sessions...)
	snap.Sessions[0].Running, snap.Sessions[0].Queue.Count = true, 3
	next, _ := m.Update(snapMsg{snap: snap})
	m = next.(model)
	if strings.Contains(m.statusText(), "ended with") {
		t.Fatalf("nothing ended yet: %q", m.statusText())
	}
	ended := snap
	ended.Sessions = append([]Session(nil), snap.Sessions...)
	ended.Sessions[0].Running = false
	next, _ = m.Update(snapMsg{snap: ended})
	m = next.(model)
	want := snap.Sessions[0].Label() + " ended with 3 items: p moves them to the inbox"
	if m.statusText() != want {
		t.Errorf("status %q, want %q", m.statusText(), want)
	}
	m.msg = ""
	next, _ = m.Update(snapMsg{snap: ended}) // the same snapshot again: it has ended already, so no second message
	if m = next.(model); strings.Contains(m.statusText(), "ended with") {
		t.Errorf("said again: %q", m.statusText())
	}
}

func TestTheStatusBarSaysWhenTheLastBackupIsOld(t *testing.T) {
	s := Snapshot{Sessions: []Session{{ID: "a", Running: true}}}
	if got := shortSummary(s); strings.Contains(got, "backup") {
		t.Errorf("no backup was ever made: %q", got)
	}
	s.Backup = &Backup{At: 1, Age: 3*86400 + 100, Stale: false}
	if got := shortSummary(s); strings.Contains(got, "backup") {
		t.Errorf("a recent backup: %q", got)
	}
	s.Backup.Stale = true
	if got := shortSummary(s); !strings.HasSuffix(got, "backup 3d old") {
		t.Errorf("%q", got)
	}
	var d Snapshot
	d.Backup = &Backup{Age: -7, Stale: true}
	d.sanitize()
	if d.Backup.Age != 0 {
		t.Errorf("a negative age from a document: %d", d.Backup.Age)
	}
}
