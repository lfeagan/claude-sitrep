package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const detailLabel = 10 // the width of the label column

// detailLines lays out one session in full: nothing is cut, long text is wrapped to width,
// and the whole queue is listed.
func detailLines(x Session, width int) []string {
	avail := max(width-detailLabel-2, 10)
	var out []string
	row := func(label, text string) {
		for i, l := range wrapText(text, avail, 1<<20) {
			prefix := strings.Repeat(" ", detailLabel+2)
			if i == 0 {
				prefix = "  " + padRight(label, detailLabel)
			}
			out = append(out, prefix+l)
		}
	}
	state := stateLabelText(x)
	switch {
	case x.NeedsInput && x.Blocked != "" && x.Running:
		state = "● " + state + "  (waiting at a permission dialog)"
	case x.NeedsInput && x.Running:
		state = "● " + state + "  (waiting for you)"
	case x.Snoozed && x.Running:
		state = "○ " + state + "  (snoozed until it changes)"
	}
	proc := "not known here"
	if x.PID != nil {
		proc = fmt.Sprintf("pid %d", *x.PID)
	}
	row("Session", x.ID)
	row("Directory", x.Cwd)
	row("State", state)
	row("Process", proc)
	if x.QuietSecs != nil {
		row("Quiet", fmt.Sprintf("%s", agoText(*x.QuietSecs)))
	}
	if text := contextText(x); text != "" {
		row("Context", text)
	}
	if x.Pinned {
		row("Pinned", "yes: the Objective is kept as set")
	}
	out = append(out, "")
	row("Objective", x.Objective)
	row("Progress", x.Progress)
	row("Now", x.Now)
	out = append(out, "")
	switch {
	case x.Queue.Count == 0:
		row("Queue", "empty")
	case len(x.Queue.Items) < x.Queue.Count:
		row("Queue", fmt.Sprintf("%d items, the first %d shown", x.Queue.Count, len(x.Queue.Items)))
	default:
		row("Queue", queueWord(x.Queue.Count))
	}
	for i, it := range x.Queue.Items {
		num := fmt.Sprintf("%d. ", i+1)
		w := max(width-detailLabel-2-ansi.StringWidth(num), 10)
		for j, l := range wrapText(it, w, 1<<20) {
			prefix := strings.Repeat(" ", detailLabel+2+ansi.StringWidth(num))
			if j == 0 {
				prefix = strings.Repeat(" ", detailLabel+2) + num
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
		text := fmt.Sprintf("%s / %s tokens  (%s%% used, %s%% left)", tokenText(c.Tokens), tokenText(c.Window), percentText(used), percentText(100-used))
		if c.At > 0 { // 0 means the time is not known
			if c.Age < 5 {
				return text + "  seen now"
			}
			return text + "  seen " + agoText(c.Age) + " ago"
		}
		return text
	case x.Running:
		return "not reported yet (the status line records it)"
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
	return detailScreenKeys(x, width, height, scroll, false, false, th)
}

// detailScreenKeys is detailScreen, and says on the bar that a g is waiting for its second key when pending is set.
func detailScreenKeys(x Session, width, height, scroll int, pending, readOnly bool, th Theme) string {
	lines := detailLines(x, width)
	body := detailBody(height)
	scroll = min(max(scroll, 0), max(len(lines)-body, 0))
	end := min(scroll+body, len(lines))
	view := append([]string{}, lines[scroll:end]...)
	title := th.Label.Render(ansi.Truncate(fmt.Sprintf(" %s  %s", x.Label(), x.Dir), max(width, 1), "…"))
	hints := []string{"esc back", "j/k session", "enter jump", "z snooze", "q queue", "space/b scroll", "gg/G ends", "y copy id", "? help"}
	if readOnly { // z is off
		hints = []string{"esc back", "j/k session", "enter jump", "q queue", "space/b scroll", "gg/G ends", "y copy id", "? help"}
	}
	if len(lines) > body {
		hints = append([]string{fmt.Sprintf("lines %d-%d of %d", scroll+1, end, len(lines))}, hints...)
	}
	hint := fitHints(hints, max(width, 1))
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
