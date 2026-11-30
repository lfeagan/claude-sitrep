package backup

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// Addition is one item that a merge would add, and where in the archive it came from.
type Addition struct {
	Text textsafe.Text
	From string // empty for the archive's own inbox; otherwise the session it was queued on, with what it was doing, cleaned
}

// QueuePlan is what a restore would do to one queue.
type QueuePlan struct {
	Dest    state.ID
	Add     []Addition      // what is missing from the queue, in the order it would be added
	Skipped int             // what the queue holds already
	Items   []textsafe.Text // everything the archive has for this queue, in order: what Merge is given
}

// AliasPlan is a name that the archive has, and whether a restore would set it.
type AliasPlan struct {
	ID   state.ID
	Name string
	Set  bool
	Why  string // when it is not set
}

// Plan is what restoring an archive would do. It is made from the archive and the state as they are, and nothing is written.
type Plan struct {
	Manifest Manifest
	Queues   []QueuePlan
	Aliases  []AliasPlan
}

// Changed is how many queues the plan would add something to.
func (p Plan) Changed() int {
	n := 0
	for _, q := range p.Queues {
		if len(q.Add) > 0 {
			n++
		}
	}
	return n
}

// Adds is how many items the plan would add, and Names how many names it would set.
func (p Plan) Adds() int {
	n := 0
	for _, q := range p.Queues {
		n += len(q.Add)
	}
	return n
}

func (p Plan) Names() int {
	n := 0
	for _, a := range p.Aliases {
		if a.Set {
			n++
		}
	}
	return n
}

// parseItems turns a queue file of the archive into items, cleaned and cut as the commands clean what they queue. It stops, with an error, as
// soon as there are more than max of them, so that a file of millions of short lines is never turned into millions of items.
func parseItems(data []byte, max int) ([]textsafe.Text, error) {
	var out []textsafe.Text
	rest := string(data)
	for len(rest) > 0 {
		line := rest
		if i := strings.IndexByte(rest, '\n'); i >= 0 {
			line, rest = rest[:i], rest[i+1:]
		} else {
			rest = ""
		}
		if t := textsafe.Clean(line, queue.MaxItem); strings.TrimSpace(t.String()) != "" {
			if len(out) >= max {
				return nil, refuse("more than %d items", max)
			}
			out = append(out, t)
		}
	}
	return out, nil
}

func firstLine(data []byte) string {
	l, _, _ := strings.Cut(string(data), "\n")
	return strings.Trim(l, " \t\r")
}

// describe says what a session of the archive was: its name or short id, the folder it worked in, and its Objective.
func describe(a *Archive, id state.ID) string {
	who := queue.Label(id)
	if name := firstLine(a.Files["sessions/"+string(id)+"/alias"]); state.ValidAlias(name) {
		who = name
	}
	if dir := filepath.Base(textsafe.Clean(firstLine(a.Files["sessions/"+string(id)+"/cwd"]), 200).String()); dir != "." && dir != "/" && dir != "" {
		who += " " + dir
	}
	for _, l := range strings.Split(string(a.Files["sessions/"+string(id)+"/notes"]), "\n") {
		if obj, ok := strings.CutPrefix(l, "Objective:"); ok {
			if o := textsafe.Clean(strings.TrimSpace(obj), 60).String(); o != "" {
				who += " \"" + o + "\""
			}
			break
		}
	}
	return who
}

// MakePlan works out what a merge of the archive would do. A queue of a session that exists here is merged into that session's queue;
// the queue of any other session, and the archive's inbox, into the inbox. No session folder is ever made.
func MakePlan(st state.Store, a *Archive) (Plan, error) {
	p := Plan{Manifest: a.Manifest}
	here := map[state.ID]bool{} // a folder is a place for a queue whether or not a hook has written notes in it
	for _, id := range st.SessionFolders() {
		here[id] = true
	}
	var ids []state.ID
	for name := range a.Files {
		if k, id, f := classify(name); k == kindSession && f == "queue" {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	type source struct {
		id    state.ID
		items []textsafe.Text
		from  string
	}
	var sources []source
	total := 0
	add := func(id state.ID, data []byte, from string) error {
		items, err := parseItems(data, min(MaxQueueItems, MaxAddedItems-total))
		if err != nil {
			return err
		}
		total += len(items)
		sources = append(sources, source{id, items, from})
		return nil
	}
	if data, ok := a.Files["inbox.queue"]; ok {
		if err := add(state.Inbox, data, ""); err != nil {
			return p, err
		}
	}
	for _, id := range ids {
		if err := add(id, a.Files["sessions/"+string(id)+"/queue"], describe(a, id)); err != nil {
			return p, err
		}
	}
	byDest := map[state.ID]*QueuePlan{}
	var order []state.ID
	froms := map[state.ID][]string{}
	for _, s := range sources {
		dest := s.id
		from := ""
		if !here[s.id] {
			dest, from = state.Inbox, s.from
		}
		qp := byDest[dest]
		if qp == nil {
			qp = &QueuePlan{Dest: dest}
			byDest[dest] = qp
			order = append(order, dest)
		}
		for range s.items {
			froms[dest] = append(froms[dest], from)
		}
		qp.Items = append(qp.Items, s.items...)
	}
	q := queue.Queue{Store: st}
	for _, dest := range order {
		qp := byDest[dest]
		idx, skipped := queue.MissingAt(q.Texts(dest), qp.Items)
		qp.Skipped = skipped
		for _, i := range idx {
			qp.Add = append(qp.Add, Addition{Text: qp.Items[i], From: froms[dest][i]})
		}
		p.Queues = append(p.Queues, *qp)
	}
	p.Aliases = planAliases(st, a, here)
	return p, nil
}

func planAliases(st state.Store, a *Archive, here map[state.ID]bool) []AliasPlan {
	var ids []state.ID
	for name := range a.Files {
		if k, id, f := classify(name); k == kindSession && f == "alias" {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var out []AliasPlan
	taken := map[string]state.ID{}
	for _, id := range st.SessionFolders() {
		if n := st.Alias(id); n != "" {
			taken[n] = id
		}
	}
	for _, id := range ids {
		name := firstLine(a.Files["sessions/"+string(id)+"/alias"])
		ap := AliasPlan{ID: id, Name: name}
		switch {
		case !state.ValidAlias(name):
			ap.Name, ap.Why = "", "its name is not a valid one"
		case !here[id]:
			ap.Why = "that session is not here"
		case st.Alias(id) != "":
			ap.Why = "that session is called " + st.Alias(id) + " already"
		case taken[name] != "":
			ap.Why = "the name is held by " + queue.Label(taken[name])
		default:
			for o := range here {
				if strings.HasPrefix(string(o), name) {
					ap.Why = "the name is the start of the id of " + queue.Label(o)
					break
				}
			}
			if ap.Why == "" {
				ap.Set = true
				taken[name] = id
			}
		}
		out = append(out, ap)
	}
	return out
}

// Outcome says what happened to one part of a plan.
type Outcome struct {
	What string
	Err  error
}

// Apply does the plan, through the same writers as the commands: a merge for each queue, and the alias writer for each name. It stops at a
// busy lock, and says which parts were not done, since running the restore again finishes the job and adds nothing twice.
func Apply(st state.Store, p Plan) []Outcome {
	var out []Outcome
	q := queue.Queue{Store: st}
	for i, qp := range p.Queues {
		r, err := q.Merge(qp.Dest, qp.Items)
		label := queue.Label(qp.Dest)
		if errors.Is(err, queue.ErrNoSession) { // the folder went between the plan and now
			err = errors.New("the session is gone since the plan was made: run the restore again, which sends its items to the inbox")
		}
		if err != nil {
			out = append(out, Outcome{What: label, Err: err})
			if errors.Is(err, state.ErrBusy) {
				for _, rest := range p.Queues[i+1:] {
					out = append(out, Outcome{What: queue.Label(rest.Dest), Err: errors.New("not done: stopped at a busy lock; run the restore again")})
				}
				return out
			}
			continue
		}
		what := fmt.Sprintf("%s: added %d, already there %d", label, r.Added, r.Skipped)
		if r.NotAdded > 0 {
			out = append(out, Outcome{What: what, Err: fmt.Errorf("%d items did not fit: the queue file is full", r.NotAdded)})
			continue
		}
		out = append(out, Outcome{What: what})
	}
	for _, ap := range p.Aliases {
		if !ap.Set {
			continue
		}
		switch err := st.GiveAlias(ap.ID, ap.Name); {
		case err == nil:
			out = append(out, Outcome{What: "named " + queue.Label(ap.ID) + " " + ap.Name})
		case errors.Is(err, state.ErrHasAlias):
			// it was named between the plan and now: what it was called is kept
		default:
			out = append(out, Outcome{What: "name " + ap.Name + " on " + queue.Label(ap.ID), Err: err})
		}
	}
	return out
}
