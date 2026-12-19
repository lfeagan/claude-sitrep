# Spanish wording to review (es, draft)

These are the words that the dashboard shows when `SITREP_LANG=es` is set (or the locale is Spanish, from any country). They are a first draft made by machine, and they need a native reader. For each line, please say if it is right, or write what you would say. The English is on the left, the draft Spanish next to it, and where the text appears after that.

You do not need to read any code. Send the corrections as a list (the key, and the new Spanish), or write them in the last column, and open an issue on GitHub.

## What to look at first

1. **One Spanish for every country.** There is one catalog for Spain and for Latin America, so the draft uses words that both understand: *archivo* and not *fichero*, *presiona* and not *pulsa* (`presiona .`), and *carpeta*. Say if a word sounds wrong where you live.

2. **Tú, not usted.** The draft speaks to the user as *tú* (`te espera`, `elige`, `revisa`), as most software in Spanish now does. Say if *usted* would suit a developer tool better.

3. **Feminine agreement with "sesión".** States agree with *sesión* (`terminada`, `bloqueada`, `activa`, `¿inactiva?`), and the counts of the top row come after a colon (`activas: 3`, `terminadas: 6`, `● te esperan: 2`), so that the number does not change the words, since those texts have one form for every number.

4. **"Cola" for the queue** (`Cola:`, `COLA`, `en cola`), and **"bandeja de entrada"** for the inbox, shortened to `bandeja` where room is tight (`bandeja 3`, `i bandeja`).

5. **"Mosaico" for the Wall tab** (a screen of tiles), **"asignar"** for take (keys 1 to 9 put an inbox item at the end of the selected session's queue), **"posponer"** for snooze, and **"fijar" and "desfijar"** for pin and unpin. A single tile of the Wall is a **recuadro**.

6. **The labels of a card** are `Objetivo:`, `Progreso:`, `Ahora:`, `Cola:`, and on narrow screens `Obj:`, `Prog:`, `Ahora:`, `Cola:` and the one-letter `O:`, `P:`, `A:`, `C:`.

7. **Questions open with ¿** (`¿quitar el elemento 2?`, `¿inactiva?`).

8. **Ages stay short and English** (`3m`, `2h`, `5d`): the code writes them, not the catalog. `copia de hace 3 d` is the one place where the catalog writes a day.

## The words

The key is only for finding the line in the code. A placeholder such as {n} is a number, and {age} is a short age such as 12s, 3m or 2h; they must stay in the line.

### Tabs

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `tab.cards` | Cards | Tarjetas | The three tabs at the top left. | |
| `tab.table` | Table | Tabla | The three tabs at the top left. | |
| `tab.wall` | Wall | Mosaico | The three tabs at the top left. | |

### State words

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `state.working` | working | trabajando | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.waiting` | waiting | esperando | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.idle` | idle? | ¿inactiva? | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.ended` | ended | terminada | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.running` | running | activa | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.blocked` | blocked | bloqueada | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |

### The top row

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `cluster.need` | ● {n} need you | ● te esperan: {n} | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | activas: {n} | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | terminadas: {n} | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | bandeja {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | huérfanos: {n} (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | copia de hace {n} d | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! datos de hace {age} | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | esperando a sitrep… | Top row, at start: nothing has been read yet. | |
| `splash.loading` | reading your sessions… | leyendo tus sesiones… | Under the radar while the dashboard starts. New in 1.6.6; not reviewed yet. | |
| `cluster.demo` | DEMO: made-up sessions | DEMO: sesiones inventadas | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | DEMO | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | x exit | x salir | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter ir | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s ordenar | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | S size | S tamaño | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.move` | hjkl move | hjkl mover | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.name` | n name | n nombrar | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.filter` | / filter | / filtrar | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.take` | 1-9 take | 1-9 asignar | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.show_ended` | . show ended | . ver terminadas | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.hide_ended` | . hide ended | . ocultar terminadas | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.tab` | tab switch | tab cambiar | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.help` | ? help | ? ayuda | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |

### The Table tab headings and the sort note

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `col.id` | ID | ID | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.directory` | DIRECTORY | CARPETA | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.state` | STATE | ESTADO | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.queue` | QUEUE | COLA | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.ctx` | CTX | CTX | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.now` | NOW | AHORA | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `sort.label` | sort: {name} | orden: {name} | The Table and the Cards say how they are sorted. | |

### The sort names

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `sort.activity` | activity | actividad | The ways to sort. | |
| `sort.state` | state | estado | The ways to sort. | |
| `sort.directory` | directory | carpeta | The ways to sort. | |
| `sort.queue` | queue | cola | The ways to sort. | |
| `sort.name` | name | nombre | The ways to sort. | |

### The words on a card

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `label.objective` | Objective: | Objetivo: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress` | Progress: | Progreso: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now` | Now: | Ahora: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue` | Queue: | Cola: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.m` | Obj: | Obj: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.m` | Prog: | Prog: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.m` | Now: | Ahora: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.m` | Queue: | Cola: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.s` | O: | O: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.s` | P: | P: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.s` | N: | A: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.s` | Q: | C: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |

### The ? help screen

The `?` key lists the marks, the keys and the tabs. The keys themselves (`gg`, `ctrl+d`, `:q`) stay as they are typed, and only what each one does is translated. A line that ends in `.more` is the second line of the one before it.

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `help.title.marks` | Marks and colors (default theme) |  Marcas y colores (tema por defecto) | A heading of the help screen. | |
| `help.title.keys` | Keys |  Teclas | A heading of the help screen. | |
| `help.title.tabs` | Tabs |  Pestañas | A heading of the help screen. | |
| `help.readonly` | This dashboard is read-only. | Este panel es de solo lectura. | Last line, when the dashboard is read-only. | |
| `help.m.attn.key` | ┃ ● pink-red | ┃ ● rojo rosado | The marks and colors, with the color name in the first column. | |
| `help.m.attn` | Claude has stopped and the next move is yours, until you reply | Claude se detuvo y te toca a ti, hasta que respondas | The marks and colors, with the color name in the first column. | |
| `help.m.attn.more` | the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays | la barra se atenúa a los 10 minutos (SITREP_ATTN_FADE); el ● se queda | The marks and colors, with the color name in the first column. | |
| `help.m.attn.key.role` | ┃ ● needs you | ┃ ● te espera | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.recent.key.role` | ┃ recent | ┃ reciente | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.other.key.role` | ┃ other | ┃ otra | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.snoozed` | snoozed: waiting, but you said it can wait | pospuesta: esperando, pero dijiste que puede esperar | The marks and colors, with the color name in the first column. | |
| `help.m.selected` | the selected session: an arrow and a rail down its card | la sesión seleccionada: una flecha y una barra a lo largo de su tarjeta | The marks and colors, with the color name in the first column. | |
| `help.m.recent.key` | ┃ gray | ┃ gris | The marks and colors, with the color name in the first column. | |
| `help.m.recent` | the session changed in the last minute (a · without color) | la sesión cambió en el último minuto (un · sin color) | The marks and colors, with the color name in the first column. | |
| `help.m.other.key` | ┃ dim gray | ┃ gris tenue | The marks and colors, with the color name in the first column. | |
| `help.m.other` | any other session: the bracket shows where its card is | cualquier otra sesión: el corchete muestra dónde está su tarjeta | The marks and colors, with the color name in the first column. | |
| `help.m.idle` | working, but quiet for 10 minutes: it may have been interrupted | trabajando, pero en silencio desde hace 10 minutos: quizá se interrumpió | The marks and colors, with the color name in the first column. | |
| `help.m.branch` | a Branch: ⑂ names the session it was forked from, and └ sits under it | una rama: ⑂ nombra la sesión de la que salió, y └ va debajo de ella | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.move` | move the selection (the ▶ arrow and bar) | mover la selección (la flecha ▶ y la barra) | A key, and what it does. | |
| `help.k.arrows` | the same, as in vi and top | lo mismo, como en vi y top | A key, and what it does. | |
| `help.k.enter` | jump to its tmux pane or cmux surface | ir a su panel de tmux o superficie de cmux | A key, and what it does. | |
| `help.k.copy` | copy the id, or its sitrep resume command | copiar el id, o su comando sitrep resume | A key, and what it does. | |
| `help.k.branch` | start a Branch of the session in a new tab beside it in tmux, cmux or iTerm2, with a topic if you type one; elsewhere copy the command: sitrep branch | iniciar una rama de la sesión en una pestaña nueva a su lado en tmux, cmux o iTerm2, con un tema si escribes uno; si no, copiar el comando: sitrep branch | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.resume` | resume an ended session in a new tab | reanudar una sesión terminada en una pestaña nueva | New with resume (1.7.1); not reviewed yet. | |
| `help.k.view` | the selected session in full (esc closes; q, i: queues) | la sesión seleccionada completa (esc cierra; q, i: colas) | A key, and what it does. | |
| `help.k.tabs` | switch tab (left and right too) | cambiar de pestaña (también izquierda y derecha) | A key, and what it does. | |
| `help.k.wall` | on the Wall: the tile left, right, above, below | en el Mosaico: el recuadro a la izquierda, derecha, arriba, abajo | A key, and what it does. | |
| `help.k.wall.more` | (left of the first and right of the last: the tab) | (a la izquierda del primero y a la derecha del último: la pestaña) | A key, and what it does. | |
| `help.k.take` | take that inbox item into the selected session | asignar ese elemento de la bandeja a la sesión seleccionada | A key, and what it does. | |
| `help.k.ended` | show or hide ended sessions | ver u ocultar las sesiones terminadas | A key, and what it does. | |
| `help.k.sort` | cycle the sort of the sessions (Cards and Wall together, the Table on its own) | cambiar el orden de las sesiones (Tarjetas y Mosaico juntos, la Tabla aparte) | A key, and what it does. | |
| `help.k.filter` | filter the sessions; enter keeps it, esc clears it | filtrar las sesiones; enter lo guarda, esc lo borra | A key, and what it does. | |
| `help.k.line` | in a line: move; ctrl+w ctrl+u ctrl+k delete | en una línea: mover; ctrl+w ctrl+u ctrl+k borrar | A key, and what it does. | |
| `help.k.queues` | the inbox, or the session's queue; in a queue, the other one | la bandeja de entrada, o la cola de la sesión; en una cola, la otra | A key, and what it does. | |
| `help.k.edit` | add, edit, remove (asks), move up, down, top | añadir, editar, quitar (pregunta), subir, bajar, al principio | A key, and what it does. | |
| `help.k.send` | take an inbox item; pin, unpin; m sends it on | asignar un elemento de la bandeja; fijar, desfijar; m lo envía | A key, and what it does. | |
| `help.k.name` | name the selected session (an alias); empty clears it | nombrar la sesión seleccionada (un alias); vacío lo borra | A key, and what it does. | |
| `help.k.snooze` | snooze it until it changes; z again ends it | posponerla hasta que cambie; z otra vez lo anula | A key, and what it does. | |
| `help.k.colors` | choose the colors: a preview, a picker, and a write to sitrep.conf | elegir los colores: vista previa, selector y guardado en sitrep.conf | A key, and what it does. | |
| `help.k.prune` | prune the sessions that are gone (asks first) | limpiar las sesiones que ya no están (pregunta antes) | A key, and what it does. | |
| `help.k.refresh` | refresh now | actualizar ahora | A key, and what it does. | |
| `help.k.help` | this list, from any screen | esta lista, desde cualquier pantalla | A key, and what it does. | |
| `help.k.quit` | exit the program (esc goes back; ctrl+c works too) | salir del programa (esc vuelve atrás; ctrl+c también sirve) | A key, and what it does. | |
| `help.t.cards` | every session as a block: Objective, Progress, Now and the queue | cada sesión como un bloque: Objetivo, Progreso, Ahora y la cola | What each tab shows. | |
| `help.t.table` | one line per session (CTX: context left) | una línea por sesión (CTX: contexto restante) | What each tab shows. | |
| `help.t.wall` | the sessions as tiles of one size, many to a screen, those that need you first | las sesiones como recuadros del mismo tamaño, muchas por pantalla, primero las que te esperan | What each tab shows. | |

### The color tool (`sitrep colors`, and `C` in the dashboard)

The names of the colors in the list (`accent`, `dim`, `hot`, `attn`, `error`, `snoozed`) are the names that are written in the settings file, so they stay in English; the tool shows them as they are. Everything else around them is translated. Where a line has {path}, {err}, {name} or {saved}, that part is filled in by the program (a file name, a system message) and may be English.

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `colors.too_short` | make the window taller ({rows} rows) to choose colors; esc leaves | agranda la ventana ({rows} filas) para elegir colores; esc sale |  | |
| `colors.kind.light` | light | claro |  | |
| `colors.kind.dark` | dark | oscuro |  | |
| `colors.head` | Colors   theme: {theme}   preview: {tab}, {kind} terminal (tab, t switch) |  Colores   tema: {theme}   vista previa: {tab}, terminal {kind} (tab, t cambian) |  | |
| `colors.sample_error` | error: a sample error (showing data from 12s ago) | error: un error de ejemplo (datos de hace 12s) |  | |
| `colors.gallery.head` | Themes   preview: {kind} terminal (t switches) |  Temas   vista previa: terminal {kind} (t cambia) |  | |
| `colors.gallery.footer` | j/k move  enter choose  t light/dark  esc back   ✓ is the theme now |  j/k mover  enter elegir  t claro/oscuro  esc volver   ✓ es el tema actual |  | |
| `colors.gallery.accent` | accent |  acento  |  | |
| `colors.gallery.recent` | recent |  reciente  |  | |
| `colors.gallery.needs` | ● needs you |  ● te espera  |  | |
| `colors.gallery.snoozed` | ○ snoozed | ○ pospuesta |  | |
| `colors.gallery.dim` | dim | tenue |  | |
| `colors.gallery.error` | error |  error  |  | |
| `colors.mono` | (mono has no colors) | (mono no tiene colores) |  | |
| `colors.footer.quit` | quit without writing?  y/n |  ¿salir sin escribir?  y/n |  | |
| `colors.footer.write` | y write these lines  n cancel |  y escribir estas líneas  n cancelar |  | |
| `colors.footer.edit` | {name} ({kind} terminal): {text}▏{numbers}  h/l hue  j/k light  H/L chroma  enter keeps  esc cancels |  {name} (terminal {kind}): {text}▏{numbers}  h/l tono  j/k claridad  H/L croma  enter guarda  esc cancela |  | |
| `colors.footer.rows` | j/k move  enter edit  r reset  t light/dark  w write  esc leave  x exit |  j/k mover  enter editar  r restablecer  t claro/oscuro  w escribir  esc volver  x salir |  | |
| `colors.footer.theme` | j/k move  enter themes  h/l next theme  r reset  t light/dark  w write  esc leave  x exit |  j/k mover  enter temas  h/l tema siguiente  r restablecer  t claro/oscuro  w escribir  esc volver  x salir |  | |
| `colors.msg.mono` | mono has no colors: pick another theme first | mono no tiene colores: elige antes otro tema |  | |
| `colors.msg.notcolor` | not a color: use #rrggbb or a number from 0 to 255 | no es un color: usa #rrggbb o un número de 0 a 255 |  | |
| `colors.msg.readonly` | read-only: nothing is written | solo lectura: no se escribe nada |  | |
| `colors.msg.cannot_read` | cannot read {path}: {err} | no se puede leer {path}: {err} |  | |
| `colors.msg.changed_looking` | the file changed while you looked: check the lines again | el archivo cambió mientras mirabas: revisa las líneas otra vez |  | |
| `colors.msg.no_backup` | nothing written, no backup could be made: {err} | no se escribió nada, no se pudo hacer una copia: {err} |  | |
| `colors.msg.changed_now` | the file changed just now: nothing was written, try again | el archivo acaba de cambiar: no se escribió nada, inténtalo de nuevo |  | |
| `colors.msg.not_written` | nothing written: {err} | no se escribió nada: {err} |  | |
| `colors.msg.written_unread` | written, but the file could not be read back to check it ({saved}) | escrito, pero no se pudo volver a leer el archivo para revisarlo ({saved}) |  | |
| `colors.msg.written_bad` | written, but the file is not as it should be: check it ({saved}) | escrito, pero el archivo no está como debería: revísalo ({saved}) |  | |
| `colors.msg.written` | written ({saved}); sitrep dash shows it at its next refresh | escrito ({saved}); sitrep dash lo muestra en su próxima actualización |  | |
| `colors.msg.not_offered` | colors: not on offer here; run sitrep colors | colores: no disponible aquí; ejecuta sitrep colors |  | |
| `colors.saved.empty` | no backup, the file was empty | sin copia, el archivo estaba vacío |  | |
| `colors.saved.backup` | backup {name} | copia {name} |  | |
| `colors.q.title` | Write to {path}: |  Escribir en {path}: |  | |
| `colors.q.was` | was |    antes   |  | |
| `colors.q.now` | now |    ahora   |  | |
| `colors.q.slash1` | In a/b: a is for a light terminal, b for a dark one. |  En a/b: a es para un terminal claro, b para uno oscuro. |  | |
| `colors.q.slash2` | A side you did not set is the theme's own color. |  Un lado que no definiste usa el color del propio tema. |  | |
| `colors.q.dropped` | {n} later line(s) of the same setting are removed: the first one counts |  líneas repetidas del mismo ajuste que se quitan: {n}; cuenta la primera |  | |
| `colors.q.empty` | Everything else stays as it is. The file is empty, so there is nothing to back up. |  Todo lo demás queda como está. El archivo está vacío, así que no hay nada que copiar. |  | |
| `colors.q.backup` | Everything else stays as it is. A backup is made first. |  Todo lo demás queda como está. Antes se hace una copia. |  | |
| `colors.q.taller` | … make the window taller to see all of it |  … agranda la ventana para verlo todo |  | |
| `colors.msg.nothing` | nothing to write: the file already holds this | nada que escribir: el archivo ya contiene esto |  | |

### The inbox and the queue screens, and their questions

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `ask.name` | y/n  name {who} {item}, taking it from {from}, which has ended? | y/n  ¿llamar {item} a {who}, quitándoselo a {from}, que ha terminado? |  | |
| `ask.take` | y/n  move inbox item {n} to {to}?  {item} | y/n  ¿mover el elemento {n} de la bandeja a {to}?  {item} |  | |
| `ask.remove` | remove item {n}? | ¿quitar el elemento {n}? |  | |
| `ask.move` | move item {n} to {to}? | ¿mover el elemento {n} a {to}? |  | |
| `ask.resume` | y/n  resume {name} in a new tab? | y/n  ¿reanudar {name} en una pestaña nueva? | New with resume (1.7.1); not reviewed yet. | |
| `prompt.branch` | branch of {name} in a new tab beside it (or the command copied); topic, enter starts, esc cancels: {text} | rama de {name} en una pestaña nueva a su lado (o el comando copiado); tema, Enter inicia, Esc cancela: {text} | New in 1.6.3; not reviewed yet. | |
| `prompt.branch.short` | branch of {name}, topic: {text} | rama de {name}, tema: {text} | New in 1.6.3; not reviewed yet. | |
| `queue.inbox` | Inbox | Bandeja de entrada |  | |
| `queue.title` | Queue {label} {dir} | Cola {label} {dir} |  | |
| `queue.gone` | Queue (the session is gone) | Cola (la sesión ya no está) |  | |
| `queue.send` | Send item {n} to | Enviar el elemento {n} a |  | |
| `queue.first` | the first {a} of {b} | los primeros {a} de {b} |  | |
| `qhint.back` | esc back | esc volver |  | |
| `lhint.save` | enter save | Enter guardar | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.full` | full: {n} characters at most | lleno: {n} caracteres como máximo | First on the line's footer when typed or pasted text did not all fit. New in 1.6.7; not reviewed yet. | |
| `lhint.cancel` | esc cancel | Esc cancelar | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.move` | ←→↑↓ move | ←→↑↓ mover | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.delete` | ctrl+w ctrl+u ctrl+k delete | ctrl+w ctrl+u ctrl+k borrar | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `qhint.move` | j/k move | j/k mover |  | |
| `qhint.readonly` | (read-only) | (solo lectura) |  | |
| `qhint.take` | t take into {target} | t asignar a {target} |  | |
| `qhint.add` | o add | o añadir |  | |
| `qhint.edit` | enter edit | enter editar |  | |
| `qhint.remove` | dd remove | dd quitar |  | |
| `qhint.send` | m send | m enviar |  | |
| `qhint.reorder` | K J T move | K J T mover |  | |
| `qhint.session` | q session queue | q cola de la sesión |  | |
| `qhint.notarget` | (no session to take into) | (ninguna sesión a la que asignarlo) |  | |
| `qhint.pin` | P pin | P fijar |  | |
| `qhint.unpin` | U unpin | U desfijar |  | |
| `qhint.inbox` | i inbox | i bandeja |  | |
| `qhint.sendhere` | enter send here | enter enviar aquí |  | |
| `qhint.choose` | j/k choose | j/k elegir |  | |
| `qhint.cancel` | esc cancel | esc cancelar |  | |
| `prompt.name` | name for {label}, enter sets, empty clears, esc cancels: {text} | nombre para {label}, enter lo pone, vacío lo borra, esc cancela: {text} |  | |
| `prompt.name.short` | name for {label}: {text} | nombre para {label}: {text} |  | |
| `more` | +{n} more | +{n} más |  | |
| `above` | +{n} above | +{n} arriba |  | |
| `inbox.title` | Inbox: {count} | Bandeja de entrada: {count} |  | |
| `inbox.key` | (i) |  (i) |  | |
| `count.empty` | empty | vacía |  | |
| `count.items` | one: {n} item / other: {n} items | one: {n} elemento / other: {n} elementos |  | |
| `count.sessions` | one: {n} session / other: {n} sessions | one: {n} sesión / other: {n} sesiones |  | |

### Messages: what could not be done, and why

A refusal reads "the action: the reason", for example `supprimer : la file est vide`. The actions (`verb.`) are the first word, and the reasons (`why.`) the second part.

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `verb.take` | take | asignar |  | |
| `verb.remove` | remove | quitar |  | |
| `verb.alias` | alias | nombrar |  | |
| `verb.move` | move | mover |  | |
| `verb.pin` | pin | fijar |  | |
| `verb.unpin` | unpin | desfijar |  | |
| `verb.add` | add | añadir |  | |
| `verb.edit` | edit | editar |  | |
| `verb.queue` | queue | encolar |  | |
| `verb.copy` | copy | copiar |  | |
| `verb.branch` | branch | ramificar | New with Branches (1.6.0); not reviewed yet. | |
| `verb.resume` | resume | reanudar | New with resume (1.7.1); not reviewed yet. | |
| `verb.snooze` | snooze | posponer |  | |
| `verb.prune` | prune | limpiar |  | |
| `msg.refuse` | {verb}: {why} | {verb}: {why} |  | |
| `why.busy` | busy | ocupado |  | |
| `why.refreshing` | refreshing | actualizando |  | |
| `why.readonly` | the dashboard is read-only | el panel es de solo lectura |  | |
| `why.gone` | the session is gone | la sesión ya no está |  | |
| `why.ended` | {name} has ended | {name} ha terminado |  | |
| `why.running` | {name} is running; enter jumps to it | {name} está en marcha; enter salta a ella | New with resume (1.7.1); not reviewed yet. | |
| `why.branch_no_tab` | no tab of {name} was found | no se encontró ninguna pestaña de {name} | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_path` | the path of sitrep cannot be quoted for every shell | la ruta de sitrep no se puede entrecomillar para todas las shells | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_nowhere` | no terminal here can open a tab | ninguna terminal de aquí puede abrir una pestaña | New with Branches (1.6.2); not reviewed yet. | |
| `why.branch_no_pane` | {app} opened a window but gave no pane to type into | {app} abrió una ventana, pero no dio ningún panel donde escribir | New with Branches (1.6.2); not reviewed yet. | |
| `why.resume_no_tab` | no tab of this dashboard was found | no se encontró la pestaña de este panel | New with resume (1.7.1); not reviewed yet. | |
| `why.unusual_id` | this session's id looks unusual, so it is left alone | el id de esta sesión parece inusual, así que no se toca |  | |
| `why.queue_changed` | the queue changed | la cola cambió |  | |
| `why.sessions_changed` | the sessions changed | las sesiones cambiaron |  | |
| `why.no_session_selected` | no session is selected | no hay ninguna sesión seleccionada |  | |
| `why.no_session_to_take` | there is no session to take it into | no hay ninguna sesión a la que asignarlo |  | |
| `why.inbox_empty` | the inbox is empty | la bandeja de entrada está vacía |  | |
| `why.queue_empty` | the queue is empty | la cola está vacía |  | |
| `why.not_editable_here` | the item holds a character this line cannot show; change it with sitrep edit | el elemento tiene un carácter que esta línea no puede mostrar; cámbialo con sitrep edit | New in 1.6.3; not reviewed yet. | |
| `why.no_inbox_item` | no inbox item {n} | no hay elemento {n} en la bandeja |  | |
| `why.no_other_queue` | there is no other queue to send it to | no hay otra cola a la que enviarlo |  | |
| `why.first` | already first | ya es el primero |  | |
| `why.last` | already last | ya es el último |  | |
| `why.past_shown` | the next place is past the items shown | el siguiente lugar está más allá de los elementos mostrados |  | |
| `why.nothing_to` | nothing to {verb} | nada que {verb} |  | |
| `why.unchanged` | unchanged | sin cambios |  | |
| `why.alias_grammar` | a name is lowercase letters, digits and hyphens, starting with a letter (32 at most) | un nombre lleva minúsculas, dígitos y guiones, y empieza por una letra (32 como máximo) |  | |
| `why.nothing_to_set` | nothing to set | nada que definir |  | |
| `why.alias_running` | {text} is the name of {label}, which is running | {text} es el nombre de {label}, que está activa |  | |
| `why.registry` | Claude Code's live-session registry cannot be read | no se puede leer el registro de sesiones activas de Claude Code |  | |
| `why.unusual_copy` | this session's id looks unusual, so it is not copied | el id de esta sesión parece inusual, así que no se copia |  | |
| `why.no_snooze` | {name} does not need you, so there is nothing to snooze | {name} no te necesita, así que no hay nada que posponer |  | |

### Messages: what was done, and what a key does

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `say.t_inbox` | t takes an item out of the inbox: i opens it | t saca un elemento de la bandeja de entrada: i la abre |  | |
| `say.no_pin_inbox` | the inbox has no pinned items: {key} works in a session's queue | la bandeja de entrada no tiene elementos fijados: {key} funciona en la cola de una sesión |  | |
| `say.removed` | removed: {item} | quitado: {item} |  | |
| `say.nothing_to_prune` | nothing to prune | nada que limpiar |  | |
| `say.what_id` | session id | id de sesión |  | |
| `say.what_command` | command | comando |  | |
| `say.copied` | copied the {what}: {text} | copiado ({what}): {text} |  | |
| `say.branch_copied` | copied the command, as {why}: {text} | comando copiado, porque {why}: {text} | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_opened` | opened a branch of {name} in a new tab | rama de {name} abierta en una pestaña nueva | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_maybe` | {app} took too long to answer, so a tab for the branch of {name} may have opened; look before you try again | {app} tardó demasiado en responder, así que quizá se abrió una pestaña para la rama de {name}; mira antes de reintentar | New with Branches (1.6.0); not reviewed yet. | |
| `say.resume_opened` | resumed {name} in a new tab | {name} reanudada en una pestaña nueva | New with resume (1.7.1); not reviewed yet. | |
| `say.resume_maybe` | {app} took too long to answer, so a tab resuming {name} may have opened; look before you try again | {app} tardó demasiado en responder, así que quizá se abrió una pestaña que reanuda {name}; mira antes de reintentar | New with resume (1.7.1); not reviewed yet. | |
| `say.crashed` | one: {n} session stopped without ending; sitrep resume --crashed reopens it / other: {n} sessions stopped without ending; sitrep resume --crashed reopens them | one: {n} sesión se detuvo sin terminar; sitrep resume --crashed la reabre / other: {n} sesiones se detuvieron sin terminar; sitrep resume --crashed las reabre | New with resume (1.7.2); not reviewed yet. | |
| `say.unbound` | {key} is not bound, ? for help | {key} no tiene función, ? para ayuda |  | |
| `say.ended_with` | {who} ended with {items}: p moves them to the inbox | {who} terminó con {items}: p los mueve a la bandeja de entrada |  | |
| `filter.nomatch` | no session matches the filter | ninguna sesión coincide con el filtro |  | |
| `filter.ended_hidden` | ({n} ended hidden, press .) |  (terminadas ocultas: {n}, presiona .) |  | |

### The detail view (`v` or space on a session)

The labels down the left (`detail.label.`), what is said after the state (`detail.state.`), the context window line (`detail.ctx.`, where {used} and {window} are token counts such as 80k and 200k, and {age} is a short age such as 2m), and the keys at the bottom (`dhint.`).

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `detail.label.session` | Session | Sesión |  | |
| `detail.label.message_as` | Agent | Agente | The name Claude Code gives the session among its peers, which SendMessage takes. New in 1.6.3; not reviewed yet. | |
| `detail.label.branch` | Branch of | Rama de | New with Branches (1.6.0); not reviewed yet. | |
| `detail.label.directory` | Directory | Carpeta |  | |
| `detail.label.state` | State | Estado |  | |
| `detail.label.process` | Process | Proceso |  | |
| `detail.label.quiet` | Quiet | Sin actividad |  | |
| `detail.label.context` | Context | Contexto |  | |
| `detail.label.pinned` | Pinned | Fijado |  | |
| `detail.label.objective` | Objective | Objetivo |  | |
| `detail.label.progress` | Progress | Progreso |  | |
| `detail.label.now` | Now | Ahora |  | |
| `detail.label.queue` | Queue | Cola |  | |
| `detail.state.dialog` | (waiting at a permission dialog) | (esperando en un diálogo de permiso) |  | |
| `detail.state.you` | (waiting for you) | (te está esperando) |  | |
| `detail.state.snoozed` | (snoozed until it changes) | (pospuesta hasta que cambie) |  | |
| `detail.proc.unknown` | not known here | desconocido aquí |  | |
| `detail.proc.pid` | pid {n} | pid {n} |  | |
| `detail.pinned` | yes: the Objective is kept as set | sí: el Objetivo se mantiene como se definió |  | |
| `detail.queue.some` | {n} items, the first {m} shown | {n} elementos, se muestran los primeros {m} |  | |
| `detail.ctx.text` | {used} / {window} tokens  ({pct}% used, {left}% left) | {used} / {window} tokens  ({pct} % usado, {left} % libre) |  | |
| `detail.ctx.now` | seen now |   visto ahora |  | |
| `detail.ctx.ago` | seen {age} ago |   visto hace {age} |  | |
| `detail.ctx.none` | not reported yet (the status line records it) | aún sin datos (la línea de estado lo registra) |  | |
| `dhint.back` | esc back | esc volver |  | |
| `dhint.session` | h/l session | h/l sesión |  | |
| `dhint.jump` | enter jump | enter ir |  | |
| `dhint.snooze` | z snooze | z posponer |  | |
| `dhint.queue` | q queue | q cola |  | |
| `dhint.scroll` | j/k scroll | j/k desplazar |  | |
| `dhint.ends` | gg/G ends | gg/G extremos |  | |
| `dhint.copy` | y copy id | y copiar id |  | |
| `dhint.branch` | b branch | b rama | New with Branches (1.6.0); not reviewed yet. | |
| `dhint.resume` | R resume | R reanudar | New with resume (1.7.1); not reviewed yet. | |
| `dhint.lines` | lines {a}-{b} of {c} | líneas {a}-{b} de {c} |  | |

### Sizes (the S key)

How much each session shows on the Cards (full, medium, short, compact) and the size of a tile on the Wall (standard, roomy, compact). A note `size: …` appears above the list when a size was chosen.

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `size.label` | size: {name} | tamaño: {name} |  | |
| `size.full` | full | completo |  | |
| `size.medium` | medium | mediano |  | |
| `size.short` | short | corto |  | |
| `size.compact` | compact | compacto |  | |
| `size.standard` | standard | estándar |  | |
| `size.roomy` | roomy | amplio |  | |
| `say.table_no_size` | the Table has no size | la Tabla no tiene tamaño |  | |
| `help.k.size` | size: how much each session shows on the Cards (full, medium, short, compact), or the Wall's tile size | tamaño: cuánto muestra cada sesión en las Tarjetas (completo, mediano, corto, compacto), o el tamaño de los recuadros del Mosaico |  | |

### The answers of the commands

The line that appears at the bottom of the dashboard after you snooze, add, move, rename and so on. {label} is the name or short id of a session, {n} a number, {text} and {item} text of the user's own.

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `cmd.queued` | queued on {label} (now {n}) | en cola en {label} (ahora {n}) |  | |
| `cmd.item` | item {n} on {label}: {text} | elemento {n} en {label}: {text} |  | |
| `cmd.moved` | moved to {label}: {item} | movido a {label}: {item} |  | |
| `cmd.pinned` | objective set on {label} | objetivo fijado en {label} |  | |
| `cmd.unpinned` | objective on {label} will be summarized again | el objetivo de {label} se volverá a resumir |  | |
| `cmd.alias.set` | {label} is now called {name} | {label} ahora se llama {name} |  | |
| `cmd.alias.same` | {label} is already called {name} | {label} ya se llama {name} |  | |
| `cmd.alias.taken` | {label} is now called {name}, taken from {from}, which has ended | {label} ahora se llama {name} (nombre tomado de {from}, que ha terminado) |  | |
| `cmd.alias.off` | {label} is no longer called {old} | {label} ya no se llama {old} |  | |
| `cmd.alias.none` | {label} has no alias | {label} no tiene alias |  | |
| `cmd.snoozed` | snoozed {label} until it changes | {label} pospuesta hasta que cambie |  | |
| `cmd.unsnoozed` | {label} is no longer snoozed | {label} ya no está pospuesta |  | |
| `cmd.prune.would_mark` | would mark {who} ended | marcaría {who} como terminada |  | |
| `cmd.prune.marked` | marked {who} ended | {who} marcada como terminada |  | |
| `cmd.prune.would_ask` | would ask: move {n} item(s) from {who} to the inbox | preguntaría: mover {n} elemento(s) de {who} a la bandeja de entrada |  | |
| `cmd.prune.kept` | kept {n} item(s) on {who} | elementos que se quedan en {who}: {n} |  | |
| `cmd.prune.would_total` | would mark {marked} ended, would ask about {asked} item(s) | se marcarían como terminadas: {marked}; se preguntaría por elementos: {asked} |  | |
| `cmd.prune.total` | {marked} marked ended, {moved} item(s) moved to the inbox | marcadas como terminadas: {marked}; movidos a la bandeja de entrada: {moved} |  | |

### The status line under the prompt (what Claude Code shows below your input)

The lines of Objective, Progress and Now use the labels `label.objective`, `label.progress` and `label.now` from the card section above. Where the line has {name} it is the short id of the session, {count} is the number of queue items, {next} the first item, and {inbox} the inbox count.

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `status.objective_unset` | Objective: (set on your first prompt) | Objetivo: (se define con tu primer prompt) |  | |
| `status.queue` | Queue [id {name}]: {count} | Cola [id {name}]: {count} |  | |
| `status.queue.next` | Queue [id {name}]: {count}, next: {next} | Cola [id {name}]: {count}, siguiente: {next} |  | |
| `status.queue.inbox` | Queue [id {name}]: {count}  Inbox: {inbox} | Cola [id {name}]: {count}  Bandeja: {inbox} |  | |
| `status.queue.next.inbox` | Queue [id {name}]: {count}, next: {next}  Inbox: {inbox} | Cola [id {name}]: {count}, siguiente: {next}  Bandeja: {inbox} |  | |
| `status.update` | Update: sitrep {latest} is out (you have {current}); see the README, Updating | Actualización: ya salió sitrep {latest} (tienes {current}); mira el README, Updating |  | |
| `status.backup` | one: Backup: the last one was {n} day ago (sitrep backup) / other: Backup: the last one was {n} days ago (sitrep backup) | one: Copia de seguridad: la última es de hace {n} día (sitrep backup) / other: Copia de seguridad: la última es de hace {n} días (sitrep backup) |  | |

### The filter

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `filter.count` | ({a} of {b}) | ({a} de {b}) |  | |
| `filter.typing` | filter, enter keeps, esc cancels, ctrl+u clears: {text}  {count} | filtro, enter guarda, esc cancela, ctrl+u borra: {text}  {count} |  | |
| `filter.typing.short` | filter, esc cancels: {text}  {count} | filtro, esc cancela: {text}  {count} |  | |
| `filter.typing.min` | /{text}  {count} | /{text}  {count} |  | |
| `filter.kept` | /{text}  {count}  esc clears the filter | /{text}  {count}  esc borra el filtro |  | |
| `filter.kept.short` | /{text}  {count} | /{text}  {count} |  | |

### Prune screen

The screen that asks before sessions that are gone are marked ended and their queue items moved.

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `prune.title` | Prune the sessions that are gone | Limpiar las sesiones que ya no están |  | |
| `prune.looking` | looking… | buscando… |  | |
| `prune.working` | working… | trabajando… |  | |
| `prune.y` | y   mark them ended, and move their queue items to the inbox |   y   marcarlas como terminadas y mover los elementos de su cola a la bandeja de entrada |  | |
| `prune.n` | n   mark them ended, and leave the items where they are |   n   marcarlas como terminadas y dejar los elementos donde están |  | |
| `prune.esc` | esc cancel |   esc cancelar |  | |
| `prune.hint` | y yes  n keep items  esc cancel |  y sí  n dejar elementos  esc cancelar  |  | |
| `prune.hint.busy` | prune |  limpiando  |  | |

### Jump

What the dashboard says when it jumps to the terminal of a session, and why it cannot.

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `jump.done` | jumped to {label} | ahora en {label} |  | |
| `jump.not_installed` | {name} is not installed | {name} no está instalado |  | |
| `jump.cmd_msg` | {name}: {msg} | {name}: {msg} |  | |
| `jump.cmd_failed` | {name} failed | {name} falló |  | |
| `jump.nowhere` | not in tmux, cmux, iTerm2 or Terminal: run the dashboard inside one to jump | no estás en tmux, cmux, iTerm2 ni Terminal: abre el panel en uno de ellos para ir |  | |
| `jump.no_process` | sitrep does not know this session's process | sitrep no conoce el proceso de esta sesión |  | |
| `jump.several` | several terminals are attached to this session | hay varios terminales conectados a esta sesión |  | |
| `jump.nopane` | not in a pane here | no se ve en ningún panel de terminal aquí |  | |
| `jump.nopane.attach` | not in a pane here; if it runs in the background, open it with: claude attach {id} | no se ve en ningún panel de terminal aquí; si se ejecuta en segundo plano, ábrela con: claude attach {id} |  | |
| `jump.nopane.cmux` | not in a pane here; cmux said: {err} | no se ve en ningún panel de terminal aquí; cmux dijo: {err} |  | |
| `jump.nopane.attach.cmux` | not in a pane here; if it runs in the background, open it with: claude attach {id}; cmux said: {err} | no se ve en ningún panel de terminal aquí; si se ejecuta en segundo plano, ábrela con: claude attach {id}; cmux dijo: {err} |  | |
| `jump.macos` | macOS did not let this terminal control {app}: allow it in System Settings > Privacy & Security > Automation | macOS no dejó controlar {app} desde aquí: permítelo en Ajustes del Sistema > Privacidad y seguridad > Automatización |  | |
| `jump.ask_failed` | could not ask {app}: {err} | no se pudo consultar a {app}: {err} |  | |
| `setting.queue_items` | how many queue items a listing shows | cuántos elementos de una cola muestra una lista |  | |
| `setting.status_lines` | which lines of the status line's block show | qué líneas del bloque de la línea de estado se muestran |  | |
| `setting.highlight_seconds` | how long a session counts as recently active, in seconds (0 turns the highlight off) | cuánto tiempo cuenta una sesión como activa hace poco, en segundos (0 apaga el resaltado) |  | |
| `setting.highlight_sgr` | the highlight, as terminal SGR codes | el resaltado, como códigos SGR del terminal |  | |
| `setting.attn_fade` | how long a session that needs you keeps the needs-you color, in seconds (0 never fades) | cuánto tiempo una sesión que te espera mantiene su color, en segundos (0 nunca se atenúa) |  | |
| `setting.debounce` | the seconds between two summaries of a session (0 turns the wait off) | los segundos entre dos resúmenes de una sesión (0 quita la espera) |  | |
| `setting.check_updates` | look once a day for a newer release | buscar una versión más nueva una vez al día |  | |
| `setting.theme` | the dashboard's color theme | el tema de colores del panel |  | |
| `setting.colors` | single colors of the theme | colores concretos del tema |  | |
| `setting.tui_interval` | how often the dashboard refreshes | cada cuánto se actualiza el panel |  | |
| `setting.tui_readonly` | the dashboard and the color tool have no key that changes state | el panel y la herramienta de colores no tienen ninguna tecla que cambie el estado |  | |
| `setting.tui_bell` | the dashboard rings the bell when a session starts needing you | el panel hace sonar la campana cuando una sesión empieza a esperarte |  | |
| `setting.tui_hints` | the dashboard's bottom row names the keys when it is idle | la fila de abajo del panel nombra las teclas cuando está libre |  | |
| `setting.tui_mouse` | a click in the dashboard selects a row, and the wheel scrolls | un clic en el panel elige una fila y la rueda desplaza | Changed in 1.6.4 (the wheel); not reviewed yet. | |
| `setting.tui_splash` | a radar sweeps while the dashboard starts; any key skips it | un radar gira mientras arranca el panel; cualquier tecla lo salta | New in 1.6.6; not reviewed yet. | |
| `setting.tui_wheel` | with the mouse on, the most steps a second the wheel makes in the dashboard | con el ratón activado, los pasos por segundo que hace como mucho la rueda en el panel | New in 1.6.5; not reviewed yet. | |
| `setting.log` | keep a history log of every change (it holds the text of items) | llevar un historial de cada cambio (contiene el texto de los elementos) |  | |
| `setting.log_max` | the most megabytes the history log holds | el máximo de megabytes del historial |  | |
| `setting.log_days` | the most days an entry of the history log is kept | el máximo de días que se guarda una entrada del historial |  | |
| `setting.queue_nudge` | the hooks tell Claude how many items are queued, so that it asks you before it starts the next | los hooks le dicen a Claude cuántos elementos hay en cola, para que te pregunte antes de empezar el siguiente |  | |
| `setting.backup_warn` | say so when the last backup is more than this many days old (0 never says so) | avisar cuando la última copia tiene más de estos días (0 nunca avisa) |  | |
| `setting.lang` | the language of the dashboard's own words | el idioma de las palabras propias del panel |  | |
| `setting.summary_lang` | the language of the three lines of a summary | el idioma de las tres líneas de un resumen |  | |

### Errors of a refresh and the help bar

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `msg.error` | error: {err} | error: {err} |  | |
| `msg.error.old` | error: {err} (showing data from {secs}s ago) | error: {err} (datos de hace {secs}s) |  | |
| `verb.jump` | jump | ir |  | |
| `help.bar` | keys   any key closes this list |  teclas   cualquier tecla cierra esta lista |  | |
| `help.bar.scroll` | keys   j/k scroll ({a}-{b} of {c})   any other key closes |  teclas   j/k desplazar ({a}-{b} de {c})   cualquier otra tecla cierra |  | |

### Words that are not in the lists above

| Key | English | Español (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `more.items` | +{n} more | +{n} más | | |
| `wall.queue.none` | no queue | sin cola | | |
| `wall.queue.count` | {n} queued | {n} en cola | | |
| `wall.queue.first` | {n} queued: {item} | {n} en cola: {item} | | |
| `colors.none` | (none) | (ninguno) | | |
| `jump.background` | no terminal shows this background session; open it with: claude attach {id} | ningún terminal muestra esta sesión en segundo plano; ábrela con: claude attach {id} | | |
