# Longer queue items, and a Branch that knows what it is

Status: built (1.6.3), and reviewed once as a design. Changes from the review: `add` and `edit` refuse text longer than an item, as `add -` does, where they cut it before, as a cut report misleads at any length; `add -` reads at most four bytes a character and refuses more, and counts the cleaned text with no cut; a test holds the dashboard's field limit above an item's, as the dashboard passes an item's text back as the `--item` guard; `sitrep ls -v` fits each item to the width, as it fits the inbox's; the dashboard's filter searches the first 200 characters of an item; and `+take`'s answer marks a cut with `…`.

## Purpose

Two reports from a Branch (d104, of unifi) on 2026-12-02 showed two gaps. Its reports, passed to another session's queue with `sitrep add`, were cut at 200 characters, the most an item holds, and lost their point. And it did not know it was a Branch: its conversation began as a copy of its parent's, which names the parent's id, and nothing told it otherwise. This document raises the length of an item that a program writes, and has the hook tell a Branch what it is.

## Longer Items

1. **The limit.** `queue.MaxItem` becomes 4,000 characters. It is the limit of an item that `sitrep add`, `edit` and `move` write, that the listing (`ls`, `ls --json`, the dashboard) reads, and that a backup and a restore carry. An item is still one line: line breaks become spaces, as now. A text with paragraphs is a Report (`sitrep report`, 16 KB) and not an item.
2. **What stays at 200.** A new `queue.MaxTyped`, 200 characters, is the limit of what a person types: the `+`, `+inbox` and `+pin` prompts, which the hook answers, the dashboard's lines (`a`, `E`, `P`), and a pinned Objective from any source (`sitrep pin`, `adopt`'s move of a pin), as an Objective is a line on the status bar. The item that `sitrep report` leaves on a parent's queue keeps its first line to what fits in 200 characters, so the command at its end is seen.
3. **`sitrep add <id> -`** reads the text from standard input (at most 64 KB of it), at most 4,000 characters after cleaning (a longer one is refused, not cut, as a cut report misleads), so that a session passes a long report without the shell's quoting. `-` alone, after the id, means standard input; `sitrep add <id> - more` is the text `- more`, as now.
4. **The dashboard.**
   1. The queue screen draws an item at most six lines high, the last ending in `…`; the detail view draws it whole, as now.
   2. `E` on an item longer than the line holds (200) does not open the line, as saving it would cut the item: it says to use `sitrep edit`. The line does not grow to 4,000, as a line of that length is no way to edit a report.
   3. The cards and the status bar show the start of the next item, cut to their width, as now.
5. **Limits that follow.** A queue file may pass its 4 MiB limit by its last item, so backup's limit on a queue file becomes `MaxFileBytes` plus the most bytes an item can take (4,000 characters of up to four bytes, and a newline). The history log keeps at most 200 characters of an item's text, as it records changes and not the queue.
6. **Older programs.** A program before this change reads a long item, shows it cut to 200 characters, and leaves it whole in the file unless it rewrites that item (`edit`). A restore into an older program cuts it.

## A Branch Is Told What It Is

When the SessionStart hook records a Branch (`takeBranch`), it prints one line, which Claude Code adds to the Branch's context, as it adds the queue nudge:

`sitrep: this session is a Branch, <id8>, forked from <parent id8> (<parent's alias>). The conversation above is a copy of the parent's: its session ids, queue nudges and sitrep output were about the parent. This session's own queue starts empty. Send what you find to the parent with sitrep report --send, not with sitrep add.`

1. It is printed whatever `SITREP_QUEUE_NUDGE` says, and only once, at the start that records the Branch. A later start (a resume or a compaction) prints nothing, as the parent's text is far back by then.
2. It is English and fixed text, as every answer of a hook is (no catalog; invariant 4 and the i18n rules). It holds two ids, which `state.ParseID` passed, and an alias, which `ValidAlias` passed: no text a model wrote.
3. A hook that cannot print still records the Branch.

## A Session's Name for SendMessage

The second report from d104 was that it could not message its parent by the id sitrep showed. Claude Code's peers are named in its registry (`~/.claude/sessions/<pid>.json`, `name`), and that name, not the id, is what SendMessage takes: the parent `4f705ab0…` was listed all along as `unifi-6d`. sitrep reads the registry already, so it shows the name: `agent_name` in `ls --json`, a `Message:` line in `ls -v`, and an `Agent` row in the dashboard's detail view, for a running session. Claude Code makes the name up, from the folder or from a title a model wrote, and can change it, so it is read each time, cleaned and cut to 64 characters, and never stored. The line a new Branch is told, and the `report` and `sitrep-queue` skills, say to message by that name.

## Tests

1. An item of 4,000 characters through `add`, `add -`, `edit`, `move`, `ls`, `ls --json`, backup and restore, whole; one of 4,001 refused by `add -`, `add` and `edit`; a `-` from the dashboard, which runs `add` with no standard input, is the text `-`; line breaks from standard input become spaces.
2. `+`, `+pin`, `sitrep pin` and an adopted pin stay at 200; `sitrep report`'s item keeps its command.
3. The queue screen's six lines and `…`; `E` on a long item refuses and leaves it whole.
4. A queue file at its limit with one long last item passes backup.
5. The hook prints the line on the start that records a Branch, with the nudge off, and not on a later start or for an ordinary fork; the line holds the ids and alias and nothing else from state.

## Rollback Cost

An older program shows long items cut and leaves them in the file. A restore into it cuts them. Nothing else needs undoing.
