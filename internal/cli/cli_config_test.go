package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/clock"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// runWithEnv runs a command with the given environment variables, in a home that already has a state folder.
func runWithEnv(t *testing.T, home string, env map[string]string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	e := Env{Home: home, Getenv: func(k string) string { return env[k] }, Stdout: &out, Stderr: &errb, Clock: clock.Real{}}
	code := Run(args, e)
	return code, out.String(), errb.String()
}

func confHome(t *testing.T, body string) (home, file string) {
	t.Helper()
	home = t.TempDir()
	st := state.Open(home)
	if err := os.MkdirAll(st.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file = filepath.Join(st.Dir, "sitrep.conf")
	if body != "" {
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return home, file
}

func backups(t *testing.T, file string) int {
	t.Helper()
	m, _ := filepath.Glob(file + ".bak.*")
	return len(m)
}

func TestConfigListShowsEverySettingWithItsSource(t *testing.T) {
	home, _ := confHome(t, "SITREP_QUEUE_ITEMS=3\n")
	code, out, errs := runWithEnv(t, home, map[string]string{"SITREP_LOG": "on"}, "config")
	if code != 0 {
		t.Fatalf("%d %q", code, errs)
	}
	for _, want := range []string{"SITREP_QUEUE_ITEMS  ", "SITREP_DEBOUNCE", "SITREP_SUMMARY_LANG", "how many queue items a listing shows"} {
		if !strings.Contains(out, want) {
			t.Errorf("the list lacks %q:\n%s", want, out)
		}
	}
	line := func(name string) string {
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, name+" ") {
				return l
			}
		}
		return ""
	}
	if l := line("SITREP_QUEUE_ITEMS"); !strings.Contains(l, " 3 ") || !strings.Contains(l, " file ") {
		t.Errorf("the file: %q", l)
	}
	if l := line("SITREP_LOG"); !strings.Contains(l, " on ") || !strings.Contains(l, "environment") {
		t.Errorf("the environment: %q", l)
	}
	if l := line("SITREP_DEBOUNCE"); !strings.Contains(l, " 45 ") || !strings.Contains(l, " default ") {
		t.Errorf("the default: %q", l)
	}
	if strings.Contains(out, "setting.") {
		t.Errorf("a catalog key shows:\n%s", out)
	}
}

func TestConfigListJSON(t *testing.T) {
	home, _ := confHome(t, "SITREP_QUEUE_ITEMS=3\n")
	code, out, _ := run(t, home, "config", "--json")
	var rows []struct{ Name, Value, Source, Default, Kind, File string }
	if code != 0 || json.Unmarshal([]byte(out), &rows) != nil || len(rows) < 20 {
		t.Fatalf("%d %q", code, out)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Name >= rows[i].Name {
			t.Errorf("the list is not in alphabetical order: %s before %s", rows[i-1].Name, rows[i].Name)
		}
	}
	for _, r := range rows {
		if r.Name == "SITREP_QUEUE_ITEMS" && (r.Value != "3" || r.Source != "file" || r.File != "3") {
			t.Errorf("%+v", r)
		}
	}
	if rows[0].Name != "SITREP_ATTN_FADE" || rows[0].Kind != "number" || rows[0].Source != "default" {
		t.Errorf("%+v", rows[0])
	}
}

func TestConfigGet(t *testing.T) {
	home, _ := confHome(t, "SITREP_QUEUE_ITEMS=7 # note\nSITREP_LOG=on\n")
	_, out, _ := run(t, home, "config", "get", "queue_items")
	if !strings.HasPrefix(out, "SITREP_QUEUE_ITEMS: 5 (file)\n") || !strings.Contains(out, `"7 # note"`) {
		t.Errorf("a value that is read as the default says so: %q", out)
	}
	_, out, _ = runWithEnv(t, home, map[string]string{"SITREP_LOG": "off"}, "config", "get", "SITREP_LOG")
	if !strings.HasPrefix(out, "SITREP_LOG: off (environment)\n") || !strings.Contains(out, `beats sitrep.conf, which says "on"`) {
		t.Errorf("the environment: %q", out)
	}
	if code, _, errs := run(t, home, "config", "get", "nothing"); code != 1 || !strings.Contains(errs, `no setting named "nothing"`) {
		t.Errorf("%d %q", code, errs)
	}
	if _, out, _ := run(t, home, "config", "get", "queue"); out != "" {
		t.Errorf("a prefix of a name is not a name: %q", out)
	}
}

func TestConfigSetWritesOneLineAndSavesTheOldFile(t *testing.T) {
	const body = "# mine\r\nOTHER=1\r\nSITREP_QUEUE_ITEMS=9\r\nSITREP_QUEUE_ITEMS=8\r\n\r\n"
	home, file := confHome(t, body)
	code, out, errs := run(t, home, "config", "set", "queue_items", "3")
	if code != 0 || !strings.HasPrefix(out, "SITREP_QUEUE_ITEMS: 9 -> 3 (file)\n") || !strings.Contains(out, "sitrep.conf.bak.") || !strings.Contains(out, "shows at the next call") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	got, _ := os.ReadFile(file)
	if string(got) != "# mine\r\nOTHER=1\r\nSITREP_QUEUE_ITEMS=3\r\n\r\n" {
		t.Errorf("the file is %q", got)
	}
	if backups(t, file) != 1 {
		t.Errorf("one copy of the old file: %d", backups(t, file))
	}
	m, _ := filepath.Glob(file + ".bak.*")
	if old, _ := os.ReadFile(m[0]); string(old) != body {
		t.Errorf("the copy is not the old file: %q", old)
	}
	if fi, _ := os.Stat(m[0]); fi.Mode().Perm() != 0o600 {
		t.Errorf("the copy is %v", fi.Mode())
	}
}

func TestConfigSetToTheSameValueChangesNothing(t *testing.T) {
	home, file := confHome(t, "SITREP_QUEUE_ITEMS=3\n")
	code, out, _ := run(t, home, "config", "set", "queue_items", "3")
	if code != 0 || !strings.Contains(out, "already 3") || backups(t, file) != 0 {
		t.Errorf("%d %q backups %d", code, out, backups(t, file))
	}
	code, out, _ = run(t, home, "config", "unset", "log")
	if code != 0 || !strings.Contains(out, "nothing to remove") || backups(t, file) != 0 {
		t.Errorf("%d %q backups %d", code, out, backups(t, file))
	}
}

func TestConfigDryRunWritesNothingAndTheFlagMayComeLast(t *testing.T) {
	home, file := confHome(t, "SITREP_QUEUE_ITEMS=3\n")
	code, out, _ := run(t, home, "config", "set", "queue_items", "4", "--dry-run")
	if code != 0 || !strings.HasPrefix(out, "would change SITREP_QUEUE_ITEMS: 3 -> 4") {
		t.Errorf("%d %q", code, out)
	}
	code, out, _ = run(t, home, "config", "--dry-run", "unset", "queue_items")
	if code != 0 || !strings.HasPrefix(out, "would change SITREP_QUEUE_ITEMS: 3 -> 5 (default)") {
		t.Errorf("%d %q", code, out)
	}
	if got, _ := os.ReadFile(file); string(got) != "SITREP_QUEUE_ITEMS=3\n" || backups(t, file) != 0 {
		t.Errorf("a dry run wrote: %q, %d copies", got, backups(t, file))
	}
}

func TestConfigRefusesWhatIsNotAValueAndWritesNothing(t *testing.T) {
	home, file := confHome(t, "SITREP_QUEUE_ITEMS=3\n")
	for _, args := range [][]string{
		{"set", "queue_items", "0"}, {"set", "queue_items", "x"}, {"set", "tui_mouse", "yes"}, {"set", "tui_mouse", "1"},
		{"set", "status_lines", "queue,queue"}, {"set", "lang", "it"}, {"set", "queue_items", "3\nSITREP_LOG=on"},
		{"set", "theme", "pastel"}, {"set", "colors", "accent=#fff"}, {"unset", "theme"}, {"set", "hud_cmd", "x"}, {"set", "state_dir", "/tmp"},
	} {
		if code, out, errs := run(t, home, append([]string{"config"}, args...)...); code == 0 || out != "" || errs == "" {
			t.Errorf("%v: %d %q %q", args, code, out, errs)
		}
	}
	if got, _ := os.ReadFile(file); string(got) != "SITREP_QUEUE_ITEMS=3\n" || backups(t, file) != 0 {
		t.Errorf("a refusal wrote: %q, %d copies", got, backups(t, file))
	}
	if _, _, errs := run(t, home, "config", "set", "theme", "pastel"); !strings.Contains(errs, "sitrep colors") {
		t.Errorf("the color tool is named: %q", errs)
	}
}

func TestConfigSetQuotesWhatAShellWouldNotLeaveAlone(t *testing.T) {
	home, file := confHome(t, "")
	run(t, home, "config", "set", "highlight_sgr", "48;5;1")
	run(t, home, "config", "set", "status_lines", "objective,now")
	run(t, home, "config", "set", "tui_mouse", "on")
	got, _ := os.ReadFile(file)
	if string(got) != "SITREP_HIGHLIGHT_SGR='48;5;1'\nSITREP_STATUS_LINES=objective,now\nSITREP_TUI_MOUSE=on\n" {
		t.Errorf("%q", got)
	}
	if _, out, _ := run(t, home, "config", "get", "highlight_sgr"); !strings.HasPrefix(out, "SITREP_HIGHLIGHT_SGR: 48;5;1 (file)") {
		t.Errorf("%q", out)
	}
}

func TestConfigSetSaysWhenTheEnvironmentWinsAndWhenTheDashboardMustRestart(t *testing.T) {
	home, _ := confHome(t, "")
	_, out, _ := runWithEnv(t, home, map[string]string{"SITREP_TUI_MOUSE": "off"}, "config", "set", "tui_mouse", "on")
	if !strings.Contains(out, `SITREP_TUI_MOUSE="off" and wins`) || !strings.Contains(out, "restart it") {
		t.Errorf("%q", out)
	}
}

func TestConfigRefusesWhatItDoesNotKnow(t *testing.T) {
	home, _ := confHome(t, "")
	if code, _, errs := run(t, home, "config", "set", "queue_itms", "3"); code != 1 || !strings.Contains(errs, "no setting named") {
		t.Errorf("%d %q", code, errs)
	}
	if _, _, errs := run(t, home, "config", "set", "queue", "3"); !strings.Contains(errs, "SITREP_QUEUE_ITEMS") {
		t.Errorf("a near name is offered: %q", errs)
	}
	for _, args := range [][]string{{"set", "queue_items"}, {"get"}, {"get", "a", "b"}, {"unset"}, {"list", "x"}, {"--bogus"}, {"frob"}, {"set", "queue_items", "3", "4"}, {"get", "log", "--dry-run"}} {
		if code, _, errs := run(t, home, append([]string{"config"}, args...)...); code == 0 || !strings.Contains(errs, "usage: sitrep config") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
}

func TestConfigAnswersInTheLanguageOnlyWhenSITREPLANGIsSet(t *testing.T) {
	home, _ := confHome(t, "")
	_, out, _ := run(t, home, "config")
	if !strings.Contains(out, "how many queue items a listing shows") {
		t.Errorf("English by default: %q", out)
	}
	_, out, _ = runWithEnv(t, home, map[string]string{"SITREP_LANG": "zh_CN"}, "config")
	if !strings.Contains(out, "列表中显示的队列项数") || strings.Contains(out, "setting.") {
		t.Errorf("Chinese when it is set: %q", out)
	}
}

func TestConfigCompletion(t *testing.T) {
	home, _ := confHome(t, "SITREP_LOG=on\nSITREP_TUI_MOUSE=on\n")
	e := Env{Home: home, Getenv: func(string) string { return "" }}
	ctx := t.Context()
	has := func(got []string, want ...string) bool {
		for _, w := range want {
			if !contains(got, w) {
				return false
			}
		}
		return true
	}
	if got := e.complete(ctx, []string{"config", ""}); !has(got, "get", "set", "unset", "list") || len(got) != 4 {
		t.Errorf("subcommands: %v", got)
	}
	if got := e.complete(ctx, []string{"config", "set", ""}); !has(got, "SITREP_QUEUE_ITEMS", "SITREP_LANG") || contains(got, "SITREP_THEME") || contains(got, "SITREP_HUD_CMD") {
		t.Errorf("names: %v", got)
	}
	if got := e.complete(ctx, []string{"config", "unset", ""}); len(got) != 2 || !has(got, "SITREP_LOG", "SITREP_TUI_MOUSE") {
		t.Errorf("unset offers the names with a line: %v", got)
	}
	if got := e.complete(ctx, []string{"config", "set", "tui_mouse", ""}); len(got) != 2 || !has(got, "on", "off") {
		t.Errorf("a switch: %v", got)
	}
	if got := e.complete(ctx, []string{"config", "set", "SITREP_STATUS_LINES", "objective,"}); len(got) != 3 || !has(got, "objective,now", "objective,progress", "objective,queue") {
		t.Errorf("a list keeps what is typed: %v", got)
	}
	if got := e.complete(ctx, []string{"config", "set", "SITREP_QUEUE_ITEMS", ""}); len(got) != 0 {
		t.Errorf("a number has no candidates: %v", got)
	}
	if got := e.complete(ctx, []string{"config", "set", "SITREP_LANG", ""}); !has(got, "en", "zh-Hans") {
		t.Errorf("languages: %v", got)
	}
	if got := e.complete(ctx, []string{"config", "set", "tui_mouse", "on", ""}); len(got) != 0 {
		t.Errorf("nothing past the value: %v", got)
	}
	if got := e.complete(ctx, []string{"config", "set", "x", "-"}); !has(got, "--dry-run") {
		t.Errorf("flags: %v", got)
	}
	var out bytes.Buffer
	bad := Env{Home: home, Stdout: &out, Stderr: &out, Clock: clock.Real{}, Getenv: func(k string) string {
		if k == "SITREP_STATE_DIR" {
			return "relative/dir"
		}
		return ""
	}}
	if code := Run([]string{"__complete", "config", "unset", ""}, bad); code != 0 || out.Len() != 0 {
		t.Errorf("a bad state folder offers nothing, and says nothing: %d %q", code, out.String())
	}
}

func TestConfigSetToTheSameValueWrittenAnotherWayChangesNothing(t *testing.T) {
	home, file := confHome(t, "SITREP_LOG=1\nSITREP_HIGHLIGHT_SGR=\"48;5;1\"\n")
	for _, args := range [][]string{{"set", "log", "on"}, {"set", "highlight_sgr", "48;5;1"}} {
		code, out, _ := run(t, home, append([]string{"config"}, args...)...)
		if code != 0 || !strings.Contains(out, "nothing changed") || backups(t, file) != 0 {
			t.Errorf("%v: %d %q, %d copies", args, code, out, backups(t, file))
		}
	}
	if got, _ := os.ReadFile(file); string(got) != "SITREP_LOG=1\nSITREP_HIGHLIGHT_SGR=\"48;5;1\"\n" {
		t.Errorf("the file was rewritten: %q", got)
	}
	// the environment wins even when nothing changes, and the person is told
	home, _ = confHome(t, "SITREP_TUI_READONLY=off\n")
	_, out, _ := runWithEnv(t, home, map[string]string{"SITREP_TUI_READONLY": "y"}, "config", "set", "tui_readonly", "off")
	if !strings.Contains(out, "nothing changed") || !strings.Contains(out, `SITREP_TUI_READONLY="y" and wins`) {
		t.Errorf("%q", out)
	}
}

func TestConfigGetDoesNotCallAWordOfASwitchIgnored(t *testing.T) {
	home, _ := confHome(t, "SITREP_LOG=1\nSITREP_TUI_READONLY=yes please\nSITREP_TUI_BELL=maybe\n")
	for name, bad := range map[string]bool{"log": false, "tui_readonly": false, "tui_bell": true} {
		_, out, _ := run(t, home, "config", "get", name)
		if got := strings.Contains(out, "does not read as written"); got != bad {
			t.Errorf("%s: %q", name, out)
		}
	}
}

func TestConfigShowsAValueFromTheFileOrTheEnvironmentWithoutItsControlCharacters(t *testing.T) {
	home, _ := confHome(t, "SITREP_LANG=$'zh\\x1b[31m'\n")
	_, out, _ := runWithEnv(t, home, map[string]string{"SITREP_LANG": "en"}, "config", "get", "lang")
	if strings.ContainsRune(out, 0x1b) {
		t.Errorf("an escape reached the terminal: %q", out)
	}
	_, out, _ = runWithEnv(t, home, map[string]string{"SITREP_LOG": "on\x1b[31m"}, "config", "get", "log")
	if strings.ContainsRune(out, 0x1b) {
		t.Errorf("an escape from the environment reached the terminal: %q", out)
	}
}

func TestConfigSaysWhoWritesTheNamesItDoesNotSet(t *testing.T) {
	home, _ := confHome(t, "")
	_, _, errs := run(t, home, "config", "set", "hud_cmd", "x")
	if !strings.Contains(errs, "sitrep setup") {
		t.Errorf("%q", errs)
	}
	_, _, errs = run(t, home, "config", "get", "SITREP_STATE_DIR")
	if !strings.Contains(errs, "environment only") {
		t.Errorf("%q", errs)
	}
}

func TestConfigAnswersWithWhatTheProgramWillRead(t *testing.T) {
	home, _ := confHome(t, "")
	_, out, _ := run(t, home, "config", "set", "lang", "zh")
	if !strings.HasPrefix(out, "SITREP_LANG: ") || !strings.Contains(out, "-> zh-Hans (file)") {
		t.Errorf("%q", out)
	}
	_, out, _ = run(t, home, "config", "set", "tui_interval", "86400")
	if !strings.Contains(out, "-> 24h0m0s (file)") {
		t.Errorf("%q", out)
	}
}

func TestConfigMakesTheFileAndTheFolderWhenThereIsNone(t *testing.T) {
	home := t.TempDir()
	if code, out, errs := run(t, home, "config", "set", "log", "on"); code != 0 || strings.Contains(out, ".bak") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	file := filepath.Join(state.Open(home).Dir, "sitrep.conf")
	if got, _ := os.ReadFile(file); string(got) != "SITREP_LOG=on\n" || backups(t, file) != 0 {
		t.Errorf("%q, %d copies of an empty file", got, backups(t, file))
	}
	if fi, _ := os.Stat(file); fi.Mode().Perm() != 0o600 {
		t.Errorf("%v", fi.Mode())
	}
}

func TestConfigTakesANegativeNumberAsAValueAndRefusesItByItsRange(t *testing.T) {
	home, _ := confHome(t, "")
	_, _, errs := run(t, home, "config", "set", "queue_items", "-1")
	if !strings.Contains(errs, "a number from 1 to 1000") {
		t.Errorf("%q", errs)
	}
}

func TestConfigShowsNoneForAnEmptyValue(t *testing.T) {
	home, _ := confHome(t, "")
	_, out, _ := run(t, home, "config", "get", "colors")
	if out != "SITREP_COLORS: (none) (default)\n" {
		t.Errorf("%q", out)
	}
}
