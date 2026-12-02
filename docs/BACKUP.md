# Backup and restore

Status: built (1.0.7): `sitrep backup`, and `sitrep restore` with its merge, `--replace`, `--with-conf` and the log entry. Invariant 11 of `AGENTS.md` states the rules. The sections up to "What it touches" are the design, as it was reviewed and then built; the commands are `sitrep help backup` and `sitrep help restore`. The recipes at the end say which commands were tried. The design was reviewed twice (against the code, and against the invariants). The user has chosen: restore merges by default, the logs are saved with the state and put back only by `--replace`, the commands are called `backup` and `restore`, `-y` is allowed for a merge, since the plan is printed first and the documents say how to keep an archive safe, and restore never recreates sessions.

## Claim

The queues and the inbox are the user's own list of work, and sitrep keeps them as plain files in `~/.claude/sitrep`. Today the only protection is whatever backs up that folder (Time Machine, a synced home folder). A user should be able to copy the state to a place of their own, such as a NAS, in one command that takes the queue lock so that the queues in the copy are consistent, and to put it back with another command that checks what it reads, shows what it would add, adds what is missing, and never removes anything unless it is asked to.

## What is worth saving

The state folder on the author's machine is 8.7 MB, of which 8.2 MB is `bin/` (the built program) and about 0.5 MB is `sessions/` (38 session folders). What a person would mourn is small.

| Saved | What restore does with it |
| --- | --- |
| `inbox.queue` | Merged into the inbox. |
| `sessions/<id>/queue` | Merged into the queue of the same session when its folder exists here, and into the inbox when it does not. |
| `sessions/<id>/alias` | Restored only for a session whose folder exists here, that has no name, when the name is free. |
| `sessions/<id>/notes`, `cwd`, `pinned` | Never restored. They are saved so that the plan can say what a queue was for (the Objective and the directory), and for a person who opens the archive. |
| `sitrep.conf` | Never restored, except `SITREP_THEME` and `SITREP_COLORS`, and only with `--with-conf`. |
| `log/current.jsonl`, `log/previous.jsonl` | Saved when the log folder exists, unless `--no-log`. Never merged. Put back only by `--replace`, line by line through the log's own reader (see below). |

Not saved: `bin/`, `update`, `sitrep.conf.bak.*`, `branches/`, and the files that describe a moment that has passed: `state`, `count`, `stamp`, `pending`, `lock`, `nudge`, `context`, `blocked`, `snooze`, `parent` and `report` (a Branch's link to the session it was forked from, and what it found, see BRANCH.md), and `continued` (where a conversation went after a /clear, see ADOPT-LINK.md).

Every folder of `sessions/` with a valid id is saved, with or without a `notes` file: a queue can be added to a session that no hook has seen yet, and its items must not be missed. Two ids that differ only in case are saved once (a restore refuses an archive that has both, since they are one folder on a disk that ignores case), and the second is reported. A backup of a state folder that is still in the old flat layout is refused, with a pointer to `sitrep migrate`.

## Why a built-in command

Every write goes through a temporary file and a rename, so a copy of one file is always whole. What is not true is that the whole folder is consistent. Only queue changes and alias changes take the folder's lock (`.queue.lock`, invariants 2 and 8): the hooks write `notes`, `cwd` and the rest as plain atomic renames, with no lock. So what the lock gives is a consistent **set of queues, inbox and aliases**: a `move` changes two queues in one locked step, and a copy that read one before it and the other after it would hold the item twice or not at all. The other saved files are each whole and not synchronized with one another, which does not matter, since restore does not use them.

A shell `tar` cannot take the lock (`flock` is not on macOS by default). A built-in command can, and it can check an archive when it comes back.

Time Machine already gives a usable copy of the folder, with a very small window around a `move`. This is for a copy that is consistent, that sits where the user chose, that can be carried to another machine, and whose restore adds items without clobbering the current state.

## The commands

### `sitrep backup [--no-log] <folder | ->`

1. It writes `sitrep-<host>-<UTC time>-<4 random hex>.tar.gz` into the folder. The folder must already exist: it is never created, so an unmounted NAS does not turn into a folder on the local disk by mistake (see the risks). It is resolved with `EvalSymlinks` once, since a NAS path is often a link, and everything after uses the resolved path. `<host>` is the host name with characters other than letters, digits, `_` and `-` replaced by `_`, as the history log does it. The state folder is found with `Locate`, so `SITREP_STATE_DIR` works.
2. With `-` the archive goes to standard output, so `sitrep backup - | ssh nas 'cat > …'` and `… | age -r … > file` work. It refuses to write to a terminal. sitrep has no network code and will not get any (invariant 10).
3. It takes the folder's lock (`state.Lock`, which waits about two seconds and then says busy), reads every file to be saved into memory, and releases the lock. About half a megabyte is read. The compression and the write, which may be slow, happen after the lock is released.
4. The history log is saved with the rest, as `log/current.jsonl` and `log/previous.jsonl`, when the `log/` folder exists (it exists only if the user has turned `SITREP_LOG=on`), because the user wants the audit trail kept with the state. `--no-log` leaves it out. The log is read under its own lock (the one `sitrep log` and the appends take), separately from the queue lock, and a log file is up to 10 MiB, so it is compressed and written after both locks are released, like the rest. Each file is read through `state.ReadFile` (a regular file, never a link, never blocking on a pipe). A session folder is found through `Store.Sessions`, and the files in it by their known names, never by walking the folder (invariant 5).
5. The archive holds `manifest.json` first, then the files, under the same relative names as in the state folder. The manifest has the format version (1), the sitrep version, the host, the time, and for each file its name, size and SHA-256.
6. It writes a temporary file in the destination (`O_EXCL`, mode `0600`, a random name beginning `.sitrep-backup-`), syncs it, and renames it to its final name. A half-written archive never has the name of a finished one. The write runs in a goroutine, and if it has not finished in 60 seconds the command removes its temporary file as well as it can, says so, and exits with an error. A stalled network mount cannot be interrupted from inside a program, so the temporary file may stay behind in that case, and the documents say how to recognize it.
7. On a NAS share the mode of a file may not be honoured, so the command prints a warning when the destination is not a local file system it can recognize. The archive holds the text of the user's queue items, the Objectives of their sessions, the directories they work in, and, with the log, the history of every change to them, so the documents say to put it where only the user can read it, or to pipe it through `age`.
8. It prints the path, the number of sessions, the items in the inbox and in all queues, and the size.

It changes nothing in the state folder, so it is safe to run from `cron` or `launchd` (the documents give both). It is not run from a hook: a hook must never hang (invariant 4), and an unreachable NAS can stall for minutes.

### `sitrep restore <archive> [--dry-run] [--replace] [--with-conf] [-y]`

**The archive is untrusted and unauthenticated.** The checksums in the manifest only catch a truncated or damaged file: an archive built by someone else has a manifest that matches. What such an archive can do is plant queue items, and a queued item is text that a user later sends to Claude as a prompt. Cleaning removes control characters, and cannot remove intent. So the plan shows the text of every item it would add, and the documents say to restore only archives you made.

1. **Reading and checking, all before any lock or write.** The whole archive is read and checked first, with the limits below, and the plan is made from what survived. Nothing is locked while the archive is read, so a slow NAS or a stalled pipe cannot hold the folder's lock.
   - Compressed size at most 16 MiB; expanded size at most 48 MiB, through a limited reader (a gzip bomb stops there); at most 2,600 entries (500 sessions of five files, and the inbox, the conf, two log files and the manifest make 2,505), 500 sessions, 4 MiB for one file (10 MiB for a log file), 5,000 items for one queue and 20,000 items added by one restore.
   - A single gzip member only, with nothing after the tar's end marker or after the gzip trailer.
   - Every entry's type must be a regular file. A link, a hard link, a device, a sparse file, a pax or GNU extension that changes a name or a size, a directory entry that carries data, an absolute name, a `..`, an empty name, a name over 128 bytes or one that is not printable ASCII is refused.
   - The first entry is `manifest.json` (at most 1 MiB, strict JSON: unknown fields refused). Every other entry must be in it, with the size and SHA-256 that it says, checked as the entry streams in. A format version above 1 is refused.
   - Each name must be exactly `inbox.queue`, `sitrep.conf`, or `log/current.jsonl`, `log/previous.jsonl`, or `sessions/<id>/<name>` where `<id>` passes `state.ParseID` and `<name>` is one of the saved names above. Names that differ only in case are refused (`sessions/ABC` and `sessions/abc` are two folders on Linux and one on macOS), and so is a repeated name.
   - Any refusal refuses the whole archive and changes nothing.
2. **Writing never copies bytes.** Every write goes through the same writer as the commands, so everything that the commands check is checked here (invariants 1 to 3): a queue item through the queue's writers, cleaned of control and format characters, one line, `queue.MaxItem` characters (the caller cuts, as the commands do), under the queue file limit (4 MiB); an alias through `Store.SetAliasFrom`. Paths are made by `Store.Path(id, name)`, never from the archive's name. Files are `0600` and folders `0700`.
3. **A plan first, with the text in it.** The plan lists, for each queue, the items it would add, cleaned and cut, in order (the list is complete whenever someone is going to be asked, and with `--dry-run`; with `-y`, which says nobody will read it, the first 50 are listed with the count of the rest, so that a question is never about items that were not shown), the sessions they come from (alias or id, and the Objective and directory read from the archive's `notes` and `cwd` when they are in it), the aliases it would set or skip and why, and what `--replace` would remove. It writes nothing until the user has said yes. `-y` answers yes for a program with no one to ask, and `--dry-run` stops after the plan.
4. **Merge, the default.** For each queue in the archive, the items that the current queue lacks are added at its end, in the archive's order. Items are compared by text, with multiplicity: an archive that has "x" twice and a queue that has it once adds one. Nothing is removed or reordered. The merge of one queue is one new queue writer, `Queue.Merge`, which takes the folder's lock once and does the comparison and the appends in that hold. The lock is taken per queue and only then, so a restore that finds it busy for a second queue stops with the first merged and says which were not. Running it again finishes the job, since a merge adds nothing twice.
5. **Where an item goes.** A queue whose session folder exists here, running or ended, is merged into that queue. A queue whose session folder is missing is merged into the **inbox**: after a disk loss or on another machine those sessions are gone, and a restored queue of a dead session would be stranded, and, once its folder is older than a day, not shown at all (the listing leaves out an ended session that has been quiet for 24 hours, and so does the count of stranded items). The inbox is always read. Restore never creates a session folder, so it cannot fill the dashboard with dead cards or plant a session that a user would jump to.
6. **Aliases.** An alias is set only for a session whose folder exists here, which has no alias, and when the name is free, all looked at again under the lock when it is written (`Store.GiveAlias`), so that a name the user gave between the plan and the write is never overwritten. Anything else is skipped and reported. Every alias that is set is listed in the result.
7. **`--with-conf`** restores `SITREP_THEME` and `SITREP_COLORS` only, through `conf.Edit` with its checks (`ValidTheme`, `ValidColors`), the old and new lines shown and the backup that `conf` always makes. Nothing else in `sitrep.conf` is restored: not `SITREP_HUD_CMD` (a command that runs every time the status line draws), not the log settings, not the update check, not the highlight codes (written raw into terminal output). This needs no change to invariant 9.
8. **`--replace`** makes each queue in the archive (and the inbox) equal to the archive's, for a user who wants the state as it was, through a new `Queue.Replace` under the lock. It is also the only way to put the history log back: the two log files in the archive replace the current ones, and a merge never touches the log. The archive's log is untrusted like the rest, so each line goes through the log's own reader and is written out again in the log's own form: a line that is not valid JSON, that has an op the log does not know, that is longer than the log's line limit, or that is a repeat of an earlier `e` is dropped, and the text fields are cleaned and capped. The files are written through a temporary file under the log's lock, `0600`, and the plan says how many lines it keeps and drops. The plan also says that the replace loses the entries made since the backup, and the pre-restore archive (which holds the current log) is what undoes it. It writes a backup of the current state first, to `<state>/backups/pre-restore-<UTC time>.tar.gz` (the folder `0700`, the file `0600`, never over an earlier file), and keeps the newest three, removing the older ones by their own names. The plan says how many items each queue would lose, and **`--replace` always asks**, even with `-y`, unless `--yes-replace` is given as well, so that a script that was told to merge cannot be turned into one that wipes queues.
9. **History log.** A restore writes one entry (a new op `restore`, with counts and no item text), not one per item, so that a large restore does not push the real history out of a 10 MB log. `sitrep log --op` help and completion list it.
10. It prints what it did and exits 0 only when every part of the plan was done.

### Not built, on purpose

- **Retention.** Deleting old archives from a NAS folder is the user's: the documents give a `find … -mtime +30 -delete` recipe. sitrep removes only files it made, by their own names.
- **Encryption and signing.** The archive is `0600` at best. A user who needs more pipes it through `age`. A later `--verify <key>` could check a detached signature, which would be what makes `-y` safe for an archive from elsewhere. Not in this design.
- **A schedule inside sitrep.** The documents give a `launchd` plist and a `cron` line.
- **Network copy.** Invariant 10.
- **Restoring sessions.** Notes, `cwd` and `pinned` are saved and not restored. A restore that creates sessions is a larger decision (what makes a restored session look alive, and what a user might jump to), and nothing in the use cases needs it.

## Keeping an archive from being tampered with

sitrep cannot tell who made an archive, so the protection is where the archive lives and what is checked before it is restored. The documents will say this, with commands that were tried:

1. **Control who can write.** Give the backups their own folder or share, writable only by the account that runs the backup, and read-only for everyone else. Nobody who cannot write there can plant an archive.
2. **Use snapshots.** A NAS that keeps read-only snapshots (ZFS, Btrfs, Synology) keeps an archive from being changed after the fact.
3. **Know what encryption proves.** `age -r <public key>` keeps the contents private, and anyone who knows the public key can make a valid file, so it says nothing about who made it. For tamper resistance, encrypt with a passphrase (`age -p`), or sign.
4. **Sign the archive.** `ssh-keygen -Y sign` makes a detached signature with an SSH key, and `ssh-keygen -Y verify` checks it before the restore. A built-in `--verify <key>` is a later option and is not in this design.
5. **Read the plan.** `sitrep restore --dry-run` prints the text of every item it would add. For an archive that the user did not make, that is the check that matters, and the documents say: restore only archives you made or trust.

## The log

With `SITREP_LOG=on` sitrep appends each queue change to `log/current.jsonl`. It is off by default, keeps 10 MB or 30 days, does not record the Progress and Now lines, and knows an item only by its text. It is an audit trail, not a copy of the state, so it cannot replace a backup: it is saved beside the state because the user wants the history kept. Merging a log is not supported: two logs from two moments interleave and fall under the same size and age limits, and a merge that is wrong loses real history. A replace is simple to say and to undo. It helps with one thing on its own: an item removed by mistake an hour ago is in `sitrep log --op queue.rm`, and `sitrep add` puts it back. A later `restore --from-log`, which would rebuild queues from the log, is possible and is not in this design.

## Recipes

Tried on macOS: the `ssh-keygen` signing and the `plutil -lint` of the plist, and the `-` output and input in the tests. Not tried: `age` (it was not installed), `launchctl` loading, `cron` and a real NAS, which are the user's machine.

**Every night, from `cron`** (`crontab -e`; give `cron` access to the disk under System Settings, Privacy and Security, Full Disk Access, or use `launchd`). The program is at `~/.claude/sitrep/bin/sitrep`, and `cron` has no `PATH` to speak of:

```
15 3 * * * "$HOME/.claude/sitrep/bin/sitrep" backup /Volumes/nas/sitrep 2>> "$HOME/sitrep-backup.log"
```

**Every night, from `launchd`.** Save as `~/Library/LaunchAgents/com.example.sitrep-backup.plist` (the paths are yours to change), then `launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/com.example.sitrep-backup.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>com.example.sitrep-backup</string>
  <key>ProgramArguments</key>
  <array><string>/Users/me/.claude/sitrep/bin/sitrep</string><string>backup</string><string>/Volumes/nas/sitrep</string></array>
  <key>StartCalendarInterval</key><dict><key>Hour</key><integer>3</integer><key>Minute</key><integer>15</integer></dict>
  <key>StandardErrorPath</key><string>/tmp/sitrep-backup.log</string>
</dict>
</plist>
```

The folder must exist when the job runs. If the share is not mounted, the command fails and says so, and makes nothing: it never creates the folder.

**A Mac and a share that is not always mounted** (several machines may back up into the same folder). The job should mount the share, make the folder, back up, and keep the newest archives of this machine only. Save this as a script, call it from the `launchd` plist above in place of `sitrep backup …`, and keep the password in the keychain (Finder, Go, Connect to Server, tick "Remember this password"). Tried against a folder that held another host's archives, with the mount stubbed out:

```bash
#!/bin/bash
# Nightly sitrep backup to an SMB share on macOS: mount it if needed, back up, keep the newest KEEP archives of this machine.
set -u
SHARE=smb://nas.local/home          # the share, with its password saved in the keychain (Finder, Go, Connect to Server)
MOUNT=/Volumes/home                 # where it appears
DEST=$MOUNT/sitrep-backups          # a folder in it, made if it is missing
KEEP=30
SITREP="$HOME/.claude/sitrep/bin/sitrep"

log() { printf '%s %s\n' "$(date '+%F %T')" "$*"; }
mounted() { mount | grep -q " on $MOUNT (smbfs"; }

mounted || osascript -e "mount volume \"$SHARE\"" >/dev/null 2>&1
mounted || { log "share not available, giving up"; exit 1; }
mkdir -p "$DEST" || { log "cannot create $DEST"; exit 1; }
"$SITREP" backup "$DEST" || { log "backup failed"; exit 1; }
log "backup ok"

# sitrep names an archive sitrep-<host>-<time>-<hex>.tar.gz, the host being this machine's host name with every character outside
# A-Za-z0-9_- replaced by _ and cut to 64. Prune only this machine's, and only if one was just written under that name.
host="$(hostname | tr -d '\n' | tr -c 'A-Za-z0-9_-' '_' | cut -c1-64)"
prefix="sitrep-$host"
if ! find "$DEST" -maxdepth 1 -name "$prefix-????????T??????Z-????.tar.gz" -mmin -10 | grep -q .; then
  log "no archive of $prefix was just written, so nothing is pruned"
  exit 0
fi
ls -1t "$DEST/$prefix"-????????T??????Z-????.tar.gz | tail -n +$((KEEP + 1)) | while IFS= read -r f; do rm -- "$f"; done
```

The prune takes the host name from the machine and not from sitrep's output, and does nothing unless an archive of that host was just written, so a wrong host name cannot delete another machine's files.

**To a machine you reach over ssh**, with no share: `sitrep backup - | ssh nas 'cat > /backups/sitrep-mbp-$(date -u +%Y%m%dT%H%M%SZ).tar.gz'`.

**Keeping the newest thirty of this machine's archives** (and the signatures that go with them). Counting archives and not days means that a month in which the job failed does not leave you with none, and counting them per host means that several machines can share one folder without the busy one pushing the others' out: the host is in every file name. Tried on a folder with two hosts' archives and signatures:

```
h=$(hostname | tr -d '\n' | tr -c 'A-Za-z0-9_-' '_')    # the host name as it is in the file names
ls -1t /Volumes/nas/sitrep/sitrep-"$h"-2*.tar.gz | tail -n +31 | while IFS= read -r f; do rm -- "$f" "$f.sig"; done
```

Run it on each machine, after its backup. sitrep never deletes in your folder.

**Knowing that the nightly job still runs.** `sitrep backup` keeps the time of the last archive that reached a folder (`last-backup` in the state folder). The status line says `Backup: the last one was 3 days ago (sitrep backup)` and the dashboard's status bar says `backup 3d old` once it is more than `SITREP_BACKUP_WARN` days old (2 by default, 0 never), but only to someone who has made a backup, so nobody is nagged who does not. `sitrep backup --last` prints it and exits 1 when there is none or it is that old, which is a health check for a script: `sitrep backup --last || osascript -e 'display notification "sitrep backup is late"'`. A backup that leaves something out (a link, a file that is too large) exits 1 as well and is not recorded as the last one; one that goes to `-` has no folder and is not recorded either. The record says that an archive was made, not that it is good: `sitrep restore --summary <archive>` reads and checks one, and prints what it holds, without a plan.

**Signing an archive, and checking it before you restore** (the only protection against an archive that someone else made, since the checksums in it are made by whoever makes it). Once: `ssh-keygen -t ed25519 -f ~/.ssh/sitrep-backup -N ''` and `echo "me $(cat ~/.ssh/sitrep-backup.pub)" > ~/.ssh/sitrep-allowed`. After a backup, `ssh-keygen -Y sign -f ~/.ssh/sitrep-backup -n sitrep sitrep-mbp-….tar.gz` writes `….tar.gz.sig`. Before a restore:

```
ssh-keygen -Y verify -f ~/.ssh/sitrep-allowed -I me -n sitrep -s sitrep-mbp-….tar.gz.sig < sitrep-mbp-….tar.gz && sitrep restore --dry-run sitrep-mbp-….tar.gz
```

A changed archive prints `Signature verification failed` and exits 255.

**Encrypting an archive** with a passphrase, which also stops anyone without it from making one that you will accept: `sitrep backup - | age -p > sitrep.tar.gz.age`, and later `age -d sitrep.tar.gz.age | sitrep restore --dry-run -` (the archive comes from standard input and the question is asked on the terminal). `age -r <public key>` keeps the contents private only: anyone who knows the public key can make a file that decrypts.

**Looking into an archive** without a plan: `sitrep restore --summary <archive>` checks it against its manifest and lists the inbox and each session (its name, its folder, its Objective, how many items). **One queue only**: `sitrep restore --only <session> <archive>` restores the queue of one session of the archive, named by its id or the start of it, by the name the archive has for it, or `inbox`. That is the way to get back an item that you removed by mistake without also getting back the ones you finished on purpose: a merge adds what a queue lacks, and cannot tell a mistake from a job done.

**Backup is one-way.** It is a copy and a way to put items back, not a way to keep two machines the same. Restoring each machine's archive on the other adds the items of every session that is not there to the inbox, again each time, and brings back items that were finished on the other side. For two machines, `ssh other sitrep add inbox 'text'` (see [REMOTE.md](REMOTE.md)) moves an item on purpose.

**Keeping where an item came from.** A queue of a session that is not here goes to the inbox as plain items, and the inbox does not remember the session. The plan says which each item came from; to keep that, save it: `sitrep restore --dry-run <archive> > restore-plan.txt`.

**Running sessions.** A merge only adds, so it is safe while sessions run. A `--replace` rewrites queues, and the plan marks the ones that belong to sessions that are running (`Queue deck (abcdef12) (running now)`) and says so in its question: an item that such a session adds while the replace runs is lost, so do a replace when nothing runs. If the list of running sessions cannot be read, the question says that it cannot tell.

**After a dead disk**: install sitrep, then `sitrep restore --dry-run <archive>`, read the plan, and `sitrep restore <archive>`. The sessions are gone, so the items of every queue arrive in the inbox, and `+take` or `1-9` in the dashboard moves them to the sessions you start. `--with-conf` brings back the theme and the colors.

**To undo a replace**: the state as it was is in `~/.claude/sitrep/backups/pre-restore-<time>-<hex>.tar.gz` (the newest three are kept, the one just made among them), and `sitrep restore --replace` of that file puts it back. The replace prints the command: `to undo this: sitrep restore --replace <that file>`.

**Signatures that someone else made.** An archive that you signed is checked by the recipe above. The history log in an archive is not evidence: a `--replace` puts back its entries as the archive has them, with its hosts, times and ids, cleaned and in the log's own form, so an archive that you do not trust can plant history that looks real.

## What it touches

| Place | Change |
| --- | --- |
| `internal/backup` (new) | Build the archive; read and check an archive; make the plan; apply it through the writers. |
| `internal/queue` | `Merge(id, []textsafe.Text)`, which adds what is missing under one lock hold and says how many it added and skipped, and `Replace`. Neither changes a format. |
| `internal/cli` | `backup` and `restore`, their help and completion (`help.go`, `completion.go`). |
| `internal/histlog` | The op `restore`, in the fixed set of ops, with help and completion for `sitrep log --op`. |
| `internal/conf` | Nothing: `--with-conf` uses `Edit` as it is. |
| `AGENTS.md` | A new invariant 11 (below). |
| Docs | This page becomes the reference; `README.md` gets a line under For Programs; recipes for `launchd`, `cron`, an ssh pipe and `age`; `docs/LOG.md` and `docs/SETTINGS.md` as they need. |

No new dependency: `archive/tar`, `compress/gzip` and `crypto/sha256` are in the standard library.

### Invariant 11, as it would be written

An archive that `sitrep restore` reads is untrusted and unauthenticated: its manifest checks integrity and nothing else. Restore reads and checks the whole archive, within hard limits on entries, bytes, sessions and items, before it takes a lock or writes anything. It accepts a single-member gzip of regular files with printable ASCII names from a fixed set, refuses case-fold duplicates, and writes only through the writers of the commands, with paths made by `Store.Path`, never from the archive. It never creates a session folder. It shows the text of every item it would add before it asks. It restores `SITREP_THEME` and `SITREP_COLORS` from `sitrep.conf`, through `conf.Edit`, and nothing else from it. `--replace` always asks, backs up the current state first, and keeps the three newest such backups. A restore logs one summary entry. `sitrep backup` changes nothing in the state folder, resolves its destination once, never creates it, writes a temporary file with `O_EXCL` and renames it, and refuses to write an archive to a terminal.

## Tests

1. A backup of a fixture holds exactly the saved names, with matching checksums, in a `0600` file, and `-` writes the same bytes to standard output, and is refused on a terminal. The log files are in it when the `log/` folder exists, left out with `--no-log`, and no error when there is no `log/` folder.
2. A backup taken while another process moves an item between two queues in a loop never holds the item in both or in neither (run with `-race`, many rounds). The same backup does not hold the lock while it writes (a held destination does not block `sitrep add`).
3. A destination that does not exist, that is a file, or that resolves through a link to a file is refused. A temporary file is never left behind after a failure, apart from a write that times out. An old-layout state folder is refused.
4. A hostile-archive set, written with a small tar builder in the test helpers, each refused with no change to the state: a link, a hard link, a device, a sparse entry, a pax name, `../x`, an absolute name, a name with a control character or over 128 bytes, a repeated name, `sessions/ABC` with `sessions/abc`, an entry not in the manifest, a wrong checksum, a wrong size, a manifest that is not first, an unknown manifest field, a manifest of version 2, a gzip bomb, a second gzip member, bytes after the end marker, 2,001 entries, 501 sessions, an oversized entry, 5,001 items in a queue, an invalid session id, `inbox` as a session, and a session file with a name that is not saved.
5. Hostile content in a good archive (escape sequences, bidi, a 20,000 character item, an alias with a space) comes out cleaned and capped, in the plan as well as in the files.
6. The plan prints the text of every item it would add, and writes nothing without a yes. `-y` skips the question and not the plan. `--replace -y` still asks, and `--replace -y --yes-replace` does not.
7. Merge: items added at the end in order, duplicates by multiplicity, nothing removed, idempotent (a second restore adds nothing), the queue file limit respected (`ErrFull` reported, the rest listed, nothing lost), the lock taken per queue and never while the archive is being read (a stalled reader does not block `sitrep add`), and a busy lock on the second queue leaves the first merged and the failure named.
8. Sessions: a queue of an existing session merges into it, a queue of a missing one goes to the inbox with no folder made, an alias is set only for an existing session with no name and a free name, and each is reported.
9. `--with-conf`: only `SITREP_THEME` and `SITREP_COLORS`, never `SITREP_HUD_CMD`, the log settings, the update check or the highlight codes, with the old and new lines shown and a backup made.
10. `--replace`: the pre-restore archive exists and is owner-only, only the newest three are kept, and the plan counts what would be lost.
11. One log entry per restore, with counts and no text. A merge leaves the log files as they are. `--replace` puts the log back through the log's reader: invalid lines, unknown ops, over-long lines and repeated `e` values are dropped and counted in the plan, escape sequences in text are cleaned, and the pre-restore archive holds the log that was replaced.
12. A round trip on a second throwaway `HOME`: backup there, restore here, and `sitrep ls --json` shows the items.

## What a replace does and does not promise

- **The state as it was is saved whole, or nothing is replaced.** A queue or a log file that a backup cannot read (a link, a file that is not regular, one over its size limit), a state with more than 500 sessions or more than a restore would read, and a disk that cannot be written, each refuse the replace and change nothing. A replace of what is the archive's already says so and saves nothing.
- **It is whole queues, and in order.** A busy lock stops the queues, and the names, the settings and the log are not touched either, so that what is done is not a mixture of two states. Run it again: a replace is repeatable. Each run saves the state as it then is, so repeated runs push the first saved state out of the newest three; the one just written is never the one that is removed.
- **A queue file holds 4 MiB.** A replace that would write more says how many items did not fit, in the plan and in the result.
- **Entries that arrive meanwhile can be lost.** The plan's list of what is lost was made before the question, and an item added to a queue since is lost too (it is in the saved state if it was added before the replace began). An entry that the history log appends while the log is replaced may be lost, since appends do not take the log's lock, and a crash between the two renames of the log's files leaves the new previous file with the old current one. Both are narrow, and the saved state has the log as it was.

## Risks

- **An unmounted NAS.** A mount point that is a plain folder on the local disk would receive the archive. `backup` refuses a folder that does not exist, and the documents say to use the mount's own path (`/Volumes/nas/…` on macOS, which goes away when unmounted). sitrep can tell no more than that.
- **An archive from someone else.** Planted queue items are the attack, and the defence is that the plan shows them and the user says yes. `-y` is for the user's own scripts. A signature check is the proper answer and is left for later.
- **Merge by text.** Two items with the same text are one item to the merge, up to their count. Someone who edited an item between the backup and the restore gets the old text back as a new item. That is what a merge that never removes does, and `--replace` is the answer.
- **The archive format.** A fixed set of names and a version in the manifest keep it small; a later version may add names, and an older restore refuses what it does not know and says which version it needs.
- **The share's file modes.** SMB and NFS may ignore `0600`. The command warns, and the documents say what to do.
- **Size of the queue merge** is bounded by the queue file limit (4 MiB). A restore that would pass it adds what fits and reports the rest.

## Open questions

None. The decisions were: restore merges by default; the logs are saved and put back only by `--replace`; the commands are `backup` and `restore`; `-y` is allowed for a merge; restore never recreates sessions.
