# Brazilian Portuguese wording to review (pt-BR, draft)

These are the words that the dashboard shows when `SITREP_LANG=pt-BR` is set (or the locale is `pt_BR`). They are a first draft made by machine, and they need a native reader. For each line, please say if it is right, or write what you would say. The English is on the left, the draft Portuguese next to it, and where the text appears after that.

You do not need to read any code. Send the corrections as a list (the key, and the new Portuguese), or write them in the last column, and open an issue on GitHub.

## What to look at first

1. **Brazil only.** The draft is Brazilian (`você`, `arquivo`, `tela`, `salvar`, `trabalhando`), and a locale of Portugal or of another country (`pt_PT`, `pt_AO`, plain `pt`) shows English, until it has a catalog of its own or an overlay.

2. **Zero is plural.** `0 itens`, `1 item`, `2 itens`. CLDR, the list that most programs follow, puts 0 with 1 in Portuguese (`0 item`); the draft does not, as Brazilian writing usually says `0 itens`. Say which reads right to you.

3. **Feminine agreement with "sessão".** States agree with *sessão* (`encerrada`, `bloqueada`, `ativa`, `ociosa?`), and the counts of the top row come after a colon (`ativas: 3`, `encerradas: 6`, `● sua vez: 2`), so that the number does not change the words, since those texts have one form for every number.

4. **"Fila" for the queue** (`Fila:`, `FILA`, `na fila`), and **"caixa de entrada"** for the inbox, shortened to `entrada` where room is tight (`entrada: 3`, `i entrada`), as Gmail and Outlook shorten it.

5. **"Mosaico" for the Wall tab** (a screen of tiles), **"atribuir"** for take (keys 1 to 9 put an inbox item at the end of the selected session's queue), **"adiar"** for snooze, **"fixar" and "desafixar"** for pin and unpin, and **"apelido"** for a session's alias.

6. **The labels of a card** are `Objetivo:`, `Progresso:`, `Agora:`, `Fila:`, and on narrow screens `Obj:`, `Prog:`, `Agora:`, `Fila:` and the one-letter `O:`, `P:`, `A:`, `F:`.

7. **"backup" is kept in English**, as it is in most Brazilian software, and so are `tokens` and `prompt`.

8. **Ages stay short and English** (`3m`, `2h`, `5d`): the code writes them, not the catalog. `backup há 3d` is the one place where the catalog writes a day.

## The words

The key is only for finding the line in the code. A placeholder such as {n} is a number, and {age} is a short age such as 12s, 3m or 2h; they must stay in the line.

### Tabs

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `tab.cards` | Cards | Cartões | The three tabs at the top left. | |
| `tab.table` | Table | Tabela | The three tabs at the top left. | |
| `tab.wall` | Wall | Mosaico | The three tabs at the top left. | |

### State words

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `state.working` | working | trabalhando | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.waiting` | waiting | esperando | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.idle` | idle? | ociosa? | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.ended` | ended | encerrada | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.running` | running | ativa | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |
| `state.blocked` | blocked | bloqueada | The state of a session, in the STATE column and on the cards. The age follows it, as in "esperando 3m". | |

### The top row

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `cluster.need` | ● {n} need you | ● sua vez: {n} | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | ativas: {n} | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | encerradas: {n} | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | entrada: {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | órfãos: {n} (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | backup há {n}d | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! dados de {age} atrás | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | esperando o sitrep… | Top row, at start: nothing has been read yet. | |
| `splash.loading` | reading your sessions… | lendo suas sessões… | Under the radar while the dashboard starts. New in 1.6.6; not reviewed yet. | |
| `cluster.demo` | DEMO: made-up sessions | DEMO: sessões inventadas | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | DEMO | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | x exit | x sair | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter ir | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s ordenar | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | S size | S tamanho | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.move` | hjkl move | hjkl mover | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.name` | n name | n nomear | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.filter` | / filter | / filtrar | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.take` | 1-9 take | 1-9 atribuir | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.show_ended` | . show ended | . ver encerradas | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.hide_ended` | . hide ended | . ocultar encerradas | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.tab` | tab switch | tab trocar | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.help` | ? help | ? ajuda | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |

### The Table tab headings and the sort note

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `col.id` | ID | ID | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.directory` | DIRECTORY | PASTA | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.state` | STATE | ESTADO | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.queue` | QUEUE | FILA | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.ctx` | CTX | CTX | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.now` | NOW | AGORA | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `sort.label` | sort: {name} | ordem: {name} | The Table and the Cards say how they are sorted. | |

### The sort names

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `sort.activity` | activity | atividade | The ways to sort. | |
| `sort.state` | state | estado | The ways to sort. | |
| `sort.directory` | directory | pasta | The ways to sort. | |
| `sort.queue` | queue | fila | The ways to sort. | |
| `sort.name` | name | nome | The ways to sort. | |

### The words on a card

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `label.objective` | Objective: | Objetivo: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress` | Progress: | Progresso: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now` | Now: | Agora: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue` | Queue: | Fila: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.m` | Obj: | Obj: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.m` | Prog: | Prog: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.m` | Now: | Agora: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.m` | Queue: | Fila: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.s` | O: | O: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.s` | P: | P: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.s` | N: | A: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.s` | Q: | F: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |

### The ? help screen

The `?` key lists the marks, the keys and the tabs. The keys themselves (`gg`, `ctrl+d`, `:q`) stay as they are typed, and only what each one does is translated. A line that ends in `.more` is the second line of the one before it.

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `help.title.marks` | Marks and colors (default theme) |  Marcas e cores (tema padrão) | A heading of the help screen. | |
| `help.title.keys` | Keys |  Teclas | A heading of the help screen. | |
| `help.title.tabs` | Tabs |  Abas | A heading of the help screen. | |
| `help.readonly` | This dashboard is read-only. | Este painel é somente leitura. | Last line, when the dashboard is read-only. | |
| `help.m.attn.key` | ┃ ● pink-red | ┃ ● rosa-vermelho | The marks and colors, with the color name in the first column. | |
| `help.m.attn` | Claude has stopped and the next move is yours, until you reply | o Claude parou e a vez é sua, até você responder | The marks and colors, with the color name in the first column. | |
| `help.m.attn.more` | the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays | a barra esmaece após 10 minutos (SITREP_ATTN_FADE); o ● fica | The marks and colors, with the color name in the first column. | |
| `help.m.attn.key.role` | ┃ ● needs you | ┃ ● espera você | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.recent.key.role` | ┃ recent | ┃ recente | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.other.key.role` | ┃ other | ┃ outra | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.snoozed` | snoozed: waiting, but you said it can wait | adiada: esperando, mas você disse que pode esperar | The marks and colors, with the color name in the first column. | |
| `help.m.selected` | the selected session: an arrow and a rail down its card | a sessão selecionada: uma seta e um trilho ao longo do cartão | The marks and colors, with the color name in the first column. | |
| `help.m.recent.key` | ┃ gray | ┃ cinza | The marks and colors, with the color name in the first column. | |
| `help.m.recent` | the session changed in the last minute (a · without color) | a sessão mudou no último minuto (um · sem cor) | The marks and colors, with the color name in the first column. | |
| `help.m.other.key` | ┃ dim gray | ┃ cinza-escuro | The marks and colors, with the color name in the first column. | |
| `help.m.other` | any other session: the bracket shows where its card is | qualquer outra sessão: o colchete mostra onde está o cartão dela | The marks and colors, with the color name in the first column. | |
| `help.m.idle` | working, but quiet for 10 minutes: it may have been interrupted | trabalhando, mas em silêncio há 10 minutos: talvez tenha sido interrompida | The marks and colors, with the color name in the first column. | |
| `help.m.branch` | a Branch: ⑂ names the session it was forked from, and └ sits under it | um ramo: ⑂ nomeia a sessão de onde ele saiu, e └ fica abaixo dela | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.move` | move the selection (the ▶ arrow and bar) | mover a seleção (a seta ▶ e a barra) | A key, and what it does. | |
| `help.k.arrows` | the same, as in vi and top | o mesmo, como no vi e no top | A key, and what it does. | |
| `help.k.enter` | jump to its tmux pane or cmux surface | ir para o pane do tmux ou a surface do cmux dela | A key, and what it does. | |
| `help.k.copy` | copy the id, or its sitrep resume command | copiar o id, ou o comando sitrep resume dela | A key, and what it does. | |
| `help.k.branch` | start a Branch of the session in a new tab beside it in tmux, cmux or iTerm2, with a topic if you type one; elsewhere copy the command: sitrep branch | iniciar um ramo da sessão em uma nova aba ao lado no tmux, cmux ou iTerm2, com um tema se você digitar um; fora disso, copiar o comando: sitrep branch | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.resume` | resume an ended session in a new tab | retomar uma sessão encerrada em uma nova aba | New with resume (1.7.1); not reviewed yet. | |
| `help.k.view` | the selected session in full (esc closes; q, i: queues) | a sessão selecionada por inteiro (esc fecha; q, i: filas) | A key, and what it does. | |
| `help.k.tabs` | switch tab (left and right too) | trocar de aba (esquerda e direita também) | A key, and what it does. | |
| `help.k.wall` | on the Wall: the tile left, right, above, below | no Mosaico: o bloco à esquerda, à direita, acima, abaixo | A key, and what it does. | |
| `help.k.wall.more` | (left of the first and right of the last: the tab) | (à esquerda do primeiro e à direita do último: a aba) | A key, and what it does. | |
| `help.k.take` | take that inbox item into the selected session | atribuir esse item da caixa de entrada à sessão selecionada | A key, and what it does. | |
| `help.k.ended` | show or hide ended sessions | mostrar ou ocultar as sessões encerradas | A key, and what it does. | |
| `help.k.sort` | cycle the sort of the sessions (Cards and Wall together, the Table on its own) | mudar a ordem das sessões (Cartões e Mosaico juntos, a Tabela à parte) | A key, and what it does. | |
| `help.k.filter` | filter the sessions; enter keeps it, esc clears it | filtrar as sessões; enter mantém, esc limpa | A key, and what it does. | |
| `help.k.line` | in a line: move; ctrl+w ctrl+u ctrl+k delete | numa linha: mover; ctrl+w ctrl+u ctrl+k apagar | A key, and what it does. | |
| `help.k.queues` | the inbox, or the session's queue; in a queue, the other one | a caixa de entrada, ou a fila da sessão; numa fila, a outra | A key, and what it does. | |
| `help.k.edit` | add, edit, remove (asks), move up, down, top | adicionar, editar, remover (pergunta), subir, descer, para o topo | A key, and what it does. | |
| `help.k.send` | take an inbox item; pin, unpin; m sends it on | atribuir um item da caixa de entrada; fixar, desafixar; m envia adiante | A key, and what it does. | |
| `help.k.name` | name the selected session (an alias); empty clears it | nomear a sessão selecionada (um apelido); vazio limpa | A key, and what it does. | |
| `help.k.snooze` | snooze it until it changes; z again ends it | adiá-la até que mude; z de novo encerra o adiamento | A key, and what it does. | |
| `help.k.colors` | choose the colors: a preview, a picker, and a write to sitrep.conf | escolher as cores: uma prévia, um seletor e o salvamento no sitrep.conf | A key, and what it does. | |
| `help.k.prune` | prune the sessions that are gone (asks first) | limpar as sessões que sumiram (pergunta antes) | A key, and what it does. | |
| `help.k.refresh` | refresh now | atualizar agora | A key, and what it does. | |
| `help.k.help` | this list, from any screen | esta lista, de qualquer tela | A key, and what it does. | |
| `help.k.quit` | exit the program (esc goes back; ctrl+c works too) | sair do programa (esc volta; ctrl+c também funciona) | A key, and what it does. | |
| `help.t.cards` | every session as a block: Objective, Progress, Now and the queue | cada sessão como um bloco: Objetivo, Progresso, Agora e a fila | What each tab shows. | |
| `help.t.table` | one line per session (CTX: context left) | uma linha por sessão (CTX: contexto restante) | What each tab shows. | |
| `help.t.wall` | the sessions as tiles of one size, many to a screen, those that need you first | as sessões como blocos de um tamanho, muitas por tela, primeiro as que esperam por você | What each tab shows. | |

### The color tool (`sitrep colors`, and `C` in the dashboard)

The names of the colors in the list (`accent`, `dim`, `hot`, `attn`, `error`, `snoozed`) are the names that are written in the settings file, so they stay in English; the tool shows them as they are. Everything else around them is translated. Where a line has {path}, {err}, {name} or {saved}, that part is filled in by the program (a file name, a system message) and may be English.

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `colors.too_short` | make the window taller ({rows} rows) to choose colors; esc leaves | aumente a altura da janela ({rows} linhas) para escolher cores; esc sai |  | |
| `colors.kind.light` | light | claro |  | |
| `colors.kind.dark` | dark | escuro |  | |
| `colors.head` | Colors   theme: {theme}   preview: {tab}, {kind} terminal (tab, t switch) |  Cores   tema: {theme}   prévia: {tab}, terminal {kind} (tab, t trocam) |  | |
| `colors.sample_error` | error: a sample error (showing data from 12s ago) | erro: um erro de exemplo (dados de 12s atrás) |  | |
| `colors.gallery.head` | Themes   preview: {kind} terminal (t switches) |  Temas   prévia: terminal {kind} (t troca) |  | |
| `colors.gallery.footer` | j/k move  enter choose  t light/dark  esc back   ✓ is the theme now |  j/k mover  enter escolher  t claro/escuro  esc voltar   ✓ é o tema atual |  | |
| `colors.gallery.accent` | accent |  destaque  |  | |
| `colors.gallery.recent` | recent |  recente  |  | |
| `colors.gallery.needs` | ● needs you |  ● espera você  |  | |
| `colors.gallery.snoozed` | ○ snoozed | ○ adiada |  | |
| `colors.gallery.dim` | dim | esmaecido |  | |
| `colors.gallery.error` | error |  erro  |  | |
| `colors.mono` | (mono has no colors) | (mono não tem cores) |  | |
| `colors.footer.quit` | quit without writing?  y/n |  sair sem salvar?  y/n |  | |
| `colors.footer.write` | y write these lines  n cancel |  y salvar estas linhas  n cancelar |  | |
| `colors.footer.edit` | {name} ({kind} terminal): {text}▏{numbers}  h/l hue  j/k light  H/L chroma  enter keeps  esc cancels |  {name} (terminal {kind}): {text}▏{numbers}  h/l matiz  j/k brilho  H/L croma  enter mantém  esc cancela |  | |
| `colors.footer.rows` | j/k move  enter edit  r reset  t light/dark  w write  esc leave  x exit |  j/k mover  enter editar  r redefinir  t claro/escuro  w salvar  esc voltar  x sair |  | |
| `colors.footer.theme` | j/k move  enter themes  h/l next theme  r reset  t light/dark  w write  esc leave  x exit |  j/k mover  enter temas  h/l próximo tema  r redefinir  t claro/escuro  w salvar  esc voltar  x sair |  | |
| `colors.msg.mono` | mono has no colors: pick another theme first | mono não tem cores: escolha outro tema antes |  | |
| `colors.msg.notcolor` | not a color: use #rrggbb or a number from 0 to 255 | não é uma cor: use #rrggbb ou um número de 0 a 255 |  | |
| `colors.msg.readonly` | read-only: nothing is written | somente leitura: nada é salvo |  | |
| `colors.msg.cannot_read` | cannot read {path}: {err} | não foi possível ler {path}: {err} |  | |
| `colors.msg.changed_looking` | the file changed while you looked: check the lines again | o arquivo mudou enquanto você olhava: confira as linhas de novo |  | |
| `colors.msg.no_backup` | nothing written, no backup could be made: {err} | nada salvo, não foi possível fazer um backup: {err} |  | |
| `colors.msg.changed_now` | the file changed just now: nothing was written, try again | o arquivo acabou de mudar: nada foi salvo, tente de novo |  | |
| `colors.msg.not_written` | nothing written: {err} | nada salvo: {err} |  | |
| `colors.msg.written_unread` | written, but the file could not be read back to check it ({saved}) | salvo, mas não foi possível ler o arquivo de volta para conferir ({saved}) |  | |
| `colors.msg.written_bad` | written, but the file is not as it should be: check it ({saved}) | salvo, mas o arquivo não está como deveria: confira ({saved}) |  | |
| `colors.msg.written` | written ({saved}); sitrep dash shows it at its next refresh | salvo ({saved}); o sitrep dash mostra na próxima atualização |  | |
| `colors.msg.not_offered` | colors: not on offer here; run sitrep colors | cores: indisponível aqui; execute sitrep colors |  | |
| `colors.saved.empty` | no backup, the file was empty | sem backup, o arquivo estava vazio |  | |
| `colors.saved.backup` | backup {name} | backup {name} |  | |
| `colors.q.title` | Write to {path}: |  Salvar em {path}: |  | |
| `colors.q.was` | was |    antes   |  | |
| `colors.q.now` | now |    depois   |  | |
| `colors.q.slash1` | In a/b: a is for a light terminal, b for a dark one. |  Em a/b: a é para um terminal claro, b para um escuro. |  | |
| `colors.q.slash2` | A side you did not set is the theme's own color. |  Um lado que você não definiu usa a cor do próprio tema. |  | |
| `colors.q.dropped` | {n} later line(s) of the same setting are removed: the first one counts |  linhas repetidas do mesmo ajuste, removidas: {n} (vale a primeira) |  | |
| `colors.q.empty` | Everything else stays as it is. The file is empty, so there is nothing to back up. |  Todo o resto fica como está. O arquivo está vazio, então não há do que fazer backup. |  | |
| `colors.q.backup` | Everything else stays as it is. A backup is made first. |  Todo o resto fica como está. Um backup é feito antes. |  | |
| `colors.q.taller` | … make the window taller to see all of it |  … aumente a altura da janela para ver tudo |  | |
| `colors.msg.nothing` | nothing to write: the file already holds this | nada para salvar: o arquivo já contém isto |  | |

### The inbox and the queue screens, and their questions

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `ask.name` | y/n  name {who} {item}, taking it from {from}, which has ended? | y/n  nomear {who} como {item}, tirando o nome de {from}, que foi encerrada? |  | |
| `ask.take` | y/n  move inbox item {n} to {to}?  {item} | y/n  mover o item {n} da caixa de entrada para {to}?  {item} |  | |
| `ask.remove` | remove item {n}? | remover o item {n}? |  | |
| `ask.move` | move item {n} to {to}? | mover o item {n} para {to}? |  | |
| `ask.resume` | y/n  resume {name} in a new tab? | y/n  retomar {name} em uma nova aba? | New with resume (1.7.1); not reviewed yet. | |
| `prompt.branch` | branch of {name} in a new tab beside it (or the command copied); topic, enter starts, esc cancels: {text} | ramo de {name} em uma nova aba ao lado (ou o comando copiado); tema, Enter inicia, Esc cancela: {text} | New in 1.6.3; not reviewed yet. | |
| `prompt.branch.short` | branch of {name}, topic: {text} | ramo de {name}, tema: {text} | New in 1.6.3; not reviewed yet. | |
| `queue.inbox` | Inbox | Caixa de entrada |  | |
| `queue.title` | Queue {label} {dir} | Fila de {label} {dir} |  | |
| `queue.gone` | Queue (the session is gone) | Fila (a sessão sumiu) |  | |
| `queue.send` | Send item {n} to | Enviar o item {n} para |  | |
| `queue.first` | the first {a} of {b} | os primeiros {a} de {b} |  | |
| `qhint.back` | esc back | esc voltar |  | |
| `lhint.save` | enter save | Enter salvar | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.full` | full: {n} characters at most | cheio: no máximo {n} caracteres | First on the line's footer when typed or pasted text did not all fit. New in 1.6.7; not reviewed yet. | |
| `lhint.cancel` | esc cancel | Esc cancelar | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.move` | ←→↑↓ move | ←→↑↓ mover | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.delete` | ctrl+w ctrl+u ctrl+k delete | ctrl+w ctrl+u ctrl+k apagar | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `qhint.move` | j/k move | j/k mover |  | |
| `qhint.readonly` | (read-only) | (somente leitura) |  | |
| `qhint.take` | t take into {target} | t atribuir a {target} |  | |
| `qhint.add` | o add | o adicionar |  | |
| `qhint.edit` | enter edit | enter editar |  | |
| `qhint.remove` | dd remove | dd remover |  | |
| `qhint.send` | m send | m enviar |  | |
| `qhint.reorder` | K J T move | K J T mover |  | |
| `qhint.session` | q session queue | q fila da sessão |  | |
| `qhint.notarget` | (no session to take into) | (nenhuma sessão para atribuir) |  | |
| `qhint.pin` | P pin | P fixar |  | |
| `qhint.unpin` | U unpin | U desafixar |  | |
| `qhint.inbox` | i inbox | i entrada |  | |
| `qhint.sendhere` | enter send here | enter enviar aqui |  | |
| `qhint.choose` | j/k choose | j/k escolher |  | |
| `qhint.cancel` | esc cancel | esc cancelar |  | |
| `prompt.name` | name for {label}, enter sets, empty clears, esc cancels: {text} | nome para {label}, enter define, vazio limpa, esc cancela: {text} |  | |
| `prompt.name.short` | name for {label}: {text} | nome para {label}: {text} |  | |
| `more` | +{n} more | +{n} a mais |  | |
| `above` | +{n} above | +{n} acima |  | |
| `inbox.title` | Inbox: {count} | Caixa de entrada: {count} |  | |
| `inbox.key` | (i) |  (i) |  | |
| `count.empty` | empty | vazia |  | |
| `count.items` | one: {n} item / other: {n} items | one: {n} item / other: {n} itens |  | |
| `count.sessions` | one: {n} session / other: {n} sessions | one: {n} sessão / other: {n} sessões |  | |

### Messages: what could not be done, and why

A refusal reads "the action: the reason", for example `supprimer : la file est vide`. The actions (`verb.`) are the first word, and the reasons (`why.`) the second part.

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `verb.take` | take | atribuir |  | |
| `verb.remove` | remove | remover |  | |
| `verb.alias` | alias | nomear |  | |
| `verb.move` | move | mover |  | |
| `verb.pin` | pin | fixar |  | |
| `verb.unpin` | unpin | desafixar |  | |
| `verb.add` | add | adicionar |  | |
| `verb.edit` | edit | editar |  | |
| `verb.queue` | queue | enfileirar |  | |
| `verb.copy` | copy | copiar |  | |
| `verb.branch` | branch | ramificar | New with Branches (1.6.0); not reviewed yet. | |
| `verb.resume` | resume | retomar | New with resume (1.7.1); not reviewed yet. | |
| `verb.snooze` | snooze | adiar |  | |
| `verb.prune` | prune | limpar |  | |
| `msg.refuse` | {verb}: {why} | {verb}: {why} |  | |
| `why.busy` | busy | ocupado |  | |
| `why.refreshing` | refreshing | atualizando |  | |
| `why.readonly` | the dashboard is read-only | o painel é somente leitura |  | |
| `why.gone` | the session is gone | a sessão sumiu |  | |
| `why.ended` | {name} has ended | {name} foi encerrada |  | |
| `why.running` | {name} is running; enter jumps to it | {name} está em execução; enter vai até ela | New with resume (1.7.1); not reviewed yet. | |
| `why.branch_no_tab` | no tab of {name} was found | nenhuma aba de {name} foi encontrada | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_path` | the path of sitrep cannot be quoted for every shell | o caminho do sitrep não pode ser citado para todo shell | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_nowhere` | no terminal here can open a tab | nenhum terminal aqui pode abrir uma aba | New with Branches (1.6.2); not reviewed yet. | |
| `why.branch_no_pane` | {app} opened a window but gave no pane to type into | {app} abriu uma janela, mas não deu nenhum painel para digitar | New with Branches (1.6.2); not reviewed yet. | |
| `why.resume_no_tab` | no tab of this dashboard was found | a aba deste painel não foi encontrada | New with resume (1.7.1); not reviewed yet. | |
| `why.unusual_id` | this session's id looks unusual, so it is left alone | o id desta sessão parece incomum, então ela é deixada de lado |  | |
| `why.queue_changed` | the queue changed | a fila mudou |  | |
| `why.sessions_changed` | the sessions changed | as sessões mudaram |  | |
| `why.no_session_selected` | no session is selected | nenhuma sessão selecionada |  | |
| `why.no_session_to_take` | there is no session to take it into | não há sessão a que atribuir o item |  | |
| `why.inbox_empty` | the inbox is empty | a caixa de entrada está vazia |  | |
| `why.queue_empty` | the queue is empty | a fila está vazia |  | |
| `why.not_editable_here` | the item holds a character this line cannot show; change it with sitrep edit | o item tem um caractere que esta linha não consegue mostrar; altere-o com sitrep edit | New in 1.6.3; not reviewed yet. | |
| `why.no_inbox_item` | no inbox item {n} | não há item {n} na caixa de entrada |  | |
| `why.no_other_queue` | there is no other queue to send it to | não há outra fila para onde enviar |  | |
| `why.first` | already first | já é o primeiro |  | |
| `why.last` | already last | já é o último |  | |
| `why.past_shown` | the next place is past the items shown | a próxima posição está além dos itens mostrados |  | |
| `why.nothing_to` | nothing to {verb} | nada para {verb} |  | |
| `why.unchanged` | unchanged | sem mudança |  | |
| `why.alias_grammar` | a name is lowercase letters, digits and hyphens, starting with a letter (32 at most) | um nome tem letras minúsculas, dígitos e hífens, e começa com uma letra (no máximo 32) |  | |
| `why.nothing_to_set` | nothing to set | nada para definir |  | |
| `why.alias_running` | {text} is the name of {label}, which is running | {text} é o nome de {label}, que está ativa |  | |
| `why.registry` | Claude Code's live-session registry cannot be read | não é possível ler o registro de sessões ativas do Claude Code |  | |
| `why.unusual_copy` | this session's id looks unusual, so it is not copied | o id desta sessão parece incomum, então não é copiado |  | |
| `why.no_snooze` | {name} does not need you, so there is nothing to snooze | {name} não precisa de você, então não há nada para adiar |  | |

### Messages: what was done, and what a key does

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `say.t_inbox` | t takes an item out of the inbox: i opens it | t tira um item da caixa de entrada: i abre a caixa |  | |
| `say.no_pin_inbox` | the inbox has no pinned items: {key} works in a session's queue | a caixa de entrada não tem itens fixados: {key} funciona na fila de uma sessão |  | |
| `say.removed` | removed: {item} | removido: {item} |  | |
| `say.nothing_to_prune` | nothing to prune | nada para limpar |  | |
| `say.what_id` | session id | id da sessão |  | |
| `say.what_command` | command | comando |  | |
| `say.copied` | copied the {what}: {text} | copiado ({what}): {text} |  | |
| `say.branch_copied` | copied the command, as {why}: {text} | comando copiado, porque {why}: {text} | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_opened` | opened a branch of {name} in a new tab | ramo de {name} aberto em uma nova aba | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_maybe` | {app} took too long to answer, so a tab for the branch of {name} may have opened; look before you try again | o {app} demorou demais para responder, então talvez uma aba para o ramo de {name} tenha aberto; confira antes de tentar de novo | New with Branches (1.6.0); not reviewed yet. | |
| `say.resume_opened` | resumed {name} in a new tab | {name} retomada em uma nova aba | New with resume (1.7.1); not reviewed yet. | |
| `say.resume_maybe` | {app} took too long to answer, so a tab resuming {name} may have opened; look before you try again | o {app} demorou demais para responder, então talvez uma aba retomando {name} tenha aberto; confira antes de tentar de novo | New with resume (1.7.1); not reviewed yet. | |
| `say.crashed` | one: {n} session stopped without ending; sitrep resume --crashed reopens it / other: {n} sessions stopped without ending; sitrep resume --crashed reopens them | one: {n} sessão parou sem encerrar; sitrep resume --crashed a reabre / other: {n} sessões pararam sem encerrar; sitrep resume --crashed as reabre | New with resume (1.7.2); not reviewed yet. | |
| `say.unbound` | {key} is not bound, ? for help | {key} não faz nada; ? mostra a ajuda |  | |
| `say.ended_with` | {who} ended with {items}: p moves them to the inbox | {who} foi encerrada com {items}: p move para a caixa de entrada |  | |
| `filter.nomatch` | no session matches the filter | nenhuma sessão corresponde ao filtro |  | |
| `filter.ended_hidden` | ({n} ended hidden, press .) |  (encerradas ocultas: {n}; pressione .) |  | |

### The detail view (`v` or space on a session)

The labels down the left (`detail.label.`), what is said after the state (`detail.state.`), the context window line (`detail.ctx.`, where {used} and {window} are token counts such as 80k and 200k, and {age} is a short age such as 2m), and the keys at the bottom (`dhint.`).

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `detail.label.session` | Session | Sessão |  | |
| `detail.label.message_as` | Agent | Agente | The name Claude Code gives the session among its peers, which SendMessage takes. New in 1.6.3; not reviewed yet. | |
| `detail.label.branch` | Branch of | Ramo de | New with Branches (1.6.0); not reviewed yet. | |
| `detail.label.directory` | Directory | Pasta |  | |
| `detail.label.state` | State | Estado |  | |
| `detail.label.process` | Process | Processo |  | |
| `detail.label.quiet` | Quiet | Silêncio |  | |
| `detail.label.context` | Context | Contexto |  | |
| `detail.label.pinned` | Pinned | Fixado |  | |
| `detail.label.objective` | Objective | Objetivo |  | |
| `detail.label.progress` | Progress | Progresso |  | |
| `detail.label.now` | Now | Agora |  | |
| `detail.label.queue` | Queue | Fila |  | |
| `detail.state.dialog` | (waiting at a permission dialog) | (esperando num diálogo de permissão) |  | |
| `detail.state.you` | (waiting for you) | (esperando por você) |  | |
| `detail.state.snoozed` | (snoozed until it changes) | (adiada até que mude) |  | |
| `detail.proc.unknown` | not known here | desconhecido aqui |  | |
| `detail.proc.pid` | pid {n} | pid {n} |  | |
| `detail.pinned` | yes: the Objective is kept as set | sim: o Objetivo fica como foi definido |  | |
| `detail.queue.some` | {n} items, the first {m} shown | {n} itens; mostrando os {m} primeiros |  | |
| `detail.ctx.text` | {used} / {window} tokens  ({pct}% used, {left}% left) | {used} / {window} tokens  ({pct}% usados, {left}% livres) |  | |
| `detail.ctx.now` | seen now |   visto agora |  | |
| `detail.ctx.ago` | seen {age} ago |   visto há {age} |  | |
| `detail.ctx.none` | not reported yet (the status line records it) | ainda não informado (a linha de status registra) |  | |
| `dhint.back` | esc back | esc voltar |  | |
| `dhint.session` | h/l session | h/l sessão |  | |
| `dhint.jump` | enter jump | enter ir |  | |
| `dhint.snooze` | z snooze | z adiar |  | |
| `dhint.queue` | q queue | q fila |  | |
| `dhint.scroll` | j/k scroll | j/k rolar |  | |
| `dhint.ends` | gg/G ends | gg/G topo/fim |  | |
| `dhint.copy` | y copy id | y copiar id |  | |
| `dhint.branch` | b branch | b ramo | New with Branches (1.6.0); not reviewed yet. | |
| `dhint.resume` | R resume | R retomar | New with resume (1.7.1); not reviewed yet. | |
| `dhint.lines` | lines {a}-{b} of {c} | linhas {a}-{b} de {c} |  | |

### Sizes (the S key)

How much each session shows on the Cards (full, medium, short, compact) and the size of a tile on the Wall (standard, roomy, compact). A note `size: …` appears above the list when a size was chosen.

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `size.label` | size: {name} | tamanho: {name} |  | |
| `size.full` | full | completo |  | |
| `size.medium` | medium | médio |  | |
| `size.short` | short | curto |  | |
| `size.compact` | compact | compacto |  | |
| `size.standard` | standard | padrão |  | |
| `size.roomy` | roomy | amplo |  | |
| `say.table_no_size` | the Table has no size | a Tabela não tem tamanho |  | |
| `help.k.size` | size: how much each session shows on the Cards (full, medium, short, compact), or the Wall's tile size | tamanho: quanto cada sessão mostra nos Cartões (completo, médio, curto, compacto), ou o tamanho dos blocos do Mosaico |  | |

### The answers of the commands

The line that appears at the bottom of the dashboard after you snooze, add, move, rename and so on. {label} is the name or short id of a session, {n} a number, {text} and {item} text of the user's own.

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `cmd.queued` | queued on {label} (now {n}) | na fila de {label} (agora {n}) |  | |
| `cmd.item` | item {n} on {label}: {text} | item {n} em {label}: {text} |  | |
| `cmd.moved` | moved to {label}: {item} | movido para {label}: {item} |  | |
| `cmd.pinned` | objective set on {label} | objetivo definido em {label} |  | |
| `cmd.unpinned` | objective on {label} will be summarized again | o objetivo de {label} será resumido de novo |  | |
| `cmd.alias.set` | {label} is now called {name} | {label} agora se chama {name} |  | |
| `cmd.alias.same` | {label} is already called {name} | {label} já se chama {name} |  | |
| `cmd.alias.taken` | {label} is now called {name}, taken from {from}, which has ended | {label} agora se chama {name}, tirado de {from}, que foi encerrada |  | |
| `cmd.alias.off` | {label} is no longer called {old} | {label} não se chama mais {old} |  | |
| `cmd.alias.none` | {label} has no alias | {label} não tem apelido |  | |
| `cmd.snoozed` | snoozed {label} until it changes | {label} adiada até que mude |  | |
| `cmd.unsnoozed` | {label} is no longer snoozed | {label} não está mais adiada |  | |
| `cmd.prune.would_mark` | would mark {who} ended | marcaria {who} como encerrada |  | |
| `cmd.prune.marked` | marked {who} ended | {who} marcada como encerrada |  | |
| `cmd.prune.would_ask` | would ask: move {n} item(s) from {who} to the inbox | perguntaria: mover {n} item(ns) de {who} para a caixa de entrada |  | |
| `cmd.prune.kept` | kept {n} item(s) on {who} | itens mantidos em {who}: {n} |  | |
| `cmd.prune.would_total` | would mark {marked} ended, would ask about {asked} item(s) | seriam encerradas: {marked}, perguntaria sobre itens: {asked} |  | |
| `cmd.prune.total` | {marked} marked ended, {moved} item(s) moved to the inbox | encerradas: {marked}, itens movidos para a caixa de entrada: {moved} |  | |

### The status line under the prompt (what Claude Code shows below your input)

The lines of Objective, Progress and Now use the labels `label.objective`, `label.progress` and `label.now` from the card section above. Where the line has {name} it is the short id of the session, {count} is the number of queue items, {next} the first item, and {inbox} the inbox count.

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `status.objective_unset` | Objective: (set on your first prompt) | Objetivo: (será definido no seu primeiro prompt) |  | |
| `status.queue` | Queue [id {name}]: {count} | Fila [id {name}]: {count} |  | |
| `status.queue.next` | Queue [id {name}]: {count}, next: {next} | Fila [id {name}]: {count}, próximo: {next} |  | |
| `status.queue.inbox` | Queue [id {name}]: {count}  Inbox: {inbox} | Fila [id {name}]: {count}  Entrada: {inbox} |  | |
| `status.queue.next.inbox` | Queue [id {name}]: {count}, next: {next}  Inbox: {inbox} | Fila [id {name}]: {count}, próximo: {next}  Entrada: {inbox} |  | |
| `status.update` | Update: sitrep {latest} is out (you have {current}); see the README, Updating | Atualização: saiu o sitrep {latest} (você tem {current}); veja o README, Updating |  | |
| `status.backup` | one: Backup: the last one was {n} day ago (sitrep backup) / other: Backup: the last one was {n} days ago (sitrep backup) | one: Backup: o último foi há {n} dia (sitrep backup) / other: Backup: o último foi há {n} dias (sitrep backup) |  | |

### The filter

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `filter.count` | ({a} of {b}) | ({a} de {b}) |  | |
| `filter.typing` | filter, enter keeps, esc cancels, ctrl+u clears: {text}  {count} | filtro, enter mantém, esc cancela, ctrl+u limpa: {text}  {count} |  | |
| `filter.typing.short` | filter, esc cancels: {text}  {count} | filtro, esc cancela: {text}  {count} |  | |
| `filter.typing.min` | /{text}  {count} | /{text}  {count} |  | |
| `filter.kept` | /{text}  {count}  esc clears the filter | /{text}  {count}  esc limpa o filtro |  | |
| `filter.kept.short` | /{text}  {count} | /{text}  {count} |  | |

### Prune screen

The screen that asks before sessions that are gone are marked ended and their queue items moved.

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `prune.title` | Prune the sessions that are gone | Limpar as sessões que sumiram |  | |
| `prune.looking` | looking… | procurando… |  | |
| `prune.working` | working… | trabalhando… |  | |
| `prune.y` | y   mark them ended, and move their queue items to the inbox |   y   marcá-las como encerradas e mover os itens da fila delas para a caixa de entrada |  | |
| `prune.n` | n   mark them ended, and leave the items where they are |   n   marcá-las como encerradas e deixar os itens onde estão |  | |
| `prune.esc` | esc cancel |   esc cancelar |  | |
| `prune.hint` | y yes  n keep items  esc cancel |  y sim  n manter itens  esc cancelar  |  | |
| `prune.hint.busy` | prune |  limpando  |  | |

### Jump

What the dashboard says when it jumps to the terminal of a session, and why it cannot.

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `jump.done` | jumped to {label} | foi para {label} |  | |
| `jump.not_installed` | {name} is not installed | {name} não está instalado |  | |
| `jump.cmd_msg` | {name}: {msg} | {name}: {msg} |  | |
| `jump.cmd_failed` | {name} failed | {name} falhou |  | |
| `jump.nowhere` | not in tmux, cmux, iTerm2 or Terminal: run the dashboard inside one to jump | fora do tmux, cmux, iTerm2 ou Terminal: abra o painel dentro de um deles para ir |  | |
| `jump.no_process` | sitrep does not know this session's process | o sitrep não conhece o processo desta sessão |  | |
| `jump.several` | several terminals are attached to this session | vários terminais estão conectados a esta sessão |  | |
| `jump.nopane` | not in a pane here | não está em nenhum pane aqui |  | |
| `jump.nopane.attach` | not in a pane here; if it runs in the background, open it with: claude attach {id} | não está em nenhum pane aqui; se ela roda em segundo plano, abra-a com: claude attach {id} |  | |
| `jump.nopane.cmux` | not in a pane here; cmux said: {err} | não está em nenhum pane aqui; o cmux disse: {err} |  | |
| `jump.nopane.attach.cmux` | not in a pane here; if it runs in the background, open it with: claude attach {id}; cmux said: {err} | não está em nenhum pane aqui; se ela roda em segundo plano, abra-a com: claude attach {id}; o cmux disse: {err} |  | |
| `jump.macos` | macOS did not let this terminal control {app}: allow it in System Settings > Privacy & Security > Automation | o macOS não deixou este terminal controlar o {app}: permita em Ajustes do Sistema > Privacidade e Segurança > Automação |  | |
| `jump.ask_failed` | could not ask {app}: {err} | não foi possível consultar o {app}: {err} |  | |
| `setting.queue_items` | how many queue items a listing shows | quantos itens da fila uma listagem mostra |  | |
| `setting.status_lines` | which lines of the status line's block show | quais linhas do bloco da linha de status aparecem |  | |
| `setting.highlight_seconds` | how long a session counts as recently active, in seconds (0 turns the highlight off) | por quantos segundos uma sessão conta como recém-ativa (0 desliga o destaque) |  | |
| `setting.highlight_sgr` | the highlight, as terminal SGR codes | o destaque, como códigos SGR do terminal |  | |
| `setting.attn_fade` | how long a session that needs you keeps the needs-you color, in seconds (0 never fades) | por quanto tempo uma sessão que espera você mantém a cor, em segundos (0: nunca esmaece) |  | |
| `setting.debounce` | the seconds between two summaries of a session (0 turns the wait off) | os segundos entre dois resumos de uma sessão (0 tira a espera) |  | |
| `setting.check_updates` | look once a day for a newer release | procurar uma versão mais nova uma vez por dia |  | |
| `setting.theme` | the dashboard's color theme | o tema de cores do painel |  | |
| `setting.colors` | single colors of the theme | cores avulsas do tema |  | |
| `setting.tui_interval` | how often the dashboard refreshes | com que frequência o painel atualiza |  | |
| `setting.tui_readonly` | the dashboard and the color tool have no key that changes state | o painel e a ferramenta de cores não têm nenhuma tecla que mude o estado |  | |
| `setting.tui_bell` | the dashboard rings the bell when a session starts needing you | o painel toca o sino quando uma sessão começa a esperar por você |  | |
| `setting.tui_hints` | the dashboard's bottom row names the keys when it is idle | a linha de baixo do painel nomeia as teclas quando está livre |  | |
| `setting.tui_mouse` | a click in the dashboard selects a row, and the wheel scrolls | um clique no painel escolhe uma linha e a roda rola | Changed in 1.6.4 (the wheel); not reviewed yet. | |
| `setting.tui_splash` | a radar sweeps while the dashboard starts; any key skips it | um radar gira enquanto o painel inicia; qualquer tecla pula | New in 1.6.6; not reviewed yet. | |
| `setting.tui_wheel` | with the mouse on, the most steps a second the wheel makes in the dashboard | com o mouse ligado, o máximo de passos por segundo que a roda dá no painel | New in 1.6.5; not reviewed yet. | |
| `setting.log` | keep a history log of every change (it holds the text of items) | manter um histórico de cada mudança (ele contém o texto dos itens) |  | |
| `setting.log_max` | the most megabytes the history log holds | o máximo de megabytes do histórico |  | |
| `setting.log_days` | the most days an entry of the history log is kept | o máximo de dias que uma entrada do histórico é mantida |  | |
| `setting.queue_nudge` | the hooks tell Claude how many items are queued, so that it asks you before it starts the next | os hooks dizem ao Claude quantos itens estão na fila, para que ele pergunte a você antes de começar o próximo |  | |
| `setting.backup_warn` | say so when the last backup is more than this many days old (0 never says so) | avisar quando o último backup tiver mais que esse número de dias (0 nunca avisa) |  | |
| `setting.lang` | the language of the dashboard's own words | o idioma das palavras próprias do painel |  | |
| `setting.summary_lang` | the language of the three lines of a summary | o idioma das três linhas de um resumo |  | |

### Errors of a refresh and the help bar

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `msg.error` | error: {err} | erro: {err} |  | |
| `msg.error.old` | error: {err} (showing data from {secs}s ago) | erro: {err} (dados de {secs}s atrás) |  | |
| `verb.jump` | jump | ir |  | |
| `help.bar` | keys   any key closes this list |  teclas   qualquer tecla fecha esta lista |  | |
| `help.bar.scroll` | keys   j/k scroll ({a}-{b} of {c})   any other key closes |  teclas   j/k rolar ({a}-{b} de {c})   qualquer outra tecla fecha |  | |

### Words that are not in the lists above

| Key | English | Português do Brasil (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `more.items` | +{n} more | +{n} a mais | | |
| `wall.queue.none` | no queue | sem fila | | |
| `wall.queue.count` | {n} queued | {n} na fila | | |
| `wall.queue.first` | {n} queued: {item} | {n} na fila: {item} | | |
| `colors.none` | (none) | (nenhuma) | | |
| `jump.background` | no terminal shows this background session; open it with: claude attach {id} | esta sessão roda em segundo plano e nenhum terminal a mostra; abra com: claude attach {id} | | |
