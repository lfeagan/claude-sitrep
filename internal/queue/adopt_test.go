package queue

import (
	"errors"
	"os"
	"strings"
	"testing"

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
	r, err := q.Adopt("old", "new", false, false)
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
	if _, err := q.Adopt("old", "new", false, false); !errors.Is(err, ErrNothingToAdopt) {
		t.Errorf("a second adopt: %v", err)
	}
}

func TestAdoptDryRunChangesNothing(t *testing.T) {
	q := adoptQueue(t)
	r, err := q.Adopt("old", "new", false, true)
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
	if _, err := q.Adopt("old", "new", false, false); !errors.As(err, &c) || c.Items != 1 || c.Name != "" || !strings.Contains(err.Error(), "--merge") {
		t.Fatalf("items: %v", err)
	}
	if read(t, q, "old") != "a\nb\n\nc\n" {
		t.Error("a refusal changed the old queue")
	}
	// a name on new only conflicts with a name on old
	q = adoptQueue(t)
	q.Store.WriteFile(q.Store.Path("new", "alias"), []byte("mine\n"))
	if _, err := q.Adopt("old", "new", false, false); !errors.As(err, &c) || c.Name != "mine" {
		t.Fatalf("name: %v", err)
	}
	q = adoptQueue(t)
	(notes.Notes{Store: q.Store}).Pin("new", textsafe.Clean("mine", 0))
	if _, err := q.Adopt("old", "new", false, false); !errors.As(err, &c) || !c.Pin {
		t.Fatalf("pin: %v", err)
	}
}

func TestAdoptWithoutAConflictKeepsWhatNewHas(t *testing.T) {
	q := newQueue(t, "old", "a\n")
	q.Store.EnsureSession("new")
	q.Store.WriteFile(q.Store.Path("new", "alias"), []byte("mine\n"))
	if _, err := q.Adopt("old", "new", false, false); err != nil {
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
	r, err := q.Adopt("old", "new", true, false)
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
		if _, err := q.Adopt(c.from, c.to, true, false); err == nil {
			t.Errorf("%v: no error", c)
		}
	}
	if _, err := q.Adopt("old", "nobody", true, false); !errors.Is(err, ErrNoSession) {
		t.Errorf("no folder: %v", err)
	}
	if _, err := os.Stat(q.Store.SessionDir("nobody")); err == nil {
		t.Error("a folder was made")
	}
	q = newQueue(t, "bare", "")
	q.Store.EnsureSession("new")
	if _, err := q.Adopt("bare", "new", false, false); !errors.Is(err, ErrNothingToAdopt) {
		t.Errorf("bare: %v", err)
	}
}

// A pinned file with no Objective in the notes is no pin.
func TestAdoptIgnoresABlankPin(t *testing.T) {
	q := newQueue(t, "old", "a\n")
	q.Store.EnsureSession("new")
	f, _ := state.OpenRegular(q.Store.Path("old", "pinned"), os.O_WRONLY|os.O_CREATE, state.FileMode)
	f.Close()
	r, err := q.Adopt("old", "new", false, false)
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
	r, err := q.Adopt("old", "new", true, false)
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
