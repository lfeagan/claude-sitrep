package render

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/lfeagan/claude-sitrep/internal/snapshot"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

func tx(s string) textsafe.Text { return textsafe.Clean(s, 0) }

func queueOf(items ...string) snapshot.Queue {
	q := snapshot.Queue{Count: len(items), Items: []textsafe.Text{}}
	for _, i := range items {
		q.Items = append(q.Items, tx(i))
	}
	return q
}

func session(id, dir, label string, q snapshot.Queue) snapshot.Session {
	return snapshot.Session{ID: "x" + "id", Short: id, Dir: tx(dir), StateLabel: label, Objective: tx("obj " + id), Progress: tx("prog"), Now: tx("now"), Queue: q}
}

func TestEmpty(t *testing.T) {
	if got := Frame(snapshot.Snapshot{}, Opts{Cols: 100}); len(got) != 0 {
		t.Errorf("%q", got)
	}
}

func TestFrame(t *testing.T) {
	snap := snapshot.Snapshot{
		Inbox:    queueOf("one", "two", "three"),
		Sessions: []snapshot.Session{session("aaaa", "proj", "working 5m", queueOf("a", "b")), session("bbbb", "a-much-longer-name", "waiting 1h", queueOf())},
		Hidden:   snapshot.Hidden{Ended: 2, StrandedItems: 3},
	}
	want := strings.Join([]string{
		"Inbox: 3 items, next: one",
		"ID    DIRECTORY           STATE       QUEUE",
		"aaaa  proj                working 5m  2 items, next: a",
		"    Objective: obj aaaa",
		"    Now:       now",
		"bbbb  a-much-longer-name  waiting 1h  empty",
		"    Objective: obj bbbb",
		"    Now:       now",
		"+2 ended (--all)",
		"3 items stranded in ended sessions (sitrep prune)",
	}, "\n")
	snap.Inbox.Items = snap.Inbox.Items[:1] // the snapshot is built with Cap 1 here
	snap.Sessions[0].Queue.Items = snap.Sessions[0].Queue.Items[:1]
	if got := strings.Join(Frame(snap, Opts{Cols: 100}), "\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestVerboseListsQueues(t *testing.T) {
	snap := snapshot.Snapshot{
		Inbox:    queueOf("one", "two", "three"),
		Sessions: []snapshot.Session{session("aaaa", "proj", "working 5m", queueOf("a", "b", "c"))},
	}
	snap.Inbox.Items = snap.Inbox.Items[:2]
	snap.Sessions[0].Queue.Items = snap.Sessions[0].Queue.Items[:2]
	want := strings.Join([]string{
		"Inbox: 3 items",
		"    1. one",
		"    2. two",
		"    +1 more",
		"ID    DIRECTORY  STATE       QUEUE",
		"aaaa  proj       working 5m  3 items",
		"    Objective: obj aaaa",
		"    Progress:  prog",
		"    Now:       now",
		"    Queue:     1. a",
		"               2. b",
		"               +1 more",
	}, "\n")
	if got := strings.Join(Frame(snap, Opts{Verbose: true, Items: 2, Cols: 100}), "\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// -n 0 adds the Progress line but lists no queue
	got := Frame(snap, Opts{Verbose: true, Items: 0, Cols: 100})
	if !strings.Contains(strings.Join(got, "\n"), "Progress:") || strings.Contains(strings.Join(got, "\n"), "Queue:") {
		t.Errorf("%q", got)
	}
}

func TestCuttingAndWidths(t *testing.T) {
	long := strings.Repeat("word ", 40)
	snap := snapshot.Snapshot{
		Inbox:    queueOf(long),
		Sessions: []snapshot.Session{session("aaaa", "世界", "working 5m", queueOf(long))},
	}
	snap.Inbox.Items = snap.Inbox.Items[:1]
	snap.Sessions[0].Queue.Items = snap.Sessions[0].Queue.Items[:1]
	for _, l := range Frame(snap, Opts{Cols: 40}) {
		if strings.HasPrefix(l, "    Objective") || strings.HasPrefix(l, "    Now") {
			continue // fields are not cut here
		}
		if w := textsafe.Width(tx(l)); w > 40 && strings.HasPrefix(l, "Inbox") {
			t.Errorf("inbox line is %d columns: %q", w, l)
		}
	}
	lines := Frame(snap, Opts{Cols: 40})
	if !strings.HasSuffix(lines[0], "…") {
		t.Errorf("the inbox line should end in an ellipsis: %q", lines[0])
	}
	// the queue column keeps at least 10 columns, however narrow the terminal
	row := Frame(snap, Opts{Cols: 30})[2]
	if !strings.Contains(row, "…") || textsafe.Width(tx(row[strings.LastIndex(row, "  ")+2:])) > 10 {
		t.Errorf("row %q", row)
	}
	// a wide directory name pads by columns
	if !strings.HasPrefix(lines[2], "aaaa  世界       working 5m") {
		t.Errorf("padding: %q", lines[2])
	}
}

func TestEveryLineIsClean(t *testing.T) {
	s := session("aaaa", "d\x1b]0;x\x07ir", "working 5m", queueOf("q\x1b[31m\u202e1"))
	s.Objective = textsafe.Clean("o\x1b[0m\u009b", 0)
	for _, l := range Frame(snapshot.Snapshot{Sessions: []snapshot.Session{s}}, Opts{Verbose: true, Items: 5, Cols: 100}) {
		for _, r := range l {
			if r < 0x20 || (r >= 0x7f && r < 0xa0) || r == 0x202e {
				t.Errorf("line %q holds %U", l, r)
			}
		}
	}
}

func TestOptsCap(t *testing.T) {
	if (Opts{Verbose: true, Items: 7}).Cap() != 7 || (Opts{Verbose: true, Items: 0}).Cap() != 1 || (Opts{Items: 7}).Cap() != 1 {
		t.Error("Cap is wrong")
	}
}

func TestAliasWidensTheFirstColumn(t *testing.T) {
	a, b, c := session("aaaa", "proj", "working", queueOf()), session("bbbb", "proj", "working", queueOf()), session("cccc", "proj", "working", queueOf())
	b.Alias = "sitrep"
	c.Alias = "a-name-that-is-much-too-long-for-the-column"
	got := Frame(snapshot.Snapshot{Sessions: []snapshot.Session{a, b, c}}, Opts{Cols: 100})
	var rows []string
	for _, l := range got {
		if !strings.HasPrefix(l, "    ") && !strings.HasPrefix(l, "+") {
			rows = append(rows, l)
		}
	}
	if len(rows) != 4 {
		t.Fatalf("rows %q", rows)
	}
	for _, r := range rows {
		if i := strings.Index(r, "proj"); i >= 0 && utf8.RuneCountInString(r[:i]) != 21 {
			t.Errorf("the second column starts at %d in %q", utf8.RuneCountInString(r[:i]), r)
		}
	}
	if !strings.HasPrefix(rows[2], "sitrep (bbbb)  ") || !strings.HasPrefix(rows[3], "a-name-that… (cccc)  ") || !strings.HasPrefix(rows[1], "aaaa  ") {
		t.Errorf("rows %q", rows)
	}
	// without an alias the column is four wide, as before
	if got := Frame(snapshot.Snapshot{Sessions: []snapshot.Session{a}}, Opts{Cols: 100}); !strings.HasPrefix(got[0], "ID    DIRECTORY") {
		t.Errorf("%q", got)
	}
}

func TestFrameListsABranchUnderItsParent(t *testing.T) {
	mk := func(id string, parent state.ID) snapshot.Session {
		s := session(id, "proj", "working 5m", queueOf())
		s.ID, s.Parent = state.ID(id+"-full"), parent
		return s
	}
	kid := mk("kidd", "mom0-full")
	kid.Alias = "why-slow"
	snap := snapshot.Snapshot{Sessions: []snapshot.Session{kid, mk("othr", ""), mk("mom0", ""), mk("orph", "gone-full"), mk("gkid", "kidd-full")}}
	out := strings.Join(Frame(snap, Opts{Cols: 100}), "\n")
	row := func(label string) string {
		return label + strings.Repeat(" ", 17-len([]rune(label))) + "  proj       working 5m  empty"
	}
	want := []string{row("othr"), row("mom0"), row("└ why-slow (kidd)"), row("  └ gkid"), row("orph") + "\n    Branch of: gone\n    Objective: obj orph"}
	last := -1
	for _, w := range want {
		i := strings.Index(out, w)
		if i < 0 || i < last {
			t.Fatalf("missing or out of order %q in\n%s", w, out)
		}
		last = i
	}
	if strings.Count(out, "Branch of:") != 1 {
		t.Errorf("a Branch under its parent says nothing more:\n%s", out)
	}
}

func TestVerboseNamesTheAgent(t *testing.T) {
	s := session("aaaa", "proj", "working 5m", queueOf())
	an := tx("unifi-6d")
	s.Running, s.AgentName = true, &an
	out := strings.Join(Frame(snapshot.Snapshot{Sessions: []snapshot.Session{s}}, Opts{Verbose: true, Cols: 100}), "\n")
	if !strings.Contains(out, "    Message:   unifi-6d (its name for SendMessage)") {
		t.Errorf("%s", out)
	}
	if out := strings.Join(Frame(snapshot.Snapshot{Sessions: []snapshot.Session{s}}, Opts{Cols: 100}), "\n"); strings.Contains(out, "Message:") {
		t.Error("only with -v")
	}
}
