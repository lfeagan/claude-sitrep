package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
