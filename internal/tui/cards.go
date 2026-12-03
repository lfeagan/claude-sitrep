package tui

import (
	"charm.land/lipgloss/v2"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"strings"
)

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
// line. The bar uses the style of the status bar's keys (white on the accent color) so it shows against the pink and gray row colors;
// without color the arrow is followed by a vertical line.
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
// terminal codes that end with the ones that began them and reset nothing else, so that it can sit inside a line that has a color, as a
// full reset would end it. The labels take the dim color at the regular weight, so that the bold header line and the needs-you color are
// what stands out on a card; the name is bold.
type emph struct{ lead, trail, boldOn, boldOff, body string }

// newEmph is the emphasis the theme gives: none in the plain theme.
func newEmph(o viewOpts) emph {
	if o.Theme.Plain {
		return emph{}
	}
	e := emph{boldOn: "\x1b[1m", boldOff: "\x1b[22m"}
	e.lead, e.trail = e.boldOn, e.boldOff
	if sgr := sgrOf(o.Theme.Label); sgr != "" {
		e.lead, e.trail = sgr, "\x1b[22;39m"
	}
	return e
}

// cardEmph is newEmph for the lines of a card under its header, whose text is in the body color: a label ends by going back to it.
func cardEmph(o viewOpts) emph {
	e := newEmph(o)
	if b := sgrOf(o.Theme.Body); b != "" && e.lead != "" {
		e.body = b
		e.trail += b
	}
	return e
}

// inBody colors a line of a card's body, after its gutter of n bytes.
func (e emph) inBody(line string, n int) string {
	if e.body == "" {
		return line
	}
	return line[:n] + e.body + line[n:] + "\x1b[39m"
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

// mark colors a session's lines: pink-red when it waits for the user, which beats the
// gray of recent activity. A session that has waited long (AttnFaded) keeps a weaker tint, so the one that has waited longest is not the
// quietest, unless recent activity colors it.
func mark(lines []string, x Session, o viewOpts) []string {
	if st, ok := rowStyle(x, o); ok {
		return paint(lines, st, o.Width)
	}
	switch {
	case x.Snoozed && x.Running && len(lines) > 0: // only the mark and the state word, in the color the theme gives them
		out := append([]string(nil), lines...)
		st := stateText(x)
		out[0] = strings.Replace(out[0], st, o.Theme.Snooze.Render(st), 1)
		return out
	}
	return lines
}

// rowStyle is the color a session's whole row is painted in, and whether it is painted at all.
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
// color of its state: a top corner on the first line, a bar on the lines between and a bottom corner on the last. The selection column is
// an arrow on the first line, a rail down the card and half a line where it ends, so that it stops short of the bracket.
type markGlyphs struct {
	top, bar, bottom string // the mark column
	arrow, rail, end string // the selection column
	recent           string // the mark of a recent card on the first line, where there is no color to show it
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
// card has a bracket, in the color of what it is: needs you, needed you long ago, recent, or a quiet gray for the rest. With no color to
// show that, a card that needs you has a bold bracket, and a recent one a · on its first line, in the space before its name. A screen under
// 20 columns wide has no gutter.
func cardGutter(x Session, o viewOpts, first, last bool) string {
	if o.Width < 20 {
		return ""
	}
	g, th := cardMarks, o.Theme
	bare := th.Plain || th.Mono || o.NoColor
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

// stateCell is the state of a session, padded to w columns, bold as the rest of a card's header line. The state of one that needs you is in
// the color of its bar, that of a recent one in its color, and that of a snoozed one in the snooze color.
func stateCell(x Session, w int, o viewOpts) string {
	text := stateText(x)
	pad := strings.Repeat(" ", max(w-ansi.StringWidth(text), 0))
	switch {
	case o.Theme.Plain:
	case x.Snoozed && x.Running:
		text = o.Theme.Snooze.Bold(true).Render(text)
	case cardKind(x) == markNeed:
		text = o.Theme.Need.Bold(true).Render(text)
	case cardKind(x) == markRecent:
		text = o.Theme.RecentWord.Bold(true).Render(text)
	default:
		text = newEmph(o).bold(text)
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

// recentMark puts a · in the gutter of a recently active session when there is no color to show it (the mono theme, NO_COLOR): bold alone
// is easy to miss. A session that needs you has its own mark, and the selected one its arrow.
func recentMark(lines []string, x Session, o viewOpts) []string {
	if !(o.NoColor || o.Theme.Mono) || !x.Highlight || !x.Running || x.NeedsInput || o.Width < 20 || len(lines) == 0 || !strings.HasPrefix(lines[0], "  ") {
		return lines
	}
	out := append([]string(nil), lines...)
	out[0] = "· " + out[0][2:]
	return out
}

// cardRoom is how many lines a field of a card, and an item of a queue, may take.
type cardRoom struct {
	field, item int
	compact     bool // only the header and the Now line of a session, and the inbox on one line
	items       int  // how many items of a queue are listed, at most; -1 is as many as SITREP_QUEUE_ITEMS says
}

// cardRooms goes from the roomiest to the tightest: the Cards tab uses the first that shows every session whole, so a screen with
// few sessions gives each its full text, and one with many cuts each to the short form. A form that lists fewer items of a queue (the medium
// and short sizes of S) is tried before the next that cuts the lines, so that compact is the last resort and not the next step.
var cardRooms = []cardRoom{{8, 8, false, -1}, {5, 4, false, -1}, {5, 4, false, 3}, {3, 2, false, -1}, {3, 2, false, 1}}

// cardScroll is the form of a list that scrolls, as no form fits it whole: the short one, with as many items as the setting lists.
var cardScroll = cardRoom{3, 2, false, -1}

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
		head, blocks = spaced(s, head, blocks, ids, o)
		return layBlocks(s, o, head, blocks, ids)
	}
	if o.Height > 0 {
		for _, room := range cardRooms {
			if head, blocks, ids := cardBlocks(s, o, room); fits(head, blocks, o) {
				head, blocks = spaced(s, head, blocks, ids, o)
				return layBlocks(s, o, head, blocks, ids)
			}
		}
	}
	// nothing fits whole: the list scrolls through the short form with every item, or many sessions go compact
	head, blocks, ids := cardBlocks(s, o, cardScroll)
	if o.Height > 0 && len(ids) >= cardsCompactFrom {
		head, blocks, ids = cardBlocks(s, o, cardRoom{field: 1, item: 1, compact: true})
	}
	head, blocks = spaced(s, head, blocks, ids, o)
	return layBlocks(s, o, head, blocks, ids)
}

// spaced puts blank lines in the rows that the cards leave free, in order of worth, so that a gap never costs a line of text: first one
// after the head (the inbox), then one wherever the cards that need you meet the others, then one between every other pair of cards. The
// last two go in all at once or not at all, so that the spacing in a group is even, and the second only after the first. With no height
// (--once), or a list that scrolls, there are none.
func spaced(s Snapshot, head []string, blocks [][]string, ids []string, o viewOpts) ([]string, [][]string) {
	if !fits(head, blocks, o) || len(blocks) == 0 {
		return head, blocks
	}
	free := o.Height - len(head)
	for _, b := range blocks {
		free -= len(b)
	}
	need := make([]bool, len(ids))
	for i, id := range ids {
		if x := sessionOf(s, id); x != nil {
			need[i] = x.NeedsInput && x.Running
		}
	}
	if len(head) > 0 && free > 0 {
		head, free = append(head[:len(head):len(head)], ""), free-1
	}
	var bounds, rest []int
	for i := 0; i+1 < len(blocks); i++ {
		if need[i] != need[i+1] {
			bounds = append(bounds, i)
		} else {
			rest = append(rest, i)
		}
	}
	after := make([]bool, len(blocks))
	if len(bounds) <= free {
		for _, i := range bounds {
			after[i] = true
		}
		if free -= len(bounds); len(rest) <= free {
			for _, i := range rest {
				after[i] = true
			}
		}
	}
	out := make([][]string, len(blocks))
	for i, b := range blocks {
		out[i] = b
		if after[i] {
			out[i] = append(b[:len(b):len(b)], "")
		}
	}
	return head, out
}

// sessionOf is the session of an id in the snapshot, or nil.
func sessionOf(s Snapshot, id string) *Session {
	for i := range s.Sessions {
		if s.Sessions[i].ID == id {
			return &s.Sessions[i]
		}
	}
	return nil
}

// fits says whether the head and the blocks fit in the height. With no height (--once) nothing is cut and no gap is added.
func fits(head []string, blocks [][]string, o viewOpts) bool {
	if o.Height <= 0 {
		return false
	}
	total := len(head)
	for _, b := range blocks {
		total += len(b)
	}
	return total <= o.Height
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
		e := cardEmph(o)
		lb := labelsFor(o.Width)
		row := fmt.Sprintf("%s  %s  %s  %s", e.bold(idCell(x.RowLabel(), iw)), e.bold(padRight(x.Dir, dw)), stateCell(x, sw, o), e.bold(queueWord(x.Queue.Count)))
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
			n := 0
			if g := cardGutter(x, o, false, i == len(block)-1); g != "" && strings.HasPrefix(block[i], "    ") {
				block[i], n = g+block[i][3:], len(g)
			}
			block[i] = e.inBody(block[i], n)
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
