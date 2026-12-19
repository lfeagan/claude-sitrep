package tui

import (
	"charm.land/lipgloss/v2"
	"context"
	"fmt"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// The queue view shows one queue: the inbox, or the queue of the selected session.
const (
	qInbox = iota
	qSession
)

const (
	queueTimeout = 5 * time.Second
	maxPrompt    = 200 // a pinned Objective, as `sitrep pin` keeps it
)

// queueMsg is the answer to a sitrep command that changes a queue.
type queueMsg struct {
	verb string
	text string
	err  error
}

// askState is the question about one change. It holds what it is about as it was when it was
// asked, so `y` moves that item and no other, whatever a refresh has done since.
type askState struct {
	verb   string // "take", "remove", "alias" or "resume"
	qid    string // the queue the item is in: inbox, or a session id; for alias, the session that gets the name; for resume, the session
	n      int    // its position,
	item   string // and its text; for alias, the name
	target string // for take: the session that gets it; for alias, the ended session that has the name
}

// moverState is the list of places to send the selected item to: the inbox and the running sessions, but not where the item is. It holds
// the item's position and its text, which the move command checks, so that a queue that changed meanwhile is never moved at the wrong place.
type moverState struct {
	from  string // the queue the item is in
	n     int    // its position, 1-based,
	item  string // and its text
	dests []moveDest
	sel   int
}

type moveDest struct {
	id    string // inbox, or a session id
	label string // what is drawn
}

// promptState is a line being typed for `a` (add), `P` (pin), `E` (edit) or `n` (name). An edit also holds the item it is for and the text
// that item had, which the command checks, so that a queue that changed meanwhile is never edited at the wrong place.
type promptState struct {
	verb  string
	qid   string
	text  string
	n     int        // the item, 1-based
	old   string     // its text when the edit began
	field *lineField // the text being typed, with its cursor; text follows it
	// fresh is true while the text is the one the prompt opened with (the current name), which the first typed character replaces. Any
	// other key, one that moves or deletes, makes it the user's own.
	fresh bool
}

func (m model) session(id string) *Session {
	for i := range m.snap.Sessions {
		if m.snap.Sessions[i].ID == id {
			return &m.snap.Sessions[i]
		}
	}
	return nil
}

// queueInfo is the queue on screen: its items, how many it holds, its id and its session.
func (m model) queueInfo() (items []string, total int, qid string, x *Session) {
	if m.qKind == qInbox {
		return m.snap.Inbox.Items, m.snap.Inbox.Count, "inbox", nil
	}
	if x = m.session(m.qTo); x == nil {
		return nil, 0, m.qTo, nil
	}
	return x.Queue.Items, x.Queue.Count, x.ID, x
}

func (m model) queueIndex() int {
	items, _, _, _ := m.queueInfo()
	return min(max(m.qSel, 0), max(len(items)-1, 0))
}

// selectQueue selects item i and remembers its text, so the selection can follow it.
func (m *model) selectQueue(i int) {
	items, _, _, _ := m.queueInfo()
	m.qSel, m.qText = min(max(i, 0), max(len(items)-1, 0)), ""
	if len(items) > 0 {
		m.qText = items[m.qSel]
	}
}

// queueRefresh follows the selected item after a refresh: to the same position if it is still
// there, else to the nearest item with the same text. It drops a question that no longer fits.
func (m *model) queueRefresh() {
	items, _, _, _ := m.queueInfo()
	if m.qText != "" && !(m.qSel < len(items) && items[m.qSel] == m.qText) {
		best := -1
		for i, it := range items {
			if it == m.qText && (best < 0 || abs(i-m.qSel) < abs(best-m.qSel)) {
				best = i
			}
		}
		if best >= 0 {
			m.qSel = best
		}
	}
	m.selectQueue(m.qSel)
	if mv := m.mover; mv != nil {
		if qi, ok := m.itemsOf(mv.from); !ok || mv.n < 1 || mv.n > len(qi) || qi[mv.n-1] != mv.item {
			m.mover = nil
			m.sayErr(refusal("move", whyText("queue_changed")))
		}
	}
	if m.ask == nil {
		return
	}
	a := *m.ask
	if a.verb == "resume" { // not about an item: the session is still there, and has still ended
		if x := m.session(a.qid); x == nil || x.Running {
			m.ask = nil
			m.sayErr(refusal("resume", whyText("sessions_changed")))
		}
		return
	}
	if a.verb == "alias" { // not about an item: the session is still there, and the other one has still ended and still has the name
		if x, h := m.session(a.qid), m.session(a.target); x == nil || h == nil || h.Running || h.Alias != a.item {
			m.ask = nil
			m.sayErr(refusal("alias", whyText("sessions_changed")))
		}
		return
	}
	qi, ok := m.itemsOf(a.qid)
	switch {
	case !ok || (a.target != "" && !m.running(a.target)):
		m.ask = nil
		m.sayErr(refusal(a.verb, whyText("gone")))
	case a.n < 1 || a.n > len(qi) || qi[a.n-1] != a.item:
		m.ask = nil
		m.sayErr(refusal(a.verb, whyText("queue_changed")))
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// itemsOf is the items of a queue by id, and whether the queue is still there. An ended session's is: its items can still be taken out.
func (m model) itemsOf(qid string) ([]string, bool) {
	if qid == "inbox" {
		return m.snap.Inbox.Items, true
	}
	x := m.session(qid)
	if x == nil {
		return nil, false
	}
	return x.Queue.Items, true
}

func (m model) running(id string) bool {
	x := m.session(id)
	return x != nil && x.Running
}

// queueOpen shows a queue. Looking is always allowed; only the edit keys change anything.
func (m model) queueOpen(kind int) (tea.Model, tea.Cmd) {
	if kind == qSession && m.selected() == nil {
		m.sayErr(refusal("queue", whyText("no_session_selected")))
		return m, nil
	}
	m.queue, m.qKind, m.qTo, m.ask, m.prompt = true, kind, m.selID, nil, nil
	m.selectQueue(0)
	return m, nil
}

// editCheck says why a change to queue qid, and to session target, cannot be made, or "".
func (m model) editCheck(qid, target string) string {
	switch {
	case m.acting:
		return whyText("busy")
	case m.settling:
		return whyText("refreshing")
	case m.readOnly:
		return whyText("readonly")
	}
	for _, id := range []string{qid, target} {
		switch x := m.session(id); {
		case id == "inbox" || id == "":
		case x == nil:
			return whyText("gone")
		case !x.Running:
			return whyText("ended", "name", x.Label())
		case !state.ValidID(x.ID):
			return whyText("unusual_id")
		}
	}
	return ""
}

// outCheck is editCheck for taking an item out of a queue (m and dd): a session that has ended reads its queue no more, but what it held
// can still go to the inbox or a running session, one item at a time, which p does for all of them at once.
func (m model) outCheck(from, to string) string {
	if x := m.session(from); x != nil && !x.Running && state.ValidID(x.ID) {
		from = ""
	}
	return m.editCheck(from, to)
}

// queueKey handles keys while a queue is open. While a question is open only y, n and
// cancelling do anything, so a held key cannot start a second change.
func (m model) queueKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.ask != nil {
		return m.askKey(key)
	}
	if m.mover != nil {
		return m.moverKey(msg)
	}
	last, i := max(len(m.queueItems())-1, 0), m.queueIndex()
	switch key {
	case "ctrl+c", "x":
		return m, tea.Quit
	case "esc", "backspace": // esc goes back; x exits
		m.queue, m.msg = false, "" // what the queue said is not news on the tabs
	case "i": // the key of the queue on screen closes it, and the other one switches to its queue
		if m.qKind == qInbox {
			m.queue, m.msg = false, ""
		} else {
			return m.queueOpen(qInbox)
		}
	case "q":
		if m.qKind == qSession {
			m.queue, m.msg = false, ""
		} else {
			return m.queueOpen(qSession)
		}
	case "up", "k":
		m.selectQueue(i - 1)
	case "down", "j":
		m.selectQueue(i + 1)
	case "home":
		m.selectQueue(0)
	case "end", "G":
		m.selectQueue(last)
	case "pgdown", "ctrl+d":
		m.selectQueue(i + max(m.height-3, 1))
	case "pgup", "ctrl+u":
		m.selectQueue(i - max(m.height-3, 1))
	case "?":
		m.help = true
	case "enter":
		return m.editOpen()
	case "t":
		if m.qKind == qInbox {
			return m.takeStart()
		}
		m.say(sayText("t_inbox"))
	case "a", "o": // o is vi's open a line; a stays, so what was learned still works
		return m.promptOpen("add")
	case "E":
		return m.editOpen()
	case "m":
		return m.moveOpen()
	case "P":
		if m.qKind == qSession {
			return m.promptOpen("pin")
		}
		m.say(sayText("no_pin_inbox", "key", "P"))
	case "U":
		if m.qKind == qSession {
			return m.unpinRun()
		}
		m.say(sayText("no_pin_inbox", "key", "U"))
	case "delete": // dd is the way to remove an item; the delete key works too (x is exit, and means that everywhere)
		return m.removeStart()
	case "K", "J", "T":
		return m.moveStart(key)
	default:
		m.unbound(msg)
	}
	return m, nil
}

func (m model) queueItems() []string {
	items, _, _, _ := m.queueInfo()
	return items
}

func (m model) refuse(verb, why string) (tea.Model, tea.Cmd) {
	m.sayErr(refusal(verb, why))
	return m, nil
}

func (m model) takeStart() (tea.Model, tea.Cmd) {
	items := m.queueItems()
	if m.qTo == "" {
		return m.refuse("take", whyText("no_session_to_take"))
	}
	if why := m.editCheck("inbox", m.qTo); why != "" {
		return m.refuse("take", why)
	}
	if len(items) == 0 {
		return m.refuse("take", whyText("inbox_empty"))
	}
	i := m.queueIndex()
	m.ask = &askState{verb: "take", qid: "inbox", n: i + 1, item: items[i], target: m.qTo}
	return m, nil
}

func (m model) removeStart() (tea.Model, tea.Cmd) {
	items, _, qid, _ := m.queueInfo()
	if why := m.outCheck(qid, ""); why != "" {
		return m.refuse("remove", why)
	}
	if len(items) == 0 {
		return m.refuse("remove", whyText("queue_empty"))
	}
	i := m.queueIndex()
	m.ask = &askState{verb: "remove", qid: qid, n: i + 1, item: items[i]}
	return m, nil
}

// askRun runs the change the question was about.
func (m model) askRun() (tea.Model, tea.Cmd) {
	a := *m.ask
	m.ask = nil
	if a.verb == "resume" {
		return m.resumeRun(a.qid)
	}
	if a.verb == "alias" {
		if why := m.aliasCheck(m.session(a.qid)); why != "" {
			return m.refuse("alias", why)
		}
		return m.queueRun("alias", -1, "alias", a.qid, a.item, "--take")
	}
	check := m.editCheck
	if a.verb == "remove" {
		check = m.outCheck
	}
	if why := check(a.qid, a.target); why != "" {
		return m.refuse(a.verb, why)
	}
	n := fmt.Sprint(a.n)
	if a.verb == "take" {
		return m.queueRun("take", a.n-1, "move", "inbox", a.target, n, "--item", a.item)
	}
	return m.queueRun("remove", a.n-1, "rm", a.qid, n, "--item", a.item)
}

// askKey answers the open question: only y, n and cancelling do anything, so a held key cannot start a second change.
func (m model) askKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		return m, tea.Quit
	case "y":
		return m.askRun()
	case "n", "esc":
		m.ask = nil
	}
	return m, nil
}

// takeDigit is a number on the Cards or Table tab: it asks whether to move that item of the inbox to the end of the selected session's queue.
// What it asks, and runs, is what t does in the inbox, so the same checks and the same guard apply.
func (m model) takeDigit(n int) (tea.Model, tea.Cmd) {
	x := m.selected()
	if x == nil {
		return m.refuse("take", whyText("no_session_selected"))
	}
	if why := m.editCheck("inbox", x.ID); why != "" {
		return m.refuse("take", why)
	}
	items := m.snap.Inbox.Items
	if n < 1 || n > len(items) {
		return m.refuse("take", whyText("no_inbox_item", "n", n))
	}
	m.msg = ""
	m.ask = &askState{verb: "take", qid: "inbox", n: n, item: items[n-1], target: x.ID}
	return m, nil
}

// takeStatus is the question on the status bar of a tab.
func (m model) takeStatus() string {
	if m.ask.verb == "resume" {
		return m.resumeStatus()
	}
	if a := m.ask; a.verb == "alias" {
		who, from := a.qid, a.target
		if x := m.session(a.qid); x != nil {
			who = x.Short
		}
		if h := m.session(a.target); h != nil {
			from = h.Short
		}
		return i18n.T("ask.name", "who", who, "item", a.item, "from", from)
	}
	to := m.ask.target
	if t := m.session(to); t != nil {
		to = t.Label() + " " + t.Dir
	}
	return i18n.T("ask.take", "n", m.ask.n, "to", to, "item", m.ask.item)
}

// moveOpen opens the list of places to send the selected item to. It is for the rare move between queues, so it is a short list to choose
// from and not a key for each place.
func (m model) moveOpen() (tea.Model, tea.Cmd) {
	items, _, qid, _ := m.queueInfo()
	if why := m.outCheck(qid, ""); why != "" {
		return m.refuse("move", why)
	}
	if len(items) == 0 {
		return m.refuse("move", whyText("queue_empty"))
	}
	var dests []moveDest
	if qid != "inbox" {
		dests = append(dests, moveDest{id: "inbox", label: "Inbox"})
	}
	for _, x := range m.snap.Sessions {
		if x.Running && x.ID != qid && state.ValidID(x.ID) {
			dests = append(dests, moveDest{id: x.ID, label: x.Label() + "  " + x.Dir})
		}
	}
	if len(dests) == 0 {
		return m.refuse("move", whyText("no_other_queue"))
	}
	i := m.queueIndex()
	m.msg = ""
	m.mover = &moverState{from: qid, n: i + 1, item: items[i], dests: dests}
	return m, nil
}

// moverKey handles keys while the list of places is open: choose with the movement keys, enter sends, esc or q cancels.
func (m model) moverKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	v := *m.mover
	last := len(v.dests) - 1
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "backspace":
		m.mover = nil
		return m, nil
	case "?":
		m.help = true
	case "up", "k":
		v.sel = max(v.sel-1, 0)
	case "down", "j":
		v.sel = min(v.sel+1, last)
	case "home":
		v.sel = 0
	case "end", "G":
		v.sel = last
	case "enter":
		m.mover = nil
		d := v.dests[v.sel]
		if why := m.outCheck(v.from, d.id); why != "" {
			return m.refuse("move", why)
		}
		return m.queueRun("move", v.n-1, "move", v.from, d.id, fmt.Sprint(v.n), "--item", v.item)
	}
	m.mover = &v
	return m, nil
}

// moveStart moves the selected item up, down or to the front. A move that cannot happen says
// so and runs nothing.
func (m model) moveStart(key string) (tea.Model, tea.Cmd) {
	items, total, qid, _ := m.queueInfo()
	if why := m.editCheck(qid, ""); why != "" {
		return m.refuse("move", why)
	}
	i := m.queueIndex()
	switch {
	case len(items) == 0:
		return m.refuse("move", whyText("queue_empty"))
	case key != "J" && i == 0:
		return m.refuse("move", whyText("first"))
	case key == "J" && i == len(items)-1 && total > len(items):
		return m.refuse("move", whyText("past_shown"))
	case key == "J" && i == len(items)-1:
		return m.refuse("move", whyText("last"))
	}
	n, item := fmt.Sprint(i+1), items[i]
	switch key {
	case "K":
		return m.queueRun("move", i-1, "reorder", qid, n, fmt.Sprint(i), "--item", item)
	case "J":
		return m.queueRun("move", i+1, "reorder", qid, n, fmt.Sprint(i+2), "--item", item)
	}
	return m.queueRun("move", 0, "top", qid, n, "--item", item)
}

func (m model) unpinRun() (tea.Model, tea.Cmd) {
	_, _, qid, _ := m.queueInfo()
	if why := m.editCheck(qid, ""); why != "" {
		return m.refuse("unpin", why)
	}
	return m.queueRun("unpin", -1, "unpin", qid)
}

// promptOpen starts typing the text for an add or a pin.
func (m model) promptOpen(verb string) (tea.Model, tea.Cmd) {
	_, _, qid, _ := m.queueInfo()
	if why := m.editCheck(qid, ""); why != "" {
		return m.refuse(verb, why)
	}
	m.msg = "" // an older message would hide the prompt
	m.prompt = &promptState{verb: verb, qid: qid}
	m.prompt.field = m.openField("", m.prompt.limit(), m.prompt.rows())
	return m, nil
}

// editOpen starts editing the text of the selected item, which the line starts with.
func (m model) editOpen() (tea.Model, tea.Cmd) {
	items, _, qid, _ := m.queueInfo()
	if why := m.editCheck(qid, ""); why != "" {
		return m.refuse("edit", why)
	}
	if len(items) == 0 {
		return m.refuse("edit", whyText("queue_empty"))
	}
	i := m.queueIndex()
	if strings.ContainsRune(items[i], utf8.RuneError) || cleanTyped(items[i]) != items[i] { // the field would drop such a character, and saving would change the item
		return m.refuse("edit", whyText("not_editable_here"))
	}
	m.msg = ""
	m.prompt = &promptState{verb: "edit", qid: qid, n: i + 1, old: items[i], text: items[i]}
	m.prompt.field = m.openField(items[i], m.prompt.limit(), m.prompt.rows())
	return m, nil
}

// aliasOpen starts typing a name for the selected session, with the name it has already. It works on an ended session too: the name is
// a file, and nothing about the session needs to be alive.
func (m model) aliasOpen() (tea.Model, tea.Cmd) {
	x := m.selected()
	if x == nil {
		return m.refuse("alias", whyText("no_session_selected"))
	}
	if why := m.aliasCheck(x); why != "" {
		return m.refuse("alias", why)
	}
	m.msg = ""
	m.prompt = &promptState{verb: "alias", qid: x.ID, text: x.Alias, fresh: x.Alias != ""}
	m.prompt.field = m.openField(x.Alias, m.prompt.limit(), m.prompt.rows())
	return m, nil
}

// aliasCheck says why a session cannot be named now, or "".
func (m model) aliasCheck(x *Session) string {
	switch {
	case x == nil:
		return whyText("gone")
	case m.acting:
		return whyText("busy")
	case m.settling:
		return whyText("refreshing")
	case m.readOnly:
		return whyText("readonly")
	case !state.ValidID(x.ID):
		return whyText("unusual_id")
	}
	return ""
}

// aliasStatus is the line shown while a name is typed.
func (m model) aliasStatus() string {
	label := m.prompt.qid
	if x := m.session(m.prompt.qid); x != nil {
		label = x.Label()
		if x.Alias != "" && x.Short != "" {
			label += " (" + x.Short + ")"
		} else if x.Alias == "" {
			label = x.Short
		}
	}
	return m.lineStatus("prompt.name", "label", label)
}

// lineStatus is a line on the status bar: the catalog's label, long when it fits beside the field and short otherwise, then the field. The
// field is sized to what the label leaves.
func (m model) lineStatus(key, name, label string) string {
	f := m.prompt.field
	if f == nil {
		return i18n.T(key+".short", name, label, "text", m.prompt.text)
	}
	use := key
	if m.width > 0 && ansi.StringWidth(i18n.T(key, name, label, "text", ""))+20 > m.width {
		use = key + ".short"
	}
	f.SetWidth(max(m.width-ansi.StringWidth(i18n.T(use, name, label, "text", ""))-2, 8))
	return i18n.T(use, name, label, "text", f.View()) // the catalog says where the field goes
}

// limit is the most characters the line takes: a Branch's topic is shorter than an item.
func (p promptState) limit() int {
	switch p.verb {
	case "branch":
		return state.MaxTopic
	case "edit", "add":
		return queue.MaxItem
	}
	return maxPrompt
}

// rows is the most rows the line's field takes: on the queue screen it grows as its text wraps; on a bar it is one line.
func (p promptState) rows() int {
	if p.verb == "alias" || p.verb == "branch" {
		return 1
	}
	return 6
}

// openField makes the field of a line that opens now, as wide as the room it will have.
func (m model) openField(text string, limit, rows int) *lineField {
	// plain, on every screen: the tabs draw their line plain, and on a reversed bar (the mono theme) a reversed cursor would not show
	return newField(text, limit, m.fieldWidth(rows), rows, lipgloss.NewStyle())
}

// fieldWidth is the room a line's field has: the screen less a margin on the queue screen; on a bar, less its label too.
func (m model) fieldWidth(rows int) int {
	if rows > 1 {
		return max(m.width-2, 10)
	}
	return max(m.width-40, 16)
}

// dropWord is the text without its last word and the spaces before it, as ctrl+w does in a shell.
func dropWord(s string) string {
	s = strings.TrimRight(s, " ")
	if i := strings.LastIndex(s, " "); i >= 0 {
		return s[:i+1]
	}
	return ""
}

// promptKey handles keys while text is being typed. Printable keys are text, even the ones that
// are commands otherwise.
func (m model) promptKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := *m.prompt
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.prompt = nil
		return m, nil
	case "enter":
		return m.promptSubmit()
	}
	if p.field == nil {
		p.field = m.openField(p.text, p.limit(), p.rows())
	}
	if p.fresh && typesText(msg) && cleanTyped(msg.Text) != "" { // the first character typed replaces the name the line opened with; a key that moves or deletes keeps it
		p.field.Clear()
	}
	p.field.Key(msg)
	p.text, p.fresh = p.field.Value(), false
	m.prompt = &p
	return m, nil
}

// spaceRun is a run of spaces, which a name takes as one hyphen.
var spaceRun = regexp.MustCompile(` +`)

// promptPaste puts pasted text in the line at its cursor, as typed text, replacing a name the line opened with.
func (m model) promptPaste(text string) model {
	p := *m.prompt
	if p.field == nil {
		p.field = m.openField(p.text, p.limit(), p.rows())
	}
	if p.fresh {
		p.field.Clear()
	}
	p.field.Paste(text)
	p.text, p.fresh = p.field.Value(), false
	m.prompt = &p
	return m
}

func (m model) promptSubmit() (tea.Model, tea.Cmd) {
	p := *m.prompt
	m.prompt = nil
	text := strings.TrimSpace(p.text)
	if p.verb == "branch" { // an empty topic starts a Branch without one
		return m.branchRun(p.qid, text)
	}
	if p.verb == "alias" {
		text = spaceRun.ReplaceAllString(text, "-") // a name has no spaces: they are typed as they come, and saved as hyphens
		x := m.session(p.qid)
		if why := m.aliasCheck(x); why != "" {
			return m.refuse("alias", why)
		}
		switch {
		case text != "" && !state.ValidAlias(text): // the same grammar as the command, said here so that the first try is the last
			return m.refuse("alias", whyText("alias_grammar"))
		case text == "" && x.Alias == "":
			return m.refuse("alias", whyText("nothing_to_set"))
		case text == "":
			return m.queueRun("alias", -1, "alias", p.qid, "--off")
		}
		for _, o := range m.snap.Sessions { // a name that another session has: from an ended one it can be taken, once asked
			if o.ID == p.qid || o.Alias != text {
				continue
			}
			if o.Running {
				return m.refuse("alias", whyText("alias_running", "text", text, "label", o.Label()))
			}
			m.ask = &askState{verb: "alias", qid: p.qid, item: text, target: o.ID}
			return m, nil
		}
		return m.queueRun("alias", -1, "alias", p.qid, text)
	}
	switch {
	case text == "":
		return m.refuse(p.verb, whyText("nothing_to", "verb", verbText(p.verb)))
	case p.verb == "edit" && text == p.old:
		return m.refuse("edit", whyText("unchanged"))
	}
	if why := m.editCheck(p.qid, ""); why != "" {
		return m.refuse(p.verb, why)
	}
	if p.verb == "edit" {
		return m.queueRun("edit", p.n-1, "edit", p.qid, fmt.Sprint(p.n), text, "--item", p.old)
	}
	return m.queueRun(p.verb, -1, p.verb, p.qid, text)
}

// queueRun runs one fixed sitrep command. Its answer is a queueMsg. pend is the item to select
// when it worked, or -1.
func (m model) queueRun(verb string, pend int, args ...string) (tea.Model, tea.Cmd) {
	m.acting, m.pendSel = true, pend
	run, bin := m.run, m.bin
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), queueTimeout)
		defer cancel()
		out, err := run(ctx, bin, args...)
		return queueMsg{verb: verb, text: out, err: err}
	}
}

// queueResult takes the answer. Whatever happened, the next snapshot must start after it, so an
// older one that is still on its way is dropped.
func (m model) queueResult(msg queueMsg) (tea.Model, tea.Cmd) {
	m.acting, m.settling = false, true
	if msg.err != nil {
		m.sayErr(refusal(msg.verb, clean(msg.err.Error())))
	} else {
		if lines := pruneLines(msg.text); len(lines) > 0 {
			if msg.verb == "remove" { // the command prints the item it removed, which alone reads as an edit
				m.say(sayText("removed", "item", lines[len(lines)-1]))
			} else {
				m.say(lines[len(lines)-1])
			}
		}
		if m.pendSel >= 0 {
			m.qSel, m.qText = m.pendSel, ""
		}
	}
	if m.fetching {
		m.refetch = true
		return m, nil
	}
	m.fetching, m.started = true, m.started+1
	return m, m.fetchCmd()
}

// queueView is what the queue screen draws.
type queueView struct {
	Name     string
	Items    []string
	Total    int
	Sel      int
	Inbox    bool
	Target   string // where `t` takes an item
	Ask      string // the question, when one is open
	Prompt   string // the label of the line being typed, when one is open
	Full     int    // the most characters that line holds, when what was typed or pasted last did not fit; else 0
	Field    string // the line's rows, drawn by the field, with its cursor
	Status   string
	ReadOnly bool
	Hints    []string // the keys of the screen, when the list is not the queue's own
}

func (m model) queueView() queueView {
	items, total, _, x := m.queueInfo()
	v := queueView{Items: items, Total: total, Sel: m.queueIndex(), Inbox: m.qKind == qInbox, Status: m.statusText(), ReadOnly: m.readOnly}
	switch {
	case v.Inbox:
		v.Name = i18n.T("queue.inbox")
		if t := m.session(m.qTo); t != nil {
			v.Target = t.Label() + " " + t.Dir
		}
	case x != nil:
		v.Name = i18n.T("queue.title", "label", x.Label(), "dir", x.Dir)
	default:
		v.Name = i18n.T("queue.gone")
	}
	if m.ask != nil {
		v.Ask = i18n.T("ask.remove", "n", m.ask.n)
		if m.ask.verb == "take" {
			to := m.ask.target
			if t := m.session(to); t != nil {
				to = t.Label() + " " + t.Dir
			}
			v.Ask = i18n.T("ask.move", "n", m.ask.n, "to", to)
		}
	}
	if m.prompt != nil && m.prompt.field != nil {
		v.Prompt, v.Field, v.Full = m.prompt.verb, m.prompt.field.View(), m.prompt.field.Full()
	}
	if mv := m.mover; mv != nil { // the places to choose from take the place of the items
		v.Name, v.Items, v.Total, v.Sel, v.Inbox = i18n.T("queue.send", "n", mv.n), nil, len(mv.dests), mv.sel, false
		for _, d := range mv.dests {
			v.Items = append(v.Items, d.label)
		}
		v.Hints = []string{i18n.T("qhint.sendhere"), i18n.T("qhint.choose"), i18n.T("qhint.cancel"), i18n.T("hint.help")}
	}
	return v
}

// queueScreen draws the title, the items from the one that keeps the selection in view, and a
// bar: the line being typed, else the question, else the last message, else the keys.
func queueScreen(v queueView, width, height int, th Theme) string {
	width = max(width, 1)
	body := detailBody(height)
	var fieldLines []string // the line being typed: its label, and the field's rows, above the bar
	if v.Prompt != "" {
		fieldLines = append(fieldLines, th.Label.Render(ansi.Truncate(" "+verbText(v.Prompt)+":", width, "…")))
		for _, l := range strings.Split(v.Field, "\n") {
			fieldLines = append(fieldLines, ansi.Truncate(" "+l, width, ""))
		}
		body = max(body-len(fieldLines), 0)
	}
	const gutterW = 2
	digits := len(fmt.Sprint(len(v.Items)))
	var lines []string
	start, end := 0, 0
	for i, it := range v.Items {
		num := fmt.Sprintf("%*d. ", digits, i+1)
		avail := max(width-gutterW-ansi.StringWidth(num), 10)
		if i == v.Sel {
			start = len(lines)
		}
		wrapped := wrapText(it, avail, 6) // a long item, such as a report passed from another session, shows its start; the detail view shows it whole
		for j, l := range wrapped {
			mark, label := "  ", strings.Repeat(" ", ansi.StringWidth(num))
			if j == 0 {
				label = th.Head.Render(strings.TrimRight(num, " ")) + " "
				if i == v.Sel {
					mark = "▸ "
				}
			}
			lines = append(lines, mark+label+l)
		}
		if i == v.Sel {
			end = len(lines)
		}
		if len(wrapped) > 1 && i < len(v.Items)-1 { // an item that took several lines is set apart, so that the next number is not mistaken for text
			lines = append(lines, "")
		}
	}
	if len(v.Items) == 0 {
		lines = []string{"  the " + strings.ToLower(strings.Fields(v.Name)[0]) + " is empty"}
	}
	top := min(max(end-body, 0), start)
	view := append([]string{}, lines[top:min(top+body, len(lines))]...)
	for i, l := range view {
		view[i] = ansi.Truncate(l, width, "…")
	}
	for height > 0 && len(view) < body {
		view = append(view, "")
	}
	// the most useful keys first: a narrow screen drops from the end, and never the help
	var hints []string
	switch {
	case v.Hints != nil:
		hints = v.Hints
	case v.ReadOnly:
		hints = []string{i18n.T("qhint.back"), i18n.T("qhint.move"), i18n.T("qhint.readonly"), i18n.T("hint.help")}
	case v.Inbox && v.Target != "":
		hints = []string{i18n.T("qhint.back"), i18n.T("qhint.take", "target", v.Target), i18n.T("qhint.add"), i18n.T("qhint.edit"), i18n.T("qhint.remove"), i18n.T("qhint.send"), i18n.T("qhint.reorder"), i18n.T("qhint.session"), i18n.T("hint.help")}
	case v.Inbox:
		hints = []string{i18n.T("qhint.back"), i18n.T("qhint.add"), i18n.T("qhint.edit"), i18n.T("qhint.remove"), i18n.T("qhint.send"), i18n.T("qhint.reorder"), i18n.T("qhint.notarget"), i18n.T("hint.help")}
	default:
		hints = []string{i18n.T("qhint.back"), i18n.T("qhint.add"), i18n.T("qhint.edit"), i18n.T("qhint.remove"), i18n.T("qhint.send"), i18n.T("qhint.reorder"), i18n.T("qhint.pin"), i18n.T("qhint.unpin"), i18n.T("qhint.inbox"), i18n.T("hint.help")}
	}
	hint := fitHints(hints, width)
	switch {
	case v.Prompt != "":
		hints := []string{i18n.T("lhint.cancel"), i18n.T("lhint.move"), i18n.T("lhint.delete"), i18n.T("lhint.save")}
		if v.Full > 0 { // said first, as the text the user typed or pasted was not all kept
			hints = append([]string{i18n.N("lhint.full", v.Full)}, hints...)
		}
		hint = fitHints(hints, width) // the last one stays on a narrow screen
	case v.Ask != "":
		hint = " y/n  " + v.Ask + " "
	case v.Status != "":
		msg := " " + v.Status + " "
		rest := fitHints(hints, width-ansi.StringWidth(msg)-1)
		hint = msg
		if rest != "" {
			hint = msg + strings.Repeat(" ", width-ansi.StringWidth(msg)-ansi.StringWidth(rest)) + rest
		}
	}
	count := queueWord(len(v.Items))
	if v.Total > len(v.Items) {
		count = i18n.T("queue.first", "a", len(v.Items), "b", v.Total)
	}
	title := th.Label.Render(ansi.Truncate(" "+v.Name+" ("+count+")", width, "…"))
	bar := th.Status.Width(width).Render(ansi.Truncate(hint, width, ""))
	view = append(view[:min(len(view), body)], fieldLines...)
	switch height {
	case 1:
		return bar
	case 2:
		return strings.Join(append(view[max(len(view)-1, 0):], bar), "\n")
	}
	if len(view) > height-2 { // a field taller than the room keeps its last rows, where the cursor is most often
		view = view[len(view)-(height-2):]
	}
	return strings.Join(append(append([]string{title}, view...), bar), "\n")
}
