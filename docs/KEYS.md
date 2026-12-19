# Dashboard keys

Status: the first round is built (0.7.0), and later changes are listed under First Round and Later (the table of keys below is as of 1.2.0, and a test fails when it lacks a key that a screen handles). Reviewed once. `q` going back from a sub-screen is already done (0.6.0). Changes from the review: `ctrl+f` and `ctrl+b` are dropped (tmux takes `ctrl+b`), `O` and `yy` wait, `ctrl+d` keeps the page size it has, per-screen help is a later round.

## Purpose

The dashboard's keys grew one feature at a time, and the same letter now means different things on different screens. This document states the conventions the keys follow, lists the keys as they are, and recommends a keymap that borrows from vi for movement and editing and from top and htop for the list itself.

## Conventions

1. One meaning for a key on every screen, unless the screen itself differs (a list against a line of text). Where a key does differ, the footer of that screen shall show it.
2. Movement is vi's, everywhere there is a list: `j` `k` and the arrows, `g` `g` and `G` for the first and last row, `ctrl+d` `ctrl+u` for half a page and `ctrl+f` `ctrl+b` for a page.
3. A change to a queue is vi's too: open a line (`o`, `O`), delete a line (`dd`), yank a line (`yy`), change a line (`enter`). Anything that deletes asks first, as it does now.
4. The list itself follows top: `x` exits (it was `q`, before `q` became the queue), `?` helps, `/` filters, `s` sorts, `ctrl+l` redraws, and `r` refreshes. Keys that rewrite state use a capital letter or two keys, so a slip cannot do it.
5. `ctrl+c` quits from everywhere, and `esc` always means cancel or go back one step, and never quits. `x` exits from every screen that has keys, and `q` opens the selected session's queue (and closes it in a queue).

6. A line that is being typed is a line of text, so its keys are a shell's (the Line row of the table), whatever they mean on the screen under it: `ctrl+d` deletes a character there and pages down in a list, `ctrl+u` deletes to the start there. Inside tmux `ctrl+b` never arrives, and `←` does the same. On macOS, `alt+b`, `alt+f` and `alt+d` arrive only when the terminal sends Option as Meta; otherwise they type a letter, and `alt+←` `alt+→` move by word in iTerm2 and cmux.

## The Keys Today

| Screen | Keys |
|---|---|
| Cards, Table and Wall | `x` exit, `q` the session's queue, `tab` `shift+tab` `h` `l` `←` `→` switch tab, `j` `k` `↑` `↓` `home` `end` `gg` `G` `ctrl+d` `ctrl+u` `pgdn` `pgup` move, `enter` jump, `y` copy the id, `Y` copy the resume command, `b` branch: after a topic line (enter starts, with or without one), a new tab beside the session, in tmux or cmux when the dashboard runs inside it or in iTerm2, runs `sitrep branch <id>`; where none can open one, read-only, or for an ended session, it copies that command and says why, `R` resume an ended session: after a question, a new tab beside the dashboard's own runs `sitrep resume <id>`, in tmux, cmux or iTerm2 as for `b`; elsewhere or read-only it copies that command, `z` snooze, `/` filter, `n` name, `i` inbox, `1`-`9` take an inbox item (asks), `p` prune, `v` `space` detail, `.` show or hide ended, `C` the color tool, `s` sort, `S` size (Cards and Wall), `h` `l` `j` `k` the tile left, right, above and below (Wall), `r` refresh, `?` help, `esc` clear the filter |
| Detail | `esc` `backspace` back, `enter` `y` `Y` `b` `R` `z`, `h` `l` `←` `→` previous or next session, `j` `k` `↑` `↓` `space` `pgdn` `ctrl+d` and `pgup` `ctrl+u` scroll, `gg` `G` `home` `end`, `q` `i` the queues, `v` close, `x` exit, `?` help |
| Queue | `esc` `backspace` back, `i` `q` the other queue (the key of the open queue closes it), `j` `k` `↑` `↓` `gg` `G` move, `o` `a` add, `enter` `E` edit, `dd` `delete` remove (asks), `K` `J` `T` move, `m` send, `t` take (inbox), `P` pin, `U` unpin, `x` exit, `?` help |
| Line (add, edit, pin, name, topic, filter) | `enter` save, `esc` cancel (in the filter: `enter` keeps it, `esc` clears it, and `↑` `↓` move the selection, as the filter is one row); `←` `→` and `ctrl+b` `ctrl+f` a character, `alt+←` `alt+→` and `alt+b` `alt+f` a word, `home` `end` and `ctrl+a` `ctrl+e` the start and the end, `↑` `↓` a wrapped row; `backspace` `delete` (`ctrl+d`) a character, `ctrl+w` `alt+d` (`alt+backspace` `alt+delete`) a word, `ctrl+u` `ctrl+k` to the start or the end; every other key is text; a name is saved with its spaces as hyphens, as a name has none |
| Question | `y` `n` `esc`; the footer of a filter lists its keys and not the keys of the tab |
| Splash (at start) | any key skips the radar, and does nothing else; `ctrl+c` quits |
| Mouse (`--mouse`) | a click selects a row, and a double click jumps; the wheel does what `↑` `↓` do, except in a line, the filter or a question |

## What Was Wrong With Them In 0.7.0

1. `a` adds an item in a queue and does nothing on the tabs. Showing the ended sessions is `.`, which nothing else uses (it was `a` before, and `a` in a queue adds). In a queue, `t` outside the inbox and `P` and `U` in the inbox say what they work on, and do nothing else.
2. `t` takes an inbox item and `T` moves an item to the top, one shift apart, and only `t` asks.
3. Only the detail view pages. The tabs and the queue have `home` and `end` and nothing between.
4. The tab footer lists five keys, of which `s sort` does nothing on Cards, and leaves out `enter`, `/`, `n`, `z`, `i` and `q`.
5. The help is one flat list in which the screens' different keys look like one set.
6. Nothing in the queue screen yanks, and `enter` does nothing there.

## First Round

The review cut the first round to what can be built without a new help state or a table of keys. In order:

1. `g` `g` and `G` go to the first and last row of every list, and to the top and bottom of the detail view, as `home` and `end` do. A lone `g` is held by one handler, ahead of the per-screen keys. The next key completes it or, if it is not `g`, is swallowed (`g` then `x` does nothing, as in vim). `esc` clears it, and so does any change of screen. There is no timeout, as in less and htop. The status bar shows the pending key (`g-`) while it waits.
2. The footers say what works on that screen. The tab footer drops `s sort` on Cards and lists `enter jump`, `/ filter` and `n name`, and `? help` stays last. Every footer is trimmed by priority, as `statusBar` is, so a narrow screen loses the least useful hint and never `? help`.
3. In the queue, `o` adds an item at the end, and `enter` edits the selected one. `a` and `E` stay as the same keys, so what is learned now still works. (`O`, add at the front, needs an add that takes a position, as two commands cannot hold the queue lock together.)
4. `h` and `l` switch tab, beside `←` `→` `tab` `shift+tab` `1` `2`. `ctrl+d` and `ctrl+u` page the lists and the queue by the same page that `ctrl+d` has in the detail view (a screen less a line), and `pgdn` and `pgup` do the same.
5. A number from `1` to `9` on a tab asks whether to move that inbox item into the selected session, and `y` does it. It takes the place of `1` and `2` as tab keys; `tab` `shift+tab` `h` `l` and the arrows still switch. Added after the review, at the user's request.
6. `m` in a queue opens a short list of the places to send the selected item: the inbox (unless the item is in it) and the running sessions other than the one it is in. `j` `k` `gg` `G` choose, `enter` sends it to the end of that queue (`sitrep move`, guarded by the item's text), and `esc` or `q` cancels. It is for the rare move between queues, so it takes two steps and has no key for each place. Added after the review, at the user's request.
7. `?` opens the help from every screen. The help state is checked first, and any key closes it, so a queue or a detail view that was open is open again after it.

8. `i` and `q` inside a queue switch to the other queue, and the key of the open queue closes it (0.16.1). Before, the other key did nothing, which the help and this document did not say.
9. `ctrl+u` and `ctrl+w` edit a line of typing, in the filter and in the name and queue prompts (0.16.1). Since 1.6.7 the filter is the same line editor as the others, with a cursor and every key of the Line row. The footer of the filter lists the keys that work while typing, and the detail footer lists `enter`, `z` and `y` (0.16.1).
10. In the name prompt, the first character typed replaces the current name, and backspace, `ctrl+u` and `ctrl+w` edit it (0.16.3). The help says that `1-9` takes an inbox item, as the footer does, and explains the fade of the `●` color and `idle?`.
11. A key that does nothing says so in the status bar (`x is not bound, ? for help`), which the next key press clears when it is a printable character on a tab, in the detail view or in a queue. Escape, modifier keys, the arrows and the second key of `gg` and `dd` say nothing, and neither does text in a prompt, a filter or the color field. The filter hides what does not match, so `j` and `k` are the matches and there is no `n` for the next one.
12. `q` opens the selected session's queue on a tab and in the detail view, and in a queue it closes that queue (`i` does the same for the inbox); `e` was this key and is unbound now. `x` exits the program from the tabs, the detail view, the queue screens and the color tool (which asks about an unwritten change first), and answers nothing when a question is open; in a queue the item is removed by `dd` or the delete key, and `x` no longer does it, so that a key has one meaning. `esc` never exits, and `ctrl+c` exits from everywhere. There is no `:` line: a colon is a key that does nothing, and says so.
13. A key has one meaning on every screen where it is bound. A question or a list that is open takes `y`, `n` and `esc`, and nothing else, so `q` does not cancel one. `s` sorts and `S` sizes, on every tab that has the thing: the Cards and the Wall sort together, the Table has its own sort and no size. Where the same letter is used on two screens for two things, that is a flaw to remove.
14. In the color tool's field, a typed `#` or digit as the first key replaces the color, as in the name prompt; `h` `j` `k` `l` step the color, so other letters cannot start a value. On the Wall, `j` and `k` move only when there is a row of tiles in that direction.
15. `b` opens a Branch where a terminal can be driven: in tmux or cmux when the dashboard runs inside it, and in iTerm2 when it is running on macOS, tried in the jump's order. Anywhere else, in read-only mode, or for a session that has ended or has no terminal, it copies the command at once and says why, without asking.
16. `R` resumes an ended session (docs/RESUME.md) in a new tab beside the dashboard's own, in the same terminals as `b`, after a `y/n` question, as it starts a process. On a running session it refuses and points to `enter`. In read-only mode, or where no tab can be opened, it copies `sitrep resume <id>` at once and says why. The detail view of an ended session shows `R resume` in place of `b branch`, and no `enter jump`. `R` was free; it had been named for a Table sort, which is not planned now.

## Later

1. A help with a section for each screen, which wants a scrolling help (it is cut at the screen's height today) and a table of keys that the dispatch and the help both read.
2. `y` `y`. It clashes with `y` answering yes to a question, for a user who types `dd` and then `yy` out of habit. (`dd` is built: after `d` became free, it removes an item in the queue and asks as `x` does, and `x` and the delete key still work.)
3. `O`, as above. `u` undo, `<` `>` for the Table sort and `ctrl+l` (it repeats `r`) are possible, and none is needed yet.

## Not Planned

`ctrl+f` and `ctrl+b` (tmux takes `ctrl+b`, and `pgdn` and `pgup` page), number prefixes such as `5j` (the keys `1` and `2` are tabs), `H` `M` `L` and `zz`, top's `k` for kill and `W` for writing a configuration. Also not planned, as they belong to an editor and not to a status dashboard: registers, macros, marks, visual mode and a dot to repeat.

## Exceptions To The Conventions

1. In the detail view `h` `l` and the left and right arrows change the session, as they change the tab on the tabs, and `j` `k` and the up and down arrows scroll a line, beside the page keys. `g` `g` and `G` scroll, as `home` and `end` do.
2. `space` and `v` open the detail view on the tabs, and `space` pages in it, as vi and less use `space` for forward. (`d` was the detail key before 0.7.0; it is free, as vi uses it to delete.) `b`, which pages back in less, paged up in the detail view until 1.6.0; it branches on the tabs and in the detail view now (convention 1; the queue screen does not bind it), and `pgup` and `ctrl+u` page up. The detail view has no status bar, so its bar shows the question `b` asks, and what a key just did, in place of the hints for a moment.
3. `enter` jumps on the tabs and edits in the queue screen, and `y` copies on the tabs and answers a question in the queue screen. A screen's footer shows what its keys do.

## Tests

A test presses each documented key on its screen and checks what happens, in place of a table of keys that does not exist. The new footers are drawn at the widths the tests use (1, 2, 10, 20, 30 and 80 columns) and none may be wider than the screen. The help text, the README and `sitrep help watch` change with the keys.

## Rollback Cost

Every key that exists today keeps working in this recommendation, except `q` in a sub-screen, which changed in 0.6.0, so a user of 0.6.0 loses nothing by it. New keys can be taken out without affecting the old ones.
