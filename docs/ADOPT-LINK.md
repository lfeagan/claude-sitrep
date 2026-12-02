# The adopt link -- following a conversation through /clear

Status: built (1.6.1). Reviewed once as a design. Changes from the review: only the adopt that the current session runs after a `/clear`, without `--merge`, writes a link, as adopt is also how a user takes over an unrelated queue; a link is not followed once its old session is live again or has been written to since; a link is refused from a session that a resume moved on; adopt's own check of a terminal that is still open follows the same chain as the dashboard; a Branch whose parent resolves to itself has none; and the order of adopt's checks is fixed.

## Purpose

sitrep follows a conversation from one session id to the next in two places: to find the terminal tab that shows a background session (the jump, and `b` opening a Branch beside its parent), and to find a Branch's parent as it is now (`sitrep report`, the listing). Today the only link it follows is Claude Code's own: a resume writes a `continued-in` line at the end of the old transcript. A `/clear` writes nothing, so the chain stops there. This document adds a second link, written by `sitrep adopt`, the one moment when the user says that a new session continues an old one.

## The Case That Fails

On 2026-12-02 the user's left cmux tab ran `claude --resume 4c792f00…`, which moved the conversation into a background session as `11b043a7…`, and the transcript of `4c79` says so. A `/clear` in that background session then started `95cf2c64…` (sitrep-code) in the same process, and the user ran `sitrep adopt 11b0` in it. No transcript names `95cf` as the successor of `11b0`. So the tab's client leads to `11b0`, which is not live, and the dashboard finds no tab for sitrep-code: `enter` cannot jump to it, and `b` copies the command where it should open a tab.

## When Adopt Writes the Link

1. Only `sitrep adopt <from>` in its one-argument form, where `<to>` is the session that runs it (`CLAUDE_CODE_SESSION_ID`), and only without `--merge`. That is the form for a `/clear`. The two-argument form and `--merge` are also how a user takes over another session's queue, which says nothing about where a conversation went, so they never write one.
2. Not from a session whose transcript ends in a `continued-in` line: a resume moved that one on, and Claude Code's own link is the true one.
3. Not when it would close a loop: when `<from>` can be reached from `<to>` by links of either kind.
4. The link is the file `continued` in `<from>`'s folder, `<to>`'s id on one line, written last, after the items, the name, the pin and the parent, in the same hold of the queue lock, by rename, owner-only (invariant 2). A failure before it leaves no link, and running adopt again writes it.
5. Adopt's checks run in this order: the sessions are there; `<from>` has ended (below); what there is to move, the link counted; the conflicts, without `--merge`. So a conflict refuses everything, the link too, as a conflict refuses today. With nothing else to move and no link yet, adopt records the link alone and says `linked 11b0 to 95cf`. That is how the user's sessions from before this change get theirs: `sitrep adopt 11b0` once more. With the link there and nothing to move, it says `nothing to adopt`, as today.
6. An adopt from the same session into another replaces the link and says which one it replaced. A link it may not write (2, 3) is left out with a line that says why, and the rest still moves.
7. `--dry-run` says what it would link. The history log records a link and a replaced one, as it records the rest of an adopt.

The checks that need transcripts (2, 3) are a function that the command passes to `Queue.Adopt`, as `ended` is now, and that runs under the lock.

## Reading and Following It

1. `Store.Continued(id)` is the only reader. It accepts a first line that passes `state.SessionID` and is not `id` itself, from a regular file that is not a link, at most 128 bytes, as `Store.Parent` does (invariant 3). `continued` is a row in `state.SessionFiles`, not saved in a backup, listed in `docs/STATE-LAYOUT.md` and `docs/BACKUP.md`.
2. `live.Next(configDir, store, live set, id)` gives the session a conversation went on as: the transcript's `continued-in` when there is one, and else the adopt link, when it still holds. It holds while the old session is not live in the registry, and while the old transcript has not been written since the link was (its modification time is not after the link's). Both fail when the user goes back to the old conversation: `claude --resume 11b0` makes it live, and writes to it, and from then on a tab that shows it is its own client again, not `95cf`'s.
3. Every place that follows links calls `Next`, within the bound each has now (`maxChain`, 8 hops):
   1. `live.Clients`, through the `next` that `snapshot.clients` passes in. In the case above, the tab's client leads through `4c79`, `11b0` and the adopt link to `95cf`, which is live and in the background, so the tab is its client: the jump and `b` find it.
   2. The snapshot's windows, which are built from the clients: the tab session `4c79`, whose own process is that client, becomes the window of `95cf`. It folds (is hidden) when it holds nothing, and `95cf` gets `continued_from: 4c79`, as for a resume. `docs/JSON.md` says that `continued_from` follows an adopt link too.
   3. `live.Continues`, which adopt asks whether a session that still has a terminal open was moved into the adopting one, so that the dashboard and adopt agree: a session the dashboard shows as a window can be adopted from.
   4. `sitrep branch` and `sitrep report`, which follow a parent to its newest id, and `snapshot.Builder.parents`, which names a Branch's parent as listed. A parent that resolves to the Branch itself is none.

## What Does Not Change

The hook, the status line and the summarizer do not read the link. A `/clear` that the user never adopts stays unlinked.

## Not Chosen

The SessionStart hook could link a `/clear` by itself: it sees `source: "clear"`, and if every session's hook recorded the pid of its Claude process, the new session could find the old one that ran in the same process, with no adopt at all. It would link every `/clear`, adopted or not. It was not chosen for now, as it adds work to every session start (invariant 4) and leans on Claude Code keeping the same process through a `/clear`, which is how it behaves today and is not promised. The adopt link costs nothing until the user adopts.

## Also Changes

The help of `adopt`, item 9 of `docs/QUEUE.md`, and the `sitrep-queue` skill say that adopting after a `/clear` also tells sitrep that this session continues that one.

## Tests

1. `adopt`: the link after a move, and alone; none with two arguments, with `--merge`, from a session with `continued-in`, for a loop, or after a conflict; a replaced link; `--dry-run`; the output lines and a scenario golden in `internal/cli/testdata`; a log entry.
2. `Store.Continued` with a link, a pipe, a huge file, a bad id and its own id, each read as none.
3. `live.Next`: `continued-in` first; a link whose old session is live, or whose old transcript is newer, is not followed.
4. `live.Clients` and the snapshot in the case above, with a fake `ps` and registry: the client and the window of `95cf`; after `claude --resume 11b0`, neither.
5. `sitrep report` reaches a parent that was cleared and adopted; a Branch adopted into its own parent's successor has no parent; `sitrep branch` forks the adopting session.
6. The jump and `b` find the tab of the case above, with the captured `cmux top`.

## Rollback Cost

An older program ignores the file, and the chain stops at `/clear` again, as it does today. Nothing needs undoing.
