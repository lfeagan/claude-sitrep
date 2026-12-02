package queue

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/histlog"
	"github.com/lfeagan/claude-sitrep/internal/notes"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// ErrNothingToAdopt says the session has no items, no name, no pinned Objective and no parent, and its link to the adopting session, when one
// was asked for, is there already.
var ErrNothingToAdopt = errors.New("nothing to adopt")

// ConflictError says what the adopting session has already, in the places where the other session has something too. Merge keeps what it has.
type ConflictError struct {
	ID    state.ID
	Items int    // items it holds, when both have items
	Name  string // its name, when both have a name
	Pin   bool   // it has a pinned Objective, and so has the other
}

func (e *ConflictError) Error() string {
	var have []string
	if e.Items > 0 {
		have = append(have, fmt.Sprintf("%d queued items", e.Items))
	}
	if e.Name != "" {
		have = append(have, "the name '"+e.Name+"'")
	}
	if e.Pin {
		have = append(have, "a pinned Objective")
	}
	return fmt.Sprintf("%s already has %s; with --merge it keeps its own name and Objective and gets the items added after its own", Label(e.ID), strings.Join(have, ", "))
}

// NotEndedError says the session to adopt from has not ended.
type NotEndedError struct{ ID state.ID }

func (e *NotEndedError) Error() string {
	return Label(e.ID) + " has not ended, so it keeps its items and its name"
}

// Adoption is what Adopt moved, or with dry would move.
type Adoption struct {
	Items    []textsafe.Text // moved, in order
	Name     string          // the name that went to the adopting session
	NameKept string          // the name left on the other session, because the adopting one has its own
	Pin      textsafe.Text   // the pinned Objective that went to the adopting session
	PinKept  bool            // a pinned Objective left on the other session, because the adopting one has its own
	Parent   state.ID        // the parent of a Branch, whose link went to the adopting session, which had none
	// ParentKept is the parent of a Branch whose link stayed on the other session, because the adopting one has its own or is above it
	ParentKept state.ID
	Linked     bool     // the record that the other session's conversation went on as the adopting one was written (docs/ADOPT-LINK.md)
	Replaced   state.ID // the session the other one's record named before
	NotLinked  string   // why no record was written, when one was asked for and could not be

	Before int // items the adopting session held before
}

// Adopt gives the adopting session the other one's items, name and pinned Objective, in one hold of the lock. The items reach `to` before
// they leave `from`, so a failure can leave a duplicate but never lose one. Without merge, `to` must have nothing where `from` has
// something; with it, `to` keeps its own name and Objective, and the items go after its own. With dry, nothing is changed. A pinned
// Objective that is blank counts as none, on either session. ended, when set, is asked under the lock whether `from` has ended, so that a
// session resumed meanwhile is not adopted from. After an error the result lists only what did move. link, when set, asks for the record
// that from's conversation went on as to, written last; it is asked under the lock, and says whether to write it and, when it may not be
// written, why. A record that holds already is neither written nor something to adopt.
func (q Queue) Adopt(from, to state.ID, merge, dry bool, ended func(state.ID) bool, link func(from, to state.ID) (bool, string)) (Adoption, error) {
	var r Adoption
	if from == state.Inbox || to == state.Inbox {
		return r, errors.New("the inbox cannot adopt, or be adopted")
	}
	if from == to {
		return r, errors.New("from and to are the same session")
	}
	if err := q.Store.Ensure(); err != nil {
		return r, err
	}
	if !q.hasFolder(from) || !q.hasFolder(to) {
		return r, ErrNoSession
	}
	unlock, err := q.lock()
	if err != nil {
		return r, err
	}
	defer unlock()
	if !q.hasFolder(from) || !q.hasFolder(to) {
		return r, ErrNoSession
	}
	if ended != nil && !ended(from) {
		return r, &NotEndedError{ID: from}
	}
	lines, err := q.lines(from)
	if err != nil {
		return r, err
	}
	n := notes.Notes{Store: q.Store}
	var items []string
	for _, l := range lines {
		if l != "" {
			items = append(items, l)
		}
	}
	fromName, toName := q.Store.Alias(from), q.Store.Alias(to)
	fromPin := textsafe.Clean(n.Get(from, "Objective"), MaxTyped)
	hasFromPin := q.pinned(from, n)
	hasToPin := q.pinned(to, n)
	before := q.Count(to)
	fromParent, parentKept := q.Store.Parent(from), state.ID("")
	if fromParent != "" && (q.Store.Parent(to) != "" || q.above(to, fromParent)) { // a Branch keeps its own parent, and parents make no loop
		fromParent, parentKept = "", fromParent
	}
	linking, notLinked, replaced := false, "", q.Store.Continued(from)
	if link != nil {
		linking, notLinked = link(from, to)
	}
	if replaced == to { // a stale record of the same link is written again, and replaces nothing
		replaced = ""
	}
	if len(items) == 0 && fromName == "" && !hasFromPin && fromParent == "" && !linking {
		r.NotLinked = notLinked
		return r, ErrNothingToAdopt
	}
	if !merge {
		c := &ConflictError{ID: to}
		if len(items) > 0 {
			c.Items = before
		}
		if fromName != "" {
			c.Name = toName
		}
		c.Pin = hasFromPin && hasToPin
		if c.Items > 0 || c.Name != "" || c.Pin {
			return r, c
		}
	}
	// the plan, which a dry run returns whole; a real run fills r with what it has done
	plan := Adoption{Before: before}
	for _, it := range items {
		plan.Items = append(plan.Items, textsafe.Strip(it))
	}
	switch {
	case fromName == "":
	case toName == "":
		plan.Name = fromName
	default:
		plan.NameKept = fromName
	}
	switch {
	case !hasFromPin:
	case !hasToPin:
		plan.Pin = fromPin
	default:
		plan.PinKept = true
	}
	plan.Parent, plan.ParentKept = fromParent, parentKept
	plan.Linked, plan.NotLinked = linking, notLinked
	if linking {
		plan.Replaced = replaced
	}
	if dry {
		return plan, nil
	}
	r.Before = before
	// the items first: a failure then leaves them on both sessions, and the rest of the work is the less valuable
	moved := 0
	var appendErr error
	for _, it := range items {
		if appendErr = q.append(to, it); appendErr != nil {
			break
		}
		moved++
	}
	if moved > 0 {
		var left []string // the lines from the first item that did not move on
		for seen, i := 0, 0; i < len(lines); i++ {
			if lines[i] == "" {
				continue
			}
			if seen == moved {
				left = lines[i:]
				break
			}
			seen++
		}
		r.Items = plan.Items[:moved]
		if err := q.write(from, left); err != nil {
			return r, fmt.Errorf("could not update %s: %w", Label(from), err)
		}
		for _, it := range r.Items {
			q.Log.Record(histlog.Entry{Op: histlog.QueueMove, ID: from, Dest: to, Text: it})
		}
	}
	if appendErr != nil {
		return r, fmt.Errorf("could not queue everything on %s (%d of %d moved): %w", Label(to), moved, len(items), appendErr)
	}
	if plan.Pin.String() != "" {
		if err := n.Pin(to, plan.Pin); err != nil {
			return r, err
		}
		q.Log.Record(histlog.Entry{Op: histlog.Pin, ID: to, Text: plan.Pin})
		if err := n.Unpin(from); err != nil {
			return r, err
		}
		q.Log.Record(histlog.Entry{Op: histlog.Unpin, ID: from})
		r.Pin = plan.Pin
	}
	if plan.Name != "" {
		if err := q.Store.MoveAlias(from, to); err != nil {
			return r, err
		}
		q.Log.Record(histlog.Entry{Op: histlog.Alias, ID: from, Old: textsafe.Clean(plan.Name, 64)})
		q.Log.Record(histlog.Entry{Op: histlog.Alias, ID: to, Text: textsafe.Clean(plan.Name, 64)})
		r.Name = plan.Name
	}
	if plan.Parent != "" { // written to to before it leaves from, as the name is
		if err := q.Store.SetParent(to, plan.Parent); err != nil {
			return r, err
		}
		if err := os.Remove(q.Store.Path(from, "parent")); err != nil && !os.IsNotExist(err) {
			return r, err
		}
		r.Parent = plan.Parent
	}
	r.NameKept, r.PinKept, r.ParentKept, r.NotLinked = plan.NameKept, plan.PinKept, plan.ParentKept, plan.NotLinked
	if plan.Linked { // last: a failure before it leaves no record, and adopting again writes it
		if err := q.Store.SetContinued(from, to); err != nil {
			return r, err
		}
		q.Log.Record(histlog.Entry{Op: histlog.AdoptLink, ID: from, Dest: to, Old: textsafe.Clean(string(plan.Replaced), 64)})
		r.Linked, r.Replaced = true, plan.Replaced
	}
	return r, nil
}

// above says whether id is p or one of p's parents, followed as far as a hand-edited loop allows.
func (q Queue) above(id, p state.ID) bool {
	for hop := 0; p != "" && hop < 64; hop++ {
		if p == id {
			return true
		}
		p = q.Store.Parent(p)
	}
	return false
}

// pinned says whether a session has a pinned Objective that holds text.
func (q Queue) pinned(id state.ID, n notes.Notes) bool {
	return state.IsRegular(q.Store.Path(id, "pinned")) && strings.TrimSpace(n.Get(id, "Objective")) != ""
}
