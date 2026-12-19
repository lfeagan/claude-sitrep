# German wording to review (de, draft)

These are the words that the dashboard shows when `SITREP_LANG=de` is set (or the locale is German). They are a first draft made by machine, and they need a native reader. For each line, please say if it is right, or write what you would say. The English is on the left, the draft German next to it, and where the text appears after that.

You do not need to read any code. Send the corrections as a list (the key, and the new German), or write them in the last column, and open an issue on GitHub.

## What to look at first

1. **Du, not Sie.** The draft speaks to the user as *du* (`für dich`, `drück .`, `mach das Fenster höher`), as German developer tools mostly do now. Say if *Sie* would be better.

2. **"Queue" is kept as a loanword.** The queue of follow-up work is *Queue* everywhere (`Queue:`, `QUEUE`, `in der Queue`), as German developers say *die Queue*. *Warteschlange* is the dictionary word, but it is long and would not fit the labels.

3. **Counts without a verb.** The top row says `● für dich: 2`, `laufend: 3`, `beendet: 6`, so that the verb need not agree with the number. Is that natural, or would `2 brauchen dich` read better?

4. **"Eingang" for the inbox.** Is *Eingang* clear, or would *Posteingang* or *Inbox* be better?

5. **"still?" for idle?** (it matches `Still` in the detail view) The session is working but has been quiet for ten minutes, so it may have been interrupted. The question mark says "maybe".

6. **"Kacheln" for the Wall tab** (a screen of tiles), and **"übernehmen"** for take (keys 1 to 9 put an inbox item at the end of the selected session's queue).

7. **The labels of a card** are `Ziel:`, `Fortschritt:`, `Jetzt:`, `Queue:`, and on narrow screens `Fortschr.:` and the one-letter `Z:`, `F:`, `J:`, `Q:`.

8. **Ages stay short and English** (`3m`, `2h`, `5d`): the code writes them, not the catalog.

## The words

The key is only for finding the line in the code. A placeholder such as {n} is a number, and {age} is a short age such as 12s, 3m or 2h; they must stay in the line.

### Tabs

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `tab.cards` | Cards | Karten | The three tabs at the top left. | |
| `tab.table` | Table | Tabelle | The three tabs at the top left. | |
| `tab.wall` | Wall | Kacheln | The three tabs at the top left. | |

### State words

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `state.working` | working | arbeitet | The state of a session, in the STATE column and on the cards. The age follows it, as in "wartet 3m". | |
| `state.waiting` | waiting | wartet | The state of a session, in the STATE column and on the cards. The age follows it, as in "wartet 3m". | |
| `state.idle` | idle? | still? | The state of a session, in the STATE column and on the cards. The age follows it, as in "wartet 3m". | |
| `state.ended` | ended | beendet | The state of a session, in the STATE column and on the cards. The age follows it, as in "wartet 3m". | |
| `state.running` | running | läuft | The state of a session, in the STATE column and on the cards. The age follows it, as in "wartet 3m". | |
| `state.blocked` | blocked | blockiert | The state of a session, in the STATE column and on the cards. The age follows it, as in "wartet 3m". | |

### The top row

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `cluster.need` | ● {n} need you | ● für dich: {n} | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | laufend: {n} | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | beendet: {n} | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | Eingang {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | verwaist: {n} (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | Backup {n}d alt | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! Daten {age} alt | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | warte auf sitrep… | Top row, at start: nothing has been read yet. | |
| `splash.loading` | reading your sessions… | lese deine Sitzungen… | Under the radar while the dashboard starts. New in 1.6.6; not reviewed yet. | |
| `cluster.demo` | DEMO: made-up sessions | DEMO: erfundene Sitzungen | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | DEMO | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | x exit | x beenden | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter springen | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s sortieren | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | S size | S Größe | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.move` | hjkl move | hjkl bewegen | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.name` | n name | n benennen | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.filter` | / filter | / filtern | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.take` | 1-9 take | 1-9 übernehmen | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.show_ended` | . show ended | . beendete zeigen | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.hide_ended` | . hide ended | . beendete ausblenden | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.tab` | tab switch | tab wechseln | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.help` | ? help | ? Hilfe | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |

### The Table tab headings and the sort note

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `col.id` | ID | ID | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.directory` | DIRECTORY | VERZEICHNIS | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.state` | STATE | STATUS | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.queue` | QUEUE | QUEUE | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.ctx` | CTX | CTX | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.now` | NOW | JETZT | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `sort.label` | sort: {name} | Sortierung: {name} | The Table and the Cards say how they are sorted. | |

### The sort names

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `sort.activity` | activity | Aktivität | The ways to sort. | |
| `sort.state` | state | Status | The ways to sort. | |
| `sort.directory` | directory | Verzeichnis | The ways to sort. | |
| `sort.queue` | queue | Queue | The ways to sort. | |
| `sort.name` | name | Name | The ways to sort. | |

### The words on a card

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `label.objective` | Objective: | Ziel: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress` | Progress: | Fortschritt: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now` | Now: | Jetzt: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue` | Queue: | Queue: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.m` | Obj: | Ziel: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.m` | Prog: | Fortschr.: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.m` | Now: | Jetzt: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.m` | Queue: | Queue: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.s` | O: | Z: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.s` | P: | F: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.s` | N: | J: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.s` | Q: | Q: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |

### The ? help screen

The `?` key lists the marks, the keys and the tabs. The keys themselves (`gg`, `ctrl+d`, `:q`) stay as they are typed, and only what each one does is translated. A line that ends in `.more` is the second line of the one before it.

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `help.title.marks` | Marks and colors (default theme) |  Markierungen und Farben (Standardthema) | A heading of the help screen. | |
| `help.title.keys` | Keys |  Tasten | A heading of the help screen. | |
| `help.title.tabs` | Tabs |  Reiter | A heading of the help screen. | |
| `help.readonly` | This dashboard is read-only. | Dieses Dashboard ist schreibgeschützt. | Last line, when the dashboard is read-only. | |
| `help.m.attn.key` | ┃ ● pink-red | ┃ ● pinkrot | The marks and colors, with the color name in the first column. | |
| `help.m.attn` | Claude has stopped and the next move is yours, until you reply | Claude hat angehalten und du bist am Zug, bis du antwortest | The marks and colors, with the color name in the first column. | |
| `help.m.attn.more` | the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays | der Balken verblasst nach 10 Minuten (SITREP_ATTN_FADE); der ● bleibt | The marks and colors, with the color name in the first column. | |
| `help.m.attn.key.role` | ┃ ● needs you | ┃ ● für dich | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.recent.key.role` | ┃ recent | ┃ kürzlich | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.other.key.role` | ┃ other | ┃ andere | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.snoozed` | snoozed: waiting, but you said it can wait | stummgeschaltet: wartet, aber du hast gesagt, es kann warten | The marks and colors, with the color name in the first column. | |
| `help.m.selected` | the selected session: an arrow and a rail down its card | die gewählte Sitzung: ein Pfeil und eine Leiste entlang ihrer Karte | The marks and colors, with the color name in the first column. | |
| `help.m.recent.key` | ┃ gray | ┃ grau | The marks and colors, with the color name in the first column. | |
| `help.m.recent` | the session changed in the last minute (a · without color) | die Sitzung hat sich in der letzten Minute geändert (ein · ohne Farbe) | The marks and colors, with the color name in the first column. | |
| `help.m.other.key` | ┃ dim gray | ┃ dunkelgrau | The marks and colors, with the color name in the first column. | |
| `help.m.other` | any other session: the bracket shows where its card is | jede andere Sitzung: die Klammer zeigt, wo ihre Karte ist | The marks and colors, with the color name in the first column. | |
| `help.m.idle` | working, but quiet for 10 minutes: it may have been interrupted | arbeitet, ist aber seit 10 Minuten still: vielleicht unterbrochen | The marks and colors, with the color name in the first column. | |
| `help.m.branch` | a Branch: ⑂ names the session it was forked from, and └ sits under it | ein Zweig: ⑂ nennt die Sitzung, von der er abgezweigt wurde, und └ steht darunter | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.move` | move the selection (the ▶ arrow and bar) | die Auswahl bewegen (der Pfeil ▶ und der Balken) | A key, and what it does. | |
| `help.k.arrows` | the same, as in vi and top | dasselbe wie in vi und top | A key, and what it does. | |
| `help.k.enter` | jump to its tmux pane or cmux surface | zu ihrem tmux-Pane oder ihrer cmux-Surface springen | A key, and what it does. | |
| `help.k.copy` | copy the id, or its sitrep resume command | die ID oder den Befehl sitrep resume kopieren | A key, and what it does. | |
| `help.k.branch` | start a Branch of the session in a new tab beside it in tmux, cmux or iTerm2, with a topic if you type one; elsewhere copy the command: sitrep branch | einen Zweig der Sitzung in einem neuen Tab daneben starten, in tmux, cmux oder iTerm2, mit einem Thema, wenn du eins tippst; sonst den Befehl kopieren: sitrep branch | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.resume` | resume an ended session in a new tab | beendete Sitzung in neuem Tab fortsetzen | New with resume (1.7.1); not reviewed yet. | |
| `help.k.view` | the selected session in full (esc closes; q, i: queues) | die gewählte Sitzung vollständig zeigen (esc schließt; q, i: Queues) | A key, and what it does. | |
| `help.k.tabs` | switch tab (left and right too) | Reiter wechseln (auch links und rechts) | A key, and what it does. | |
| `help.k.wall` | on the Wall: the tile left, right, above, below | auf den Kacheln: die Kachel links, rechts, oben, unten | A key, and what it does. | |
| `help.k.wall.more` | (left of the first and right of the last: the tab) | (links von der ersten und rechts von der letzten: der Reiter) | A key, and what it does. | |
| `help.k.take` | take that inbox item into the selected session | diesen Eintrag des Eingangs in die gewählte Sitzung übernehmen | A key, and what it does. | |
| `help.k.ended` | show or hide ended sessions | beendete Sitzungen zeigen oder ausblenden | A key, and what it does. | |
| `help.k.sort` | cycle the sort of the sessions (Cards and Wall together, the Table on its own) | die Sortierung der Sitzungen wechseln (Karten und Kacheln zusammen, die Tabelle für sich) | A key, and what it does. | |
| `help.k.filter` | filter the sessions; enter keeps it, esc clears it | die Sitzungen filtern; enter behält den Filter, esc löscht ihn | A key, and what it does. | |
| `help.k.line` | in a line: move; ctrl+w ctrl+u ctrl+k delete | in einer Zeile: bewegen; ctrl+w ctrl+u ctrl+k löschen | A key, and what it does. | |
| `help.k.queues` | the inbox, or the session's queue; in a queue, the other one | der Eingang, oder die Queue der Sitzung; in einer Queue die andere | A key, and what it does. | |
| `help.k.edit` | add, edit, remove (asks), move up, down, top | hinzufügen, bearbeiten, entfernen (fragt), nach oben, unten, an den Anfang | A key, and what it does. | |
| `help.k.send` | take an inbox item; pin, unpin; m sends it on | einen Eintrag des Eingangs übernehmen; anheften, lösen; m schickt ihn weiter | A key, and what it does. | |
| `help.k.name` | name the selected session (an alias); empty clears it | die gewählte Sitzung benennen (ein Alias); leer löscht ihn | A key, and what it does. | |
| `help.k.snooze` | snooze it until it changes; z again ends it | stummschalten, bis sie sich ändert; nochmal z hebt es auf | A key, and what it does. | |
| `help.k.colors` | choose the colors: a preview, a picker, and a write to sitrep.conf | die Farben wählen: mit Vorschau und Auswahl, dann in sitrep.conf schreiben | A key, and what it does. | |
| `help.k.prune` | prune the sessions that are gone (asks first) | die verschwundenen Sitzungen aufräumen (fragt vorher) | A key, and what it does. | |
| `help.k.refresh` | refresh now | jetzt aktualisieren | A key, and what it does. | |
| `help.k.help` | this list, from any screen | diese Liste, von jedem Bildschirm aus | A key, and what it does. | |
| `help.k.quit` | exit the program (esc goes back; ctrl+c works too) | das Programm beenden (esc geht zurück; ctrl+c geht auch) | A key, and what it does. | |
| `help.t.cards` | every session as a block: Objective, Progress, Now and the queue | jede Sitzung als Block: Ziel, Fortschritt, Jetzt und die Queue | What each tab shows. | |
| `help.t.table` | one line per session (CTX: context left) | eine Zeile je Sitzung (CTX: Kontext übrig) | What each tab shows. | |
| `help.t.wall` | the sessions as tiles of one size, many to a screen, those that need you first | die Sitzungen als gleich große Kacheln, viele auf einem Bildschirm, die dich brauchen zuerst | What each tab shows. | |

### The color tool (`sitrep colors`, and `C` in the dashboard)

The names of the colors in the list (`accent`, `dim`, `hot`, `attn`, `error`, `snoozed`) are the names that are written in the settings file, so they stay in English; the tool shows them as they are. Everything else around them is translated. Where a line has {path}, {err}, {name} or {saved}, that part is filled in by the program (a file name, a system message) and may be English.

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `colors.too_short` | make the window taller ({rows} rows) to choose colors; esc leaves | mach das Fenster höher ({rows} Zeilen), um Farben zu wählen; esc zurück |  | |
| `colors.kind.light` | light | hell |  | |
| `colors.kind.dark` | dark | dunkel |  | |
| `colors.head` | Colors   theme: {theme}   preview: {tab}, {kind} terminal (tab, t switch) |  Farben   Thema: {theme}   Vorschau: {tab}, Terminal {kind} (tab, t wechseln) |  | |
| `colors.sample_error` | error: a sample error (showing data from 12s ago) | Fehler: ein Beispielfehler (zeigt Daten von vor 12s) |  | |
| `colors.gallery.head` | Themes   preview: {kind} terminal (t switches) |  Themen   Vorschau: Terminal {kind} (t wechselt) |  | |
| `colors.gallery.footer` | j/k move  enter choose  t light/dark  esc back   ✓ is the theme now |  j/k bewegen  enter wählen  t hell/dunkel  esc zurück   ✓ ist das aktuelle Thema |  | |
| `colors.gallery.accent` | accent |  Akzent  |  | |
| `colors.gallery.recent` | recent |  kürzlich  |  | |
| `colors.gallery.needs` | ● needs you |  ● für dich  |  | |
| `colors.gallery.snoozed` | ○ snoozed | ○ stumm |  | |
| `colors.gallery.dim` | dim | gedämpft |  | |
| `colors.gallery.error` | error |  Fehler  |  | |
| `colors.mono` | (mono has no colors) | (mono hat keine Farben) |  | |
| `colors.footer.quit` | quit without writing?  y/n |  beenden ohne zu schreiben?  y/n |  | |
| `colors.footer.write` | y write these lines  n cancel |  y diese Zeilen schreiben  n abbrechen |  | |
| `colors.footer.edit` | {name} ({kind} terminal): {text}▏{numbers}  h/l hue  j/k light  H/L chroma  enter keeps  esc cancels |  {name} (Terminal {kind}): {text}▏{numbers}  h/l Farbton  j/k Helligkeit  H/L Sättigung  enter behält  esc bricht ab |  | |
| `colors.footer.rows` | j/k move  enter edit  r reset  t light/dark  w write  esc leave  x exit |  j/k bewegen  enter bearbeiten  r zurücksetzen  t hell/dunkel  w schreiben  esc zurück  x beenden |  | |
| `colors.footer.theme` | j/k move  enter themes  h/l next theme  r reset  t light/dark  w write  esc leave  x exit |  j/k bewegen  enter Themen  h/l nächstes Thema  r zurücksetzen  t hell/dunkel  w schreiben  esc zurück  x beenden |  | |
| `colors.msg.mono` | mono has no colors: pick another theme first | mono hat keine Farben: wähle zuerst ein anderes Thema |  | |
| `colors.msg.notcolor` | not a color: use #rrggbb or a number from 0 to 255 | keine Farbe: nimm #rrggbb oder eine Zahl von 0 bis 255 |  | |
| `colors.msg.readonly` | read-only: nothing is written | schreibgeschützt: es wird nichts geschrieben |  | |
| `colors.msg.cannot_read` | cannot read {path}: {err} | {path} lässt sich nicht lesen: {err} |  | |
| `colors.msg.changed_looking` | the file changed while you looked: check the lines again | die Datei hat sich geändert, während du sie angesehen hast: prüfe die Zeilen noch einmal |  | |
| `colors.msg.no_backup` | nothing written, no backup could be made: {err} | nichts geschrieben, es ließ sich keine Sicherung anlegen: {err} |  | |
| `colors.msg.changed_now` | the file changed just now: nothing was written, try again | die Datei hat sich gerade geändert: nichts geschrieben, versuch es noch einmal |  | |
| `colors.msg.not_written` | nothing written: {err} | nichts geschrieben: {err} |  | |
| `colors.msg.written_unread` | written, but the file could not be read back to check it ({saved}) | geschrieben, aber die Datei ließ sich zur Prüfung nicht zurücklesen ({saved}) |  | |
| `colors.msg.written_bad` | written, but the file is not as it should be: check it ({saved}) | geschrieben, aber die Datei ist nicht, wie sie sein sollte: prüfe sie ({saved}) |  | |
| `colors.msg.written` | written ({saved}); sitrep dash shows it at its next refresh | geschrieben ({saved}); sitrep dash zeigt es bei der nächsten Aktualisierung |  | |
| `colors.msg.not_offered` | colors: not on offer here; run sitrep colors | Farben: hier nicht angeboten; führe sitrep colors aus |  | |
| `colors.saved.empty` | no backup, the file was empty | keine Sicherung, die Datei war leer |  | |
| `colors.saved.backup` | backup {name} | Sicherung {name} |  | |
| `colors.q.title` | Write to {path}: |  In {path} schreiben: |  | |
| `colors.q.was` | was |    alt   |  | |
| `colors.q.now` | now |    neu   |  | |
| `colors.q.slash1` | In a/b: a is for a light terminal, b for a dark one. |  In a/b: a gilt für ein helles Terminal, b für ein dunkles. |  | |
| `colors.q.slash2` | A side you did not set is the theme's own color. |  Eine Seite, die du nicht setzt, nimmt die Farbe des Themas. |  | |
| `colors.q.dropped` | {n} later line(s) of the same setting are removed: the first one counts |  Spätere Zeilen derselben Einstellung ({n}) werden entfernt: die erste zählt |  | |
| `colors.q.empty` | Everything else stays as it is. The file is empty, so there is nothing to back up. |  Alles andere bleibt, wie es ist. Die Datei ist leer, also gibt es nichts zu sichern. |  | |
| `colors.q.backup` | Everything else stays as it is. A backup is made first. |  Alles andere bleibt, wie es ist. Vorher wird eine Sicherung angelegt. |  | |
| `colors.q.taller` | … make the window taller to see all of it |  … mach das Fenster höher, um alles zu sehen |  | |
| `colors.msg.nothing` | nothing to write: the file already holds this | nichts zu schreiben: die Datei enthält das schon |  | |

### The inbox and the queue screens, and their questions

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `ask.name` | y/n  name {who} {item}, taking it from {from}, which has ended? | y/n  {who} {item} nennen und den Namen der beendeten Sitzung {from} nehmen? |  | |
| `ask.take` | y/n  move inbox item {n} to {to}?  {item} | y/n  Eintrag {n} des Eingangs nach {to} verschieben?  {item} |  | |
| `ask.remove` | remove item {n}? | Eintrag {n} entfernen? |  | |
| `ask.move` | move item {n} to {to}? | Eintrag {n} nach {to} verschieben? |  | |
| `ask.resume` | y/n  resume {name} in a new tab? | y/n  {name} in einem neuen Tab fortsetzen? | New with resume (1.7.1); not reviewed yet. | |
| `prompt.branch` | branch of {name} in a new tab beside it (or the command copied); topic, enter starts, esc cancels: {text} | Zweig von {name} in einem neuen Tab daneben (oder den Befehl kopiert); Thema, Enter startet, Esc bricht ab: {text} | New in 1.6.3; not reviewed yet. | |
| `prompt.branch.short` | branch of {name}, topic: {text} | Zweig von {name}, Thema: {text} | New in 1.6.3; not reviewed yet. | |
| `queue.inbox` | Inbox | Eingang |  | |
| `queue.title` | Queue {label} {dir} | Queue {label} {dir} |  | |
| `queue.gone` | Queue (the session is gone) | Queue (die Sitzung ist verschwunden) |  | |
| `queue.send` | Send item {n} to | Eintrag {n} schicken an |  | |
| `queue.first` | the first {a} of {b} | die ersten {a} von {b} |  | |
| `qhint.back` | esc back | esc zurück |  | |
| `lhint.save` | enter save | Enter speichern | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.full` | full: {n} characters at most | voll: höchstens {n} Zeichen | First on the line's footer when typed or pasted text did not all fit. New in 1.6.7; not reviewed yet. | |
| `lhint.cancel` | esc cancel | Esc abbrechen | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.move` | ←→↑↓ move | ←→↑↓ bewegen | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.delete` | ctrl+w ctrl+u ctrl+k delete | ctrl+w ctrl+u ctrl+k löschen | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `qhint.move` | j/k move | j/k bewegen |  | |
| `qhint.readonly` | (read-only) | (schreibgeschützt) |  | |
| `qhint.take` | t take into {target} | t in {target} übernehmen |  | |
| `qhint.add` | o add | o hinzufügen |  | |
| `qhint.edit` | enter edit | enter bearbeiten |  | |
| `qhint.remove` | dd remove | dd entfernen |  | |
| `qhint.send` | m send | m schicken |  | |
| `qhint.reorder` | K J T move | K J T verschieben |  | |
| `qhint.session` | q session queue | q Queue der Sitzung |  | |
| `qhint.notarget` | (no session to take into) | (keine Sitzung zum Übernehmen) |  | |
| `qhint.pin` | P pin | P anheften |  | |
| `qhint.unpin` | U unpin | U Pin lösen |  | |
| `qhint.inbox` | i inbox | i Eingang |  | |
| `qhint.sendhere` | enter send here | enter hierher schicken |  | |
| `qhint.choose` | j/k choose | j/k wählen |  | |
| `qhint.cancel` | esc cancel | esc abbrechen |  | |
| `prompt.name` | name for {label}, enter sets, empty clears, esc cancels: {text} | Name für {label}, enter setzt, leer löscht, esc bricht ab: {text} |  | |
| `prompt.name.short` | name for {label}: {text} | Name für {label}: {text} |  | |
| `more` | +{n} more | +{n} weitere |  | |
| `above` | +{n} above | +{n} darüber |  | |
| `inbox.title` | Inbox: {count} | Eingang: {count} |  | |
| `inbox.key` | (i) |  (i) |  | |
| `count.empty` | empty | leer |  | |
| `count.items` | one: {n} item / other: {n} items | one: {n} Eintrag / other: {n} Einträge |  | |
| `count.sessions` | one: {n} session / other: {n} sessions | one: {n} Sitzung / other: {n} Sitzungen |  | |

### Messages: what could not be done, and why

A refusal reads "the action: the reason", for example `entfernen: die Queue ist leer`. The actions (`verb.`) are the first word, and the reasons (`why.`) the second part.

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `verb.take` | take | übernehmen |  | |
| `verb.remove` | remove | entfernen |  | |
| `verb.alias` | alias | benennen |  | |
| `verb.move` | move | verschieben |  | |
| `verb.pin` | pin | anheften |  | |
| `verb.unpin` | unpin | lösen |  | |
| `verb.add` | add | hinzufügen |  | |
| `verb.edit` | edit | bearbeiten |  | |
| `verb.queue` | queue | einreihen |  | |
| `verb.copy` | copy | kopieren |  | |
| `verb.branch` | branch | abzweigen | New with Branches (1.6.0); not reviewed yet. | |
| `verb.resume` | resume | fortsetzen | New with resume (1.7.1); not reviewed yet. | |
| `verb.snooze` | snooze | stummschalten |  | |
| `verb.prune` | prune | aufräumen |  | |
| `msg.refuse` | {verb}: {why} | {verb}: {why} |  | |
| `why.busy` | busy | beschäftigt |  | |
| `why.refreshing` | refreshing | wird aktualisiert |  | |
| `why.readonly` | the dashboard is read-only | das Dashboard ist schreibgeschützt |  | |
| `why.gone` | the session is gone | die Sitzung ist verschwunden |  | |
| `why.ended` | {name} has ended | {name} ist beendet |  | |
| `why.running` | {name} is running; enter jumps to it | {name} läuft; enter springt dorthin | New with resume (1.7.1); not reviewed yet. | |
| `why.branch_no_tab` | no tab of {name} was found | kein Tab von {name} gefunden | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_path` | the path of sitrep cannot be quoted for every shell | der Pfad von sitrep lässt sich nicht für jede Shell quoten | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_nowhere` | no terminal here can open a tab | kein Terminal hier kann einen Tab öffnen | New with Branches (1.6.2); not reviewed yet. | |
| `why.branch_no_pane` | {app} opened a window but gave no pane to type into | {app} hat ein Fenster geöffnet, aber keinen Bereich zum Tippen genannt | New with Branches (1.6.2); not reviewed yet. | |
| `why.resume_no_tab` | no tab of this dashboard was found | kein Tab dieses Dashboards gefunden | New with resume (1.7.1); not reviewed yet. | |
| `why.unusual_id` | this session's id looks unusual, so it is left alone | die ID dieser Sitzung sieht ungewöhnlich aus, daher bleibt sie unberührt |  | |
| `why.queue_changed` | the queue changed | die Queue hat sich geändert |  | |
| `why.sessions_changed` | the sessions changed | die Sitzungen haben sich geändert |  | |
| `why.no_session_selected` | no session is selected | keine Sitzung ist gewählt |  | |
| `why.no_session_to_take` | there is no session to take it into | es gibt keine Sitzung, die es übernehmen kann |  | |
| `why.inbox_empty` | the inbox is empty | der Eingang ist leer |  | |
| `why.queue_empty` | the queue is empty | die Queue ist leer |  | |
| `why.not_editable_here` | the item holds a character this line cannot show; change it with sitrep edit | der Eintrag enthält ein Zeichen, das diese Zeile nicht zeigen kann; mit sitrep edit ändern | New in 1.6.3; not reviewed yet. | |
| `why.no_inbox_item` | no inbox item {n} | kein Eintrag {n} im Eingang |  | |
| `why.no_other_queue` | there is no other queue to send it to | es gibt keine andere Queue, an die es gehen kann |  | |
| `why.first` | already first | schon der erste |  | |
| `why.last` | already last | schon der letzte |  | |
| `why.past_shown` | the next place is past the items shown | der nächste Platz liegt hinter den gezeigten Einträgen |  | |
| `why.nothing_to` | nothing to {verb} | nichts, was sich {verb} lässt |  | |
| `why.unchanged` | unchanged | unverändert |  | |
| `why.alias_grammar` | a name is lowercase letters, digits and hyphens, starting with a letter (32 at most) | ein Name besteht aus Kleinbuchstaben, Ziffern und Bindestrichen und beginnt mit einem Buchstaben (höchstens 32 Zeichen) |  | |
| `why.nothing_to_set` | nothing to set | nichts zu setzen |  | |
| `why.alias_running` | {text} is the name of {label}, which is running | {text} ist der Name der laufenden Sitzung {label} |  | |
| `why.registry` | Claude Code's live-session registry cannot be read | die Liste der laufenden Sitzungen von Claude Code lässt sich nicht lesen |  | |
| `why.unusual_copy` | this session's id looks unusual, so it is not copied | die ID dieser Sitzung sieht ungewöhnlich aus, daher wird sie nicht kopiert |  | |
| `why.no_snooze` | {name} does not need you, so there is nothing to snooze | {name} braucht dich nicht, also gibt es nichts stummzuschalten |  | |

### Messages: what was done, and what a key does

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `say.t_inbox` | t takes an item out of the inbox: i opens it | t nimmt einen Eintrag aus dem Eingang: i öffnet ihn |  | |
| `say.no_pin_inbox` | the inbox has no pinned items: {key} works in a session's queue | der Eingang hat keine angehefteten Einträge: {key} wirkt in der Queue einer Sitzung |  | |
| `say.removed` | removed: {item} | entfernt: {item} |  | |
| `say.nothing_to_prune` | nothing to prune | nichts aufzuräumen |  | |
| `say.what_id` | session id | Sitzungs-ID |  | |
| `say.what_command` | command | Befehl |  | |
| `say.copied` | copied the {what}: {text} | kopiert ({what}): {text} |  | |
| `say.branch_copied` | copied the command, as {why}: {text} | Befehl kopiert, denn {why}: {text} | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_opened` | opened a branch of {name} in a new tab | Zweig von {name} in einem neuen Tab geöffnet | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_maybe` | {app} took too long to answer, so a tab for the branch of {name} may have opened; look before you try again | {app} hat zu lange gebraucht, also ist vielleicht ein Tab für den Zweig von {name} offen; erst nachsehen, dann erneut versuchen | New with Branches (1.6.0); not reviewed yet. | |
| `say.resume_opened` | resumed {name} in a new tab | {name} in einem neuen Tab fortgesetzt | New with resume (1.7.1); not reviewed yet. | |
| `say.resume_maybe` | {app} took too long to answer, so a tab resuming {name} may have opened; look before you try again | {app} hat zu lange gebraucht, also ist vielleicht ein Tab offen, der {name} fortsetzt; erst nachsehen, dann erneut versuchen | New with resume (1.7.1); not reviewed yet. | |
| `say.crashed` | one: {n} session stopped without ending; sitrep resume --crashed reopens it / other: {n} sessions stopped without ending; sitrep resume --crashed reopens them | one: {n} Sitzung ist abgebrochen, ohne zu enden; sitrep resume --crashed öffnet sie wieder / other: {n} Sitzungen sind abgebrochen, ohne zu enden; sitrep resume --crashed öffnet sie wieder | New with resume (1.7.2); not reviewed yet. | |
| `say.unbound` | {key} is not bound, ? for help | {key} ist nicht belegt, ? für Hilfe |  | |
| `say.ended_with` | {who} ended with {items}: p moves them to the inbox | {who} endete mit {items}: p verschiebt alles in den Eingang |  | |
| `filter.nomatch` | no session matches the filter | keine Sitzung passt zum Filter |  | |
| `filter.ended_hidden` | ({n} ended hidden, press .) |  ({n} beendete ausgeblendet, drück .) |  | |

### The detail view (`v` or space on a session)

The labels down the left (`detail.label.`), what is said after the state (`detail.state.`), the context window line (`detail.ctx.`, where {used} and {window} are token counts such as 80k and 200k, and {age} is a short age such as 2m), and the keys at the bottom (`dhint.`).

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `detail.label.session` | Session | Sitzung |  | |
| `detail.label.message_as` | Agent | Agent | The name Claude Code gives the session among its peers, which SendMessage takes. New in 1.6.3; not reviewed yet. | |
| `detail.label.branch` | Branch of | Zweig von | New with Branches (1.6.0); not reviewed yet. | |
| `detail.label.directory` | Directory | Verzeichnis |  | |
| `detail.label.state` | State | Status |  | |
| `detail.label.process` | Process | Prozess |  | |
| `detail.label.quiet` | Quiet | Still |  | |
| `detail.label.context` | Context | Kontext |  | |
| `detail.label.pinned` | Pinned | Angeheftet |  | |
| `detail.label.objective` | Objective | Ziel |  | |
| `detail.label.progress` | Progress | Fortschritt |  | |
| `detail.label.now` | Now | Jetzt |  | |
| `detail.label.queue` | Queue | Queue |  | |
| `detail.state.dialog` | (waiting at a permission dialog) | (wartet an einem Berechtigungsdialog) |  | |
| `detail.state.you` | (waiting for you) | (wartet auf dich) |  | |
| `detail.state.snoozed` | (snoozed until it changes) | (stumm, bis sie sich ändert) |  | |
| `detail.proc.unknown` | not known here | hier nicht bekannt |  | |
| `detail.proc.pid` | pid {n} | PID {n} |  | |
| `detail.pinned` | yes: the Objective is kept as set | ja: das Ziel bleibt, wie es gesetzt wurde |  | |
| `detail.queue.some` | {n} items, the first {m} shown | {n} Einträge, die ersten {m} gezeigt |  | |
| `detail.ctx.text` | {used} / {window} tokens  ({pct}% used, {left}% left) | {used} / {window} Tokens  ({pct}% belegt, {left}% frei) |  | |
| `detail.ctx.now` | seen now |   gerade gesehen |  | |
| `detail.ctx.ago` | seen {age} ago |   vor {age} gesehen |  | |
| `detail.ctx.none` | not reported yet (the status line records it) | noch nicht gemeldet (die Statuszeile zeichnet es auf) |  | |
| `dhint.back` | esc back | esc zurück |  | |
| `dhint.session` | h/l session | h/l Sitzung |  | |
| `dhint.jump` | enter jump | enter springen |  | |
| `dhint.snooze` | z snooze | z stumm |  | |
| `dhint.queue` | q queue | q Queue |  | |
| `dhint.scroll` | j/k scroll | j/k blättern |  | |
| `dhint.ends` | gg/G ends | gg/G Anfang/Ende |  | |
| `dhint.copy` | y copy id | y ID kopieren |  | |
| `dhint.branch` | b branch | b Zweig | New with Branches (1.6.0); not reviewed yet. | |
| `dhint.resume` | R resume | R fortsetzen | New with resume (1.7.1); not reviewed yet. | |
| `dhint.lines` | lines {a}-{b} of {c} | Zeilen {a}-{b} von {c} |  | |

### Sizes (the S key)

How much each session shows on the Cards (full, medium, short, compact) and the size of a tile on the Wall (standard, roomy, compact). A note `size: …` appears above the list when a size was chosen.

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `size.label` | size: {name} | Größe: {name} |  | |
| `size.full` | full | voll |  | |
| `size.medium` | medium | mittel |  | |
| `size.short` | short | kurz |  | |
| `size.compact` | compact | kompakt |  | |
| `size.standard` | standard | normal |  | |
| `size.roomy` | roomy | groß |  | |
| `say.table_no_size` | the Table has no size | die Tabelle hat keine Größe |  | |
| `help.k.size` | size: how much each session shows on the Cards (full, medium, short, compact), or the Wall's tile size | Größe: wie viel jede Sitzung auf den Karten zeigt (voll, mittel, kurz, kompakt), oder die Kachelgröße |  | |

### The answers of the commands

The line that appears at the bottom of the dashboard after you snooze, add, move, rename and so on. {label} is the name or short id of a session, {n} a number, {text} and {item} text of the user's own.

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `cmd.queued` | queued on {label} (now {n}) | in die Queue von {label} gestellt (jetzt {n}) |  | |
| `cmd.item` | item {n} on {label}: {text} | Eintrag {n} von {label}: {text} |  | |
| `cmd.moved` | moved to {label}: {item} | nach {label} verschoben: {item} |  | |
| `cmd.pinned` | objective set on {label} | Ziel von {label} gesetzt |  | |
| `cmd.unpinned` | objective on {label} will be summarized again | das Ziel von {label} wird wieder zusammengefasst |  | |
| `cmd.alias.set` | {label} is now called {name} | {label} heißt jetzt {name} |  | |
| `cmd.alias.same` | {label} is already called {name} | {label} heißt schon {name} |  | |
| `cmd.alias.taken` | {label} is now called {name}, taken from {from}, which has ended | {label} heißt jetzt {name}, übernommen von der beendeten Sitzung {from} |  | |
| `cmd.alias.off` | {label} is no longer called {old} | {label} heißt nicht mehr {old} |  | |
| `cmd.alias.none` | {label} has no alias | {label} hat keinen Alias |  | |
| `cmd.snoozed` | snoozed {label} until it changes | {label} stumm, bis sie sich ändert |  | |
| `cmd.unsnoozed` | {label} is no longer snoozed | {label} ist nicht mehr stumm |  | |
| `cmd.prune.would_mark` | would mark {who} ended | würde {who} als beendet markieren |  | |
| `cmd.prune.marked` | marked {who} ended | {who} als beendet markiert |  | |
| `cmd.prune.would_ask` | would ask: move {n} item(s) from {who} to the inbox | würde fragen: Einträge von {who} in den Eingang schieben ({n}) |  | |
| `cmd.prune.kept` | kept {n} item(s) on {who} | bei {who} behaltene Einträge: {n} |  | |
| `cmd.prune.would_total` | would mark {marked} ended, would ask about {asked} item(s) | würde als beendet markieren: {marked}, würde fragen nach Einträgen: {asked} |  | |
| `cmd.prune.total` | {marked} marked ended, {moved} item(s) moved to the inbox | als beendet markiert: {marked}, in den Eingang geschoben: {moved} |  | |

### The status line under the prompt (what Claude Code shows below your input)

The lines of Objective, Progress and Now use the labels `label.objective`, `label.progress` and `label.now` from the card section above. Where the line has {name} it is the short id of the session, {count} is the number of queue items, {next} the first item, and {inbox} the inbox count.

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `status.objective_unset` | Objective: (set on your first prompt) | Ziel: (wird bei deinem ersten Prompt gesetzt) |  | |
| `status.queue` | Queue [id {name}]: {count} | Queue [id {name}]: {count} |  | |
| `status.queue.next` | Queue [id {name}]: {count}, next: {next} | Queue [id {name}]: {count}, als Nächstes: {next} |  | |
| `status.queue.inbox` | Queue [id {name}]: {count}  Inbox: {inbox} | Queue [id {name}]: {count}  Eingang: {inbox} |  | |
| `status.queue.next.inbox` | Queue [id {name}]: {count}, next: {next}  Inbox: {inbox} | Queue [id {name}]: {count}, als Nächstes: {next}  Eingang: {inbox} |  | |
| `status.update` | Update: sitrep {latest} is out (you have {current}); see the README, Updating | Update: sitrep {latest} ist erschienen (du hast {current}); siehe README, Updating |  | |
| `status.backup` | one: Backup: the last one was {n} day ago (sitrep backup) / other: Backup: the last one was {n} days ago (sitrep backup) | one: Backup: das letzte ist {n} Tag her (sitrep backup) / other: Backup: das letzte ist {n} Tage her (sitrep backup) |  | |

### The filter

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `filter.count` | ({a} of {b}) | ({a} von {b}) |  | |
| `filter.typing` | filter, enter keeps, esc cancels, ctrl+u clears: {text}  {count} | Filter, enter behält, esc bricht ab, ctrl+u leert: {text}  {count} |  | |
| `filter.typing.short` | filter, esc cancels: {text}  {count} | Filter, esc bricht ab: {text}  {count} |  | |
| `filter.typing.min` | /{text}  {count} | /{text}  {count} |  | |
| `filter.kept` | /{text}  {count}  esc clears the filter | /{text}  {count}  esc löscht den Filter |  | |
| `filter.kept.short` | /{text}  {count} | /{text}  {count} |  | |

### Prune screen

The screen that asks before sessions that are gone are marked ended and their queue items moved.

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `prune.title` | Prune the sessions that are gone | Die verschwundenen Sitzungen aufräumen |  | |
| `prune.looking` | looking… | suche… |  | |
| `prune.working` | working… | arbeite… |  | |
| `prune.y` | y   mark them ended, and move their queue items to the inbox |   y   als beendet markieren und ihre Einträge in den Eingang schieben |  | |
| `prune.n` | n   mark them ended, and leave the items where they are |   n   als beendet markieren und die Einträge lassen, wo sie sind |  | |
| `prune.esc` | esc cancel |   esc abbrechen |  | |
| `prune.hint` | y yes  n keep items  esc cancel |  y ja  n Einträge behalten  esc abbrechen  |  | |
| `prune.hint.busy` | prune |  aufräumen  |  | |

### Jump

What the dashboard says when it jumps to the terminal of a session, and why it cannot.

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `jump.done` | jumped to {label} | zu {label} gesprungen |  | |
| `jump.not_installed` | {name} is not installed | {name} ist nicht installiert |  | |
| `jump.cmd_msg` | {name}: {msg} | {name}: {msg} |  | |
| `jump.cmd_failed` | {name} failed | {name} ist fehlgeschlagen |  | |
| `jump.nowhere` | not in tmux, cmux, iTerm2 or Terminal: run the dashboard inside one to jump | nicht in tmux, cmux, iTerm2 oder Terminal: starte das Dashboard in einem davon, um zu springen |  | |
| `jump.no_process` | sitrep does not know this session's process | sitrep kennt den Prozess dieser Sitzung nicht |  | |
| `jump.several` | several terminals are attached to this session | mehrere Terminals sind mit dieser Sitzung verbunden |  | |
| `jump.nopane` | not in a pane here | kein Pane hier gefunden |  | |
| `jump.nopane.attach` | not in a pane here; if it runs in the background, open it with: claude attach {id} | kein Pane hier gefunden; läuft sie im Hintergrund, öffne sie mit: claude attach {id} |  | |
| `jump.nopane.cmux` | not in a pane here; cmux said: {err} | kein Pane hier gefunden; cmux sagte: {err} |  | |
| `jump.nopane.attach.cmux` | not in a pane here; if it runs in the background, open it with: claude attach {id}; cmux said: {err} | kein Pane hier gefunden; läuft sie im Hintergrund, öffne sie mit: claude attach {id}; cmux sagte: {err} |  | |
| `jump.macos` | macOS did not let this terminal control {app}: allow it in System Settings > Privacy & Security > Automation | macOS hat diesem Terminal nicht erlaubt, {app} zu steuern: erlaube es unter Systemeinstellungen > Datenschutz & Sicherheit > Automation |  | |
| `jump.ask_failed` | could not ask {app}: {err} | {app} ließ sich nicht fragen: {err} |  | |
| `setting.queue_items` | how many queue items a listing shows | wie viele Einträge einer Queue eine Liste zeigt |  | |
| `setting.status_lines` | which lines of the status line's block show | welche Zeilen des Blocks der Statuszeile erscheinen |  | |
| `setting.highlight_seconds` | how long a session counts as recently active, in seconds (0 turns the highlight off) | wie lange eine Sitzung als kürzlich aktiv gilt, in Sekunden (0 schaltet die Hervorhebung ab) |  | |
| `setting.highlight_sgr` | the highlight, as terminal SGR codes | die Hervorhebung, als SGR-Codes des Terminals |  | |
| `setting.attn_fade` | how long a session that needs you keeps the needs-you color, in seconds (0 never fades) | wie lange eine Sitzung, die dich braucht, ihre Farbe behält, in Sekunden (0 verblasst nie) |  | |
| `setting.debounce` | the seconds between two summaries of a session (0 turns the wait off) | die Sekunden zwischen zwei Zusammenfassungen einer Sitzung (0 schaltet das Warten ab) |  | |
| `setting.check_updates` | look once a day for a newer release | einmal am Tag nach einer neueren Version suchen |  | |
| `setting.theme` | the dashboard's color theme | das Farbthema des Dashboards |  | |
| `setting.colors` | single colors of the theme | einzelne Farben des Themas |  | |
| `setting.tui_interval` | how often the dashboard refreshes | wie oft sich das Dashboard aktualisiert |  | |
| `setting.tui_readonly` | the dashboard and the color tool have no key that changes state | das Dashboard und das Farbwerkzeug haben keine Taste, die etwas ändert |  | |
| `setting.tui_bell` | the dashboard rings the bell when a session starts needing you | das Dashboard klingelt, wenn eine Sitzung beginnt, dich zu brauchen |  | |
| `setting.tui_hints` | the dashboard's bottom row names the keys when it is idle | die unterste Zeile des Dashboards nennt die Tasten, wenn sonst nichts darin steht |  | |
| `setting.tui_mouse` | a click in the dashboard selects a row, and the wheel scrolls | ein Klick im Dashboard wählt eine Zeile, das Mausrad scrollt | Changed in 1.6.4 (the wheel); not reviewed yet. | |
| `setting.tui_splash` | a radar sweeps while the dashboard starts; any key skips it | ein Radar kreist, während das Dashboard startet; jede Taste überspringt es | New in 1.6.6; not reviewed yet. | |
| `setting.tui_wheel` | with the mouse on, the most steps a second the wheel makes in the dashboard | bei eingeschalteter Maus die höchste Zahl der Schritte pro Sekunde, die das Mausrad im Dashboard macht | New in 1.6.5; not reviewed yet. | |
| `setting.log` | keep a history log of every change (it holds the text of items) | ein Verlaufsprotokoll jeder Änderung führen (es enthält den Text der Einträge) |  | |
| `setting.log_max` | the most megabytes the history log holds | wie viele Megabyte das Verlaufsprotokoll höchstens belegt |  | |
| `setting.log_days` | the most days an entry of the history log is kept | wie viele Tage ein Eintrag im Verlaufsprotokoll höchstens bleibt |  | |
| `setting.queue_nudge` | the hooks tell Claude how many items are queued, so that it asks you before it starts the next | die Hooks sagen Claude, wie viele Einträge in der Queue stehen, damit es dich fragt, bevor es den nächsten beginnt |  | |
| `setting.backup_warn` | say so when the last backup is more than this many days old (0 never says so) | melden, wenn das letzte Backup älter ist als so viele Tage (0 meldet nie) |  | |
| `setting.lang` | the language of the dashboard's own words | die Sprache der Oberfläche des Dashboards |  | |
| `setting.summary_lang` | the language of the three lines of a summary | die Sprache der drei Zeilen einer Zusammenfassung |  | |

### Errors of a refresh and the help bar

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `msg.error` | error: {err} | Fehler: {err} |  | |
| `msg.error.old` | error: {err} (showing data from {secs}s ago) | Fehler: {err} (zeigt Daten von vor {secs}s) |  | |
| `verb.jump` | jump | springen |  | |
| `help.bar` | keys   any key closes this list |  Tasten   jede Taste schließt diese Liste |  | |
| `help.bar.scroll` | keys   j/k scroll ({a}-{b} of {c})   any other key closes |  Tasten   j/k blättern ({a}-{b} von {c})   jede andere Taste schließt |  | |

### Words that are not in the lists above

| Key | English | Deutsch (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `more.items` | +{n} more | +{n} weitere | | |
| `wall.queue.none` | no queue | keine Queue | | |
| `wall.queue.count` | {n} queued | {n} in der Queue | | |
| `wall.queue.first` | {n} queued: {item} | {n} in der Queue: {item} | | |
| `colors.none` | (none) | (keine) | | |
| `jump.background` | no terminal shows this background session; open it with: claude attach {id} | kein Terminal zeigt diese Hintergrundsitzung; öffne sie mit: claude attach {id} | | |
