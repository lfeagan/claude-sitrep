package tui

import (
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/snapshot"
	"sort"
	"strings"
)

// The Table view can be sorted four ways. Activity is the order sitrep sends, newest first.
const (
	sortActivity = iota
	sortState
	sortDir
	sortQueue
	sortName
	sortCount
)

var sortNames = [sortCount]string{"activity", "state", "directory", "queue", "name"}

// sortText says how a list is sorted: "sort: activity".
func sortText(by int) string { return i18n.T("sort.label", "name", i18n.T("sort."+sortNames[by])) }

// visibleIDs lists the ids in the order a tab draws them, so selection moves the way the eye does.
func visibleIDs(s Snapshot, tab int, showEnded bool, by int, filter string) []string {
	return visibleIDsFor(s, tab, showEnded, by, 0, filter)
}

// cardsOrder is the sorts of the Cards tab, in the order that `s` cycles them. The first is the default: the sessions that need you first.
var cardsOrder = [sortCount]int{sortState, sortActivity, sortDir, sortQueue, sortName}

// cardsSort is the sort the Cards tab uses for the index i into cardsOrder.
func cardsSort(i int) int { return cardsOrder[((i%sortCount)+sortCount)%sortCount] }

// visibleIDsFor is visibleIDs with the Cards tab's own sort, an index into cardsOrder.
func visibleIDsFor(s Snapshot, tab int, showEnded bool, by, cardsBy int, filter string) []string {
	list, _ := shown(s, showEnded)
	list = filterSessions(list, filter)
	switch tab {
	case tabTable:
		list = sorted(list, by)
	case tabCards:
		list = sorted(list, cardsSort(cardsBy))
	default: // the Wall sorts as the Cards do: the sessions that need you first, until s changes it
		list = sorted(list, cardsSort(cardsBy))
	}
	ids := make([]string, len(list))
	for i, x := range list {
		ids[i] = x.ID
	}
	return ids
}

// matches says whether a session contains text, ignoring case, accent form and fullwidth letters (foldText), in the places a person looks:
// its id, directory, state and the three lines of its status block.
func matches(x Session, text string) bool { return matchesFolded(x, foldQuery(text)) }

// foldQuery is the text of a filter as matchesFolded wants it; "" matches every session.
func foldQuery(text string) string { return strings.TrimSpace(foldText(strings.TrimSpace(text))) }

func matchesFolded(x Session, q string) bool {
	if q == "" {
		return true
	}
	// the state is searched as it is shown, and by its English word too, so that waiting finds a waiting session in any language
	fields := []string{x.ID, x.Alias, x.Dir, stateLabelText(x), x.StateLabel, x.Objective, x.Progress, x.Now}
	for _, it := range x.Queue.Items { // the items of its queue too, by their start: a long one is a report, and every key searches again
		fields = append(fields, cutField(it, 200))
	}
	for _, f := range fields {
		if strings.Contains(foldText(f), q) {
			return true
		}
	}
	return false
}

func filterSessions(list []Session, text string) []Session {
	q := foldQuery(text)
	if q == "" {
		return list
	}
	var out []Session
	for _, x := range list {
		if matchesFolded(x, q) {
			out = append(out, x)
		}
	}
	return out
}

// indexOf finds the block of the selected session, or -1.
func indexOf(list []Session, id string) int {
	for i, x := range list {
		if id != "" && x.ID == id {
			return i
		}
	}
	return -1
}

// stateRank orders sessions for the state sort: the ones that need the user come first.
func stateRank(x Session) int {
	switch {
	case x.NeedsInput:
		return 0
	case x.Idle:
		return 3
	case x.State == "working":
		return 1
	case x.State == "waiting":
		return 2
	}
	return 4
}

// byDir and byName compare two sessions by directory and by name, ignoring case. A session with a name comes before one without, and two
// without one are equal.
func byDir(a, b Session) int { return strings.Compare(strings.ToLower(a.Dir), strings.ToLower(b.Dir)) }

func byName(a, b Session) int {
	switch an, bn := a.Alias != "", b.Alias != ""; {
	case an && bn:
		return strings.Compare(strings.ToLower(a.Alias), strings.ToLower(b.Alias))
	case an:
		return -1
	case bn:
		return 1
	}
	return 0
}

// sorted returns a copy of list in the chosen order. A tie goes to the next key in the sort's list (the directory sort, for sessions in
// one directory, goes on by name), and the last tie keeps the order sitrep sent, which is by activity, so rows do not shuffle between refreshes.
func sorted(list []Session, by int) []Session {
	out := append([]Session(nil), list...)
	keys := map[int][]func(a, b Session) int{
		sortState: {func(a, b Session) int { return stateRank(a) - stateRank(b) }},
		sortDir:   {byDir, byName},
		sortQueue: {func(a, b Session) int { return b.Queue.Count - a.Queue.Count }, byDir},
		sortName:  {byName, byDir},
	}[by]
	sort.SliceStable(out, func(i, j int) bool {
		for _, key := range keys {
			if c := key(out[i], out[j]); c != 0 {
				return c < 0
			}
		}
		return false
	})
	if by != sortActivity { // the other sorts put what they sort by first, and a Branch goes where its own state or name puts it
		return out
	}
	order, depth := snapshot.Tree(len(out), func(i int) string { return out[i].ID }, func(i int) string { return out[i].Parent })
	tree := make([]Session, len(out))
	for k, i := range order {
		tree[k] = out[i]
		tree[k].Depth = depth[k]
	}
	return tree
}

// shown returns the sessions to list, and how many finished ones are left out.
func shown(s Snapshot, showEnded bool) (list []Session, ended int) {
	for _, x := range s.Sessions {
		if !x.Running && !showEnded {
			ended++
			continue
		}
		list = append(list, x)
	}
	return list, ended + s.Hidden.Ended
}

// noMatch is the line for a filter that lists nothing; it says so when finished sessions, hidden now, do match.
func noMatch(s Snapshot, o viewOpts) string {
	msg := i18n.T("filter.nomatch")
	if o.ShowEnded {
		return msg
	}
	var gone []Session
	for _, x := range s.Sessions {
		if !x.Running {
			gone = append(gone, x)
		}
	}
	if n := len(filterSessions(gone, o.Filter)); n > 0 {
		msg += i18n.T("filter.ended_hidden", "n", n)
	}
	return msg
}

// stateText is the state as drawn: a ● leads the state of a session that needs the user,
// so it shows in plain text, in screenshots, and for readers who cannot tell the colors apart.
func stateText(x Session) string {
	switch {
	case x.NeedsInput && x.Running:
		return "● " + stateLabelText(x)
	case x.Snoozed && x.Running: // acknowledged: a hollow mark, no color
		return "○ " + stateLabelText(x)
	}
	return stateLabelText(x)
}

// labelParts splits a state label into its word and its age: "idle? 12m" is "idle?" and "12m". The label of a session with no state is "-".
func labelParts(label string) (word, age string) {
	word, age, _ = strings.Cut(label, " ")
	return word, age
}

// stateWord is a word of a state label as it is shown. It is the one place that says it, so that a language can change it: the words
// are working, waiting, idle?, ended, running and blocked, and the code that decides anything uses the fields (State, Idle, Blocked), never
// these words.
func stateWord(word string) string {
	switch word {
	case "working", "waiting", "ended", "running", "blocked":
		return i18n.T("state." + word)
	case "idle?":
		return i18n.T("state.idle")
	}
	return word
}

// stateLabelText is the state label as it is shown: the word, then the age.
func stateLabelText(x Session) string {
	word, age := labelParts(x.StateLabel)
	if age == "" {
		return stateWord(word)
	}
	return stateWord(word) + " " + age
}

// newlyNeedYou is true when some session needs the user now and did not in the last snapshot,
// that is, when something has just stopped and is waiting. A session that was already waiting
// does not count, so a refresh does not ring again.
func newlyNeedYou(prev, next Snapshot) bool {
	was := map[string]bool{}
	for _, x := range prev.Sessions {
		if x.Running && x.NeedsInput {
			was[x.ID] = true
		}
	}
	for _, x := range next.Sessions {
		if x.Running && x.NeedsInput && !was[x.ID] {
			return true
		}
	}
	return false
}

// needYou counts the running sessions that wait for the user.
func needYou(s Snapshot) int {
	n := 0
	for _, x := range s.Sessions {
		if x.Running && x.NeedsInput {
			n++
		}
	}
	return n
}

// counts tallies the sessions for the summary line.
func counts(s Snapshot) (running, working, waiting, idle, ended int) {
	for _, x := range s.Sessions {
		if !x.Running {
			ended++
			continue
		}
		running++
		switch {
		case x.Idle:
			idle++
		case x.Blocked != "":
			waiting++ // it needs the user, whatever the state word says
		case x.State == "working":
			working++
		case x.State == "waiting":
			waiting++
		}
	}
	return running, working, waiting, idle, ended + s.Hidden.Ended
}

// strandedItems is the queue items that ended sessions still hold, the listed ones and those that the listing leaves out.
func strandedItems(s Snapshot) int {
	n := s.Hidden.StrandedItems
	for _, x := range s.Sessions {
		if !x.Running {
			n += x.Queue.Count
		}
	}
	return n
}

// newlyEndedWithItems says which sessions ended between two snapshots with items still in their queues: how many sessions, how many items
// in all, and the first session.
func newlyEndedWithItems(prev, next Snapshot) (sessions, items int, first Session) {
	was := map[string]bool{}
	for _, x := range prev.Sessions {
		was[x.ID] = x.Running
	}
	for _, x := range next.Sessions {
		if !x.Running && was[x.ID] && x.Queue.Count > 0 {
			if sessions == 0 {
				first = x
			}
			sessions++
			items += x.Queue.Count
		}
	}
	return sessions, items, first
}

// cutField is the first n characters of s.
func cutField(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}
