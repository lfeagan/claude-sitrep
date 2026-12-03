package tui

import (
	"charm.land/lipgloss/v2"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"sort"
	"strings"
)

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
		out = append(out, clusterItem{"", i18n.N("cluster.need", n), 0, kindNeed})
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

// styledCluster draws the counts as plain dim text beside the tabs, with only the sessions that need you bold in the needs-you color, so
// that the row is quiet when nothing needs you and nothing else on it looks like an alert, and old data in the error color. Which items those are comes from the spans, and never from the words, which are in the language in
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
			spans = append(spans, span{m.from + 1, m.to + 1, th.Need.Bold(true)})
		case m.kind == kindStale:
			spans = append(spans, span{m.from + 1, m.to + 1, th.Err})
		}
	}
	sort.Slice(spans, func(a, b int) bool { return spans[a].from < spans[b].from })
	var out strings.Builder
	at := 0
	for _, sp := range spans {
		if sp.from > at {
			out.WriteString(th.Dim.Render(pad[at:sp.from]))
		}
		out.WriteString(sp.st.Render(pad[sp.from:sp.to]))
		at = sp.to
	}
	if at < len(pad) {
		out.WriteString(th.Dim.Render(pad[at:]))
	}
	return out.String()
}
