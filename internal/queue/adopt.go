package queue

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/histlog"
	"github.com/lfeagan/claude-sitrep/internal/notes"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// ErrNothingToAdopt says the session has no items, no name and no pinned Objective.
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

// Adoption is what Adopt moved, or with dry would move.
type Adoption struct {
	Items    []textsafe.Text // moved, in order
	Name     string          // the name that went to the adopting session
	NameKept string          // the name left on the other session, because the adopting one has its own
	Pin      textsafe.Text   // the pinned Objective that went to the adopting session
	PinKept  bool            // a pinned Objective left on the other session, because the adopting one has its own
	Before   int             // items the adopting session held before
}

// Adopt gives the adopting session the other one's items, name and pinned Objective, in one hold of the lock. The items reach `to` before
// they leave `from`, so a failure can leave a duplicate but never lose one. Without merge, `to` must have nothing where `from` has
// something; with it, `to` keeps its own name and Objective, and the items go after its own. With dry, nothing is changed. The caller has
// checked that `from` has ended. A pinned Objective that is blank counts as none.
func (q Queue) Adopt(from, to state.ID, merge, dry bool) (Adoption, error) {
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
	fromPin := textsafe.Clean(n.Get(from, "Objective"), MaxItem)
	hasFromPin := state.IsRegular(q.Store.Path(from, "pinned")) && strings.TrimSpace(fromPin.String()) != ""
	hasToPin := state.IsRegular(q.Store.Path(to, "pinned"))
	r.Before = q.Count(to)
	if len(items) == 0 && fromName == "" && !hasFromPin {
		return r, ErrNothingToAdopt
	}
	if !merge {
		c := &ConflictError{ID: to}
		if len(items) > 0 {
			c.Items = r.Before
		}
		if fromName != "" {
			c.Name = toName
		}
		c.Pin = hasFromPin && hasToPin
		if c.Items > 0 || c.Name != "" || c.Pin {
			return r, c
		}
	}
	for _, it := range items {
		r.Items = append(r.Items, textsafe.Strip(it))
	}
	switch {
	case fromName == "":
	case toName == "":
		r.Name = fromName
	default:
		r.NameKept = fromName
	}
	switch {
	case !hasFromPin:
	case !hasToPin:
		r.Pin = fromPin
	default:
		r.PinKept = true
	}
	if dry {
		return r, nil
	}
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
		if err := q.write(from, left); err != nil {
			return r, fmt.Errorf("could not update %s: %w", Label(from), err)
		}
		for _, it := range r.Items[:moved] {
			q.Log.Record(histlog.Entry{Op: histlog.QueueMove, ID: from, Dest: to, Text: it})
		}
	}
	if appendErr != nil {
		r.Items = r.Items[:moved]
		return r, fmt.Errorf("could not queue everything on %s (%d of %d moved): %w", Label(to), moved, len(items), appendErr)
	}
	if r.Pin.String() != "" {
		if err := n.Pin(to, r.Pin); err != nil {
			return r, err
		}
		q.Log.Record(histlog.Entry{Op: histlog.Pin, ID: to, Text: r.Pin})
		if err := n.Unpin(from); err != nil {
			return r, err
		}
		q.Log.Record(histlog.Entry{Op: histlog.Unpin, ID: from})
	}
	if r.Name != "" {
		if err := q.Store.MoveAlias(from, to); err != nil {
			return r, err
		}
		q.Log.Record(histlog.Entry{Op: histlog.Alias, ID: from, Old: textsafe.Clean(r.Name, 64)})
		q.Log.Record(histlog.Entry{Op: histlog.Alias, ID: to, Text: textsafe.Clean(r.Name, 64)})
	}
	return r, nil
}
