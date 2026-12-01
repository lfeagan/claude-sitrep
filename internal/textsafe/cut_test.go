package textsafe

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

func TestCutEndsBetweenClusters(t *testing.T) {
	for _, c := range []struct {
		name, in string
		max      int
		want     string
	}{
		{"an accent stays with its letter", "abcdéfg", 5, "abcd"},
		{"and goes with it when it fits", "abcdéfg", 6, "abcdé"},
		{"a skin tone stays with its hand", "ab\U0001F44D\U0001F3FDcd", 3, "ab"},
		{"a flag is one cluster", "a\U0001F1EF\U0001F1F5b", 2, "a"},
		{"ASCII is cut to the number", "abcdefgh", 5, "abcde"},
		{"CJK is cut to the number", "日本語のテキスト", 4, "日本語の"},
		{"a text that fits is whole", "café", 4, "café"},
		{"no limit", "abcdé", 0, "abcdé"},
	} {
		if got := cut(c.in, c.max); got != c.want {
			t.Errorf("%s: cut(%q, %d) = %q, want %q", c.name, c.in, c.max, got, c.want)
		}
	}
}

// A cluster that is longer than the limit is cut inside, so that the limit holds for any input.
func TestCutKeepsTheLimitForAHugeCluster(t *testing.T) {
	in := "a" + strings.Repeat("́", 10000)
	for _, max := range []int{1, 5, 200} {
		got := cut(in, max)
		if n := utf8.RuneCountInString(got); n != max || !utf8.ValidString(got) {
			t.Errorf("max %d: %d runes, valid %v", max, n, utf8.ValidString(got))
		}
	}
	if got := Clean(in, 200); utf8.RuneCountInString(got.String()) > 200 {
		t.Errorf("Clean: %d runes", utf8.RuneCountInString(got.String()))
	}
}

// The persona's case: an accent that sits at the limit goes with its letter or not at all, in every field a person reads.
func TestCleanAtTheLimitKeepsAnAccentWithItsLetter(t *testing.T) {
	in := strings.Repeat("x", 199) + "é" + "yz"
	if got := Clean(in, 200).String(); got != strings.Repeat("x", 199) {
		t.Errorf("Clean ends %q", got[len(got)-3:])
	}
	if got := Truncate(Clean(in, 0), 200).String(); got != strings.Repeat("x", 199) {
		t.Errorf("Truncate ends %q", got[len(got)-3:])
	}
	if got := Sane(in, 200).String(); got != strings.Repeat("x", 199) {
		t.Errorf("Sane ends %q", got[len(got)-3:])
	}
}

// The mark follows the text that was cut, not the length of what the cut left.
func TestCleanMarkedMarksAClusterCut(t *testing.T) {
	in := strings.Repeat("x", 198) + "é" + "yz"
	got := CleanMarked(in, 200).String()
	if got != strings.Repeat("x", 198)+"…" {
		t.Errorf("ends %q", got[len(got)-6:])
	}
	if n := utf8.RuneCountInString(got); n > 200 || !strings.HasSuffix(got, "…") {
		t.Errorf("%d runes, %q", n, got[len(got)-6:])
	}
	// the cut falls inside the accent: the letter goes with it
	in = strings.Repeat("x", 198) + "é" + "yz"
	if got := CleanMarked(in, 200).String(); strings.Contains(got, "e") {
		t.Errorf("the base letter stayed without its accent: %q", got[len(got)-6:])
	}
	for _, whole := range []string{strings.Repeat("x", 200), strings.Repeat("x", 198) + "é", "short"} {
		if got := CleanMarked(whole, 200).String(); got != whole {
			t.Errorf("a text that fits was changed: %q", got)
		}
	}
	if got := CleanMarked("abcdef", 1).String(); got != "a" {
		t.Errorf("max 1: %q", got)
	}
}

// Nothing a cut returns ends inside a cluster that the text has, except the first cluster when it is too long.
func TestCutNeverSplitsAClusterOfTheText(t *testing.T) {
	in := "ab́c\U0001F468‍\U0001F469dé\U0001F1EF\U0001F1F5\U0001F44D\U0001F3FDz"
	for max := 1; max <= utf8.RuneCountInString(in); max++ {
		got := cut(in, max)
		if !strings.HasPrefix(in, got) || utf8.RuneCountInString(got) > max {
			t.Fatalf("max %d: %q", max, got)
		}
		g := uniseg.NewGraphemes(in)
		boundary := got == ""
		pos := 0
		for g.Next() {
			pos += len(g.Str())
			if pos == len(got) {
				boundary = true
			}
		}
		if !boundary && max > 1 {
			t.Errorf("max %d: %q ends inside a cluster", max, got)
		}
	}
}
