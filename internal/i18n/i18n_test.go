package i18n

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

func stripForTest(s string) string { return textsafe.Strip(s).String() }

func TestEveryShippedCatalogParses(t *testing.T) {
	for _, tag := range Shipped {
		if c, err := load(tag); err != nil || len(c) == 0 {
			t.Errorf("%s: %v (%d messages)", tag, err, len(c))
		}
	}
	if _, err := load("../../etc/passwd"); err == nil {
		t.Error("only a shipped tag is a catalog")
	}
}

var placeholder = regexp.MustCompile(`\{[a-z]+\}`)

func placeholders(m message) map[string][]string {
	out := map[string][]string{}
	for cat, text := range m {
		found := placeholder.FindAllString(text, -1)
		sort.Strings(found)
		out[cat] = found
	}
	return out
}

func TestEveryLanguageHasTheKeysAndPlaceholdersOfEnglish(t *testing.T) {
	en, _ := load("en")
	for _, tag := range Shipped[1:] {
		c, _ := load(tag)
		for k := range en {
			if _, ok := c[k]; !ok && !Overlay(tag) { // an overlay holds only what differs
				t.Errorf("%s lacks %q", tag, k)
			}
		}
		for k, m := range c {
			e, ok := en[k]
			if !ok {
				t.Errorf("%s has %q, which English lacks", tag, k)
				continue
			}
			// every form of the translation has the placeholders of English's "other" (or its own form of the same category)
			want := placeholders(e)["other"]
			for cat, got := range placeholders(m) {
				if w, ok := placeholders(e)[cat]; ok {
					want = w
				}
				if strings.Join(got, ",") != strings.Join(want, ",") {
					t.Errorf("%s %q (%s): placeholders %v, English has %v", tag, k, cat, got, want)
				}
			}
		}
	}
}

func TestNoMessageHoldsAControlOrFormatCharacter(t *testing.T) {
	for _, tag := range Shipped {
		c, _ := load(tag)
		for k, m := range c {
			for cat, text := range m {
				for _, r := range text {
					if unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r) {
						t.Errorf("%s %q (%s) holds %U", tag, k, cat, r)
					}
				}
			}
		}
	}
}

// A text that is not in NFC is measured wrong: a Hangul syllable written as its jamo, or an accent written apart from its letter,
// is several runes, and the layout counts their widths one by one.
func TestEveryMessageIsInNFC(t *testing.T) {
	for _, tag := range Shipped {
		c, _ := load(tag)
		for k, m := range c {
			for cat, text := range m {
				if !norm.NFC.IsNormalString(text) {
					t.Errorf("%s %q (%s) is not in NFC: %q", tag, k, cat, text)
				}
			}
		}
	}
}

func TestTheLoaderStripsWhatAFileMustNotBring(t *testing.T) {
	// the same cleaning that load applies to every text
	dirty := "a\x1b[31mb‮c\x00d"
	if got := fill(dirty, nil); got != dirty {
		t.Fatal("fill does not clean; load does")
	}
	c := catalog{}
	m := message{}
	for cat, text := range map[string]string{"other": dirty} {
		m[cat] = stripForTest(text)
	}
	c["k"] = m
	for _, r := range c["k"]["other"] {
		if unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r) {
			t.Errorf("%U survived", r)
		}
	}
}

func TestPlaceholdersAreFilledInOnePassAndANameWithoutAValueStays(t *testing.T) {
	if got := fill("{a} and {b} and {c}", []any{"a", "{b}", "b", 2}); got != "{b} and 2 and {c}" {
		t.Errorf("a value that holds a placeholder is not expanded again: %q", got)
	}
	if got := fill("no braces", []any{"a", 1}); got != "no braces" {
		t.Error(got)
	}
	if got := fill("{", nil); got != "{" {
		t.Error(got)
	}
	if got := fill("{a", []any{"a", 1}); got != "{a" {
		t.Error(got)
	}
	if got := fill("{n} 个", []any{"n", 3}); got != "3 个" {
		t.Error(got)
	}
}

func TestTFallsBackToEnglishAndThenToTheKey(t *testing.T) {
	defer Use("en")
	Use("zh-Hans")
	if got := T("tab.cards"); got != "卡片" {
		t.Errorf("zh: %q", got)
	}
	mu.Lock()
	delete(current, "tab.cards")
	mu.Unlock()
	if got := T("tab.cards"); got != "Cards" {
		t.Errorf("a key the language lacks gives English: %q", got)
	}
	if got := T("no.such.key"); got != "no.such.key" {
		t.Errorf("and one that English lacks gives the key: %q", got)
	}
	Use("xx")
	if Language() != "en" || T("tab.wall") != "Wall" {
		t.Error("an unknown language is English")
	}
}

func TestNPicksThePluralCategory(t *testing.T) {
	defer Use("en")
	mu.Lock()
	eng()["x.items"] = message{"one": "{n} item", "other": "{n} items"}
	mu.Unlock()
	defer func() { mu.Lock(); delete(eng(), "x.items"); mu.Unlock() }()
	Use("en")
	if N("x.items", 1) != "1 item" || N("x.items", 2) != "2 items" || N("x.items", 0) != "0 items" {
		t.Errorf("%q %q %q", N("x.items", 1), N("x.items", 2), N("x.items", 0))
	}
	Use("zh-Hans") // Chinese has one category, and its catalog lacks the key: English is used, with its categories
	if got := N("x.items", 1); got != "1 item" {
		t.Errorf("%q", got)
	}
}

func TestTheLanguageIsChosenFromAList(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	for _, c := range []struct {
		env  map[string]string
		want string
	}{
		{nil, "en"},
		{map[string]string{"LANG": "en_US.UTF-8"}, "en"},
		{map[string]string{"LANG": "en_GB.UTF-8"}, "en-GB"},
		{map[string]string{"LANG": "en_AU"}, "en-GB"},
		{map[string]string{"LANG": "en_NZ.UTF-8"}, "en-GB"},
		{map[string]string{"LANG": "en-IE"}, "en-GB"},
		{map[string]string{"LANG": "en_CA"}, "en"},
		{map[string]string{"LANG": "en_IN"}, "en"},
		{map[string]string{"LANG": "en"}, "en"},
		{map[string]string{"LANG": "C", "SITREP_LANG": "en-GB"}, "en-GB"},
		{map[string]string{"LANG": "en_GB", "SITREP_LANG": "en"}, "en"},
		{map[string]string{"LANG": "en_GB", "SITREP_LANG": "zh"}, "zh-Hans"},
		{map[string]string{"LANG": "zh_CN.UTF-8"}, "zh-Hans"},
		{map[string]string{"LANG": "zh_SG"}, "zh-Hans"},
		{map[string]string{"LANG": "zh"}, "zh-Hans"},
		{map[string]string{"LANG": "zh-Hans"}, "zh-Hans"},
		{map[string]string{"LANG": "zh_TW.UTF-8"}, "en"},
		{map[string]string{"LANG": "zh_HK"}, "en"},
		{map[string]string{"LANG": "zh-Hant"}, "en"},
		{map[string]string{"LANG": "C"}, "en"},
		{map[string]string{"LANG": "POSIX"}, "en"},
		{map[string]string{"LANG": "ja_JP.UTF-8"}, "ja"},
		{map[string]string{"LANG": "ja"}, "ja"},
		{map[string]string{"LANG": "en_US", "SITREP_LANG": "ja"}, "ja"},
		{map[string]string{"LANG": "ja_JP", "SITREP_LANG": "en"}, "en"},
		{map[string]string{"LANG": "fr_FR.UTF-8"}, "fr"},
		{map[string]string{"LANG": "fr_CA"}, "fr"},
		{map[string]string{"LANG": "de_DE.UTF-8"}, "de"},
		{map[string]string{"LANG": "de_CH"}, "de"},
		{map[string]string{"LANG": "en_US", "SITREP_LANG": "de"}, "de"},
		{map[string]string{"LANG": "ko_KR.UTF-8"}, "ko"},
		{map[string]string{"LANG": "en_US", "SITREP_LANG": "ko"}, "ko"},
		{map[string]string{"LANG": "it_IT.UTF-8"}, "en"},
		{map[string]string{"LANG": "es_ES.UTF-8"}, "es"},
		{map[string]string{"LANG": "es_MX"}, "es"},
		{map[string]string{"LANG": "es_419"}, "es"},
		{map[string]string{"LANG": "en_US", "SITREP_LANG": "es"}, "es"},
		{map[string]string{"LANG": "pt_BR.UTF-8"}, "pt-BR"},
		{map[string]string{"LANG": "en_US", "SITREP_LANG": "pt-BR"}, "pt-BR"},
		{map[string]string{"LANG": "pt_PT.UTF-8"}, "en"},
		{map[string]string{"LANG": "pt"}, "en"},
		{map[string]string{"LANG": "ru_RU.UTF-8"}, "ru"},
		{map[string]string{"LANG": "ru_UA"}, "ru"},
		{map[string]string{"LANG": "uk_UA.UTF-8"}, "uk"},
		{map[string]string{"LANG": "en_US", "SITREP_LANG": "uk"}, "uk"},
		{map[string]string{"LANG": "en_US", "SITREP_LANG": "ua"}, "en"},
		{map[string]string{"LANG": "be_BY"}, "en"},
		{map[string]string{"LANG": "zh_CN", "SITREP_LANG": "en"}, "en"},
		{map[string]string{"LANG": "en_US", "SITREP_LANG": "zh"}, "zh-Hans"},
		{map[string]string{"LANG": "en_US", "LC_ALL": "zh_CN"}, "zh-Hans"},
		{map[string]string{"LC_MESSAGES": "zh_CN", "LANG": "en_US"}, "zh-Hans"},
		{map[string]string{"LANG": "../../etc/passwd"}, "en"},
		{map[string]string{"LANG": strings.Repeat("zh", 100)}, "en"},
		{map[string]string{"LANG": "zh_CN\n"}, "zh-Hans"},
	} {
		if got := Choose(env(c.env)); got != c.want {
			t.Errorf("%v: %s, want %s", c.env, got, c.want)
		}
	}
}

// Every key that the program asks for must be in the English catalog, or a screen would show the key.
func TestEveryKeyTheSourceUsesIsInEnglish(t *testing.T) {
	en, _ := load("en")
	re := regexp.MustCompile(`(i18n\.[TN]|whyText|sayText)\("([a-z0-9._]+)"[,)]`)
	prefix := map[string]string{"i18n.T": "", "i18n.N": "", "whyText": "why.", "sayText": "say."}
	used := 0
	err := filepath.Walk("..", func(path string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		b, _ := os.ReadFile(path)
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			used++
			if key := prefix[m[1]] + m[2]; en[key] == nil {
				t.Errorf("%s asks for %q, which English lacks", path, key)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d uses of a literal key", used)
}

// A program that never asks for a text, a hook above all, must not parse a catalog.
func TestTheEnglishCatalogIsNotLoadedUntilATextIsAskedFor(t *testing.T) {
	if os.Getenv("I18N_LAZY_HELPER") == "1" {
		if english != nil {
			t.Fatal("loaded at start")
		}
		_ = Language() // not a text
		if english != nil {
			t.Fatal("loaded by asking which language")
		}
		if T("tab.cards") != "Cards" || english == nil {
			t.Fatal("not loaded by the first text")
		}
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestTheEnglishCatalogIsNotLoadedUntilATextIsAskedFor")
	cmd.Env = append(os.Environ(), "I18N_LAZY_HELPER=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func texts(m message) []string {
	var out []string
	for _, t := range m {
		out = append(out, t)
	}
	return out
}

// The American catalog is the source, so it holds no British spelling, and the overlay holds a text only where it differs from English, and
// holds no American spelling. Where a word is a name that must not change (sitrep colors, SITREP_COLORS) it is left as it is.
var (
	british  = regexp.MustCompile(`(?i)colou|\bgrey|summaris|recognis|behaviour|\bcentre`)
	american = regexp.MustCompile(`\b[Cc]olor|\b[Gg]ray|summariz|recogniz|behavior|\bcenter`)
	command  = strings.NewReplacer("sitrep colors", "", "SITREP_COLORS", "")
)

func TestEnglishIsAmericanAndTheBritishOverlayDiffersFromItInSpelling(t *testing.T) {
	en, _ := load("en")
	gb, err := load("en-GB")
	if err != nil {
		t.Fatal(err)
	}
	for k, m := range en {
		for _, text := range texts(m) {
			if british.MatchString(text) {
				t.Errorf("en %q is spelled the British way: %q", k, text)
			}
		}
	}
	for k, m := range gb {
		e := en[k]
		if strings.Join(texts(m), "|") == strings.Join(texts(e), "|") {
			t.Errorf("en-GB %q is the same as English, so it does not belong in the overlay", k)
		}
		for _, text := range texts(m) {
			if american.MatchString(command.Replace(text)) {
				t.Errorf("en-GB %q is spelled the American way: %q", k, text)
			}
			if !british.MatchString(text) {
				t.Errorf("en-GB %q has no British spelling, so it is not a difference of spelling: %q", k, text)
			}
		}
	}
}

func TestBritishEnglishFallsBackToAmericanAndSpellsItsOwnWords(t *testing.T) {
	defer Use("en")
	Use("en-GB")
	if got := T("colors.mono"); got != "(mono has no colours)" {
		t.Errorf("a key of the overlay: %q", got)
	}
	if got := T("tab.cards"); got != "Cards" {
		t.Errorf("a key that is not in the overlay comes from English: %q", got)
	}
	if got := N("count.items", 1); !strings.Contains(got, "1") || strings.Contains(got, "count.items") {
		t.Errorf("a count in en-GB is English's one and other: %q", got)
	}
	if Language() != "en-GB" {
		t.Errorf("the language in use: %q", Language())
	}
	Use("en")
	if got := T("colors.mono"); got != "(mono has no colors)" {
		t.Errorf("American: %q", got)
	}
}

func TestGermanSpanishPortugueseAndFrenchCountTheirOwnWay(t *testing.T) {
	defer Use("en")
	Use("de")
	if got := N("count.items", 1); got != "1 Eintrag" {
		t.Errorf("de 1: %q", got)
	}
	if got := N("count.items", 0); got != "0 Einträge" {
		t.Errorf("de 0: %q", got)
	}
	Use("es")
	for n, want := range map[int]string{0: "0 elementos", 1: "1 elemento", 2: "2 elementos"} {
		if got := N("count.items", n); got != want {
			t.Errorf("es %d: %q, want %q", n, got, want)
		}
	}
	Use("pt-BR")
	for n, want := range map[int]string{0: "0 itens", 1: "1 item", 2: "2 itens"} {
		if got := N("count.items", n); got != want {
			t.Errorf("pt-BR %d: %q, want %q", n, got, want)
		}
	}
	Use("fr")
	for n, want := range map[int]string{0: "0 élément", 1: "1 élément", 2: "2 éléments"} {
		if got := N("count.items", n); got != want {
			t.Errorf("fr %d: %q, want %q", n, got, want)
		}
	}
}

func TestRussianCountsWithThreeForms(t *testing.T) {
	defer Use("en")
	Use("ru")
	for n, want := range map[int]string{
		0: "0 элементов", 1: "1 элемент", 2: "2 элемента", 4: "4 элемента", 5: "5 элементов", 11: "11 элементов", 12: "12 элементов",
		14: "14 элементов", 21: "21 элемент", 22: "22 элемента", 25: "25 элементов", 101: "101 элемент", 111: "111 элементов", 112: "112 элементов",
	} {
		if got := N("count.items", n); got != want {
			t.Errorf("ru %d: %q, want %q", n, got, want)
		}
	}
}

func TestUkrainianCountsWithThreeForms(t *testing.T) {
	defer Use("en")
	Use("uk")
	for n, want := range map[int]string{0: "0 сесій", 1: "1 сесія", 3: "3 сесії", 11: "11 сесій", 21: "21 сесія", 24: "24 сесії", 25: "25 сесій"} {
		if got := N("count.sessions", n); got != want {
			t.Errorf("uk %d: %q, want %q", n, got, want)
		}
	}
}
