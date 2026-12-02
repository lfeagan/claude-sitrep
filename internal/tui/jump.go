package tui

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

// Jumping to a session means finding the tmux pane that runs it. The session's process id
// comes from sitrep; tmux says which process started each pane, and the pane's shell is an
// ancestor of the session's process.

const (
	jumpTimeout = 3 * time.Second
	maxWalk     = 64 // parents followed from a process, as a guard against a loop
)

// pane is one tmux pane, by tmux's own ids, which are safe to pass back whatever the names are.
type pane struct {
	ID, SessionID, WindowID string
	PID                     int
	TTY                     string
}

var (
	paneRe   = regexp.MustCompile(`^%[0-9]+$`)
	windowRe = regexp.MustCompile(`^@[0-9]+$`)
	sessRe   = regexp.MustCompile(`^\$[0-9]+$`)
)

// listPanesFormat asks tmux for ids only, never for names or indexes.
const listPanesFormat = "#{pane_id} #{pane_pid} #{pane_tty} #{session_id} #{window_id}"

func parsePanes(out string) []pane {
	var panes []pane
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) != 5 {
			continue
		}
		pid, err := strconv.Atoi(f[1])
		if err != nil || pid <= 0 || !paneRe.MatchString(f[0]) || !sessRe.MatchString(f[3]) || !windowRe.MatchString(f[4]) {
			continue
		}
		panes = append(panes, pane{ID: f[0], PID: pid, TTY: f[2], SessionID: f[3], WindowID: f[4]})
	}
	return panes
}

// proc is one line of `ps -A -o pid=,ppid=,command=`.
type proc struct {
	PID, PPID int
	Args      []string
}

func parseProcs(out string) []proc {
	var procs []proc
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 == nil && err2 == nil && pid > 0 {
			procs = append(procs, proc{PID: pid, PPID: ppid, Args: f[2:]})
		}
	}
	return procs
}

// parentMap maps each process to its parent.
func parentMap(procs []proc) map[int]int {
	parents := make(map[int]int, len(procs))
	for _, p := range procs {
		parents[p.PID] = p.PPID
	}
	return parents
}

// attachClients finds the terminal processes `claude attach <prefix>` that show the
// session, for a session that runs in the background with no terminal of its own. The
// argument is a prefix of the session id; a client counts only if it names this session.
func attachClients(procs []proc, sessionID string) []int {
	var pids []int
	for _, p := range procs {
		if len(p.Args) >= 3 && filepath.Base(p.Args[0]) == "claude" && p.Args[1] == "attach" {
			if prefix := p.Args[2]; len(prefix) >= 6 && strings.HasPrefix(sessionID, prefix) {
				pids = append(pids, p.PID)
			}
		}
	}
	return pids
}

// ancestors lists pid and then each parent in turn, stopping at process 1, a loop, or maxWalk.
func ancestors(pid int, parents map[int]int) []int {
	chain := []int{}
	seen := map[int]bool{}
	for len(chain) < maxWalk && pid > 1 && !seen[pid] {
		chain = append(chain, pid)
		seen[pid] = true
		next, ok := parents[pid]
		if !ok {
			break
		}
		pid = next
	}
	return chain
}

// findPane returns the pane whose first process is the closest ancestor of the session.
func findPane(panes []pane, chain []int) (pane, bool) {
	for _, pid := range chain {
		for _, p := range panes {
			if p.PID == pid {
				return p, true
			}
		}
	}
	return pane{}, false
}

// normTTY makes the spellings of a terminal comparable: ttys003, pts/3 and /dev/ttys003.
func normTTY(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || s == "?" || s == "??" || s == "-" {
		return ""
	}
	return "/dev/" + strings.TrimPrefix(s, "/dev/")
}

// paneByTTY is the fallback when the process walk fails: the one pane on the session's
// terminal. More than one, or none, is no answer.
func paneByTTY(panes []pane, tty string) (pane, bool) {
	tty = normTTY(tty)
	var found []pane
	for _, p := range panes {
		if tty != "" && normTTY(p.TTY) == tty {
			found = append(found, p)
		}
	}
	if len(found) == 1 {
		return found[0], true
	}
	return pane{}, false
}

// jumpArgs is the one tmux call: select the window, then the pane, then switch the client, in
// that order so the client lands on the right pane. ";" is tmux's own separator.
func jumpArgs(p pane) []string {
	return []string{"select-window", "-t", p.WindowID, ";", "select-pane", "-t", p.ID, ";", "switch-client", "-t", p.SessionID}
}

// runner runs a command and returns its output; tests replace it.
type runner func(ctx context.Context, name string, args ...string) (string, error)

func realRunner(ctx context.Context, name string, args ...string) (string, error) {
	path, err := exec.LookPath(name) // never the current directory
	if err != nil {
		return "", errors.New(i18n.T("jump.not_installed", "name", name))
	}
	cmd := exec.CommandContext(ctx, path, args...)
	out, errs := &limitedBuffer{max: 1 << 20}, &keepFirst{max: 512}
	cmd.Stdout, cmd.Stderr = out, errs
	cmd.WaitDelay = time.Second
	confine(cmd)
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(clean(firstLine(errs.buf.String()))); msg != "" {
			return "", errors.New(i18n.T("jump.cmd_msg", "name", name, "msg", msg))
		}
		return "", errors.New(i18n.T("jump.cmd_failed", "name", name))
	}
	return out.buf.String(), nil
}

// jumpEnv says which backends a jump may use. A session can run in a different terminal than the dashboard, so the terminal applications do
// not depend on where the dashboard runs: they are tried on macOS, and each looks only at an application that is running.
type jumpEnv struct {
	Tmux            bool // the dashboard runs inside tmux
	Cmux            bool // the dashboard runs inside cmux
	Cmux2           bool // cmux is installed but the dashboard is outside it: cmux refuses a process started outside, so a refusal is no failure
	ITerm, Terminal bool
}

func currentEnv() jumpEnv {
	inCmux := os.Getenv("CMUX_SURFACE_ID") != "" || os.Getenv("CMUX_WORKSPACE_ID") != ""
	_, noCmux := exec.LookPath("cmux")
	return jumpEnv{
		Tmux: os.Getenv("TMUX") != "", Cmux: inCmux, Cmux2: !inCmux && noCmux == nil,
		ITerm: runtime.GOOS == "darwin", Terminal: runtime.GOOS == "darwin",
	}
}

// jump brings the terminal that shows s to the front, through tmux, cmux, iTerm2 or Terminal.app, in that
// order: a pane inside tmux wins over the terminal application around it. The session may run in another
// terminal than the dashboard, so the applications are asked whichever one the dashboard is in. It returns a
// short message for the status bar, and never guesses.
func jump(ctx context.Context, s Session, env jumpEnv, run runner) (string, error) {
	if !env.Tmux && !env.Cmux && !env.Cmux2 && !env.ITerm && !env.Terminal {
		return "", errors.New(i18n.T("jump.nowhere"))
	}
	if s.PID == nil || *s.PID <= 1 {
		return "", errors.New(i18n.T("jump.no_process"))
	}
	ctx, cancel := context.WithTimeout(ctx, jumpTimeout)
	defer cancel()
	snapshot, err := run(ctx, "ps", "-A", "-o", "pid=,ppid=,command=")
	if err != nil {
		return "", err
	}
	procs := parseProcs(snapshot)
	parents := parentMap(procs)
	var cmuxErr error // why cmux could not be asked from outside, to say when nothing else finds the session
	// head is the process whose terminal is looked for: the session, or the client attached to it
	try := func(head int) (bool, error) {
		chains := [][]int{ancestors(head, parents)}
		if env.Tmux {
			if ok, err := jumpTmux(ctx, s, chains, run); err != nil || ok {
				return ok, err
			}
		}
		if env.Cmux {
			if ok, err := jumpCmux(ctx, chains, run); err != nil || ok {
				return ok, err
			}
		}
		if env.Cmux2 && cmuxErr == nil {
			if ok, err := jumpCmux(ctx, chains, run); ok {
				return true, nil
			} else {
				cmuxErr = err
			}
		}
		if env.ITerm || env.Terminal {
			tty := ttyOf(ctx, head, run)
			if env.ITerm {
				if ok, err := jumpApp(ctx, iterm2, tty, run); err != nil || ok {
					return ok, err
				}
			}
			if env.Terminal {
				return jumpApp(ctx, terminalApp, tty, run)
			}
		}
		return false, nil
	}
	// a background session has no terminal of its own, but its process can sit under the terminal that started the daemon, which is
	// the wrong one; only a client attached to it is its terminal, so its own process is not tried
	if !s.Background {
		if ok, err := try(int(*s.PID)); err != nil {
			return "", err
		} else if ok {
			return i18n.T("jump.done", "label", s.Label()), nil
		}
	}
	// a background session is shown by the client attached to it. For a session that is not marked as one, this comes second, so that a
	// look-alike `claude attach` process cannot get in the way of a real match.
	switch clients := attachClients(procs, s.ID); {
	case len(clients) == 1:
		if ok, err := try(clients[0]); err != nil {
			return "", err
		} else if ok {
			return i18n.T("jump.done", "label", s.Label()), nil
		}
	case len(clients) > 1:
		return "", errors.New(i18n.T("jump.several"))
	}
	attach := len(s.ID) >= 8
	short := s.ID
	if attach {
		short = s.ID[:8]
	}
	switch {
	case attach && s.Background:
		return "", errors.New(i18n.T("jump.background", "id", short))
	case attach && cmuxErr != nil:
		return "", errors.New(i18n.T("jump.nopane.attach.cmux", "id", short, "err", cmuxErr.Error()))
	case attach:
		return "", errors.New(i18n.T("jump.nopane.attach", "id", short))
	case cmuxErr != nil:
		return "", errors.New(i18n.T("jump.nopane.cmux", "err", cmuxErr.Error()))
	}
	return "", errors.New(i18n.T("jump.nopane"))
}

// jumpTmux selects the tmux pane that holds one of the chains. ok is false when none does.
func jumpTmux(ctx context.Context, s Session, chains [][]int, run runner) (ok bool, err error) {
	listing, err := run(ctx, "tmux", "list-panes", "-a", "-F", listPanesFormat)
	if err != nil {
		return false, err
	}
	panes := parsePanes(listing)
	var p pane
	for _, chain := range chains {
		if p, ok = findPane(panes, chain); ok {
			break
		}
	}
	if !ok {
		if tty, err := run(ctx, "ps", "-o", "tty=", "-p", strconv.FormatInt(*s.PID, 10)); err == nil {
			p, ok = paneByTTY(panes, tty)
		}
	}
	if !ok {
		return false, nil
	}
	_, err = run(ctx, "tmux", jumpArgs(p)...)
	return err == nil, err
}
