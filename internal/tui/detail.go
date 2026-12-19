package tui

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

// detailLabels are the labels of the detail view, in the order they are drawn.
var detailLabels = []string{"session", "message_as", "branch", "directory", "state", "process", "quiet", "context", "pinned", "objective", "progress", "now", "queue"}

// detailLabelWidth is the width of the label column: the widest label in the language in use, and a space.
func detailLabelWidth() int {
	w := 0
	for _, k := range detailLabels {
		w = max(w, ansi.StringWidth(i18n.T("detail.label."+k)))
	}
	return w + 1
}

// detailLines lays out one session in full: nothing is cut, long text is wrapped to width,
// and the whole queue is listed.
func detailLines(x Session, width int) []string {
	dl := detailLabelWidth()
	avail := max(width-dl-2, 10)
	var out []string
	row := func(key, text string) {
		label := i18n.T("detail.label." + key)
		for i, l := range wrapText(text, avail, 1<<20) {
			prefix := strings.Repeat(" ", dl+2)
			if i == 0 {
				prefix = "  " + padRight(label, dl)
			}
			out = append(out, prefix+l)
		}
	}
	state := stateLabelText(x)
	switch {
	case x.NeedsInput && x.Blocked != "" && x.Running:
		state = "● " + state + "  " + i18n.T("detail.state.dialog")
	case x.NeedsInput && x.Running:
		state = "● " + state + "  " + i18n.T("detail.state.you")
	case x.Snoozed && x.Running:
		state = "○ " + state + "  " + i18n.T("detail.state.snoozed")
	}
	proc := i18n.T("detail.proc.unknown")
	if x.PID != nil {
		proc = i18n.T("detail.proc.pid", "n", *x.PID)
	}
	row("session", x.ID)
	if x.AgentName != "" && x.Running {
		row("message_as", x.AgentName)
	}
	if x.Parent != "" {
		row("branch", x.ParentLabel)
	}
	row("directory", x.Cwd)
	row("state", state)
	row("process", proc)
	if x.QuietSecs != nil {
		row("quiet", agoText(*x.QuietSecs))
	}
	if text := contextText(x); text != "" {
		row("context", text)
	}
	if x.Pinned {
		row("pinned", i18n.T("detail.pinned"))
	}
	out = append(out, "")
	row("objective", x.Objective)
	row("progress", x.Progress)
	row("now", x.Now)
	out = append(out, "")
	switch {
	case x.Queue.Count == 0:
		row("queue", i18n.T("count.empty"))
	case len(x.Queue.Items) < x.Queue.Count:
		row("queue", i18n.T("detail.queue.some", "n", x.Queue.Count, "m", len(x.Queue.Items)))
	default:
		row("queue", queueWord(x.Queue.Count))
	}
	for i, it := range x.Queue.Items {
		num := fmt.Sprintf("%d. ", i+1)
		w := max(width-dl-2-ansi.StringWidth(num), 10)
		for j, l := range wrapText(it, w, 1<<20) {
			prefix := strings.Repeat(" ", dl+2+ansi.StringWidth(num))
			if j == 0 {
				prefix = strings.Repeat(" ", dl+2) + num
			}
			out = append(out, prefix+l)
		}
	}
	return out
}

// contextText says how full the context window is: what is in it over its size, and the shares used and left. It is empty for a session
// that has ended and said nothing.
func contextText(x Session) string {
	switch c := x.Context; {
	case c != nil && x.Running:
		used := math.Min(math.Max(c.UsedPercent, 0), 100)
		text := i18n.T("detail.ctx.text", "used", tokenText(c.Tokens), "window", tokenText(c.Window), "pct", percentText(used), "left", percentText(100-used))
		if c.At > 0 { // 0 means the time is not known
			if c.Age < 5 {
				return text + i18n.T("detail.ctx.now")
			}
			return text + i18n.T("detail.ctx.ago", "age", agoText(c.Age))
		}
		return text
	case x.Running:
		return i18n.T("detail.ctx.none")
	}
	return ""
}

// tokenText is a count of tokens in short form: 950, 12.5k, 375k, 1M, 1.25M.
func tokenText(n int64) string {
	switch {
	case n < 1000:
		return fmt.Sprint(n)
	case n < 1_000_000:
		return trimZeros(fmt.Sprintf("%.1f", float64(n)/1000)) + "k"
	}
	return trimZeros(fmt.Sprintf("%.2f", float64(n)/1_000_000)) + "M"
}

// percentText is a percentage to one decimal, without a trailing .0.
func percentText(p float64) string { return trimZeros(fmt.Sprintf("%.1f", p)) }

func trimZeros(s string) string {
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

func agoText(secs int64) string {
	switch {
	case secs < 60:
		return fmt.Sprintf("%ds", secs)
	case secs < 3600:
		return fmt.Sprintf("%dm", secs/60)
	}
	return fmt.Sprintf("%dh", secs/3600)
}

// detailBody is how many lines of the detail fit on a screen of this height.
func detailBody(height int) int {
	if height <= 0 {
		return 1 << 20
	}
	return max(height-2, 1) // a title line, and the status bar
}

// detailMax is the largest scroll position for a session at this size.
func detailMax(x Session, width, height int) int {
	return max(len(detailLines(x, width))-detailBody(height), 0)
}

// detailScreen draws the title, the visible part of the detail, and a bar with the keys.
func detailScreen(x Session, width, height, scroll int, th Theme) string {
	return detailScreenKeys(x, width, height, scroll, false, false, "", th)
}

// detailScreenKeys is detailScreen, and says on the bar that a g is waiting for its second key when pending is set. A note, a question or what
// a key just did, takes the bar's place, as the view has no status bar of its own.
func detailScreenKeys(x Session, width, height, scroll int, pending, readOnly bool, note string, th Theme) string {
	lines := detailLines(x, width)
	body := detailBody(height)
	scroll = min(max(scroll, 0), max(len(lines)-body, 0))
	end := min(scroll+body, len(lines))
	view := append([]string{}, lines[scroll:end]...)
	title := th.Label.Render(ansi.Truncate(fmt.Sprintf(" %s  %s", x.Label(), x.Dir), max(width, 1), "…"))
	hints := []string{i18n.T("dhint.back"), i18n.T("dhint.session"), i18n.T("dhint.jump"), i18n.T("dhint.snooze"), i18n.T("dhint.queue"), i18n.T("dhint.scroll"), i18n.T("dhint.ends"), i18n.T("dhint.copy"), i18n.T("dhint.branch"), i18n.T("hint.help")}
	if readOnly { // z is off
		hints = []string{i18n.T("dhint.back"), i18n.T("dhint.session"), i18n.T("dhint.jump"), i18n.T("dhint.queue"), i18n.T("dhint.scroll"), i18n.T("dhint.ends"), i18n.T("dhint.copy"), i18n.T("dhint.branch"), i18n.T("hint.help")}
	}
	if !x.Running { // an ended session has nothing to jump to or branch from, and R resumes it
		for i, h := range hints {
			if h == i18n.T("dhint.branch") {
				hints[i] = i18n.T("dhint.resume")
			}
		}
		hints = slices.DeleteFunc(hints, func(h string) bool { return h == i18n.T("dhint.jump") })
	}
	if len(lines) > body {
		hints = append([]string{i18n.T("dhint.lines", "a", scroll+1, "b", end, "c", len(lines))}, hints...)
	}
	hint := fitHints(hints, max(width, 1))
	if note != "" {
		hint = " " + note
	}
	if pending {
		hint = " g- "
	}
	for i, l := range view {
		view[i] = ansi.Truncate(l, max(width, 1), "…")
	}
	for height > 0 && len(view) < body {
		view = append(view, "")
	}
	bar := th.Status.Width(max(width, 1)).Render(ansi.Truncate(hint, max(width, 1), ""))
	switch height {
	case 1:
		return bar
	case 2: // no room for a title
		return strings.Join(append(view, bar), "\n")
	}
	return strings.Join(append(append([]string{title}, view...), bar), "\n")
}
