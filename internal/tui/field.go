package tui

import (
	"strings"
	"unicode"

	bkey "charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"
)

// lineField is a line of text the dashboard opens (docs/LINE-EDITOR.md): bubbles' textarea, which moves and deletes by whole characters, with
// a cursor and soft wrapping, and enter saving rather than starting a line. Only the keys below reach it, and typed and pasted text is cleaned
// before it does (invariant 1), as the field's own paste key and clipboard would let text past.
type lineField struct {
	ta    textarea.Model
	limit int  // characters, as the commands count them
	cut   bool // the last text typed or pasted did not all fit
}

// fieldKeys are the keys of a line: those a shell has, without the field's selection, clipboard, case and paging keys. A binding with no keys
// is off.
func fieldKeys() textarea.KeyMap {
	b := func(keys ...string) bkey.Binding { return bkey.NewBinding(bkey.WithKeys(keys...)) }
	return textarea.KeyMap{
		CharacterBackward:       b("left", "ctrl+b"),
		CharacterForward:        b("right", "ctrl+f"),
		WordBackward:            b("alt+left", "ctrl+left", "alt+b"),
		WordForward:             b("alt+right", "ctrl+right", "alt+f"),
		LineStart:               b("home", "ctrl+a"),
		LineEnd:                 b("end", "ctrl+e"),
		LinePrevious:            b("up"),
		LineNext:                b("down"),
		DeleteCharacterBackward: b("backspace", "ctrl+h"),
		DeleteCharacterForward:  b("delete", "ctrl+d"),
		DeleteWordBackward:      b("ctrl+w", "alt+backspace"),
		DeleteWordForward:       b("alt+d", "alt+delete"),
		DeleteBeforeCursor:      b("ctrl+u"),
		DeleteAfterCursor:       b("ctrl+k"),
	}
}

// newField opens a field on text, rows high at most (1 on a bar; up to 6 above the queue screen's footer), in the style s (the bar's, or none).
func newField(text string, limit, width, rows int, s lipgloss.Style) *lineField {
	ta := textarea.New()
	ta.Prompt, ta.Placeholder, ta.ShowLineNumbers, ta.EndOfBufferCharacter = "", "", false, ' '
	ta.KeyMap = fieldKeys()
	ta.CharLimit = limit
	ta.MaxHeight = rows
	if rows > 1 {
		ta.DynamicHeight, ta.MinHeight = true, 1
	}
	st := ta.Styles()
	plain := textarea.StyleState{Base: s, Text: s, CursorLine: s, EndOfBuffer: s, Placeholder: s, Prompt: s, LineNumber: s, CursorLineNumber: s, Selection: s}
	st.Focused, st.Blurred = plain, plain
	st.Cursor.Blink = false // no ticks to route, and a screen that a test can compare
	ta.SetStyles(st)
	ta.SetWidth(max(width, 4))
	ta.SetHeight(1)
	ta.SetValue(text)
	ta.Focus()
	ta.CursorEnd()
	return &lineField{ta: ta, limit: limit}
}

// Value is the text.
func (f *lineField) Value() string { return f.ta.Value() }

// SetWidth fits the field to the room it has.
func (f *lineField) SetWidth(w int) {
	h := f.ta.Height()
	f.ta.SetWidth(max(w, 4))
	if !f.ta.DynamicHeight { // a field that grows works out its own rows for the new width
		f.ta.SetHeight(h)
	}
}

// View is the field's rows.
func (f *lineField) View() string { return f.ta.View() }

// Full says how many characters the field holds at most, when the last text typed or pasted into it was cut there; else 0.
func (f *lineField) Full() int {
	if f.cut {
		return f.limit
	}
	return 0
}

// Clear empties the field.
func (f *lineField) Clear() { f.ta.Reset() }

// typesText says whether a key would type text: it has text, and no ctrl or alt, which the field would otherwise type the letter of.
func typesText(msg tea.KeyPressMsg) bool {
	return msg.Text != "" && msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0
}

// Key gives the field a key: an editing key that is bound, or text, cleaned. Anything else does nothing.
func (f *lineField) Key(msg tea.KeyPressMsg) {
	if typesText(msg) {
		clean := cleanTyped(msg.Text)
		msg.Text = cutGraphemes(clean, f.limit-f.ta.Length()) // an input method's text at the limit keeps whole characters
		f.cut = msg.Text != clean
		if msg.Text == "" {
			return
		}
		if msg.String() == "space" {
			msg.Text = " "
		}
	} else if !boundKey(msg) {
		return
	}
	f.ta, _ = f.ta.Update(msg)
}

// Paste puts pasted text in at the cursor, cleaned to one line and cut, between whole characters, to what the limit leaves.
func (f *lineField) Paste(text string) {
	clean := cleanTyped(text)
	text = cutGraphemes(clean, f.limit-f.ta.Length())
	f.cut = text != clean
	if text != "" {
		f.ta, _ = f.ta.Update(tea.PasteMsg{Content: text})
	}
}

// boundKey says whether a key is one of fieldKeys.
func boundKey(msg tea.KeyPressMsg) bool {
	k := fieldKeys()
	return bkey.Matches(msg, k.CharacterBackward, k.CharacterForward, k.WordBackward, k.WordForward, k.LineStart, k.LineEnd, k.LinePrevious,
		k.LineNext, k.DeleteCharacterBackward, k.DeleteCharacterForward, k.DeleteWordBackward, k.DeleteWordForward, k.DeleteBeforeCursor,
		k.DeleteAfterCursor)
}

// cleanTyped makes typed or pasted text one clean line: line breaks and tabs become spaces, and control and format characters go.
func cleanTyped(s string) string {
	var b strings.Builder
	for _, r := range strings.ToValidUTF8(strings.ReplaceAll(s, "\r\n", "\n"), "") { // a Windows line break is one break
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			b.WriteRune(' ')
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == unicode.ReplacementChar:
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// cutGraphemes is at most n characters (runes) of s, cut between whole characters, so that a paste at the limit never keeps half a flag.
func cutGraphemes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out, count := "", 0
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		c := g.Str()
		if count+len([]rune(c)) > n {
			break
		}
		out += c
		count += len([]rune(c))
	}
	return out
}
