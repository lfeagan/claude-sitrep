# The dashboard's line editor -- a cursor, and room for a long item

Status: built (1.6.3), reviewed once as a design. Changes from the review, which ran textarea in scratch programs: only the keys listed below are bound, and every other binding of textarea (its clipboard paste and copy, selection, select-all, case and transposing keys, paging) is off, as its paste reads the clipboard past our cleaning; typed and pasted text is cleaned before the field sees it, and a key with ctrl or alt that is not bound types nothing; the cursor does not blink, so no ticks are routed and screens can be compared; the field takes the bar's style on a bar, so the bar's background has no gaps; `E` refuses an item that holds U+FFFD or another character the field would drop, rather than change it unseen; the footer of the queue screen says how to save and cancel while a line is open; and the catalogs' prompt texts lose the `▏`, as the field draws its cursor.

## Purpose

The lines the dashboard opens for text (add `a`, edit `E`, pin `P`, name `n`, the Branch's topic `b`) only append at the end, and `backspace`, `ctrl+w` and `ctrl+u` delete from the end: there is no cursor, so fixing a word in the middle means deleting everything after it. Items can now hold 4,000 characters (QUEUE-LENGTH.md), and `E` refuses to edit one longer than the line's 200. This replaces the line with the `textarea` of Charm's `bubbles`, which has a cursor, the keys people know from a shell, and soft wrapping, and lets `E` edit an item of any length.

## Why textarea

`charm.land/bubbles/v2` (v2.2.2) is built for the Bubble Tea and Lip Gloss versions we use. On 2026-12-02 a scratch program fed its two text fields key presses on combined characters (a flag, a skin tone, a family emoji, an `é` and a `한` written in parts). `textarea` moved its cursor by the whole visible character in every case, and `backspace` removed a whole emoji and only the accent or the last jamo of a letter written in parts, as macOS and most editors do. `textinput`, its one-line field, deleted one code point at a time and broke the emoji. So every line uses `textarea`, with one line or more.

## The Field

1. One type, `lineEditor`, wraps a `textarea.Model`: no prompt, no line numbers, no placeholder, the theme's colors, and `InsertNewline` bound to no key, so `enter` saves, as now, and an item stays one line.
2. Its height follows its text: one line while the text fits the width, and up to six as it wraps, after which it scrolls to keep the cursor in sight. Its width is the room the screen gives it.
3. Its limit is the line's: an item that `a` adds or `E` edits, `MaxItem` (4,000), as `sitrep add` takes, so `E` no longer refuses a long item and a long paste is not cut at 200 (since 1.6.7); a pin, `MaxTyped` (200); a name, 32; a topic, `MaxTopic` (80). The limit counts characters, as the commands do. When typed or pasted text does not all fit, the first hint of the line's footer says so (`full: 4000 characters at most`) until the next text that fits.
4. Pasted text and typed text are cleaned as they come in, as `addText` cleans them now: line breaks and tabs become spaces, and control and format characters are dropped (invariant 1). A paste that would pass the limit is cut at it.
5. The keys are textarea's: `←` `→`, `alt+←` `alt+→` (`alt+b` `alt+f`), `home` `end` (`ctrl+a` `ctrl+e`), `↑` `↓` between wrapped lines, `backspace`, `delete` (`ctrl+d`), `ctrl+w` and `alt+backspace`, `alt+d`, `ctrl+u` (to the start) and `ctrl+k` (to the end). `ctrl+b` and `ctrl+f` move a character, as in a shell; inside tmux `ctrl+b` never arrives, and the arrows do the same. `enter` saves, `esc` cancels and `ctrl+c` quits, before the field sees them.
6. The name line keeps its rule that the first character typed replaces the name it opened with, and that a key that moves or deletes keeps it to edit (`TestTypingReplacesTheCurrentNameInThePrompt` and the tests after it).
7. `ctrl+u` deletes to the start of the line, as in a shell, where it cleared the whole line before; with the cursor at the end, as it is when a line opens, it does the same.

## Where It Is Drawn

1. **The queue screen** (`a`, `E`, `P`): above the footer, its label (`edit item 3:`) on its own line and the field under it, as wide as the screen, one to six lines high. The list above gives up the rows.
2. **The tabs and the detail view** (`n`, `b`): on the status bar, after the label, one line high, as now. A topic or a name is short, so it rarely wraps; when it does, the line that holds the cursor shows.
3. The cursor is drawn by the field, as a block, and the `▏` of today goes.

## What Does Not Change

The filter (`/`) keeps its own line: it is typed for a moment, filters as it is typed, and has no text worth a cursor. The color tool's fields keep theirs. The commands that a line runs, and their checks (`--item` and the rest), are the same.

## Also

`docs/KEYS.md` gets the keys of a line, and the `?` help a row for them. `go.mod` gains `charm.land/bubbles/v2` and moves `rivo/uniseg` to the commit bubbles requires; only the packages imported (`textarea`, and what it imports) are built.

## Tests

1. Typing, moving and deleting in the middle of a text, with a combined character next to the cursor.
2. A paste with line breaks, tabs, an escape and a bidi control: one clean line, cut at the limit.
3. `enter` saves and inserts no line break; `esc` cancels.
4. `E` on a 4,000-character item opens it whole and saves it whole, with the `--item` guard of the old text.
5. The height: one line for a short text, six at most, the cursor in sight after `end` on a long one.
6. The name line's tests, unchanged, and the screens' golden files, whose cursor changes.

## Rollback Cost

The old line is about forty lines in `queue.go`; going back means restoring them and dropping the module.
