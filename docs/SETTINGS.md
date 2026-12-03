# Settings

The common ones are in the [README](../README.md#settings). This page lists all of them.

Defaults live in `~/.claude/sitrep/sitrep.conf` or the environment, and the environment wins. `sitrep config` shows every setting below with the value in use and its source (the default, the file or the environment of the shell), `sitrep config get <name>` shows one, and `sitrep config set <name> <value>` and `unset <name>` change one line of the file after checking the value: a name may be written without `SITREP_` and in lower case, `--dry-run` shows the change first, and the old file is saved as `sitrep.conf.bak.<time>`. The theme and the colors are changed with `sitrep colors`. The list of settings is in `internal/setting`, and a new setting needs a row there and an entry here (a test fails otherwise).

A setting that is on or off (`SITREP_CHECK_UPDATES`, `SITREP_LOG`, `SITREP_QUEUE_NUDGE`, `SITREP_TUI_BELL`, `SITREP_TUI_HINTS`, `SITREP_TUI_MOUSE`, `SITREP_TUI_READONLY` and `SITREP_TUI_SPLASH`) is written `on` or `off`. They are all read the same way: `on`, `1`, `true` and `yes` are on, `off`, `0`, `false` and `no` are off, in any case, and a note after the word (`on # a note`) is ignored. A value that is not one of these, such as a typo, gives the default of that setting, so that a typo never changes what it does. The one exception is `SITREP_TUI_READONLY`, which keeps the dashboard from changing anything: any value that is not a word of off leaves it on.

1. `SITREP_QUEUE_ITEMS=<items>` is the queue list limit (default 5).
2. `SITREP_STATUS_LINES=<names>` chooses which lines of the status line's block show: any of `objective`, `progress`, `now` and `queue`, separated by commas (default all four). The order is fixed. The inbox count is part of the queue line. A name it does not know is ignored, and a value with no known name shows all four, so a typo never blanks the status line.
3. `SITREP_HIGHLIGHT_SECONDS=<seconds>` is how long a session counts as recently active, for the dashboard's color (default 60, and 0 turns it off).
4. `SITREP_HIGHLIGHT_SGR=<codes>` is that color as terminal SGR codes (default `48;5;238`, a dark gray). Only digits and semicolons are accepted.
5. `SITREP_ATTN_FADE=<seconds>` is how long a session that needs you keeps the needs-you color in the dashboard, counted from when it began to wait or the dialog opened (default 600; 0 never fades). After that the row keeps a weaker tint (the needs-you color mixed with the terminal's background), while the `●`, the Needs You count, the sort and the bell are the same, and `needs_input` is still true. Snoozing with `z` is separate.
6. `SITREP_DEBOUNCE=<seconds>` is the time between summaries (default 45; a value that is not a number, or is negative, turns the debounce off, and one above a day, 86400, is a day).
7. `SITREP_CHECK_UPDATES=<on|off>` lets sitrep look once a day for a newer release (default on). See [Updating](INSTALL.md#updating).
8. `SITREP_THEME=<name>` picks the dashboard's colors: `default` (purple, with a pink-red for what needs you), `pastel` (soft lavender, mint and peach), `rainbow` (a color of the spectrum for each role: a green accent, blue text, orange for recent activity, yellow for what needs you, red for errors), `high-contrast` (stronger colors, for a bright room or a poor screen), thirty-three more (see [the themes](#the-themes)) or `mono` (no color at all: bold for recent activity, reverse video for what needs you and for the bars). A name it does not know gives the default. `sitrep colors` shows every theme in its own colors and writes the one you pick.
9. `SITREP_COLORS=<name=color,...>` changes single colors of the theme: `accent` (the tabs, the rule, the selection bar and the status bar), `dim` (muted text, and the tint of the text under a card's header line), `hot` (the background of recent activity), `attn` (the background of a session that needs you) and `error` (the block at the left of the status bar while it shows an error: a failed refresh, or a key that was refused or failed) and `snoozed` (the `○` and the state word of a snoozed session, which has no background). A color is `#rrggbb` or a terminal color number from 0 to 255, and `light/dark` gives one value for each kind of terminal, as in `SITREP_COLORS='attn=#ffc0c0/#601020,accent=#d9480f'`. The text on the accent color is chosen to be readable. An entry it cannot read is ignored, and the others still apply. `sitrep colors` is a tool for these two settings: it previews every use of color and writes `SITREP_THEME` and `SITREP_COLORS` for you (see [the dashboard](DASHBOARD.md#colors)). These win over the theme and over `SITREP_HIGHLIGHT_SGR`, which keeps working for the highlight.
10. `SITREP_TUI_INTERVAL=<seconds or duration>` is how often `sitrep dash` refreshes (default 3 seconds; `5`, `5s`, `1500ms` and `1m` are read, nothing below one second or above a day). `--interval` wins over it.
11. `SITREP_STATE_DIR=<path>` moves the state folder from `~/.claude/sitrep` to a folder of your own, for a demo, a NAS or a test. It is the environment only, since `sitrep.conf` lives inside the folder it would name. It must be an absolute path to a folder of its own: your home folder, Claude's own folder (`~/.claude`, its `sessions` and `projects`) and any folder above them are refused. An existing folder loses its group and other permissions and is never made wider. Only the state moves: `sitrep.conf`, the sessions, the inbox and the update record go there, and the program stays in `~/.claude/sitrep/bin`, where the hooks run it. Set it in the shell that starts `claude`, since the hooks, the status line and the summarizer take it from there, and set it for your own `sitrep` commands too, or they will read the default folder. A value that is not an absolute path is refused, never read as relative: the hooks then do nothing and succeed, the status line says what is wrong, and every other command fails and changes nothing. `sitrep setup` and `sitrep migrate` refuse while it is set, so unset it for those.
12. `SITREP_LOG=<on|off>` turns on the history log (default off), and `SITREP_LOG_MAX=<megabytes>` (default 10) and `SITREP_LOG_DAYS=<days>` (default 30) limit it, whichever is reached first. See [the history log](LOG.md).
13. `SITREP_QUEUE_NUDGE=<on|off>` makes the hooks tell Claude, at a session start and when the count changes, how many items the session's queue holds, so that it asks you whether to start the next one when a task is done (default off). The line holds the count and the session id and never an item's text, and Claude never starts an item without your yes. The `sitrep-queue` skill tells Claude what to do with the line. See [QUEUE-NEXT.md](QUEUE-NEXT.md).
14. `SITREP_BACKUP_WARN=<days>` is how many days old the last `sitrep backup` may be before the status line (`Backup: the last one was 3 days ago`) and the dashboard's top row (`backup 3d old`) say so (default 2, and 0 never says so). Only someone who has made a backup is told. See [BACKUP.md](BACKUP.md).
15. `SITREP_TUI_HINTS=<on|off>` is whether the dashboard's bottom row names the keys when nothing else is going on there (default `on`). With `off` the row is empty until a prompt, a question or a message needs it, and `?` and `x` still work. `sitrep dash --no-hints` does the same for one run.
16. `SITREP_SUMMARY_LANG=<tag>` is the language of the three lines of a summary (Objective, Progress and Now). Unset, the summarizer is told to write in the language of your messages in the transcript, and to keep the three words as written, since the program reads them. A language tag (`en`, `ja`, `zh-Hans`, `pt-BR`) chooses the language instead. The value is parsed as a tag and only its canonical form reaches the prompt, so a name such as `English`, or any other text, is ignored and the default applies. The Objective of a session whose objective is pinned is not rewritten, whatever the language.
17. `SITREP_LANG=<language>` is the language of the dashboard's own words (the tabs, the states, the counts, the keys, the column headings and the labels of a card). `zh`, `zh_CN` and `zh-Hans` choose Simplified Chinese, `ja` and `ja_JP` choose Japanese, `ko` and `ko_KR` Korean, `de` and `de_DE` (any region) German, `es`, `es_ES`, `es_MX` and `es_419` (any region) Spanish, `fr` and `fr_FR` (any region) French, `pt-BR` and `pt_BR` Brazilian Portuguese, `ru` and `ru_RU` (any region) Russian, and `uk` and `uk_UA` Ukrainian (machine-made first drafts that no native reader has checked yet; `ua` is a country code, not a language, and Belarusian has no catalog yet, so both are English); `en` is American English, and `en-GB` (also `en_GB`, `en_AU`, `en_NZ` and `en_IE`, from the locale too) is British spelling (colour, grey, summarised), a small overlay on `en`. Unset, the first of `LC_ALL`, `LC_MESSAGES` and `LANG` that is set decides, by its language part (`zh_CN.UTF-8` is `zh`, `ja_JP.UTF-8` is `ja`), and anything that is not shipped, `C` and `POSIX` give English. Traditional Chinese (`zh_TW`, `zh_HK`, `zh-Hant`) and the Portuguese of Portugal and other countries (`pt`, `pt_PT`) have no catalog yet and are English. It also gives the one-line answers of the commands the dashboard runs (`queued on api (now 3)`, `snoozed api until it changes`) in that language, but only when it is set here, and not from the locale, so that a script that reads them is not changed by a locale. The status line under the prompt (the Objective, Progress and Now labels, the queue line and its notices) follows `SITREP_LANG`, else the locale. It does not change `ls --json`, the commands and their flags, the help, the errors or the hooks, which are English, and it is not the language of the summaries, which is `SITREP_SUMMARY_LANG`. `docs/I18N-ZH.md` lists the Chinese words, for review.
18. `SITREP_TUI_WHEEL=<steps>` is, with the mouse on (`SITREP_TUI_MOUSE`), the most steps a second the wheel makes in the dashboard, from 1 to 60 (default 20). A notch is one step at any value, as the events a terminal sends for it in a burst count once; a free-spinning or smooth-scrolling wheel, such as a Logitech MX Master's, sends a stream, and a lower value (8, say) slows it. The dashboard reads it when it starts.
19. `SITREP_TUI_SPLASH=<on|off>` is whether `sitrep dash` starts with a radar that sweeps in the middle of the screen until it has read the sessions, for at least a second (default `on`). Any key skips it, and a screen smaller than the radar goes straight to the waiting line. `sitrep dash --no-splash` does the same as `off` for one run. The dashboard reads it when it starts.

## The themes

Besides `default`, `pastel`, `rainbow`, `high-contrast` and `mono`, described above:

| Theme | Mood |
| --- | --- |
| `ocean` | blues and steel, with sand (olive on a dark terminal) for what needs you |
| `forest` | moss, bark and olive, with amber (crimson on a dark terminal) for what needs you |
| `homebrew` | neon phosphor green with amber, for a black terminal |
| `red-sands` | terracotta and sand, with teal for what needs you |
| `novel` | sepia paper tones, for a light terminal |
| `nord` | cool gray-blue, after the Nord palette |
| `solarized` | after the Solarized palette |
| `winter` | icy blues, with frost violet for what needs you |
| `spring` | fresh green, with blossom pink for what needs you |
| `summer` | sun orange and sea blue |
| `fall` | rust, ochre and olive |
| `eighties` | neon pink and cyan on deep purple, with hot pink for what needs you |
| `blues` | midnight indigo and smoke, with trumpet brass for what needs you |
| `reggae` | green, gold and red on warm black: gold for what needs you on a light terminal, red on a dark one |
| `opera` | burgundy velvet and gold leaf, ivory on a light terminal |
| `metal` | black, chrome and blood red |
| `bossa-nova` | a 1960s album sleeve: sea-foam, sand and coral |
| `hip-hop` | a gold chain, purple and concrete |
| `disco` | gold and mirror-ball silver on burgundy |
| `punk` | acid yellow and red on black |
| `vaporwave` | pink, cyan and lavender, with mint (teal on a dark terminal) for what needs you |
| `desert-night` | indigo sky, sand and a coral flare |
| `tokyo` | rain on neon: teal and magenta, with amber for what needs you on a light terminal |
| `arctic` | ice, snow and a single orange parka |
| `volcano` | charcoal and ash, lava orange and ember red |
| `tropical` | lagoon teal and palm green, with hibiscus pink for what needs you |
| `sunset` | violet dusk and apricot sky |
| `candy` | bubblegum pink, mint and lemon |
| `coffee` | espresso grays and caramel |
| `terminal-amber` | an amber screen from 1982 |
| `paper` | navy ink on newsprint, with red pencil for what needs you |
| `gameboy` | four olive greens, as on a handheld from 1989 |
| `cvd-safe` | blue and orange only, apart in lightness, for red-green color blindness |

A theme is six colors, each with a light and a dark value, and sitrep picks the side your terminal is on. It never sets the terminal's own background, so a theme cannot repaint the window, only the bars, the rows and the marks. `SITREP_COLORS` changes single colors of any theme.

`sitrep.conf` holds `NAME=value` lines, with single quotes, double quotes and backslashes understood. It is read and never run, so it can hold no commands, and setup replaces or removes only its own `SITREP_HUD_CMD` line and its block of examples. A line that starts with `#` is a comment and is ignored. Setup keeps a block at the end of the file that lists every setting above, commented out with its default, between `# >>> sitrep settings` and `# <<< sitrep settings <<<`. Uncomment a line there or, better, put your own line above the block, since setup replaces the block as a whole each time it runs (and `/sitrep:setup remove` takes it out).
