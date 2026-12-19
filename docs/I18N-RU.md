# Russian wording to review (ru, draft)

These are the words that the dashboard shows when `SITREP_LANG=ru` is set (or the locale is Russian). They are a first draft made by machine, and they need a native reader. For each line, please say if it is right, or write what you would say. The English is on the left, the draft Russian next to it, and where the text appears after that.

You do not need to read any code. Send the corrections as a list (the key, and the new Russian), or write them in the last column, and open an issue on GitHub.

## What to look at first

1. **Вы, not ты,** written in lower case as interfaces do, and the infinitive for actions in the key hints (`x выйти`, `s сортировать`, `n назвать`).

2. **Plurals have three forms.** A count of items or sessions is written for `one` (1, 21, 101), `few` (2-4, 22-24) and `many` (0, 5-20, 25-30): `1 элемент`, `2 элемента`, `5 элементов`. Where English writes `{n} item(s)`, or a number before a noun that would have to agree with it, the draft puts the number after a colon (`в очереди: {n}`, `элементов: {n}`, `● ждут вас: 2`). Say if a sentence reads stiffly.

3. **A session is feminine** (`сессия`): `завершена`, `заблокирована`, `запущена`, and `сессия {name} завершилась` where a verb needs a subject. A `{label}`, `{who}` or `{name}` is an id or a name such as `api` or `c5d0`, so it is never declined.

4. **"молчит?" for idle?** The session is working but has been quiet for ten minutes, so it may have been interrupted. The question mark says "maybe". It is a verb, like the other states (`работает`, `ждёт`).

5. **"Входящие" for the inbox**, **"Плитки" for the Wall tab** (a screen of tiles), **"взять"** in the short hint and **"перенести"** in the longer lines for take (keys 1 to 9 put an inbox item at the end of the selected session's queue), and **"отложить" / "отложена"** for snooze.

6. **The labels of a card** are `Цель:`, `Прогресс:`, `Сейчас:`, `Очередь:`, and on narrow screens `Прогр.:`, `Очер.:` and the one-letter `Ц:`, `П:`, `С:`, `О:`.

7. **Ages stay short and English** (`3m`, `2h`, `5d`): the code writes them, not the catalog.

8. **The keys are Latin letters.** With the Russian keyboard layout on, a key such as `x` types `ч`, which the dashboard does not know yet. This is not a matter of wording, but say if it gets in your way.

9. **"дашборд" for the dashboard**, and **"панель"** only for a tmux pane, so that a message such as `сессия не открыта ни в одной панели здесь` cannot be read as being about the dashboard.

## The words

The key is only for finding the line in the code. A placeholder such as {n} is a number, and {age} is a short age such as 12s, 3m or 2h; they must stay in the line.

### Tabs

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `tab.cards` | Cards | Карточки | The three tabs at the top left. | |
| `tab.table` | Table | Таблица | The three tabs at the top left. | |
| `tab.wall` | Wall | Плитки | The three tabs at the top left. | |

### State words

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `state.working` | working | работает | The state of a session, in the STATE column and on the cards. The age follows it, as in "ждёт 3m". | |
| `state.waiting` | waiting | ждёт | The state of a session, in the STATE column and on the cards. The age follows it, as in "ждёт 3m". | |
| `state.idle` | idle? | молчит? | The state of a session, in the STATE column and on the cards. The age follows it, as in "ждёт 3m". | |
| `state.ended` | ended | завершена | The state of a session, in the STATE column and on the cards. The age follows it, as in "ждёт 3m". | |
| `state.running` | running | запущена | The state of a session, in the STATE column and on the cards. The age follows it, as in "ждёт 3m". | |
| `state.blocked` | blocked | заблокирована | The state of a session, in the STATE column and on the cards. The age follows it, as in "ждёт 3m". | |

### The top row

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `cluster.need` | ● {n} need you | ● ждут вас: {n} | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | активных: {n} | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | завершённых: {n} | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | входящие: {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | забыто: {n} (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | бэкап: {n} дн. назад | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! данные устарели: {age} | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | ожидание sitrep… | Top row, at start: nothing has been read yet. | |
| `splash.loading` | reading your sessions… | читаем ваши сессии… | Under the radar while the dashboard starts. New in 1.6.6; not reviewed yet. | |
| `cluster.demo` | DEMO: made-up sessions | ДЕМО: вымышленные сессии | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | ДЕМО | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | x exit | x выйти | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter перейти | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s сортировать | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | S size | S размер | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.move` | hjkl move | hjkl двигать | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.name` | n name | n назвать | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.filter` | / filter | / фильтр | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.take` | 1-9 take | 1-9 взять | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.show_ended` | . show ended | . показать завершённые | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.hide_ended` | . hide ended | . скрыть завершённые | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.tab` | tab switch | tab вкладка | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.help` | ? help | ? справка | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |

### The Table tab headings and the sort note

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `col.id` | ID | ID | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.directory` | DIRECTORY | КАТАЛОГ | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.state` | STATE | СОСТОЯНИЕ | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.queue` | QUEUE | ОЧЕРЕДЬ | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.ctx` | CTX | CTX | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.now` | NOW | СЕЙЧАС | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `sort.label` | sort: {name} | сортировка: {name} | The Table and the Cards say how they are sorted. | |

### The sort names

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `sort.activity` | activity | активность | The ways to sort. | |
| `sort.state` | state | состояние | The ways to sort. | |
| `sort.directory` | directory | каталог | The ways to sort. | |
| `sort.queue` | queue | очередь | The ways to sort. | |
| `sort.name` | name | имя | The ways to sort. | |

### The words on a card

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `label.objective` | Objective: | Цель: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress` | Progress: | Прогресс: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now` | Now: | Сейчас: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue` | Queue: | Очередь: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.m` | Obj: | Цель: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.m` | Prog: | Прогр.: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.m` | Now: | Сейчас: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.m` | Queue: | Очер.: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.s` | O: | Ц: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.s` | P: | П: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.s` | N: | С: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.s` | Q: | О: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |

### The ? help screen

The `?` key lists the marks, the keys and the tabs. The keys themselves (`gg`, `ctrl+d`, `:q`) stay as they are typed, and only what each one does is translated. A line that ends in `.more` is the second line of the one before it.

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `help.title.marks` | Marks and colors (default theme) |  Метки и цвета (тема по умолчанию) | A heading of the help screen. | |
| `help.title.keys` | Keys |  Клавиши | A heading of the help screen. | |
| `help.title.tabs` | Tabs |  Вкладки | A heading of the help screen. | |
| `help.readonly` | This dashboard is read-only. | Этот дашборд только для чтения. | Last line, when the dashboard is read-only. | |
| `help.m.attn.key` | ┃ ● pink-red | ┃ ● розово-красный | The marks and colors, with the color name in the first column. | |
| `help.m.attn` | Claude has stopped and the next move is yours, until you reply | Claude остановился и ждёт вашего ответа | The marks and colors, with the color name in the first column. | |
| `help.m.attn.more` | the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays | полоса бледнеет через 10 минут (SITREP_ATTN_FADE); ● остаётся | The marks and colors, with the color name in the first column. | |
| `help.m.attn.key.role` | ┃ ● needs you | ┃ ● ждут вас | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.recent.key.role` | ┃ recent | ┃ недавние | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.other.key.role` | ┃ other | ┃ прочие | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.snoozed` | snoozed: waiting, but you said it can wait | отложена: ждёт, но вы сказали, что это подождёт | The marks and colors, with the color name in the first column. | |
| `help.m.selected` | the selected session: an arrow and a rail down its card | выбранная сессия: стрелка и линия вдоль её карточки | The marks and colors, with the color name in the first column. | |
| `help.m.recent.key` | ┃ gray | ┃ серый | The marks and colors, with the color name in the first column. | |
| `help.m.recent` | the session changed in the last minute (a · without color) | сессия изменилась за последнюю минуту (· без цвета) | The marks and colors, with the color name in the first column. | |
| `help.m.other.key` | ┃ dim gray | ┃ тёмно-серый | The marks and colors, with the color name in the first column. | |
| `help.m.other` | any other session: the bracket shows where its card is | любая другая сессия: скобка показывает, где её карточка | The marks and colors, with the color name in the first column. | |
| `help.m.idle` | working, but quiet for 10 minutes: it may have been interrupted | работает, но молчит 10 минут: возможно, прервана | The marks and colors, with the color name in the first column. | |
| `help.m.branch` | a Branch: ⑂ names the session it was forked from, and └ sits under it | ветка: ⑂ называет сессию, от которой она ответвилась, а └ стоит под ней | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.move` | move the selection (the ▶ arrow and bar) | двигать выбор (стрелка ▶ и полоса) | A key, and what it does. | |
| `help.k.arrows` | the same, as in vi and top | то же (как в vi и top) | A key, and what it does. | |
| `help.k.enter` | jump to its tmux pane or cmux surface | перейти к её панели tmux или поверхности cmux | A key, and what it does. | |
| `help.k.copy` | copy the id, or its sitrep resume command | скопировать id или её команду sitrep resume | A key, and what it does. | |
| `help.k.branch` | start a Branch of the session in a new tab beside it in tmux, cmux or iTerm2, with a topic if you type one; elsewhere copy the command: sitrep branch | начать ветку сессии в новой вкладке рядом в tmux, cmux или iTerm2, с темой, если её ввести; иначе скопировать команду: sitrep branch | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.resume` | resume an ended session in a new tab | возобновить завершённую сессию в новой вкладке | New with resume (1.7.1); not reviewed yet. | |
| `help.k.view` | the selected session in full (esc closes; q, i: queues) | выбранная сессия целиком (esc закрывает; q, i: очереди) | A key, and what it does. | |
| `help.k.tabs` | switch tab (left and right too) | сменить вкладку (также влево и вправо) | A key, and what it does. | |
| `help.k.wall` | on the Wall: the tile left, right, above, below | на Плитках: плитка слева, справа, выше, ниже | A key, and what it does. | |
| `help.k.wall.more` | (left of the first and right of the last: the tab) | (слева от первой и справа от последней: вкладка) | A key, and what it does. | |
| `help.k.take` | take that inbox item into the selected session | перенести этот элемент входящих в выбранную сессию | A key, and what it does. | |
| `help.k.ended` | show or hide ended sessions | показать или скрыть завершённые сессии | A key, and what it does. | |
| `help.k.sort` | cycle the sort of the sessions (Cards and Wall together, the Table on its own) | сменить сортировку сессий (Карточки и Плитки вместе, Таблица отдельно) | A key, and what it does. | |
| `help.k.filter` | filter the sessions; enter keeps it, esc clears it | фильтровать сессии; enter оставляет фильтр, esc сбрасывает | A key, and what it does. | |
| `help.k.line` | in a line: move; ctrl+w ctrl+u ctrl+k delete | в строке: перемещение; ctrl+w ctrl+u ctrl+k удаление | A key, and what it does. | |
| `help.k.queues` | the inbox, or the session's queue; in a queue, the other one | входящие или очередь сессии; в очереди — другая | A key, and what it does. | |
| `help.k.edit` | add, edit, remove (asks), move up, down, top | добавить, изменить, удалить (спросит), выше, ниже, в начало | A key, and what it does. | |
| `help.k.send` | take an inbox item; pin, unpin; m sends it on | взять элемент входящих; закрепить, открепить; m передаёт дальше | A key, and what it does. | |
| `help.k.name` | name the selected session (an alias); empty clears it | назвать выбранную сессию (псевдоним); пустое имя убирает его | A key, and what it does. | |
| `help.k.snooze` | snooze it until it changes; z again ends it | отложить, пока она не изменится; z снова отменяет | A key, and what it does. | |
| `help.k.colors` | choose the colors: a preview, a picker, and a write to sitrep.conf | настроить цвета: предпросмотр, выбор и запись в sitrep.conf | A key, and what it does. | |
| `help.k.prune` | prune the sessions that are gone (asks first) | убрать исчезнувшие сессии (сначала спросит) | A key, and what it does. | |
| `help.k.refresh` | refresh now | обновить сейчас | A key, and what it does. | |
| `help.k.help` | this list, from any screen | этот список, с любого экрана | A key, and what it does. | |
| `help.k.quit` | exit the program (esc goes back; ctrl+c works too) | выйти из программы (esc — назад; ctrl+c тоже работает) | A key, and what it does. | |
| `help.t.cards` | every session as a block: Objective, Progress, Now and the queue | каждая сессия блоком: Цель, Прогресс, Сейчас и очередь | What each tab shows. | |
| `help.t.table` | one line per session (CTX: context left) | одна строка на сессию (CTX: остаток контекста) | What each tab shows. | |
| `help.t.wall` | the sessions as tiles of one size, many to a screen, those that need you first | сессии плитками одного размера, много на экране, ждущие вас — первыми | What each tab shows. | |

### The color tool (`sitrep colors`, and `C` in the dashboard)

The names of the colors in the list (`accent`, `dim`, `hot`, `attn`, `error`, `snoozed`) are the names that are written in the settings file, so they stay in English; the tool shows them as they are. Everything else around them is translated. Where a line has {path}, {err}, {name} or {saved}, that part is filled in by the program (a file name, a system message) and may be English.

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `colors.too_short` | make the window taller ({rows} rows) to choose colors; esc leaves | сделайте окно выше (нужно строк: {rows}), чтобы выбрать цвета; esc — назад |  | |
| `colors.kind.light` | light | светлый |  | |
| `colors.kind.dark` | dark | тёмный |  | |
| `colors.head` | Colors   theme: {theme}   preview: {tab}, {kind} terminal (tab, t switch) |  Цвета   тема: {theme}   предпросмотр: {tab}, {kind} терминал (tab, t переключают) |  | |
| `colors.sample_error` | error: a sample error (showing data from 12s ago) | ошибка: пример ошибки (данные устарели: 12s) |  | |
| `colors.gallery.head` | Themes   preview: {kind} terminal (t switches) |  Темы   предпросмотр: {kind} терминал (t переключает) |  | |
| `colors.gallery.footer` | j/k move  enter choose  t light/dark  esc back   ✓ is the theme now |  j/k двигать  enter выбрать  t светлый/тёмный  esc назад   ✓ — текущая тема |  | |
| `colors.gallery.accent` | accent |  акцент  |  | |
| `colors.gallery.recent` | recent |  недавние  |  | |
| `colors.gallery.needs` | ● needs you |  ● ждут вас  |  | |
| `colors.gallery.snoozed` | ○ snoozed | ○ отложена |  | |
| `colors.gallery.dim` | dim | тусклый |  | |
| `colors.gallery.error` | error |  ошибка  |  | |
| `colors.mono` | (mono has no colors) | (в mono нет цветов) |  | |
| `colors.footer.quit` | quit without writing?  y/n |  выйти без записи?  y/n |  | |
| `colors.footer.write` | y write these lines  n cancel |  y записать эти строки  n отмена |  | |
| `colors.footer.edit` | {name} ({kind} terminal): {text}▏{numbers}  h/l hue  j/k light  H/L chroma  enter keeps  esc cancels |  {name} ({kind} терминал): {text}▏{numbers}  h/l тон  j/k яркость  H/L насыщенность  enter оставить  esc отмена |  | |
| `colors.footer.rows` | j/k move  enter edit  r reset  t light/dark  w write  esc leave  x exit |  j/k двигать  enter изменить  r сбросить  t светлый/тёмный  w записать  esc назад  x выйти |  | |
| `colors.footer.theme` | j/k move  enter themes  h/l next theme  r reset  t light/dark  w write  esc leave  x exit |  j/k двигать  enter темы  h/l следующая тема  r сбросить  t светлый/тёмный  w записать  esc назад  x выйти |  | |
| `colors.msg.mono` | mono has no colors: pick another theme first | в mono нет цветов: сначала выберите другую тему |  | |
| `colors.msg.notcolor` | not a color: use #rrggbb or a number from 0 to 255 | это не цвет: укажите #rrggbb или число от 0 до 255 |  | |
| `colors.msg.readonly` | read-only: nothing is written | только чтение: ничего не записано |  | |
| `colors.msg.cannot_read` | cannot read {path}: {err} | не удаётся прочитать {path}: {err} |  | |
| `colors.msg.changed_looking` | the file changed while you looked: check the lines again | файл изменился, пока вы смотрели: проверьте строки ещё раз |  | |
| `colors.msg.no_backup` | nothing written, no backup could be made: {err} | ничего не записано, не удалось сделать резервную копию: {err} |  | |
| `colors.msg.changed_now` | the file changed just now: nothing was written, try again | файл только что изменился: ничего не записано, попробуйте снова |  | |
| `colors.msg.not_written` | nothing written: {err} | ничего не записано: {err} |  | |
| `colors.msg.written_unread` | written, but the file could not be read back to check it ({saved}) | записано, но файл не удалось прочитать для проверки ({saved}) |  | |
| `colors.msg.written_bad` | written, but the file is not as it should be: check it ({saved}) | записано, но файл не такой, как должен быть: проверьте его ({saved}) |  | |
| `colors.msg.written` | written ({saved}); sitrep dash shows it at its next refresh | записано ({saved}); sitrep dash покажет это при следующем обновлении |  | |
| `colors.msg.not_offered` | colors: not on offer here; run sitrep colors | цвета: здесь недоступны; запустите sitrep colors |  | |
| `colors.saved.empty` | no backup, the file was empty | без резервной копии, файл был пуст |  | |
| `colors.saved.backup` | backup {name} | резервная копия {name} |  | |
| `colors.q.title` | Write to {path}: |  Записать в {path}: |  | |
| `colors.q.was` | was |    было   |  | |
| `colors.q.now` | now |    стало   |  | |
| `colors.q.slash1` | In a/b: a is for a light terminal, b for a dark one. |  В a/b: a — для светлого терминала, b — для тёмного. |  | |
| `colors.q.slash2` | A side you did not set is the theme's own color. |  Сторона, которую вы не задали, берёт цвет темы. |  | |
| `colors.q.dropped` | {n} later line(s) of the same setting are removed: the first one counts |  Удаляются более поздние строки той же настройки ({n}): действует первая |  | |
| `colors.q.empty` | Everything else stays as it is. The file is empty, so there is nothing to back up. |  Всё остальное остаётся как есть. Файл пуст, поэтому копировать нечего. |  | |
| `colors.q.backup` | Everything else stays as it is. A backup is made first. |  Всё остальное остаётся как есть. Сначала делается резервная копия. |  | |
| `colors.q.taller` | … make the window taller to see all of it |  … сделайте окно выше, чтобы увидеть всё |  | |
| `colors.msg.nothing` | nothing to write: the file already holds this | нечего записывать: в файле уже это значение |  | |

### The inbox and the queue screens, and their questions

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `ask.name` | y/n  name {who} {item}, taking it from {from}, which has ended? | y/n  назвать сессию {who} {item}, забрав имя у завершённой сессии {from}? |  | |
| `ask.take` | y/n  move inbox item {n} to {to}?  {item} | y/n  переместить элемент {n} из входящих в {to}?  {item} |  | |
| `ask.remove` | remove item {n}? | удалить элемент {n}? |  | |
| `ask.move` | move item {n} to {to}? | переместить элемент {n} в {to}? |  | |
| `ask.resume` | y/n  resume {name} in a new tab? | y/n  возобновить {name} в новой вкладке? | New with resume (1.7.1); not reviewed yet. | |
| `prompt.branch` | branch of {name} in a new tab beside it (or the command copied); topic, enter starts, esc cancels: {text} | ветка {name} в новой вкладке рядом (или команда скопирована); тема, Enter запускает, Esc отменяет: {text} | New in 1.6.3; not reviewed yet. | |
| `prompt.branch.short` | branch of {name}, topic: {text} | ветка {name}, тема: {text} | New in 1.6.3; not reviewed yet. | |
| `queue.inbox` | Inbox | Входящие |  | |
| `queue.title` | Queue {label} {dir} | Очередь {label} {dir} |  | |
| `queue.gone` | Queue (the session is gone) | Очередь (сессия исчезла) |  | |
| `queue.send` | Send item {n} to | Отправить элемент {n} в |  | |
| `queue.first` | the first {a} of {b} | {a} из {b} |  | |
| `qhint.back` | esc back | esc назад |  | |
| `lhint.save` | enter save | Enter сохранить | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.full` | full: {n} characters at most | предел: {n} | First on the line's footer when typed or pasted text did not all fit. New in 1.6.7; not reviewed yet. | |
| `lhint.cancel` | esc cancel | Esc отмена | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.move` | ←→↑↓ move | ←→↑↓ перемещение | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.delete` | ctrl+w ctrl+u ctrl+k delete | ctrl+w ctrl+u ctrl+k удалить | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `qhint.move` | j/k move | j/k двигать |  | |
| `qhint.readonly` | (read-only) | (только чтение) |  | |
| `qhint.take` | t take into {target} | t перенести в {target} |  | |
| `qhint.add` | o add | o добавить |  | |
| `qhint.edit` | enter edit | enter изменить |  | |
| `qhint.remove` | dd remove | dd удалить |  | |
| `qhint.send` | m send | m отправить |  | |
| `qhint.reorder` | K J T move | K J T переместить |  | |
| `qhint.session` | q session queue | q очередь сессии |  | |
| `qhint.notarget` | (no session to take into) | (нет сессии для переноса) |  | |
| `qhint.pin` | P pin | P закрепить |  | |
| `qhint.unpin` | U unpin | U открепить |  | |
| `qhint.inbox` | i inbox | i входящие |  | |
| `qhint.sendhere` | enter send here | enter отправить сюда |  | |
| `qhint.choose` | j/k choose | j/k выбрать |  | |
| `qhint.cancel` | esc cancel | esc отмена |  | |
| `prompt.name` | name for {label}, enter sets, empty clears, esc cancels: {text} | имя для {label}, enter задаёт, пустое убирает, esc отменяет: {text} |  | |
| `prompt.name.short` | name for {label}: {text} | имя для {label}: {text} |  | |
| `more` | +{n} more | ещё {n} |  | |
| `above` | +{n} above | ещё {n} выше |  | |
| `inbox.title` | Inbox: {count} | Входящие: {count} |  | |
| `inbox.key` | (i) |  (i) |  | |
| `count.empty` | empty | пусто |  | |
| `count.items` | one: {n} item / other: {n} items | one: {n} элемент / few: {n} элемента / many: {n} элементов / other: {n} элемента |  | |
| `count.sessions` | one: {n} session / other: {n} sessions | one: {n} сессия / few: {n} сессии / many: {n} сессий / other: {n} сессии |  | |

### Messages: what could not be done, and why

A refusal reads "the action: the reason", for example `удалить: очередь пуста`. The actions (`verb.`) are the first word, and the reasons (`why.`) the second part.

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `verb.take` | take | взять |  | |
| `verb.remove` | remove | удалить |  | |
| `verb.alias` | alias | назвать |  | |
| `verb.move` | move | переместить |  | |
| `verb.pin` | pin | закрепить |  | |
| `verb.unpin` | unpin | открепить |  | |
| `verb.add` | add | добавить |  | |
| `verb.edit` | edit | изменить |  | |
| `verb.queue` | queue | поставить в очередь |  | |
| `verb.copy` | copy | скопировать |  | |
| `verb.branch` | branch | ответвить | New with Branches (1.6.0); not reviewed yet. | |
| `verb.resume` | resume | возобновить | New with resume (1.7.1); not reviewed yet. | |
| `verb.snooze` | snooze | отложить |  | |
| `verb.prune` | prune | убрать |  | |
| `msg.refuse` | {verb}: {why} | {verb}: {why} |  | |
| `why.busy` | busy | занято |  | |
| `why.refreshing` | refreshing | идёт обновление |  | |
| `why.readonly` | the dashboard is read-only | дашборд только для чтения |  | |
| `why.gone` | the session is gone | сессия исчезла |  | |
| `why.ended` | {name} has ended | сессия {name} завершена |  | |
| `why.running` | {name} is running; enter jumps to it | сессия {name} работает; enter переходит к ней | New with resume (1.7.1); not reviewed yet. | |
| `why.branch_no_tab` | no tab of {name} was found | вкладка {name} не найдена | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_path` | the path of sitrep cannot be quoted for every shell | путь к sitrep нельзя заключить в кавычки для любой оболочки | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_nowhere` | no terminal here can open a tab | здесь нет терминала, который может открыть вкладку | New with Branches (1.6.2); not reviewed yet. | |
| `why.branch_no_pane` | {app} opened a window but gave no pane to type into | {app} открыл окно, но не назвал панель для ввода | New with Branches (1.6.2); not reviewed yet. | |
| `why.resume_no_tab` | no tab of this dashboard was found | вкладка этой панели не найдена | New with resume (1.7.1); not reviewed yet. | |
| `why.unusual_id` | this session's id looks unusual, so it is left alone | id этой сессии выглядит необычно, поэтому её не трогаем |  | |
| `why.queue_changed` | the queue changed | очередь изменилась |  | |
| `why.sessions_changed` | the sessions changed | сессии изменились |  | |
| `why.no_session_selected` | no session is selected | сессия не выбрана |  | |
| `why.no_session_to_take` | there is no session to take it into | нет сессии, куда перенести |  | |
| `why.inbox_empty` | the inbox is empty | входящие пусты |  | |
| `why.queue_empty` | the queue is empty | очередь пуста |  | |
| `why.not_editable_here` | the item holds a character this line cannot show; change it with sitrep edit | в элементе есть символ, который эта строка не может показать; измените его через sitrep edit | New in 1.6.3; not reviewed yet. | |
| `why.no_inbox_item` | no inbox item {n} | во входящих нет элемента {n} |  | |
| `why.no_other_queue` | there is no other queue to send it to | нет другой очереди, куда отправить |  | |
| `why.first` | already first | уже первый |  | |
| `why.last` | already last | уже последний |  | |
| `why.past_shown` | the next place is past the items shown | следующее место за пределами показанных элементов |  | |
| `why.nothing_to` | nothing to {verb} | нечего {verb} |  | |
| `why.unchanged` | unchanged | без изменений |  | |
| `why.alias_grammar` | a name is lowercase letters, digits and hyphens, starting with a letter (32 at most) | имя — это строчные латинские буквы, цифры и дефисы, начиная с буквы (не больше 32 знаков) |  | |
| `why.nothing_to_set` | nothing to set | нечего задавать |  | |
| `why.alias_running` | {text} is the name of {label}, which is running | {text} — имя сессии {label}, которая ещё работает |  | |
| `why.registry` | Claude Code's live-session registry cannot be read | не удаётся прочитать реестр активных сессий Claude Code |  | |
| `why.unusual_copy` | this session's id looks unusual, so it is not copied | id этой сессии выглядит необычно, поэтому он не скопирован |  | |
| `why.no_snooze` | {name} does not need you, so there is nothing to snooze | сессия {name} вас не ждёт: откладывать нечего |  | |

### Messages: what was done, and what a key does

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `say.t_inbox` | t takes an item out of the inbox: i opens it | t берёт элемент из входящих: i открывает их |  | |
| `say.no_pin_inbox` | the inbox has no pinned items: {key} works in a session's queue | во входящих нет закреплённых элементов: {key} работает в очереди сессии |  | |
| `say.removed` | removed: {item} | удалено: {item} |  | |
| `say.nothing_to_prune` | nothing to prune | убирать нечего |  | |
| `say.what_id` | session id | id сессии |  | |
| `say.what_command` | command | команда |  | |
| `say.copied` | copied the {what}: {text} | скопировано ({what}): {text} |  | |
| `say.branch_copied` | copied the command, as {why}: {text} | команда скопирована, так как {why}: {text} | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_opened` | opened a branch of {name} in a new tab | ветка {name} открыта в новой вкладке | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_maybe` | {app} took too long to answer, so a tab for the branch of {name} may have opened; look before you try again | {app} отвечал слишком долго, поэтому вкладка для ветки {name} могла открыться; проверьте, прежде чем пробовать снова | New with Branches (1.6.0); not reviewed yet. | |
| `say.resume_opened` | resumed {name} in a new tab | сессия {name} возобновлена в новой вкладке | New with resume (1.7.1); not reviewed yet. | |
| `say.resume_maybe` | {app} took too long to answer, so a tab resuming {name} may have opened; look before you try again | {app} отвечал слишком долго, поэтому вкладка, возобновляющая {name}, могла открыться; проверьте, прежде чем пробовать снова | New with resume (1.7.1); not reviewed yet. | |
| `say.crashed` | one: {n} session stopped without ending; sitrep resume --crashed reopens it / other: {n} sessions stopped without ending; sitrep resume --crashed reopens them | one: {n} сессия остановилась, не завершившись; sitrep resume --crashed откроет её снова / few: {n} сессии остановились, не завершившись; sitrep resume --crashed откроет их снова / many: {n} сессий остановились, не завершившись; sitrep resume --crashed откроет их снова / other: {n} сессии остановились, не завершившись; sitrep resume --crashed откроет их снова | New with resume (1.7.2); not reviewed yet. | |
| `say.unbound` | {key} is not bound, ? for help | клавиша {key} не назначена, ? — справка |  | |
| `say.ended_with` | {who} ended with {items}: p moves them to the inbox | сессия {who} завершилась, в ней {items}: p переносит их во входящие |  | |
| `filter.nomatch` | no session matches the filter | ни одна сессия не подходит под фильтр |  | |
| `filter.ended_hidden` | ({n} ended hidden, press .) |  (скрыто завершённых: {n}, нажмите .) |  | |

### The detail view (`v` or space on a session)

The labels down the left (`detail.label.`), what is said after the state (`detail.state.`), the context window line (`detail.ctx.`, where {used} and {window} are token counts such as 80k and 200k, and {age} is a short age such as 2m), and the keys at the bottom (`dhint.`).

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `detail.label.session` | Session | Сессия |  | |
| `detail.label.message_as` | Agent | Агент | The name Claude Code gives the session among its peers, which SendMessage takes. New in 1.6.3; not reviewed yet. | |
| `detail.label.branch` | Branch of | Ветка от | New with Branches (1.6.0); not reviewed yet. | |
| `detail.label.directory` | Directory | Каталог |  | |
| `detail.label.state` | State | Состояние |  | |
| `detail.label.process` | Process | Процесс |  | |
| `detail.label.quiet` | Quiet | Тишина |  | |
| `detail.label.context` | Context | Контекст |  | |
| `detail.label.pinned` | Pinned | Закреплено |  | |
| `detail.label.objective` | Objective | Цель |  | |
| `detail.label.progress` | Progress | Прогресс |  | |
| `detail.label.now` | Now | Сейчас |  | |
| `detail.label.queue` | Queue | Очередь |  | |
| `detail.state.dialog` | (waiting at a permission dialog) | (ждёт разрешения) |  | |
| `detail.state.you` | (waiting for you) | (ждёт вас) |  | |
| `detail.state.snoozed` | (snoozed until it changes) | (отложена, пока не изменится) |  | |
| `detail.proc.unknown` | not known here | здесь неизвестен |  | |
| `detail.proc.pid` | pid {n} | pid {n} |  | |
| `detail.pinned` | yes: the Objective is kept as set | да: Цель остаётся такой, как задана |  | |
| `detail.queue.some` | {n} items, the first {m} shown | элементов: {n}, показано: {m} |  | |
| `detail.ctx.text` | {used} / {window} tokens  ({pct}% used, {left}% left) | {used} / {window} токенов  (занято {pct}%, осталось {left}%) |  | |
| `detail.ctx.now` | seen now |   обновлено сейчас |  | |
| `detail.ctx.ago` | seen {age} ago |   обновлено {age} назад |  | |
| `detail.ctx.none` | not reported yet (the status line records it) | пока не сообщалось (это записывает строка состояния) |  | |
| `dhint.back` | esc back | esc назад |  | |
| `dhint.session` | h/l session | h/l сессия |  | |
| `dhint.jump` | enter jump | enter перейти |  | |
| `dhint.snooze` | z snooze | z отложить |  | |
| `dhint.queue` | q queue | q очередь |  | |
| `dhint.scroll` | j/k scroll | j/k прокрутка |  | |
| `dhint.ends` | gg/G ends | gg/G начало/конец |  | |
| `dhint.copy` | y copy id | y копировать id |  | |
| `dhint.branch` | b branch | b ветка | New with Branches (1.6.0); not reviewed yet. | |
| `dhint.resume` | R resume | R возобновить | New with resume (1.7.1); not reviewed yet. | |
| `dhint.lines` | lines {a}-{b} of {c} | строки {a}-{b} из {c} |  | |

### Sizes (the S key)

How much each session shows on the Cards (full, medium, short, compact) and the size of a tile on the Wall (standard, roomy, compact). A note `size: …` appears above the list when a size was chosen.

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `size.label` | size: {name} | размер: {name} |  | |
| `size.full` | full | полный |  | |
| `size.medium` | medium | средний |  | |
| `size.short` | short | краткий |  | |
| `size.compact` | compact | компактный |  | |
| `size.standard` | standard | обычный |  | |
| `size.roomy` | roomy | просторный |  | |
| `say.table_no_size` | the Table has no size | у Таблицы нет размера |  | |
| `help.k.size` | size: how much each session shows on the Cards (full, medium, short, compact), or the Wall's tile size | размер: сколько показывает каждая сессия на Карточках (полный, средний, краткий, компактный) или размер плиток |  | |

### The answers of the commands

The line that appears at the bottom of the dashboard after you snooze, add, move, rename and so on. {label} is the name or short id of a session, {n} a number, {text} and {item} text of the user's own.

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `cmd.queued` | queued on {label} (now {n}) | добавлено в очередь сессии {label} (теперь {n}) |  | |
| `cmd.item` | item {n} on {label}: {text} | элемент {n} в {label}: {text} |  | |
| `cmd.moved` | moved to {label}: {item} | перемещено в {label}: {item} |  | |
| `cmd.pinned` | objective set on {label} | цель для {label} задана |  | |
| `cmd.unpinned` | objective on {label} will be summarized again | цель для {label} снова будет составляться автоматически |  | |
| `cmd.alias.set` | {label} is now called {name} | {label} теперь называется {name} |  | |
| `cmd.alias.same` | {label} is already called {name} | {label} уже называется {name} |  | |
| `cmd.alias.taken` | {label} is now called {name}, taken from {from}, which has ended | {label} теперь называется {name}, имя взято у завершённой сессии {from} |  | |
| `cmd.alias.off` | {label} is no longer called {old} | {label} больше не называется {old} |  | |
| `cmd.alias.none` | {label} has no alias | у сессии {label} нет псевдонима |  | |
| `cmd.snoozed` | snoozed {label} until it changes | сессия {label} отложена, пока не изменится |  | |
| `cmd.unsnoozed` | {label} is no longer snoozed | сессия {label} больше не отложена |  | |
| `cmd.prune.would_mark` | would mark {who} ended | отметили бы {who} как завершённую |  | |
| `cmd.prune.marked` | marked {who} ended | {who} отмечена как завершённая |  | |
| `cmd.prune.would_ask` | would ask: move {n} item(s) from {who} to the inbox | спросили бы: перенести элементы из {who} во входящие (элементов: {n}) |  | |
| `cmd.prune.kept` | kept {n} item(s) on {who} | элементы оставлены в {who} (элементов: {n}) |  | |
| `cmd.prune.would_total` | would mark {marked} ended, would ask about {asked} item(s) | отметили бы завершёнными: {marked}, спросили бы об элементах: {asked} |  | |
| `cmd.prune.total` | {marked} marked ended, {moved} item(s) moved to the inbox | отмечено завершёнными: {marked}, перенесено во входящие: {moved} |  | |

### The status line under the prompt (what Claude Code shows below your input)

The lines of Objective, Progress and Now use the labels `label.objective`, `label.progress` and `label.now` from the card section above. Where the line has {name} it is the short id of the session, {count} is the number of queue items, {next} the first item, and {inbox} the inbox count.

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `status.objective_unset` | Objective: (set on your first prompt) | Цель: (задаётся при вашем первом запросе) |  | |
| `status.queue` | Queue [id {name}]: {count} | Очередь [id {name}]: {count} |  | |
| `status.queue.next` | Queue [id {name}]: {count}, next: {next} | Очередь [id {name}]: {count}, далее: {next} |  | |
| `status.queue.inbox` | Queue [id {name}]: {count}  Inbox: {inbox} | Очередь [id {name}]: {count}  Входящие: {inbox} |  | |
| `status.queue.next.inbox` | Queue [id {name}]: {count}, next: {next}  Inbox: {inbox} | Очередь [id {name}]: {count}, далее: {next}  Входящие: {inbox} |  | |
| `status.update` | Update: sitrep {latest} is out (you have {current}); see the README, Updating | Обновление: вышел sitrep {latest} (у вас {current}); см. README, Updating |  | |
| `status.backup` | one: Backup: the last one was {n} day ago (sitrep backup) / other: Backup: the last one was {n} days ago (sitrep backup) | one: Резервная копия: последняя была {n} день назад (sitrep backup) / few: Резервная копия: последняя была {n} дня назад (sitrep backup) / many: Резервная копия: последняя была {n} дней назад (sitrep backup) / other: Резервная копия: последняя была {n} дня назад (sitrep backup) |  | |

### The filter

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `filter.count` | ({a} of {b}) | ({a} из {b}) |  | |
| `filter.typing` | filter, enter keeps, esc cancels, ctrl+u clears: {text}  {count} | фильтр, enter оставляет, esc отменяет, ctrl+u очищает: {text}  {count} |  | |
| `filter.typing.short` | filter, esc cancels: {text}  {count} | фильтр, esc отменяет: {text}  {count} |  | |
| `filter.typing.min` | /{text}  {count} | /{text}  {count} |  | |
| `filter.kept` | /{text}  {count}  esc clears the filter | /{text}  {count}  esc сбрасывает фильтр |  | |
| `filter.kept.short` | /{text}  {count} | /{text}  {count} |  | |

### Prune screen

The screen that asks before sessions that are gone are marked ended and their queue items moved.

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `prune.title` | Prune the sessions that are gone | Убрать исчезнувшие сессии |  | |
| `prune.looking` | looking… | поиск… |  | |
| `prune.working` | working… | выполняется… |  | |
| `prune.y` | y   mark them ended, and move their queue items to the inbox |   y   отметить их завершёнными и перенести элементы их очередей во входящие |  | |
| `prune.n` | n   mark them ended, and leave the items where they are |   n   отметить их завершёнными и оставить элементы на месте |  | |
| `prune.esc` | esc cancel |   esc отмена |  | |
| `prune.hint` | y yes  n keep items  esc cancel |  y да  n оставить элементы  esc отмена  |  | |
| `prune.hint.busy` | prune |  уборка  |  | |

### Jump

What the dashboard says when it jumps to the terminal of a session, and why it cannot.

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `jump.done` | jumped to {label} | переход: {label} |  | |
| `jump.not_installed` | {name} is not installed | {name} не установлен |  | |
| `jump.cmd_msg` | {name}: {msg} | {name}: {msg} |  | |
| `jump.cmd_failed` | {name} failed | {name}: ошибка |  | |
| `jump.nowhere` | not in tmux, cmux, iTerm2 or Terminal: run the dashboard inside one to jump | не в tmux, cmux, iTerm2 или Terminal: запустите дашборд в одном из них, чтобы переходить |  | |
| `jump.no_process` | sitrep does not know this session's process | sitrep не знает процесс этой сессии |  | |
| `jump.several` | several terminals are attached to this session | к этой сессии подключено несколько терминалов |  | |
| `jump.nopane` | not in a pane here | сессия не открыта ни в одной панели здесь |  | |
| `jump.nopane.attach` | not in a pane here; if it runs in the background, open it with: claude attach {id} | сессия не открыта ни в одной панели здесь; если она работает в фоне, откройте её так: claude attach {id} |  | |
| `jump.nopane.cmux` | not in a pane here; cmux said: {err} | сессия не открыта ни в одной панели здесь; cmux ответил: {err} |  | |
| `jump.nopane.attach.cmux` | not in a pane here; if it runs in the background, open it with: claude attach {id}; cmux said: {err} | сессия не открыта ни в одной панели здесь; если она работает в фоне, откройте её так: claude attach {id}; cmux ответил: {err} |  | |
| `jump.macos` | macOS did not let this terminal control {app}: allow it in System Settings > Privacy & Security > Automation | macOS не разрешил этому терминалу управлять {app}: разрешите в Системных настройках > Конфиденциальность и безопасность > Автоматизация |  | |
| `jump.ask_failed` | could not ask {app}: {err} | не удалось обратиться к {app}: {err} |  | |
| `setting.queue_items` | how many queue items a listing shows | сколько элементов очереди показывает список |  | |
| `setting.status_lines` | which lines of the status line's block show | какие строки показывает строка состояния |  | |
| `setting.highlight_seconds` | how long a session counts as recently active, in seconds (0 turns the highlight off) | сколько секунд сессия считается недавно активной (0 выключает подсветку) |  | |
| `setting.highlight_sgr` | the highlight, as terminal SGR codes | подсветка в виде SGR-кодов терминала |  | |
| `setting.attn_fade` | how long a session that needs you keeps the needs-you color, in seconds (0 never fades) | сколько секунд сессия, которая ждёт вас, сохраняет свой цвет (0 — не бледнеет никогда) |  | |
| `setting.debounce` | the seconds between two summaries of a session (0 turns the wait off) | секунды между двумя сводками одной сессии (0 выключает ожидание) |  | |
| `setting.check_updates` | look once a day for a newer release | раз в день проверять, нет ли новой версии |  | |
| `setting.theme` | the dashboard's color theme | цветовая тема дашборда |  | |
| `setting.colors` | single colors of the theme | отдельные цвета темы |  | |
| `setting.tui_interval` | how often the dashboard refreshes | как часто дашборд обновляется |  | |
| `setting.tui_readonly` | the dashboard and the color tool have no key that changes state | у дашборда и инструмента цветов нет клавиш, которые что-то меняют |  | |
| `setting.tui_bell` | the dashboard rings the bell when a session starts needing you | дашборд подаёт звуковой сигнал, когда сессия начинает ждать вас |  | |
| `setting.tui_hints` | the dashboard's bottom row names the keys when it is idle | нижняя строка дашборда показывает подсказки клавиш, когда свободна |  | |
| `setting.tui_mouse` | a click in the dashboard selects a row, and the wheel scrolls | щелчок в дашборде выбирает строку, колесо прокручивает | Changed in 1.6.4 (the wheel); not reviewed yet. | |
| `setting.tui_splash` | a radar sweeps while the dashboard starts; any key skips it | пока дашборд запускается, вращается радар; любая клавиша его пропускает | New in 1.6.6; not reviewed yet. | |
| `setting.tui_wheel` | with the mouse on, the most steps a second the wheel makes in the dashboard | при включённой мыши наибольшее число шагов в секунду, которые делает колесо в дашборде | New in 1.6.5; not reviewed yet. | |
| `setting.log` | keep a history log of every change (it holds the text of items) | вести журнал каждого изменения (в нём текст элементов) |  | |
| `setting.log_max` | the most megabytes the history log holds | наибольший размер журнала в мегабайтах |  | |
| `setting.log_days` | the most days an entry of the history log is kept | сколько дней хранится запись журнала, не больше |  | |
| `setting.queue_nudge` | the hooks tell Claude how many items are queued, so that it asks you before it starts the next | хуки сообщают Claude, сколько элементов в очереди, чтобы он спросил вас, прежде чем начать следующий |  | |
| `setting.backup_warn` | say so when the last backup is more than this many days old (0 never says so) | сообщать, если последней резервной копии больше стольких дней (0 — никогда) |  | |
| `setting.lang` | the language of the dashboard's own words | язык интерфейса дашборда |  | |
| `setting.summary_lang` | the language of the three lines of a summary | язык трёх строк сводки |  | |

### Errors of a refresh and the help bar

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `msg.error` | error: {err} | ошибка: {err} |  | |
| `msg.error.old` | error: {err} (showing data from {secs}s ago) | ошибка: {err} (данные устарели: {secs}s) |  | |
| `verb.jump` | jump | перейти |  | |
| `help.bar` | keys   any key closes this list |  клавиши   любая клавиша закрывает этот список |  | |
| `help.bar.scroll` | keys   j/k scroll ({a}-{b} of {c})   any other key closes |  клавиши   j/k прокрутка ({a}-{b} из {c})   любая другая клавиша закрывает |  | |

### Words that are not in the lists above

| Key | English | Русский (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `more.items` | +{n} more | ещё {n} | | |
| `wall.queue.none` | no queue | нет очереди | | |
| `wall.queue.count` | {n} queued | в очереди: {n} | | |
| `wall.queue.first` | {n} queued: {item} | в очереди {n}: {item} | | |
| `colors.none` | (none) | (нет) | | |
| `jump.background` | no terminal shows this background session; open it with: claude attach {id} | ни один терминал не показывает эту фоновую сессию; откройте её так: claude attach {id} | | |
