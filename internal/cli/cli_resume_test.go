package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/runner"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/tui"
)

func TestResumeRunsClaudeInTheSessionsFolder(t *testing.T) {
	home, work, _ := branchHome(t)
	var calls []execCall
	code, _, errs := runEnv(t, branchEnv(home, &calls), "resume", "mom")
	if code != 0 || len(calls) != 1 {
		t.Fatalf("resume: %d %q %v", code, errs, calls)
	}
	if c := calls[0]; c.dir != work || strings.Join(c.args, " ") != "--resume "+momID {
		t.Errorf("ran %q in %q", c.args, c.dir)
	}
	if !strings.Contains(errs, "resuming mom in "+work) {
		t.Errorf("stderr %q", errs)
	}
}

func TestResumeFollowsAResumeButNotAnAdopt(t *testing.T) {
	home, work, st := branchHome(t)
	st.WriteFile(st.Path(newer, "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, newer, `{"type":"user","cwd":"`+work+`"}`)
	writeTranscript(t, home, momID, `{"type":"user","cwd":"/old"}`, `{"type":"continued-in","continuedInSessionId":"`+newer+`"}`)
	var calls []execCall
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "resume", "mom"); code != 0 || len(calls) != 1 || calls[0].args[1] != newer {
		t.Fatalf("a resumed session is followed to its newest id: %d %q %v", code, errs, calls)
	}

	// an adopt link leads to the conversation a /clear started, which is another one
	home, work, st = branchHome(t)
	st.WriteFile(st.Path(newer, "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, newer, `{"type":"user","cwd":"`+work+`"}`)
	st.WriteFile(st.Path(momID, "state"), []byte("ended\n"))
	if code, out, errs := runAs(t, home, newer, "adopt", "c5d0"); code != 0 || !strings.Contains(out, "linked c5d0") {
		t.Fatal(out, errs)
	}
	calls = nil
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "branch", "c5d0"); code != 0 || len(calls) != 1 || calls[0].args[1] != newer {
		t.Fatalf("branch follows the adopt link: %d %q %v", code, errs, calls)
	}
	calls = nil
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "resume", "c5d0"); code != 0 || len(calls) != 1 || calls[0].args[1] != momID {
		t.Errorf("an adopt link is not followed: %d %q %v", code, errs, calls)
	}
}

func TestResumeRefusals(t *testing.T) {
	home, work, st := branchHome(t)
	st.WriteFile(st.Path("nohist", "notes"), []byte("Objective: x\n"))
	st.WriteFile(st.Path("gone0000", "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, "gone0000", `{"type":"user","cwd":"`+filepath.Join(work, "missing")+`"}`)
	odd := filepath.Join(work, "a\x1b[2Jb")
	if err := os.Mkdir(odd, 0o700); err != nil {
		t.Fatal(err)
	}
	st.WriteFile(st.Path("odd00000", "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, "odd00000", `{"type":"user","cwd":"`+strings.ReplaceAll(odd, "\x1b", `\u001b`)+`"}`)
	st.WriteFile(st.Path("live0000", "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, "live0000", `{"type":"user","cwd":"`+work+`"}`)
	reg := filepath.Join(home, ".claude", "sessions")
	os.MkdirAll(reg, 0o700)
	st.WriteFile(st.Path("livegone", "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, "livegone", `{"type":"user","cwd":"`+filepath.Join(work, "missing")+`"}`)
	live := func(name, id string) {
		os.WriteFile(filepath.Join(reg, name), []byte(fmt.Sprintf(`{"pid":%d,"sessionId":"%s","procStart":"%s"}`, os.Getpid(), id, procStart(t, os.Getpid()))), 0o600)
	}
	live("1.json", "live0000")
	live("2.json", "livegone")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"resume"}, "usage: sitrep resume"},
		{[]string{"resume", "mom", "gone"}, "usage: sitrep resume"},
		{[]string{"resume", "--bogus", "mom"}, "usage: sitrep resume"},
		{[]string{"resume", "inbox"}, "inbox is no session to resume"},
		{[]string{"resume", "nope"}, "nope"},
		{[]string{"resume", "nohist"}, "no transcript"},
		{[]string{"resume", "gone"}, "folder of gone is gone"},
		{[]string{"resume", "odd"}, "a terminal would misread"},
		{[]string{"resume", "live0"}, "is running"},
		{[]string{"resume", "live0", "--print"}, "is running"},
		{[]string{"resume", "livegone"}, "is running"},
		{[]string{"resume", "-"}, "usage: sitrep resume"},
	} {
		var calls []execCall
		code, _, errs := runEnv(t, branchEnv(home, &calls), c.args...)
		if code == 0 || !strings.Contains(errs, c.want) || len(calls) != 0 || strings.Contains(errs, "\x1b") {
			t.Errorf("%v: %d %q %v", c.args, code, errs, calls)
		}
	}
	if code, _, errs := run(t, home, "resume", "mom"); code != 1 || !strings.Contains(errs, "--print") {
		t.Errorf("without a terminal: %d %q", code, errs)
	}
	env := branchEnv(home, new([]execCall))
	env.FindClaude = func() error { return exec.ErrNotFound }
	if code, _, errs := runEnv(t, env, "resume", "mom"); code != 1 || !strings.Contains(errs, "claude is not on the PATH") {
		t.Errorf("without claude: %d %q", code, errs)
	}
}

func TestResumeRefusesWhatItReachesByFollowing(t *testing.T) {
	// mom went on as newer, which sitrep has not seen
	home, _, _ := branchHome(t)
	writeTranscript(t, home, momID, `{"type":"user","cwd":"/old"}`, `{"type":"continued-in","continuedInSessionId":"`+newer+`"}`)
	var calls []execCall
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "resume", "mom"); code != 1 || !strings.Contains(errs, "has not seen dfc0 yet; it can be resumed after its first prompt") || len(calls) != 0 {
		t.Errorf("unseen: %d %q", code, errs)
	}

	// mom went on as newer, which runs: the check is of newer, not of the word typed
	home, work, st := branchHome(t)
	st.WriteFile(st.Path(newer, "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, newer, `{"type":"user","cwd":"`+work+`"}`)
	writeTranscript(t, home, momID, `{"type":"user","cwd":"/old"}`, `{"type":"continued-in","continuedInSessionId":"`+newer+`"}`)
	reg := filepath.Join(home, ".claude", "sessions")
	os.MkdirAll(reg, 0o700)
	os.WriteFile(filepath.Join(reg, "1.json"), []byte(fmt.Sprintf(`{"pid":%d,"sessionId":"%s","procStart":"%s"}`, os.Getpid(), newer, procStart(t, os.Getpid()))), 0o600)
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "resume", "mom"); code != 1 || !strings.Contains(errs, "dfc0 is running") || len(calls) != 0 {
		t.Errorf("running after following: %d %q", code, errs)
	}
}

func TestResumeTakesPrintTwice(t *testing.T) {
	home, work, _ := branchHome(t)
	if code, out, errs := run(t, home, "resume", "--print", "mom", "--print"); code != 0 || out != "cd "+shellQuote(work)+" && claude --resume "+momID+"\n" {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

func TestResumePrintQuotesTheFolder(t *testing.T) {
	home, _, st := branchHome(t)
	work := filepath.Join(t.TempDir(), "it's $(x)")
	if err := os.Mkdir(work, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTranscript(t, home, momID, `{"type":"user","cwd":"`+work+`"}`)
	code, out, errs := run(t, home, "resume", "mom", "--print")
	if want := "cd " + shellQuote(work) + " && claude --resume " + momID + "\n"; code != 0 || out != want {
		t.Fatalf("%d %q %q, want %q", code, out, errs, want)
	}
	if entries, _ := os.ReadDir(st.BranchesDir()); len(entries) != 0 {
		t.Errorf("resume left a record: %v", entries)
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	got, err := exec.Command(sh, "-c", strings.Replace(out, "&& claude --resume", "&& pwd; :", 1)).Output()
	if err != nil || strings.TrimSpace(string(got)) != work {
		t.Errorf("sh went to %q %v", got, err)
	}
}

// crashHome is a state folder after a reboot ten minutes ago, with an empty registry: one (aaaa) and bbbb stopped mid-work, cccc was quit,
// dddd stopped three days ago, eeee has no transcript, ffff was resumed as gggg before the crash, and hhhh started after the boot.
func crashHome(t *testing.T) (home string, boot time.Time) {
	t.Helper()
	home, now := t.TempDir(), time.Now()
	st := state.Open(home)
	add := func(id, word string, ago time.Duration, lines ...string) {
		st.WriteFile(st.Path(state.ID(id), "notes"), []byte("Objective: x\n"))
		st.WriteFile(st.Path(state.ID(id), "state"), []byte(word+"\n"))
		at := now.Add(-ago)
		os.Chtimes(st.Path(state.ID(id), "state"), at, at)
		if len(lines) > 0 {
			writeTranscript(t, home, id, lines...)
		}
	}
	dir := func(name string) string {
		d := filepath.Join(home, "work", name)
		os.MkdirAll(d, 0o700)
		return `{"type":"user","cwd":"` + d + `"}`
	}
	add("aaaa0001", "working", 2*time.Hour, dir("a"))
	add("bbbb0002", "waiting", time.Hour, dir("b"))
	add("cccc0003", "ended", time.Hour, dir("c"))
	add("dddd0004", "waiting", 72*time.Hour, dir("d"))
	add("eeee0005", "waiting", 50*time.Minute)
	add("ffff0006", "waiting", 40*time.Minute, dir("f"), `{"type":"continued-in","continuedInSessionId":"gggg0007"}`)
	add("gggg0007", "waiting", 30*time.Minute, dir("f"))
	add("hhhh0008", "waiting", time.Minute, dir("h"))
	if code, _, errs := run(t, home, "alias", "aaaa", "one"); code != 0 {
		t.Fatal(errs)
	}
	return home, now.Add(-10 * time.Minute)
}

type tabCall struct {
	pid  int
	line string
}

// crashEnv answers answer on the terminal (none when it is ""), and opens tabs by calling open.
func crashEnv(home string, boot time.Time, answer string, tabs *[]tabCall, open func(n int) error) Env {
	e := Env{Home: home, Runner: runner.Exec{}, BootTime: func() (time.Time, bool) { return boot, true }, PID: func() int { return 4242 },
		ResumeLine: func(id string) string { return "sitrep resume " + id },
		OpenTab: func(_ context.Context, pid int, line string) error {
			*tabs = append(*tabs, tabCall{pid, line})
			if open != nil {
				return open(len(*tabs))
			}
			return nil
		}}
	if answer != "" {
		e.TTY = func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(answer)), nil }
	}
	return e
}

func TestResumeCrashedPrintsALineForEachOldestFirst(t *testing.T) {
	home, boot := crashHome(t)
	var tabs []tabCall
	code, out, errs := runEnv(t, crashEnv(home, boot, "", &tabs, nil), "resume", "--crashed", "--print")
	want := "cd " + filepath.Join(home, "work", "a") + " && claude --resume aaaa0001\n" +
		"cd " + filepath.Join(home, "work", "b") + " && claude --resume bbbb0002\n" +
		"cd " + filepath.Join(home, "work", "f") + " && claude --resume gggg0007\n"
	if code != 0 || out != want || len(tabs) != 0 {
		t.Errorf("%d\n%s\nwant\n%s", code, out, want)
	}
	if errs != "" {
		t.Errorf("stderr %q", errs)
	}
	// a longer window takes the one from three days ago too, first
	if _, out, _ = runEnv(t, crashEnv(home, boot, "", &tabs, nil), "resume", "--crashed", "--print", "--since", "4d"); !strings.HasPrefix(out, "cd "+filepath.Join(home, "work", "d")) {
		t.Errorf("--since 4d: %q", out)
	}
}

func TestResumeCrashedAsksAndOpensATabForEach(t *testing.T) {
	home, boot := crashHome(t)
	var tabs []tabCall
	code, out, errs := runEnv(t, crashEnv(home, boot, "y\n", &tabs, nil), "resume", "--crashed")
	if code != 0 || !strings.Contains(errs, "Open 3 tab(s) to resume them? [y/N]") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	want := []tabCall{{4242, "sitrep resume aaaa0001"}, {4242, "sitrep resume bbbb0002"}, {4242, "sitrep resume gggg0007"}}
	if fmt.Sprint(tabs) != fmt.Sprint(want) {
		t.Errorf("tabs %v", tabs)
	}
	for _, w := range []string{"Stopped without ending:", "one  " + filepath.Join(home, "work", "a") + "  stopped 2h ago", "opened one\n", "opened gggg\n"} {
		if !strings.Contains(out, w) {
			t.Errorf("out lacks %q:\n%s", w, out)
		}
	}
	for _, not := range []string{"cccc", "dddd", "eeee", "ffff", "hhhh"} {
		if strings.Contains(out, not) {
			t.Errorf("out names %s:\n%s", not, out)
		}
	}

	tabs = nil
	if code, _, _ := runEnv(t, crashEnv(home, boot, "n\n", &tabs, nil), "resume", "--crashed"); code != 0 || len(tabs) != 0 {
		t.Errorf("n opens nothing: %d %v", code, tabs)
	}
	if code, _, errs := runEnv(t, crashEnv(home, boot, "", &tabs, nil), "resume", "--crashed"); code != 1 || !strings.Contains(errs, "use -y, or --print") || len(tabs) != 0 {
		t.Errorf("no terminal: %d %q", code, errs)
	}
	if code, _, _ := runEnv(t, crashEnv(home, boot, "", &tabs, nil), "resume", "--crashed", "-y"); code != 0 || len(tabs) != 3 {
		t.Errorf("-y: %d %v", code, tabs)
	}
}

func TestResumeCrashedSaysWhatDidNotOpen(t *testing.T) {
	home, boot := crashHome(t)
	var tabs []tabCall
	// no terminal shows this one: nothing more is tried
	code, _, errs := runEnv(t, crashEnv(home, boot, "", &tabs, func(int) error { return tui.ErrNoPlace }), "resume", "--crashed", "-y")
	if code != 1 || !strings.Contains(errs, "--print") || len(tabs) != 1 {
		t.Errorf("no place: %d %q %v", code, errs, tabs)
	}
	tabs = nil
	_, out, _ := runEnv(t, crashEnv(home, boot, "", &tabs, func(n int) error {
		switch n {
		case 2:
			return errors.New("cmux said no")
		case 3:
			return tui.MaybeOpenedFor("cmux")
		}
		return nil
	}), "resume", "--crashed", "-y")
	for _, w := range []string{"opened one\n", "not opened bbbb; run in a terminal: cd " + filepath.Join(home, "work", "b") + " && claude --resume bbbb0002\n", "gggg may have opened in a tab; look before you run: cd "} {
		if !strings.Contains(out, w) {
			t.Errorf("out lacks %q:\n%s", w, out)
		}
	}
}

func TestResumeCrashedNeedsTheBootTimeAfterAReboot(t *testing.T) {
	home, _ := crashHome(t)
	var tabs []tabCall
	e := crashEnv(home, time.Time{}, "", &tabs, nil)
	e.BootTime = func() (time.Time, bool) { return time.Time{}, false }
	if code, out, errs := runEnv(t, e, "resume", "--crashed", "--print"); code != 0 || out != "" || errs != "No session stopped without ending in the last 24h.\n" {
		t.Errorf("--print keeps standard output for lines to run: %d %q %q", code, out, errs)
	}
	if code, out, _ := runEnv(t, e, "resume", "--crashed"); code != 0 || out != "No session stopped without ending in the last 24h.\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestParseSince(t *testing.T) {
	for in, want := range map[string]time.Duration{"24h": 24 * time.Hour, "90m": 90 * time.Minute, "4d": 96 * time.Hour, "1.5d": 36 * time.Hour} {
		if got, err := parseSince(in); err != nil || got != want {
			t.Errorf("%q: %v %v", in, got, err)
		}
	}
}

func TestResumeUsage(t *testing.T) {
	home, _, _ := branchHome(t)
	for _, args := range [][]string{{"resume", "--crashed", "mom"}, {"resume", "--crashed", "--since"}, {"resume", "--crashed", "--since", "soon"}, {"resume", "--crashed", "--since", "-1h"}, {"resume", "--crashed", "--since", "-1d"}, {"resume", "--crashed", "--since", "0d"}, {"resume", "--crashed", "--since", "1000000d"}, {"resume", "--crashed", "--since", "200000h"}, {"resume", "--crashed", "--yes"}, {"resume", "mom", "-y"}, {"resume", "mom", "--since", "1h"}} {
		if code, _, errs := run(t, home, args...); code != 1 || !strings.Contains(errs, "usage: sitrep resume") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
}

func TestResumeCrashedSaysWhenATabOpenedWithoutItsLine(t *testing.T) {
	home, boot := crashHome(t)
	var tabs []tabCall
	_, out, _ := runEnv(t, crashEnv(home, boot, "", &tabs, func(n int) error {
		if n == 1 {
			return tui.HalfOpenedFor(errors.New("gave no pane"))
		}
		return nil
	}), "resume", "--crashed", "-y")
	if !strings.Contains(out, "a tab opened for one, but the command could not be typed into it; run there: cd "+filepath.Join(home, "work", "a")) || !strings.Contains(out, "opened bbbb\n") {
		t.Errorf("out:\n%s", out)
	}
}

// With a session live in the registry, the registry is judged: a live session, one inside the grace, and one whose successor runs are left out.
func TestResumeCrashedWithALiveRegistry(t *testing.T) {
	home, _ := crashHome(t)
	st := state.Open(home)
	st.WriteFile(st.Path("iiii0009", "state"), []byte("waiting\n")) // changed just now: the registry may not show it yet
	st.WriteFile(st.Path("iiii0009", "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, "iiii0009", `{"type":"user","cwd":"`+filepath.Join(home, "work", "a")+`"}`)
	reg := filepath.Join(home, ".claude", "sessions")
	os.MkdirAll(reg, 0o700)
	for i, id := range []string{"bbbb0002", "gggg0007"} {
		os.WriteFile(filepath.Join(reg, fmt.Sprintf("%d.json", i)), []byte(fmt.Sprintf(`{"pid":%d,"sessionId":"%s","procStart":"%s"}`, os.Getpid(), id, procStart(t, os.Getpid()))), 0o600)
	}
	var tabs []tabCall
	e := crashEnv(home, time.Time{}, "", &tabs, nil)
	e.BootTime = func() (time.Time, bool) { return time.Time{}, false }
	code, out, errs := runEnv(t, e, "resume", "--crashed", "--print", "--since", "4d")
	want := "cd " + filepath.Join(home, "work", "d") + " && claude --resume dddd0004\n" +
		"cd " + filepath.Join(home, "work", "a") + " && claude --resume aaaa0001\n" // hhhh and iiii changed inside the grace
	if code != 0 || out != want {
		t.Errorf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
}
