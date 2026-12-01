// Package setting is the list of the settings of sitrep.conf that a person may change with `sitrep config`: for each its kind and limits,
// the default, and a function that reads the value the program uses now, by calling the getter that the program itself calls.
package setting

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/conf"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
	"golang.org/x/text/language"
)

// Kind says how a value is written and checked.
type Kind int

const (
	Switch   Kind = iota // on or off
	Int                  // digits, from Min to Max
	List                 // names from Values, separated by commas
	Duration             // seconds, or a duration such as 500ms, 5s, 1m
	Style                // terminal SGR codes: digits and semicolons
	Language             // a language of the dashboard
	Tag                  // a language tag, for the summaries
	Owned                // another command writes it; config only shows it
)

// Setting is one row.
type Setting struct {
	Name     string
	Kind     Kind
	Min, Max int                    // for Int
	Values   []string               // for List: what is accepted, and what completion offers
	Default  string                 // as text, for display
	Restart  bool                   // the dashboard reads it when it starts, so a change shows after a restart
	Owner    string                 // for Owned: the command that writes it
	Read     func(conf.Conf) string // the value the program uses now
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func sw(name, def string, restart bool, get func(conf.Conf) bool) Setting {
	return Setting{Name: name, Kind: Switch, Default: def, Restart: restart, Read: func(c conf.Conf) string { return onOff(get(c)) }}
}

func num(name string, min, max int, def int, get func(conf.Conf) int) Setting {
	return Setting{Name: name, Kind: Int, Min: min, Max: max, Default: strconv.Itoa(def), Read: func(c conf.Conf) string { return strconv.Itoa(get(c)) }}
}

// Settings are the rows, in the order of docs/SETTINGS.md where it has one.
var Settings = []Setting{
	num("SITREP_QUEUE_ITEMS", 1, 1000, conf.DefaultQueueItems, conf.Conf.QueueItems),
	{Name: "SITREP_STATUS_LINES", Kind: List, Values: conf.StatusLineNames, Default: strings.Join(conf.StatusLineNames, ","), Read: func(c conf.Conf) string {
		set := c.StatusLines()
		var on []string
		for _, n := range conf.StatusLineNames {
			if set[n] {
				on = append(on, n)
			}
		}
		return strings.Join(on, ",")
	}},
	num("SITREP_HIGHLIGHT_SECONDS", 0, 86400, conf.DefaultHighlightSeconds, conf.Conf.HighlightSeconds),
	{Name: "SITREP_HIGHLIGHT_SGR", Kind: Style, Default: conf.DefaultHighlightSGR, Read: conf.Conf.HighlightSGR},
	num("SITREP_ATTN_FADE", 0, 604800, conf.DefaultAttnFade, conf.Conf.AttnFade),
	{Name: "SITREP_DEBOUNCE", Kind: Int, Min: 0, Max: conf.MaxDebounce, Default: strconv.Itoa(conf.DefaultDebounce),
		Read: func(c conf.Conf) string { return strconv.Itoa(conf.DebounceSeconds(c.Get("SITREP_DEBOUNCE"))) }},
	sw("SITREP_CHECK_UPDATES", "on", false, conf.Conf.CheckUpdates),
	{Name: "SITREP_THEME", Kind: Owned, Owner: "sitrep colors", Default: "default", Read: func(c conf.Conf) string {
		if t := c.Theme(); t != "" {
			return t
		}
		return "default"
	}},
	{Name: "SITREP_COLORS", Kind: Owned, Owner: "sitrep colors", Default: "", Read: conf.Conf.Colors},
	{Name: "SITREP_TUI_INTERVAL", Kind: Duration, Default: "3s", Restart: true, Read: func(c conf.Conf) string { return c.TUIInterval().String() }},
	sw("SITREP_TUI_READONLY", "off", true, conf.Conf.TUIReadOnly),
	sw("SITREP_TUI_BELL", "on", true, conf.Conf.TUIBell),
	sw("SITREP_TUI_HINTS", "on", true, conf.Conf.TUIHints),
	sw("SITREP_TUI_MOUSE", "off", true, conf.Conf.TUIMouse),
	sw("SITREP_LOG", "off", false, conf.Conf.LogOn),
	num("SITREP_LOG_MAX", 1, 128, conf.DefaultLogMaxMB, conf.Conf.LogMaxMB),
	num("SITREP_LOG_DAYS", 1, 3650, conf.DefaultLogDays, conf.Conf.LogDays),
	sw("SITREP_QUEUE_NUDGE", "off", false, conf.Conf.QueueNudge),
	num("SITREP_BACKUP_WARN", 0, 3650, 2, conf.Conf.BackupWarnDays),
	{Name: "SITREP_LANG", Kind: Language, Default: "from the locale", Restart: true, Read: func(c conf.Conf) string {
		return i18n.Choose(func(n string) string {
			if n == "SITREP_LANG" {
				return c.Get(n)
			}
			return os.Getenv(n)
		})
	}},
	{Name: "SITREP_SUMMARY_LANG", Kind: Tag, Default: "the language of your messages", Read: func(c conf.Conf) string {
		if t, ok := ParseTag(c.Get("SITREP_SUMMARY_LANG")); ok {
			return t
		}
		return "the language of your messages"
	}},
}

// Help is the one line that says what the setting does, in the language in use.
func (s Setting) Help() string { return i18n.T(HelpKey(s.Name)) }

// HelpKey is the catalog key of the help of a setting: setting.<name without SITREP_, in lower case>.
func HelpKey(name string) string {
	return "setting." + strings.ToLower(strings.TrimPrefix(name, "SITREP_"))
}

// Find is the row of a name. The name may be written without the SITREP_ prefix and in any case.
func Find(name string) (Setting, bool) {
	n := strings.ToUpper(strings.TrimSpace(name))
	if !strings.HasPrefix(n, "SITREP_") {
		n = "SITREP_" + n
	}
	for _, s := range Settings {
		if s.Name == n {
			return s, true
		}
	}
	return Setting{}, false
}

// Suggest is the names that look like a name that was not found, for an error.
func Suggest(name string) []string {
	n := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(name)), "SITREP_")
	var out []string
	for _, s := range Settings {
		short := strings.TrimPrefix(s.Name, "SITREP_")
		if n != "" && (strings.Contains(short, n) || strings.Contains(n, short)) {
			out = append(out, s.Name)
		}
	}
	return out
}

// ParseTag is the canonical form of a language tag for the summaries (en, ja, zh-Hans, pt-BR), and whether s was one. The summarizer reads it
// the same way.
func ParseTag(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 35 {
		return "", false
	}
	t, err := language.Parse(s)
	if err != nil || t == language.Und {
		return "", false
	}
	return t.String(), true
}

var localeRE = regexp.MustCompile(`^[A-Za-z]{1,8}([_-][A-Za-z0-9]{1,8})*([.@][A-Za-z0-9_-]{1,32})?$`)

// Check says whether value may be written for the setting, and why not. It is the only place that decides: the getters read what is in the
// file as they always did, and a hook never fails over it.
func (s Setting) Check(value string) error {
	switch {
	case s.Kind == Owned:
		return fmt.Errorf("%s is changed with %s, which shows the colors before it writes", s.Name, s.Owner)
	case value == "":
		return errors.New("a value is needed; use unset to remove the line")
	case len(value) > 200:
		return errors.New("a value is at most 200 characters")
	case strings.IndexFunc(value, func(r rune) bool { return r < ' ' || r == 0x7f || r >= 0x80 && r < 0xa0 }) >= 0:
		return errors.New("a value has no control character")
	}
	switch s.Kind {
	case Switch:
		if value != "on" && value != "off" {
			return fmt.Errorf("%s is on or off", s.Name)
		}
	case Int:
		n, err := strconv.Atoi(value)
		if err != nil || strings.TrimLeft(value, "0123456789") != "" || n < s.Min || n > s.Max {
			return fmt.Errorf("%s is a number from %d to %d", s.Name, s.Min, s.Max)
		}
	case List:
		seen := map[string]bool{}
		for _, f := range strings.Split(value, ",") {
			if !contains(s.Values, f) || seen[f] {
				return fmt.Errorf("%s is names from %s, separated by commas, each once", s.Name, strings.Join(s.Values, ", "))
			}
			seen[f] = true
		}
	case Duration:
		v := value
		if _, err := strconv.Atoi(v); err == nil {
			v += "s"
		}
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Second || d > 24*time.Hour {
			return fmt.Errorf("%s is seconds, or a duration such as 500ms, 5s or 1m, from one second to a day", s.Name)
		}
	case Style:
		if strings.Trim(value, "0123456789;") != "" {
			return fmt.Errorf("%s is digits and semicolons", s.Name)
		}
	case Language:
		if !localeRE.MatchString(value) {
			return fmt.Errorf("%s is a language such as en, zh or zh_CN", s.Name)
		}
		lang := i18n.Choose(func(n string) string {
			if n == "SITREP_LANG" {
				return value
			}
			return ""
		})
		first := strings.ToLower(strings.FieldsFunc(value, func(r rune) bool { return r == '_' || r == '-' || r == '.' || r == '@' })[0])
		if lang == "en" && first != "en" && first != "c" && first != "posix" {
			return fmt.Errorf("%s has no catalog for %q; it has %s", s.Name, value, strings.Join(i18n.Shipped, " and "))
		}
	case Tag:
		if _, ok := ParseTag(value); !ok {
			return fmt.Errorf("%s is a language tag such as en, ja, zh-Hans or pt-BR", s.Name)
		}
	}
	return nil
}

func contains(l []string, v string) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}
