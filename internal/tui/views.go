package tui

import (
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"strings"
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
	Error         bool        // the status text is an error: it is drawn in the error color
	Demo          bool        // made-up sessions: the status bar says so
	NoColor       bool        // the terminal shows no color: a recent session gets a mark in front of it
	Hits          *[]string   // when set, filled with the id of the session on each screen row ("" for none), for a mouse click
	Auto          bool        // no tile size is chosen yet: the Wall picks the one that fits
	Size          int         // the Wall's tile size (wallStandard, wallRoomy or wallCompact)
	Cells         *[]wallCell // when set, filled with the place of each tile of the Wall, for a mouse click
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
	return append(lines[:maxLines-1:maxLines-1], ansi.Truncate(restAfter(text, lines[:maxLines-1]), width, "…"))
}

// restAfter is the text that follows the lines that are shown, taken from the text itself: joining the wrapped lines would put a space
// where a line was broken inside a word (--fg-muted would read --fg- muted).
func restAfter(text string, shown []string) string {
	pos := 0
	for _, l := range shown {
		i := strings.Index(text[pos:], l)
		if i < 0 {
			return strings.Join(shown, " ")
		}
		pos += i + len(l)
	}
	return strings.TrimLeft(text[pos:], " ")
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
