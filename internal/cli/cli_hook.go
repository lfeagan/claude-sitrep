package cli

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/hook"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/statusline"
	"github.com/lfeagan/claude-sitrep/internal/update"
	"github.com/lfeagan/claude-sitrep/internal/version"
)

func (e Env) hook() hook.Hook {
	return hook.Hook{Store: e.store(), ConfigDir: e.configDir(), Getenv: e.conf().Get, Clock: e.Clock, Out: e.Stdout, Spawn: e.Spawn, CheckUpdates: e.conf().CheckUpdates(), QueueNudge: e.conf().QueueNudge(), Log: e.log()}
}

// cmdHook handles one hook event from standard input. It never fails: whatever happens, the exit status is 0 and the prompt is not held.
func cmdHook(e Env, args []string) error {
	if e.Getenv("SITREP_SUMMARIZING") != "" {
		return nil // the summarizer's own claude -p fires hooks; this ends the loop
	}
	if e.Stdin != nil && e.Spawn != nil {
		e.hook().Run(e.Stdin)
	}
	return nil
}

// cmdHookSummarize is the detached child the hook starts: sitrep hook-summarize [--wait seconds --nonce n] [--since count] <session id> <transcript>.
func cmdHookSummarize(e Env, args []string) error {
	var o hook.Opts
	for len(args) >= 2 && (args[0] == "--wait" || args[0] == "--since" || args[0] == "--nonce") {
		switch args[0] {
		case "--wait":
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 0 {
				return nil
			}
			o.Wait = n
		case "--nonce":
			o.Nonce = args[1]
		case "--since":
			o.Since = args[1]
		}
		args = args[2:]
	}
	if len(args) == 3 && args[0] == "--" {
		args = args[1:] // an id may look like a flag
	}
	if len(args) != 2 {
		return nil
	}
	z := hook.Summarizer{Hook: e.hook(), Run: e.Runner, Sleep: sleepCtx, Env: os.Environ(), SummaryLang: e.conf().Get("SITREP_SUMMARY_LANG")}
	if n, err := strconv.Atoi(e.Getenv("SITREP_SUMMARIZE_TIMEOUT")); err == nil && n > 0 { // for tests, so that no stub outlives them
		z.Limit = time.Duration(n) * time.Second
	}
	// a kill of this child must reach the claude it started, which has its own process group
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	defer stop()
	z.Do(ctx, state.ID(args[0]), args[1], o)
	return nil
}

// cmdStatusline draws the status line for the session Claude Code describes on standard input.
func cmdStatusline(e Env, args []string) error {
	if e.Getenv("SITREP_RENDERING") != "" {
		return nil // never render ourselves, even if the upstream command points back here
	}
	if e.Stdin == nil {
		return nil
	}
	e.chooseLanguage() // the block is read by a person: SITREP_LANG, else the locale
	l := statusline.Line{Store: e.store(), Conf: e.conf(), Run: e.Runner, Env: os.Environ(), Version: version.Version}
	if e.Clock != nil {
		l.Now = e.Clock.Now
	}
	l.Render(context.Background(), e.Stdin, e.Stdout)
	return nil
}

// cmdUpdateCheck is the detached child the hook starts once a day: it looks for a newer release and records it. It never fails.
func cmdUpdateCheck(e Env, args []string) error {
	if e.Runner != nil && e.conf().CheckUpdates() {
		update.Check(context.Background(), e.Runner, e.store(), e.Clock.Now(), update.Repo, append(os.Environ(), "GIT_TERMINAL_PROMPT=0"))
	}
	return nil
}

// spawnSelf starts this program again with args, detached: a new session, no standard streams, and not waited for.
func spawnSelf(args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// sleepCtx waits for d, or until ctx is done.
func sleepCtx(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
	case <-ctx.Done():
	}
}
