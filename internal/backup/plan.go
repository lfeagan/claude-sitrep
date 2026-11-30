package backup

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/conf"
	"github.com/lfeagan/claude-sitrep/internal/histlog"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// label8 is the first eight characters of an id, which tell sessions apart better than the four that the listings show (the ids of a
// machine can share their first four).
func label8(id state.ID) string {
	if len(id) > 8 {
		return string(id[:8])
	}
	return string(id)
}

// Label8 is label8 for the command that prints the plan.
func Label8(id state.ID) string { return label8(id) }

// Addition is one item that a merge would add, and where in the archive it came from.
type Addition struct {
	Text textsafe.Text
	From string // empty for the archive's own inbox; otherwise the session it was queued on, with what it was doing, cleaned
}

// Options say what a restore may do beyond the merge.
type Options struct {
	Replace  bool   // make the queues, and the log, what the archive has, and not only add to them
	WithConf bool   // set the theme and the colours that the archive has
	Only     string // restore only the queue of this session of the archive: an id or a prefix of one, its name, or "inbox"; "" for all of them
}

// QueuePlan is what a restore would do to one queue.
type QueuePlan struct {
	Dest    state.ID
	Add     []Addition      // what is missing from the queue, in the order it would be added; with Replace, everything the queue will hold
	Skipped int             // what the queue holds already
	Lost    []textsafe.Text // with Replace: what the queue holds now and the archive does not
	Running bool            // the session is running now, as far as the caller could tell (see Plan.MarkRunning)
	Same    bool            // with Replace: the queue is the archive's already, in the same order, and a replace would change nothing
	NoRoom  int             // with Replace: how many of the archive's items would not be written, as the queue file would be full
	Items   []textsafe.Text // everything the archive has for this queue, in order: what Merge or Replace is given
}

// LogPlan is the history log that a replace would put in place of the present one.
type LogPlan struct {
	Current, Previous []byte // the log's own form of the archive's files; nil for a file the archive does not have
	Kept, Dropped     int    // the lines that were kept, and those that were not valid, or were repeats
}

// ConfChange is one setting of sitrep.conf that a restore would change, as the lines read.
type ConfChange struct {
	Name     string
	Old, New string
}

// WhyNotHere is the reason given for a name that is not set because its session is not on this machine.
const WhyNotHere = "that session is not here"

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
	Options  Options
	Queues   []QueuePlan
	Aliases  []AliasPlan
	Log      *LogPlan     // with Replace, when the archive holds the log
	Conf     []ConfChange // with WithConf
	Vanished int          // sessions of the archive that are not here, and whose items go to the inbox
	// RegistryOK says that Running was filled in from the list of running sessions; when it was not, the plan cannot say which are running.
	RegistryOK bool
	changes    []conf.Change
}

// MarkRunning says which queues belong to running sessions now, from the registry (ok is false when it could not be read).
func (p *Plan) MarkRunning(running func(state.ID) bool, ok bool) {
	p.RegistryOK = ok
	for i := range p.Queues {
		p.Queues[i].Running = ok && p.Queues[i].Dest != state.Inbox && running(p.Queues[i].Dest)
	}
}

// RunningQueues is how many of the queues that the plan changes belong to running sessions.
func (p Plan) RunningQueues() int {
	n := 0
	for _, q := range p.Queues {
		if q.Running && (p.Options.Replace && !q.Same || !p.Options.Replace && len(q.Add) > 0) {
			n++
		}
	}
	return n
}

// Any says whether the plan would change anything. A replace changes a queue that is not the archive's already, and the log, a name or a
// setting.
func (p Plan) Any() bool {
	return p.Changed() > 0 || p.Log != nil || p.Names() > 0 || len(p.Conf) > 0
}

// Verb is the word for the kind of restore, for the log.
func (p Plan) Verb() string {
	if p.Options.Replace {
		return "replace"
	}
	return "merge"
}

// Changed is how many queues the plan would change.
func (p Plan) Changed() int {
	n := 0
	for _, q := range p.Queues {
		if p.Options.Replace && !q.Same || !p.Options.Replace && len(q.Add) > 0 {
			n++
		}
	}
	return n
}

// Adds is how many items the plan would add, or with Replace how many the queues it changes will hold.
func (p Plan) Adds() int {
	n := 0
	for _, q := range p.Queues {
		if !q.Same {
			n += len(q.Add)
		}
	}
	return n
}

// Lost is how many items a replace would take out of the queues.
func (p Plan) Lost() int {
	n := 0
	for _, q := range p.Queues {
		n += len(q.Lost)
	}
	return n
}

// Names is how many names the plan would set.
func (p Plan) Names() int {
	n := 0
	for _, a := range p.Aliases {
		if a.Set {
			n++
		}
	}
	return n
}

var errTooMany = errors.New("too many items")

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
				return nil, errTooMany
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
	who := label8(id)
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
func MakePlan(st state.Store, a *Archive) (Plan, error) { return MakePlanWith(st, a, Options{}) }

// MakePlanWith is MakePlan with the options of a restore that does more than add.
func MakePlanWith(st state.Store, a *Archive, o Options) (Plan, error) {
	p := Plan{Manifest: a.Manifest, Options: o}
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
	only, err := resolveOnly(a, o.Only)
	if err != nil {
		return p, err
	}
	add := func(id state.ID, data []byte, from string) error {
		budget := min(MaxQueueItems, MaxAddedItems-total)
		items, err := parseItems(data, budget)
		if err != nil {
			if budget < MaxQueueItems {
				return refuse("it holds more than %d items", MaxAddedItems)
			}
			return refuse("a queue holds more than %d items", MaxQueueItems)
		}
		total += len(items)
		sources = append(sources, source{id, items, from})
		return nil
	}
	if data, ok := a.Files["inbox.queue"]; ok && (o.Only == "" || only == state.Inbox) {
		if err := add(state.Inbox, data, ""); err != nil {
			return p, err
		}
	}
	for _, id := range ids {
		if o.Only != "" && id != only {
			continue
		}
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
			if s.id != state.Inbox {
				p.Vanished++
			}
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
		have := q.Texts(dest)
		if o.Replace {
			// the queue becomes the archive's, so everything is "added", and what the queue holds that the archive lacks is lost
			for i, it := range qp.Items {
				qp.Add = append(qp.Add, Addition{Text: it, From: froms[dest][i]})
			}
			current := make([]textsafe.Text, len(have))
			for i, l := range have {
				current[i] = textsafe.Clean(l, queue.MaxItem)
			}
			archive := make([]string, len(qp.Items))
			for i, it := range qp.Items {
				archive[i] = it.String()
			}
			lost, _ := queue.Missing(archive, current)
			qp.Lost = lost
			qp.Same = len(lost) == 0 && len(have) == len(qp.Items)
			for i := 0; qp.Same && i < len(have); i++ {
				qp.Same = strings.TrimRight(have[i], " \r") == strings.TrimRight(archive[i], " ")
			}
			qp.NoRoom = len(qp.Items) - queue.Fits(qp.Items)
		} else {
			idx, skipped := queue.MissingAt(have, qp.Items)
			qp.Skipped = skipped
			for _, i := range idx {
				qp.Add = append(qp.Add, Addition{Text: qp.Items[i], From: froms[dest][i]})
			}
		}
		p.Queues = append(p.Queues, *qp)
	}
	p.Aliases = planAliases(st, a, here)
	if o.Only != "" { // one queue: its name only, and not the log
		var one []AliasPlan
		for _, ap := range p.Aliases {
			if ap.ID == only {
				one = append(one, ap)
			}
		}
		p.Aliases = one
	}
	if o.Replace && o.Only == "" {
		p.Log = planLog(a)
	}
	if o.WithConf {
		if err := p.planConf(st, a); err != nil {
			return p, err
		}
	}
	return p, nil
}

// planLog makes the history log that a replace would put in place, from the archive's files, in the log's own form. When the archive has no
// log file (a backup made with --no-log), the log is left as it is.
func planLog(a *Archive) *LogPlan {
	cur, hasCur := a.Files["log/current.jsonl"]
	prev, hasPrev := a.Files["log/previous.jsonl"]
	if !hasCur && !hasPrev {
		return nil
	}
	lp := &LogPlan{}
	// the two files make one log, so an entry that is in both is kept once: the older file first
	outs, kept, dropped := histlog.CanonicalAll(prev, cur)
	lp.Kept, lp.Dropped = kept, dropped
	if hasPrev {
		lp.Previous = outs[0]
	}
	if hasCur {
		lp.Current = outs[1]
	}
	return lp
}

// planConf works out which of the two settings that the colour tool owns, the theme and the colours, the archive's sitrep.conf would change.
// Nothing else in the file is read, let alone restored: a line such as SITREP_HUD_CMD is a command that runs.
func (p *Plan) planConf(st state.Store, a *Archive) error {
	raw, ok := a.Files["sitrep.conf"]
	if !ok {
		return nil
	}
	c := conf.Open(st.Dir)
	body, err := c.ReadBody()
	if err != nil {
		return err
	}
	var changes []conf.Change
	for _, name := range conf.Editable {
		l := conf.Line(string(raw), name)
		if l == "" {
			continue
		}
		v := conf.Unquote(strings.TrimPrefix(l, name+"="))
		changes = append(changes, conf.Change{Name: name, Value: &v})
	}
	if len(changes) == 0 {
		return nil
	}
	out, _, err := conf.Edit(body, changes)
	if err != nil {
		return refuse("the settings in sitrep.conf are not ones sitrep reads: %v", err)
	}
	for _, ch := range changes {
		old, now := conf.Line(body, ch.Name), conf.Line(out, ch.Name)
		if old != now {
			p.Conf = append(p.Conf, ConfChange{Name: ch.Name, Old: textsafe.Clean(old, 300).String(), New: textsafe.Clean(now, 300).String()})
			p.changes = append(p.changes, ch)
		}
	}
	return nil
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
			ap.Why = WhyNotHere
		case st.Alias(id) != "":
			ap.Why = "that session is called " + st.Alias(id) + " already"
		case taken[name] != "":
			ap.Why = "the name is held by " + label8(taken[name])
		default:
			for o := range here {
				if strings.HasPrefix(string(o), name) {
					ap.Why = "the name is the start of the id of " + label8(o)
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

// ApplyOptions are what Apply needs besides the plan: the time, and what the backup of the present state says about this machine.
type ApplyOptions struct {
	Now           time.Time
	Host, Version string
}

// Apply does the plan with the time of now.
func Apply(st state.Store, p Plan) []Outcome { return ApplyWith(st, p, ApplyOptions{Now: time.Now()}) }

// ApplyWith does the plan, through the same writers as the commands: a merge or a replace for each queue, the alias writer for each name,
// conf.Edit for the settings, and the log's own writer for the log. A replace first saves the state as it is, and does nothing at all if it
// cannot. A busy lock stops the queues, and says which were not done, since running the restore again finishes the job and adds nothing
// twice.
func ApplyWith(st state.Store, p Plan, o ApplyOptions) []Outcome {
	var out []Outcome
	if p.Options.Replace && p.Any() {
		if p.Log != nil { // before anything is saved or changed: a log folder that cannot be used would fail after the queues were replaced
			if err := (histlog.Log{Dir: st.Dir}).Check(); err != nil {
				return []Outcome{{What: "the history log folder, so nothing was changed", Err: err}}
			}
		}
		path, err := PreRestore(st, o)
		if err != nil {
			return []Outcome{{What: "saving the present state before the replace, so nothing was changed", Err: err}}
		}
		if path != "" {
			out = append(out, Outcome{What: "saved the present state in " + path + "\n  to undo this: sitrep restore --replace " + path})
		}
	}
	q := queue.Queue{Store: st}
	for i, qp := range p.Queues {
		label := label8(qp.Dest)
		var what string
		var err error
		if p.Options.Replace {
			if qp.Same {
				continue
			}
			var before, after int
			before, after, err = q.Replace(qp.Dest, qp.Items)
			what = fmt.Sprintf("%s: replaced, %d items before, %d now", label, before, after)
			if err == nil && after < len(qp.Items) {
				err = fmt.Errorf("%d items did not fit: the queue file is full", len(qp.Items)-after)
			}
		} else {
			var r queue.MergeResult
			r, err = q.Merge(qp.Dest, qp.Items)
			what = fmt.Sprintf("%s: added %d, already there %d", label, r.Added, r.Skipped)
			if err == nil && r.NotAdded > 0 {
				err = fmt.Errorf("%d items did not fit: the queue file is full", r.NotAdded)
			}
		}
		if errors.Is(err, queue.ErrNoSession) { // the folder went between the plan and now
			err = errors.New("the session is gone since the plan was made: run the restore again, which sends its items to the inbox")
		}
		if err != nil {
			out = append(out, Outcome{What: label, Err: err})
			if errors.Is(err, state.ErrBusy) {
				for _, rest := range p.Queues[i+1:] {
					out = append(out, Outcome{What: label8(rest.Dest), Err: errors.New("not done: stopped at a busy lock; run the restore again")})
				}
				// the names, the settings and the log are left too, so that what is done is whole queues and not a mixture of the two states
				return out
			}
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
			out = append(out, Outcome{What: "named " + label8(ap.ID) + " " + ap.Name})
		case errors.Is(err, state.ErrHasAlias):
			// it was named between the plan and now: what it was called is kept
		default:
			out = append(out, Outcome{What: "name " + ap.Name + " on " + label8(ap.ID), Err: err})
		}
	}
	if len(p.changes) > 0 {
		out = append(out, applyConf(st, p, o))
	}
	if p.Log != nil {
		err := histlog.Log{Dir: st.Dir}.Replace(p.Log.Current, p.Log.Previous)
		out = append(out, Outcome{What: fmt.Sprintf("history log: replaced with %d entries", p.Log.Kept), Err: err})
	}
	return out
}

// applyConf changes the theme and the colours in sitrep.conf the way the colour tool does: only those lines, a backup of the file as it was,
// and no write if the file changed since it was read.
func applyConf(st state.Store, p Plan, o ApplyOptions) Outcome {
	c := conf.Open(st.Dir)
	body, err := c.ReadBody()
	if err != nil {
		return Outcome{What: "sitrep.conf", Err: err}
	}
	out, _, err := conf.Edit(body, p.changes)
	if err != nil {
		return Outcome{What: "sitrep.conf", Err: err}
	}
	if conf.OtherLines(body) != conf.OtherLines(out) {
		return Outcome{What: "sitrep.conf", Err: errors.New("the change would touch more than the theme and the colours, so it was not made")}
	}
	if out == body {
		return Outcome{What: "sitrep.conf: the settings are the same"}
	}
	bak, err := c.Backup(body, o.Now)
	if err != nil {
		return Outcome{What: "sitrep.conf", Err: fmt.Errorf("could not save the file before changing it: %w", err)}
	}
	if err := c.WriteBody(out, body); err != nil {
		return Outcome{What: "sitrep.conf", Err: err}
	}
	var names []string
	for _, ch := range p.changes {
		names = append(names, ch.Name)
	}
	return Outcome{What: fmt.Sprintf("sitrep.conf: set %s (the old file is in %s)", strings.Join(names, " and "), filepath.Base(bak))}
}

// resolveOnly finds the session of the archive that --only names: its id or the start of one, its name in the archive, or "inbox". It must
// be exactly one.
func resolveOnly(a *Archive, want string) (state.ID, error) {
	if want == "" {
		return "", nil
	}
	if want == string(state.Inbox) {
		return state.Inbox, nil
	}
	var hits []state.ID
	for name := range a.Files {
		k, id, f := classify(name)
		if k != kindSession || f != "queue" {
			continue
		}
		if strings.HasPrefix(string(id), want) || firstLine(a.Files["sessions/"+string(id)+"/alias"]) == want {
			hits = append(hits, id)
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i] < hits[j] })
	switch len(hits) {
	case 0:
		return "", fmt.Errorf("the archive has no queue for %q: use --summary to see which sessions it has", textsafe.Clean(want, 40))
	case 1:
		return hits[0], nil
	}
	var names []string
	for _, id := range hits {
		names = append(names, label8(id))
	}
	return "", fmt.Errorf("%q is the start of more than one session in the archive (%s): give more of it", textsafe.Clean(want, 40), strings.Join(names, ", "))
}

// CountItems is the number of items in a queue file of an archive: its non-blank lines.
func CountItems(data []byte) int { return countItems(data) }

// SessionIDs are the sessions that the archive has a queue for, sorted.
func SessionIDs(a *Archive) []state.ID {
	var ids []state.ID
	for name := range a.Files {
		if k, id, f := classify(name); k == kindSession && f == "queue" {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// Describe says what a session of the archive was: its name or the start of its id, the folder it worked in, and its Objective, all text
// from the archive, cleaned.
func Describe(a *Archive, id state.ID) string { return describe(a, id) }
