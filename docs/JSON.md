# The JSON format

The contract of `sitrep ls --json`, for programs. The short version is in the [README](../README.md#for-programs).

`sitrep ls --json [-a] [-n items | --full]` prints one JSON document that describes the running sessions, and is meant for a program that draws its own view. `-a` includes ended sessions, `-n` caps the items listed in each queue (default 5, or `SITREP_QUEUE_ITEMS`), and `--full` lists them all. It follows these rules:

1. It exits 0 and prints a valid document even with no sessions (`"sessions": []`). On an internal error it exits non-zero, prints a message on stderr and prints nothing on stdout.
2. Every text field is a single line with no control or format characters, so it is safe to draw. A program should still strip them again.
3. `version` is an integer that changes only when a field is removed or its meaning changes. New fields can appear without a new version, so a program should ignore fields it does not know and refuse a version higher than it was written for.
4. The sessions are those active in the last day, and any session that is still running however long it has been quiet, newest first by when they last did something: their state changed, or for a working session its transcript was written, whichever is later.

The top level holds these fields:

| Field | Meaning |
|---|---|
| `version`, `generated` | The contract version, and the time of the listing in epoch seconds. |
| `registry` | `ok` when liveness came from Claude Code's session registry, `unavailable` when it fell back to the hook states. |
| `settings` | `queue_items`, `highlight_seconds`, `highlight_sgr`, `theme` and `colors`, as set in the environment or `sitrep.conf`. |
| `backup` | The last backup that reached a folder, or absent when none has: `at` (epoch seconds), `age` (seconds), `stale` (older than `SITREP_BACKUP_WARN` days, never true when that is 0) and `name` (the archive's file name). |
| `hidden` | `ended` counts the finished sessions left out, and `stranded_items` counts the queue items they still hold. |
| `crashed` | How many sessions within a day stopped without ending (docs/RESUME.md): no SessionEnd reached the hook, and no process of theirs runs. Absent when none did. `sitrep resume --crashed` reopens them. |
| `inbox` | `count` is the true number of items, and `items` holds the first ones, up to the cap (all of them with `--full`). |
| `sessions` | One object per session, below. |

Each session has these fields:

| Field | Meaning |
|---|---|
| `id`, `short`, `alias` | The full session id, its first four characters, and the name the user gave the session (empty without one). Pass `id` to a command, never `alias`. |
| `running` | False for an ended session, which appears only with `-a`. |
| `state` | `working`, `waiting`, `ended`, `running` (alive in the registry although the hooks say ended), or `-` (no state recorded). |
| `state_label`, `age` | The text the listing shows, such as `working 1m` or `idle? 25m`, and the seconds since the state changed. |
| `state_changed` | When the state changed, in epoch seconds. |
| `quiet_secs`, `idle` | `quiet_secs` is how long the transcript has been quiet, and null unless the session is working. `idle` is true when that is over ten minutes. |
| `needs_input`, `blocked`, `snoozed` | `needs_input` is true for a running session in the `waiting` state: Claude has stopped, and the next move is the user's. It stays true until the user sends a prompt, unless the session is snoozed. It is false for an idle background session that no terminal shows (see `clients`): a spare or a fork that no one opened. It is also true for a session at a permission dialog, whose `blocked` field is `permission` (the field is absent otherwise) and whose `state_label` starts with `blocked`. `sitrep snooze <id>` mutes it until the session next changes (`snoozed` is then true and `needs_input` false), and `sitrep snooze --off <id>` ends the mute at once. |
| `pid` | The live process of the session, from the registry, or null when it is not known here (another pid space). If a resume left several, the first. A hint only: it can be stale by the time it is used. |
| `pinned`, `highlight` | Whether the Objective is pinned, and whether the session changed within `highlight_seconds`. |
| `background`, `clients` | Left out unless set. `background` is true when the registry calls the session a background one (`kind` `bg`): it runs under Claude's daemon and has no terminal of its own. `clients` lists the pids of the terminal processes that show it: `claude attach <id>`, or `claude --resume <id>` where that id leads to this session through the `continued-in` links at the end of the old transcripts. The dashboard's jump goes to a client, never to the process of a background session, which may sit under the wrong terminal. |
| `continued_from` | Left out unless set: for a background session, the id of the session whose terminal shows it, because a resume moved the conversation here from that id, or a `/clear` did and `sitrep adopt` recorded it (see [ADOPT-LINK.md](ADOPT-LINK.md)). While that old id holds items, a name or a pinned Objective, it is listed as running, and `sitrep adopt <continued_from>` moves them here. Once it holds none, it counts as ended (`running` false), and its `window_of` names the session it shows. |
| `agent_name` | Left out unless set: for a running session, the name Claude Code gives it among its peers, which SendMessage takes (`unifi-6d`). Claude Code makes it up, from the folder or a title, and it can change; it is cleaned and at most 64 characters. It is not the session's id or its sitrep name. |
| `parent` | Left out unless set: for a Branch (see [BRANCH.md](BRANCH.md)), the id of the session it was forked from. When that conversation was resumed under a new id that is listed, it is that id. The order of `sessions` is not changed by it: `sitrep ls` and the dashboard put each Branch under its parent. |
| `attn_faded` | Left out unless true: the session needs you (`needs_input`) but has waited longer than `SITREP_ATTN_FADE` seconds, so the dashboard no longer colors it. |
| `dir`, `cwd` | The last part of the working directory, and the whole path. |
| `objective`, `progress`, `now` | The three lines of the status block. |
| `context` | How full the context window was when the session's status line last drew: `used_percent` (0 to 100), `window` and `tokens` (the size and what is in it), and `at` (when it last drew, in epoch seconds). `null` for an ended session or one that has not said. The share left is `100 - used_percent`. |
| `queue` | `count` is the true number of items, and `items` holds the first ones, up to the cap (all of them with `--full`). |
