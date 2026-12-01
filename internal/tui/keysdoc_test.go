package tui

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// printableKeys is every key that a person types as one printable ASCII character.
func printableKeys() []string {
	var keys []string
	for c := '!'; c <= '~'; c++ {
		keys = append(keys, string(c))
	}
	return keys
}

// boundKeys are the printable keys that a screen handles: the ones that do not answer "x is not bound". A key that waits for a second one (g, d)
// has not answered either, and counts as bound.
func boundKeys(t *testing.T, open func() model) map[string]bool {
	t.Helper()
	bound := map[string]bool{}
	for _, k := range printableKeys() {
		m, _ := press(t, open(), k)
		if !strings.Contains(m.msg, "is not bound") {
			bound[k] = true
		}
	}
	return bound
}

var docKey = regexp.MustCompile("`([^`]+)`(-`([^`]+)`)?")

// documentedKeys are the printable keys in the backticks of one row of the table in docs/KEYS.md: a key of one character, a doubled one (gg, dd,
// yy) as its character, and a range such as `1`-`9`.
func documentedKeys(t *testing.T, screen string) map[string]bool {
	t.Helper()
	b, err := os.ReadFile("../../docs/KEYS.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "| "+screen+" |") {
			continue
		}
		keys := map[string]bool{}
		for _, m := range docKey.FindAllStringSubmatch(line, -1) {
			a := m[1]
			switch {
			case m[3] != "" && len(a) == 1 && len(m[3]) == 1:
				for c := a[0]; c <= m[3][0]; c++ {
					keys[string(c)] = true
				}
			case len(a) == 1 && a[0] > ' ' && a[0] <= '~':
				keys[a] = true
			case len(a) == 2 && a[0] == a[1] && a[0] > ' ' && a[0] <= '~':
				keys[a[:1]] = true
			}
		}
		return keys
	}
	t.Fatalf("docs/KEYS.md has no row for %q", screen)
	return nil
}

func diff(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func TestKeysMdListsTheKeysEachScreenHandles(t *testing.T) {
	tabs := map[string]bool{}
	for _, tab := range []int{tabCards, tabTable, tabWall} {
		tab := tab
		for k := range boundKeys(t, func() model { return loaded(t, tab) }) {
			tabs[k] = true
		}
	}
	detail := boundKeys(t, func() model { m, _ := press(t, loaded(t, tabCards), "v"); return m })
	queue := boundKeys(t, func() model { m, _ := press(t, loaded(t, tabCards), "q"); return m })
	for _, c := range []struct {
		screen string
		bound  map[string]bool
	}{{"Cards, Table and Wall", tabs}, {"Detail", detail}, {"Queue", queue}} {
		doc := documentedKeys(t, c.screen)
		if d := diff(c.bound, doc); len(d) > 0 {
			t.Errorf("%s: handled, and not in docs/KEYS.md: %q", c.screen, d)
		}
		if d := diff(doc, c.bound); len(d) > 0 {
			t.Errorf("%s: in docs/KEYS.md, and answered as not bound: %q", c.screen, d)
		}
	}
}

// helpKeys are the printable keys that the first word of a row of the ? help names: one character, a doubled one (dd) or a range (1-9).
func helpKeys() map[string]bool {
	keys := map[string]bool{}
	for _, l := range helpLines(200, false) {
		col := strings.TrimSpace(l)
		if i := strings.Index(col, "  "); i > 0 { // the keys, then two spaces, then what they do
			col = col[:i]
		}
		for _, w := range strings.FieldsFunc(col, func(r rune) bool { return r == ',' || r == ' ' }) {
			switch {
			case len(w) == 1 && w[0] > ' ' && w[0] <= '~':
				keys[w] = true
			case len(w) == 2 && w[0] == w[1] && w[0] > ' ' && w[0] <= '~':
				keys[w[:1]] = true
			case len(w) == 3 && w[1] == '-' && w[0] < w[2]:
				for c := w[0]; c <= w[2]; c++ {
					keys[string(c)] = true
				}
			}
		}
	}
	return keys
}

// notInTheHelp are keys that a screen handles and that the ? help leaves out on purpose: they repeat a key it names.
var notInTheHelp = map[string]string{
	"a": "the same as o", "E": "the same as enter", "b": "page up in the detail view, with ctrl+u and pgup",
}

func TestTheHelpNamesTheKeysEachScreenHandles(t *testing.T) {
	all := map[string]bool{}
	for _, open := range []func() model{
		func() model { return loaded(t, tabCards) },
		func() model { return loaded(t, tabTable) },
		func() model { return loaded(t, tabWall) },
		func() model { m, _ := press(t, loaded(t, tabCards), "v"); return m },
		func() model { m, _ := press(t, loaded(t, tabCards), "q"); return m },
	} {
		for k := range boundKeys(t, open) {
			all[k] = true
		}
	}
	help := helpKeys()
	for _, k := range diff(all, help) {
		if _, ok := notInTheHelp[k]; !ok {
			t.Errorf("key %q is handled, and the ? help does not name it", k)
		}
	}
	for k, why := range notInTheHelp {
		if help[k] {
			t.Errorf("key %q is named by the help, so it does not belong in notInTheHelp (%s)", k, why)
		}
	}
}
