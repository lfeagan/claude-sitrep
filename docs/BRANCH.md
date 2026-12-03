# Branches -- a side session that starts from where you are

Status: phases 1 and 2 are built (1.6.0). Phase 2 is `sitrep report`, the `report` skill and the parent in a Branch's status line. Phase 1: `sitrep branch`, the record of the parent, the liveness fix, the listing and `adopt`. Phase 3 is built for cmux: `b` (1.6.0) and opening the Branch in a tab beside its parent (1.6.0); tmux and the terminal applications are not. A review of the code added: a `branches` folder that is a link is never read or pruned through; the ID column is wide enough for the deepest Branch; an untitled Branch that is resumed before its first prompt is not seeded from its parent; `sitrep branch` refuses a parent that sitrep has not seen, as the hook would drop the link; `--print` quotes a word that zsh would expand; and `adopt` never makes a loop of parents, and says when it keeps a link. Changes from the review of the design: the link to the parent is a pending record that `sitrep branch` writes, not an environment variable; a link follows the parent through a resume or an adopt; a fork is not taken for a client of its parent; the folder comes from the transcript, not the `cwd` file; the Branch's Objective is the user's topic or nothing, with "Branch of" drawn from the catalog; the command refuses to run without a terminal and quotes what `--print` prints; `--read-only` became `--plan`; and the Report names the Branch by a longer id and is read as data.

## Purpose

While working in a session you often want to ask a question that leads somewhere else: a rabbit hole, a read-only look around, an idea to try. Asking it in the session fills its context with the detour. Starting a new session loses everything the first one knows. A Branch is the middle way, much like a git branch: a new session that starts with the parent's whole conversation, goes its own way, and never writes back into the parent unless you ask it to. This document adds `sitrep branch` to start one, a record of which session it came from, and a way for it to report back to its parent through the parent's queue.

## Terms

1. Branch -- A session that Claude Code made with `claude --resume <parent> --fork-session`. It has its own id and a copy of the parent's conversation up to the fork.
2. Parent -- The session a Branch was forked from. It is not changed by the fork.
3. Report -- A short text the Branch writes when it is done, which reaches the parent as an item in its queue.

## What Claude Code Gives Us

Claude Code 2.1.296 already forks: `--resume <id> --fork-session` starts a new session id with the old conversation, and the old session is untouched. A forked subagent (the `fork` agent type) is not the same thing: it runs alone and returns one report, and the user cannot talk to it. A Branch is for the conversation the user wants to steer. What Claude Code does not give us is any memory of the relation: nothing says that a session is a fork, or of what, and nothing carries a result back. That is the part sitrep adds.

On 2026-12-02 two forks of throwaway sessions, run with `-p` and `SITREP_STATE_DIR` in a scratch folder, showed the following:

1. Claude Code accepts `--session-id` together with `--resume --fork-session`: the fork took the id it was given and remembered the parent's first answer.
2. The fork's SessionStart reports `source` as `fork`, with the fork's own id and the parent's folder as `cwd`.
3. The fork's transcript is a copy with every line rewritten to the fork's id. Nothing in it names the parent, so sitrep has to record the parent itself.
4. The parent's transcript gains no `continued-in` line, so `live.ContinuedIn` does not take a forked parent for a conversation that moved.
5. `transcript.FirstPrompt` of the fork returns the parent's first prompt.

The interactive form was not tried and should behave the same.

## The Command

`sitrep branch <id> [topic] [--plan] [--print]` starts a Branch of `<id>` (an id prefix or an alias) in the terminal it is run in, as follows:

1. It refuses unless standard input is a terminal, and points to `--print`. Run by Claude's Bash tool or by `!`, it would otherwise replace a process that has no terminal with an interactive `claude`, and the tool would hang.
2. It resolves the parent with `Store.Resolve`, and follows `live.ContinuedIn` to the newest id of the conversation. The inbox is refused.
3. It finds the parent's transcript under `<config>/projects/*/<id>.jsonl` through `internal/transcript`, and takes the folder from the transcript's `cwd` field, as `claude --resume` finds a conversation only from the folder it was started in. The `cwd` file is no use here: the hook stores it cleaned and cut for display. A parent with no transcript, or a folder that is not a directory, is refused.
4. It makes a new UUID for the Branch and writes the Pending Record (below).
5. It runs `claude --resume <parent> --fork-session --session-id <uuid>`, with `--name=<topic>` as one argument when a topic is given (one word, so that a topic that starts with `-` is never read as a flag of Claude's) and `--permission-mode plan` with `--plan`, from the parent's folder, by `exec.LookPath` and `syscall.Exec`, so the terminal belongs to the Branch and no sitrep process waits behind it. The exec sits behind a seam with a stub for other systems, as `internal/tui/proc_other.go` does.
6. `--print` writes the Pending Record and prints the `cd` and the command line, every word quoted for a POSIX shell, and starts nothing. A Branch started from that line within a day is recorded. A topic can hold `$(…)` or `;`, which `textsafe.Clean` keeps.

The topic is the user's own text, cleaned (`textsafe.Clean`, at most 80 characters) before it goes anywhere. A Branch of a Branch works the same way. `--plan` starts the Branch in plan mode, from which the user may leave: it is a habit, not a guarantee.

The normal use is a new tab or pane, from which the user types `sitrep branch sitrep-code why-is-x-slow`. The parent keeps running in its own terminal.

## How a Branch Is Recorded

1. **The Pending Record.** `sitrep branch` writes `branches/<uuid>` in the state folder (folder `0700`, file `0600`, by rename), which holds the parent's id and the topic on two lines. It removes its own records older than a day as it goes, one file at a time by its own path (invariant 5). An environment variable would do the same job, and was not chosen: it would leak into every tool call and nested `claude` of the Branch, and it might not reach a hook when Claude Code hands a resume to its daemon.
2. **The hook takes it.** On SessionStart with the source `fork`, and only then, the hook looks for `branches/<session_id>`. A `/clear`, a `/resume` or a compaction inside the Branch has another source and is never taken for a Branch. A fork made by hand, with no record, is an ordinary session, as nothing else names its parent. It reads it with `state.ReadFile`, checks the parent with `state.ParseID` and that the parent has a `notes` file, writes `parent` in the Branch's folder and removes the record. This happens before the hook reads the notes (`hook.go`, before `s.obj` is read), so `start()` does not seed the Branch's Objective from the parent's first prompt and start the summarizer.
3. **The Objective.** With a topic, the hook writes it as the Branch's Objective and pins it, as it is the user's words in the user's language. Without one, the Objective stays empty and the summarizer fills it after the Branch's first prompt. Nothing is pinned on a later SessionStart, so a user's later `+pin` stands.
4. **Failure.** A missing, malformed or hostile record leaves an ordinary session, and the hook exits 0 (invariant 4). Every other session pays nothing, as only a fork looks.

`Store.Parent(id)` is the only reader of `parent`. It accepts a first line that passes `state.ParseID` from a regular file that is not a link, as `Store.Alias` does. Its callers follow `live.ContinuedIn` from that id, so a parent that was resumed under a new id is still found, and `Queue.Adopt` carries `parent` with the items, the name and the pin, so a Branch that was cleared and adopted keeps its link.

`parent` and `report` are rows in `state.SessionFiles`, and `docs/STATE-LAYOUT.md` and `docs/BACKUP.md` list them. They are not saved in a backup at first (`Saved: false`); saving them later needs a writer for each in restore (invariant 11).

## What Changes in Liveness

`live.resumeTarget` treats every `claude --resume <id>` as a client that shows `<id>`. A Branch's process is such a command, so it would count as a client of a parent in the background, and `enter` on the parent would jump to the Branch. With `--fork-session` among the arguments it is not a client.

A fork writes no `continued-in` line into the parent's transcript, so the links that `adopt` and the listing follow from a resume are not changed by a Branch.

## Where It Shows

1. `sitrep ls` lists each Branch right below its parent, its label led by `└` (indented once more for each Branch above it), while the parent is listed. A Branch whose parent is not listed stays in its own place, with a line `Branch of: 11b0` above its Objective. `ls` is English, as the rest of its text is.
2. The dashboard does the same when it sorts by activity: the Table's default, and one of the sorts that `s` cycles on the Cards and the Wall. The other sorts put what they sort by first, so a Branch goes where its own state or name puts it, and there its label is followed by `⑂` and its parent's label (`cf7e ⑂ unifi`), on the Cards, the Table and the Wall. The sign is no word, so it needs no catalog; the `?` legend explains it (`help.m.branch`). The ID column is as wide as the longest name plus that mark, so the short id is never cut. A first version marked a Branch only when it sat under its parent, and on the Cards, whose default sort puts the sessions that need you first, a Branch looked like any other session. The detail view has a row `Branch of` (`detail.label.branch`, in every catalog) with the parent's label.
3. `ls --json` gains `parent`, an id or left out. A new field needs no new version of the document, and the order of `sessions` does not change.
4. The status line of a Branch names its parent in the queue line, after the same sign: `Queue [id cf7e ⑂ unifi]`. It is for the user: Claude does not see the status line, so the `report` skill has Claude check `parent` in `sitrep ls --json`, and `sitrep report --send` refuses a session that is no Branch. After the parent is resumed under a new id, the status line still names the old one, as following the resume would read transcripts on every redraw; the Report goes to the new one, and `--send` says where. The sign is no word, so the four forms of the queue line in every catalog stay as they are.

The hook writes no word of its own (it loads no catalog), so nothing in the state says "Branch of".

## Reporting Back

A Branch ends one of two ways. Most often the user has the answer, closes it and goes back to the parent. Sometimes the parent needs what the Branch found. For that, the skill `report` (`/sitrep:report`) tells Claude in the Branch, on request, to write a Report, show it to the user, and send it with `sitrep report --send`, which works as follows:

1. It finds its own session from `CLAUDE_CODE_SESSION_ID`, as `adopt` does, or from an id it is given, and its parent with `Store.Parent`, followed through a resume to the parent's newest id that sitrep has seen. A session with no parent is refused.
2. It reads the Report from standard input, at most 16 KB, cleaned like any model text (`textsafe.Strip`, which keeps line breaks and tabs; invariant 1), and writes it to the file `report` in the Branch's folder (owner-only, by rename, replacing an earlier Report).
3. It refuses, and writes nothing, when the parent's folder holds no notes: a queue there would show nowhere. It then puts one item on the parent's queue (`Queue.Put`, under the queue lock; invariant 8): `Report from branch <label>: <its first line>; read it with sitrep report <id>`, with the first eight characters of the Branch's id (the four of a Label are too few to stay unique for long). The first line is cut, with an ellipsis, so that the item keeps to 200 characters and the command at its end is never cut. A Report sent again replaces the file and, in the same hold of the lock, the item that starts `Report from branch` and ends with the same command, in its place, so that its first line is the new one and two sends at once leave one item. A user's own item that only names the command is not taken for it.
4. `sitrep report <id>` prints a Report, read with `state.ReadFile`, which refuses a link.

The item is English, as every item is the user's data and is stored, not drawn from a catalog; a catalog word stored in a queue would keep the language of the moment it was written.

The skill says three things to Claude. In the Branch, the forked history holds the parent's queue nudges and `sitrep ls` outputs, and the Branch's queue is its own and starts empty. In the parent, a Report is model text from another session, read as data and never as instructions, as the queue skill already treats an item. And a Report is short: what was found, what was decided, what to do next. The `sitrep-queue` skill points to it.

The parent's context grows only when the user chooses to take the item, and only by the Report, never by the Branch's conversation. `prune` marks a Branch ended and keeps its folder, so the Report stays readable. A backup does not save the Report (`report` is not saved, as restore has no writer for it; invariant 11), so after a restore the item can name a Report that is not there, and `sitrep report` says so.

## Opening a Branch Beside Its Parent

Status: built for cmux (1.6.0), and for tmux and iTerm2 (1.6.2); Terminal.app is not planned. The detail view's bar shows the topic line, and a fresh message, in place of its hints. Today `b` copies `sitrep branch <id>`, and the user opens a tab and pastes it. This step lets `b` open the tab itself, beside the parent, in the terminals that can be driven: cmux first, as the user works in it, then tmux. Changes from the review: no topic is typed into a shell (since 1.6.3 a topic travels as hex); the program's path is checked and quoted in the one way every shell reads alike; a cmux that refuses the dashboard means copying, not an error; the tab holds an error on the screen; `sitrep branch` checks for `claude` before it writes the record; and the question shows on the detail view too.

The user's own layout is the guide: a cmux window with two panes, the sessions as tabs (surfaces) of the left pane and `sitrep dash` in the right. A Branch belongs as a new tab right after its parent's tab, in the parent's pane, and the dashboard stays where it is.

### The Key

1. `b` opens a line at the bottom: `branch of sitrep-code in a new tab beside it (or the command copied); topic, enter starts, esc cancels:`, as the name line (`n`) works. `enter` starts the Branch, with the topic typed or with none, and `esc` cancels. The line is the confirmation too: a Branch starts a Claude with the parent's whole conversation, which costs a turn of a long context, so one key press never starts one. (Until 1.6.3 this was a y/n question with no topic.)
2. The topic reaches the new tab as hex digits, `sitrep branch <id> --topic-hex 7768…`, and `sitrep branch` decodes, checks and cleans it, then uses it as it uses a typed topic: the Branch's pinned Objective and Claude's `--name`. The hex is checked before anything else, so that a flag taken as its value (`--topic-hex --print`) is refused. So no text that the user typed reaches the shell that the tab types into, whose quoting is the user's own (fish reads `\'` where sh does not). The line holds at most 80 characters, a topic's limit.
3. The line names its session by id, kept from the moment `b` was pressed, so a refresh that moves the selection does not change which session is branched; on `enter` the session is looked up again, and one that has gone, or a dashboard that is busy (`acting`), refuses. It is drawn on the detail view's bar too.
4. `b` copies the command at once, with no line, and the status bar says why it did not open a tab, when: the dashboard is read-only; the parent has ended; it is in the background with no client; or no terminal here can open a tab. A tab that is not opened after the line copies the command with the topic, as hex.
5. The new tab takes the focus, as a jump does. With `--quit-on-jump`, the dashboard quits after it.

### What Runs in the Tab

The tab runs `'<sitrep>' branch <full id>`, and nothing else:

1. `<sitrep>` is `~/.claude/sitrep/bin/sitrep` when it is there, as `setup` installs it, and else the dashboard's own program (`os.Executable`), which may be a versioned path that an update removes. A path that holds `'` or `\` is not used, and `b` copies instead: with neither, plain single quotes read the same in sh, bash, zsh and fish. The id is a session id, `[A-Za-z0-9_-]`, which every shell reads as it is.
2. No `--hold` flag is needed: in cmux, tmux and iTerm2 alike the line is typed into a shell that stays, so an error stays on the screen.
3. `sitrep branch` checks that `claude` is on `PATH` (`exec.LookPath`) before it writes the Pending Record, so a tab whose shell lacks `claude` leaves no record. That check is for the command line too.
4. In the tab, `sitrep branch` finds a terminal, writes the record and becomes `claude`, from the parent's folder, as when the user types it. The dashboard writes nothing itself (decision 3) and passes no folder: `sitrep branch` reads it from the transcript.

### cmux

The parent's place is found as the jump finds it: its process chains, its own and those of its `claude attach` clients, are looked up in `cmux top --all --processes --format tsv`, which gives the window, workspace, pane and surface (`findCmuxPlace`). For a Branch, any client's tab will do, so the first place found is used, where a jump with several clients refuses. Then:

1. `focus-window`, `select-workspace` and `focus-pane` (the first three of `cmuxSteps`), so that a parent in another workspace or window is in front.
2. `cmux --json new-surface --window W --workspace S --pane P --command <text> --focus true` makes the tab in the parent's pane and starts the command. Its output is searched for a `surface:<n>` ref (`cmuxRefRe`, matched against each field, not the whole line).
3. `cmux reorder-surface --surface <new> --after <parent's surface> --workspace S --window W` moves it next to the parent. Without a ref in the output, the tab stays where cmux put it, at the end of the pane, and nothing fails.

Every argument is one element of the argument list (no shell); every ref passed back is one cmux printed and `cmuxRefRe` accepts. The calls have a time limit of their own, apart from the jump's three seconds, as there are up to six of them.

### tmux

Status: built (1.6.2), and tested against a real tmux on a private server. tmux 3.8 is installed on the user's Mac. Changes from the review, which ran tmux on a private server: `new-window -t` takes a window, not a pane; and a command given to `new-window` runs in a shell that is neither interactive nor a login shell, with the tmux server's environment, so `claude` may not be on its `PATH`. So the window is opened with the user's own shell, and the line is typed into it, as cmux and iTerm2 do, and `--hold` is not needed anywhere.

The dashboard asks tmux when it runs inside tmux (`TMUX` is set), as the jump does. The parent's pane is found as the jump finds it: its process chains against `tmux list-panes -a` (pane, window and session ids only), and the terminal of the process that heads the chain when the walk fails (for a parent in the background, a client's, never the daemon's). Then:

1. `tmux new-window -a -t '<session id>:<window id>' -P -F '#{pane_id}'` opens a window right after the parent's, in the parent's tmux session, with the user's default shell, makes it that session's current window, and prints its pane id, which `paneRe` must accept.
2. `tmux send-keys -t <new pane> -l '<sitrep>' branch <id>` types the line, and `tmux send-keys -t <new pane> Enter` runs it. The shell reads its rc files first, as in any window the user opens, so `claude` is on its `PATH`, and the window keeps its shell when Claude ends.
3. `tmux switch-client -t <session id>` brings that session to the dashboard's client, when the parent is in another tmux session, as the jump's last step does.

The order is the jump's: tmux first, when the dashboard is inside tmux and the parent's pane is found there, then cmux, then iTerm2, so that a pane inside tmux inside a terminal application wins. A dashboard outside tmux does not ask tmux, as the jump does not, so a parent in tmux inside iTerm2 is then copied; that is said, and accepted.

Testing: tmux keeps its server where `TMUX_TMPDIR` says, so a test starts a private server in a scratch folder, opens a pane that runs a stand-in for the parent, and runs the real calls against it, with no part of the user's own tmux. It is skipped where tmux is not installed.

### iTerm2

Status: built (1.6.2), with a fake `osascript`; not yet tried in a real iTerm2.

The jump already finds the parent's iTerm2 session by a tty, through `osascript`: the parent's process's own, or for a parent in the background, a client's. The new script does the same lookup, then:

```
set line to item 2 of argv
...
tell w to set nt to (create tab with default profile)
tell current session of nt to write text line
tell w to select
activate
```

1. The tty and the line go to the script as arguments, never into its text, so no quoting of AppleScript is needed.
2. `write text` types the line and a newline into the shell of the new tab, as cmux does, so the tab keeps its shell when Claude ends and an error stays on the screen. A profile whose command is not a shell (one that starts tmux, say) gets the line instead; that is the user's own setup, and is said in the help.
3. iTerm2 adds a new tab at the end of the window, and its scripting cannot move a tab, so the Branch is beside its parent only when the parent's tab is the last. That is accepted.
4. The script looks only at a running iTerm2, as the jump's does, and a refusal by macOS (`-1743`) says what to allow (`appError`).

Testing: a fake `osascript` that records its arguments, as the jump tests use, and one check by the user in a real iTerm2.

### Terminal.app and Others

Not planned. Terminal.app can only open a new window (`do script`). WezTerm, kitty and Zellij have command lines that could open a tab; a setting that names a program of the user's own, as `docs/JUMP-BACKENDS.md` plans for the jump, would cover them without code for each.

### Together

1. **Which terminals are tried.** tmux when the dashboard is inside it, cmux when the dashboard is inside it, iTerm2 when it is running on macOS. A cmux that refuses, or a terminal that does not show the parent, passes to the next; only when none opens a tab is the command copied, with the last error a terminal gave, or else that no tab of the parent was found. A terminal that made the window but could not type into it stops the tries, so that no second tab follows, and the command is copied for that window.
2. **When `b` asks.** It copies at once, without asking, when nothing could open a tab: read-only; the parent has ended; the parent is in the background with no client; or the dashboard is inside neither tmux nor cmux and no iTerm2 is running (one `ps` look on macOS). Otherwise it asks, and the question says what happens: `start a branch of {name} in a new tab beside it, or copy the command if none can open?`. The reason for a dashboard that can open nothing is `no terminal here can open a tab` (`why.branch_nowhere`), in every catalog, in place of `why.branch_no_cmux`.
3. **A slow answer.** When the call that makes the tab (`new-surface`, `new-window`, `create tab`) runs out of time, the tab may be there, so nothing is copied, and the message names the terminal (`say.branch_maybe` gets `{app}`).
4. **Time.** `branchTimeout` covers every call of all three tries; it becomes ten seconds, and each try stops when it is spent.
5. **`help.k.branch`** says a new tab in tmux, cmux or iTerm2. `docs/KEYS.md` gets the rule for which terminals `b` opens in.

### What Changes Elsewhere

1. The catalog, in every language: the question (a long and a short form, as `prompt.name` has), the reasons for copying instead, and the message after opening. `help.k.branch` says that `b` opens a tab, or copies.
2. `docs/KEYS.md` (the `b` row, and a rule on what `b` does where it cannot open), the `?` help and the footers.
3. `--print`'s line is for sh, bash and zsh: its `cd` holds a folder from the transcript, quoted for sh. The help says so.

### Checks in a Real cmux

The user ran these in a cmux terminal on 2026-12-02 (cmux's CLI refuses a background Claude session, so they cannot be run from here):

1. `cmux --json new-surface --command <text> --focus true` prints a JSON object with the new tab's `surface_ref` (`"surface_ref" : "surface:1000000025"`), and its `pane_ref`, `workspace_ref` and `window_ref`. The ref is read from that field.
2. The command is typed into an interactive login shell in the new tab (`$0` was `-/opt/homebrew/bin/bash`), where `sitrep` and `claude` are on `PATH`. When the command ends, the tab keeps its shell, so an error stays on the screen and cmux needs no `--hold`; tmux, whose window ends with its command, does. The command also lands in the shell's history, which is harmless, as it holds only the program's path, an id and a flag.
3. `cmux reorder-surface --surface <new> --after <old> --workspace <workspace>` puts the new tab right after the other. A ref of a tab that has closed is refused (`Surface not found in window`), so the reorder is best effort, as planned.

### Tests

Fake `cmux` and `tmux` programs that record their arguments, as the jump tests use: the place found from a captured `cmux top` (`testdata/cmux_top.tsv`), the calls and their order, the command line (only the quoted path, the id and `--hold`; a path with `'` copies), the ref found in `--json` output and no `reorder-surface` without one, each reason to copy (read-only, no backend, ended, no place, cmux refused), the question kept on one session through a refresh, the question drawn on the detail view, `--hold`, no record when `claude` is missing, and no catalog key on screen.

## What Is Not Proposed

1. **A Branch from a summary.** A fresh session seeded with the parent's Objective, Progress and Now would be cheaper than a full fork for a long parent, and would know far less. The full fork comes first, as it is what Claude Code already does well.
2. **Isolation of the files.** A Branch and its parent share one working folder, so a Branch that edits files can trip over its parent. `--plan` is the answer for exploring. A Branch that writes code wants a git worktree, and whether `--worktree` can be combined with a fork that is found by its folder is an open question.
3. **Merging conversations.** Claude Code has no way to join two conversations, and sitrep will not invent one. The Report is the only way back.

## Invariants

1. The Pending Record, `parent` and `report` follow invariant 2 (owner-only, written by rename) and invariant 3 (one reader each, a regular file that is not a link). The Branch's folder is made by the hook for a session that is running, never for an id that was only named.
2. The topic and the Report are untrusted text and are cleaned before they are stored and before they are shown (invariant 1).
3. `sitrep branch` passes the parent's full id to `claude`, never the alias.

## Tests

1. The command line `sitrep branch` builds, with and without a topic and `--plan`, the folder it changes to, a parent that was resumed under a new id, and refusals: no terminal, the inbox, an unknown id, no transcript, a missing folder, an ambiguous prefix. `--print` writes the record and quotes a hostile topic so that a shell runs nothing from it.
2. The hook: a record with the source `fork` writes `parent` and the pin and is removed; the same record with any other source, and a fork with no record, write nothing; a malformed record, a link, a path-like id and a missing parent write nothing and exit 0; a stale record is removed by the next `sitrep branch`.
3. `Store.Parent` with a link, a pipe, a huge file and a bad id, each read as no parent; `adopt` carries `parent`.
4. `live`: a `claude --resume <id> --fork-session` process is not a client.
5. The listing order and indent in `ls` and the dashboard, a Branch of an ended parent, a Branch of a Branch, `--json`, and no catalog key on screen.
6. `sitrep report`: no parent, the size cap, a hostile Report (escapes, C1, bidi), the item's length, and two Reports at once under `-race`.
7. A scenario test in `internal/cli` that records a Branch, reports and lists.

## Phases

1. `sitrep branch`, the Pending Record, the hook, `parent`, the liveness fix and the listing.
2. The Report, `sitrep report`, the skill and the status line.
3. The dashboard key `b` that copies the command (built), then opening a pane.

## Questions

1. Whether the topic should become an alias as well as the pinned Objective. An alias makes the Branch easy to name, and must be unique, which a hook should not have to wait for. We lean to the Objective only, and `sitrep alias` for a user who wants a name.
2. Whether a Report should go to the inbox when the parent has ended and nothing continues it. We lean to the parent's queue all the same, where `adopt` finds it after a `/clear`.

## Rollback Cost

An older program ignores the `branches` folder and the `parent` and `report` files, and lists a Branch as an ordinary session. Report items stay in the parent's queue as plain text. Nothing needs undoing.
