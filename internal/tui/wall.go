package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

// The Wall tab lays the sessions out as tiles of one height, in as many columns as the width holds (docs/WALL.md).

// Tile sizes, cycled with s. The zero value is the standard size.
const (
	wallStandard = iota
	wallRoomy
	wallCompact
	wallSizes
)

var wallSizeNames = [wallSizes]string{"standard", "roomy", "compact"}

// wallNote says how the Wall is sorted and sized when that is not the default, on a line of its own that costs a row only then.
func wallNote(o viewOpts) string {
	var parts []string
	if cardsSort(o.CardsSort) != sortState {
		parts = append(parts, sortText(cardsSort(o.CardsSort)))
	}
	if !o.Auto {
		parts = append(parts, i18n.T("size.label", "name", i18n.T("size."+wallSizeNames[o.Size%wallSizes])))
	}
	return strings.Join(parts, "   ")
}

// wallRows is the height of a tile of each size.
var wallRows = [wallSizes]int{4, 6, 2}

// wallMinTile is the narrowest a tile is made, so the number of columns is at most the width divided by it. wallMaxTile is the widest:
// with few sessions on a wide screen the tiles grow into the room, up to this, so that their text is not cut where there is space.
const (
	wallMinTile = 30
	wallMaxTile = 80
)

// wallCell is where one tile is on the body, for a mouse click: its columns and its rows, both ends included.
type wallCell struct {
	X0, X1, Y0, Y1 int
	ID             string
}

// wallMaxCols is the most tiles that a row of this width holds.
func wallMaxCols(width int) int { return max(width/wallMinTile, 1) }

// wallCols is the number of tiles in a row on a screen of the given width that shows n sessions: no more columns than there are sessions.
func wallCols(width, n int) int { return max(min(wallMaxCols(width), n), 1) }

// wallTileWidth is a tile with its gap, in a row of cols tiles.
func wallTileWidth(width, cols int) int { return min(max(width/cols, 1), wallMaxTile) }

// wallGap is the blank rows between two rows of tiles: none for the compact size.
func wallGap(size int) int {
	if size == wallCompact {
		return 0
	}
	return 1
}

// wallPage is how many sessions ctrl+d and ctrl+u move on a screen of this size: the tile rows that fit, as many sessions as that.
func wallPage(width, height, size int) int {
	pitch := wallRows[size] + wallGap(size)
	rows := max((height-5+wallGap(size))/pitch, 1)
	return rows * wallMaxCols(width)
}

// tileRows is the text of one tile, one string per row and each cut to cw columns. Every size has the same rows for every session.
func tileRows(x Session, size, cw int) []string {
	head := x.Label() + x.ParentMark() + "  " + stateText(x)
	now := x.Now
	if now == "" {
		now = x.Objective
	}
	if now == "" {
		now = "-"
	}
	queue := i18n.T("wall.queue.none")
	if x.Queue.Count > 0 {
		queue = i18n.T("wall.queue.count", "n", x.Queue.Count)
		if len(x.Queue.Items) > 0 {
			queue = i18n.T("wall.queue.first", "n", x.Queue.Count, "item", x.Queue.Items[0])
		}
	}
	dir := x.Dir
	if x.Context != nil && x.Running {
		left := min(max(x.Context.Left(), 0), 100)
		ctx := fmt.Sprintf("%d%%", left)
		if left <= 10 {
			ctx = "!" + ctx
		}
		if w := cw - ansi.StringWidth(ctx) - 1; w >= 8 {
			dir = padRight(ansi.Truncate(dir, w, "…"), w) + " " + ctx
		}
	}
	var rows []string
	switch size {
	case wallCompact:
		if x.Queue.Count > 0 {
			head += fmt.Sprintf("  +%d", x.Queue.Count)
		}
		rows = []string{head, now}
	case wallRoomy:
		rows = []string{head, orDash(x.Objective), orDash(x.Progress), now, queue, dir}
	default:
		rows = []string{head, now, queue, dir}
	}
	for i, r := range rows {
		rows[i] = ansi.Truncate(r, max(cw, 1), "…")
	}
	return rows
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// wallSizeFor is the tile size to draw: the one chosen, or, until a size is chosen (o.Auto), the standard one when every session fits on
// the screen and the compact one when they do not, which shows the most.
func wallSizeFor(s Snapshot, o viewOpts) int {
	if !o.Auto {
		return o.Size % wallSizes
	}
	list, _ := shown(s, o.ShowEnded)
	n := len(filterSessions(list, o.Filter))
	rows := (n + wallCols(o.Width, n) - 1) / wallCols(o.Width, n)
	foot := 0
	if wallNote(o) != "" {
		foot = 1
	}
	if o.Height > 0 && rows*(wallRows[wallStandard]+wallGap(wallStandard))-wallGap(wallStandard) > o.Height-foot {
		return wallCompact
	}
	return wallStandard
}

// wallBody is the tab: the tiles in rows, and the footers. It scrolls by tile row so that the selected tile stays on
// screen, and says how many tiles are above and below. o.Cells, when set, gets the place of every tile that is drawn.
func wallBody(s Snapshot, o viewOpts) []string {
	list, _ := shown(s, o.ShowEnded)
	list = sorted(filterSessions(list, o.Filter), cardsSort(o.CardsSort))
	size := wallSizeFor(s, o)
	var out []string
	if note := wallNote(o); note != "" {
		out = append(out, note)
	}
	if len(list) == 0 && strings.TrimSpace(o.Filter) != "" {
		out = append(out, noMatch(s, o))
	}

	rows, gap := wallRows[size], wallGap(size)
	cols := wallCols(o.Width, len(list))
	tw := wallTileWidth(o.Width, cols)
	cw := max(tw-3, 1) // the text of a tile: its gutter and its gap are not in it
	n := len(list)
	nRows := (n + cols - 1) / cols
	pitch := rows + gap

	selRow := 0
	if i := indexOf(list, o.Sel); i >= 0 {
		selRow = i / cols
	}
	first, shown := 0, nRows
	if o.Height > 0 && nRows > 0 {
		avail := o.Height - len(out)
		fit := func(a int) int { return max((a+gap)/pitch, 1) }
		if nRows*pitch-gap > avail {
			for first = 0; ; first++ {
				up := 0
				if first > 0 {
					up = 1
				}
				shown = fit(avail - up - 1) // room for the line that counts the tiles below
				if first+shown >= nRows {
					shown = min(fit(avail-up), nRows-first)
				}
				if selRow < first+shown || first >= nRows-1 {
					break
				}
			}
		}
	}
	if first > 0 {
		out = append(out, i18n.T("above", "n", first*cols))
	}
	tileOpts := o
	tileOpts.Width = tw - 1
	for r := first; r < first+shown && r < nRows; r++ {
		if r > first && gap > 0 {
			out = append(out, "")
		}
		base := len(out)
		tiles := make([][]string, 0, cols)
		for c := 0; c < cols; c++ {
			i := r*cols + c
			if i >= n {
				break
			}
			x := list[i]
			lines := make([]string, rows)
			for k, text := range tileRows(x, size, cw) {
				lines[k] = padRight(gutter(x.ID, o)+text, tw-1)
			}
			lines = selectBlock(mark(lines, x, tileOpts), x, tileOpts)
			tiles = append(tiles, lines)
			if o.Cells != nil {
				*o.Cells = append(*o.Cells, wallCell{X0: c * tw, X1: max(c*tw, c*tw+tw-2), Y0: base, Y1: base + rows - 1, ID: x.ID})
			}
		}
		for k := 0; k < rows; k++ {
			parts := make([]string, cols)
			for c := range parts {
				if c < len(tiles) {
					parts[c] = tiles[c][k]
				} else {
					parts[c] = strings.Repeat(" ", tw-1)
				}
			}
			out = append(out, strings.Join(parts, " "))
		}
	}
	if below := n - (first+shown)*cols; below > 0 && first+shown < nRows {
		out = append(out, i18n.T("more", "n", below))
	}
	if o.Height > 0 && len(out) > o.Height {
		out = out[:o.Height]
	}
	return out
}
