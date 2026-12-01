# A command for the settings: `sitrep config`

Status: built (`sitrep config`, with completion). The piece after it, a `:set` line in the dashboard, is not planned.

A setting of `sitrep.conf` is changed today by editing the file by hand. The file is easy to read, and `setup` leaves a block of commented examples in it, so this is not a hard job. What is missing is a way to see the whole list with the value each setting has now and where that value comes from, a check of the value before it is written, and completion of the names and the values. The colour tool does this for two settings and shows why it is worth doing: the file is checked, the old and the new line are shown, and nothing else in the file changes.

## The command

```
sitrep config                      list every setting: name, value now, where it comes from
sitrep config get NAME             the value now, and what the file says when the environment overrides it
sitrep config set NAME VALUE       check VALUE, write one line, say what changed
sitrep config unset NAME           remove the line, so that the default (or the environment) applies
sitrep config --json               the list as JSON, for scripts
```

1. `NAME` is the full name, `SITREP_QUEUE_ITEMS`, and also without the prefix and in any case (`queue_items`), as that is what a person types. Anything else is an error that lists the closest names.
2. `set` and `unset` change one line of `sitrep.conf`, written as `NAME=value` in the first column, as `conf.Edit` does. A name that has no line is added above the examples block. A commented example line (`# SITREP_QUEUE_NUDGE=on`) is never touched: the new line is added beside it, not over it.
3. The answer to a change is one line that a script may read: `SITREP_QUEUE_ITEMS: 5 (default) -> 3`, and a second line when it does not take effect where the person is: `the environment sets SITREP_QUEUE_ITEMS=7 and wins; the file now says 3`. It says when the change is seen (see "When a change shows").
4. `config` parses its own flags, which may come after the name and the value (`config set NAME 3 --dry-run`), since the flag package stops at the first argument. `config` takes no session id, never reads a transcript and never starts a process. `--json` is machine output and stays English, as `ls --json` does. The text of the answers is English, like the help and the errors of the other commands (the dashboard does not run `config`).

## One table of settings

The knowledge of a setting is in four places today: the getter in `internal/conf/conf.go` (or `envOn` and `envOff` in `cli_dash.go`, or `debounceWindow` in the hook), the prose in `docs/SETTINGS.md`, the example block in `internal/conf/examples.go`, and the value that each reader accepts. A fifth, for completion, would drift. So there is one table, `conf.Settings`, with a row for every setting that a person may set:

| Field | Meaning |
| --- | --- |
| `Name` | `SITREP_QUEUE_ITEMS` |
| `Kind` | `switch` (written as `on` or `off`), `int` (with `Min`, `Max`), `enum`, `list` (of enum values), `duration`, `language` |
| `Values` | what completion offers for an enum or a list |
| `Default` | the default as text, for display only |
| `Read` | a function that returns the value the program uses now, by calling the same getter that the program calls (`c.TUIBell()`, `c.QueueItems()`), so that `list` and `get` never reimplement one and the row's default is the call site's |
| `Applies` | when a change shows: `now` or `dash` (see "When a change shows") |
| `Help` | one line, English |

Piece 1 of the work (before this command) gave every switch one reader, `conf.Switch(name, default)`: `on`, `1`, `true` and `yes` are on, `off`, `0`, `false` and `no` are off, in any case and with spaces and a trailing `# note` ignored, and any other value is the setting's own default. The one exception is `SITREP_TUI_READONLY`, a safety switch: a value that is not a known off word keeps it on, as before, so that a tmux popup never gains its write keys by a typo. `set` writes only `on` and `off`, and completion offers only those.

Rules for `Check(name, value)`, which is the only place that decides whether a value is written:

1. A number is digits only, in the row's range. The ranges are the readers': `LOG_MAX` 1-128 (0 means the default), `LOG_DAYS` 1-3650 (0 means the default), `BACKUP_WARN` 0-3650 (0 means never), `HIGHLIGHT_SECONDS` and `ATTN_FADE` have no maximum (0 turns them off or never fades), `QUEUE_ITEMS` at least 1. `DEBOUNCE` is a number of seconds with its own reader (`debounceWindow`: a bad or negative value turns it off, and more than a day is a day), so `set` takes digits only and writes what it was given.
2. A list or an enum holds only the names of the row (`SITREP_STATUS_LINES`: `objective`, `progress`, `now`, `queue`, separated by commas).
3. A language is checked by the code that reads it (`i18n`), so that `zh_CN.UTF-8` is accepted as it is today, and a tag that the reader does not know is refused with the list that it does.
4. A duration is what `TUIInterval` reads: seconds, or `500ms`, `5s`, `1m`, at least one second.
5. A value never holds a line break or a control character, and has at most 200 characters.

The getters keep their own tolerant reading, since a hook must never fail. Four tests keep the table and the readers together:

1. **Every name is a row or is excluded on purpose.** The test scans the non-test Go files for the string `"SITREP_..."` and fails for a name that is neither a row nor in the list below. It scans call sites, not getters, since `DEBOUNCE`, the `TUI_*` names and the languages are read outside `conf`.
2. **A row agrees with its reader.** For every switch, `on` and `off` read as on and off through its getter, and the row's default is what the getter returns for an empty file; for every other row, a value that `Check` accepts is read back by the reader as the same value (`Read` returns it), and the value of an empty file equals `Default` where the default is constant.
3. **Quoting round-trips.** What `set` writes, `FromFile` returns unchanged.
4. **`SETTINGS.md` has every row.** Every name in the table has a numbered entry on the page.

What is not in the table:

1. `SITREP_THEME` and `SITREP_COLORS` are the colour tool's. `config get` shows them, and `config set` of either says to use `sitrep colors`, which shows the colours before it writes.
2. `SITREP_HUD_CMD` is `setup`'s: it holds a command, and `config` never writes a command or a path (invariant 9).
3. `SITREP_STATE_DIR` is in the environment only, since the file is inside the folder it would name.
4. The names that only the build, the screenshots and the tests read: `SITREP_SHOTS_*`, `SITREP_README_DIR`, `SITREP_OLD`, `SITREP_SUMMARIZING`, `SITREP_RENDERING` and `SITREP_SUMMARIZE_TIMEOUT`.

## What `get` and `list` print

1. The value that the program uses now is `Read`'s, and the source is one of `default`, `file` or `environment`. The environment is the one of the shell that runs `config`: a hook runs in Claude Code's environment, so `config` says "in this shell". An empty variable does not count, as in `Get`.
2. An invalid value in the environment does not fall through to the file (`number` returns the default for it). `get` shows what `Read` returns, and says that the variable is not accepted.
3. When the file holds a line that the reader ignores (`SITREP_QUEUE_ITEMS=5 # note` is read as `5 # note`, which is not a number), `get` says "the file has `5 # note`, which is not read, so the default applies". The comment is not removed.

## Safety (invariant 9, widened on purpose)

Invariant 9 says that the colour tool changes two lines and nothing else. It becomes: the colour tool changes two lines, and `sitrep config` changes one line of a name in `conf.Settings` per call, and both write the same way.

1. `Edit` and `OtherLines` take the list of names that this write may change, where today both read the shared list `Editable`. The colour tool passes its two names (`conf.Editable` stays the colour pair, and the restore check in `internal/backup/plan.go` keeps using it, so that a restore is no less strict), and `config` passes one. `check` asks the table for a config name, and for a colour name as it does now. Without this, a change of `Editable` would make the colour tool refuse its own writes, and `OtherLines` would not protect the lines around the one that `config` changed.
2. `config` reads the file once (`ReadBody`), makes the new text with `Edit`, checks with `OtherLines` that every other line is the same, saves the bytes it read (`sitrep.conf.bak.<time>`, owner-only, never over an earlier one), and writes only over the bytes it read (`settings.ErrChanged` otherwise). A link is written through, as for the colours.
3. The colour tool shows the old and the new line and asks. `config set` does not ask: the person typed the exact change, and the answer shows the old and the new value. `--dry-run` shows the answer and writes nothing, for a script that wants to look first.
4. A `set` to the value that the file has, and an `unset` of a name with no line, change nothing: no write and no backup, and the answer says so (exit 0, so that a script may repeat it).
5. `ErrChanged` is a check of the bytes before the rename, not a lock, and `sitrep.conf` has no lock (invariant 8 covers the queues). A `set`, a `sitrep colors` and a `setup` that write in the same instant can lose one change. The window is the time between the read and the rename of one small file, and the loss is one line that the user can set again, and the backup holds the bytes of the loser. This is the same for the colour tool today, and this piece does not change it.
6. The value is written bare when it holds only letters, digits and `._,-:`, and quoted by `conf.Quote` otherwise, and the file reader unquotes it as it does now. Since every value has a kind and a range, nothing that a shell would act on is accepted anyway.
7. A hook never calls `config`, and a hook still never loads a catalog. No new network use and no new file but the backup.

## Completion

`specs` in `internal/cli/completion.go` gets a `config` entry, `config` goes into `commands`, into the help (`help.go`, and the `helpAll` line) and into the list of commands in `completion_test.go`, and `candidates` gets one new rule: a position can be a subcommand (`get`, `set`, `unset`, `list`), then a setting name from the table, then a value that depends on the name before it. The values come from the row: `on` and `off`, the enum values, and for a list the values with what is already typed up to the last comma in front of them. A number has no candidates (a number cannot be completed, and `list` shows the range). `get` offers every name, and `unset` offers the names that have a line in the file now. Past the value position nothing is offered, because bash splits a word at `:` and `;` and `=` (`COMP_WORDBREAKS`) and a value such as `48;5;238` would otherwise be counted as three words. The shell matches the names case-sensitively, so completion offers the full upper-case names. The completion script itself (`sitrep completion bash`) needs no change, since it asks `__complete`.

## Language

The help of every setting is in the catalog, as the key `setting.<name without SITREP_, in lower case>` in `en.json` (the source) and in every other catalog, so that a dashboard screen or a `:set` line can show it in the language in use, and a test fails for a row without its key in a language. The table holds no sentence. `sitrep config list` shows the help in English, and in the language of `SITREP_LANG` only when that is set, as the one-line answers of the commands that the dashboard runs do, so that a script that reads the list is not changed by a locale. `--json`, the names, the values (`on`, `off`, the enum words), the help of the command and the errors of `Check` stay English: they are machine formats and errors (AGENTS.md). If a dashboard screen ever shows an error of `Check`, that error becomes a catalog key at that time, with its placeholders.

## When a change shows

The status line, the hooks and the commands read `sitrep.conf` on every call, so a change shows at the next one. The dashboard reads its flags once, when it starts (`SITREP_TUI_INTERVAL`, `_READONLY`, `_BELL`, `_HINTS`, `_MOUSE`, and the language), so these need a restart. The values that the snapshot reads at each refresh (`QUEUE_ITEMS`, `HIGHLIGHT_*`, `ATTN_FADE`, `BACKUP_WARN`, the theme and the colours) show in a running dashboard, and building must confirm this before a row says `now`. The row's `Applies` field is what the answer of `set` uses to say so. A dashboard that reloads its flags is a separate piece.

## The dashboard

Nothing changes in the dashboard. If `:` ever comes back (ROADMAP, "`:` runs a sitrep command"), `:set NAME VALUE` is one of the commands it would run, and it gets the completion from the same table. A settings screen is not planned: most settings are set once, and only a colour has to be seen to be chosen.

## Tests

1. The four table tests above, and `Check` for every kind: accepted and refused values, the edges of a range, a line break, a value that is too long.
2. `Edit` with a list of names: a changed line, an added line above the examples block, a commented example kept, a duplicate dropped, `\r\n` kept, a link written through, and the colour tool still working with its own two names.
3. The command: the list, `get` with and without an environment override and with a line that the reader ignores, `set`, `unset`, a value that is already set, `--dry-run`, a refused value (nothing written, no backup), `THEME` and `HUD_CMD` refused with the right hint, the answer line, `--json`.
4. Completion: the subcommands, the names, the values of a switch, an enum and a list (with the typed prefix), nothing after the value, and `unset` offering only the names that are in the file.
5. A scenario test in `internal/cli/testdata` for the answers, as the other commands have.

## Order of building

0. Before the command: one reader for the switches (`conf.Switch`), built as its own commit. The spelling of colour is a separate item in the queue.
1. The table and its four tests, with `Edit` and `OtherLines` taking a list of names (the colour tool's tests must stay green).
2. The command: `list`, `get`, `set`, `unset`, `--dry-run`, `--json`, help, and the scenario test.
3. Completion.
4. `SETTINGS.md`, the README line, invariant 9 in `AGENTS.md`, and the roadmap.

## Questions

1. `set` takes the name without the prefix and in lower case (`queue_items`), with the full name in the answer. Proposal: yes.
2. Backups are not pruned in this piece. Proposal: yes, since a `set` that changes nothing makes none.
