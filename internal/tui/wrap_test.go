package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

func TestChineseAndJapaneseBreakBetweenCharacters(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		// a Latin word does not take a row of its own, and a line does not start with a closing mark
		{"Claude 正在修复仪表板中卡片的换行问题，并确保中文句子正确显示。", []string{"Claude 正在修复仪表板中", "卡片的换行问题，并确保中", "文句子正确显示。"}},
		{"修复 sitrep 仪表板中卡片的换行问题", []string{"修复 sitrep 仪表板中卡片", "的换行问题"}},
		{"ダッシュボードのカードで、日本語の文が正しく折り返される", []string{"ダッシュボードのカード", "で、日本語の文が正しく折", "り返される"}},
		// an opening mark does not end a line; a small kana does not start one
		{"一二三四五六七八九十一「引用」", []string{"一二三四五六七八九十一", "「引用」"}},
		{"一二三四五六七八九十一二ょ", []string{"一二三四五六七八九十一", "二ょ"}},
		// Latin text inside still breaks only at a space or after a hyphen, and a word too long is cut
		{"修复 --fg-muted 的颜色", []string{"修复 --fg-muted 的颜色"}},
		{"中 abcdefghijklmnopqrstuvwxyz", []string{"中", "abcdefghijklmnopqrstuvwx", "yz"}},
	}
	for _, c := range cases {
		got := wrapLines(c.text, 24)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.text, got, c.want)
		}
		for _, l := range got {
			if ansi.StringWidth(l) > 24 {
				t.Errorf("%q is wider than 24", l)
			}
		}
	}
}

func TestTextWithNoChineseOrJapaneseWrapsAsBefore(t *testing.T) {
	for _, s := range []string{
		"Cleaned up worktrees and merged branches; only main remains, with --fg-muted fixed",
		"한국어는 단어 사이에 공백을 넣으므로 공백에서만 줄을 바꿉니다 그리고 계속됩니다",
		"Привет, это длинная строка на русском языке для проверки переноса",
		"\x1b[1m日本語\x1b[22m の目的",
	} {
		for _, w := range []int{1, 10, 24, 40} {
			if got, want := wrapLines(s, w), strings.Split(ansi.Wrap(s, w, ""), "\n"); !slices.Equal(got, want) {
				t.Errorf("%q at %d:\n got %q\nwant %q", s, w, got, want)
			}
		}
	}
}

func TestACutCJKFieldKeepsItsText(t *testing.T) {
	got := wrapText("修复仪表板中卡片的换行问题，并确保中文句子正确显示。", 10, 2)
	if want := []string{"修复仪表板", "中卡片的…"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheHelpInChineseAndJapaneseUsesItsRows(t *testing.T) {
	defer i18n.Use("en")
	for _, lang := range []string{"zh-Hans", "ja"} {
		i18n.Use(lang)
		for _, w := range []int{50, 60, 70, 80} {
			for _, l := range helpLinesFor(w, false, plainTheme()) {
				if ansi.StringWidth(l) > w {
					t.Errorf("%s at %d: %q is %d wide", lang, w, l, ansi.StringWidth(l))
				}
				if strings.HasSuffix(l, "…") {
					t.Errorf("%s at %d: a line is cut: %q", lang, w, l)
				}
				if s := strings.TrimLeft(l, " "); s != "" && strings.ContainsAny(s[:len(string([]rune(s)[0]))], "、。，」）") {
					t.Errorf("%s at %d: a line starts with a closing mark: %q", lang, w, l)
				}
				if strings.Contains(l, "help.") {
					t.Errorf("%s: a key shows: %q", lang, l)
				}
			}
		}
	}
}

// A colored key is wider in bytes than on the screen, so the column where the help's text carries on is measured, not counted.
func TestTheHelpCarriesOnUnderItsTextWhenTheKeysAreColored(t *testing.T) {
	th, pl := newTheme(true, ""), plainTheme()
	pl.Stock = th.Stock // the same names for the marks
	plain, colored := helpLinesFor(60, false, pl), helpLinesFor(60, false, th)
	if len(plain) != len(colored) {
		t.Fatalf("%d lines plain, %d colored", len(plain), len(colored))
	}
	for i := range plain {
		if got := ansi.Strip(colored[i]); got != plain[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i, got, plain[i])
		}
	}
}
