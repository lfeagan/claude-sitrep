// The texts below were taken from the bash help in bin/sitrep (tag bash-final) and are the contract.

package cli

// help holds the details of each command, shown by `sitrep help <command>` and `sitrep <command> --help`.
var help = map[string]string{
	"add": `usage: sitrep add <id> <text>

Append an item to a queue. The text is one line of at most 4000 characters; longer text
is refused, and line breaks become spaces. With - as the text, it is read from standard
input, which spares the shell's quoting: sitrep add 15f1 - < report.txt. Quote text that
holds shell characters such as ( ) ; or &. Text with paragraphs, from a Branch for its
parent, goes better as a Report (sitrep help report).

  sitrep add 15f1 'fix the flaky test (CI)'
  sitrep add inbox 'look at the nightly job'
`,
	"alias": `usage: sitrep alias [<id> <name> [--take] | <id> --off]

Give a session a name, to use wherever an id goes (sitrep ls sitrep). A name is 1 to 32
lowercase letters, digits and hyphens, starts with a letter, and is not 'inbox' or the
start of a session id. One session has one name, and a name taken by another session is
refused, so free it first with --off. A name held by a session that has ended can be
moved to this one with --take; that session loses it, and a running one is never
asked. With no arguments, list the names. An id always wins over a name, and a name
must match whole: 'sit' does not find 'sitrep'.

  sitrep alias c5d0 sitrep
  sitrep alias c5d0 sitrep --take
  sitrep alias c5d0 --off
`,
	"edit": `usage: sitrep edit <id> <n> <text> [--item <old text>]

Replace the text of item n, which keeps its place. The text is one line of at most 4000
characters (- reads it from standard input), and longer text is refused. It refuses when
the queue changed after it was read.
With --item, it also refuses unless item n is exactly that old text, for a program that
showed a list.

  sitrep edit c5d0 2 'add human friendly aliases for session names'
`,
	"rm": `usage: sitrep rm <id> [n] [--item <text>]

Remove item n (default 1) from a queue and print it. It refuses when the queue
changed after it was read, so it never removes a different item. With --item, it
also refuses unless item n is exactly that text, for a program that showed a list.
`,
	"done": `usage: sitrep done <id> [n] [--item <text>]

The same as rm, for an item that is finished: it removes item n (default 1) from a queue
and prints it. It refuses when the queue changed after it was read. With --item, it also
refuses unless item n is exactly that text. There is no separate done state.
`,
	"top": `usage: sitrep top <id> <n> [--item <text>]

Move item n to the front of a queue, so that it is the next item. With --item, it
refuses unless item n is exactly that text.
`,
	"reorder": `usage: sitrep reorder <id> <from> <to> [--item <text>]

Move the item at position from to position to. The other items keep their order. With
--item, it refuses unless the item at from is exactly that text.
`,
	"move": `usage: sitrep move <from> <to> [n] [--item <text>]

Hand item n (default 1) from one queue to another. Either side may be inbox. The item
is added to the destination before it leaves the source, so a failure can leave a
duplicate but never lose it. With --item, it refuses unless item n is exactly that
text, so a program that showed a list never moves a different item.
`,
	"adopt": `usage: sitrep adopt <from> [<to>] [--merge] [--dry-run]

Give a session the items, the name and the pinned Objective of one that has ended, in one
step: what you do after /clear, which starts a new session. <to> is this session, found
from CLAUDE_CODE_SESSION_ID, when it is left out. The items go after any that <to> has, in
their order, and reach <to> before they leave <from>. A session that is still running is
never adopted from, except one whose conversation a resume moved to <to>: its terminal
stays open, as the window of <to>. <to> must be a session that sitrep has seen, which it
is after its first prompt.

It refuses when both sessions have something of the same kind: <to> has items, a name or a
pinned Objective already, and so has <from>. --merge keeps the name and the Objective that
<to> has (those of <from> stay where they are, and are said), and adds the items after its
own. The Objective that the summarizer wrote is not moved; only a pinned one is. A Branch's
link to its parent moves too, to a session that has none. --dry-run says what would move,
and changes nothing.

Run in this session with only <from>, and without --merge, as after /clear, it also records
that the conversation of <from> goes on here, so that the dashboard finds the tab that
shows this session when that tab started <from>. Run again with nothing left to move, it
records only that.

  sitrep adopt 093b
  sitrep adopt 093b fe68 --merge
`,
	"branch": `usage: sitrep branch <id> [topic] [--plan] [--print]

Start a Branch of a session in this terminal: a new session with the whole conversation of
<id> so far, for a question that would only clutter it. The parent is not changed. Run it
in a new tab or pane; it becomes claude, resuming <id> as a fork, in the folder of the
parent. sitrep records the parent, lists the Branch under it, and pins the topic as the
Branch's Objective. A Branch and its parent share one folder, so a Branch that edits files
can trip over its parent.

--plan starts the Branch in plan mode. --print records the Branch and prints the command
to paste into a terminal within a day (a line for sh, bash or zsh), and starts nothing;
without it, sitrep branch needs a terminal, and claude on its PATH. In the dashboard, b
opens a Branch in a new tab beside its parent, in tmux, cmux or iTerm2, and passes the
topic as --topic-hex <hex>, so that no typed text reaches the shell.

  sitrep branch sitrep why-is-the-hook-slow
  sitrep branch 093b --plan
`,
	"resume": `usage: sitrep resume <id> [--print]
       sitrep resume --crashed [--since <duration>] [--print] [-y]

Resume an ended session in this terminal, from any folder: it becomes claude, resuming <id>
in the folder its conversation was started in, which is the only folder where claude finds
it. A session that a resume moved to a new id is followed to the newest one. A session that
is running is refused, as two processes would write one conversation.

--print prints the command to paste into a terminal (a line for sh, bash or zsh), and
starts nothing; without it, sitrep resume needs a terminal, and claude on its PATH. In the
dashboard, Y copies this command for the selected session, and R runs it in a new tab.

--crashed is for after a crash: it lists the sessions that stopped without ending within
--since (24h; also 90m or 4d), oldest first, asks [y/N], and opens a tab for each beside
this one, in tmux, cmux or iTerm2. A session that was quit, or that runs, is left alone.
-y answers yes; --print prints one line for each and opens nothing.

  sitrep resume sitrep
  sitrep resume 093b --print
  sitrep resume --crashed
`,
	"report": `usage: sitrep report <id>
       sitrep report --send [<id>] < report

Carry what a Branch found back to its parent. --send reads the Report from standard input
(at most 16 KB), saves it with the Branch, and queues one item on the parent that names the
Branch, gives the Report's first line, and says how to read the rest. <id> is this session,
found from CLAUDE_CODE_SESSION_ID, when it is left out. Sent again, the Report is replaced
and the item is not added twice. Without --send, it prints the Report of <id>. The parent's
context grows only when you take that item, and only by the Report.

  sitrep report --send < findings.md
  sitrep report cf7ed3b6
`,
	"config": `usage: sitrep config [list] [--json]
       sitrep config get <name>
       sitrep config set <name> <value> [--dry-run]
       sitrep config unset <name> [--dry-run]

Show the settings of sitrep.conf, in alphabetical order, with the value in use and where it comes from (the
default, the file or the environment of this shell), and change one line of the file at a
time. A name may be written without SITREP_ and in lower case. A value is checked before
anything is written: a switch is on or off, a number is in its range, a list holds known
names. set writes one line, saves the old file as sitrep.conf.bak.<time> first, and says
when the change shows; a running dashboard reads some settings only when it starts. A set
to the value the file already has changes nothing, and unset removes the line, so the
default applies. --dry-run says what would change. The color theme and the colors are
changed by sitrep colors, which shows them first.

  sitrep config
  sitrep config set queue_items 3
  sitrep config unset tui_mouse
`,
	"pin": `usage: sitrep pin <id> <text>

Set a session's Objective and stop the summarizer from changing it. Inside a session,
a prompt that starts with "+pin " does the same. See unpin.
`,
	"unpin": `usage: sitrep unpin <id>

Let the summarizer rewrite a session's Objective again.
`,
	"ls": `usage: sitrep ls [-a] [-v] [-n items] [id]
       sitrep ls --json [-a] [-n items | --full]

List running sessions with their state, queue, Objective and Now. With an id, list
that queue instead; an id of inbox lists the inbox.

  -a, --all   include ended sessions
  -v          add the Progress line, and list each queue
  -n items    how many items each queue lists; implies -v, and 0 gives the count and
              the next item only
  --json      print one JSON document for programs, see the README; -n caps the items
              in each queue, and --full lists them all

The default for -n is 5, or SITREP_QUEUE_ITEMS from the environment or sitrep.conf.
`,
	"snooze": `usage: sitrep snooze [--off] <id>

Say that a session which is waiting for you can wait: the dashboard stops drawing it as needing you, and shows a ○ in place of the ●. This is the command behind the z key. The mute ends by itself when the session changes: the next
prompt, or the end of the next turn (for a session at a permission dialog, until the dialog is over). A session that does not need you has nothing to snooze, and the command says so. ` + "`" + `--off` + "`" + ` (before or after the id) ends it at once. Only the JSON changes: the
` + "`" + `needs_input` + "`" + ` field turns false and ` + "`" + `snoozed` + "`" + ` turns true.
`,
	"log": `usage: sitrep log [--session <id>] [--op <op>] [--host <name>] [--since <time>] [-n <count>] [--json] [--clear]

Show the history log: a line for each change sitrep made to a queue, an Objective, an
alias, a snooze or a session, newest last. It is off until you set SITREP_LOG=on in
sitrep.conf (or in the environment). It keeps the text of items, in the state folder,
in log/, and never sends it anywhere. Each entry names its host, and a machine's log is
read on that machine (over ssh for a remote one).

  --session   only this session or queue (id, prefix, alias or inbox); a move shows for both
  --op        only this operation: queue.add, queue.rm, queue.edit, queue.move,
              queue.reorder, pin, unpin, snooze, unsnooze, alias, prune, session.start,
              session.end, restore, adopt.link
  --host      only entries of this host
  --since     only entries newer than this: 90m, 36h, 2d, or a date such as 2026-11-21
  -n          show the latest this many (default 50; 0 shows all)
  --json      one JSON object per line
  --clear     delete the log files, and nothing else

With --json, each line is an entry with the fields e, t, host, id, op and, when they apply, text,
old, from, to and dest. Process it with jq, not the raw files, which can hold repeats and a torn
last line:

  sitrep log --json -n 0 | jq -r 'select(.op=="queue.rm") | .text'

The log is kept to SITREP_LOG_MAX megabytes (default 10) and SITREP_LOG_DAYS days
(default 30), whichever is reached first, so it shows recent history, not all of it.
`,
	"prune": `usage: sitrep prune [-y | -k | --dry-run]

Mark each session that is no longer running as ended. For a session that still holds
queue items, ask whether to move them to the inbox.

  -y          answer yes to every question
  -k, --keep  mark the sessions ended, leave every queue where it is, and ask nothing;
              for a program with no one to answer
  --dry-run   say what would happen, and change nothing

The three options exclude one another.

It reads Claude Code's live-session registry and changes nothing if it cannot. It never
touches a running session or one under two minutes old, and never deletes a queue.
`,
	"dash": `usage: sitrep dash [--tab cards|table|wall] [--interval 3s] [--once] [--width n] [--quit-on-jump]
                    [--read-only] [--no-bell] [--no-hints] [--no-splash] [--demo]

--demo shows made-up sessions, read-only and without reading anything, to try the
dashboard before sitrep is installed.

A live full-screen dashboard of the sessions, with a Cards tab, a Table tab and a Wall tab (the
sessions as tiles, for many at once) and a status bar.
It reads the sessions itself and changes nothing except through the same fixed commands this
program has (prune, snooze and the queue edits), after a preview or a question. Without a
terminal it prints one frame, as ` + "`sitrep status`" + ` does.

Keys: up, down, j and k move the selection, gg and G go to the first and last session, and
ctrl+d, ctrl+u, pgdn and pgup move by a page; enter jumps to the session's tmux pane or cmux
surface; v or space opens the session in full (q and i open its queue and the inbox there); tab, shift-tab, h, l, left and right switch
tabs; a number from 1 to 9 asks whether to move that inbox item into the selected session
(y or n); . shows or hides ended sessions; s sorts the sessions, and S sizes the Cards and the Wall tiles; n names the session (an alias); y or
Y copies the session id or its resume command; z snoozes a session until it changes; / filters
the sessions (enter keeps the filter, esc clears it); i opens the inbox and q the selected
session's queue: there o (or a) adds an item (typed), enter (or E) edits the selected one, x
removes one after a y or n (dd, or the delete key), K and J move it up and down, T moves it to the front, m sends it to
another queue (a list of the inbox and the running sessions: j and k, then enter), P pins the
Objective and U unpins it, and in the inbox t takes the selected item into the session that was
selected, after a y or n, to the end of its queue; p prunes sessions that are gone, after a
preview and a y or n; r refreshes; ? lists the keys on every screen; esc goes back from a screen,
x exits from a screen that has keys, and ctrl+c from anywhere.

--once prints one frame as plain text and exits, --quit-on-jump leaves the dashboard after
a good jump, for a tmux popup, --read-only (or SITREP_TUI_READONLY=on) turns off p, z and every
other key that changes state, and --no-bell (or SITREP_TUI_BELL=off) stops the bell that rings
when a session starts needing you. --no-hints (or SITREP_TUI_HINTS=off) leaves the bottom row empty until something
happens there, where it names the keys when it is idle. --no-splash (or SITREP_TUI_SPLASH=off) starts without
the radar that sweeps until the sessions have been read, for at least a second; any key skips it. --mouse (or SITREP_TUI_MOUSE=on) makes a click select a row,
a double click jump, as enter does, and the wheel do what the arrows do; the terminal then selects text only with shift or option held.
`,
	"colors": `usage: sitrep colors [--light|--dark] [--read-only]

A full-screen tool for choosing the dashboard's colors. It draws a preview of every place a color
is used (the tabs and status bar, a session that needs you, one that was faded, recent activity,
a snoozed one, dim text, an error), on made-up sessions, and a list of the settings: the theme and
the colors accent, dim, hot, attn, error and snoozed. j and k move, enter edits a color or, on the
theme row, opens a gallery of the themes, each in its own colors (h and l move to the next theme without it). In the field, type #rrggbb or a number from 0 to 255, or step: h and l
turn the hue, j and k change the lightness, H and L the chroma (OKLCH, so a hue turn keeps the
lightness); up and down walk the 256 numbers when the field holds one. r resets a setting to the theme's own, t switches the preview between a dark and a
light terminal, and w writes.

w shows the old and new SITREP_THEME and SITREP_COLORS lines of sitrep.conf and asks. On y it
saves a backup of the file (sitrep.conf.bak.<time>, in the state folder, before every write), then
changes those two lines and nothing else, through a link when sitrep.conf is one. It stops, changing
nothing, when the file changed meanwhile. A running sitrep dash shows the change at its next
refresh. SITREP_THEME and SITREP_COLORS in the environment win over the file, so the tool says so
when they are set. --read-only (or SITREP_TUI_READONLY=on) turns off w. --light and --dark fix the
kind of terminal the preview shows, which is otherwise asked of the terminal.
`,
	"status": `usage: sitrep status [--tab cards|table|wall] [--width n] [-a]

Print one frame of the dashboard as plain text: for a script, a pipe or a quick look. -a includes
ended sessions.
`,
	"setup": `usage: sitrep setup [--remove]

Put the sitrep block on Claude Code's status line, keeping a status line that is already there
(such as Claude HUD) above it, and link sitrep into BIN_DIR (default ~/bin). It writes
~/.claude/settings.json, after a backup, and changes nothing when that cannot be done safely.
--remove takes it off again and restores the status line it wrapped. State in ~/.claude/sitrep is
kept. The plugin brings the hooks and the skill.
`,
	"hook": `usage: sitrep hook

Handle one Claude Code hook event, read as JSON from standard input: SessionStart,
UserPromptSubmit, Stop or SessionEnd. It keeps each session's Objective, Progress, Now and state,
answers the + commands (+pin, +, +inbox, +take) and starts the summarizer. It never fails and
prints nothing but a block answer. The plugin runs it; you do not.
`,
	"statusline": `usage: sitrep statusline

Print the sitrep block of the status line for the session Claude Code describes as JSON on
standard input, after the output of the status line saved by setup, if any. Claude Code runs it.
It also records how full the session's context window is (in the session's folder), for the CTX
column of the dashboard and the context field of ls --json.
`,
	"version": `usage: sitrep version

Print the version of this program. It matches the version of the plugin that shipped its source.
`,
	"completion": `usage: sitrep completion bash

Print a bash completion script. Add this to ~/.bashrc:

  eval "$(sitrep completion bash)"

It completes command names, flags, the values of --tab, and session ids (the shortest unique prefix
of at least four characters, and inbox where the command takes it).
`,
	"backup": `usage: sitrep backup [--no-log] <folder | ->
       sitrep backup --last

Save the state that matters in one archive: the queues and the inbox, the names and notes of
sessions, sitrep.conf (to read, not to restore) and, unless --no-log, the history log. It is
a gzipped tar file with a manifest of checksums, named sitrep-<host>-<time>-<hex>.tar.gz and
made in the folder, which must exist (it is never made, so that a share that is not mounted
does not turn into a folder on this disk). With - the archive goes to standard output instead,
for a pipe (sitrep backup - | ssh nas 'cat > sitrep.tar.gz'), and is refused on a terminal.

It takes the lock that queue changes take, for as long as it takes to read the files, so that
a move between two queues is in the archive once. It changes nothing in the state folder. It
gives up after 60 seconds, as a share that is not answering would hold it for ever.

The archive holds the text of your queue items, your sessions' Objectives and the folders you
work in, so keep it where only you can read it, and see docs/BACKUP.md for how to keep it safe.

When an archive has reached a folder, the time is kept in the state folder (last-backup). The status line
and the dashboard say so when the last backup is more than SITREP_BACKUP_WARN days old (2 by default, 0
never), but only to someone who has made one. --last prints it, and exits 1 when there is none or it is that
old, as a health check for a script.

  sitrep backup /Volumes/nas/sitrep
  sitrep backup --no-log ~/backups
  sitrep backup --last
`,
	"restore": `usage: sitrep restore <archive | -> [--dry-run] [-y] [--only <session>] [--with-conf] [--replace [--yes-replace]]
       sitrep restore --summary <archive | ->

Put what sitrep backup saved back. By default it merges: the queue items that a queue lacks are
added at its end, in the order of the archive, and a session's name is set when the session is
here, has no name, and the name is free. Nothing is removed, reordered or overwritten, so
running it again adds nothing. The queue of a session that is not here is added to the inbox,
and no session is made.

The archive is not trusted: the checksums in it only catch damage, and whoever makes an
archive can make its checksums. So the plan shows the text of every item it would add, all of
them, and asks [y/N] on the terminal. -y answers yes, for a program with no one to ask, and
then the plan lists only the first 50 items; --dry-run only shows the plan. Restore only
archives you made.

  --only <s>      restore only the queue of one session of the archive: its id or the start of
                  one, the name the archive has for it, or inbox. A merge cannot tell an item
                  that you removed by mistake from one that you finished, so this is the way
                  to get one queue back and not the rest of the day's work.
  --summary       check the archive and say what it holds (the inbox, each session with its
                  name, folder and Objective, and its items), with no plan and no question.
  --with-conf     also set SITREP_THEME and SITREP_COLORS from the archive's sitrep.conf, as
                  sitrep colors does, after saving the old file. Nothing else in the file is
                  read: a line such as SITREP_HUD_CMD is a command, and is never restored.
  --replace       make the queues in the archive, and the inbox, exactly what the archive
                  has, and put the history log back (each line checked and written again).
                  What the queues hold now and the archive lacks is lost, so the plan says
                  how much, and marks the queues of sessions that are running now (an item
                  that one of them adds meanwhile is lost). The present state is first saved
                  in the backups folder of the state folder (the newest three are kept) and
                  the command to undo the replace is printed. It ALWAYS asks, even with -y.
  --yes-replace   with --replace, answer yes: for a program that means it. -y says yes to a
                  merge, and a replace needs this second word so that a script written for
                  one cannot turn into the other.

  sitrep restore --dry-run /Volumes/nas/sitrep/sitrep-mbp-20261130T180000Z-ab12.tar.gz
  sitrep restore sitrep-mbp-20261130T180000Z-ab12.tar.gz
  sitrep restore --replace --with-conf sitrep-mbp-20261130T180000Z-ab12.tar.gz
`,
	"migrate": `usage: sitrep migrate [--dry-run]

Move the state of sitrep 0.4 and before, which kept every file of every session in ~/.claude/sitrep
(<id>.txt, .<id>.state and so on), into a folder for each session, ~/.claude/sitrep/sessions/<id>/.
Run it once, after /sitrep:setup has installed 0.5 or newer. It moves only files with those names,
keeps their modification times, never overwrites a file that is already in place, and deletes the
.prompt files that nothing reads any more. It is safe to run again. --dry-run says what it would do.
`,
	"help": `usage: sitrep help [command]

List the commands, or show the details of one. ` + "`sitrep <command> --help`" + ` shows the same.
`,
}

// helpAll is the list printed by `sitrep help`. Commands appear here as they are ported.
const helpAll = `usage: sitrep <command> [args]

  ls [id]                    list running sessions, or one queue
  add <id> <text>            append an item to a queue
  alias [<id> <name>]        name a session (--off removes the name), or list the names
  edit <id> <n> <text>       replace the text of an item (--item <old text> guards it)
  rm <id> [n]                remove an item and print it (--item <text> guards it)
  done <id> [n]              the same as rm, for an item that is finished
  top <id> <n>               move an item to the front of a queue
  reorder <id> <from> <to>   move an item to another position
  move <from> <to> [n]       hand an item to another queue (--item <text> guards it)
  adopt <from> [<to>]        take the items, name and pinned Objective of an ended session
  branch <id> [topic]        start a side session with the conversation of <id> so far
  resume <id> | --crashed    resume an ended session in its own folder, or all a crash ended
  report [--send] <id>       send a Branch's findings to its parent's queue, or print them
  config [get|set|unset]     show the settings of sitrep.conf, or change one of them
  pin <id> <text>            fix a session's Objective
  unpin <id>                 let the summarizer rewrite the Objective
  snooze [--off] <id>        mute the needs-you state of a session until it changes
  prune                      clear out sessions that are gone
  log                        show the history of changes, when SITREP_LOG is on
  dash                       live full-screen dashboard of the sessions and their queues
  colors                     choose the dashboard colors, with a preview
  status                     print one frame of the dashboard as text
  setup [--remove]           put sitrep on the status line, or take it off
  backup [--no-log] <dir|->  save the queues, inbox, names and notes to an archive
  restore <archive|-> [-y]   add what an archive has and the queues lack, or --replace (--dry-run shows the plan)
  migrate [--dry-run]        move state of version 0.4 and before into a folder per session
  version                    print the version of this program
  completion bash            print a bash completion script
  help [command]             this list, or the details of one command

An <id> is a unique prefix of a session id, or "inbox".
Add --help to any command for its details.
`
