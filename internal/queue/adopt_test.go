package queue

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/histlog"
	"github.com/lfeagan/claude-sitrep/internal/notes"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// adoptQueue has an ended session "old" with three items, a name and a pinned Objective, and a new session "new" with nothing.
func adoptQueue(t *testing.T) Queue {
	t.Helper()
	q := newQueue(t, "old", "a\nb\n\nc\n")
	q.Store.EnsureSession("new")
	if err := q.Store.WriteFile(q.Store.Path("old", "alias"), []byte("deck\n")); err != nil {
		t.Fatal(err)
	}
	if err := (notes.Notes{Store: q.Store}).Pin("old", textsafe.Clean("ship it", 0)); err != nil {
		t.Fatal(err)
	}
	return q
}

func TestAdoptMovesItemsNameAndPin(t *testing.T) {
	q := adoptQueue(t)
	q.Store.WriteFile(q.Store.Path("new", "queue"), nil)
	r, err := q.Adopt("old", "new", false, false, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, q, "new"); got != "a\nb\nc\n" {
		t.Errorf("new queue %q", got)
	}
	if got := read(t, q, "old"); got != "" {
		t.Errorf("old queue %q", got)
	}
	if r.Name != "deck" || q.Store.Alias("new") != "deck" || q.Store.Alias("old") != "" {
		t.Errorf("name: %+v, new %q, old %q", r, q.Store.Alias("new"), q.Store.Alias("old"))
	}
	n := notes.Notes{Store: q.Store}
	if n.Get("new", "Objective") != "ship it" || !state.IsRegular(q.Store.Path("new", "pinned")) || state.IsRegular(q.Store.Path("old", "pinned")) {
		t.Errorf("pin: %q", n.Get("new", "Objective"))
	}
	if _, err := q.Adopt("old", "new", false, false, nil, nil); !errors.Is(err, ErrNothingToAdopt) {
		t.Errorf("a second adopt: %v", err)
	}
}

func TestAdoptDryRunChangesNothing(t *testing.T) {
	q := adoptQueue(t)
	r, err := q.Adopt("old", "new", false, true, nil, nil)
	if err != nil || len(r.Items) != 3 || r.Name != "deck" || r.Pin.String() != "ship it" {
		t.Fatalf("%+v, %v", r, err)
	}
	if read(t, q, "old") != "a\nb\n\nc\n" || q.Store.Alias("old") != "deck" || q.Count("new") != 0 || q.Store.Alias("new") != "" {
		t.Error("the dry run changed something")
	}
}

func TestAdoptRefusesWhereBothHaveSomething(t *testing.T) {
	q := adoptQueue(t)
	q.Add("new", textsafe.Clean("mine", 0))
	var c *ConflictError
	if _, err := q.Adopt("old", "new", false, false, nil, nil); !errors.As(err, &c) || c.Items != 1 || c.Name != "" || !strings.Contains(err.Error(), "--merge") {
		t.Fatalf("items: %v", err)
	}
	if read(t, q, "old") != "a\nb\n\nc\n" {
		t.Error("a refusal changed the old queue")
	}
	// a name on new only conflicts with a name on old
	q = adoptQueue(t)
	q.Store.WriteFile(q.Store.Path("new", "alias"), []byte("mine\n"))
	if _, err := q.Adopt("old", "new", false, false, nil, nil); !errors.As(err, &c) || c.Name != "mine" {
		t.Fatalf("name: %v", err)
	}
	q = adoptQueue(t)
	(notes.Notes{Store: q.Store}).Pin("new", textsafe.Clean("mine", 0))
	if _, err := q.Adopt("old", "new", false, false, nil, nil); !errors.As(err, &c) || !c.Pin {
		t.Fatalf("pin: %v", err)
	}
}

func TestAdoptWithoutAConflictKeepsWhatNewHas(t *testing.T) {
	q := newQueue(t, "old", "a\n")
	q.Store.EnsureSession("new")
	q.Store.WriteFile(q.Store.Path("new", "alias"), []byte("mine\n"))
	if _, err := q.Adopt("old", "new", false, false, nil, nil); err != nil {
		t.Fatal(err)
	}
	if q.Store.Alias("new") != "mine" || read(t, q, "new") != "a\n" {
		t.Errorf("%q %q", q.Store.Alias("new"), read(t, q, "new"))
	}
}

func TestAdoptMergeKeepsTheNewOnesNameAndPin(t *testing.T) {
	q := adoptQueue(t)
	q.Add("new", textsafe.Clean("mine", 0))
	q.Store.WriteFile(q.Store.Path("new", "alias"), []byte("mine\n"))
	n := notes.Notes{Store: q.Store}
	n.Pin("new", textsafe.Clean("my goal", 0))
	r, err := q.Adopt("old", "new", true, false, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, q, "new"); got != "mine\na\nb\nc\n" {
		t.Errorf("new queue %q", got)
	}
	if r.NameKept != "deck" || !r.PinKept || r.Before != 1 {
		t.Errorf("%+v", r)
	}
	if q.Store.Alias("new") != "mine" || q.Store.Alias("old") != "deck" || n.Get("new", "Objective") != "my goal" || !state.IsRegular(q.Store.Path("old", "pinned")) {
		t.Error("merge took the name or the Objective of the new session, or lost the old one's")
	}
}

func TestAdoptRefusals(t *testing.T) {
	q := adoptQueue(t)
	for _, c := range []struct{ from, to state.ID }{{"old", "old"}, {"inbox", "new"}, {"old", "inbox"}} {
		if _, err := q.Adopt(c.from, c.to, true, false, nil, nil); err == nil {
			t.Errorf("%v: no error", c)
		}
	}
	if _, err := q.Adopt("old", "nobody", true, false, nil, nil); !errors.Is(err, ErrNoSession) {
		t.Errorf("no folder: %v", err)
	}
	if _, err := os.Stat(q.Store.SessionDir("nobody")); err == nil {
		t.Error("a folder was made")
	}
	q = newQueue(t, "bare", "")
	q.Store.EnsureSession("new")
	if _, err := q.Adopt("bare", "new", false, false, nil, nil); !errors.Is(err, ErrNothingToAdopt) {
		t.Errorf("bare: %v", err)
	}
}

// A pinned file with no Objective in the notes is no pin.
func TestAdoptIgnoresABlankPin(t *testing.T) {
	q := newQueue(t, "old", "a\n")
	q.Store.EnsureSession("new")
	f, _ := state.OpenRegular(q.Store.Path("old", "pinned"), os.O_WRONLY|os.O_CREATE, state.FileMode)
	f.Close()
	r, err := q.Adopt("old", "new", false, false, nil, nil)
	if err != nil || r.Pin.String() != "" || state.IsRegular(q.Store.Path("new", "pinned")) {
		t.Errorf("%+v %v", r, err)
	}
}

// When the queue file of the new session fills up, the items that fit are gone from the old one and the others stay.
func TestAdoptFullQueueLeavesTheRestBehind(t *testing.T) {
	q := newQueue(t, "old", "a\nb\nc\n")
	q.Store.EnsureSession("new")
	if err := os.WriteFile(q.file("new"), []byte(strings.Repeat("x", MaxFileBytes-3)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := q.Adopt("old", "new", true, false, nil, nil)
	if !errors.Is(err, ErrFull) || len(r.Items) != 1 {
		t.Fatalf("%+v, %v", r, err)
	}
	if got := read(t, q, "old"); got != "b\nc\n" {
		t.Errorf("old %q", got)
	}
	if got := read(t, q, "new"); !strings.HasSuffix(got, "\na\n") {
		t.Errorf("new ends %q", got[len(got)-4:])
	}
}

func TestAdoptAsksIfFromHasEndedUnderTheLock(t *testing.T) {
	q := adoptQueue(t)
	var asked []state.ID
	_, err := q.Adopt("old", "new", false, false, func(id state.ID) bool { asked = append(asked, id); return false }, nil)
	var ne *NotEndedError
	if !errors.As(err, &ne) || !reflect.DeepEqual(asked, []state.ID{"old"}) {
		t.Fatalf("%v, asked %v", err, asked)
	}
	if read(t, q, "old") != "a\nb\n\nc\n" || q.Store.Alias("old") != "deck" || q.Count("new") != 0 {
		t.Error("a session that has not ended was adopted from")
	}
}

// A pinned file with no Objective on the adopting session is no pin: it neither conflicts nor is kept.
func TestAdoptTargetWithABlankPin(t *testing.T) {
	q := adoptQueue(t)
	f, _ := state.OpenRegular(q.Store.Path("new", "pinned"), os.O_WRONLY|os.O_CREATE, state.FileMode)
	f.Close()
	r, err := q.Adopt("old", "new", false, false, nil, nil)
	if err != nil || r.Pin.String() != "ship it" || r.PinKept {
		t.Fatalf("%+v %v", r, err)
	}
	if got := (notes.Notes{Store: q.Store}).Get("new", "Objective"); got != "ship it" {
		t.Errorf("Objective %q", got)
	}
}

func TestAdoptConflictOnTheNameAloneAndThePinAlone(t *testing.T) {
	var c *ConflictError
	q := newQueue(t, "old", "")
	q.Store.EnsureSession("new")
	q.Store.WriteFile(q.Store.Path("old", "alias"), []byte("deck\n"))
	q.Store.WriteFile(q.Store.Path("new", "alias"), []byte("mine\n"))
	if _, err := q.Adopt("old", "new", false, false, nil, nil); !errors.As(err, &c) || c.Name != "mine" || c.Items != 0 || c.Pin {
		t.Errorf("name: %v", err)
	}
	q = newQueue(t, "old", "")
	q.Store.EnsureSession("new")
	n := notes.Notes{Store: q.Store}
	n.Pin("old", textsafe.Clean("a", 0))
	n.Pin("new", textsafe.Clean("b", 0))
	if _, err := q.Adopt("old", "new", false, false, nil, nil); !errors.As(err, &c) || !c.Pin || c.Name != "" || c.Items != 0 {
		t.Errorf("pin: %v", err)
	}
}

// The result of a failed run names only what moved, so that no one is told that a name or an Objective went when it did not.
func TestAdoptFailureAfterTheItemsReportsOnlyTheItems(t *testing.T) {
	q := adoptQueue(t)
	if err := os.Mkdir(q.Store.Path("new", "pinned"), 0o700); err != nil {
		t.Fatal(err)
	}
	r, err := q.Adopt("old", "new", false, false, nil, nil)
	if err == nil {
		t.Fatal("no error")
	}
	if len(r.Items) != 3 || r.Name != "" || r.Pin.String() != "" {
		t.Errorf("%+v", r)
	}
	if read(t, q, "new") != "a\nb\nc\n" || read(t, q, "old") != "" || q.Store.Alias("old") != "deck" || q.Store.Alias("new") != "" {
		t.Error("state after the failure")
	}
	// a retry has the name and the Objective still to move
	os.Remove(q.Store.Path("new", "pinned"))
	if r, err := q.Adopt("old", "new", false, false, nil, nil); err != nil || r.Name != "deck" || r.Pin.String() != "ship it" || len(r.Items) != 0 {
		t.Errorf("retry: %+v %v", r, err)
	}
}

func TestAdoptCarriesTheParentOfABranch(t *testing.T) {
	q := adoptQueue(t)
	q.Store.SetParent("old", "mom")
	if r, err := q.Adopt("old", "new", false, true, nil, nil); err != nil || r.Parent != "mom" || q.Store.Parent("new") != "" {
		t.Fatalf("dry run: %+v %v", r, err)
	}
	r, err := q.Adopt("old", "new", false, false, nil, nil)
	if err != nil || r.Parent != "mom" || q.Store.Parent("new") != "mom" || q.Store.Parent("old") != "" {
		t.Fatalf("%+v %v, new %q old %q", r, err, q.Store.Parent("new"), q.Store.Parent("old"))
	}
	// a Branch that has nothing else is adopted for its link alone
	q.Store.EnsureSession("next")
	if r, err := q.Adopt("new", "next", true, false, nil, nil); err != nil || r.Parent != "mom" || q.Store.Parent("next") != "mom" {
		t.Errorf("the link alone: %+v %v", r, err)
	}
}

func TestAdoptLeavesTheParentOfABranchThatHasOne(t *testing.T) {
	for name, setup := range map[string]func(q Queue){
		"to has its own":   func(q Queue) { q.Store.SetParent("old", "mom"); q.Store.SetParent("new", "dad") },
		"to is the parent": func(q Queue) { q.Store.SetParent("old", "new") },
		"to is above it":   func(q Queue) { q.Store.SetParent("old", "mid"); q.Store.SetParent("mid", "new") },
	} {
		q := adoptQueue(t)
		setup(q)
		want := q.Store.Parent("new")
		r, err := q.Adopt("old", "new", false, false, nil, nil)
		if err != nil || r.Parent != "" || r.ParentKept != q.Store.Parent("old") || q.Store.Parent("new") != want || q.Store.Parent("old") == "" {
			t.Errorf("%s: %+v %v, new %q old %q", name, r, err, q.Store.Parent("new"), q.Store.Parent("old"))
		}
	}
}

func yesLink(state.ID, state.ID) (bool, string) { return true, "" }

func TestAdoptWritesTheLinkLastAndLogsIt(t *testing.T) {
	q := adoptQueue(t)
	q.Log = histlog.Log{Dir: q.Store.Dir, Host: "h", On: true}
	if r, err := q.Adopt("old", "new", false, true, nil, yesLink); err != nil || !r.Linked || q.Store.Continued("old") != "" {
		t.Fatalf("dry run: %+v %v", r, err)
	}
	r, err := q.Adopt("old", "new", false, false, nil, yesLink)
	if err != nil || !r.Linked || r.Replaced != "" || q.Store.Continued("old") != "new" || len(r.Items) != 3 {
		t.Fatalf("%+v %v", r, err)
	}
	var link *histlog.Item
	for _, it := range histlog.Read(q.Store.Dir, histlog.Query{}) {
		if it.Op == histlog.AdoptLink {
			link = &it
		}
	}
	if link == nil || link.ID != "old" || link.Dest != "new" {
		t.Errorf("log entry %+v", link)
	}
	// into another session: the record is replaced, and says what it named before
	q.Store.EnsureSession("third")
	if r, err := q.Adopt("old", "third", false, false, nil, yesLink); err != nil || !r.Linked || r.Replaced != "new" || q.Store.Continued("old") != "third" {
		t.Errorf("replace: %+v %v", r, err)
	}
}

func TestAdoptLeavesTheLinkOutWhereItMayNotBeWritten(t *testing.T) {
	q := adoptQueue(t)
	no := func(state.ID, state.ID) (bool, string) { return false, "it would make a loop" }
	r, err := q.Adopt("old", "new", false, false, nil, no)
	if err != nil || r.Linked || r.NotLinked != "it would make a loop" || q.Store.Continued("old") != "" || len(r.Items) != 3 {
		t.Errorf("the rest moves, the link does not: %+v %v", r, err)
	}
	if r, err := q.Adopt("old", "new", false, false, nil, no); !errors.Is(err, ErrNothingToAdopt) || r.NotLinked == "" {
		t.Errorf("nothing else: the reason is kept: %+v %v", r, err)
	}
	// a conflict refuses everything, the link too
	q = adoptQueue(t)
	q.Store.WriteFile(q.Store.Path("new", "queue"), []byte("mine\n"))
	var c *ConflictError
	if _, err := q.Adopt("old", "new", false, false, nil, yesLink); !errors.As(err, &c) || q.Store.Continued("old") != "" {
		t.Errorf("conflict: %v, link %q", err, q.Store.Continued("old"))
	}
}
