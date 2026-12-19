package tui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/lfeagan/claude-sitrep/internal/live"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// supportedVersion is the highest `sitrep ls --json` version this build understands.
const supportedVersion = 1

const (
	maxOutput   = 8 << 20 // bytes read from sitrep
	maxSessions = 500
	maxItems    = 100
)

// Snapshot is the document `sitrep ls --json -a` prints.
type Snapshot struct {
	Version   int       `json:"version"`
	Generated int64     `json:"generated"`
	Registry  string    `json:"registry"`
	Settings  Settings  `json:"settings"`
	Backup    *Backup   `json:"backup"` // the last backup, or nil when none has been made
	Inbox     Queue     `json:"inbox"`
	Hidden    Hidden    `json:"hidden"`
	Crashed   int       `json:"crashed"` // the sessions within a day that stopped without ending
	Sessions  []Session `json:"sessions"`
}

// Backup is when the last backup was made, and whether that is longer ago than the limit.
type Backup struct {
	At    int64 `json:"at"`
	Age   int64 `json:"age"`
	Stale bool  `json:"stale"`
}

type Settings struct {
	QueueItems       int    `json:"queue_items"`
	HighlightSeconds int    `json:"highlight_seconds"`
	HighlightSGR     string `json:"highlight_sgr"`
	Theme            string `json:"theme"`
	Colors           string `json:"colors"`
}

type Queue struct {
	Count int      `json:"count"`
	Items []string `json:"items"`
}

type Hidden struct {
	Ended         int `json:"ended"`
	StrandedItems int `json:"stranded_items"`
}

// Label is the name a person is shown for a session: its alias, or the Short. Whatever is passed to a command is the ID, never this.
// RowLabel is what the first column of a row holds: the short id, or, for a session with a name, the name (cut with an ellipsis) and the short
// id in brackets, as `sitrep ls` shows it, so that the id to type for a command is never hidden by the name.
func (x Session) RowLabel() string {
	mark := ""
	if x.Depth > 0 { // a Branch listed under its parent
		mark = strings.Repeat("  ", x.Depth-1) + "└ "
	}
	return mark + x.baseLabel() + x.ParentMark()
}

// baseLabel is the short id, or the name (cut with an ellipsis) and the short id in brackets.
func (x Session) baseLabel() string {
	if x.Alias == "" {
		return x.Short
	}
	return ansi.Truncate(x.Alias, 12, "…") + " (" + x.Short + ")"
}

// ParentMark names the parent of a Branch after the fork sign, whatever the sort, unless the Branch is drawn under its parent.
func (x Session) ParentMark() string {
	if x.Parent == "" || x.Depth > 0 {
		return ""
	}
	return " ⑂ " + ansi.Truncate(x.ParentLabel, 12, "…")
}

func (x Session) Label() string {
	if x.Alias != "" {
		return x.Alias
	}
	return x.Short
}

type Session struct {
	ID           string   `json:"id"`
	Short        string   `json:"short"`
	Alias        string   `json:"alias"`
	Dir          string   `json:"dir"`
	Cwd          string   `json:"cwd"`
	Running      bool     `json:"running"`
	State        string   `json:"state"`
	StateLabel   string   `json:"state_label"`
	Age          int64    `json:"age"`
	StateChanged int64    `json:"state_changed"`
	Idle         bool     `json:"idle"`
	NeedsInput   bool     `json:"needs_input"`
	Blocked      string   `json:"blocked"`
	Snoozed      bool     `json:"snoozed"`
	QuietSecs    *int64   `json:"quiet_secs"`
	PID          *int64   `json:"pid"`
	Pinned       bool     `json:"pinned"`
	Highlight    bool     `json:"highlight"`
	Background   bool     `json:"background"` // runs under the daemon, with no terminal of its own
	Clients      []int    `json:"clients"`    // the terminal processes that show a background session
	AttnFaded    bool     `json:"attn_faded"` // needs the user, but for so long that the row is no longer colored
	Objective    string   `json:"objective"`
	Progress     string   `json:"progress"`
	Now          string   `json:"now"`
	Queue        Queue    `json:"queue"`
	Context      *Context `json:"context"`
	AgentName    string   `json:"agent_name"` // what Claude Code calls it among its peers, the name SendMessage takes
	Parent       string   `json:"parent"`     // the session a Branch was forked from
	ParentLabel  string   `json:"-"`          // the parent's label, for the detail view
	Depth        int      `json:"-"`          // how many parents above it a sort that lists Branches under them put it
}

// Context is how full the context window of a session was at its last status line.
type Context struct {
	UsedPercent float64 `json:"used_percent"`
	Window      int64   `json:"window"`
	Tokens      int64   `json:"tokens"`
	At          int64   `json:"at"`
	Age         int64   `json:"-"` // how long before the listing the status line last showed these numbers, worked out from the document's own time
}

// Left is the share of the window left, in whole per cent, rounded down.
func (c Context) Left() int { return int(math.Floor(100 - c.UsedPercent)) }

// decode reads one document. It tolerates fields it does not know, refuses a version it
// does not understand, and cleans every string, so nothing downstream sees raw text.
func decode(r io.Reader) (Snapshot, error) {
	var s Snapshot
	if err := json.NewDecoder(io.LimitReader(r, maxOutput)).Decode(&s); err != nil {
		return Snapshot{}, fmt.Errorf("reading sitrep output: %w", err)
	}
	if s.Version < 1 || s.Version > supportedVersion {
		return Snapshot{}, fmt.Errorf("sitrep speaks JSON version %d; this build understands %d", s.Version, supportedVersion)
	}
	s.sanitize()
	return s, nil
}

func (s *Snapshot) sanitize() {
	if s.Registry != "ok" {
		s.Registry = "unavailable"
	}
	s.Settings.HighlightSGR = clean(s.Settings.HighlightSGR)
	s.Settings.Theme, s.Settings.Colors = clean(s.Settings.Theme), clean(s.Settings.Colors)
	s.Hidden.Ended, s.Hidden.StrandedItems, s.Crashed = max(s.Hidden.Ended, 0), max(s.Hidden.StrandedItems, 0), max(s.Crashed, 0)
	if s.Backup != nil {
		s.Backup.Age = max(s.Backup.Age, 0)
	}
	s.Inbox.sanitize()
	if len(s.Sessions) > maxSessions {
		s.Sessions = s.Sessions[:maxSessions]
	}
	for i := range s.Sessions {
		x := &s.Sessions[i]
		x.ID, x.Short, x.Dir, x.Cwd = clean(x.ID), clean(x.Short), clean(x.Dir), clean(x.Cwd)
		if !state.ValidAlias(x.Alias) { // the document is untrusted: only a name the grammar allows is drawn
			x.Alias = ""
		}
		x.StateLabel = clean(x.StateLabel)
		x.Objective, x.Progress, x.Now = clean(x.Objective), clean(x.Progress), clean(x.Now)
		switch x.State {
		case "working", "waiting", "ended", "running", "-":
		default:
			x.State = "-"
		}
		if x.Blocked != "permission" { // the document is untrusted: only the kinds sitrep writes are known
			x.Blocked = ""
		}
		x.Age = max(x.Age, 0)
		if c := x.Context; c != nil && !(c.UsedPercent >= 0 && c.UsedPercent <= 100 && c.Window >= 1) { // the document is untrusted: a NaN or a range error is no record
			x.Context = nil
		} else if c != nil {
			c.Age = 0
			if c.At > 0 && s.Generated > c.At {
				c.Age = s.Generated - c.At
			}
		}
		x.Queue.sanitize()
		x.AgentName = clean(x.AgentName)
		if r := []rune(x.AgentName); len(r) > live.MaxName { // the document is untrusted: a name is short
			x.AgentName = string(r[:live.MaxName])
		}
		if !state.SessionID(x.Parent) || x.Parent == x.ID {
			x.Parent = ""
		}
		x.Depth = 0
	}
	labels := map[string]string{}
	for _, x := range s.Sessions {
		labels[x.ID] = x.Label()
	}
	for i := range s.Sessions {
		if p := s.Sessions[i].Parent; p != "" {
			if s.Sessions[i].ParentLabel = labels[p]; s.Sessions[i].ParentLabel == "" {
				s.Sessions[i].ParentLabel = p[:min(len(p), 4)]
			}
		}
	}
}

func (q *Queue) sanitize() {
	if len(q.Items) > maxItems {
		q.Items = q.Items[:maxItems]
	}
	for i := range q.Items {
		q.Items[i] = clean(q.Items[i])
	}
	q.Count = max(q.Count, len(q.Items))
}

// limitedBuffer keeps at most max bytes and reports an error past that, so a runaway
// child cannot fill memory.
type limitedBuffer struct {
	buf  bytes.Buffer
	max  int
	over bool // set when a write was refused, whatever error the process then reports
}

var errTooBig = errors.New("output too large")

// keepFirst keeps the first max bytes and quietly drops the rest. It is for stderr, where
// a noisy child must never turn a good run into an error.
type keepFirst struct {
	buf bytes.Buffer
	max int
}

func (k *keepFirst) Write(p []byte) (int, error) {
	if room := k.max - k.buf.Len(); room > 0 {
		k.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if l.buf.Len()+len(p) > l.max {
		l.over = true
		return 0, errTooBig
	}
	return l.buf.Write(p)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
