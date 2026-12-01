package tui

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lfeagan/claude-sitrep/internal/conf"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"github.com/lfeagan/claude-sitrep/internal/settings"
	"github.com/lfeagan/claude-sitrep/internal/snapshot"
)

// ColorsFile is the file the colour tool reads and writes, which is sitrep.conf.
type ColorsFile interface {
	Path() string                     // the file a write goes to, with a link followed
	Values() (theme, colors string)   // what the file holds, whatever the environment says
	Read() (string, error)            // the whole file
	Write(out, original string) error // replace it, when it still holds original
	Backup(body string) (string, error)
}

// ColorsOptions are the colour tool's inputs.
type ColorsOptions struct {
	Sessions snapshot.Snapshot // what the preview shows
	File     ColorsFile
	ReadOnly bool
	Dark     *bool    // the kind of terminal to preview, until the terminal says which it is
	Notes    []string // what to say at the start: an environment setting that beats the file, NO_COLOR
}

const minColorsHeight = 18

// colorRows are the rows of the list: the theme, then each colour.
var colorRows = append([]string{"theme"}, colorNames...)

type colorEdit struct {
	name string
	text string
	lch  oklch  // where the steps have taken the colour, which may be more than the screen can show
	from string // the text lch was made for: when the text is not this, it was typed, and lch is made again
	// fresh is true while the text is the one the field opened with, which a typed # or digit replaces; h, j, k and l are steps, so
	// without this a typed colour would need ctrl+u first.
	fresh bool
}

// colorGallery is the list of themes, each drawn in its own colours.
type colorGallery struct{ sel int }

type colorAsk struct {
	kind     string // "write" or "quit"
	body     string // what the file held when the question was made
	out      string // what it would hold
	old, new []string
	dropped  int
}

type colorsModel struct {
	opts          ColorsOptions
	snap          Snapshot
	theme         string
	set           map[string][2]string // the colours the user has set: light, dark
	dark          bool
	sel           int
	edit          *colorEdit
	tab           int           // the tab the preview draws: the Table, the Cards or the Wall
	gallery       *colorGallery // the list of themes with a sample of each, while it is open
	ask           *colorAsk
	msg           string
	width, height int
	backedUp      string // the bytes last saved as a backup
	lastBackup    string
	savedTheme    string
	savedColors   string
	saved         map[string][2]string // the colours the file holds, as of the last write
	embedded      bool                 // opened from the dashboard: q returns to it instead of quitting
	done          bool
	exit          bool // the question of an unwritten change is about leaving the whole program (x), not only the tool (esc)
}

func newColorsModel(opts ColorsOptions) colorsModel {
	return newColorsModelOn(opts, FromSnapshot(opts.Sessions))
}

// newColorsModelOn is the tool over the sessions snap: made-up ones, or the dashboard's own when it opens the tool.
func newColorsModelOn(opts ColorsOptions, snap Snapshot) colorsModel {
	theme, colors := opts.File.Values()
	m := colorsModel{opts: opts, snap: snap, tab: tabTable, dark: true, width: 100, height: 30, set: parseColors(colors)}
	m.theme = strings.ToLower(theme)
	if _, ok := presets[m.theme]; !ok && m.theme != "mono" {
		m.theme = "default"
	}
	if opts.Dark != nil {
		m.dark = *opts.Dark
	}
	m.savedTheme, m.savedColors, m.saved = m.theme, m.colorsString(), cloneSet(m.set)
	m.msg = strings.Join(opts.Notes, "  ")
	return m
}

// value is the colour a row has: the one the user set, or the theme's own.
func (m colorsModel) value(name string) [2]string {
	if v, ok := m.set[name]; ok {
		return v
	}
	return themeValue(m.theme, name)
}

func themeValue(theme, name string) [2]string {
	p, ok := presets[theme]
	if !ok {
		p = presets["default"]
	}
	switch name {
	case "accent":
		return p.accent
	case "dim":
		return p.dim
	case "hot":
		return p.hot
	case "attn":
		return p.attn
	case "error":
		return p.errc
	}
	return p.snooze
}

func (m colorsModel) side() int {
	if m.dark {
		return 1
	}
	return 0
}

// colorsString is SITREP_COLORS as the file would hold it: the colours that are set, one value when both kinds of terminal share it.
func (m colorsModel) colorsString() string { return colorsOf(m.set) }

func colorsOf(set map[string][2]string) string {
	var parts []string
	for _, n := range colorNames {
		if v, ok := set[n]; ok {
			if v[0] == v[1] {
				parts = append(parts, n+"="+v[0])
			} else {
				parts = append(parts, n+"="+v[0]+"/"+v[1])
			}
		}
	}
	return strings.Join(parts, ",")
}

func (m colorsModel) dirty() bool {
	return m.theme != m.savedTheme || m.colorsString() != m.savedColors
}

// changes are the two settings as they should stand in the file.
func (m colorsModel) changes() []conf.Change {
	var out []conf.Change
	if m.theme != m.savedTheme { // a setting the user did not change is left as the file has it
		var theme *string
		if m.theme != "default" {
			theme = &m.theme
		}
		out = append(out, conf.Change{Name: "SITREP_THEME", Value: theme})
	}
	if s := m.colorsString(); s != m.savedColors {
		var colors *string
		if s != "" {
			colors = &s
		}
		out = append(out, conf.Change{Name: "SITREP_COLORS", Value: colors})
	}
	return out
}

// previewTheme is the theme as it would be, with the colour being edited at the value in the field.
func (m colorsModel) previewTheme() Theme {
	set := m.set
	if m.edit != nil {
		if c := normColor(m.edit.text); c != "" {
			v := m.value(m.edit.name)
			v[m.side()] = c
			set = cloneSet(m.set)
			set[m.edit.name] = v
		}
	}
	return themeFor(m.dark, Settings{Theme: m.theme, Colors: colorsOf(set)})
}

func (m colorsModel) Init() tea.Cmd { return tea.RequestBackgroundColor }

func (m colorsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(msg.Width, 1), max(msg.Height, 1)
	case tea.BackgroundColorMsg:
		if m.opts.Dark == nil {
			m.dark = msg.IsDark()
		}
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m colorsModel) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	if k == "x" && m.ask == nil && m.edit == nil { // x exits the program, as on every screen that has keys; in a field it is text
		if m.dirty() {
			m.ask, m.exit = &colorAsk{kind: "quit"}, true
			return m, nil
		}
		return m, tea.Quit
	}
	switch {
	case m.ask != nil:
		return m.askKey(k)
	case m.gallery != nil:
		return m.galleryKey(k)
	case m.edit != nil:
		return m.editKey(msg)
	}
	m.msg = ""
	switch k {
	case "esc":
		if m.dirty() {
			m.ask = &colorAsk{kind: "quit"}
			return m, nil
		}
		return m.leave()
	case "j", "down":
		m.sel = min(m.sel+1, len(colorRows)-1)
	case "k", "up":
		m.sel = max(m.sel-1, 0)
	case "g", "home":
		m.sel = 0
	case "G", "end":
		m.sel = len(colorRows) - 1
	case "t":
		m.dark = !m.dark
	case "tab":
		m.tab = (m.tab + 1) % tabCount
	case "h", "left":
		if m.sel == 0 {
			m.cycleTheme(-1)
		}
	case "l", "right":
		if m.sel == 0 {
			m.cycleTheme(1)
		}
	case "enter":
		return m.open()
	case "r":
		if m.sel == 0 {
			m.theme = "default"
		} else if _, ok := m.set[colorRows[m.sel]]; ok {
			m.set = cloneSet(m.set)
			delete(m.set, colorRows[m.sel])
		}
	case "w":
		m.beginWrite()
	}
	return m, nil
}

func cloneSet(s map[string][2]string) map[string][2]string {
	out := make(map[string][2]string, len(s)+1)
	for k, v := range s {
		out[k] = v
	}
	return out
}

func (m *colorsModel) cycleTheme(d int) {
	i := 0
	for j, n := range ThemeNames {
		if n == m.theme {
			i = j
		}
	}
	m.theme = ThemeNames[(i+d+len(ThemeNames))%len(ThemeNames)]
}

// open starts editing the selected colour, or opens the list of themes.
func (m colorsModel) open() (tea.Model, tea.Cmd) {
	if m.sel == 0 {
		g := colorGallery{}
		for i, n := range ThemeNames {
			if n == m.theme {
				g.sel = i
			}
		}
		m.gallery = &g
		return m, nil
	}
	if m.theme == "mono" {
		m.msg = i18n.T("colors.msg.mono")
		return m, nil
	}
	name := colorRows[m.sel]
	m.edit = &colorEdit{name: name, text: m.value(name)[m.side()], fresh: true}
	return m, nil
}

func (m colorsModel) galleryKey(k string) (tea.Model, tea.Cmd) {
	g := *m.gallery
	last := len(ThemeNames) - 1
	switch k {
	case "j", "down":
		g.sel = min(g.sel+1, last)
	case "k", "up":
		g.sel = max(g.sel-1, 0)
	case "g", "home":
		g.sel = 0
	case "G", "end":
		g.sel = last
	case "t":
		m.dark = !m.dark
	case "enter":
		m.theme, m.gallery = ThemeNames[g.sel], nil
		return m, nil
	case "esc":
		m.gallery = nil
		return m, nil
	}
	m.gallery = &g
	return m, nil
}

func (m colorsModel) editKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	e := *m.edit
	m.msg = ""
	if e.fresh && (msg.Text == "#" || len(msg.Text) == 1 && msg.Text[0] >= '0' && msg.Text[0] <= '9') {
		e.text = ""
	}
	e.fresh = false
	switch k := msg.String(); k {
	case "esc":
		m.edit = nil
		return m, nil
	case "enter":
		c := normColor(e.text)
		if c == "" {
			m.msg = i18n.T("colors.msg.notcolour")
			return m, nil
		}
		v := m.value(e.name)
		v[m.side()] = c
		m.set = cloneSet(m.set)
		m.set[e.name] = v
		m.edit = nil
		return m, nil
	case "up", "down":
		if n, ok := colorNumber(e.text); ok { // a terminal colour number: walk the 256
			d := 1
			if k == "up" {
				d = -1
			}
			e.text = fmt.Sprint(min(max(n+d, 0), 255))
		} else {
			e.step(0, map[string]int{"up": 1, "down": -1}[k], 0)
		}
	case "h", "l", "left", "right", "j", "k", "H", "L":
		hue, light, chroma := 0, 0, 0
		switch k {
		case "h", "left":
			hue = -1
		case "l", "right":
			hue = 1
		case "j":
			light = -1
		case "k":
			light = 1
		case "H":
			chroma = -1
		case "L":
			chroma = 1
		}
		e.step(hue, light, chroma)
	case "backspace":
		if r := []rune(e.text); len(r) > 0 {
			e.text = string(r[:len(r)-1])
		}
	case "ctrl+u":
		e.text = ""
	case "ctrl+w":
		e.text = dropWord(e.text)
	default:
		if msg.Text != "" && !strings.HasPrefix(k, "ctrl+") && !strings.HasPrefix(k, "alt+") && len([]rune(e.text)) < 7 {
			e.text += strings.Map(func(r rune) rune {
				if r < ' ' || r > '~' {
					return -1
				}
				return r
			}, msg.Text)
		}
	}
	m.edit = &e
	return m, nil
}

// step moves the colour in the field, when the field holds one.
func (e *colorEdit) step(hue, light, chroma int) {
	c := normColor(e.text)
	if c == "" {
		return
	}
	if e.from != e.text {
		e.lch = hexToOKLCH(c)
	}
	e.lch = e.lch.stepped(hue, light, chroma)
	e.text = e.lch.hex()
	e.from = e.text
}

// numbers are the lightness, chroma and hue of the colour in the field, which the keys change, as the screen shows it.
func (e colorEdit) numbers() string {
	c := normColor(e.text)
	if c == "" {
		return ""
	}
	k := hexToOKLCH(c)
	return fmt.Sprintf("  L %.0f  C %.2f  h %.0f", k.l*100, k.c, k.h)
}

func colorNumber(s string) (int, bool) {
	c := normColor(s)
	if c == "" || c[0] == '#' {
		return 0, false
	}
	var n int
	fmt.Sscan(c, &n)
	return n, true
}

// beginWrite makes the question that says what would change in the file.
func (m *colorsModel) beginWrite() {
	switch {
	case m.opts.ReadOnly:
		m.msg = i18n.T("colors.msg.readonly")
		return
	case !m.dirty():
		m.msg = i18n.T("colors.msg.nothing")
		return
	}
	body, err := m.opts.File.Read()
	if err != nil {
		m.msg = i18n.T("colors.msg.cannot_read", "path", m.opts.File.Path(), "err", err.Error())
		return
	}
	m.ask = nil
	out, dropped, err := conf.Edit(body, m.changes())
	if err != nil {
		m.msg = err.Error()
		return
	}
	if out == body {
		m.msg = i18n.T("colors.msg.nothing")
		return
	}
	a := &colorAsk{kind: "write", body: body, out: out, dropped: dropped}
	for _, n := range conf.Editable {
		a.old = append(a.old, orNone(conf.Line(body, n)))
		a.new = append(a.new, orNone(conf.Line(out, n)))
	}
	m.ask = a
}

// safe is text from the file or the system, cleaned and cut before it is drawn: the lines of sitrep.conf are not ours.
func safe(s string) string {
	s = clean(s)
	if r := []rune(s); len(r) > 300 {
		s = string(r[:300]) + "…"
	}
	return s
}

func orNone(s string) string {
	if s == "" {
		return i18n.T("colors.none")
	}
	return s
}

// leave ends the tool: the program quits, or, opened from the dashboard, the dashboard comes back.
func (m colorsModel) leave() (tea.Model, tea.Cmd) {
	if m.embedded {
		m.done = true
		return m, nil
	}
	return m, tea.Quit
}

func (m colorsModel) askKey(k string) (tea.Model, tea.Cmd) {
	a := m.ask
	switch k {
	case "y":
		if a.kind == "quit" {
			if m.exit {
				return m, tea.Quit
			}
			return m.leave()
		}
		return m.write()
	case "n", "esc":
		m.ask, m.exit = nil, false
	}
	return m, nil
}

// write saves the lines: from the file as it is now, with a backup first, and only over the bytes the new text was made from.
func (m colorsModel) write() (tea.Model, tea.Cmd) {
	a := m.ask
	m.ask = nil
	f := m.opts.File
	fresh, err := f.Read()
	if err != nil {
		m.msg = i18n.T("colors.msg.cannot_read", "path", f.Path(), "err", err.Error())
		return m, nil
	}
	if fresh != a.body { // the file was edited while the question was open: ask again about what it holds now
		m.beginWrite()
		if m.ask != nil {
			m.msg = i18n.T("colors.msg.changed_looking")
		}
		return m, nil
	}
	backup := ""
	if fresh != "" && (fresh != m.backedUp || m.lastBackup == "") { // each write saves the bytes it is about to replace, once
		if backup, err = f.Backup(fresh); err != nil {
			m.msg = i18n.T("colors.msg.no_backup", "err", err.Error())
			return m, nil
		}
		m.backedUp, m.lastBackup = fresh, backup
	}
	if fresh != "" {
		backup = m.lastBackup
	}
	saved := i18n.T("colors.saved.empty")
	if backup != "" {
		saved = i18n.T("colors.saved.backup", "name", filepath.Base(backup))
	}
	if err := f.Write(a.out, fresh); err != nil {
		if errors.Is(err, settings.ErrChanged) {
			m.msg = i18n.T("colors.msg.changed_now")
		} else {
			m.msg = i18n.T("colors.msg.not_written", "err", err.Error())
		}
		return m, nil
	}
	got, err := f.Read()
	ours := true
	for _, n := range conf.Editable {
		ours = ours && conf.Line(got, n) == conf.Line(a.out, n)
	}
	switch {
	case err != nil:
		m.msg = i18n.T("colors.msg.written_unread", "saved", saved)
	case conf.OtherLines(got) != conf.OtherLines(fresh) || !ours:
		m.msg = i18n.T("colors.msg.written_bad", "saved", saved)
	default:
		m.msg = i18n.T("colors.msg.written", "saved", saved)
	}
	m.savedTheme, m.savedColors, m.saved = m.theme, m.colorsString(), cloneSet(m.set)
	return m, nil
}

func (m colorsModel) View() tea.View {
	v := tea.NewView(m.body())
	v.AltScreen = true
	return v
}

func (m colorsModel) body() string {
	w, h := max(m.width, 1), m.height
	if h < minColorsHeight {
		return ansi.Truncate(i18n.T("colors.too_short", "rows", minColorsHeight), w, "…")
	}
	kind := i18n.T("colors.kind.light")
	if m.dark {
		kind = i18n.T("colors.kind.dark")
	}
	if m.gallery != nil {
		return m.galleryBody(w, h, kind)
	}
	head := lipgloss.NewStyle().Bold(true).Render(ansi.Truncate(i18n.T("colors.head", "theme", m.theme, "tab", tabName(m.tab), "kind", kind), w, "…"))

	list := m.list(w)
	room := h - 2 - len(list) // the header and the footer
	var middle []string
	if m.ask != nil && m.ask.kind == "write" {
		middle = m.writeQuestion(room, w)
	} else {
		middle = strings.Split(render(m.snap, m.tab, i18n.T("colors.sample_error"), viewOpts{Width: w, Height: room, Error: true, Auto: true, Theme: m.previewTheme()}), "\n")
	}
	for len(middle) < room {
		middle = append(middle, "")
	}
	out := append([]string{head}, middle[:room]...)
	out = append(out, list...)
	out = append(out, m.footer(w))
	return strings.Join(out, "\n")
}

// galleryBody is every theme in its own colours, one to a line: the bar, recent activity, a session that needs you, a snoozed one, dim
// text and an error, as the dashboard draws them.
func (m colorsModel) galleryBody(w, h int, kind string) string {
	out := []string{lipgloss.NewStyle().Bold(true).Render(ansi.Truncate(i18n.T("colors.gallery.head", "kind", kind), w, "…"))}
	room := max(h-2, 1) // the header and the footer; a screen with fewer rows than themes scrolls to keep the selected one in view
	first := min(max(m.gallery.sel-room/2, 0), max(len(ThemeNames)-room, 0))
	for i := first; i < min(first+room, len(ThemeNames)); i++ {
		name := ThemeNames[i]
		cur := "  "
		if i == m.gallery.sel {
			cur = "▶ "
		}
		mark := " "
		if name == m.theme {
			mark = "✓"
		}
		th := themeFor(m.dark, Settings{Theme: name})
		strip := th.Status.Render(i18n.T("colors.gallery.accent")) + " " + th.Hot.Render(i18n.T("colors.gallery.recent")) + " " + th.Attn.Render(i18n.T("colors.gallery.needs")) + " " +
			th.Snooze.Render(i18n.T("colors.gallery.snoozed")) + " " + th.Dim.Render(i18n.T("colors.gallery.dim")) + " " + th.Err.Render(i18n.T("colors.gallery.error"))
		out = append(out, ansi.Truncate(fmt.Sprintf("%s%-14s%s %s", cur, name, mark, strip), w, "…"))
	}
	for len(out) < h-1 {
		out = append(out, "")
	}
	out = append(out[:min(len(out), h-1)], lipgloss.NewStyle().Reverse(true).Width(w).Render(ansi.Truncate(i18n.T("colors.gallery.footer"), w, "")))
	return strings.Join(out, "\n")
}

func (m colorsModel) list(w int) []string {
	mono := m.theme == "mono"
	dim := lipgloss.NewStyle().Faint(true)
	var out []string
	for i, name := range colorRows {
		cur := "  "
		if i == m.sel {
			cur = "▶ "
		}
		val, star, swatch := m.theme, "", ""
		if i == 0 && m.theme != m.savedTheme {
			star = " *"
		}
		if i > 0 {
			c := m.value(name)[m.side()]
			val = c
			star = m.mark(name)
			if !mono {
				swatch = " " + lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render("████") + " " + lipgloss.NewStyle().Background(lipgloss.Color(c)).Render("    ")
			}
		}
		line := fmt.Sprintf("%s%-8s %-9s%s%s", cur, name, val, swatch, star)
		if mono && i > 0 {
			line = dim.Render(fmt.Sprintf("%s%-8s %s", cur, name, i18n.T("colors.mono")))
		}
		out = append(out, ansi.Truncate(line, w, "…"))
	}
	return out
}

// mark says how a colour stands against the file: * for a change not written yet, "set" for a colour the file holds, nothing for the theme's own.
func (m colorsModel) mark(name string) string {
	v, set := m.set[name]
	was, saved := m.saved[name]
	switch {
	case set != saved || v != was:
		return " *"
	case set:
		return " set"
	}
	return ""
}

func (m colorsModel) footer(w int) string {
	bar := lipgloss.NewStyle().Reverse(true).Width(w)
	var text string
	switch {
	case m.ask != nil && m.ask.kind == "quit":
		text = i18n.T("colors.footer.quit")
	case m.ask != nil:
		text = i18n.T("colors.footer.write")
	case m.edit != nil && m.msg != "": // why the field was refused
		text = " " + safe(m.msg)
	case m.edit != nil:
		text = i18n.T("colors.footer.edit", "name", m.edit.name, "kind", map[bool]string{true: i18n.T("colors.kind.dark"), false: i18n.T("colors.kind.light")}[m.dark], "text", m.edit.text, "numbers", m.edit.numbers())
	case m.msg != "": // what just happened, where the eyes are; the next key brings the hints back
		text = " " + safe(m.msg)
	default:
		text = i18n.T("colors.footer.rows")
		if m.sel == 0 {
			text = i18n.T("colors.footer.theme")
		}
	}
	return bar.Render(ansi.Truncate(text, w, ""))
}

// writeQuestion shows the lines that would change in the file. A long line is wrapped after its commas, so that all of it can be read before
// the user says yes; when the screen is too short for everything, the last line says so.
func (m colorsModel) writeQuestion(room, w int) []string {
	a := m.ask
	out := []string{i18n.T("colors.q.title", "path", safe(m.opts.File.Path()))}
	slash := false
	for i := range conf.Editable {
		if a.old[i] != a.new[i] {
			out = append(out, wrapAfterCommas(i18n.T("colors.q.was"), safe(a.old[i]), w)...)
			out = append(out, wrapAfterCommas(i18n.T("colors.q.now"), safe(a.new[i]), w)...)
			slash = slash || strings.Contains(a.new[i], "/")
		}
	}
	if slash {
		out = append(out, i18n.T("colors.q.slash1"), i18n.T("colors.q.slash2"))
	}
	if a.dropped > 0 {
		out = append(out, i18n.T("colors.q.dropped", "n", a.dropped))
	}
	if strings.TrimSpace(a.body) == "" {
		out = append(out, i18n.T("colors.q.empty"))
	} else {
		out = append(out, i18n.T("colors.q.backup"))
	}
	if len(out) > room && room > 0 {
		out = append(out[:room-1], i18n.T("colors.q.taller"))
	}
	for i, l := range out {
		out[i] = ansi.Truncate(l, w, "…")
	}
	return out
}

// wrapAfterCommas puts prefix before text and breaks the result after a comma where it would pass w, indenting the next lines under the text.
func wrapAfterCommas(prefix, text string, w int) []string {
	indent := strings.Repeat(" ", ansi.StringWidth(prefix))
	var out []string
	line := prefix
	for _, part := range strings.SplitAfter(text, ",") {
		if ansi.StringWidth(line)+ansi.StringWidth(part) > w && strings.TrimSpace(line) != "" && line != prefix {
			out = append(out, line)
			line = indent
		}
		line += part
	}
	return append(out, line)
}

// colorsOpen opens the colour tool over the dashboard, on the sessions it shows.
func (m model) colorsOpen() (tea.Model, tea.Cmd) {
	if m.colorsOpts == nil {
		m.say(i18n.T("colors.msg.not_offered"))
		return m, nil
	}
	opts := *m.colorsOpts
	opts.ReadOnly = opts.ReadOnly || m.readOnly
	dark := m.isDark
	opts.Dark = &dark
	c := newColorsModelOn(opts, m.snap)
	c.embedded, c.width, c.height = true, m.width, m.height
	m.colors = &c
	return m, nil
}

// colorsUpdate gives the keys to the colour tool while it is open, and the size and background to both. It reports whether the dashboard
// has nothing more to do with the message. When the tool ends, the dashboard fetches again, so a colour that was written shows at once.
func (m model) colorsUpdate(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		next, cmd := m.colors.Update(msg)
		c := next.(colorsModel)
		if !c.done {
			m.colors = &c
			return m, cmd, true
		}
		m.colors = nil
		if !m.fetching {
			m.fetching, m.started = true, m.started+1
			return m, m.fetchCmd(), true
		}
		return m, nil, true
	case tea.MouseMsg:
		return m, nil, true
	case tea.WindowSizeMsg:
		next, _ := m.colors.Update(msg)
		c := next.(colorsModel)
		m.colors = &c
	}
	return m, nil, false
}
