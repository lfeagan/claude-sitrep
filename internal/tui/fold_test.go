package tui

import (
	"fmt"
	"testing"
)

func TestFoldTextMatchesWhatAPersonSees(t *testing.T) {
	for _, c := range []struct{ field, query string }{
		{"café", "café"},              // precomposed field, decomposed query
		{"café", "café"},              // and the other way
		{"café", "CAFÉ"},              // with a capital
		{"ｆｕｌｌ width", "full"},         // fullwidth Latin finds plain
		{"full width", "ｆｕｌｌ"},         // and plain finds fullwidth
		{"ＡＢＣ", "abc"},                 // fullwidth capitals
		{"Straße", "STRASSE"},          // full case folding, so ß is ss
		{"STRASSE", "straße"},          //
		{"KK", "kk"},                   // the Kelvin sign is a k
		{"①②", "12"},                   // compatibility forms are what is compared
		{"Check the CI Flake", "ci f"}, // ASCII is as it was
		{"看一下夜间任务", "夜间"},              // and so is CJK
	} {
		if !foldedContains(c.field, c.query) {
			t.Errorf("%q does not find %q", c.field, c.query)
		}
	}
	for _, c := range []struct{ field, query string }{
		{"cafe", "café"}, // an accent is not dropped
		{"一", "二"},
		{"abc", "abd"},
	} {
		if foldedContains(c.field, c.query) {
			t.Errorf("%q finds %q", c.field, c.query)
		}
	}
}

// The language is fixed, so the answer is the same on every machine: the dotted capital I folds to an i with a combining dot, and
// plain "i" finds it where the whole word does not.
func TestFoldTextIgnoresTheLocale(t *testing.T) {
	t.Setenv("LANG", "tr_TR.UTF-8")
	t.Setenv("LC_ALL", "tr_TR.UTF-8")
	if got := foldText("İ"); got != "i̇" {
		t.Errorf("fold of the dotted capital I = %q", got)
	}
	if foldedContains("İstanbul", "istanbul") || !foldedContains("İstanbul", "i") {
		t.Error("the dotted I changed with the locale")
	}
}

func TestFilterDoesNotChangeWhatIsShown(t *testing.T) {
	x := Session{ID: "abcd1111", Objective: "ｆｕｌｌ ① café", Queue: Queue{Count: 1, Items: []string{"A／B"}}}
	got := filterSessions([]Session{x}, "FULL")
	if len(got) != 1 || got[0].Objective != "ｆｕｌｌ ① café" || got[0].Queue.Items[0] != "A／B" {
		t.Errorf("%+v", got)
	}
	if len(filterSessions([]Session{x}, "　")) != 1 { // an ideographic space is blank
		t.Error("a blank query filters")
	}
}

func foldedContains(field, query string) bool {
	return matches(Session{Objective: field}, query)
}

// BenchmarkFilterLargeFleet is the filter on 3,000 sessions with accented and CJK text in every field, one keystroke.
func BenchmarkFilterLargeFleet(b *testing.B) {
	var list []Session
	for i := 0; i < 3000; i++ {
		n := fmt.Sprint(i)
		list = append(list, Session{ID: "id" + n, Alias: "n" + n, Dir: "café-" + n, StateLabel: "working 1m", Objective: "ｆｕｌｌ 日本語の目的 " + n, Progress: "進捗 café " + n, Now: "いま " + n,
			Queue: Queue{Count: 2, Items: []string{"夜間のタスク " + n, "naïve item " + n}}})
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		filterSessions(list, "zzzz")
	}
}
