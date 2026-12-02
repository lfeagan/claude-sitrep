package live

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/transcript"
)

// A background session runs under Claude's daemon and has no terminal above it. What shows it in a terminal is a client: `claude attach
// <id prefix>`, or `claude --resume <id>`, which hands the conversation to the daemon and then shows it. A resume moves the conversation to
// a new session id and says so at the end of the old transcript, so a resume client names an id that leads to the session by those links.

const maxChain = 8 // links followed from the id a client names

// Proc is one line of `ps -A -o pid=,ppid=,command=`.
type Proc struct {
	PID, PPID int
	Args      []string
}

// ParseProcs reads the output of `ps -A -o pid=,ppid=,command=`.
func ParseProcs(out string) []Proc {
	var procs []Proc
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 == nil && err2 == nil && pid > 0 {
			procs = append(procs, Proc{PID: pid, PPID: ppid, Args: f[2:]})
		}
	}
	return procs
}

// AttachClients finds the `claude attach <prefix>` processes that show the session. The argument is a prefix of the session id; a client
// counts only if it names this session.
func AttachClients(procs []Proc, sessionID string) []int {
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

// resumeTarget is the session id that `claude --resume <id>` (or -r, or --resume=<id>) names, and "" for any other command. A fork
// (`--fork-session`, as `sitrep branch` runs) is a session of its own and shows nothing of the one it names.
func resumeTarget(args []string) string {
	if len(args) < 2 || filepath.Base(args[0]) != "claude" || slices.Contains(args[1:], "--fork-session") {
		return ""
	}
	for i, a := range args[1:] {
		switch {
		case a == "--resume" || a == "-r":
			if i+2 < len(args) {
				return args[i+2]
			}
		case strings.HasPrefix(a, "--resume="):
			return strings.TrimPrefix(a, "--resume=")
		}
	}
	return ""
}

// Clients maps each live background session to the pids of the terminal clients that show it. next gives the session that a resume moved
// a conversation into.
func Clients(procs []Proc, set Set, next func(id string) (string, bool)) map[string][]int {
	bg := map[string]bool{}
	for _, e := range set.Entries {
		if e.Bg {
			bg[string(e.ID)] = true
		}
	}
	out := map[string][]int{}
	for id := range bg {
		if pids := AttachClients(procs, id); len(pids) > 0 {
			out[id] = pids
		}
	}
	for _, p := range procs {
		id := resumeTarget(p.Args)
		for hop := 0; state.SessionID(id) && hop <= maxChain; hop++ {
			if bg[id] && !slices.Contains(out[id], p.PID) {
				out[id] = append(out[id], p.PID)
			}
			var ok bool
			if id, ok = next(id); !ok {
				break
			}
		}
	}
	for _, pids := range out {
		slices.Sort(pids)
	}
	return out
}

// ContinuedIn is the session that a resume moved a conversation into, from the end of the old transcript.
func ContinuedIn(configDir, id string) (string, bool) {
	if !state.SessionID(id) {
		return "", false
	}
	projects, _ := os.ReadDir(filepath.Join(configDir, "projects"))
	for _, p := range projects {
		path := filepath.Join(configDir, "projects", p.Name(), id+".jsonl")
		if !transcript.Valid(path, configDir) {
			continue
		}
		if to, ok := transcript.ContinuedIn(path); ok && state.SessionID(to) {
			return to, true
		}
	}
	return "", false
}

// Next is the session that a conversation went on as: the one a resume moved it into, from the end of the old transcript, and else the one
// that `sitrep adopt` recorded after a /clear (docs/ADOPT-LINK.md), while that record holds. It holds while the old session is not live
// again and its transcript has not been written since the record was, as both happen when the user goes back to the old conversation.
func Next(configDir string, st state.Store, isLive func(id string) bool, id string) (string, bool) {
	if to, ok := ContinuedIn(configDir, id); ok {
		return to, true
	}
	to := st.Continued(state.ID(id))
	if to == "" || (isLive != nil && isLive(id)) {
		return "", false
	}
	link, err := os.Lstat(st.Path(state.ID(id), "continued"))
	if err != nil {
		return "", false
	}
	if tp := transcript.Find(configDir, id); tp != "" {
		if fi, err := os.Lstat(tp); err == nil && fi.ModTime().After(link.ModTime()) {
			return "", false
		}
	}
	return string(to), true
}

// Continues says whether the conversation of from went on, through one or more links that next follows, as to.
func Continues(next func(id string) (string, bool), from, to string) bool {
	id := from
	for hop := 0; hop < maxChain; hop++ {
		var ok bool
		if id, ok = next(id); !ok {
			return false
		}
		if id == to {
			return true
		}
	}
	return false
}
