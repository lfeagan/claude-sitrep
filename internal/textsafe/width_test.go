package textsafe

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// The widths are the dashboard's, which counts an emoji with a variation selector as two cells where runewidth counts one.
func TestWidthIsTheDashboardsWidth(t *testing.T) {
	for in, want := range map[string]int{
		"hello": 5, "café": 4, "café": 4, "日本語": 6, "ＡＢＣ": 6, "👍": 2, "👍🏽": 2, "🇯🇵": 2, "é́": 1,
		"❤️": 2, "1️⃣": 2, "": 0,
	} {
		if got := Width(Strip(in)); got != want || got != ansi.StringWidth(in) {
			t.Errorf("Width(%q) = %d, want %d (ansi %d)", in, got, want, ansi.StringWidth(in))
		}
	}
}

func TestFitNeverPassesTheColumns(t *testing.T) {
	for _, in := range []string{"hello world", "日本語のテキスト", "❤️ ❤️ ❤️ ❤️", "a\U0001F44D\U0001F3FDb\U0001F1EF\U0001F1F5c", "café au lait", strings.Repeat("é", 40)} {
		for cols := 1; cols <= 30; cols++ {
			got := Fit(Strip(in), cols)
			if w := Width(got); w > cols {
				t.Errorf("Fit(%q, %d) = %q, %d wide", in, cols, got.String(), w)
			}
			if Width(Strip(in)) > cols && !strings.HasSuffix(got.String(), "…") {
				t.Errorf("Fit(%q, %d) = %q cut without a mark", in, cols, got.String())
			}
			if Width(Strip(in)) <= cols && got.String() != in {
				t.Errorf("Fit(%q, %d) = %q changed a text that fits", in, cols, got.String())
			}
		}
	}
	if got := Fit(Strip("abc"), 0); got.String() != "" {
		t.Errorf("0 columns: %q", got.String())
	}
}
