package backup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// archiveOf backs up a state folder and reads the archive back, as a restore on another machine would.
func archiveOf(t *testing.T, st state.Store) *Archive {
	t.Helper()
	files, _, err := Collect(st, true)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Bytes(NewManifest(files, "1.0.6", "mbp", at), files, at)
	if err != nil {
		t.Fatal(err)
	}
	a, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func texts(q queue.Queue, id state.ID) string { return strings.Join(q.Texts(id), "|") }

func TestRestoreMergesIntoSessionsThatExistAndTheInboxForTheRest(t *testing.T) {
	src := newStore(t)
	os.WriteFile(filepath.Join(src.Dir, "inbox.queue"), []byte("i1\ni2\n"), 0o600)
	put(t, src, "abc123", "notes", "Objective: here\n")
	put(t, src, "abc123", "queue", "a\nb\nb\n")
	put(t, src, "ghost99", "notes", "Objective: Trim the roadmap, then ship\n")
	put(t, src, "ghost99", "cwd", "/work/sitrep\n")
	put(t, src, "ghost99", "alias", "ghost\n")
	put(t, src, "ghost99", "queue", "g1\ni1\n")
	a := archiveOf(t, src)

	dst := newStore(t)
	put(t, dst, "abc123", "notes", "Objective: here\n")
	put(t, dst, "abc123", "queue", "a\nb\n")
	os.WriteFile(filepath.Join(dst.Dir, "inbox.queue"), []byte("i2\n"), 0o600)
	q := queue.Queue{Store: dst}

	p, err := MakePlan(dst, a)
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(q, "abc123"); got != "a|b" {
		t.Fatalf("a plan writes nothing: %s", got)
	}
	if _, err := os.Stat(dst.SessionDir("ghost99")); !os.IsNotExist(err) {
		t.Fatalf("a plan made a folder: %v", err)
	}
	if len(p.Queues) != 2 || p.Adds() != 4 {
		t.Fatalf("%+v", p.Queues)
	}
	byDest := map[state.ID]QueuePlan{}
	for _, qp := range p.Queues {
		byDest[qp.Dest] = qp
	}
	if in := byDest[state.Inbox]; len(in.Add) != 3 || in.Skipped != 1 || in.Add[0].Text.String() != "i1" || in.Add[2].Text.String() != "i1" {
		t.Errorf("the inbox: %+v: i2 is there, and i1 comes twice, from the inbox and from the vanished session", in)
	}
	if in := byDest[state.Inbox]; in.Add[1].From == "" || !strings.Contains(in.Add[1].From, "ghost sitrep") || !strings.Contains(in.Add[1].From, `"Trim the roadmap, then ship"`) || in.Add[0].From != "" {
		t.Errorf("where an item came from: %q and %q", in.Add[0].From, in.Add[1].From)
	}
	if s := byDest["abc123"]; len(s.Add) != 1 || s.Add[0].Text.String() != "b" || s.Skipped == 0 {
		t.Errorf("the session: %+v: it has a and b already, and the archive has b twice", s)
	}

	for _, o := range Apply(dst, p) {
		if o.Err != nil {
			t.Fatalf("%s: %v", o.What, o.Err)
		}
	}
	if got := texts(q, "abc123"); got != "a|b|b" {
		t.Errorf("session queue %q", got)
	}
	if got := texts(q, state.Inbox); got != "i2|i1|g1|i1" {
		t.Errorf("inbox %q", got)
	}
	if _, err := os.Stat(dst.SessionDir("ghost99")); !os.IsNotExist(err) {
		t.Errorf("a restore made a session folder: %v", err)
	}
	// run it again: nothing is added twice
	p2, err := MakePlan(dst, a)
	if err != nil || p2.Adds() != 0 {
		t.Errorf("a second plan: %d to add, %v", p2.Adds(), err)
	}
	for _, o := range Apply(dst, p2) {
		if o.Err != nil || strings.Contains(o.What, "added 1") {
			t.Errorf("a second restore: %+v", o)
		}
	}
	if got := texts(q, state.Inbox); got != "i2|i1|g1|i1" {
		t.Errorf("inbox after the second restore %q", got)
	}
}

func TestRestoreSetsNamesOnlyWhereTheyFit(t *testing.T) {
	src := newStore(t)
	for id, name := range map[state.ID]string{"abc123": "deck", "def456": "work", "ghi789": "gone", "jkl012": "taken"} {
		put(t, src, id, "notes", "Objective: x\n")
		put(t, src, id, "alias", name+"\n")
	}
	put(t, src, "mno345", "notes", "Objective: x\n")
	put(t, src, "mno345", "alias", "Not Valid\n")
	a := archiveOf(t, src)

	dst := newStore(t)
	for _, id := range []state.ID{"abc123", "def456", "jkl012", "mno345", "holder1"} {
		put(t, dst, id, "notes", "Objective: x\n")
	}
	put(t, dst, "def456", "alias", "old\n")
	put(t, dst, "holder1", "alias", "taken\n")
	p, err := MakePlan(dst, a)
	if err != nil {
		t.Fatal(err)
	}
	got := map[state.ID]AliasPlan{}
	for _, ap := range p.Aliases {
		got[ap.ID] = ap
	}
	if !got["abc123"].Set {
		t.Errorf("a free name for a session with none: %+v", got["abc123"])
	}
	for id, why := range map[state.ID]string{"def456": "already", "ghi789": "not here", "jkl012": "held by hold", "mno345": "not a valid"} {
		if ap := got[id]; ap.Set || !strings.Contains(ap.Why, why) {
			t.Errorf("%s: %+v, want a skip that says %q", id, ap, why)
		}
	}
	for _, o := range Apply(dst, p) {
		if o.Err != nil {
			t.Errorf("%+v", o)
		}
	}
	if dst.Alias("abc123") != "deck" || dst.Alias("def456") != "old" || dst.Alias("jkl012") != "" || dst.Alias("holder1") != "taken" {
		t.Errorf("names: %q %q %q %q", dst.Alias("abc123"), dst.Alias("def456"), dst.Alias("jkl012"), dst.Alias("holder1"))
	}
	if p.Names() != 1 {
		t.Errorf("%d names", p.Names())
	}
}

func TestRestoredItemsAreCleanedAndCut(t *testing.T) {
	src := newStore(t)
	put(t, src, "abc123", "notes", "Objective: x\n")
	put(t, src, "abc123", "queue", "red\x1b[31m text ‮bidi\n"+strings.Repeat("y", 500)+"\n   \n")
	a := archiveOf(t, src)
	dst := newStore(t)
	put(t, dst, "abc123", "notes", "Objective: x\n")
	p, err := MakePlan(dst, a)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range Apply(dst, p) {
		if o.Err != nil {
			t.Fatal(o.Err)
		}
	}
	items := queue.Queue{Store: dst}.Texts("abc123")
	if len(items) != 2 || strings.ContainsAny(items[0], "\x1b‮") || len([]rune(items[1])) != queue.MaxItem {
		t.Errorf("%q", items)
	}
	for _, ad := range p.Queues[0].Add {
		if strings.ContainsAny(ad.Text.String(), "\x1b‮") {
			t.Errorf("the plan shows %q", ad.Text.String())
		}
	}
}

func TestAQueueOfTooManyItemsIsRefused(t *testing.T) {
	src := newStore(t)
	put(t, src, "abc123", "notes", "Objective: x\n")
	put(t, src, "abc123", "queue", strings.Repeat("item\n", MaxQueueItems+1))
	a := archiveOf(t, src)
	if _, err := MakePlan(newStore(t), a); err == nil || !strings.Contains(err.Error(), "more than") {
		t.Errorf("%v", err)
	}
}

func TestApplyStopsAtABusyLockAndSaysWhatWasNotDone(t *testing.T) {
	src := newStore(t)
	put(t, src, "abc123", "notes", "Objective: x\n")
	put(t, src, "def456", "notes", "Objective: x\n")
	put(t, src, "abc123", "queue", "a\n")
	put(t, src, "def456", "queue", "d\n")
	a := archiveOf(t, src)
	dst := newStore(t)
	put(t, dst, "abc123", "notes", "Objective: x\n")
	put(t, dst, "def456", "notes", "Objective: x\n")
	p, err := MakePlan(dst, a)
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := dst.Lock()
	if err != nil {
		t.Fatal(err)
	}
	out := Apply(dst, p)
	unlock()
	if len(out) != 2 || !errors.Is(out[0].Err, state.ErrBusy) || out[1].Err == nil || !strings.Contains(out[1].Err.Error(), "run the restore again") {
		t.Errorf("%+v", out)
	}
	// and the second try finishes the job
	for _, o := range Apply(dst, p) {
		if o.Err != nil {
			t.Fatal(o.Err)
		}
	}
	if texts(queue.Queue{Store: dst}, "abc123") != "a" || texts(queue.Queue{Store: dst}, "def456") != "d" {
		t.Error("the second try did not finish")
	}
}

func TestAQueueFileOfMillionsOfLinesIsRefusedWithoutBuildingThem(t *testing.T) {
	data := []byte(strings.Repeat("a\n", 2<<20)) // 4 MiB, 2 million items
	if _, err := parseItems(data, MaxQueueItems); err == nil || !strings.Contains(err.Error(), "more than") {
		t.Errorf("%v", err)
	}
	blank := []byte(strings.Repeat("\n", 4<<20))
	if items, err := parseItems(blank, MaxQueueItems); err != nil || len(items) != 0 {
		t.Errorf("blank lines are no items: %d, %v", len(items), err)
	}
}

func TestAFolderWithNoNotesIsAPlaceForItsQueue(t *testing.T) {
	src := newStore(t)
	put(t, src, "early01", "queue", "queued before any hook ran\n")
	a := archiveOf(t, src)
	dst := newStore(t)
	put(t, dst, "early01", "queue", "")
	p, err := MakePlan(dst, a)
	if err != nil || len(p.Queues) != 1 || p.Queues[0].Dest != "early01" {
		t.Fatalf("%+v, %v", p.Queues, err)
	}
	for _, o := range Apply(dst, p) {
		if o.Err != nil {
			t.Fatal(o.Err)
		}
	}
	if got := texts(queue.Queue{Store: dst}, "early01"); got != "queued before any hook ran" {
		t.Errorf("%q", got)
	}
}

func TestApplyDoesNotRenameASessionThatWasNamedInTheMeantime(t *testing.T) {
	src := newStore(t)
	put(t, src, "abc123", "notes", "Objective: x\n")
	put(t, src, "abc123", "alias", "deck\n")
	a := archiveOf(t, src)
	dst := newStore(t)
	put(t, dst, "abc123", "notes", "Objective: x\n")
	p, err := MakePlan(dst, a)
	if err != nil || p.Names() != 1 {
		t.Fatalf("%v", err)
	}
	if _, err := dst.SetAlias("abc123", "mine"); err != nil { // between the plan and the write
		t.Fatal(err)
	}
	for _, o := range Apply(dst, p) {
		if o.Err != nil {
			t.Errorf("%+v", o)
		}
	}
	if dst.Alias("abc123") != "mine" {
		t.Errorf("a name the user gave was overwritten: %q", dst.Alias("abc123"))
	}
}

func TestApplyMakesNoFolderForASessionThatWentAwayAfterThePlan(t *testing.T) {
	src := newStore(t)
	put(t, src, "abc123", "notes", "Objective: x\n")
	put(t, src, "abc123", "queue", "a\n")
	put(t, src, "abc123", "alias", "deck\n")
	a := archiveOf(t, src)
	dst := newStore(t)
	put(t, dst, "abc123", "notes", "Objective: x\n")
	p, err := MakePlan(dst, a)
	if err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(dst.SessionDir("abc123")) // gone between the plan and the write
	out := Apply(dst, p)
	failed := 0
	for _, o := range out {
		if o.Err != nil {
			failed++
		}
	}
	if failed == 0 {
		t.Errorf("%+v", out)
	}
	if _, err := os.Lstat(dst.SessionDir("abc123")); !os.IsNotExist(err) {
		t.Errorf("a folder was made: %v", err)
	}
}
