package tui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

// wrapLines wraps plain text to width columns. Chinese and Japanese put no spaces between words, so a line of them may also break between
// two characters, where the Unicode line break rules (UAX #14, as uniseg has them) allow it: a closing mark (、。，」) or a small kana does
// not start a line and an opening one (「（) does not end one. Text with none of these characters, or with an escape sequence in it, is
// wrapped by ansi.Wrap, so that it wraps as it always has.
func wrapLines(text string, width int) []string {
	width = max(width, 1)
	if strings.ContainsRune(text, '\x1b') || !hasCJK(text) {
		return strings.Split(ansi.Wrap(text, width, ""), "\n")
	}
	var out []string
	for _, para := range strings.Split(text, "\n") {
		out = append(out, wrapCJK(para, width)...)
	}
	return out
}

// wrapCJK is wrapLines for one paragraph that holds Chinese or Japanese. Other text breaks where ansi.Wrap breaks it, at a space and after
// a hyphen, and a word too long for a line is cut where the line ends.
func wrapCJK(text string, width int) []string {
	type cluster struct {
		s     string
		w     int
		space bool
		brk   bool // the rules allow a break after it
	}
	var cs []cluster
	state := -1
	for rest := text; rest != ""; {
		var c string
		var b int
		c, rest, b, state = uniseg.StepString(rest, state)
		r, _ := utf8.DecodeRuneInString(c)
		cs = append(cs, cluster{c, ansi.StringWidth(c), unicode.IsSpace(r) && r != ' ', b&uniseg.MaskLine == uniseg.LineCanBreak})
	}
	var lines []string
	var line strings.Builder
	lineW := 0 // with the spaces at its end, which go if the line breaks there
	flush := func() {
		lines = append(lines, strings.TrimRightFunc(line.String(), unicode.IsSpace))
		line.Reset()
		lineW = 0
	}
	for i := 0; i < len(cs); {
		// a piece is what may not be broken, and the spaces after it
		j := i
		for j < len(cs) && !cs[j].space {
			j++
			if p := cs[j-1]; j < len(cs) && p.brk && (isCJK(p.s) || isCJK(cs[j].s) || strings.HasSuffix(p.s, "-")) {
				break
			}
		}
		bodyW := 0
		for _, c := range cs[i:j] {
			bodyW += c.w
		}
		if lineW > 0 && bodyW > 0 && lineW+bodyW > width {
			flush()
		}
		for _, c := range cs[i:j] {
			if bodyW > width && lineW > 0 && lineW+c.w > width {
				flush()
			}
			line.WriteString(c.s)
			lineW += c.w
		}
		for ; j < len(cs) && cs[j].space; j++ {
			line.WriteString(cs[j].s)
			lineW += cs[j].w
		}
		i = j
	}
	flush()
	return lines
}

func hasCJK(s string) bool {
	for _, r := range s {
		if cjkRune(r) {
			return true
		}
	}
	return false
}

// isCJK says whether a cluster is Chinese or Japanese: an ideograph, kana, or a mark of their punctuation.
func isCJK(c string) bool {
	r, _ := utf8.DecodeRuneInString(c)
	return cjkRune(r)
}

// cjkRune is a character that a line of Chinese or Japanese may break beside. Korean puts spaces between words, so Hangul is not one.
func cjkRune(r rune) bool {
	switch {
	case r >= 0x3130 && r <= 0x318f: // Hangul compatibility jamo
		return false
	case r >= 0x2e80 && r <= 0x9fff, // radicals, CJK punctuation, kana, Bopomofo, ideographs
		r >= 0xf900 && r <= 0xfaff,   // compatibility ideographs
		r >= 0xfe30 && r <= 0xfe4f,   // compatibility forms
		r >= 0xff00 && r <= 0xffef,   // fullwidth and halfwidth forms
		r >= 0x20000 && r <= 0x3ffff: // ideographs beyond the basic plane
		return true
	}
	return false
}
