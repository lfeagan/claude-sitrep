// Package snapshot is the one picture of everything sitrep knows: the sessions that ran in the last day, their notes and queues, and the
// inbox. `sitrep ls --json` is its encoding (version 1), and the dashboard reads it directly. Every string in it is a textsafe.Text, so
// no raw text reaches a consumer.
package snapshot

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/backup"
	"github.com/lfeagan/claude-sitrep/internal/clock"
	"github.com/lfeagan/claude-sitrep/internal/conf"
	"github.com/lfeagan/claude-sitrep/internal/live"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/runner"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// Version is the version of the document.
const Version = 1

// Window is how long ago a session may have changed and still be listed, in seconds.
const Window = 86400

const maxRead = 8 << 20

// Snapshot is the document `sitrep ls --json` prints. The field order is the document's order.
type Snapshot struct {
	Version   int       `json:"version"`
	Generated int64     `json:"generated"`
	Registry  string    `json:"registry"` // "ok", or "unavailable" when no live session could be read
	Settings  Settings  `json:"settings"`
	Backup    *Backup   `json:"backup,omitempty"` // the last backup that reached a folder; absent when none has
	Hidden    Hidden    `json:"hidden"`
	Crashed   int       `json:"crashed,omitempty"` // the sessions within a day that stopped without ending (live.Crashed)
	Inbox     Queue     `json:"inbox"`
	Sessions  []Session `json:"sessions"`
}

// Settings are the values a consumer needs to draw the same way as the plain listing.
type Settings struct {
	QueueItems       int    `json:"queue_items"`
	HighlightSeconds int    `json:"highlight_seconds"`
	HighlightSGR     string `json:"highlight_sgr"`
	Theme            string `json:"theme"`  // SITREP_THEME, for the dashboard
	Colors           string `json:"colors"` // SITREP_COLORS, for the dashboard
}

// Backup says when the last backup was made, and whether that is longer ago than SITREP_BACKUP_WARN days.
type Backup struct {
	At    int64         `json:"at"`    // when, in epoch seconds
	Age   int64         `json:"age"`   // how long ago, in seconds
	Stale bool          `json:"stale"` // older than the limit; never true when the limit is 0
	Name  textsafe.Text `json:"name"`  // the file name of the archive
}

// Hidden counts what a listing without ended sessions left out.
type Hidden struct {
	Ended         int `json:"ended"`
	StrandedItems int `json:"stranded_items"`
}

// Queue holds the true count and the items a cap allowed.
type Queue struct {
	Count int             `json:"count"`
	Items []textsafe.Text `json:"items"`
}

// Session is one session.
type Session struct {
	ID           state.ID `json:"id"`
	Short        string   `json:"short"`
	Alias        string   `json:"alias"` // the name the user gave the session, or empty
	Running      bool     `json:"running"`
	State        string   `json:"state"`
	StateLabel   string   `json:"state_label"`
	Age          int64    `json:"age"`
	StateChanged int64    `json:"state_changed"`
	QuietSecs    *int64   `json:"quiet_secs"`
	Idle         bool     `json:"idle"`
	NeedsInput   bool     `json:"needs_input"`
	Blocked      string   `json:"blocked,omitempty"` // "permission" while the session waits at a dialog; absent otherwise
	Snoozed      bool     `json:"snoozed"`
	PID          *int     `json:"pid"`
	Pinned       bool     `json:"pinned"`
	Highlight    bool     `json:"highlight"`
	AttnFaded    bool     `json:"attn_faded,omitempty"`
	Background   bool     `json:"background,omitempty"`
	Clients      []int    `json:"clients,omitempty"`
	// ContinuedFrom is the session whose terminal shows this background session after a resume moved the conversation here
	ContinuedFrom state.ID `json:"continued_from,omitempty"`
	// WindowOf is, for a session shown as ended although its terminal is open, the background session that its conversation went on as
	WindowOf state.ID `json:"window_of,omitempty"`
	// AgentName is what Claude Code calls a running session among its peers: the name that SendMessage takes, which is not its id
	AgentName *textsafe.Text `json:"agent_name,omitempty"`
	// Parent is, for a Branch, the session it was forked from: the listed session that conversation went on as after a resume, when there is one
	Parent    state.ID      `json:"parent,omitempty"`
	Dir       textsafe.Text `json:"dir"`
	Cwd       textsafe.Text `json:"cwd"`
	Objective textsafe.Text `json:"objective"`
	Progress  textsafe.Text `json:"progress"`
	Now       textsafe.Text `json:"now"`
	Queue     Queue         `json:"queue"`
	Context   *Context      `json:"context"` // how full the context window was at the last status line, or null
}

// Context is how full a session's context window is, as its status line last said.
type Context struct {
	UsedPercent float64 `json:"used_percent"`
	Window      int64   `json:"window"`
	Tokens      int64   `json:"tokens"`
	At          int64   `json:"at"` // when the status line last showed these numbers, in epoch seconds
}

// Label is the name a person is shown for the session: its alias, or the Short.
func (s Session) Label() string {
	if s.Alias != "" {
		return s.Alias
	}
	return s.Short
}

// Builder makes snapshots.
type Builder struct {
	Store     state.Store
	ConfigDir string // Claude Code's folder, for transcripts and the registry
	Conf      conf.Conf
	Reg       live.Registry
	Clock     clock.Clock
	Boot      func() (time.Time, bool) // when the system started; nil means unknown
}

// Options say what to include. Cap limits the items listed in each queue; below zero lists them all.
type Options struct {
	All bool
	Cap int
}

type found struct {
	id      string
	changed int64
}

// Build reads the state folder and the registry once and returns the snapshot.
func (b Builder) Build(ctx context.Context, opt Options) Snapshot {
	now := b.Clock.Now().Unix()
	set := b.Reg.Read(ctx)
	hlsec := b.Conf.HighlightSeconds()
	q := queue.Queue{Store: b.Store}
	snap := Snapshot{
		Version: Version, Generated: now, Registry: "unavailable",
		Settings: Settings{QueueItems: b.Conf.QueueItems(), HighlightSeconds: hlsec, HighlightSGR: b.Conf.HighlightSGR(), Theme: b.Conf.Theme(), Colors: b.Conf.Colors()},
		Sessions: []Session{},
	}
	if set.OK {
		snap.Registry = "ok"
	}
	if l, ok := backup.ReadLast(b.Store); ok {
		snap.Backup = &Backup{At: l.At.Unix(), Age: int64(l.Age(b.Clock.Now())) / int64(time.Second), Stale: l.Stale(b.Clock.Now(), b.Conf.BackupWarnDays()), Name: l.Name}
	}
	snap.Inbox = readQueue(b.Store.Path(state.Inbox, "queue"), opt.Cap)

	clients, clientsKnown := b.clients(ctx, set)
	// a session whose own process is a client of a background session is that session's window: the same conversation, under its old id
	windowOf, continuedFrom := map[string]string{}, map[string]string{}
	for _, e := range set.Entries {
		for bg, pids := range clients {
			if e.PID > 0 && !e.Bg && string(e.ID) != bg && slices.Contains(pids, e.PID) {
				windowOf[string(e.ID)], continuedFrom[bg] = bg, string(e.ID)
			}
		}
	}
	var boot time.Time
	if b.Boot != nil {
		if t, ok := b.Boot(); ok {
			boot = t
		}
	}
	last := map[state.ID]int64{} // when each session was last seen to do something
	for _, f := range b.sessions(now, set) {
		id := state.ID(f.id)
		word := live.Word(b.Store, f.id)
		if live.Crashed(set, f.id, word, f.changed, now, boot) && live.Resumable(b.ConfigDir, f.id) {
			snap.Crashed++
		}
		// a window that holds nothing of its own is over under its old id: the conversation goes on as the session it shows. One with items or a
		// name stays until they are adopted.
		_, window := windowOf[f.id]
		folded := window && q.Count(id) == 0 && b.Store.Alias(id) == "" && !state.IsRegular(b.Store.Path(id, "pinned"))
		dead := folded || live.Dead(set, f.id, word, f.changed, now)
		if dead && !opt.All {
			snap.Hidden.Ended++
			snap.Hidden.StrandedItems += q.Count(id)
			continue
		}
		age := now - f.changed
		s := Session{ID: id, Short: shortOf(f.id), Alias: b.Store.Alias(id), Running: !dead, State: word, Age: age, StateChanged: f.changed}
		if folded {
			s.WindowOf = state.ID(windowOf[f.id])
		}
		if c, ok := b.Store.Context(id); ok && !dead { // an ended session shows no window
			s.Context = &Context{UsedPercent: c.UsedPercent, Window: c.Window, Tokens: c.Tokens, At: c.At}
		}
		var quiet int64
		var hasQuiet, idle bool
		if dead {
			s.State, s.StateLabel = "ended", "ended "+live.Age(age)
		} else {
			if word == "working" {
				quiet, hasQuiet = live.Quiet(b.ConfigDir, f.id, now)
			}
			shown := word
			if word == "ended" { // alive in the registry, so a stale ended is not true
				shown, s.State = "running", "running"
			}
			s.StateLabel = live.Label(shown, f.changed, now, quiet, hasQuiet)
			idle = live.IsIdle(word, quiet, hasQuiet)
			s.Background, s.Clients, s.ContinuedFrom = set.Bg(f.id), clients[f.id], state.ID(continuedFrom[f.id])
			if pid, ok := set.PID(f.id); ok {
				s.PID = &pid
			}
			if n := set.Name(f.id); n.String() != "" {
				s.AgentName = &n
			}
			if hasQuiet {
				s.QuietSecs = &quiet
			}
			// Claude has stopped and the turn is the user's until the next prompt, or it waits at a dialog until the user answers; a snooze
			// lasts until the time the session last changed, or the dialog opened
			since := f.changed
			if kind, at, ok := live.Blocked(b.Store, b.ConfigDir, f.id, word, now); ok {
				s.Blocked, since = kind, at
				s.StateLabel = "blocked " + live.Age(now-at)
			}
			// an idle background session that no terminal shows has no one waiting on it: a spare, or a fork nobody opened
			detached := clientsKnown && set.BgIdle(f.id) && len(s.Clients) == 0
			if (word == "waiting" && !detached) || s.Blocked != "" {
				s.NeedsInput = true
				if snoozedAt(b.Store, id) == strconv.FormatInt(since, 10) {
					s.NeedsInput, s.Snoozed = false, true
				}
				fade := int64(b.Conf.AttnFade())
				s.AttnFaded = s.NeedsInput && fade > 0 && now-since > fade
			}
			s.Highlight = hlsec > 0 && age <= int64(hlsec)
		}
		last[id] = f.changed
		if hasQuiet && now-quiet > f.changed { // a long turn fires no hook, but its transcript is alive
			last[id] = now - quiet
		}
		s.Idle = idle && s.Blocked == "" // a blocked session says blocked, whatever its transcript does
		if !labelOK(s.StateLabel) {
			s.StateLabel = "-"
		}
		s.Pinned = state.IsRegular(b.Store.Path(id, "pinned"))

		notes := readText(b.Store.Path(id, "notes"))
		s.Objective, s.Progress, s.Now = field(notes, "Objective"), field(notes, "Progress"), field(notes, "Now")
		cwd := firstLine(readText(b.Store.Path(id, "cwd")))
		s.Dir, s.Cwd = dirOf(cwd), textsafe.Clean(cwd, 300)
		s.Queue = readQueue(b.Store.Path(id, "queue"), opt.Cap)
		snap.Sessions = append(snap.Sessions, s)
	}
	b.parents(snap.Sessions, set)
	// newest first by what each did last, the state change or a live transcript; a tie keeps the order of the state changes
	sort.SliceStable(snap.Sessions, func(i, j int) bool { return last[snap.Sessions[i].ID] > last[snap.Sessions[j].ID] })
	return snap
}

// parents fills in the parent of each Branch. A parent that went on under a new id, by a resume or an adopt after a /clear, is named by the
// newest id of it that is listed.
func (b Builder) parents(list []Session, set live.Set) {
	listed := map[state.ID]bool{}
	for _, s := range list {
		listed[s.ID] = true
	}
	for i := range list {
		p := b.Store.Parent(list[i].ID)
		for id, hop := p, 0; p != "" && hop < 8; hop++ { // as far as the links go: the newest listed id is the parent as it is now
			next, ok := live.Next(b.ConfigDir, b.Store, set.Has, string(id))
			if !ok {
				break
			}
			if state.ID(next) == list[i].ID { // the chain passes through the Branch itself: it goes on with its parent's conversation
				p = ""
				break
			}
			if id = state.ID(next); listed[id] {
				p = id
			}
		}
		if p == list[i].ID { // an adopt can make a Branch the successor of its own parent
			p = ""
		}
		list[i].Parent = p
	}
}

// clients finds the terminals that show the live background sessions. known is false when that could not be found out, and then no
// background session is treated as unshown.
func (b Builder) clients(ctx context.Context, set live.Set) (found map[string][]int, known bool) {
	if !set.AnyBg() {
		return nil, true
	}
	out, err := b.Reg.Run.Run(ctx, runner.Cmd{Name: "ps", Args: []string{"-A", "-o", "pid=,ppid=,command="}, Env: append(os.Environ(), "LC_ALL=C")})
	if err != nil {
		return nil, false
	}
	return live.Clients(live.ParseProcs(string(out)), set, func(id string) (string, bool) { return live.Next(b.ConfigDir, b.Store, set.Has, id) }), true
}

// sessions lists the sessions changed in the last day, and any session the registry shows alive however long it has been quiet (a
// weekend away leaves a waiting session waiting), newest first (by when the state last changed, else when the notes did).
func (b Builder) sessions(now int64, set live.Set) []found {
	var out []found
	for _, id := range b.Store.Sessions() {
		changed, ok := live.Changed(b.Store, string(id))
		if !ok || (now-changed >= Window && !set.Has(string(id))) {
			continue
		}
		out = append(out, found{string(id), changed})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].changed != out[j].changed {
			return out[i].changed > out[j].changed
		}
		return out[i].id > out[j].id
	})
	return out
}

func shortOf(id string) string {
	if len(id) > 4 {
		return id[:4]
	}
	return id
}

// labelOK says a state label is built from known words: letters or ?, then maybe a space and an age.
func labelOK(s string) bool {
	word, rest, hasRest := strings.Cut(s, " ")
	if word == "" {
		return false
	}
	for _, r := range word {
		if !(r >= 'a' && r <= 'z' || r == '?') {
			return false
		}
	}
	if !hasRest {
		return true
	}
	digits := strings.TrimRight(rest, "mhd")
	if len(rest)-len(digits) > 1 || digits == "" {
		return false
	}
	for _, r := range digits {
		if !(r >= '0' && r <= '9' || r == '<') {
			return false
		}
	}
	return true
}

// snoozedAt is the state-change time a `sitrep snooze` stored, as text.
func snoozedAt(s state.Store, id state.ID) string { return state.FirstLine(s.Path(id, "snooze")) }

// readText reads a file as text; a file that is missing, unreadable or not a regular file reads as empty, so one bad file does not blank
// the listing, and a pipe named like a session file does not hang it.
func readText(path string) string {
	b, _ := state.ReadFile(path, maxRead)
	return string(b)
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}

// dirOf is the last part of a path, or ? when there is none.
func dirOf(cwd string) textsafe.Text {
	clean := textsafe.Clean(cwd, 0).String()
	parts := strings.FieldsFunc(clean, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return textsafe.Clean("?", 0)
	}
	return textsafe.Clean(parts[len(parts)-1], 0)
}

// field is the value of the first "Key:" line, cleaned and cut to 200 characters, the last of them an ellipsis when it was cut.
func field(notes, key string) textsafe.Text {
	for _, l := range strings.Split(notes, "\n") {
		if !strings.HasPrefix(l, key+":") {
			continue
		}
		v := l[strings.Index(l, ":")+1:]
		return textsafe.CleanMarked(strings.TrimLeft(v, " "), 200)
	}
	return textsafe.Clean("", 0)
}

func readQueue(path string, cap int) Queue {
	items := []textsafe.Text{}
	for _, l := range strings.Split(readText(path), "\n") {
		t := textsafe.Clean(l, queue.MaxItem)
		if strings.TrimSpace(t.String()) != "" {
			items = append(items, t)
		}
	}
	q := Queue{Count: len(items), Items: items}
	if cap >= 0 && len(items) > cap {
		q.Items = items[:cap]
	}
	return q
}

// Encode writes the document as indented JSON, the way `sitrep ls --json` prints it.
func Encode(w io.Writer, s Snapshot) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(s)
}
