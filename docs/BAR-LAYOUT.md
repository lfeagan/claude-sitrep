# Where the dashboard says what, version 1.1.0

Status: built in three steps (afterwards `:q` was replaced by `x` for exit, and the `:` line was taken out, so the bottom row has no quit line). Steps 1 and 2: (the counts on the top row, the lines under the list gone, and the bottom row: the keys at the left, prompts with their help first, `. show ended` and `. hide ended`, no bottom row in a pipe, one row that says the counts, only `need you` bold); step 3 is built too: `! data Ns old` in the cluster, `waiting for sitrep…` before the first snapshot, and `SITREP_TUI_HINTS` with `--no-hints`. Reviewed once, by the designer persona on the mock-ups and by a reader of the code. Changes from the review: each number is said once (the lines under the list that say `+N ended` and `N items stranded` both go, and the cluster has the counts), the line under the list that costs a row on every screen with ended sessions is gone, stale data outranks `running`, the filter keeps its own help, the screens that have their own bars are named, and the setting, the plain output, the height of 1 and the widths at which the first item fits are decided.

## Purpose

The dashboard is used in two kinds of pane: a tall, narrow one beside a Claude Code session (about 60 columns by 58 rows), and a short, wide one under it (about 200 by 14). A third, 80 by 24, is the worst case that people have. In the first, the line that says how many sessions need you is the last row of a screen that is mostly empty, and a long way from the sessions. In the second, every row is worth a card, and the same line has the counts at one edge and the keys 80 columns away at the other. The counts are drawn in three places today (the bar on every tab, the line under the tabs on the Table and the Wall, and the `DEMO` note in the tab row), and `ended` and `stranded` are said twice, the second time in a line under the list that takes a row of a short screen. This document says where each kind of information goes, once.

## Terms

1. Top row -- The row with the tabs, and the rule under it. It stays two rows.
2. Cluster -- What the top row says after the tabs: the counts and the exceptions.
3. Counts -- `● 2 need you`, `3 running` and `2 ended`. Each is left out when it is 0, as `need you` is today.
4. Exceptions -- Things that are said only when they are not zero or not normal: `DEMO`, `4 stranded (p)`, `backup 3d old`, and `! data 12s old`.
5. Bottom row -- The last row of the screen, anchored there as the bar is today.

## The rules

1. The state of the world is one cluster, on the top row, after the tabs, with a dim `│` and a space on each side between them. The tabs come first and keep their places, so that a click on a name (`--mouse`) and the habit of looking for one never meet a tab that has moved. The tabs are 20 columns in a colored theme and 23 in a plain one or in `mono`, so the cluster starts at column 23 or 26, and `● 1 need you` (12 columns) fits from a width of 35 or 38. Below that the cluster is left out, and the tabs are cut as they are today.
2. The cluster is in this order: `DEMO`, `● N need you`, `N running`, `N ended`, then `! data Ns old`, `N stranded (p)` and `backup Nd old`. At a width that is short it drops from the end, one whole item at a time, and never with a `…`. `need you` is the last to go. The `DEMO` note comes before the counts and outranks them, because a demo that is not said can be taken for real sessions: it shortens to `DEMO` when there is not room for the whole note, and the counts give way to it. `ended` goes before `running`, as it is the less useful of the two.
3. Stale data outranks `running` and the other exceptions: it goes first in the list of exceptions and is dropped after them, and it replaces `running` when there is room for only one. It is in the error color, with a `!` that survives a capture without color, and it says what is stale. It is worked out from the time of the last good snapshot (`lastOK`), and not from an error, so that a fetch that is slow, and one that failed, are both said. When there has been no good snapshot yet, the cluster says `waiting for sitrep…` and no counts, where today it shows `0 running` as if it were known.
4. The two lines under the list that say `+2 ended, . unhides them` and `N items stranded in ended sessions (sitrep prune)` go, and so does the row they take, which the sessions get. `ended` and `stranded` are said in the cluster, and the key is said in the hints, as `. show ended` while they are hidden and `. hide ended` while they are shown, and in `?`. The stranded line counts the items of ended sessions that the snapshot has left out, and the dashboard never has any: it builds its snapshot with every session in it, so the line shows only in the test fixtures. The count `N stranded (p)` is the one place that says it, and `N ended` the one that says how many sessions the list hides, and it stays when `.` shows them.
5. The list says only what is about the list: `+N more` and the lines of the sessions.
6. The bottom row is for what is happening now. It is left-aligned, as the vi command line is, so that on a wide pane it is under the list and not at the far edge. A prompt, a question, an answer or an unbound key replaces the hints in the same place. The help of a prompt comes before the cursor, as a label, so that it does not move as the text is typed. When nothing is happening it shows the hints, unless the user has turned them off.
7. Weight and color. The counts are plain dim text beside the tabs, with no bar (since 1.6.7: a colored block on the top row read as a button, or an alert when nothing was wrong), and only `need you` stands out, bold in the needs-you color, and the active tab is marked and not bold, so that a tab is not read as an alert. The hints are dim and plain, with no bar. Where a terminal has no dim style the hints are plain text, with two spaces in front. An error of a command is in the error color.
8. The screens that have no tabs keep what they have: the queue, the detail view, the help list and the prune screen draw their own bar (`th.Status`) with their own hints, and the queue screen keeps showing the error of a failed refresh, in its own bar. They never showed the counts, and still do not: someone who is in a queue sees neither `need you` nor stale data, as now.
9. The empty bottom row, with hints off and nothing happening, is margin: the plain background, with no rule above it.

## The top row

At the widths of the three panes, with 1 session that needs you, 3 running, 2 ended, 4 stranded items and a backup that is 3 days old:

```
200 wide
 [Cards]  Table   Wall  │  ● 1 need you   3 running, 2 ended   4 stranded (p)   backup 3d old
─────────────────────────────────────────────────────────────────────────────────────────────…

80 wide
 [Cards]  Table   Wall  │  ● 1 need you   3 running, 2 ended   4 stranded (p)
────────────────────────────────────────────────────────────────────────────────

60 wide
 [Cards]  Table   Wall  │  ● 1 need you   3 running, 2 ended
────────────────────────────────────────────────────────────

40 wide
 [Cards]  Table   Wall  │  ● 1 need you
────────────────────────────────────────

With stale data (the width is short, so `running` and `ended` go):
 [Cards]  Table   Wall  │  ● 1 need you   ! data 12s old
```

The Table and the Wall had a line under the tabs, with the states of the running sessions (`1 working, 1 waiting, 1 idle?`), the inbox (`inbox 3 items`) and, on the Wall, the tile size. It is gone, and so is its row: the states are in the rows, the tile size in the tiles, and the inbox is a count in the cluster on those two tabs (`inbox 3`, after `ended`), because the Cards have a block for it. On the Cards the inbox block is left as it is.

The `DEMO: made-up sessions` note is the first item of the cluster, in the warning color, and shortens to `DEMO`.

## The bottom row

Left-aligned, in plain text:

```
idle, hints on        x exit  enter jump  s sort  n name  / filter  1-9 take  . show ended  tab switch  ? help
idle, 60 wide         x exit  enter jump  s sort  n name  ? help
idle, hints off       (an empty row)
the filter, typed     filter: enter keeps, esc cancels, ctrl+u clears: api▏  (1 of 3)
the filter, kept      /api  (1 of 3)  esc clears the filter
the name prompt       name for api (2f3a): enter sets, empty clears, esc cancels: ▏
a question            y/n  move item 2 to api?
an answer             snoozed api until it changes
an unbound key        x is not bound, ? for help        (gone at the next key)
a failed command      remove: queue changed; run 'sitrep ls inbox'     (in the error color)
```

The hints are in the order of what the screen does not already show: `tab switch` is last before `? help`, because the tabs are on the screen. They go from the end, and `? help` stays as long as the row has room for it; below that the row is empty.

The line `sitrep status` and `sitrep dash --once` print is the top row, the body and the lines under the list, and no bottom row: a frame for a pipe has no keys to name. At a height of 1 there is room for one row only, and that row is the cluster, as the bar is today, and not the tabs.

## A setting

`SITREP_TUI_HINTS=on|off` (default `on`) turns the hints off, from the environment or `sitrep.conf`, and `sitrep dash --no-hints` does it for one run. It is a flag with a default from the setting, as `--no-bell` is, so it reaches the dashboard through `tui.Options` and a field of the model, and not through the snapshot's settings. The words are `off` and `0`, `false` and `no` for off (a parser of its own, as `envOff` takes only the last three), and anything else, or nothing, is on; a test says each. With `off` the bottom row is empty until something happens, and `?` and `:q` still work. The flag is in the completion list, in `sitrep help dash` and in the block of examples that setup writes, and `docs/SETTINGS.md` lists it.

## The row stays

In this version the bottom row is always there, empty when the hints are off and nothing is happening. Taking it back for the list needs prompts and messages to be drawn over the list's last line, without moving the list, and it is a later step. It is the one part of this design that costs the short pane something (one row of 14) and is left for a second version on purpose: it can be done without changing anything said here.

## What changes in the code

1. `tabBar` draws the cluster after the tab names, from a list of items that each have a text, a style and a priority (`internal/tui/cluster.go`). `tabAt` is unchanged, as the tabs keep their columns, and a click on the cluster does nothing. The top stays two rows, as the row hits and `click` assume (`render` puts the bar last and the cells after `len(bar)` rows).
2. `statusBar` and `shortSummary` give the items to the cluster, and the bottom row is drawn by a function that takes, in order, the filter, the question, the answer and the hints. The error leaves `statusText()` for the cluster, but the queue screen (`queueScreen`) goes on reading it, as it has no cluster.
3. The line under the tabs of the Table and the Wall goes (`summary()`, `fitSummary` and `withInbox`), and the Wall's `size:` note with it.
4. The two lines under the list go, and with them the `ended` and `stranded` arguments of `fitBlocks` and its `foot`, in `cardBlocks`, `topBody`, `wallSizeFor` and `wallBody` (`+N more` keeps its row). The stranded line never shows in a real run, but the ended one does, so every screen with ended sessions gets one more row of sessions, and every height that was computed with `foot` changes (`listPage`, `wallNow` and `wallPage` use constants that were made with it).
5. `render` is given the age of the data as a number, from `lastOK` and the time now, and not text; `errText()` keeps the message and the cluster says the age.
6. The color tool's preview (`colors.go`) draws its sample with an old-data exception and a backup and stranded items, so that the colors of the new items can be seen, and the `error` color demonstration moves from the bar to the top row.
7. `conf`, `--no-hints`, `tui.Options`, `completion.go`, `help.go`, `examples.go` and `docs/SETTINGS.md` change for the setting, and `docs/DASHBOARD.md`, `docs/KEYS.md` and the README, where they say `the status bar`, for the new places, as `AGENTS.md` asks.
8. The goldens of every tab change, and each is reviewed as carefully as code.

## Tests

1. The cluster at 200, 80, 60, 40, 35, 30 and 10 columns, in a colored and a plain theme, with each exception on and off: it drops from the end, one whole item at a time, `need you` is last to go, nothing is cut in the middle, and the width is worked out with `ansi.StringWidth`, never `len`, so that `●` and wide characters count right.
2. The tabs are in the same columns whatever the counts say (1, 12, 120, and with every exception), and a click on a name still selects its tab, and a click on the cluster does nothing.
3. Each state of the bottom row at 80 and 60 columns, the hints in order, cut from the end with `? help` last, a row that is empty when even `? help` does not fit, and `SITREP_TUI_HINTS` with `off`, `0`, `no`, `false`, `on` and unset, with nothing happening and with each state in turn. A prompt does not move the help text as the text is typed.
4. Old data: `! data Ns old` is in the cluster from `lastOK`, the last good counts stay, a prompt that is open does not hide it, `waiting for sitrep…` shows before the first snapshot, and the queue screen still shows the error.
5. The two lines under the list are gone, a screen with ended sessions has one more row of sessions, and the page keys and the Wall's rows are right.
6. The Table and the Wall have no line under the tabs, their cluster has the inbox, and the Cards do not say it twice.
7. `sitrep status` and `dash --once` print no bottom row, at a height of 1 the row is the cluster, and at heights of 2 and 3 the top row and the body are right.
8. The color preview, the queue, the detail view, the help list and the prune screen keep their bars.

## Not doing

1. Moving the inbox block of the Cards. It is the one thing on the screen that is not a session, and it spends rows on a short pane. It is left as it is for now, and may be looked at again.
2. Putting the counts first, before the tabs. The counts would be in the corner that the eye reads first, but the tabs would move each time a number changes length, and below 36 columns they would be cut off.
3. Drawing the bottom row over the list when it is empty (see "The row stays").
4. Hiding the hints automatically after some use. It would be a guess at what someone has learned.
5. A third value for the setting that shows `? help` alone.
6. Showing the counts on the queue and detail screens.

## Open questions

None.
