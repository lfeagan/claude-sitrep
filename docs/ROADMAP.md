# Not built yet

Things that have been thought about and are not built. Each has a page that holds the detail, and this page says where. Nothing here is promised: it is the list that used to live in the inbox.

## Remote machines

sitrep keeps its state on one machine, and [docs/REMOTE.md](REMOTE.md) gives a recipe for watching another machine over ssh. A configured list of hosts could feed extra rows into `sitrep dash` through the same snapshot as `ls --json` (see "If this is not enough" in that page). The shared-folder steps 2 and 3 were dropped, and [docs/SHARED-STATE.md](SHARED-STATE.md) says why.

## A jump setting

`enter` jumps to the terminal of the selected session for tmux, cmux, iTerm2 and Terminal.app. For any other terminal there is no way to turn jumping off, or to run a program of your own. The plan is only the escape hatch: a `jump` key in `sitrep.conf` with the values `auto` (the default), `none`, a named backend, or `cmd:<program>`. The design, and how the program is run, are in [docs/JUMP-BACKENDS.md](JUMP-BACKENDS.md).

## A check for a replaced status line

Another tool's setup, such as Claude HUD's, can replace the status line, and the sitrep block then disappears without a word until `/sitrep:setup` runs again. A `SessionStart` check could notice that the status line is no longer ours (it ends in the tag `# claude-sitrep`, see invariant 6 in `AGENTS.md`) and say so once. It was left out of the first version, because a hook must never fail, hang or swallow a prompt (invariant 4), and the check must cost nothing when the status line is fine.

## A choice of card marks, and a style tool

The Cards mark a session by its state with a heavy bracket down the card (`┏`, `┃`, `┗`), and the selection by an arrow and a rail that stops half a line short of it. The half-bar form was tried first: `▖` on the first line and `▌` down the rest, with the rail the full length. Both forms look right; the bracket was chosen. The glyphs are one table in `internal/tui/cards.go` (`cardMarks`), so a second form would be a second table.

Offering both is a setting (`SITREP_CARD_MARK=bar|bracket`) that has to travel to the dashboard in the snapshot's `settings`, an additive change to the `ls --json` format. Setting it from `sitrep colors` would take a third known key in invariant 9 of `AGENTS.md` (the tool writes two lines of `sitrep.conf` today), and a row in the tool that previews the card. The tool would then set more than colors, and could be renamed `style`, with `colors` kept as an alias. Not planned: one form is simpler to keep, document and draw in the README pictures.

## A hint to adopt

`/clear` starts a new session and leaves the old one's items and name behind. `sitrep adopt <from>` moves them in one step, and it is manual on purpose: nothing adopts by itself. A hint could say when it is worth running, and only say it. The status line would show it (and perhaps `sitrep ls` and the dashboard), never a hook's output, which lands in the conversation. It would appear when the current session has no items, no name and no pinned Objective, and another session in the same folder has ended recently (an hour, say) with items or a name: `093b ended with 8 items: sitrep adopt 093b`. With several such sessions it names the one that ended last. It keeps no state, so it goes away when the sessions adopt, when the current one gets its own items or name, or when the old one is old enough; `SITREP_ADOPT_HINT=0` would turn it off. `sitrep ls --json` already counts the items of ended sessions in `hidden.stranded_items`.

The weak point is the guess that a folder means the same work: two sessions in one repository would now and then get a wrong hint, which the time window reduces and does not remove.

## A Branch in other terminals

`b` in the dashboard opens a Branch in a new tab beside its parent in tmux, cmux and iTerm2 (built in 1.6.0 to 1.6.2). Terminal.app can only open a new window, and WezTerm, kitty, Zellij and the rest get the command copied. A setting that names a program of the user's own, as the jump setting above plans, would cover them without code for each: see "Terminal.app and Others" in [docs/BRANCH.md](BRANCH.md), which also lists what a Branch does not do (start from a summary, keep its own files apart in a worktree).

## Gaps between cards, only at the full size

Since 1.6.3 the Cards tab puts a blank line between cards when every card fits with it at the size the screen allows (see Cards in [docs/DASHBOARD.md](DASHBOARD.md)). A gap never takes the place of a line of text, but the sizes are far apart (items of eight, four and two lines), so a screen often shows the gaps together with queue items cut to two lines, which reads as a screen that is short of room. The other rule is to show gaps only at the full size and drop them as soon as any text is cut. To decide after a few days of use.

## Ideas

- **A command line in the dashboard.** A `:` line that runs a sitrep command (`:move inbox 2 5` as `sitrep move inbox 2 5`) through the fixed argument lists the dashboard uses now. There was a `:` line for a short time, with `:q` only, and it was taken out: the dashboard has one key to exit (`x`), and a line that is only for that is a second way to do one thing. Undecided, and not wanted for now, because it turns a view into a place to type commands, and the CLI does that.

## Documented elsewhere

- Whether a `Stop` hook should hand over the next queued item on its own is undecided: [docs/QUEUE-NEXT.md](QUEUE-NEXT.md), option 2.
- Pushing the queue to the cmux sidebar is not built: [docs/HOW-IT-WORKS.md](HOW-IT-WORKS.md), "Not built".
