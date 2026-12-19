package setting

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/conf"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

// conf with a file that holds nothing and an environment that holds only what the test sets.
func confWith(t *testing.T, env map[string]string) conf.Conf {
	t.Helper()
	return conf.Conf{File: filepath.Join(t.TempDir(), "sitrep.conf"), Getenv: func(k string) string { return env[k] }}
}

// Names that only the build, the screenshots, the tests, setup and the environment read: they are not settings of a person.
var notSettings = map[string]bool{
	"SITREP_HUD_CMD": true, "SITREP_STATE_DIR": true, "SITREP_SHOTS_DIR": true, "SITREP_SHOTS_THEMES": true, "SITREP_SHOTS_COLORS": true,
	"SITREP_README_DIR": true, "SITREP_OLD": true, "SITREP_SUMMARIZING": true, "SITREP_RENDERING": true, "SITREP_SUMMARIZE_TIMEOUT": true,
	"SITREP_BOOT_TIME": true,
}

func TestEveryNameTheCodeReadsIsARowOrIsLeftOutOnPurpose(t *testing.T) {
	re := regexp.MustCompile(`"(SITREP_[A-Z_]+)"`)
	seen := map[string]string{}
	for _, root := range []string{"../../internal", "../../cmd"} {
		filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			b, _ := os.ReadFile(path)
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				seen[m[1]] = path
			}
			return nil
		})
	}
	if len(seen) < 20 {
		t.Fatalf("the scan found only %d names: is the path wrong?", len(seen))
	}
	for name, path := range seen {
		if _, ok := Find(name); !ok && !notSettings[name] {
			t.Errorf("%s (read in %s) is neither a row of the table nor left out on purpose", name, path)
		}
	}
	for _, s := range Settings {
		if _, ok := seen[s.Name]; !ok {
			t.Errorf("%s is a row, and no code reads it", s.Name)
		}
	}
}

func TestEveryRowHasItsHelpInEveryLanguageAndItsLineInSettingsMd(t *testing.T) {
	defer i18n.Use("en")
	page, err := os.ReadFile("../../docs/SETTINGS.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range i18n.Shipped {
		i18n.Use(tag)
		for _, s := range Settings {
			if h := s.Help(); h == HelpKey(s.Name) || h == "" {
				t.Errorf("%s has no help in %s", s.Name, tag)
			}
		}
	}
	for _, s := range Settings {
		if !strings.Contains(string(page), "`"+s.Name) {
			t.Errorf("docs/SETTINGS.md does not mention %s", s.Name)
		}
	}
}

func TestSwitchesReadWhatCheckAcceptsAndTheDefaultIsWhatAnEmptyFileGives(t *testing.T) {
	for _, s := range Settings {
		if s.Kind != Switch {
			continue
		}
		for _, v := range []string{"on", "off"} {
			if err := s.Check(v); err != nil {
				t.Errorf("%s: %q refused: %v", s.Name, v, err)
			}
			if got := s.Read(confWith(t, map[string]string{s.Name: v})); got != v {
				t.Errorf("%s=%s is read as %s", s.Name, v, got)
			}
		}
		if got := s.Read(confWith(t, nil)); got != s.Default {
			t.Errorf("%s: an empty file gives %q, the row says %q", s.Name, got, s.Default)
		}
		for _, v := range []string{"1", "yes", "banana", "ON", ""} {
			if s.Check(v) == nil {
				t.Errorf("%s: %q is accepted, and only on and off are written", s.Name, v)
			}
		}
	}
}

func TestNumbersAreReadBackAndTheEdgesAreChecked(t *testing.T) {
	for _, s := range Settings {
		if s.Kind != Int {
			continue
		}
		if got := s.Read(confWith(t, nil)); got != s.Default {
			t.Errorf("%s: an empty file gives %q, the row says %q", s.Name, got, s.Default)
		}
		for _, n := range []int{s.Min, s.Max} {
			v := strconv.Itoa(n)
			if err := s.Check(v); err != nil {
				t.Errorf("%s: %s refused: %v", s.Name, v, err)
			}
			if got := s.Read(confWith(t, map[string]string{s.Name: v})); got != v {
				t.Errorf("%s=%s is read as %s", s.Name, v, got)
			}
		}
		for _, v := range []string{strconv.Itoa(s.Min - 1), strconv.Itoa(s.Max + 1), "x", "1.5", "+1", " 1", "1 ", "0x10", "-0"} {
			if s.Check(v) == nil {
				t.Errorf("%s: %q is accepted", s.Name, v)
			}
		}
	}
}

func TestOtherKinds(t *testing.T) {
	good := map[string][]string{
		"SITREP_STATUS_LINES":  {"queue", "objective,now", "objective,progress,now,queue"},
		"SITREP_HIGHLIGHT_SGR": {"48;5;238", "1", "7;1"},
		"SITREP_TUI_INTERVAL":  {"1", "5", "5s", "1m", "86400"},
		"SITREP_LANG":          {"en", "en_GB", "en-GB", "en_AU", "ja", "ja_JP.UTF-8", "de", "de_AT", "es", "es_MX.UTF-8", "pt-BR", "pt_BR.UTF-8", "ko", "ko_KR.UTF-8", "fr", "fr_CA.UTF-8", "ru", "ru_RU.UTF-8", "uk", "uk_UA.UTF-8", "zh", "zh_CN", "zh_CN.UTF-8", "zh-Hans", "C"},
		"SITREP_SUMMARY_LANG":  {"ja", "pt-BR", "zh-Hans", "en"},
	}
	bad := map[string][]string{
		"SITREP_STATUS_LINES":  {"queue,queue", "bogus", "queue,", ",queue", "Queue", "queue now"},
		"SITREP_HIGHLIGHT_SGR": {"red", "1;2m", "1 2", "$(x)"},
		"SITREP_TUI_INTERVAL":  {"0", "500ms", "0s", "abc", "-1", "90000"},
		"SITREP_LANG":          {"it", "be", "pt", "pt_PT", "zh_TW", "zh-Hant", "../x", "e n", "zh_CN;x"},
		"SITREP_SUMMARY_LANG":  {"", "not a tag", "x", "../x", strings.Repeat("a", 40)},
	}
	for name, vs := range good {
		s, ok := Find(name)
		if !ok {
			t.Fatal(name)
		}
		for _, v := range vs {
			if err := s.Check(v); err != nil {
				t.Errorf("%s=%q refused: %v", name, v, err)
			}
		}
	}
	for name, vs := range bad {
		s, _ := Find(name)
		for _, v := range vs {
			if s.Check(v) == nil {
				t.Errorf("%s=%q accepted", name, v)
			}
		}
	}
}

func TestEveryKindRefusesALineBreakAControlAndALongValue(t *testing.T) {
	for _, s := range Settings {
		if s.Kind == Owned {
			continue
		}
		for _, v := range []string{"on\nSITREP_X=1", "1\r", "a\x1b[31m", "a\u0085b", strings.Repeat("1", 201)} {
			if s.Check(v) == nil {
				t.Errorf("%s: %q accepted", s.Name, v)
			}
		}
	}
}

func TestTheColorsAndTheThemeBelongToTheColorTool(t *testing.T) {
	for _, n := range []string{"SITREP_THEME", "SITREP_COLORS"} {
		s, ok := Find(n)
		if !ok || s.Kind != Owned {
			t.Fatalf("%s is not the color tool's row", n)
		}
		err := s.Check("pastel")
		if err == nil || !strings.Contains(err.Error(), "sitrep colors") {
			t.Errorf("%s: %v", n, err)
		}
	}
}

func TestFindTakesTheNameWithoutThePrefixInAnyCase(t *testing.T) {
	for _, n := range []string{"SITREP_QUEUE_ITEMS", "queue_items", " Queue_Items ", "sitrep_queue_items"} {
		if s, ok := Find(n); !ok || s.Name != "SITREP_QUEUE_ITEMS" {
			t.Errorf("%q: %v %v", n, s.Name, ok)
		}
	}
	for _, n := range []string{"", "nothing", "SITREP_", "HUD_CMD", "STATE_DIR"} {
		if _, ok := Find(n); ok {
			t.Errorf("%q found", n)
		}
	}
	if got := Suggest("queue"); len(got) != 2 {
		t.Errorf("queue: %v", got)
	}
	if got := Suggest("zzz"); len(got) != 0 {
		t.Errorf("zzz: %v", got)
	}
}

func TestTheDebounceIsReadAsTheHookReadsIt(t *testing.T) {
	s, _ := Find("SITREP_DEBOUNCE")
	for v, want := range map[string]string{"": "45", "0": "0", "30": "30", "-5": "0", "x": "0", "100000": "86400"} {
		if got := s.Read(confWith(t, map[string]string{"SITREP_DEBOUNCE": v})); got != want {
			t.Errorf("%q: %s, want %s", v, got, want)
		}
	}
}

func TestWhatSetWritesIsReadBackByTheFileReader(t *testing.T) {
	for _, s := range Settings {
		var vals []string
		switch s.Kind {
		case Switch:
			vals = []string{"on", "off"}
		case Int:
			vals = []string{strconv.Itoa(s.Max)}
		case List:
			vals = []string{strings.Join(s.Values[:2], ",")}
		case Duration:
			vals = []string{"5s", "1m"}
		case Style:
			vals = []string{"48;5;238"}
		case Language:
			vals = []string{"zh_CN.UTF-8"}
		case Tag:
			vals = []string{"pt-BR"}
		}
		for _, v := range vals {
			if err := s.Check(v); err != nil {
				t.Errorf("%s=%q: %v", s.Name, v, err)
				continue
			}
			written := v
			if strings.Trim(v, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._,-:;@") != "" {
				written = conf.Quote(v)
			}
			file := filepath.Join(t.TempDir(), "sitrep.conf")
			os.WriteFile(file, []byte(s.Name+"="+written+"\n"), 0o600)
			if got := (conf.Conf{File: file}).FromFile(s.Name); got != v {
				t.Errorf("%s=%q is read back as %q", s.Name, v, got)
			}
		}
	}
}
