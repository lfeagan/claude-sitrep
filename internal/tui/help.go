package tui

import (
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"strings"
)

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
		col := ansi.StringWidth(string(r[:k])) // not k: a key may be colored, or a word of two columns a character
		if j+1 >= len(r) || k >= len(r) || width-col < 12 {
			out = append(out, l)
			continue
		}
		wrapped := wrapLines(string(r[k:]), width-col)
		out = append(out, string(r[:k])+wrapped[0])
		for _, w := range wrapped[1:] {
			out = append(out, strings.Repeat(" ", col)+w)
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

// helpLines is the key list: the keys, what the tabs show, and what the colors mean, wrapped and cut to the width.
func helpLines(width int, readOnly bool) []string { return helpLinesFor(width, readOnly, plainTheme()) }

// helpLinesFor is helpLines with the marks drawn in the colors that the theme gives them, so that the legend shows what the screen shows.
// The color names (pink-red, gray) are said only when they are true, in the default theme; another theme says what the mark is for.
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
	name := func(key string) string { // the color's name where it is true, else what the mark is for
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
		{"⑂ └", t("help.m.branch"), "", false},
	}
	keys := []row{
		{"j, k, gg, G, ctrl+d, ctrl+u", t("help.k.move"), "", false},
		{"arrows, home, end, pgup, pgdn", t("help.k.arrows"), "", false},
		{"enter", t("help.k.enter"), "", false},
		{"y, Y", t("help.k.copy"), "", false},
		{"b", t("help.k.branch"), "", false},
		{"R", t("help.k.resume"), "", false},
		{"v, space", t("help.k.view"), "", false},
		{"tab, shift+tab, h, l", t("help.k.tabs"), "", false},
		{"h, l, j, k, arrows", t("help.k.wall"), t("help.k.wall.more"), false},
		{"1-9", t("help.k.take"), "", true},
		{".", t("help.k.ended"), "", false},
		{"s", t("help.k.sort"), "", false},
		{"S", t("help.k.size"), "", false},
		{"/", t("help.k.filter"), "", false},
		{"←→ alt+b alt+f home end", t("help.k.line"), "", false},
		{"i, q", t("help.k.queues"), "", false},
		{"o, enter, dd, K J T", t("help.k.edit"), "", true},
		{"t, P, U, m", t("help.k.send"), "", true},
		{"n", t("help.k.name"), "", true},
		{"z", t("help.k.snooze"), "", true},
		{"C", t("help.k.colors"), "", false},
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
