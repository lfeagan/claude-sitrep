package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/clitest"
)

// A crash leaves sessions that got no SessionEnd: resume --crashed finds them, and leaves the one that was quit.
func TestResumeCrashed(t *testing.T) {
	clitest.GoldenT(t, hookScenario(func(w *hookWorld) {
		for _, sid := range []string{"sess0001", "sess0002", "sess0003"} {
			dir := filepath.Join(w.home, "work", sid)
			os.MkdirAll(dir, 0o700)
			b, _ := json.Marshal(map[string]any{"type": "user", "cwd": dir, "message": map[string]any{"content": "hi"}})
			w.transcript(sid, string(b))
			w.fire(ev(sid, "SessionStart", "source", "startup"))
			w.fire(ev(sid, "UserPromptSubmit", "prompt", "work on "+sid))
		}
		w.fire(ev("sess0002", "Stop"))
		w.fire(ev("sess0003", "SessionEnd", "reason", "prompt_input_exit"))
		// an hour ago, and another session is live, so the registry can be judged
		then := time.Now().Add(-time.Hour)
		for _, sid := range []string{"sess0001", "sess0002", "sess0003"} {
			os.Chtimes(clitest.Path(w.home, "."+sid+".state"), then, then)
		}
		reg := filepath.Join(w.home, ".claude", "sessions")
		os.MkdirAll(reg, 0o700)
		os.WriteFile(filepath.Join(reg, "1.json"), []byte(fmt.Sprintf(`{"pid":%d,"sessionId":"live0009","procStart":"%s"}`, os.Getpid(), procStart(t, os.Getpid()))), 0o600)
		for _, args := range [][]string{{"resume", "--crashed", "--print"}, {"resume", "--crashed", "--print", "--since", "30m"}, {"resume", "sess0003", "--print"}, {"resume", "--crashed", "sess0001"}} {
			w.results = append(w.results, w.sitrep(t, w.home, args...))
		}
		// after a reboot no session is live: the boot time, later than every session's change, is what finds them
		os.Remove(filepath.Join(reg, "1.json"))
		boot := fmt.Sprintf("env:SITREP_BOOT_TIME=%d", time.Now().Add(-time.Minute).Unix())
		w.results = append(w.results, w.sitrep(t, w.home, "resume", "--crashed", "--print"))
		w.results = append(w.results, w.sitrep(t, w.home, boot, "resume", "--crashed", "--print"))
		ls := w.sitrep(t, w.home, boot, "ls", "--json")
		var doc struct {
			Crashed int `json:"crashed"`
		}
		json.Unmarshal([]byte(ls.Stdout), &doc)
		w.results = append(w.results, clitest.Result{Code: ls.Code, Stdout: fmt.Sprintf("crashed=%d\n", doc.Crashed)}) // the rest holds times
	}), goSitrep)
}
