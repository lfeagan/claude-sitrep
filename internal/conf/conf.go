// Package conf reads sitrep's settings: the environment first, then sitrep.conf in the state folder. The file is read, never run, so it
// holds NAME=value lines only (single quotes, double quotes, backslashes and $'...' are understood, so what printf %q wrote reads back; export, variables
// and commands are not, and a line that is not NAME=value, such as a # comment, is ignored). The bash status line used to source the file, which let it override the environment and run code; that is gone.
package conf

import (
	"bytes"
	"errors"
	"github.com/lfeagan/claude-sitrep/internal/settings"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"golang.org/x/text/language"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Defaults of the settings that have one.
const (
	DefaultQueueItems       = 5
	DefaultHighlightSeconds = 60
	DefaultHighlightSGR     = "48;5;238"
)

// Conf looks settings up.
type Conf struct {
	File   string              // path of sitrep.conf
	Getenv func(string) string // the environment; os.Getenv when nil
}

// Open names the conf file in a state folder.
func Open(stateDir string) Conf { return Conf{File: filepath.Join(stateDir, "sitrep.conf")} }

func (c Conf) env(name string) string {
	if c.Getenv != nil {
		return c.Getenv(name)
	}
	return os.Getenv(name)
}

// Get returns a setting: the environment wins, then the first NAME=value line of the file. It is empty when unset.
func (c Conf) Get(name string) string {
	if v := c.env(name); v != "" {
		return v
	}
	return c.FromFile(name)
}

// FromFile is a setting as the file holds it, whatever the environment says: setup and its removal save and restore what is in the file.
func (c Conf) FromFile(name string) string {
	b := readSmall(c.File)
	prefix := name + "="
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(line, prefix); ok {
			return Unquote(strings.TrimSuffix(rest, "\r")) // a file of \r\n lines
		}
	}
	return ""
}

// QueueItems is how many queue items a listing shows (SITREP_QUEUE_ITEMS).
func (c Conf) QueueItems() int { return c.number("SITREP_QUEUE_ITEMS", DefaultQueueItems) }

// HighlightSeconds is how long a session counts as recently active (SITREP_HIGHLIGHT_SECONDS); 0 turns the highlight off.
func (c Conf) HighlightSeconds() int {
	return c.number("SITREP_HIGHLIGHT_SECONDS", DefaultHighlightSeconds)
}

// DefaultAttnFade is how many seconds a session that needs the user keeps the needs-you color.
const DefaultAttnFade = 600

// AttnFade is how long a session that needs the user keeps the needs-you color (SITREP_ATTN_FADE), in seconds; 0 never fades.
func (c Conf) AttnFade() int { return c.number("SITREP_ATTN_FADE", DefaultAttnFade) }

// HighlightSGR is the terminal style of the highlight. Only digits and semicolons are accepted, because the value reaches the terminal.
func (c Conf) HighlightSGR() string {
	v := c.Get("SITREP_HIGHLIGHT_SGR")
	if v == "" {
		return DefaultHighlightSGR
	}
	for _, r := range v {
		if !(r >= '0' && r <= '9' || r == ';') {
			return DefaultHighlightSGR
		}
	}
	return v
}

// SwitchWord is switchWord for a caller that checks what a file holds: on, and whether the value is a word of a switch.
func SwitchWord(v string) (on, known bool) { return switchWord(v) }

// ParseLanguageTag is the canonical form of a language tag (en, ja, zh-Hans, pt-BR), and whether s was one. The summarizer and `sitrep config`
// both read SITREP_SUMMARY_LANG with it.
func ParseLanguageTag(s string) (string, bool) {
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

// switchWord reads one word of a switch: on, 1, true and yes are on, and off, 0, false and no are off, in any case. Only the first word of
// the value counts, so that "1 # a note" is 1. known is false for every other value, and for none.
func switchWord(v string) (on, known bool) {
	f := strings.Fields(v)
	if len(f) == 0 {
		return false, false
	}
	switch strings.ToLower(f[0]) {
	case "on", "1", "true", "yes":
		return true, true
	case "off", "0", "false", "no":
		return false, true
	}
	return false, false
}

// Switch reads an on-or-off setting, the environment first and then the file. A value that is not one of the words of switchWord, and no
// value, give def, so that a typo never changes what a setting does.
func (c Conf) Switch(name string, def bool) bool {
	if on, known := switchWord(c.Get(name)); known {
		return on
	}
	return def
}

// CheckUpdates says whether sitrep may look once a day for a newer release (SITREP_CHECK_UPDATES): on unless it is off.
func (c Conf) CheckUpdates() bool { return c.Switch("SITREP_CHECK_UPDATES", true) }

// TUIReadOnly says whether the dashboard and the color tool have no key that changes state (SITREP_TUI_READONLY). It is the one switch
// where a value that is not known counts as on: a safety switch must not turn itself off by a typo, and "1", "y" and "enabled" have always
// turned it on. Only off, 0, false and no turn it off.
func (c Conf) TUIReadOnly() bool {
	v := c.Get("SITREP_TUI_READONLY")
	if on, known := switchWord(v); known {
		return on
	}
	return strings.TrimSpace(v) != ""
}

// TUIMouse says whether a click selects a row in the dashboard (SITREP_TUI_MOUSE): off unless on.
func (c Conf) TUIMouse() bool { return c.Switch("SITREP_TUI_MOUSE", false) }

// TUISplash says whether the dashboard draws its radar while it starts (SITREP_TUI_SPLASH): on unless off.
func (c Conf) TUISplash() bool { return c.Switch("SITREP_TUI_SPLASH", true) }

// DefaultTUIWheel is how many steps a second the mouse wheel makes at most in the dashboard.
const DefaultTUIWheel = 20

// TUIWheel is the most steps a second the mouse wheel makes in the dashboard (SITREP_TUI_WHEEL), from 1 to 60; another value is the default.
func (c Conf) TUIWheel() int { return c.positive("SITREP_TUI_WHEEL", DefaultTUIWheel, 60) }

// TUIBell says whether the dashboard rings the bell when a session starts needing the user (SITREP_TUI_BELL): on unless off.
func (c Conf) TUIBell() bool { return c.Switch("SITREP_TUI_BELL", true) }

// TUIHints says whether the dashboard's bottom row names the keys when nothing else is going on (SITREP_TUI_HINTS): on unless off.
func (c Conf) TUIHints() bool { return c.Switch("SITREP_TUI_HINTS", true) }

// StatusLineNames are the lines of the status line's block, in the order they are drawn.
var StatusLineNames = []string{"objective", "progress", "now", "queue"}

// StatusLines is the set of lines the status line shows (SITREP_STATUS_LINES): names from StatusLineNames, separated by commas or spaces,
// in any case. A name it does not know is ignored, and a value with no known name is the same as none, so every line shows: a typo costs
// a line and never blanks the status line.
func (c Conf) StatusLines() map[string]bool {
	set := map[string]bool{}
	for _, f := range strings.FieldsFunc(strings.ToLower(c.Get("SITREP_STATUS_LINES")), func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		for _, n := range StatusLineNames {
			if f == n {
				set[n] = true
			}
		}
	}
	if len(set) == 0 {
		for _, n := range StatusLineNames {
			set[n] = true
		}
	}
	return set
}

// QueueNudge says whether the hooks tell Claude how many items the session's queue holds (SITREP_QUEUE_NUDGE), so that it asks the user
// whether to start the next one: off unless on.
func (c Conf) QueueNudge() bool { return c.Switch("SITREP_QUEUE_NUDGE", false) }

// Defaults of the summaries' debounce.
const (
	DefaultDebounce = 45    // seconds between two summaries of a session
	MaxDebounce     = 86400 // a day: a larger setting is a mistake, and an enormous one would overflow the arithmetic on it
)

// DebounceSeconds reads SITREP_DEBOUNCE, the seconds between two summaries of a session. Empty is the default; a value that is not a number, or
// is negative, turns the debounce off (0), and one above a day is a day.
func DebounceSeconds(v string) int {
	if v == "" {
		return DefaultDebounce
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0
	}
	return min(n, MaxDebounce)
}

// Defaults of the history log.
const (
	DefaultLogMaxMB = 10
	DefaultLogDays  = 30
)

// LogOn says whether the history log is on (SITREP_LOG): off unless on.
func (c Conf) LogOn() bool { return c.Switch("SITREP_LOG", false) }

// LogMaxMB is the most megabytes the two files of the log hold together (SITREP_LOG_MAX); 0 or a bad value is the default.
func (c Conf) LogMaxMB() int { return c.positive("SITREP_LOG_MAX", DefaultLogMaxMB, 128) }

// BackupWarnDays is how many days old the last backup may be before the status line and the dashboard say so (SITREP_BACKUP_WARN): 2 when
// it is not set, 0 for never, and at most 3650.
func (c Conf) BackupWarnDays() int { return min(c.number("SITREP_BACKUP_WARN", 2), 3650) }

// LogDays is the age in days after which an entry is dropped (SITREP_LOG_DAYS); 0 or a bad value is the default.
func (c Conf) LogDays() int { return c.positive("SITREP_LOG_DAYS", DefaultLogDays, 3650) }

func (c Conf) positive(name string, def, max int) int {
	if n := c.number(name, def); n >= 1 && n <= max {
		return n
	}
	return def
}

// DefaultTUIInterval is how often the dashboard refreshes when nothing says otherwise.
const DefaultTUIInterval = 3 * time.Second

// TUIInterval is the dashboard's refresh interval (SITREP_TUI_INTERVAL): a number of seconds, or a duration such as 500ms, 5s or 1m. Anything
// else, or a value below one second (which the dashboard would raise to one anyway), is the default.
func (c Conf) TUIInterval() time.Duration {
	v := c.Get("SITREP_TUI_INTERVAL")
	if v == "" {
		return DefaultTUIInterval
	}
	if _, err := strconv.Atoi(v); err == nil {
		v += "s"
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < time.Second || d > 24*time.Hour {
		return DefaultTUIInterval
	}
	return d
}

// MaxColors is the longest SITREP_COLORS the dashboard is given.
const MaxColors = 300

// Theme is the name of the dashboard's color theme (SITREP_THEME): lowercase letters and hyphens, or "" for the default. What it names is
// the dashboard's to know; a name it does not have gives the default theme.
func (c Conf) Theme() string {
	v := strings.ToLower(c.Get("SITREP_THEME"))
	if !ValidTheme(v) {
		return ""
	}
	return v
}

// ValidTheme says whether the dashboard would read v as a theme name: lower-case letters and hyphens, at most 20.
func ValidTheme(v string) bool {
	if len(v) > 20 {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r == '-') {
			return false
		}
	}
	return true
}

// ValidColors says whether the dashboard would be given v as the color overrides: at most MaxColors characters of those a list is made of.
func ValidColors(v string) bool {
	if len(v) > MaxColors {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("#=,/- ", r)) {
			return false
		}
	}
	return true
}

// Colors is the dashboard's color overrides (SITREP_COLORS), such as "accent=#ff8800,attn=#400020". Only the characters such a list is made
// of are accepted, and the dashboard reads the entries itself, ignoring each one it cannot use.
func (c Conf) Colors() string {
	v := c.Get("SITREP_COLORS")
	if !ValidColors(v) {
		return ""
	}
	return strings.TrimSpace(v)
}

func (c Conf) number(name string, def int) int {
	v := c.Get(name)
	for _, r := range v {
		if r < '0' || r > '9' {
			return def
		}
	}
	n, err := strconv.Atoi(v)
	if v == "" || err != nil {
		return def
	}
	return n
}

// ansiC reads the inside of $'...' that starts at s[i], writes it to b, and returns the index of the closing quote. It knows the escapes
// that printf %q writes: \n \t \r \a \b \e \f \v, \\ \' \" \?, \xHH, \NNN (octal) and \uHHHH or \UHHHHHHHH.
func ansiC(b *strings.Builder, s string, i int) int {
	for ; i < len(s) && s[i] != '\''; i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch c := s[i]; c {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case 'a':
			b.WriteByte(7)
		case 'b':
			b.WriteByte(8)
		case 'e', 'E':
			b.WriteByte(27)
		case 'f':
			b.WriteByte(12)
		case 'v':
			b.WriteByte(11)
		case 'x', 'u', 'U':
			n := map[byte]int{'x': 2, 'u': 4, 'U': 8}[c]
			j, v := i+1, 0
			for ; j < len(s) && j < i+1+n && isHex(s[j]); j++ {
				v = v*16 + hexVal(s[j])
			}
			if j == i+1 {
				b.WriteByte(c)
			} else if c == 'x' {
				b.WriteByte(byte(v))
				i = j - 1
			} else {
				b.WriteRune(rune(v))
				i = j - 1
			}
		case '0', '1', '2', '3', '4', '5', '6', '7':
			j, v := i, 0
			for ; j < len(s) && j < i+3 && s[j] >= '0' && s[j] <= '7'; j++ {
				v = v*8 + int(s[j]-'0')
			}
			b.WriteByte(byte(v))
			i = j - 1
		default:
			b.WriteByte(c)
		}
	}
	return i
}

func isHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

func hexVal(c byte) int {
	switch {
	case c >= 'a':
		return int(c-'a') + 10
	case c >= 'A':
		return int(c-'A') + 10
	}
	return int(c - '0')
}

// Unquote reads one shell word the way sitrep.conf holds it, without running anything: single quotes, double quotes and backslash escapes
// and $'...' are understood, and variables and commands are left as they are.
func Unquote(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\'':
			j := strings.IndexByte(s[i+1:], '\'')
			if j < 0 {
				b.WriteString(s[i+1:])
				return b.String()
			}
			b.WriteString(s[i+1 : i+1+j])
			i += j + 1
		case c == '$' && i+1 < len(s) && s[i+1] == '\'':
			i = ansiC(&b, s, i+2)
		case c == '"':
			for i++; i < len(s) && s[i] != '"'; i++ {
				if s[i] == '\\' && i+1 < len(s) && strings.IndexByte("\"\\$`", s[i+1]) >= 0 {
					i++
				}
				b.WriteByte(s[i])
			}
		case c == '\\' && i+1 < len(s):
			i++
			b.WriteByte(s[i])
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// readSmall reads a regular file of at most 64 KB. Anything else (a pipe, a huge file, a missing one) reads as empty, so a hook never hangs.
func readSmall(path string) []byte {
	b, err := state.ReadFileFollow(path, 64<<10+1)
	if err != nil || len(b) > 64<<10 {
		return nil
	}
	return b
}

// hudKey names the line that holds the upstream status line.
const hudKey = "SITREP_HUD_CMD"

// ErrMultiline says a command cannot be kept in sitrep.conf, which holds one setting per line.
var ErrMultiline = errors.New("the command has more than one line")

// Quote writes s as one shell word that Unquote reads back: in single quotes, a single quote written as '\”.
func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func (c Conf) store() state.Store { return state.Store{Dir: filepath.Dir(c.File)} }

// write replaces the file with out, through a link when sitrep.conf is one (a dotfiles manager does that), and only when the file still holds
// original, the bytes the new text was made from.
func (c Conf) write(out string, original []byte) error {
	if len(original) == 0 {
		original = nil
	}
	return settings.Write(c.File, settings.Doc(out), original)
}

// DropHUD removes our SITREP_HUD_CMD line. Every other line is the user's and stays; the file goes when nothing else is left.
func (c Conf) DropHUD() error {
	b, err := state.ReadFileFollow(c.File, 64<<10)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(l, hudKey+"=") {
			keep = append(keep, l)
		}
	}
	rest := strings.Join(keep, "\n")
	if strings.TrimSpace(strings.ReplaceAll(rest, "\n", "")) == "" {
		// the file goes only if it still holds what was read: a line the user added in between is theirs
		if again, err := state.ReadFileFollow(c.File, 64<<10); err != nil || !bytes.Equal(again, b) {
			return settings.ErrChanged
		}
		return os.Remove(c.File)
	}
	return c.write(rest, b)
}

// PutHUD saves the upstream status line, replacing any earlier one and keeping the user's own lines.
func (c Conf) PutHUD(cmd string) error {
	if strings.ContainsAny(cmd, "\n\r") {
		return ErrMultiline
	}
	if err := c.DropHUD(); err != nil {
		return err
	}
	b, err := state.ReadFileFollow(c.File, 64<<10)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	body := string(b)
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return c.write(body+hudKey+"="+Quote(cmd)+"\n", b)
}
