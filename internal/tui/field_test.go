package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func openTestField(text string, limit int) *lineField {
	return newField(text, limit, 40, 6, lipgloss.NewStyle())
}

func (f *lineField) keys(ks ...string) *lineField {
	for _, k := range ks {
		f.Key(key(k))
	}
	return f
}

func TestTheFieldEditsInTheMiddle(t *testing.T) {
	f := openTestField("fix the test", 200).keys("alt+left", "alt+left", "alt+d", "x")
	if got := f.Value(); got != "fix x test" {
		t.Errorf("a word changed in the middle: %q", got)
	}
	f.keys("ctrl+a", "delete", "F", "ctrl+e", "!")
	if got := f.Value(); got != "Fix x test!" {
		t.Errorf("start, delete, end: %q", got)
	}
	f.keys("alt+left", "ctrl+k")
	if got := f.Value(); got != "Fix x " {
		t.Errorf("ctrl+k deletes to the end: %q", got)
	}
	f.keys("ctrl+w")
	if got := f.Value(); got != "Fix " {
		t.Errorf("ctrl+w deletes the word before: %q", got)
	}
	f.keys("ctrl+u")
	if got := f.Value(); got != "" {
		t.Errorf("ctrl+u deletes to the start: %q", got)
	}
}

func TestTheFieldMovesOverWholeCharacters(t *testing.T) {
	for name, text := range map[string]string{"flag": "a🇫🇷", "family": "a👨‍👩‍👧", "skin tone": "a👍🏽"} {
		if got := openTestField(text, 200).keys("left", "X").Value(); got != "aX"+text[1:] {
			t.Errorf("%s: left goes over the whole character: %q", name, got)
		}
		if got := openTestField(text, 200).keys("backspace").Value(); got != "a" {
			t.Errorf("%s: backspace deletes the whole character: %q", name, got)
		}
	}
}

func TestTheFieldTakesOnlyCleanTextAndItsOwnKeys(t *testing.T) {
	f := openTestField("", 200)
	f.Paste("one\r\ntwo\x1b[31m‮​\tthree")
	if got := f.Value(); got != "one two[31m three" {
		t.Errorf("a paste is one clean line: %q", got)
	}
	f = openTestField("ab", 200).keys("enter", "ctrl+m", "ctrl+j", "ctrl+v", "ctrl+g", "ctrl+t", "alt+u", "ctrl+o")
	if got := f.Value(); got != "ab" {
		t.Errorf("no line break, no clipboard, no selection or case keys, no letter of an unbound ctrl key: %q", got)
	}
	f = openTestField("", 5)
	f.Paste("abcd🇫🇷")
	if got := f.Value(); got != "abcd" {
		t.Errorf("a paste at the limit keeps no half of a flag: %q", got)
	}
	f = openTestField("", 200)
	f.Key(tea.KeyPressMsg{Code: 'x', Text: "x\x1b"})
	if got := f.Value(); got != "x" {
		t.Errorf("typed text is cleaned: %q", got)
	}
}

func TestEditRefusesAnItemTheFieldWouldChange(t *testing.T) {
	m, f := queueModel(t, qInbox)
	m.snap.Inbox.Items[0] = "caf� ok"
	m, _ = press(t, m, "E")
	if m.prompt != nil || !strings.Contains(m.statusText(), "sitrep edit") || len(f.calls) != 0 {
		t.Errorf("an item with U+FFFD: %+v %q", m.prompt, m.statusText())
	}
}

func TestTheFieldFollowsAResize(t *testing.T) {
	f := openTestField(strings.Repeat("word ", 18), 200) // 90 characters, on one row at 100 columns
	f.SetWidth(100)
	if n := strings.Count(f.View(), "\n") + 1; n != 1 {
		t.Fatalf("rows at 100: %d", n)
	}
	f.SetWidth(30)
	if n := strings.Count(f.View(), "\n") + 1; n < 3 {
		t.Errorf("narrower: the field grows, %d rows", n)
	}
	f.SetWidth(200)
	if n := strings.Count(f.View(), "\n") + 1; n != 1 {
		t.Errorf("wider: the field shrinks again, %d rows", n)
	}
}

func TestTypedTextAtTheLimitKeepsWholeCharacters(t *testing.T) {
	f := openTestField("abcd", 5)
	f.Key(tea.KeyPressMsg{Code: 'x', Text: "🇫🇷"}) // an input method's commit of two code points, with room for one
	if got := f.Value(); got != "abcd" {
		t.Errorf("half a flag: %q", got)
	}
}
