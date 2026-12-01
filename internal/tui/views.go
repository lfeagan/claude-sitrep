package tui

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

// The views are pure: a snapshot and some options go in, lines of text come out.

const (
	tabCards = iota
	tabTable
	tabWall
	tabCount
)

var tabKeys = [tabCount]string{"tab.cards", "tab.table", "tab.wall"}

// tabName is the name of a tab, in the language in use.
func tabName(i int) string { return i18n.T(tabKeys[i]) }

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

type viewOpts struct {
	Width, Height int
	ShowEnded     bool
	Sort          int
	CardsSort     int    // the sort of the Cards and the Wall, an index into cardsOrder (0, the zero value, puts the sessions that need you first)
	CardsSize     int    // how much a card shows: 0 is what fits (as the height allows), then full, medium, short and compact
	Sel           string // the id of the selected session, "" for none
	Filter        string // only sessions that contain this text are listed
	Theme         Theme
	NoBottomRow   bool        // a frame for a pipe: it has no keys to name, so no bottom row
	NoHints       bool        // the user turned the keys off: the bottom row is empty until something happens
	NoData        bool        // no snapshot has arrived yet, so the counts would be a guess
	StaleSecs     int         // how old the data on screen is, in seconds, when it is old (0 when it is fresh)
	Error         bool        // the status text is an error: it is drawn in the error colour
	Demo          bool        // made-up sessions: the status bar says so
	NoColour      bool        // the terminal shows no colour: a recent session gets a mark in front of it
	Hits          *[]string   // when set, filled with the id of the session on each screen row ("" for none), for a mouse click
	Auto          bool        // no tile size is chosen yet: the Wall picks the one that fits
	Size          int         // the Wall's tile size (wallStandard, wallRoomy or wallCompact)
	Cells         *[]wallCell // when set, filled with the place of each tile of the Wall, for a mouse click
}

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
	for _, f := range append([]string{x.ID, x.Alias, x.Dir, stateLabelText(x), x.StateLabel, x.Objective, x.Progress, x.Now}, x.Queue.Items...) { // the items of its queue too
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

// gutter is the two columns before a row: a marker on the selected session. A narrow screen has none.
func gutter(id string, o viewOpts) string {
	switch {
	case o.Width < 20:
		return ""
	case id != "" && id == o.Sel:
		return "▶ "
	}
	return "  "
}

// selectBlock gives the selected session's lines a solid two-column bar in the gutter, over the whole block, with an arrow on the first
// line. The bar uses the style of the status bar's keys (white on the accent colour) so it shows against the pink and grey row colours;
// without colour the arrow is followed by a vertical line.
func selectBlock(lines []string, x Session, o viewOpts) []string {
	if o.Width < 20 || x.ID == "" || x.ID != o.Sel {
		return lines
	}
	cont := "  "
	if o.Theme.Plain {
		cont = "│ "
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		glyph := cont
		if i == 0 {
			glyph = "▶ "
		}
		out[i] = o.Theme.StatusKey.Render(glyph) + ansi.TruncateLeft(l, 2, "")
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
	return out
}

func padRight(s string, w int) string {
	if d := w - ansi.StringWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// wrapText wraps to width and keeps at most maxLines, ending the last with an ellipsis.
func wrapText(text string, width, maxLines int) []string {
	width = max(width, 1)
	if text == "" {
		return []string{""}
	}
	lines := strings.Split(ansi.Wrap(text, width, ""), "\n")
	if len(lines) <= maxLines {
		return lines
	}
	rest := strings.Join(lines[maxLines-1:], " ")
	return append(lines[:maxLines-1:maxLines-1], ansi.Truncate(rest, width, "…"))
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

func queueWord(n int) string {
	if n == 0 {
		return i18n.T("count.empty")
	}
	return i18n.N("count.items", n)
}

// field lays out "    Label:   text" with a hanging indent, in at most maxLines lines.
func field(label, text string, width, maxLines int) []string {
	return fieldWith(emph{}, label, labelSet("").w, text, width, maxLines)
}

// cardLabels are the words that head the lines of a card, and the width of the column that holds them. There are three sets, by the width
// of the screen, so that a narrow screen gives the text the room: the words, then Obj:, Prog:, Now: and Queue:, then O:, P:, N: and Q:.
type cardLabels struct {
	obj, prog, now, queue string
	w                     int // the column, with the space after the longest label
}

// The widths below which a card uses the shorter labels. 0 means no limit, as for --once, and is wide.
//
// A longer label costs the text 4 columns where it starts, so a window that is one column wider shows less text than the one before it.
// The steps are at widths where 4 columns are a small part of the line (about 7%), not at 48, where a drop of 10% put a wider window's
// cards taller than a narrower one's.
const (
	narrowCards = 64
	mediumCards = 96
)

// labelSet is the labels of one size, from the catalog: suffix is "", ".m" or ".s". The column is as wide as the widest, and a space.
func labelSet(suffix string) cardLabels {
	l := cardLabels{obj: i18n.T("label.objective" + suffix), prog: i18n.T("label.progress" + suffix), now: i18n.T("label.now" + suffix), queue: i18n.T("label.queue" + suffix)}
	for _, w := range []string{l.obj, l.prog, l.now, l.queue} {
		l.w = max(l.w, ansi.StringWidth(w)+1)
	}
	return l
}

func labelsFor(width int) cardLabels {
	switch {
	case width <= 0 || width >= mediumCards:
		return labelSet("")
	case width >= narrowCards:
		return labelSet(".m")
	}
	return labelSet(".s")
}

// fieldWith is field with the label set off by e.
func fieldWith(e emph, label string, lw int, text string, width, maxLines int) []string {
	prefix := "    " + padRight(label, lw)
	avail := max(width-ansi.StringWidth(prefix), 10)
	lines := wrapText(text, avail, maxLines)
	out := make([]string, len(lines))
	for i, l := range lines {
		if i == 0 {
			out[i] = "    " + e.label(padRight(label, lw)) + l
		} else {
			out[i] = strings.Repeat(" ", ansi.StringWidth(prefix)) + l
		}
	}
	return out
}

// emph sets the words that head a card (the labels, the numbers of a queue, the session's name) off from the text. It is made of raw
// terminal codes that end with the ones that began them and reset nothing else, so that it can sit inside a line that has a colour, as a
// full reset would end it. The labels take the accent colour and are bold, the name only bold.
type emph struct{ lead, trail, boldOn, boldOff string }

// newEmph is the emphasis the theme gives: none in the plain theme.
func newEmph(o viewOpts) emph {
	if o.Theme.Plain {
		return emph{}
	}
	e := emph{boldOn: "\x1b[1m", boldOff: "\x1b[22m"}
	e.lead, e.trail = e.boldOn, e.boldOff
	if sgr := sgrOf(o.Theme.Head); sgr != "" {
		e.lead, e.trail = sgr, "\x1b[22;39m"
	}
	return e
}

// sgrOf is the terminal codes that start a style, taken from what it draws.
func sgrOf(st lipgloss.Style) string {
	out := st.Render("x")
	if i := strings.Index(out, "x"); i > 0 {
		return out[:i]
	}
	return ""
}

func (e emph) label(s string) string {
	if e.lead == "" || strings.TrimSpace(s) == "" {
		return s
	}
	body := strings.TrimRight(s, " ")
	return e.lead + body + e.trail + s[len(body):]
}

func (e emph) bold(s string) string {
	if e.boldOn == "" {
		return s
	}
	return e.boldOn + s + e.boldOff
}

// queueLines lists numbered items, the first under label, each wrapped to maxLines. Items
// sit under the label column, or at indent when there is no label.
func queueLines(label string, q Queue, width, maxLines, indent, limit int) []string {
	return queueLinesWith(emph{}, label, labelSet("").w, q, width, maxLines, indent, limit)
}

// queueLinesWith is queueLines with the label and the numbers set off by e.
func queueLinesWith(e emph, label string, lw int, q Queue, width, maxLines, indent, limit int) []string {
	if limit >= 0 && len(q.Items) > limit { // sitrep sends every item; the setting says how many to list
		q.Items = q.Items[:limit]
	}
	var out []string
	pad := strings.Repeat(" ", indent)
	for i, it := range q.Items {
		num := fmt.Sprintf("%d. ", i+1)
		prefix := pad + num
		if i == 0 && label != "" {
			prefix = "    " + padRight(label, lw) + num
		}
		avail := max(width-ansi.StringWidth(prefix), 10)
		for j, l := range wrapText(it, avail, maxLines) {
			if j == 0 {
				lead := pad + e.label(strings.TrimRight(num, " ")) + " "
				if i == 0 && label != "" {
					lead = "    " + e.label(padRight(label, lw)) + e.label(strings.TrimRight(num, " ")) + " "
				}
				out = append(out, lead+l)
			} else {
				out = append(out, strings.Repeat(" ", ansi.StringWidth(prefix))+l)
			}
		}
	}
	if more := q.Count - len(q.Items); more > 0 {
		out = append(out, pad+i18n.T("more.items", "n", more))
	}
	return out
}

func paint(lines []string, st lipgloss.Style, width int) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		// clip first: a style with a width wraps a line that is too wide, it does not cut it
		out[i] = st.Width(width).Render(ansi.Truncate(l, width, "…"))
	}
	return out
}

// mark colours a session's lines: pink-red when it waits for the user, which beats the
// grey of recent activity. A session that has waited long (AttnFaded) keeps a weaker tint, so the one that has waited longest is not the
// quietest, unless recent activity colours it.
func mark(lines []string, x Session, o viewOpts) []string {
	if st, ok := rowStyle(x, o); ok {
		return paint(lines, st, o.Width)
	}
	switch {
	case x.Snoozed && x.Running && len(lines) > 0: // only the mark and the state word, in the colour the theme gives them
		out := append([]string(nil), lines...)
		st := stateText(x)
		out[0] = strings.Replace(out[0], st, o.Theme.Snooze.Render(st), 1)
		return out
	}
	return lines
}

// rowStyle is the colour a session's whole row is painted in, and whether it is painted at all.
func rowStyle(x Session, o viewOpts) (lipgloss.Style, bool) {
	switch {
	case x.NeedsInput && x.Running && !x.AttnFaded:
		return o.Theme.Attn, true
	case x.Highlight && x.Running:
		return o.Theme.Hot, true
	case x.NeedsInput && x.Running && o.Theme.HasDull:
		return o.Theme.Dull, true
	}
	return lipgloss.NewStyle(), false
}

// cardKind is how a card is marked: it needs you, it needed you long ago, it was active in the last minute, or it is not marked.
const (
	markNone = iota
	markNeed
	markFade
	markRecent
)

func cardKind(x Session) int {
	switch {
	case x.NeedsInput && x.Running && !x.AttnFaded:
		return markNeed
	case x.Highlight && x.Running:
		return markRecent
	case x.NeedsInput && x.Running:
		return markFade
	}
	return markNone
}

// markGlyphs are the characters of the three columns in front of a card, in one place. The mark column is a bracket down the card in the
// colour of its state: a top corner on the first line, a bar on the lines between and a bottom corner on the last. The selection column is
// an arrow on the first line, a rail down the card and half a line where it ends, so that it stops short of the bracket.
type markGlyphs struct {
	top, bar, bottom string // the mark column
	arrow, rail, end string // the selection column
	recent           string // the mark of a recent card on the first line, where there is no colour to show it
}

var cardMarks = markGlyphs{top: "┏", bar: "┃", bottom: "┗", arrow: "▶", rail: "│", end: "╵", recent: "·"}

// mark is the glyph of the mark column for a line of a card.
func (g markGlyphs) mark(first, last bool) string {
	switch {
	case first:
		return g.top
	case last:
		return g.bottom
	}
	return g.bar
}

// selection is the glyph of the selection column for a line of the selected card.
func (g markGlyphs) selection(first, last bool) string {
	switch {
	case first:
		return g.arrow
	case last:
		return g.end
	}
	return g.rail
}

// cardGutter is the three columns before a line of a card (first and last say which line it is): the mark, the selection, and a space. Every
// card has a bracket, in the colour of what it is: needs you, needed you long ago, recent, or a quiet grey for the rest. With no colour to
// show that, a card that needs you has a bold bracket, and a recent one a · on its first line, in the space before its name. A screen under
// 20 columns wide has no gutter.
func cardGutter(x Session, o viewOpts, first, last bool) string {
	if o.Width < 20 {
		return ""
	}
	g, th := cardMarks, o.Theme
	bare := th.Plain || th.Mono || o.NoColour
	style, gap := th.Quiet, " "
	switch cardKind(x) {
	case markNeed:
		style = th.Need
	case markFade:
		if !bare {
			style = th.Fade
		}
	case markRecent:
		style = th.Recent
		if bare {
			style = th.Quiet
			if first {
				gap = g.recent
			}
		}
	}
	sel := " "
	if x.ID != "" && x.ID == o.Sel {
		sel = th.Head.Render(g.selection(first, last))
	}
	return style.Render(g.mark(first, last)) + sel + gap
}

// stateCell is the state of a session, padded to w columns. The state of one that needs you is bold in the colour of its bar, that of a
// recent one is in its colour, and that of a snoozed one in the snooze colour.
func stateCell(x Session, w int, o viewOpts) string {
	text := stateText(x)
	pad := strings.Repeat(" ", max(w-ansi.StringWidth(text), 0))
	switch {
	case o.Theme.Plain:
	case x.Snoozed && x.Running:
		text = o.Theme.Snooze.Render(text)
	case cardKind(x) == markNeed:
		text = o.Theme.Need.Bold(true).Render(text)
	case cardKind(x) == markRecent:
		text = o.Theme.RecentWord.Render(text)
	}
	return text + pad
}

// cardsSortNote says how the Cards are sorted when that is not the default order.
func cardsSortNote(o viewOpts) string {
	note := ""
	if cardsSort(o.CardsSort) != sortState {
		note = "   " + sortText(cardsSort(o.CardsSort))
	}
	if o.CardsSize > 0 {
		note += "   " + i18n.T("size.label", "name", i18n.T(cardSizeKeys[(o.CardsSize-1)%len(cardSizeKeys)]))
	}
	return note
}

// roomLimit is how many items of a queue a card lists: the most that its size lists, and no more than SITREP_QUEUE_ITEMS says.
func roomLimit(room cardRoom, setting int) int {
	if room.items < 0 || (setting >= 0 && setting < room.items) {
		return setting
	}
	return room.items
}

// recentMark puts a · in the gutter of a recently active session when there is no colour to show it (the mono theme, NO_COLOR): bold alone
// is easy to miss. A session that needs you has its own mark, and the selected one its arrow.
func recentMark(lines []string, x Session, o viewOpts) []string {
	if !(o.NoColour || o.Theme.Mono) || !x.Highlight || !x.Running || x.NeedsInput || o.Width < 20 || len(lines) == 0 || !strings.HasPrefix(lines[0], "  ") {
		return lines
	}
	out := append([]string(nil), lines...)
	out[0] = "· " + out[0][2:]
	return out
}

// stateText is the state as drawn: a ● leads the state of a session that needs the user,
// so it shows in plain text, in screenshots, and for readers who cannot tell the colours apart.
func stateText(x Session) string {
	switch {
	case x.NeedsInput && x.Running:
		return "● " + stateLabelText(x)
	case x.Snoozed && x.Running: // acknowledged: a hollow mark, no colour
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

// cardRoom is how many lines a field of a card, and an item of a queue, may take.
type cardRoom struct {
	field, item int
	compact     bool // only the header and the Now line of a session, and the inbox on one line
	items       int  // how many items of a queue are listed, at most; -1 is as many as SITREP_QUEUE_ITEMS says
}

// cardRooms goes from the roomiest to the tightest: the Cards tab uses the first that shows every session whole, so a screen with
// few sessions gives each its full text, and one with many cuts each to the short form.
var cardRooms = []cardRoom{{8, 8, false, -1}, {5, 4, false, -1}, {3, 2, false, -1}}

// cardSizes are the sizes that S chooses, in the order it goes through them after "what fits": full, medium, short and compact. They cut the
// number of items of a queue as well as the lines of each.
var cardSizes = []cardRoom{{8, 8, false, -1}, {5, 4, false, 3}, {3, 2, false, 1}, {1, 1, true, 0}}

var cardSizeKeys = []string{"size.full", "size.medium", "size.short", "size.compact"}

// cardsCompactFrom is how many sessions it takes for the Cards tab to give up the Objective and the Progress of each when even the short form
// does not fit: with fewer, scrolling through whole cards is fine.
const cardsCompactFrom = 5

// cardsBody is today's multi-line view: a block per session.
func cardsBody(s Snapshot, o viewOpts) []string {
	if o.CardsSize > 0 { // a size that was chosen: every session at it, and the list scrolls
		head, blocks, ids := cardBlocks(s, o, cardSizes[(o.CardsSize-1)%len(cardSizes)])
		return layBlocks(s, o, head, blocks, ids)
	}
	if o.Height > 0 {
		for _, room := range cardRooms[:len(cardRooms)-1] {
			head, blocks, ids := cardBlocks(s, o, room)
			total := len(head)
			for _, b := range blocks {
				total += len(b)
			}
			if total <= o.Height {
				return layBlocks(s, o, head, blocks, ids)
			}
		}
	}
	head, blocks, ids := cardBlocks(s, o, cardRooms[len(cardRooms)-1])
	if o.Height > 0 && len(ids) >= cardsCompactFrom {
		total := len(head)
		for _, b := range blocks {
			total += len(b)
		}
		if total > o.Height {
			head, blocks, ids = cardBlocks(s, o, cardRoom{field: 1, item: 1, compact: true})
		}
	}
	return layBlocks(s, o, head, blocks, ids)
}

// layBlocks fits the blocks of the cards to the height.
func layBlocks(s Snapshot, o viewOpts, head []string, blocks [][]string, ids []string) []string {
	list, _ := shown(s, o.ShowEnded)
	list = sorted(filterSessions(list, o.Filter), cardsSort(o.CardsSort))
	return fitBlocks(head, blocks, ids, indexOf(list, o.Sel), o)
}

// cardBlocks lays out the header and a block per session within room.
func cardBlocks(s Snapshot, o viewOpts, room cardRoom) (head []string, blocks [][]string, ids []string) {
	list, _ := shown(s, o.ShowEnded)
	list = sorted(filterSessions(list, o.Filter), cardsSort(o.CardsSort))
	note := cardsSortNote(o)
	if s.Inbox.Count > 0 {
		head = append(head, i18n.T("inbox.title", "count", queueWord(s.Inbox.Count)))
		if room.compact {
			head[len(head)-1] += i18n.T("inbox.key")
		}
		if note != "" && ansi.StringWidth(head[len(head)-1]+note) <= o.Width {
			head[len(head)-1] += note
			note = ""
		}
		if !room.compact {
			head = append(head, queueLinesWith(newEmph(o), "", 0, s.Inbox, o.Width, room.item, 4, roomLimit(room, s.Settings.QueueItems))...)
		}
	}
	if note != "" { // no inbox line to carry it, or no room on it
		head = append(head, strings.TrimLeft(note, " "))
	}
	dw, sw, iw := 9, 5, idWidth(s)
	for _, x := range list {
		dw, sw = max(dw, ansi.StringWidth(x.Dir)), max(sw, ansi.StringWidth(stateText(x)))
	}
	if len(list) == 0 && strings.TrimSpace(o.Filter) != "" {
		head = append(head, "  "+noMatch(s, o)) // under the rows' two-column indent
	}
	for _, x := range list {
		ids = append(ids, x.ID)
		e := newEmph(o)
		lb := labelsFor(o.Width)
		row := fmt.Sprintf("%s  %s  %s  %s", e.bold(idCell(x.RowLabel(), iw)), padRight(x.Dir, dw), stateCell(x, sw, o), queueWord(x.Queue.Count))
		block := []string{ansi.Truncate(cardGutter(x, o, true, false)+row, o.Width, "…")}
		if room.compact {
			now, label := x.Now, lb.now
			if now == "" {
				now, label = x.Objective, lb.obj
			}
			block = append(block, fieldWith(e, label, lb.w, now, o.Width, 1)...)
		} else {
			block = append(block, fieldWith(e, lb.obj, lb.w, x.Objective, o.Width, room.field)...)
			block = append(block, fieldWith(e, lb.prog, lb.w, x.Progress, o.Width, room.field)...)
			block = append(block, fieldWith(e, lb.now, lb.w, x.Now, o.Width, room.field)...)
			block = append(block, queueLinesWith(e, lb.queue, lb.w, x.Queue, o.Width, room.item, 4+lb.w, roomLimit(room, s.Settings.QueueItems))...)
		}
		for i := 1; i < len(block); i++ { // the lines under the header start with the indent that the gutter replaces
			if g := cardGutter(x, o, false, i == len(block)-1); g != "" && strings.HasPrefix(block[i], "    ") {
				block[i] = g + block[i][3:]
			}
		}
		blocks = append(blocks, block)
	}
	return head, blocks, ids
}

// fitBlocks fits whole sessions to the height and adds the footers. When they do not all
// fit it scrolls by block, so that the selected one (sel, or -1) stays on the screen, and
// says how many are above and below.
func fitBlocks(head []string, blocks [][]string, ids []string, sel int, o viewOpts) []string {
	total := len(head)
	for _, b := range blocks {
		total += len(b)
	}
	limit := 0 // 0 means everything fits
	if o.Height > 0 && total > o.Height {
		limit = o.Height - 1 // leave a line for "+N more"
	}
	first := 0
	if limit > 0 && sel > 0 { // scroll, so that the whole selected block is on screen
		avail := limit - len(head)
		for first < sel {
			h := 0
			for _, b := range blocks[first : sel+1] {
				h += len(b)
			}
			above := 0
			if first > 0 {
				above = 1
			}
			if h+above <= avail {
				break
			}
			first++
		}
	}
	out := append([]string{}, head...)
	hits := make([]string, len(out)) // the session of each line of out, "" for a line that is none
	add := func(lines []string, id string) {
		out = append(out, lines...)
		for range lines {
			hits = append(hits, id)
		}
	}
	if first > 0 {
		add([]string{i18n.T("above", "n", first)}, "")
	}
	count := first
	for i, b := range blocks[first:] {
		if limit > 0 && len(out)+len(b) > limit {
			if count == first { // never show nothing: the first block shown is clipped to the room there is
				add(b[:min(len(b), max(limit-len(out), 1))], ids[first+i])
				count++
			}
			break
		}
		add(b, ids[first+i])
		count++
	}
	if count < len(blocks) {
		add([]string{i18n.T("more", "n", len(blocks)-count)}, "")
	}
	if o.Height > 0 && len(out) > o.Height {
		out = out[:o.Height]
		hits = hits[:o.Height]
	}
	if o.Hits != nil {
		*o.Hits = hits
	}
	return out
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

// clusterItem is one thing the top row says after the tabs, with the text that joins it to the one before, and how much it matters: a
// narrow screen keeps the lowest numbers.
type clusterItem struct {
	sep, text string
	prio      int
	kind      clusterKind // what the item is, for its style; the style never comes from searching the text, which is in the language in use
}

// clusterKind is what a cluster item says, for the style it is drawn in.
type clusterKind int

const (
	kindPlain clusterKind = iota
	kindNeed              // the sessions that need the user: in bold
	kindStale             // the age of the data on screen: in the error color
)

// clusterSpan is where an item of a kind is in the text that fitCluster made: byte offsets, from and up to.
type clusterSpan struct {
	from, to int
	kind     clusterKind
}

// staleText says how old the data on screen is.
func staleText(secs int) string {
	age := fmt.Sprintf("%ds", secs)
	switch {
	case secs >= 3600:
		age = fmt.Sprintf("%dh", secs/3600)
	case secs >= 60:
		age = fmt.Sprintf("%dm", secs/60)
	}
	return i18n.T("cluster.stale", "age", age)
}

// clusterItems are the counts, then what is not normal, in the order they are drawn. stale is the age of the data on screen in seconds, 0
// when it is fresh.
func clusterItems(s Snapshot, tab, stale int) []clusterItem {
	r, _, _, _, e := counts(s)
	var out []clusterItem
	if n := needYou(s); n > 0 {
		out = append(out, clusterItem{"", i18n.T("cluster.need", "n", n), 0, kindNeed})
	}
	sep := ""
	if len(out) > 0 {
		sep = "   "
	}
	out = append(out, clusterItem{sep, i18n.T("cluster.running", "n", r), 2, kindPlain})
	if e > 0 {
		out = append(out, clusterItem{", ", i18n.T("cluster.ended", "n", e), 3, kindPlain})
	}
	if stale > 0 { // old data is the one thing that makes the counts untrue, so it outranks them
		out = append(out, clusterItem{"   ", staleText(stale), 1, kindStale})
	}
	if n := s.Inbox.Count; n > 0 && tab != tabCards { // the Cards have the inbox in a block of their own
		out = append(out, clusterItem{"   ", i18n.T("cluster.inbox", "n", n), 4, kindPlain})
	}
	if n := strandedItems(s); n > 0 { // the ended sessions' items: p moves them to the inbox
		out = append(out, clusterItem{"   ", i18n.T("cluster.stranded", "n", n), 5, kindPlain})
	}
	if b := s.Backup; b != nil && b.Stale { // the nightly job may have stopped
		out = append(out, clusterItem{"   ", i18n.T("cluster.backup", "n", b.Age/86400), 6, kindPlain})
	}
	return out
}

// fitCluster joins the items that fit in width columns: whole ones, the most important first, drawn in their own order. None when the
// most important does not fit.
func fitCluster(items []clusterItem, width int) string {
	text, _ := fitClusterSpans(items, width)
	return text
}

// fitClusterSpans is fitCluster, and where the items of a kind are in the text.
func fitClusterSpans(items []clusterItem, width int) (string, []clusterSpan) {
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return items[order[a]].prio < items[order[b]].prio })
	for k := len(items); k >= 1; k-- {
		keep := map[int]bool{}
		for _, i := range order[:k] {
			keep[i] = true
		}
		out := ""
		var spans []clusterSpan
		for i, it := range items {
			if !keep[i] {
				continue
			}
			if out != "" {
				out += it.sep
			}
			from := len(out)
			out += it.text
			if it.kind != kindPlain {
				spans = append(spans, clusterSpan{from, len(out), it.kind})
			}
		}
		if ansi.StringWidth(out) <= width {
			return out, spans
		}
	}
	return "", nil
}

// shortSummary is the cluster in full: the counts, and what is not normal.
func shortSummary(s Snapshot) string { return fitCluster(clusterItems(s, tabCards, 0), 1<<30) }

// topBody is the one-line-per-session view.
func topBody(s Snapshot, o viewOpts) []string {
	list, _ := shown(s, o.ShowEnded)
	every := list // column widths follow every listed session, so the layout does not change with the filter
	list = sorted(filterSessions(list, o.Filter), o.Sort)
	var head []string

	dw, sw := 9, 5
	for _, x := range every {
		dw, sw = max(dw, ansi.StringWidth(x.Dir)), max(sw, ansi.StringWidth(stateText(x)))
	}
	iw := idWidth(s)
	full := min(dw, max((o.Width-16-iw)/3, 6)) // a narrow screen gets a narrow directory column
	// the CTX column goes in when the text of NOW keeps at least minNow columns; it narrows the directory column a little for the room
	dw = full
	showCtx := false
	if withCtx := min(dw, max((o.Width-22-iw)/3, 6)); o.Width-(ansi.StringWidth(gutter("", o))+iw+withCtx+sw+13+ctxWidth+2) >= minNow {
		showCtx, dw = true, withCtx
	}
	ctxHead := ""
	if showCtx {
		ctxHead = padRight(i18n.T("col.ctx"), ctxWidth) + "  "
	}
	cols := gutter("", o) + fmt.Sprintf("%s  %s  %s  %s  %s%s", idCell(i18n.T("col.id"), iw), padRight(i18n.T("col.directory"), dw), padRight(i18n.T("col.state"), sw), padRight(i18n.T("col.queue"), 5), ctxHead, i18n.T("col.now"))
	if sortNote := "   " + sortText(o.Sort); ansi.StringWidth(cols+sortNote) <= o.Width { // a note that does not fit is left out, not cut
		cols += sortNote
	}
	head = append(head, o.Theme.Label.Render(cols))
	if len(list) == 0 && strings.TrimSpace(o.Filter) != "" {
		head = append(head, "  "+noMatch(s, o)) // under the rows' two-column indent
	}
	var blocks [][]string
	var ids []string
	for _, x := range list {
		ids = append(ids, x.ID)
		text := x.Now
		if text == "" {
			text = x.Objective
		}
		ctx := ""
		if showCtx {
			ctx = ctxCell(x, o) + "  "
		}
		prefix := gutter(x.ID, o) + fmt.Sprintf("%s  %s  %s  %-5d  %s", idCell(x.RowLabel(), iw), padRight(ansi.Truncate(x.Dir, dw, "…"), dw), padRight(stateText(x), sw), x.Queue.Count, ctx)
		line := prefix + ansi.Truncate(text, max(o.Width-ansi.StringWidth(prefix), 1), "…")
		blocks = append(blocks, selectBlock(mark(recentMark([]string{line}, x, o), x, o), x, o))
	}
	return fitBlocks(head, blocks, ids, indexOf(list, o.Sel), o)
}

// tabParts is the text of each tab's name, as the tab bar draws it.
func tabParts(active int, th Theme) []string {
	var parts []string
	for i := 0; i < tabCount; i++ {
		n := tabName(i)
		switch {
		case th.Plain && i == active:
			parts = append(parts, "["+n+"] ")
		case th.Plain:
			parts = append(parts, " "+n+"  ")
		case i == active:
			parts = append(parts, th.TabActive.Render(n))
		default:
			parts = append(parts, th.Tab.Render(n))
		}
	}
	return parts
}

func tabBar(active, width int, th Theme) []string {
	return []string{ansi.Truncate(strings.Join(tabParts(active, th), ""), max(width, 1), ""), th.Rule.Render(strings.Repeat("─", max(width, 1)))}
}

// tabAt is the tab whose name is under column x of the tab bar, or -1: the names, with the space around them that the bar draws, so that a
// click just beside a name is still a click on it.
func tabAt(x int, th Theme) int {
	col := 0
	for i, p := range tabParts(0, th) {
		col += ansi.StringWidth(p)
		if x >= 0 && x < col {
			return i
		}
	}
	return -1
}

// topRow is the tab bar with the cluster after the names of the tabs, behind a dim bar: the counts, and what is not normal. The tabs
// keep their columns, whatever the counts say, and the cluster shows only the whole items that fit, from the first.
func topRow(s Snapshot, tab int, o viewOpts) []string {
	bar := tabBar(tab, o.Width, o.Theme)
	const sep = " │ "
	room := o.Width - ansi.StringWidth(bar[0]) - ansi.StringWidth(sep)
	demo := ""
	if o.Demo { // a demo must be said, so it comes before the counts and they give way to it
		for _, note := range []string{" " + i18n.T("cluster.demo") + " ", " " + i18n.T("cluster.demo.short") + " "} {
			if w := ansi.StringWidth(note) + 1; w <= room {
				demo, room = o.Theme.Warn.Render(note)+" ", room-w
				break
			}
		}
	}
	text, spans := fitClusterSpans(clusterItems(s, tab, o.StaleSecs), room-2) // two spaces round the counts
	if o.NoData {                                                             // there are no counts yet, and a 0 would be said as if it were known
		text, spans = i18n.T("cluster.waiting"), nil
		if ansi.StringWidth(text)+2 > room {
			text = ""
		}
	}
	if demo == "" && text == "" {
		return bar
	}
	bar[0] += o.Theme.Rule.Render(sep) + demo
	if text != "" {
		bar[0] += styledCluster(text, spans, o.Theme)
	}
	return bar
}

// styledCluster draws the counts on the accent, with only the sessions that need you in bold, so that nothing else on the row looks like an
// alert, and old data in the error color. Which items those are comes from the spans, and never from the words, which are in the language in
// use.
func styledCluster(text string, marks []clusterSpan, th Theme) string {
	pad := " " + text + " "
	type span struct {
		from, to int
		st       lipgloss.Style
	}
	var spans []span
	for _, m := range marks {
		switch {
		case m.kind == kindNeed && !th.Plain:
			spans = append(spans, span{0, m.to + 1, th.Status.Bold(true)}) // from the pad, so the bar is bold from its first column
		case m.kind == kindStale:
			spans = append(spans, span{m.from + 1, m.to + 1, th.Err})
		}
	}
	sort.Slice(spans, func(a, b int) bool { return spans[a].from < spans[b].from })
	var out strings.Builder
	at := 0
	for _, sp := range spans {
		if sp.from > at {
			out.WriteString(th.Status.Render(pad[at:sp.from]))
		}
		out.WriteString(sp.st.Render(pad[sp.from:sp.to]))
		at = sp.to
	}
	if at < len(pad) {
		out.WriteString(th.Status.Render(pad[at:]))
	}
	return out.String()
}

// hintsFor are the keys the bottom row names, most useful first. tab switch comes last, as the tabs are on the screen already.
func hintsFor(tab int, showEnded bool) []string {
	ended := i18n.T("hint.show_ended")
	if showEnded {
		ended = i18n.T("hint.hide_ended")
	}
	t := func(k string) string { return i18n.T("hint." + k) }
	switch tab {
	case tabWall:
		return []string{t("quit"), t("jump"), t("move"), t("sort"), t("size"), t("name"), t("filter"), t("take"), ended, t("tab"), t("help")}
	case tabCards:
		return []string{t("quit"), t("jump"), t("sort"), t("size"), t("name"), t("filter"), t("take"), ended, t("tab"), t("help")}
	case tabTable:
		return []string{t("quit"), t("jump"), t("sort"), t("name"), t("filter"), t("take"), ended, t("tab"), t("help")}
	}
	return []string{t("quit"), t("jump"), t("name"), t("filter"), t("take"), ended, t("tab"), t("help")}
}

// statusBar is the bottom row, from the left edge: what is happening now (a message, a question, the line being typed), which takes the
// place of the keys, or else the keys.
func statusBar(width int, text string, isErr bool, tab int, showEnded, noHints bool, th Theme) string {
	if text == "" {
		if noHints {
			return strings.Repeat(" ", width)
		}
		return th.Label.Width(width).Render(fitHints(hintsFor(tab, showEnded), width))
	}
	line := padRight(ansi.Truncate(" "+text, width, ""), width)
	if isErr {
		return th.Err.Render(line)
	}
	return line
}

// fitHints joins the key hints of a footer, most important first, with the last one (the help) always kept: the ones that do not fit in
// width are dropped from the end, so a narrow screen loses the least useful hint and never the way to the help. It returns "" when not even
// the last one fits.
func fitHints(hints []string, width int) string {
	last := hints[len(hints)-1]
	for n := len(hints) - 1; n >= 0; n-- {
		line := " " + strings.Join(append(append([]string{}, hints[:n]...), last), "  ") + " "
		if ansi.StringWidth(line) <= width {
			return line
		}
	}
	return ""
}

// helpWrap wraps a help line that is wider than the screen at the column where its description starts, so a narrow screen shows all of
// it. A line with no description column, or a screen too narrow to hold one, is left for the caller to cut.
func helpWrap(lines []string, width int) []string {
	var out []string
	for _, l := range lines {
		if ansi.StringWidth(l) <= width {
			out = append(out, l)
			continue
		}
		r := []rune(l)
		j := 2
		for j+1 < len(r) && !(r[j] == ' ' && r[j+1] == ' ') {
			j++
		}
		k := j
		for k < len(r) && r[k] == ' ' {
			k++
		}
		if j+1 >= len(r) || k >= len(r) || width-k < 12 {
			out = append(out, l)
			continue
		}
		wrapped := strings.Split(ansi.Wrap(string(r[k:]), width-k, ""), "\n")
		out = append(out, string(r[:k])+wrapped[0])
		for _, w := range wrapped[1:] {
			out = append(out, strings.Repeat(" ", k)+w)
		}
	}
	return out
}

// helpStep is how far a key scrolls the key list, in lines.
func helpStep(key string, height int) (int, bool) {
	page := max(height-2, 1)
	switch key {
	case "j", "down":
		return 1, true
	case "k", "up":
		return -1, true
	case "pgdown", "space", "ctrl+f", "ctrl+d":
		return page, true
	case "pgup", "ctrl+b", "ctrl+u":
		return -page, true
	case "g", "home":
		return -1 << 20, true
	case "G", "end":
		return 1 << 20, true
	}
	return 0, false
}

// helpLines is the key list: the keys, what the tabs show, and what the colours mean, wrapped and cut to the width.
func helpLines(width int, readOnly bool) []string { return helpLinesFor(width, readOnly, plainTheme()) }

// helpLinesFor is helpLines with the marks drawn in the colours that the theme gives them, so that the legend shows what the screen shows.
// The colour names (pink-red, grey) are said only when they are true, in the default theme; another theme says what the mark is for.
func helpLinesFor(width int, readOnly bool, th Theme) []string {
	t := i18n.T
	// a row is a key (or a word) and what it does, with lines that carry on; the keys stay as they are typed
	type row struct {
		key, desc string
		more      string
		writes    bool // the key changes state, so a read-only dashboard does not list it
	}
	section := func(title string, keyW int, rows []row) []string {
		out := []string{title, ""}
		for _, r := range rows {
			if readOnly && r.writes {
				continue
			}
			out = append(out, "  "+padRight(r.key, keyW)+"  "+r.desc)
			if r.more != "" {
				out = append(out, strings.Repeat(" ", keyW+4)+r.more)
			}
		}
		return out
	}
	name := func(key string) string { // the colour's name where it is true, else what the mark is for
		if th.Stock {
			return t(key)
		}
		return t(key + ".role")
	}
	marks := []row{
		{th.Need.Render(name("help.m.attn.key")), t("help.m.attn"), t("help.m.attn.more"), false},
		{th.Snooze.Render("○"), t("help.m.snoozed"), "", false},
		{th.Rule.Render("▶ │"), t("help.m.selected"), "", false},
		{th.Recent.Render(name("help.m.recent.key")), t("help.m.recent"), "", false},
		{th.Quiet.Render(name("help.m.other.key")), t("help.m.other"), "", false},
		{stateWord("idle?"), t("help.m.idle"), "", false},
	}
	keys := []row{
		{"j, k, gg, G, ctrl+d, ctrl+u", t("help.k.move"), "", false},
		{"arrows, home, end, pgup, pgdn", t("help.k.arrows"), "", false},
		{"enter", t("help.k.enter"), "", false},
		{"y, Y", t("help.k.copy"), "", false},
		{"v, space", t("help.k.view"), "", false},
		{"tab, shift+tab, h, l", t("help.k.tabs"), "", false},
		{"h, l, j, k, arrows", t("help.k.wall"), t("help.k.wall.more"), false},
		{"1-9", t("help.k.take"), "", true},
		{".", t("help.k.ended"), "", false},
		{"s", t("help.k.sort"), "", false},
		{"S", t("help.k.size"), "", false},
		{"/", t("help.k.filter"), "", false},
		{"ctrl+u, ctrl+w", t("help.k.line"), "", false},
		{"i, q", t("help.k.queues"), "", false},
		{"o, enter, dd, K J T", t("help.k.edit"), "", true},
		{"t, P, U, m", t("help.k.send"), "", true},
		{"n", t("help.k.name"), "", true},
		{"z", t("help.k.snooze"), "", true},
		{"C", t("help.k.colours"), "", false},
		{"p", t("help.k.prune"), "", true},
		{"r", t("help.k.refresh"), "", false},
		{"?", t("help.k.help"), "", false},
		{"x, ctrl+c", t("help.k.quit"), "", false},
	}
	tabs := []row{
		{tabName(tabCards), t("help.t.cards"), "", false},
		{tabName(tabTable), t("help.t.table"), "", false},
		{tabName(tabWall), t("help.t.wall"), "", false},
	}
	lines := section(t("help.title.marks"), 12, marks)
	lines = append(lines, "")
	lines = append(lines, section(t("help.title.keys"), 29, keys)...)
	lines = append(lines, "")
	lines = append(lines, section(t("help.title.tabs"), 6, tabs)...)
	if readOnly {
		lines = append(lines, "", t("help.readonly"))
	}
	lines = helpWrap(lines, width)
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, max(width, 1), "…")
	}
	return lines
}

func helpScreen(width, height int, readOnly bool, scroll int, th Theme) string {
	lines := helpLinesFor(width, readOnly, th)
	hint := i18n.T("help.bar")
	if height > 0 {
		room := max(height-1, 0)
		if len(lines) > room {
			scroll = max(0, min(scroll, len(lines)-room))
			hint = i18n.T("help.bar.scroll", "a", scroll+1, "b", scroll+room, "c", len(lines))
		} else {
			scroll = 0
		}
		lines = lines[scroll:min(len(lines), scroll+room)]
		for len(lines) < room {
			lines = append(lines, "")
		}
	}
	bar := th.Status.Width(max(width, 1)).Render(ansi.Truncate(hint, max(width, 1), ""))
	if height == 1 {
		return bar
	}
	return strings.Join(append(lines, bar), "\n")
}

// render lays out the whole screen: tabs on top, the body, the status bar at the bottom.
func render(s Snapshot, tab int, errText string, o viewOpts) string {
	if o.Height == 1 { // one row: the tabs cannot be drawn, so the row says what is happening, or else the counts
		if o.Hits != nil {
			*o.Hits = []string{""}
		}
		if errText != "" {
			return statusBar(o.Width, errText, o.Error, tab, o.ShowEnded, o.NoHints, o.Theme)
		}
		text, spans := fitClusterSpans(clusterItems(s, tab, o.StaleSecs), max(o.Width-2, 0))
		if o.NoData {
			text, spans = i18n.T("cluster.waiting"), nil
		}
		return ansi.Truncate(styledCluster(text, spans, o.Theme), max(o.Width, 1), "")
	}
	bar := topRow(s, tab, o)
	bodyOpts := o
	if o.Height > 0 { // a height of 0 means no limit, as for --once
		bodyOpts.Height = max(o.Height-len(bar)-1, 1)
	}
	var body []string
	var hits []string
	if o.Hits != nil {
		bodyOpts.Hits = &hits
	}
	var cells []wallCell
	switch tab {
	case tabTable:
		body = topBody(s, bodyOpts)
	case tabWall:
		if o.Cells != nil {
			bodyOpts.Cells = &cells
		}
		body = wallBody(s, bodyOpts)
	default:
		body = cardsBody(s, bodyOpts)
	}
	if o.Cells != nil {
		*o.Cells = (*o.Cells)[:0]
		for _, c := range cells {
			c.Y0, c.Y1 = c.Y0+len(bar), c.Y1+len(bar)
			*o.Cells = append(*o.Cells, c)
		}
	}
	for i, l := range body { // a last guard: nothing may be wider than the screen
		body[i] = ansi.Truncate(l, max(o.Width, 1), "…")
	}
	for len(body) < bodyOpts.Height { // pad, so the status bar sits on the last row
		body = append(body, "")
	}
	lines := append(bar, body...)
	if !o.NoBottomRow {
		lines = append(lines, statusBar(o.Width, errText, o.Error, tab, o.ShowEnded, o.NoHints, o.Theme))
	}
	if o.Hits != nil {
		h := append(make([]string, len(bar)), hits...)
		for len(h) < len(bar)+len(body) { // the body was padded
			h = append(h, "")
		}
		if !o.NoBottomRow {
			h = append(h, "") // the bottom row
		}
		*o.Hits = h
	}
	if o.Height > 0 && len(lines) > o.Height { // a tiny screen: keep the status bar, drop from the top
		lines = append(lines[:o.Height-1], lines[len(lines)-1])
		if o.Hits != nil {
			*o.Hits = append((*o.Hits)[:o.Height-1], "")
		}
	}
	return strings.Join(lines, "\n")
}

// maxLabelWidth is the widest the first column grows for an alias; a longer alias is cut with an ellipsis.
const maxLabelWidth = 19 // a name of 12 columns, a space, and the short id in brackets

// idWidth is the width of the first column: four, or the longest label of the whole snapshot (so that a filter does not move it) up to
// maxLabelWidth.
func idWidth(s Snapshot) int {
	w := 4
	for _, x := range s.Sessions {
		w = max(w, min(ansi.StringWidth(x.RowLabel()), maxLabelWidth))
	}
	return w
}

// idCell is a label cut to the column and padded to its width.
func idCell(label string, w int) string { return padRight(ansi.Truncate(label, w, "…"), w) }

const (
	ctxWidth = 4  // the CTX column: 100%, !9%, or -
	minNow   = 20 // the room the text of NOW keeps before CTX is dropped
)

// ctxCell is the share of the context window left, rounded down, in ctxWidth columns: "62%", "!9%" at 10% or less (so the plain text carries
// the warning, as the ● does for a session that needs you), and "-" where nothing is known. At 20% or less it is bold, but not on a row
// that is already coloured: a colour reset inside such a row would end its colour.
func ctxCell(x Session, o viewOpts) string {
	if x.Context == nil || !x.Running {
		return padRight("-", ctxWidth)
	}
	left := min(max(x.Context.Left(), 0), 100)
	text := fmt.Sprintf("%d%%", left)
	if left <= 10 {
		text = "!" + text
	}
	cell := padRight(text, ctxWidth)
	if left <= 20 && !(x.Running && ((x.NeedsInput && !x.AttnFaded) || x.Highlight)) {
		cell = o.Theme.Warn.Render(cell)
	}
	return cell
}
