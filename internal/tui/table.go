package tui

import (
	"fmt"
	"slices"

	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/snapshot"
	"strings"
)

// topBody is the one-line-per-session view.
func topBody(s Snapshot, o viewOpts) []string {
	list, _ := shown(s, o.ShowEnded)
	every := list // column widths follow every listed session, so the layout does not change with the filter
	list = sorted(filterSessions(list, o.Filter), o.Sort)
	var head []string

	// a heading wider than its column would push the later ones out of line: the queue column, which holds a short number, grows to its
	// heading, and the others cut theirs
	dw, sw, qw := 9, max(5, ansi.StringWidth(i18n.T("col.state"))), max(5, ansi.StringWidth(i18n.T("col.queue")))
	for _, x := range every {
		dw, sw = max(dw, ansi.StringWidth(x.Dir)), max(sw, ansi.StringWidth(stateText(x)))
	}
	iw := idWidth(s)
	full := min(dw, max((o.Width-16-iw)/3, 6)) // a narrow screen gets a narrow directory column
	// the CTX column goes in when the text of NOW keeps at least minNow columns; it narrows the directory column a little for the room
	dw = full
	showCtx := false
	if withCtx := min(dw, max((o.Width-22-iw)/3, 6)); o.Width-(ansi.StringWidth(gutter("", o))+iw+withCtx+sw+qw+8+ctxWidth+2) >= minNow {
		showCtx, dw = true, withCtx
	}
	ctxHead := ""
	if showCtx {
		ctxHead = idCell(i18n.T("col.ctx"), ctxWidth) + "  "
	}
	cols := gutter("", o) + fmt.Sprintf("%s  %s  %s  %s  %s%s", idCell(i18n.T("col.id"), iw), idCell(i18n.T("col.directory"), dw), idCell(i18n.T("col.state"), sw), padRight(i18n.T("col.queue"), qw), ctxHead, i18n.T("col.now"))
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
		prefix := gutter(x.ID, o) + fmt.Sprintf("%s  %s  %s  %-*d  %s", idCell(x.RowLabel(), iw), padRight(ansi.Truncate(x.Dir, dw, "…"), dw), padRight(stateText(x), sw), qw, x.Queue.Count, ctx)
		line := prefix + ansi.Truncate(text, max(o.Width-ansi.StringWidth(prefix), 1), "…")
		blocks = append(blocks, selectBlock(mark(recentMark([]string{line}, x, o), x, o), x, o))
	}
	return fitBlocks(head, blocks, ids, indexOf(list, o.Sel), o)
}

// maxLabelWidth is the widest the first column grows for an alias; a longer alias is cut with an ellipsis.
const maxLabelWidth = 19 // a name of 12 columns, a space, and the short id in brackets

// idWidth is the width of the first column: four, or the longest label of the whole snapshot (so that a filter does not move it) up to
// maxLabelWidth.
func idWidth(s Snapshot) int {
	w := 4
	for _, x := range s.Sessions { // the cap is on the name: a Branch's mark of its parent comes on top
		w = max(w, min(ansi.StringWidth(x.baseLabel()), maxLabelWidth)+ansi.StringWidth(x.ParentMark()))
	}
	// a Branch under its parent is led by its mark, two columns for each parent above it, so that the short id is never cut
	_, depth := snapshot.Tree(len(s.Sessions), func(i int) string { return s.Sessions[i].ID }, func(i int) string { return s.Sessions[i].Parent })
	return w + 2*slices.Max(append(depth, 0))
}

// idCell is a label cut to the column and padded to its width.
func idCell(label string, w int) string { return padRight(ansi.Truncate(label, w, "…"), w) }

const (
	ctxWidth = 4  // the CTX column: 100%, !9%, or -
	minNow   = 20 // the room the text of NOW keeps before CTX is dropped
)

// ctxCell is the share of the context window left, rounded down, in ctxWidth columns: "62%", "!9%" at 10% or less (so the plain text carries
// the warning, as the ● does for a session that needs you), and "-" where nothing is known. At 20% or less it is bold, but not on a row
// that is already colored: a color reset inside such a row would end its color.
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
