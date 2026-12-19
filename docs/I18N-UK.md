# Ukrainian wording to review (uk, draft)

These are the words that the dashboard shows when `SITREP_LANG=uk` is set (or the locale is Ukrainian). They are a first draft made by machine, and they need a native reader. For each line, please say if it is right, or write what you would say. The English is on the left, the draft Ukrainian next to it, and where the text appears after that.

You do not need to read any code. Send the corrections as a list (the key, and the new Ukrainian), or write them in the last column, and open an issue on GitHub.

## What to look at first

1. **Russianisms.** This draft was written by machine just after a Russian one, and it was written fresh, not converted, to keep Russian words and calques out. Please mark any word that reads as *суржик* or as a translation from Russian rather than from English. This matters more than any other point.

2. **Ви, not ти,** in lower case as interfaces write it, and the infinitive for actions in the key hints (`x вийти`, `s сортувати`, `n назвати`).

3. **Plurals have three forms**: `one` (1, 21), `few` (2-4, 22-24) and `many` (0, 5-20, 25-30): `1 сесія`, `3 сесії`, `5 сесій`. Where English writes `{n} item(s)`, or a number before a noun that would have to agree with it, the draft puts the number after a colon (`у черзі: {n}`, `елементів: {n}`, `● чекають на вас: 2`).

4. **A session is feminine** (`сесія`): `завершена`, `заблокована`, and `сесія {name} завершилася` where a verb needs a subject. A `{label}`, `{who}` or `{name}` is an id or a name such as `api` or `c5d0`, so it is never declined.

5. **The apostrophe** is `ʼ` (U+02BC), as in `імʼя`. Say if you would rather see `'` or `’`.

6. **Words to check**: `Мета` (Objective), `Поступ` (Progress; or `Прогрес`?), `Зараз` (Now), `Черга` (queue), `Вхідні` (inbox), `Тека` (directory; or `Каталог`?), `мовчить?` (idle?, a session that is working but has been quiet for ten minutes), `відкласти` and `відкладено` (snooze, as phones say it), `взяти` (take: keys 1 to 9 put an inbox item at the end of the selected session's queue), `Плитки` (the Wall tab, a screen of tiles).

7. **Ages stay short and English** (`3m`, `2h`, `5d`): the code writes them, not the catalog.

8. **The keys are Latin letters.** With the Ukrainian keyboard layout on, a key such as `x` types `ч`, which the dashboard does not know yet. This is not a matter of wording, but say if it gets in your way.

9. **"дашборд" for the dashboard**, and **"панель"** only for a tmux pane, so that `сесія не в жодній панелі tmux` cannot be read as being about the dashboard.

## The words

The key is only for finding the line in the code. A placeholder such as {n} is a number, and {age} is a short age such as 12s, 3m or 2h; they must stay in the line.

### Tabs

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `tab.cards` | Cards | Картки | The three tabs at the top left. | |
| `tab.table` | Table | Таблиця | The three tabs at the top left. | |
| `tab.wall` | Wall | Плитки | The three tabs at the top left. | |

### State words

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `state.working` | working | працює | The state of a session, in the STATE column and on the cards. The age follows it, as in "чекає 3m". | |
| `state.waiting` | waiting | чекає | The state of a session, in the STATE column and on the cards. The age follows it, as in "чекає 3m". | |
| `state.idle` | idle? | мовчить? | The state of a session, in the STATE column and on the cards. The age follows it, as in "чекає 3m". | |
| `state.ended` | ended | завершена | The state of a session, in the STATE column and on the cards. The age follows it, as in "чекає 3m". | |
| `state.running` | running | запущена | The state of a session, in the STATE column and on the cards. The age follows it, as in "чекає 3m". | |
| `state.blocked` | blocked | заблокована | The state of a session, in the STATE column and on the cards. The age follows it, as in "чекає 3m". | |

### The top row

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `cluster.need` | ● {n} need you | ● чекають на вас: {n} | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | активних: {n} | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | завершених: {n} | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | вхідні {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | покинуто: {n} (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | копія: {n} дн. тому | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! дані {age} тому | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | чекаємо на sitrep… | Top row, at start: nothing has been read yet. | |
| `splash.loading` | reading your sessions… | читаємо ваші сесії… | Under the radar while the dashboard starts. New in 1.6.6; not reviewed yet. | |
| `cluster.demo` | DEMO: made-up sessions | ДЕМО: вигадані сесії | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | ДЕМО | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | x exit | x вийти | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter перейти | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s сортувати | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | S size | S розмір | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.move` | hjkl move | hjkl рухати | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.name` | n name | n назвати | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.filter` | / filter | / фільтр | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.take` | 1-9 take | 1-9 взяти | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.show_ended` | . show ended | . показати завершені | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.hide_ended` | . hide ended | . сховати завершені | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.tab` | tab switch | tab вкладка | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.help` | ? help | ? довідка | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |

### The Table tab headings and the sort note

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `col.id` | ID | ID | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.directory` | DIRECTORY | ТЕКА | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.state` | STATE | СТАН | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.queue` | QUEUE | ЧЕРГА | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.ctx` | CTX | CTX | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.now` | NOW | ЗАРАЗ | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `sort.label` | sort: {name} | сортування: {name} | The Table and the Cards say how they are sorted. | |

### The sort names

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `sort.activity` | activity | активність | The ways to sort. | |
| `sort.state` | state | стан | The ways to sort. | |
| `sort.directory` | directory | тека | The ways to sort. | |
| `sort.queue` | queue | черга | The ways to sort. | |
| `sort.name` | name | імʼя | The ways to sort. | |

### The words on a card

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `label.objective` | Objective: | Мета: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress` | Progress: | Поступ: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now` | Now: | Зараз: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue` | Queue: | Черга: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.m` | Obj: | Мета: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.m` | Prog: | Поступ: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.m` | Now: | Зараз: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.m` | Queue: | Черга: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.s` | O: | М: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.s` | P: | П: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.s` | N: | З: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.s` | Q: | Ч: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |

### The ? help screen

The `?` key lists the marks, the keys and the tabs. The keys themselves (`gg`, `ctrl+d`, `:q`) stay as they are typed, and only what each one does is translated. A line that ends in `.more` is the second line of the one before it.

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `help.title.marks` | Marks and colors (default theme) |  Позначки й кольори (типова тема) | A heading of the help screen. | |
| `help.title.keys` | Keys |  Клавіші | A heading of the help screen. | |
| `help.title.tabs` | Tabs |  Вкладки | A heading of the help screen. | |
| `help.readonly` | This dashboard is read-only. | Цей дашборд лише для читання. | Last line, when the dashboard is read-only. | |
| `help.m.attn.key` | ┃ ● pink-red | ┃ ● рожево-червоний | The marks and colors, with the color name in the first column. | |
| `help.m.attn` | Claude has stopped and the next move is yours, until you reply | Claude зупинився, і наступний хід ваш, доки ви не відповісте | The marks and colors, with the color name in the first column. | |
| `help.m.attn.more` | the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays | смуга тьмяніє через 10 хвилин (SITREP_ATTN_FADE); ● лишається | The marks and colors, with the color name in the first column. | |
| `help.m.attn.key.role` | ┃ ● needs you | ┃ ● чекають на вас | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.recent.key.role` | ┃ recent | ┃ нещодавні | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.other.key.role` | ┃ other | ┃ інші | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.snoozed` | snoozed: waiting, but you said it can wait | відкладено: чекає, але ви сказали, що вона почекає | The marks and colors, with the color name in the first column. | |
| `help.m.selected` | the selected session: an arrow and a rail down its card | вибрана сесія: стрілка й лінія вздовж її картки | The marks and colors, with the color name in the first column. | |
| `help.m.recent.key` | ┃ gray | ┃ сірий | The marks and colors, with the color name in the first column. | |
| `help.m.recent` | the session changed in the last minute (a · without color) | сесія змінилася за останню хвилину (· без кольору) | The marks and colors, with the color name in the first column. | |
| `help.m.other.key` | ┃ dim gray | ┃ темно-сірий | The marks and colors, with the color name in the first column. | |
| `help.m.other` | any other session: the bracket shows where its card is | будь-яка інша сесія: дужка показує, де її картка | The marks and colors, with the color name in the first column. | |
| `help.m.idle` | working, but quiet for 10 minutes: it may have been interrupted | працює, але мовчить 10 хвилин: можливо, її перервали | The marks and colors, with the color name in the first column. | |
| `help.m.branch` | a Branch: ⑂ names the session it was forked from, and └ sits under it | гілка: ⑂ називає сесію, від якої вона відгалузилася, а └ стоїть під нею | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.move` | move the selection (the ▶ arrow and bar) | рухати вибір (стрілка ▶ і смуга) | A key, and what it does. | |
| `help.k.arrows` | the same, as in vi and top | те саме, що й у vi та top | A key, and what it does. | |
| `help.k.enter` | jump to its tmux pane or cmux surface | перейти до її панелі tmux або поверхні cmux | A key, and what it does. | |
| `help.k.copy` | copy the id, or its sitrep resume command | скопіювати id або її команду sitrep resume | A key, and what it does. | |
| `help.k.branch` | start a Branch of the session in a new tab beside it in tmux, cmux or iTerm2, with a topic if you type one; elsewhere copy the command: sitrep branch | почати гілку сесії в новій вкладці поруч у tmux, cmux або iTerm2, з темою, якщо її ввести; інакше скопіювати команду: sitrep branch | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.resume` | resume an ended session in a new tab | відновити завершену сесію в новій вкладці | New with resume (1.7.1); not reviewed yet. | |
| `help.k.view` | the selected session in full (esc closes; q, i: queues) | вибрана сесія повністю (esc закриває; q, i: черги) | A key, and what it does. | |
| `help.k.tabs` | switch tab (left and right too) | змінити вкладку (також ← і →) | A key, and what it does. | |
| `help.k.wall` | on the Wall: the tile left, right, above, below | на Плитках: плитка ліворуч, праворуч, вище, нижче | A key, and what it does. | |
| `help.k.wall.more` | (left of the first and right of the last: the tab) | (ліворуч від першої й праворуч від останньої: вкладка) | A key, and what it does. | |
| `help.k.take` | take that inbox item into the selected session | взяти цей елемент вхідних до вибраної сесії | A key, and what it does. | |
| `help.k.ended` | show or hide ended sessions | показати або сховати завершені сесії | A key, and what it does. | |
| `help.k.sort` | cycle the sort of the sessions (Cards and Wall together, the Table on its own) | змінити сортування сесій (Картки й Плитки разом, Таблиця окремо) | A key, and what it does. | |
| `help.k.filter` | filter the sessions; enter keeps it, esc clears it | фільтрувати сесії; enter лишає фільтр, esc скидає | A key, and what it does. | |
| `help.k.line` | in a line: move; ctrl+w ctrl+u ctrl+k delete | у рядку: переміщення; ctrl+w ctrl+u ctrl+k видалення | A key, and what it does. | |
| `help.k.queues` | the inbox, or the session's queue; in a queue, the other one | вхідні або черга сесії; у черзі — інша | A key, and what it does. | |
| `help.k.edit` | add, edit, remove (asks), move up, down, top | додати, змінити, видалити (запитає), вище, нижче, на початок | A key, and what it does. | |
| `help.k.send` | take an inbox item; pin, unpin; m sends it on | взяти елемент вхідних; закріпити, відкріпити; m передає далі | A key, and what it does. | |
| `help.k.name` | name the selected session (an alias); empty clears it | назвати вибрану сесію (псевдонім); порожнє імʼя прибирає його | A key, and what it does. | |
| `help.k.snooze` | snooze it until it changes; z again ends it | відкласти, доки вона не зміниться; повторне z скасовує | A key, and what it does. | |
| `help.k.colors` | choose the colors: a preview, a picker, and a write to sitrep.conf | вибрати кольори: попередній перегляд, вибір і запис у sitrep.conf | A key, and what it does. | |
| `help.k.prune` | prune the sessions that are gone (asks first) | прибрати зниклі сесії (спершу запитає) | A key, and what it does. | |
| `help.k.refresh` | refresh now | оновити зараз | A key, and what it does. | |
| `help.k.help` | this list, from any screen | цей список, з будь-якого екрана | A key, and what it does. | |
| `help.k.quit` | exit the program (esc goes back; ctrl+c works too) | вийти з програми (esc — назад; ctrl+c теж працює) | A key, and what it does. | |
| `help.t.cards` | every session as a block: Objective, Progress, Now and the queue | кожна сесія блоком: Мета, Поступ, Зараз і черга | What each tab shows. | |
| `help.t.table` | one line per session (CTX: context left) | один рядок на сесію (CTX: залишок контексту) | What each tab shows. | |
| `help.t.wall` | the sessions as tiles of one size, many to a screen, those that need you first | сесії плитками одного розміру, багато на екрані, ті, що чекають на вас, — першими | What each tab shows. | |

### The color tool (`sitrep colors`, and `C` in the dashboard)

The names of the colors in the list (`accent`, `dim`, `hot`, `attn`, `error`, `snoozed`) are the names that are written in the settings file, so they stay in English; the tool shows them as they are. Everything else around them is translated. Where a line has {path}, {err}, {name} or {saved}, that part is filled in by the program (a file name, a system message) and may be English.

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `colors.too_short` | make the window taller ({rows} rows) to choose colors; esc leaves | зробіть вікно вищим ({rows} рядків), щоб вибрати кольори; esc — вихід |  | |
| `colors.kind.light` | light | світлий |  | |
| `colors.kind.dark` | dark | темний |  | |
| `colors.head` | Colors   theme: {theme}   preview: {tab}, {kind} terminal (tab, t switch) |  Кольори   тема: {theme}   перегляд: {tab}, {kind} термінал (tab, t перемикають) |  | |
| `colors.sample_error` | error: a sample error (showing data from 12s ago) | помилка: приклад помилки (дані 12s тому) |  | |
| `colors.gallery.head` | Themes   preview: {kind} terminal (t switches) |  Теми   перегляд: {kind} термінал (t перемикає) |  | |
| `colors.gallery.footer` | j/k move  enter choose  t light/dark  esc back   ✓ is the theme now |  j/k рухати  enter вибрати  t світлий/темний  esc назад   ✓ — поточна тема |  | |
| `colors.gallery.accent` | accent |  акцент  |  | |
| `colors.gallery.recent` | recent |  нещодавні  |  | |
| `colors.gallery.needs` | ● needs you |  ● чекають на вас  |  | |
| `colors.gallery.snoozed` | ○ snoozed | ○ відкладено |  | |
| `colors.gallery.dim` | dim | тьмяний |  | |
| `colors.gallery.error` | error |  помилка  |  | |
| `colors.mono` | (mono has no colors) | (у mono немає кольорів) |  | |
| `colors.footer.quit` | quit without writing?  y/n |  вийти без запису?  y/n |  | |
| `colors.footer.write` | y write these lines  n cancel |  y записати ці рядки  n скасувати |  | |
| `colors.footer.edit` | {name} ({kind} terminal): {text}▏{numbers}  h/l hue  j/k light  H/L chroma  enter keeps  esc cancels |  {name} ({kind} термінал): {text}▏{numbers}  h/l тон  j/k яскравість  H/L насиченість  enter лишити  esc скасувати |  | |
| `colors.footer.rows` | j/k move  enter edit  r reset  t light/dark  w write  esc leave  x exit |  j/k рухати  enter змінити  r скинути  t світлий/темний  w записати  esc назад  x вийти |  | |
| `colors.footer.theme` | j/k move  enter themes  h/l next theme  r reset  t light/dark  w write  esc leave  x exit |  j/k рухати  enter теми  h/l наступна тема  r скинути  t світлий/темний  w записати  esc назад  x вийти |  | |
| `colors.msg.mono` | mono has no colors: pick another theme first | у mono немає кольорів: спершу виберіть іншу тему |  | |
| `colors.msg.notcolor` | not a color: use #rrggbb or a number from 0 to 255 | це не колір: вкажіть #rrggbb або число від 0 до 255 |  | |
| `colors.msg.readonly` | read-only: nothing is written | лише читання: нічого не записано |  | |
| `colors.msg.cannot_read` | cannot read {path}: {err} | не вдається прочитати {path}: {err} |  | |
| `colors.msg.changed_looking` | the file changed while you looked: check the lines again | файл змінився, поки ви дивилися: перевірте рядки ще раз |  | |
| `colors.msg.no_backup` | nothing written, no backup could be made: {err} | нічого не записано, не вдалося зробити резервну копію: {err} |  | |
| `colors.msg.changed_now` | the file changed just now: nothing was written, try again | файл щойно змінився: нічого не записано, спробуйте знову |  | |
| `colors.msg.not_written` | nothing written: {err} | нічого не записано: {err} |  | |
| `colors.msg.written_unread` | written, but the file could not be read back to check it ({saved}) | записано, але файл не вдалося прочитати для перевірки ({saved}) |  | |
| `colors.msg.written_bad` | written, but the file is not as it should be: check it ({saved}) | записано, але файл не такий, як має бути: перевірте його ({saved}) |  | |
| `colors.msg.written` | written ({saved}); sitrep dash shows it at its next refresh | записано ({saved}); sitrep dash покаже це під час наступного оновлення |  | |
| `colors.msg.not_offered` | colors: not on offer here; run sitrep colors | кольори: тут недоступні; запустіть sitrep colors |  | |
| `colors.saved.empty` | no backup, the file was empty | без резервної копії, файл був порожній |  | |
| `colors.saved.backup` | backup {name} | резервна копія {name} |  | |
| `colors.q.title` | Write to {path}: |  Записати в {path}: |  | |
| `colors.q.was` | was |    було   |  | |
| `colors.q.now` | now |    стало   |  | |
| `colors.q.slash1` | In a/b: a is for a light terminal, b for a dark one. |  У a/b: a — для світлого термінала, b — для темного. |  | |
| `colors.q.slash2` | A side you did not set is the theme's own color. |  Незадана половина бере колір теми. |  | |
| `colors.q.dropped` | {n} later line(s) of the same setting are removed: the first one counts |  Видаляються пізніші рядки того самого налаштування ({n}): діє перший |  | |
| `colors.q.empty` | Everything else stays as it is. The file is empty, so there is nothing to back up. |  Усе інше лишається як є. Файл порожній, тож копіювати нічого. |  | |
| `colors.q.backup` | Everything else stays as it is. A backup is made first. |  Усе інше лишається як є. Спершу робиться резервна копія. |  | |
| `colors.q.taller` | … make the window taller to see all of it |  … зробіть вікно вищим, щоб побачити все |  | |
| `colors.msg.nothing` | nothing to write: the file already holds this | нічого записувати: файл уже містить це |  | |

### The inbox and the queue screens, and their questions

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `ask.name` | y/n  name {who} {item}, taking it from {from}, which has ended? | y/n  назвати сесію {who} {item}, забравши імʼя в завершеної {from}? |  | |
| `ask.take` | y/n  move inbox item {n} to {to}?  {item} | y/n  перемістити елемент вхідних {n} у {to}?  {item} |  | |
| `ask.remove` | remove item {n}? | видалити елемент {n}? |  | |
| `ask.move` | move item {n} to {to}? | перемістити елемент {n} у {to}? |  | |
| `ask.resume` | y/n  resume {name} in a new tab? | y/n  відновити {name} у новій вкладці? | New with resume (1.7.1); not reviewed yet. | |
| `prompt.branch` | branch of {name} in a new tab beside it (or the command copied); topic, enter starts, esc cancels: {text} | гілка {name} у новій вкладці поруч (або команду скопійовано); тема, Enter запускає, Esc скасовує: {text} | New in 1.6.3; not reviewed yet. | |
| `prompt.branch.short` | branch of {name}, topic: {text} | гілка {name}, тема: {text} | New in 1.6.3; not reviewed yet. | |
| `queue.inbox` | Inbox | Вхідні |  | |
| `queue.title` | Queue {label} {dir} | Черга {label} {dir} |  | |
| `queue.gone` | Queue (the session is gone) | Черга (сесія зникла) |  | |
| `queue.send` | Send item {n} to | Надіслати елемент {n} у |  | |
| `queue.first` | the first {a} of {b} | перші {a} з {b} |  | |
| `qhint.back` | esc back | esc назад |  | |
| `lhint.save` | enter save | Enter зберегти | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.full` | full: {n} characters at most | межа: {n} | First on the line's footer when typed or pasted text did not all fit. New in 1.6.7; not reviewed yet. | |
| `lhint.cancel` | esc cancel | Esc скасувати | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.move` | ←→↑↓ move | ←→↑↓ переміщення | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.delete` | ctrl+w ctrl+u ctrl+k delete | ctrl+w ctrl+u ctrl+k видалити | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `qhint.move` | j/k move | j/k рухати |  | |
| `qhint.readonly` | (read-only) | (лише читання) |  | |
| `qhint.take` | t take into {target} | t взяти в {target} |  | |
| `qhint.add` | o add | o додати |  | |
| `qhint.edit` | enter edit | enter змінити |  | |
| `qhint.remove` | dd remove | dd видалити |  | |
| `qhint.send` | m send | m надіслати |  | |
| `qhint.reorder` | K J T move | K J T перемістити |  | |
| `qhint.session` | q session queue | q черга сесії |  | |
| `qhint.notarget` | (no session to take into) | (немає сесії, куди взяти) |  | |
| `qhint.pin` | P pin | P закріпити |  | |
| `qhint.unpin` | U unpin | U відкріпити |  | |
| `qhint.inbox` | i inbox | i вхідні |  | |
| `qhint.sendhere` | enter send here | enter надіслати сюди |  | |
| `qhint.choose` | j/k choose | j/k вибрати |  | |
| `qhint.cancel` | esc cancel | esc скасувати |  | |
| `prompt.name` | name for {label}, enter sets, empty clears, esc cancels: {text} | імʼя для {label}, enter задає, порожнє прибирає, esc скасовує: {text} |  | |
| `prompt.name.short` | name for {label}: {text} | імʼя для {label}: {text} |  | |
| `more` | +{n} more | ще +{n} |  | |
| `above` | +{n} above | вище +{n} |  | |
| `inbox.title` | Inbox: {count} | Вхідні: {count} |  | |
| `inbox.key` | (i) |  (i) |  | |
| `count.empty` | empty | порожньо |  | |
| `count.items` | one: {n} item / other: {n} items | one: {n} елемент / few: {n} елементи / many: {n} елементів / other: {n} елемента |  | |
| `count.sessions` | one: {n} session / other: {n} sessions | one: {n} сесія / few: {n} сесії / many: {n} сесій / other: {n} сесії |  | |

### Messages: what could not be done, and why

A refusal reads "the action: the reason", for example `видалити: черга порожня`. The actions (`verb.`) are the first word, and the reasons (`why.`) the second part.

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `verb.take` | take | взяти |  | |
| `verb.remove` | remove | видалити |  | |
| `verb.alias` | alias | назвати |  | |
| `verb.move` | move | перемістити |  | |
| `verb.pin` | pin | закріпити |  | |
| `verb.unpin` | unpin | відкріпити |  | |
| `verb.add` | add | додати |  | |
| `verb.edit` | edit | змінити |  | |
| `verb.queue` | queue | поставити в чергу |  | |
| `verb.copy` | copy | скопіювати |  | |
| `verb.branch` | branch | відгалузити | New with Branches (1.6.0); not reviewed yet. | |
| `verb.resume` | resume | відновити | New with resume (1.7.1); not reviewed yet. | |
| `verb.snooze` | snooze | відкласти |  | |
| `verb.prune` | prune | прибрати |  | |
| `msg.refuse` | {verb}: {why} | {verb}: {why} |  | |
| `why.busy` | busy | зайнято |  | |
| `why.refreshing` | refreshing | триває оновлення |  | |
| `why.readonly` | the dashboard is read-only | дашборд лише для читання |  | |
| `why.gone` | the session is gone | сесія зникла |  | |
| `why.ended` | {name} has ended | сесія {name} завершена |  | |
| `why.running` | {name} is running; enter jumps to it | сесія {name} працює; enter переходить до неї | New with resume (1.7.1); not reviewed yet. | |
| `why.branch_no_tab` | no tab of {name} was found | вкладку {name} не знайдено | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_path` | the path of sitrep cannot be quoted for every shell | шлях до sitrep не можна взяти в лапки для будь-якої оболонки | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_nowhere` | no terminal here can open a tab | тут немає термінала, який може відкрити вкладку | New with Branches (1.6.2); not reviewed yet. | |
| `why.branch_no_pane` | {app} opened a window but gave no pane to type into | {app} відкрив вікно, але не назвав панель для введення | New with Branches (1.6.2); not reviewed yet. | |
| `why.resume_no_tab` | no tab of this dashboard was found | вкладку цієї панелі не знайдено | New with resume (1.7.1); not reviewed yet. | |
| `why.unusual_id` | this session's id looks unusual, so it is left alone | id цієї сесії має незвичний вигляд, тому її не чіпаємо |  | |
| `why.queue_changed` | the queue changed | черга змінилася |  | |
| `why.sessions_changed` | the sessions changed | сесії змінилися |  | |
| `why.no_session_selected` | no session is selected | сесію не вибрано |  | |
| `why.no_session_to_take` | there is no session to take it into | немає сесії, у яку можна взяти |  | |
| `why.inbox_empty` | the inbox is empty | вхідні порожні |  | |
| `why.queue_empty` | the queue is empty | черга порожня |  | |
| `why.not_editable_here` | the item holds a character this line cannot show; change it with sitrep edit | в елементі є символ, який цей рядок не може показати; змініть його через sitrep edit | New in 1.6.3; not reviewed yet. | |
| `why.no_inbox_item` | no inbox item {n} | у вхідних немає елемента {n} |  | |
| `why.no_other_queue` | there is no other queue to send it to | немає іншої черги, куди надіслати |  | |
| `why.first` | already first | вже перший |  | |
| `why.last` | already last | вже останній |  | |
| `why.past_shown` | the next place is past the items shown | наступне місце поза показаними елементами |  | |
| `why.nothing_to` | nothing to {verb} | нічого {verb} |  | |
| `why.unchanged` | unchanged | без змін |  | |
| `why.alias_grammar` | a name is lowercase letters, digits and hyphens, starting with a letter (32 at most) | імʼя: малі латинські літери, цифри й дефіси, перша — літера (до 32) |  | |
| `why.nothing_to_set` | nothing to set | нічого задавати |  | |
| `why.alias_running` | {text} is the name of {label}, which is running | {text} — імʼя сесії {label}, яка ще працює |  | |
| `why.registry` | Claude Code's live-session registry cannot be read | не вдається прочитати реєстр активних сесій Claude Code |  | |
| `why.unusual_copy` | this session's id looks unusual, so it is not copied | id цієї сесії має незвичний вигляд, тому його не скопійовано |  | |
| `why.no_snooze` | {name} does not need you, so there is nothing to snooze | сесія {name} не чекає на вас, тож відкладати нічого |  | |

### Messages: what was done, and what a key does

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `say.t_inbox` | t takes an item out of the inbox: i opens it | t бере елемент із вхідних: i відкриває їх |  | |
| `say.no_pin_inbox` | the inbox has no pinned items: {key} works in a session's queue | у вхідних немає закріплених елементів: {key} працює в черзі сесії |  | |
| `say.removed` | removed: {item} | видалено: {item} |  | |
| `say.nothing_to_prune` | nothing to prune | прибирати нічого |  | |
| `say.what_id` | session id | id сесії |  | |
| `say.what_command` | command | команда |  | |
| `say.copied` | copied the {what}: {text} | скопійовано ({what}): {text} |  | |
| `say.branch_copied` | copied the command, as {why}: {text} | команду скопійовано, бо {why}: {text} | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_opened` | opened a branch of {name} in a new tab | гілку {name} відкрито в новій вкладці | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_maybe` | {app} took too long to answer, so a tab for the branch of {name} may have opened; look before you try again | {app} відповідав надто довго, тож вкладка для гілки {name} могла відкритися; перевірте, перш ніж пробувати знову | New with Branches (1.6.0); not reviewed yet. | |
| `say.resume_opened` | resumed {name} in a new tab | сесію {name} відновлено в новій вкладці | New with resume (1.7.1); not reviewed yet. | |
| `say.resume_maybe` | {app} took too long to answer, so a tab resuming {name} may have opened; look before you try again | {app} відповідав надто довго, тож вкладка, що відновлює {name}, могла відкритися; перевірте, перш ніж пробувати знову | New with resume (1.7.1); not reviewed yet. | |
| `say.crashed` | one: {n} session stopped without ending; sitrep resume --crashed reopens it / other: {n} sessions stopped without ending; sitrep resume --crashed reopens them | one: {n} сесія зупинилася, не завершившись; sitrep resume --crashed відкриє її знову / few: {n} сесії зупинилися, не завершившись; sitrep resume --crashed відкриє їх знову / many: {n} сесій зупинилися, не завершившись; sitrep resume --crashed відкриє їх знову / other: {n} сесії зупинилися, не завершившись; sitrep resume --crashed відкриє їх знову | New with resume (1.7.2); not reviewed yet. | |
| `say.unbound` | {key} is not bound, ? for help | клавішу {key} не призначено, ? — довідка |  | |
| `say.ended_with` | {who} ended with {items}: p moves them to the inbox | сесія {who} завершилася, у ній {items}: p переносить їх у вхідні |  | |
| `filter.nomatch` | no session matches the filter | жодна сесія не відповідає фільтру |  | |
| `filter.ended_hidden` | ({n} ended hidden, press .) |  (сховано завершених: {n}, натисніть .) |  | |

### The detail view (`v` or space on a session)

The labels down the left (`detail.label.`), what is said after the state (`detail.state.`), the context window line (`detail.ctx.`, where {used} and {window} are token counts such as 80k and 200k, and {age} is a short age such as 2m), and the keys at the bottom (`dhint.`).

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `detail.label.session` | Session | Сесія |  | |
| `detail.label.message_as` | Agent | Агент | The name Claude Code gives the session among its peers, which SendMessage takes. New in 1.6.3; not reviewed yet. | |
| `detail.label.branch` | Branch of | Гілка від | New with Branches (1.6.0); not reviewed yet. | |
| `detail.label.directory` | Directory | Тека |  | |
| `detail.label.state` | State | Стан |  | |
| `detail.label.process` | Process | Процес |  | |
| `detail.label.quiet` | Quiet | Тиша |  | |
| `detail.label.context` | Context | Контекст |  | |
| `detail.label.pinned` | Pinned | Закріплено |  | |
| `detail.label.objective` | Objective | Мета |  | |
| `detail.label.progress` | Progress | Поступ |  | |
| `detail.label.now` | Now | Зараз |  | |
| `detail.label.queue` | Queue | Черга |  | |
| `detail.state.dialog` | (waiting at a permission dialog) | (чекає в діалозі дозволу) |  | |
| `detail.state.you` | (waiting for you) | (чекає на вас) |  | |
| `detail.state.snoozed` | (snoozed until it changes) | (відкладено, доки не зміниться) |  | |
| `detail.proc.unknown` | not known here | тут невідомий |  | |
| `detail.proc.pid` | pid {n} | pid {n} |  | |
| `detail.pinned` | yes: the Objective is kept as set | так: Мета лишається такою, як задано |  | |
| `detail.queue.some` | {n} items, the first {m} shown | елементів: {n}, показано перші {m} |  | |
| `detail.ctx.text` | {used} / {window} tokens  ({pct}% used, {left}% left) | {used} / {window} токенів  (використано {pct}%, лишилося {left}%) |  | |
| `detail.ctx.now` | seen now |   станом на зараз |  | |
| `detail.ctx.ago` | seen {age} ago |   станом на {age} тому |  | |
| `detail.ctx.none` | not reported yet (the status line records it) | ще не повідомлялося (це записує рядок стану) |  | |
| `dhint.back` | esc back | esc назад |  | |
| `dhint.session` | h/l session | h/l сесія |  | |
| `dhint.jump` | enter jump | enter перейти |  | |
| `dhint.snooze` | z snooze | z відкласти |  | |
| `dhint.queue` | q queue | q черга |  | |
| `dhint.scroll` | j/k scroll | j/k гортати |  | |
| `dhint.ends` | gg/G ends | gg/G початок/кінець |  | |
| `dhint.copy` | y copy id | y копіювати id |  | |
| `dhint.branch` | b branch | b гілка | New with Branches (1.6.0); not reviewed yet. | |
| `dhint.resume` | R resume | R відновити | New with resume (1.7.1); not reviewed yet. | |
| `dhint.lines` | lines {a}-{b} of {c} | рядки {a}-{b} з {c} |  | |

### Sizes (the S key)

How much each session shows on the Cards (full, medium, short, compact) and the size of a tile on the Wall (standard, roomy, compact). A note `size: …` appears above the list when a size was chosen.

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `size.label` | size: {name} | розмір: {name} |  | |
| `size.full` | full | повний |  | |
| `size.medium` | medium | середній |  | |
| `size.short` | short | стислий |  | |
| `size.compact` | compact | компактний |  | |
| `size.standard` | standard | звичайний |  | |
| `size.roomy` | roomy | просторий |  | |
| `say.table_no_size` | the Table has no size | у Таблиці немає розміру |  | |
| `help.k.size` | size: how much each session shows on the Cards (full, medium, short, compact), or the Wall's tile size | розмір: скільки показує кожна сесія на Картках (повний, середній, стислий, компактний) або розмір плиток |  | |

### The answers of the commands

The line that appears at the bottom of the dashboard after you snooze, add, move, rename and so on. {label} is the name or short id of a session, {n} a number, {text} and {item} text of the user's own.

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `cmd.queued` | queued on {label} (now {n}) | додано в чергу {label} (тепер {n}) |  | |
| `cmd.item` | item {n} on {label}: {text} | елемент {n} у {label}: {text} |  | |
| `cmd.moved` | moved to {label}: {item} | переміщено в {label}: {item} |  | |
| `cmd.pinned` | objective set on {label} | мету для {label} задано |  | |
| `cmd.unpinned` | objective on {label} will be summarized again | мету {label} знову визначатиме підсумок |  | |
| `cmd.alias.set` | {label} is now called {name} | {label} тепер називається {name} |  | |
| `cmd.alias.same` | {label} is already called {name} | {label} вже називається {name} |  | |
| `cmd.alias.taken` | {label} is now called {name}, taken from {from}, which has ended | {label} тепер називається {name}, імʼя взято в завершеної {from} |  | |
| `cmd.alias.off` | {label} is no longer called {old} | {label} більше не називається {old} |  | |
| `cmd.alias.none` | {label} has no alias | у {label} немає псевдоніма |  | |
| `cmd.snoozed` | snoozed {label} until it changes | сесію {label} відкладено, доки вона не зміниться |  | |
| `cmd.unsnoozed` | {label} is no longer snoozed | сесія {label} більше не відкладена |  | |
| `cmd.prune.would_mark` | would mark {who} ended | було б позначено {who} як завершену |  | |
| `cmd.prune.marked` | marked {who} ended | {who} позначено як завершену |  | |
| `cmd.prune.would_ask` | would ask: move {n} item(s) from {who} to the inbox | було б запитано: перенести елементи з {who} у вхідні (елементів: {n}) |  | |
| `cmd.prune.kept` | kept {n} item(s) on {who} | елементи лишено в {who} (елементів: {n}) |  | |
| `cmd.prune.would_total` | would mark {marked} ended, would ask about {asked} item(s) | було б позначено завершеними: {marked}, було б запитано про елементи: {asked} |  | |
| `cmd.prune.total` | {marked} marked ended, {moved} item(s) moved to the inbox | позначено як завершені: {marked}, перенесено у вхідні елементів: {moved} |  | |

### The status line under the prompt (what Claude Code shows below your input)

The lines of Objective, Progress and Now use the labels `label.objective`, `label.progress` and `label.now` from the card section above. Where the line has {name} it is the short id of the session, {count} is the number of queue items, {next} the first item, and {inbox} the inbox count.

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `status.objective_unset` | Objective: (set on your first prompt) | Мета: (задається під час вашого першого запиту) |  | |
| `status.queue` | Queue [id {name}]: {count} | Черга [id {name}]: {count} |  | |
| `status.queue.next` | Queue [id {name}]: {count}, next: {next} | Черга [id {name}]: {count}, далі: {next} |  | |
| `status.queue.inbox` | Queue [id {name}]: {count}  Inbox: {inbox} | Черга [id {name}]: {count}  Вхідні: {inbox} |  | |
| `status.queue.next.inbox` | Queue [id {name}]: {count}, next: {next}  Inbox: {inbox} | Черга [id {name}]: {count}, далі: {next}  Вхідні: {inbox} |  | |
| `status.update` | Update: sitrep {latest} is out (you have {current}); see the README, Updating | Оновлення: вийшов sitrep {latest} (у вас {current}); див. README, Updating |  | |
| `status.backup` | one: Backup: the last one was {n} day ago (sitrep backup) / other: Backup: the last one was {n} days ago (sitrep backup) | one: Резервна копія: остання була {n} день тому (sitrep backup) / few: Резервна копія: остання була {n} дні тому (sitrep backup) / many: Резервна копія: остання була {n} днів тому (sitrep backup) / other: Резервна копія: остання була {n} дня тому (sitrep backup) |  | |

### The filter

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `filter.count` | ({a} of {b}) | ({a} з {b}) |  | |
| `filter.typing` | filter, enter keeps, esc cancels, ctrl+u clears: {text}  {count} | фільтр, enter лишає, esc скасовує, ctrl+u очищає: {text}  {count} |  | |
| `filter.typing.short` | filter, esc cancels: {text}  {count} | фільтр, esc скасовує: {text}  {count} |  | |
| `filter.typing.min` | /{text}  {count} | /{text}  {count} |  | |
| `filter.kept` | /{text}  {count}  esc clears the filter | /{text}  {count}  esc скидає фільтр |  | |
| `filter.kept.short` | /{text}  {count} | /{text}  {count} |  | |

### Prune screen

The screen that asks before sessions that are gone are marked ended and their queue items moved.

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `prune.title` | Prune the sessions that are gone | Прибрати зниклі сесії |  | |
| `prune.looking` | looking… | пошук… |  | |
| `prune.working` | working… | працюю… |  | |
| `prune.y` | y   mark them ended, and move their queue items to the inbox |   y   позначити їх завершеними й перенести елементи їхніх черг у вхідні |  | |
| `prune.n` | n   mark them ended, and leave the items where they are |   n   позначити їх завершеними й лишити елементи на місці |  | |
| `prune.esc` | esc cancel |   esc скасувати |  | |
| `prune.hint` | y yes  n keep items  esc cancel |  y так  n лишити елементи  esc скасувати  |  | |
| `prune.hint.busy` | prune |  прибирання  |  | |

### Jump

What the dashboard says when it jumps to the terminal of a session, and why it cannot.

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `jump.done` | jumped to {label} | перехід до {label} |  | |
| `jump.not_installed` | {name} is not installed | {name} не встановлено |  | |
| `jump.cmd_msg` | {name}: {msg} | {name}: {msg} |  | |
| `jump.cmd_failed` | {name} failed | {name}: помилка |  | |
| `jump.nowhere` | not in tmux, cmux, iTerm2 or Terminal: run the dashboard inside one to jump | дашборд запущено не в tmux, cmux, iTerm2 чи Terminal: запустіть його в одному з них, щоб переходити |  | |
| `jump.no_process` | sitrep does not know this session's process | sitrep не знає процесу цієї сесії |  | |
| `jump.several` | several terminals are attached to this session | до цієї сесії підключено кілька терміналів |  | |
| `jump.nopane` | not in a pane here | сесія не в жодній панелі tmux |  | |
| `jump.nopane.attach` | not in a pane here; if it runs in the background, open it with: claude attach {id} | сесія не в жодній панелі tmux; якщо вона працює у фоні, відкрийте її так: claude attach {id} |  | |
| `jump.nopane.cmux` | not in a pane here; cmux said: {err} | сесія не в жодній панелі тут; cmux відповів: {err} |  | |
| `jump.nopane.attach.cmux` | not in a pane here; if it runs in the background, open it with: claude attach {id}; cmux said: {err} | сесія не в жодній панелі тут; якщо вона працює у фоні, відкрийте її так: claude attach {id}; cmux відповів: {err} |  | |
| `jump.macos` | macOS did not let this terminal control {app}: allow it in System Settings > Privacy & Security > Automation | macOS не дозволив цьому терміналу керувати {app}: дозвольте це в Системних параметрах > Приватність і безпека > Автоматизація |  | |
| `jump.ask_failed` | could not ask {app}: {err} | не вдалося звернутися до {app}: {err} |  | |
| `setting.queue_items` | how many queue items a listing shows | скільки елементів черги показує список |  | |
| `setting.status_lines` | which lines of the status line's block show | які рядки показує блок рядка стану |  | |
| `setting.highlight_seconds` | how long a session counts as recently active, in seconds (0 turns the highlight off) | скільки секунд сесія вважається нещодавно активною (0 вимикає підсвічування) |  | |
| `setting.highlight_sgr` | the highlight, as terminal SGR codes | підсвічування у вигляді SGR-кодів термінала |  | |
| `setting.attn_fade` | how long a session that needs you keeps the needs-you color, in seconds (0 never fades) | скільки секунд сесія, що чекає на вас, зберігає свій колір (0 — ніколи не тьмяніє) |  | |
| `setting.debounce` | the seconds between two summaries of a session (0 turns the wait off) | секунди між двома підсумками однієї сесії (0 вимикає очікування) |  | |
| `setting.check_updates` | look once a day for a newer release | раз на день перевіряти, чи немає новішої версії |  | |
| `setting.theme` | the dashboard's color theme | колірна тема дашборда |  | |
| `setting.colors` | single colors of the theme | окремі кольори теми |  | |
| `setting.tui_interval` | how often the dashboard refreshes | як часто дашборд оновлюється |  | |
| `setting.tui_readonly` | the dashboard and the color tool have no key that changes state | у дашборда й інструмента кольорів немає клавіш, що щось змінюють |  | |
| `setting.tui_bell` | the dashboard rings the bell when a session starts needing you | дашборд подає звуковий сигнал, коли сесія починає чекати на вас |  | |
| `setting.tui_hints` | the dashboard's bottom row names the keys when it is idle | нижній рядок дашборда називає клавіші, коли він вільний |  | |
| `setting.tui_mouse` | a click in the dashboard selects a row, and the wheel scrolls | клацання в дашборді вибирає рядок, коліщатко прокручує | Changed in 1.6.4 (the wheel); not reviewed yet. | |
| `setting.tui_splash` | a radar sweeps while the dashboard starts; any key skips it | поки дашборд запускається, обертається радар; будь-яка клавіша його пропускає | New in 1.6.6; not reviewed yet. | |
| `setting.tui_wheel` | with the mouse on, the most steps a second the wheel makes in the dashboard | коли миша ввімкнена, найбільше кроків за секунду, які робить коліщатко в дашборді | New in 1.6.5; not reviewed yet. | |
| `setting.log` | keep a history log of every change (it holds the text of items) | вести журнал кожної зміни (у ньому текст елементів) |  | |
| `setting.log_max` | the most megabytes the history log holds | найбільший розмір журналу в мегабайтах |  | |
| `setting.log_days` | the most days an entry of the history log is kept | скільки днів зберігається запис журналу, не більше |  | |
| `setting.queue_nudge` | the hooks tell Claude how many items are queued, so that it asks you before it starts the next | хуки повідомляють Claude, скільки елементів у черзі, щоб він запитав вас, перш ніж почати наступний |  | |
| `setting.backup_warn` | say so when the last backup is more than this many days old (0 never says so) | повідомляти, якщо остання резервна копія старша за стільки днів (0 — ніколи) |  | |
| `setting.lang` | the language of the dashboard's own words | мова інтерфейсу дашборда |  | |
| `setting.summary_lang` | the language of the three lines of a summary | мова трьох рядків підсумку |  | |

### Errors of a refresh and the help bar

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `msg.error` | error: {err} | помилка: {err} |  | |
| `msg.error.old` | error: {err} (showing data from {secs}s ago) | помилка: {err} (дані {secs}s тому) |  | |
| `verb.jump` | jump | перейти |  | |
| `help.bar` | keys   any key closes this list |  клавіші   будь-яка клавіша закриває цей список |  | |
| `help.bar.scroll` | keys   j/k scroll ({a}-{b} of {c})   any other key closes |  клавіші   j/k гортати ({a}-{b} з {c})   будь-яка інша клавіша закриває |  | |

### Words that are not in the lists above

| Key | English | Українська (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `more.items` | +{n} more | ще +{n} | | |
| `wall.queue.none` | no queue | немає черги | | |
| `wall.queue.count` | {n} queued | у черзі: {n} | | |
| `wall.queue.first` | {n} queued: {item} | у черзі {n}: {item} | | |
| `colors.none` | (none) | (немає) | | |
| `jump.background` | no terminal shows this background session; open it with: claude attach {id} | жоден термінал не показує цю фонову сесію; відкрийте її так: claude attach {id} | | |
