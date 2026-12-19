# Resume -- bringing ended sessions back

Status: built. Pieces 1 to 3 shipped in 1.7.0 and 1.7.1 (`sitrep resume` and `Y`, `tui.OpenTab`, and `R`); piece 4, `--crashed` and the notice, in 1.7.2. Reviewed once as a design. In building: the folder check refuses control and format characters only, for `branch` too, as `--print` quotes a quote or a backslash and no folder reaches a typed line; the detail view of an ended session shows `R resume` in place of `b branch` and no `enter jump`; the registry counts for `live.Crashed` only after `live.Grace`, as for `Dead`, since it lags a start; the count reaches the dashboard as the snapshot's `crashed` field; `--since` takes `d` for days, up to ten years; and the scenario tests set `SITREP_BOOT_TIME`, as their goldens must not depend on when the machine that runs them booted. The review of the code changed: the count and the command share `live.Resumable`, and the notice waits for a free status bar.

## Purpose

When a computer crashes, every Claude Code session dies with it, and bringing them back means opening a tab for every one, changing to the folder it was started in, and finding its id for `claude --resume`, which finds a conversation only from that folder. sitrep already knows each session's id, its name and, through the transcript, its folder. This document adds `sitrep resume` to bring back one session by its id or its name from any folder, a dashboard key that does the same in a new tab, and a way to reopen, in one step, every session that a crash ended.

## Terms

1. Crashed Session -- One that stopped although it never said so: its state word (`live.Word`) is `working` or `waiting`, not `ended`, and no process of it is live (defined under After a Crash).
2. Resume Line -- The command that resumes one session from any shell: `sitrep resume <id>`, with the path of the program that setup installs (`~/.claude/sitrep/bin/sitrep`) when there is one and a shell reads it in one way, and else `sitrep` on the PATH, as a copy is pasted after a plugin update may have removed the running program. It holds the program and the id and nothing else, never the folder.

## What Exists

1. `Y` copies `claude --resume <id>`, which fails in any folder but the session's own.
2. `sitrep branch` (`internal/cli/cli_branch.go`) resolves an id, a prefix or an alias, follows the conversation to its newest id, finds the transcript, takes the folder from its `cwd` field (`transcript.Cwd`), and runs `claude` there by `syscall.Exec`. Resume is the same command with neither `--fork-session` nor the Pending Record.
3. `b` (`internal/tui/branch.go`) opens a tab in tmux, cmux or iTerm2 and types a line of sitrep into its shell, with refusals, and a copy when no tab can be opened.
4. SessionEnd sets `ended` whatever its reason (`hook.go:189`), so a `/clear` or a quit leaves `ended`. The only other words are `working`, `waiting` and `-`. No word but `ended` means that a session was closed on purpose.

## The Command

`sitrep resume <id> [--print]` resumes one session in the terminal it is run in, as follows:

1. It resolves `<id>` (an id, a prefix or an alias) with `Store.Resolve`, and follows `live.ContinuedIn` to the newest id, at most eight steps. It does not follow an adopt link (`live.Next` does): a `/clear` starts a new conversation, and `resume <old id>` means the old one. The inbox, and a session without `notes`, are refused.
2. It refuses the id it reached when that one is live in the registry, and names it: a second process on one conversation would write the same transcript twice.
3. It finds the transcript and the folder as `branch` does, and refuses when either is missing. It refuses a folder with a control or format character, or a line separator, which `--print` and the message would show as other bytes (invariant 1). The refusal shows the folder through `textsafe.Clean`.
4. It refuses unless standard input and output are a terminal (`Interactive`), and points to `--print`, for the reason `branch` gives. It checks that `claude` is on the PATH (`FindClaude`).
5. It runs `claude --resume <id>` from the folder, by `exec.LookPath` and `syscall.Exec`, behind the seam that `branch` uses; `exec_other.go` says "resume" or "branch" by its caller.
6. `--print` prints `cd <folder> && claude --resume <id>`, with the folder quoted as `branch --print` quotes it, and starts nothing.

`resume` writes nothing in the state folder. The SessionStart of the resumed session logs it (`hook.go:398`), so the command adds no history entry. The common code of `branch` and `resume` (resolve and follow, the transcript, the folder and its checks, the exec) moves into one function.

## The Copy

`Y` copies the Resume Line, not `claude --resume <id>`, so a paste works in any folder, on the tabs and in the detail view. It copies it for a live session too, as the user may want it later, and `sitrep resume` refuses at that time if the session still runs. This changes `copy_test.go`, the `what_command` text in every catalog, the `?` help, `docs/KEYS.md` and the four `docs/I18N-*.md` files that name the copy.

## One Session From the Dashboard

`R` on an ended session asks `resume <name> in a new tab? y/n`, and `y` opens a tab running the Resume Line. `R` may reopen any ended session, also one that was closed on purpose, as the user picked it. It follows `b` in everything else: tmux or cmux when the dashboard runs inside one, then iTerm2; in read-only mode or where no tab can be opened, it copies the line and says why; `maybeOpened` and `halfOpened` are treated as `b` treats them. On a running session it refuses (`<name> is running; enter jumps to it`).

The tab opens beside the dashboard's own, in the dashboard's workspace, as the ended session has no terminal. `internal/tui` exports one function, `OpenTab(ctx, pid, line)`, which finds the place from a pid and its ancestors as `openBranch` finds a session's (tmux and cmux know the shell; iTerm2 goes by its tty), and `openBranch` calls it. `R` and the command pass their own pid. The jump code it needs (`runner`, `parseProcs`, `ancestors`, the cmux and iTerm2 helpers) stays where it is. `internal/cli` imports `tui` already.

`docs/KEYS.md` lists `R` in its table and in rule 16. In a tmux popup (`--quit-on-jump`) no pane holds the dashboard, so `R` finds no place there and copies the command; like `b`, a dashboard run with `--quit-on-jump` quits after a tab has opened. The question, the refusal and the copy's reason are catalog keys, in `en.json` and every catalog.

## After a Crash

`sitrep resume --crashed [--since <duration>] [--print] [-y]` reopens every Crashed Session. It reads the session folders itself (`Store.Sessions`, `live.Word`, `live.Changed`), not the snapshot, which shows no session older than a day (`snapshot.Window`) and calls every dead one `ended`. A session is crashed when all of the following hold:

1. Its word is `working` or `waiting`.
2. It changed within `--since` (a flag, default `24h`), so a crash on Friday found on Monday needs `--since 4d`.
3. It is not in the registry, and either the registry is readable (`Set.OK`) or the session last changed before the system booted. The second test is needed because `Registry.Read` counts the registry as readable only when one session is live (`live.go:197`), and right after a reboot none is. The boot time comes from `sysctl kern.boottime` on macOS (`golang.org/x/sys/unix`, already a dependency) and `btime` in `/proc/stat` on Linux, behind a seam for tests; where it cannot be read, only the first test counts.
4. It has a transcript, and its transcript ends in no `continued-in` line (`live.Resumable`). A session that a resume moved on is left out, as its successor is listed when it crashed too. The listing's `crashed` count asks the same, so the dashboard's number is the command's.

The command works as follows:

1. It lists them, one line each with the name, the folder (`textsafe.Clean`) and how long ago each stopped, and asks `open N tabs? y/n`. `-y` answers yes. Without `-y` or `--print` it needs a terminal, and refuses as `resume` does.
2. `--print` prints one `resume --print` line for each and opens nothing; when there is none, it says so on standard error, so that standard output holds only lines to run.
3. On yes, it opens one tab for each with `tui.OpenTab` and its own pid. tmux and cmux put each new tab right after the caller's, so opening the oldest first leaves the newest next to the current tab. iTerm2 adds each at the end, so there the order is the opposite.
4. It prints one line for each session: opened; may have opened (a terminal that did not answer in time); opened without its line (a tab was made, but the command could not be typed into it); or not opened. Each but the first carries the `cd … && claude --resume …` line for pasting. These lines are English (AGENTS.md), so the tab code's own words, which come from the catalog, are not printed.
5. Outside tmux, cmux and iTerm2 it opens nothing and says to use `--print`.

A session becomes live within seconds of its tab opening. A second run before then lists it again; the list shows that, and the question stops it.

In the dashboard, when at least one Crashed Session changed within a day, the status bar says once, after the splash, `3 sessions stopped without ending; sitrep resume --crashed reopens them`, from `i18n.N` with a form for each plural category. The dashboard does not open them itself in this round (see Open Questions).

## Decisions

1. **Background sessions are not special.** One that died in the crash comes back in a tab like any other, and the user may send it to the background again with `/exit`.
2. **The workspace is the current one.** cmux's window, workspace and surface ids do not survive its restart, and sitrep keeps none, so the old layout cannot be restored. Every tab opens in the workspace of the terminal or dashboard that asked.
3. **Crash, not age.** `--crashed` reopens only sessions that never said `ended`, and `--since` keeps one from weeks ago out of the list. `R` is the way to reopen a session that was closed on purpose.
4. **Nothing opens unasked.** The command lists and asks, and the dashboard only says that sessions can be reopened.

## Open Questions

1. **Does a resume keep the id?** `cli_branch.go:70` says a resume moves the conversation to a new id, and a resume into a background session did (`docs/ADOPT-LINK.md`). If an interactive resume does too, the name, the queue and the pinned Objective stay on the old id, and the user has to run `sitrep adopt`. Building must check this first with a throwaway session. If the id moves, the hook, on SessionStart with the source `resume`, should adopt from the session that the old transcript's `continued-in` names; that would be its own piece, and `--crashed` already skips the old id by point 4.
2. **Does closing a tab send SessionEnd?** If a tab closed with its window (SIGHUP) never reaches the hook, such a session counts as crashed, and `--crashed` lists it. The list and the question cover it. Building should check it.
3. **A crash of the terminal only.** When cmux crashes and the computer does not, no session is live and the boot time is older than all of them, so nothing counts as crashed until one `claude` runs. Running one first is the way around it; a flag that trusts an empty registry is possible if this comes up.
4. **Bulk from the dashboard.** A question answers only `y`, `n` and `esc` (KEYS.md rule 13), so `R` cannot offer "this one or all four". A later round could add a list like `m`'s, of the Crashed Sessions, each checked.
5. **Many sessions at once.** Ten `claude` processes starting together each read a transcript and fire SessionStart; the summarizer runs only where an Objective is missing. A short pause between tabs is cheap if this is a problem.

## Tests

1. `sitrep resume`: the command line and the folder, an alias, a prefix, a resumed id followed to the newest, an adopt link not followed, and refusals: a live session (after following), the inbox, no notes, no transcript, a missing folder, a folder with a quote or a control character, no terminal, no `claude`. `--print` quotes the folder.
2. The Crashed Session rule, with a fake registry and boot time: a `waiting` session in an empty registry that changed before the boot is one, and after the boot is not; with a live session elsewhere it is one; `ended`, live, older than `--since`, and one without a transcript are not; one that `continued-in` leads from is replaced by its successor once.
3. `tui.OpenTab`, with the fake `cmux`, `tmux` and `ps` that the `b` tests use: a tab beside the caller, and the order of several.
4. `R`: the question, a tab, the copy in read-only mode and with no terminal, and the refusal on a running session. The notice, and no key in its text (`hint.`). `Y` copies the Resume Line.
5. A scenario in `internal/cli` with a golden file for `resume --crashed --print`, after a run whose sessions never got SessionEnd.

## Pieces

1. `sitrep resume <id>`, the shared function with `branch`, and `Y` copying the Resume Line.
2. `tui.OpenTab`, with `openBranch` calling it and no change in behavior.
3. `R` in the dashboard.
4. `sitrep resume --crashed`, the boot time, and the notice in the dashboard.

Each piece updates `docs/KEYS.md`, the `?` help and the footers where it adds a key; the usage and the list of commands in `internal/cli/help.go`; the completion (`completion.go`, with its flags, the id as the first word and no inbox); every catalog where it adds words; and bumps `version` in `.claude-plugin/plugin.json`.
