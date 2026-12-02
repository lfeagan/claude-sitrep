// Package statusline draws the sitrep block of Claude Code's status line: the optional upstream status line (such as Claude HUD) first,
// then the session's Objective, Progress and Now, and a queue line. Claude Code gives it the session as JSON on standard input.
package statusline

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/backup"
	"github.com/lfeagan/claude-sitrep/internal/conf"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/notes"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/runner"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
	"github.com/lfeagan/claude-sitrep/internal/update"
)

const maxInput = 16 << 20

// Line draws the status line.
type Line struct {
	Store state.Store
	Conf  conf.Conf
	Run   runner.Runner
	Env   []string // the environment of the upstream command, which gets SITREP_RENDERING=1 added
	// Version is this program's version; a newer release recorded by the daily check is announced after the queue line. Empty means no notice.
	Version string
	// Now is the time recorded with the context window; time.Now when nil.
	Now func() time.Time
	// UpstreamLimit is how long the upstream command may take; UpstreamTimeout when zero.
	UpstreamLimit time.Duration
}

// UpstreamTimeout bounds the upstream status line: a prompt must not wait for a command that hangs.
const UpstreamTimeout = 3 * time.Second

// Render reads the event from in and writes the status line to out. It never fails: whatever goes wrong, what could be drawn is drawn.
func (l Line) Render(ctx context.Context, in io.Reader, out io.Writer) {
	defer func() { _ = recover() }()
	input, _ := io.ReadAll(io.LimitReader(in, maxInput))
	if cmd := l.Conf.Get("SITREP_HUD_CMD"); cmd != "" {
		limit := l.UpstreamLimit
		if limit <= 0 {
			limit = UpstreamTimeout
		}
		uctx, cancel := context.WithTimeout(ctx, limit)
		// its own process group, so that a timeout kills the shell and whatever the shell started
		up, _ := l.Run.Run(uctx, runner.Cmd{Name: "sh", Args: []string{"-c", cmd}, Stdin: strings.NewReader(string(input)), Env: append(append([]string(nil), l.Env...), "SITREP_RENDERING=1"), NewGroup: true})
		timedOut := uctx.Err() != nil
		cancel()
		// the shell's command substitution drops trailing newlines; exactly one is added. The upstream line is the user's own command and
		// is passed as it is, colors included; only text that came from sessions is filtered. What a command printed before it was cut off
		// at the limit is not drawn: the sitrep lines below are.
		if s := strings.TrimRight(string(up), "\n"); s != "" && !timedOut {
			fmt.Fprintln(out, s)
		}
	}
	var ev struct {
		SessionID string `json:"session_id"`
	}
	if json.NewDecoder(strings.NewReader(string(input))).Decode(&ev) != nil || !state.SessionID(ev.SessionID) {
		return
	}
	id := state.ID(ev.SessionID)
	show := l.Conf.StatusLines()
	if _, err := state.ReadFile(l.Store.Path(id, "notes"), 1<<20); err == nil {
		fmt.Fprint(out, noteLines(notes.Notes{Store: l.Store}, id, show))
	} else if show["objective"] {
		fmt.Fprintln(out, i18n.T("status.objective_unset"))
	}
	qpath := l.Store.Path(id, "queue")
	q := queue.Queue{Store: l.Store}
	n, next := 0, ""
	if fi, err := os.Stat(qpath); err == nil && fi.Size() > 0 {
		n = q.Count(id)
		next = textsafe.Truncate(textsafe.Strip(state.FirstLine(qpath)), 90).String()
	}
	count := i18n.T("count.empty")
	if n > 0 {
		count = i18n.N("count.items", n)
	}
	inbox := q.Count(state.Inbox)
	// the id comes first, so a terminal that cuts a long line cuts the next item and not the id
	name := queue.Label(id)
	if a := l.Store.Alias(id); a != "" {
		name += " " + a // the id stays: it is the stable name, and a name that moves must not mislead
	}
	if p := l.Store.Parent(id); p != "" { // a Branch: the sign is no word, so it needs no catalog, and Claude learns where a Report goes
		name += " ⑂ " + queue.LabelFor(l.Store, p)
	}
	if show["queue"] {
		fmt.Fprintln(out, queueLine(name, count, next, inbox))
	}
	if l.Version != "" {
		if n := update.Notice(l.Store, l.Version); n != "" {
			fmt.Fprintln(out, n)
		}
	}
	if n := backup.Notice(l.Store, l.Conf.BackupWarnDays(), l.clock()); n != "" {
		fmt.Fprintln(out, n)
	}
	l.recordContext(id, input) // last, and best effort: the line is already written
}

// queueLine is the queue line, whole in each of its four forms, so that a language can order its parts as it likes.
func queueLine(name, count, next string, inbox int) string {
	switch {
	case next != "" && inbox > 0:
		return i18n.T("status.queue.next.inbox", "name", name, "count", count, "next", next, "inbox", inbox)
	case next != "":
		return i18n.T("status.queue.next", "name", name, "count", count, "next", next)
	case inbox > 0:
		return i18n.T("status.queue.inbox", "name", name, "count", count, "inbox", inbox)
	}
	return i18n.T("status.queue", "name", name, "count", count)
}

// noteLines are the lines of the status block that come from the session's notes: Objective, Progress and Now, each under its label in the
// language in use, with the text of the three lined up. The values are read by key, as every part of the program reads them, and are cleaned
// and cut like the queue's next item: a notes file is not trusted to be short or clean. A line that the user turned off, or that has no
// text, is not drawn.
func noteLines(n notes.Notes, id state.ID, show map[string]bool) string {
	keys := []struct{ field, label string }{{"Objective", "label.objective"}, {"Progress", "label.progress"}, {"Now", "label.now"}}
	width := 0
	for _, k := range keys {
		width = max(width, ansi.StringWidth(i18n.T(k.label)))
	}
	var out strings.Builder
	for _, k := range keys {
		if !show[strings.ToLower(k.field)] {
			continue
		}
		v := textsafe.Strip(n.Get(id, k.field)).String()
		if v == "" {
			continue
		}
		label := i18n.T(k.label)
		out.WriteString(cutLines(label+strings.Repeat(" ", width-ansi.StringWidth(label))+" "+v, 300) + "\n")
	}
	return out.String()
}

// cutLines cuts every line of text to at most n characters.
func cutLines(text string, n int) string {
	lines := strings.SplitAfter(text, "\n")
	for i, l := range lines {
		body := strings.TrimSuffix(l, "\n")
		if r := []rune(body); len(r) > n {
			lines[i] = string(r[:n]) + l[len(body):]
		}
	}
	return strings.Join(lines, "")
}

// window is the part of Claude Code's input that says how full the context window is.
type window struct {
	ContextWindow *struct {
		Size           *float64 `json:"context_window_size"`
		UsedPercentage *float64 `json:"used_percentage"`
		CurrentUsage   *struct {
			Input         float64 `json:"input_tokens"`
			CacheCreation float64 `json:"cache_creation_input_tokens"`
			CacheRead     float64 `json:"cache_read_input_tokens"`
		} `json:"current_usage"`
	} `json:"context_window"`
}

// ContextOf reads the context window of a session from the status line's input, and says whether there is one. The percentage is
// used_percentage when that is above 0: Claude Code sends 0 or null before the first answer though current_usage is real, so otherwise it
// is the tokens over the size. A window and no usage (a new session, or just after /compact) is empty, 0 used.
func ContextOf(input []byte, now time.Time) (state.Context, bool) {
	var w window
	if json.Unmarshal(input, &w) != nil || w.ContextWindow == nil || w.ContextWindow.Size == nil {
		return state.Context{}, false
	}
	cw := w.ContextWindow
	size := *cw.Size
	if size != math.Trunc(size) || size < 1 || size > state.MaxWindow {
		return state.Context{}, false
	}
	c := state.Context{Window: int64(size), At: now.Unix()}
	if u := cw.CurrentUsage; u != nil {
		sum := u.Input + u.CacheCreation + u.CacheRead
		if sum < 0 || sum > state.MaxTokens || sum != math.Trunc(sum) {
			return state.Context{}, false
		}
		c.Tokens = int64(sum)
	}
	switch {
	case cw.UsedPercentage != nil && *cw.UsedPercentage > 0:
		c.UsedPercent = *cw.UsedPercentage
	case c.Tokens > 0:
		c.UsedPercent = math.Min(float64(c.Tokens)/size*100, 100)
	}
	return c, c.Valid()
}

// clock is the time of this line: Now, or the real time.
func (l Line) clock() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func (l Line) recordContext(id state.ID, input []byte) {
	if c, ok := ContextOf(input, l.clock()); ok {
		_ = l.Store.RecordContext(id, c) // a failed write is not the line's concern
	}
}
