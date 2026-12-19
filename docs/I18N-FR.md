# French wording to review (fr, draft)

These are the words that the dashboard shows when `SITREP_LANG=fr` is set (or the locale is French). They are a first draft made by machine, and they need a native reader. For each line, please say if it is right, or write what you would say. The English is on the left, the draft French next to it, and where the text appears after that.

You do not need to read any code. Send the corrections as a list (the key, and the new French), or write them in the last column, and open an issue on GitHub.

## What to look at first

1. **Vous, not tu.** The draft speaks to the user as *vous*. Say if *tu* would suit a developer tool better.

2. **Non-breaking spaces.** Every `:`, `;`, `?`, `!` and `%` has a non-breaking space before it, as French typography wants (`Objectif :`, `inactive ?`). They are written `\u00a0` in `fr.json`.

3. **"File" for the queue** (*file d'attente*): `File :`, `FILE`, `en file`. Is *file* clear on its own, or would *liste* or *tâches* be better?

4. **Feminine agreement with "session".** States and counts agree with *session* (`terminée`, `bloquée`, `actives : 3`, `terminées : 6`), and counts come after a colon so that the number does not change the words.

5. **"Boîte de réception" for the inbox**, shortened to `boîte` where room is tight (`boîte 3`, `i boîte`).

6. **"Mosaïque" for the Wall tab** (a screen of tiles), and **"confier"** for take (keys 1 to 9 put an inbox item at the end of the selected session's queue; *prendre … dans* would read as taking it out).

7. **The labels of a card** are `Objectif :`, `Avancement :`, `Maintenant :`, `File :`, and on narrow screens `Obj. :`, `Avanc. :`, `Mtn :`, `File :` and the one-letter `O :`, `A :`, `M :`, `F :`. `Mtn :` is the short form French people write for *maintenant*.

8. **"inactive ?" for idle?**, and **"au travail"** for working. The session is working but has been quiet for ten minutes, so it may have been interrupted.

9. **Ages stay short and English** (`3m`, `2h`, `5d`): the code writes them, not the catalog.

## The words

The key is only for finding the line in the code. A placeholder such as {n} is a number, and {age} is a short age such as 12s, 3m or 2h; they must stay in the line.

### Tabs

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `tab.cards` | Cards | Cartes | The three tabs at the top left. | |
| `tab.table` | Table | Tableau | The three tabs at the top left. | |
| `tab.wall` | Wall | Mosaïque | The three tabs at the top left. | |

### State words

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `state.working` | working | au travail | The state of a session, in the STATE column and on the cards. The age follows it, as in "en attente 3m". | |
| `state.waiting` | waiting | en attente | The state of a session, in the STATE column and on the cards. The age follows it, as in "en attente 3m". | |
| `state.idle` | idle? | inactive ? | The state of a session, in the STATE column and on the cards. The age follows it, as in "en attente 3m". | |
| `state.ended` | ended | terminée | The state of a session, in the STATE column and on the cards. The age follows it, as in "en attente 3m". | |
| `state.running` | running | active | The state of a session, in the STATE column and on the cards. The age follows it, as in "en attente 3m". | |
| `state.blocked` | blocked | bloquée | The state of a session, in the STATE column and on the cards. The age follows it, as in "en attente 3m". | |

### The top row

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `cluster.need` | ● {n} need you | ● pour vous : {n} | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | actives : {n} | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | terminées : {n} | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | boîte {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | orphelins : {n} (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | sauvegarde : {n} j | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! données vieilles de {age} | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | en attente de sitrep… | Top row, at start: nothing has been read yet. | |
| `splash.loading` | reading your sessions… | lecture de vos sessions… | Under the radar while the dashboard starts. New in 1.6.6; not reviewed yet. | |
| `cluster.demo` | DEMO: made-up sessions | DÉMO : sessions fictives | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | DÉMO | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | x exit | x quitter | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter aller | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s trier | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | S size | S taille | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.move` | hjkl move | hjkl déplacer | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.name` | n name | n nommer | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.filter` | / filter | / filtrer | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.take` | 1-9 take | 1-9 confier | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.show_ended` | . show ended | . voir terminées | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.hide_ended` | . hide ended | . masquer terminées | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.tab` | tab switch | tab changer | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.help` | ? help | ? aide | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |

### The Table tab headings and the sort note

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `col.id` | ID | ID | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.directory` | DIRECTORY | DOSSIER | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.state` | STATE | ÉTAT | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.queue` | QUEUE | FILE | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.ctx` | CTX | CTX | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.now` | NOW | MAINTENANT | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `sort.label` | sort: {name} | tri : {name} | The Table and the Cards say how they are sorted. | |

### The sort names

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `sort.activity` | activity | activité | The ways to sort. | |
| `sort.state` | state | état | The ways to sort. | |
| `sort.directory` | directory | dossier | The ways to sort. | |
| `sort.queue` | queue | file | The ways to sort. | |
| `sort.name` | name | nom | The ways to sort. | |

### The words on a card

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `label.objective` | Objective: | Objectif : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress` | Progress: | Avancement : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now` | Now: | Maintenant : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue` | Queue: | File : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.m` | Obj: | Obj. : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.m` | Prog: | Avanc. : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.m` | Now: | Mtn : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.m` | Queue: | File : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.s` | O: | O : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.s` | P: | A : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.s` | N: | M : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.s` | Q: | F : | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |

### The ? help screen

The `?` key lists the marks, the keys and the tabs. The keys themselves (`gg`, `ctrl+d`, `:q`) stay as they are typed, and only what each one does is translated. A line that ends in `.more` is the second line of the one before it.

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `help.title.marks` | Marks and colors (default theme) |  Repères et couleurs (thème par défaut) | A heading of the help screen. | |
| `help.title.keys` | Keys |  Touches | A heading of the help screen. | |
| `help.title.tabs` | Tabs |  Onglets | A heading of the help screen. | |
| `help.readonly` | This dashboard is read-only. | Ce tableau de bord est en lecture seule. | Last line, when the dashboard is read-only. | |
| `help.m.attn.key` | ┃ ● pink-red | ┃ ● rouge rosé | The marks and colors, with the color name in the first column. | |
| `help.m.attn` | Claude has stopped and the next move is yours, until you reply | Claude s'est arrêté, c'est à vous de jouer (jusqu'à ce que vous répondiez) | The marks and colors, with the color name in the first column. | |
| `help.m.attn.more` | the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays | la barre pâlit après 10 minutes (SITREP_ATTN_FADE) ; le ● reste | The marks and colors, with the color name in the first column. | |
| `help.m.attn.key.role` | ┃ ● needs you | ┃ ● pour vous | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.recent.key.role` | ┃ recent | ┃ récent | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.other.key.role` | ┃ other | ┃ autre | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.snoozed` | snoozed: waiting, but you said it can wait | en sourdine : en attente, mais vous avez indiqué que cela pouvait attendre | The marks and colors, with the color name in the first column. | |
| `help.m.selected` | the selected session: an arrow and a rail down its card | la session choisie : une flèche et un rail le long de sa carte | The marks and colors, with the color name in the first column. | |
| `help.m.recent.key` | ┃ gray | ┃ gris | The marks and colors, with the color name in the first column. | |
| `help.m.recent` | the session changed in the last minute (a · without color) | la session a changé au cours de la dernière minute (un · sans couleur) | The marks and colors, with the color name in the first column. | |
| `help.m.other.key` | ┃ dim gray | ┃ gris foncé | The marks and colors, with the color name in the first column. | |
| `help.m.other` | any other session: the bracket shows where its card is | toute autre session : le crochet montre où est sa carte | The marks and colors, with the color name in the first column. | |
| `help.m.idle` | working, but quiet for 10 minutes: it may have been interrupted | au travail, mais silencieuse depuis 10 minutes : peut-être interrompue | The marks and colors, with the color name in the first column. | |
| `help.m.branch` | a Branch: ⑂ names the session it was forked from, and └ sits under it | une branche : ⑂ nomme la session d’où elle part, et └ se place sous elle | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.move` | move the selection (the ▶ arrow and bar) | déplacer la sélection (la flèche ▶ et la barre) | A key, and what it does. | |
| `help.k.arrows` | the same, as in vi and top | la même chose, comme dans vi et top | A key, and what it does. | |
| `help.k.enter` | jump to its tmux pane or cmux surface | aller à son volet tmux ou à sa surface cmux | A key, and what it does. | |
| `help.k.copy` | copy the id, or its sitrep resume command | copier l'id, ou sa commande sitrep resume | A key, and what it does. | |
| `help.k.branch` | start a Branch of the session in a new tab beside it in tmux, cmux or iTerm2, with a topic if you type one; elsewhere copy the command: sitrep branch | lancer une branche de la session dans un nouvel onglet à côté, dans tmux, cmux ou iTerm2, avec un sujet si vous en tapez un ; sinon copier la commande : sitrep branch | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.resume` | resume an ended session in a new tab | reprendre une session terminée dans un nouvel onglet | New with resume (1.7.1); not reviewed yet. | |
| `help.k.view` | the selected session in full (esc closes; q, i: queues) | la session choisie en entier (esc ferme ; q, i : files) | A key, and what it does. | |
| `help.k.tabs` | switch tab (left and right too) | changer d'onglet (gauche et droite aussi) | A key, and what it does. | |
| `help.k.wall` | on the Wall: the tile left, right, above, below | sur la Mosaïque : la tuile à gauche, à droite, au-dessus, en dessous | A key, and what it does. | |
| `help.k.wall.more` | (left of the first and right of the last: the tab) | (à gauche de la première et à droite de la dernière : l'onglet) | A key, and what it does. | |
| `help.k.take` | take that inbox item into the selected session | confier cet élément de la boîte à la session choisie | A key, and what it does. | |
| `help.k.ended` | show or hide ended sessions | voir ou masquer les sessions terminées | A key, and what it does. | |
| `help.k.sort` | cycle the sort of the sessions (Cards and Wall together, the Table on its own) | changer le tri des sessions (Cartes et Mosaïque ensemble, le Tableau seul) | A key, and what it does. | |
| `help.k.filter` | filter the sessions; enter keeps it, esc clears it | filtrer les sessions ; enter le garde, esc l'efface | A key, and what it does. | |
| `help.k.line` | in a line: move; ctrl+w ctrl+u ctrl+k delete | dans une ligne : déplacer ; ctrl+w ctrl+u ctrl+k effacer | A key, and what it does. | |
| `help.k.queues` | the inbox, or the session's queue; in a queue, the other one | la boîte de réception, ou la file de la session ; dans une file, l'autre | A key, and what it does. | |
| `help.k.edit` | add, edit, remove (asks), move up, down, top | ajouter, modifier, supprimer (demande), monter, descendre, en tête | A key, and what it does. | |
| `help.k.send` | take an inbox item; pin, unpin; m sends it on | confier un élément de la boîte ; épingler, désépingler ; m le transmet | A key, and what it does. | |
| `help.k.name` | name the selected session (an alias); empty clears it | nommer la session choisie (un alias) ; un nom vide l'efface | A key, and what it does. | |
| `help.k.snooze` | snooze it until it changes; z again ends it | la mettre en sourdine jusqu'à ce qu'elle change ; z à nouveau y met fin | A key, and what it does. | |
| `help.k.colors` | choose the colors: a preview, a picker, and a write to sitrep.conf | choisir les couleurs : un aperçu, un sélecteur, puis l'enregistrement dans sitrep.conf | A key, and what it does. | |
| `help.k.prune` | prune the sessions that are gone (asks first) | nettoyer les sessions disparues (demande d'abord) | A key, and what it does. | |
| `help.k.refresh` | refresh now | rafraîchir maintenant | A key, and what it does. | |
| `help.k.help` | this list, from any screen | cette liste, depuis n'importe quel écran | A key, and what it does. | |
| `help.k.quit` | exit the program (esc goes back; ctrl+c works too) | quitter le programme (esc revient en arrière ; ctrl+c marche aussi) | A key, and what it does. | |
| `help.t.cards` | every session as a block: Objective, Progress, Now and the queue | chaque session en bloc : Objectif, Avancement, Maintenant et la file | What each tab shows. | |
| `help.t.table` | one line per session (CTX: context left) | une ligne par session (CTX : contexte restant) | What each tab shows. | |
| `help.t.wall` | the sessions as tiles of one size, many to a screen, those that need you first | les sessions en tuiles de même taille, nombreuses par écran, en premier celles qui vous attendent | What each tab shows. | |

### The color tool (`sitrep colors`, and `C` in the dashboard)

The names of the colors in the list (`accent`, `dim`, `hot`, `attn`, `error`, `snoozed`) are the names that are written in the settings file, so they stay in English; the tool shows them as they are. Everything else around them is translated. Where a line has {path}, {err}, {name} or {saved}, that part is filled in by the program (a file name, a system message) and may be English.

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `colors.too_short` | make the window taller ({rows} rows) to choose colors; esc leaves | agrandissez la fenêtre ({rows} lignes) pour choisir les couleurs ; esc pour sortir |  | |
| `colors.kind.light` | light | clair |  | |
| `colors.kind.dark` | dark | sombre |  | |
| `colors.head` | Colors   theme: {theme}   preview: {tab}, {kind} terminal (tab, t switch) |  Couleurs   thème : {theme}   aperçu : {tab}, terminal {kind} (tab, t changent) |  | |
| `colors.sample_error` | error: a sample error (showing data from 12s ago) | erreur : un exemple d'erreur (données d'il y a 12s) |  | |
| `colors.gallery.head` | Themes   preview: {kind} terminal (t switches) |  Thèmes   aperçu : terminal {kind} (t change) |  | |
| `colors.gallery.footer` | j/k move  enter choose  t light/dark  esc back   ✓ is the theme now |  j/k déplacer  enter choisir  t clair/sombre  esc retour   ✓ est le thème actuel |  | |
| `colors.gallery.accent` | accent |  accent  |  | |
| `colors.gallery.recent` | recent |  récent  |  | |
| `colors.gallery.needs` | ● needs you |  ● pour vous  |  | |
| `colors.gallery.snoozed` | ○ snoozed | ○ sourdine |  | |
| `colors.gallery.dim` | dim | terne |  | |
| `colors.gallery.error` | error |  erreur  |  | |
| `colors.mono` | (mono has no colors) | (mono n'a pas de couleurs) |  | |
| `colors.footer.quit` | quit without writing?  y/n |  quitter sans écrire ?  y/n |  | |
| `colors.footer.write` | y write these lines  n cancel |  y écrire ces lignes  n annuler |  | |
| `colors.footer.edit` | {name} ({kind} terminal): {text}▏{numbers}  h/l hue  j/k light  H/L chroma  enter keeps  esc cancels |  {name} (terminal {kind}) : {text}▏{numbers}  h/l teinte  j/k clarté  H/L chroma  enter garde  esc annule |  | |
| `colors.footer.rows` | j/k move  enter edit  r reset  t light/dark  w write  esc leave  x exit |  j/k déplacer  enter modifier  r rétablir  t clair/sombre  w écrire  esc sortir  x quitter |  | |
| `colors.footer.theme` | j/k move  enter themes  h/l next theme  r reset  t light/dark  w write  esc leave  x exit |  j/k déplacer  enter thèmes  h/l thème suivant  r rétablir  t clair/sombre  w écrire  esc sortir  x quitter |  | |
| `colors.msg.mono` | mono has no colors: pick another theme first | mono n'a pas de couleurs : choisissez d'abord un autre thème |  | |
| `colors.msg.notcolor` | not a color: use #rrggbb or a number from 0 to 255 | pas une couleur : utilisez #rrggbb ou un nombre de 0 à 255 |  | |
| `colors.msg.readonly` | read-only: nothing is written | lecture seule : rien n'est écrit |  | |
| `colors.msg.cannot_read` | cannot read {path}: {err} | impossible de lire {path} : {err} |  | |
| `colors.msg.changed_looking` | the file changed while you looked: check the lines again | le fichier a changé pendant que vous regardiez : vérifiez de nouveau les lignes |  | |
| `colors.msg.no_backup` | nothing written, no backup could be made: {err} | rien d'écrit, aucune sauvegarde n'a pu être faite : {err} |  | |
| `colors.msg.changed_now` | the file changed just now: nothing was written, try again | le fichier vient de changer : rien n'a été écrit, réessayez |  | |
| `colors.msg.not_written` | nothing written: {err} | rien d'écrit : {err} |  | |
| `colors.msg.written_unread` | written, but the file could not be read back to check it ({saved}) | écrit, mais le fichier n'a pas pu être relu pour le vérifier ({saved}) |  | |
| `colors.msg.written_bad` | written, but the file is not as it should be: check it ({saved}) | écrit, mais le fichier n'est pas comme prévu : vérifiez-le ({saved}) |  | |
| `colors.msg.written` | written ({saved}); sitrep dash shows it at its next refresh | écrit ({saved}) ; sitrep dash l'affiche à son prochain rafraîchissement |  | |
| `colors.msg.not_offered` | colors: not on offer here; run sitrep colors | couleurs : non proposées ici ; lancez sitrep colors |  | |
| `colors.saved.empty` | no backup, the file was empty | pas de sauvegarde, le fichier était vide |  | |
| `colors.saved.backup` | backup {name} | sauvegarde {name} |  | |
| `colors.q.title` | Write to {path}: |  Écrire dans {path} : |  | |
| `colors.q.was` | was |    avant   |  | |
| `colors.q.now` | now |    après   |  | |
| `colors.q.slash1` | In a/b: a is for a light terminal, b for a dark one. |  Dans a/b : a vaut pour un terminal clair, b pour un terminal sombre. |  | |
| `colors.q.slash2` | A side you did not set is the theme's own color. |  Un côté que vous n'avez pas réglé prend la couleur du thème. |  | |
| `colors.q.dropped` | {n} later line(s) of the same setting are removed: the first one counts |  Lignes en double du même réglage supprimées : {n} (la première compte) |  | |
| `colors.q.empty` | Everything else stays as it is. The file is empty, so there is nothing to back up. |  Le reste ne change pas. Le fichier est vide, il n'y a donc rien à sauvegarder. |  | |
| `colors.q.backup` | Everything else stays as it is. A backup is made first. |  Le reste ne change pas. Une sauvegarde est faite avant. |  | |
| `colors.q.taller` | … make the window taller to see all of it |  … agrandissez la fenêtre pour tout voir |  | |
| `colors.msg.nothing` | nothing to write: the file already holds this | rien à écrire : le fichier contient déjà cela |  | |

### The inbox and the queue screens, and their questions

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `ask.name` | y/n  name {who} {item}, taking it from {from}, which has ended? | y/n  nommer {who} {item}, en le prenant à {from}, qui est terminée ? |  | |
| `ask.take` | y/n  move inbox item {n} to {to}?  {item} | y/n  déplacer l'élément {n} de la boîte vers {to} ?  {item} |  | |
| `ask.remove` | remove item {n}? | supprimer l'élément {n} ? |  | |
| `ask.move` | move item {n} to {to}? | déplacer l'élément {n} vers {to} ? |  | |
| `ask.resume` | y/n  resume {name} in a new tab? | y/n  reprendre {name} dans un nouvel onglet ? | New with resume (1.7.1); not reviewed yet. | |
| `prompt.branch` | branch of {name} in a new tab beside it (or the command copied); topic, enter starts, esc cancels: {text} | branche de {name} dans un nouvel onglet à côté (ou la commande copiée) ; sujet, Entrée lance, Échap annule : {text} | New in 1.6.3; not reviewed yet. | |
| `prompt.branch.short` | branch of {name}, topic: {text} | branche de {name}, sujet : {text} | New in 1.6.3; not reviewed yet. | |
| `queue.inbox` | Inbox | Boîte de réception |  | |
| `queue.title` | Queue {label} {dir} | File {label} {dir} |  | |
| `queue.gone` | Queue (the session is gone) | File (la session a disparu) |  | |
| `queue.send` | Send item {n} to | Envoyer l'élément {n} à |  | |
| `queue.first` | the first {a} of {b} | les {a} premiers sur {b} |  | |
| `qhint.back` | esc back | esc retour |  | |
| `lhint.save` | enter save | Entrée enregistrer | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.full` | full: {n} characters at most | plein : {n} caractères au plus | First on the line's footer when typed or pasted text did not all fit. New in 1.6.7; not reviewed yet. | |
| `lhint.cancel` | esc cancel | Échap annuler | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.move` | ←→↑↓ move | ←→↑↓ déplacer | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.delete` | ctrl+w ctrl+u ctrl+k delete | ctrl+w ctrl+u ctrl+k effacer | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `qhint.move` | j/k move | j/k déplacer |  | |
| `qhint.readonly` | (read-only) | (lecture seule) |  | |
| `qhint.take` | t take into {target} | t confier à {target} |  | |
| `qhint.add` | o add | o ajouter |  | |
| `qhint.edit` | enter edit | enter modifier |  | |
| `qhint.remove` | dd remove | dd supprimer |  | |
| `qhint.send` | m send | m envoyer |  | |
| `qhint.reorder` | K J T move | K J T déplacer |  | |
| `qhint.session` | q session queue | q file de la session |  | |
| `qhint.notarget` | (no session to take into) | (aucune session à qui le confier) |  | |
| `qhint.pin` | P pin | P épingler |  | |
| `qhint.unpin` | U unpin | U désépingler |  | |
| `qhint.inbox` | i inbox | i boîte |  | |
| `qhint.sendhere` | enter send here | enter envoyer ici |  | |
| `qhint.choose` | j/k choose | j/k choisir |  | |
| `qhint.cancel` | esc cancel | esc annuler |  | |
| `prompt.name` | name for {label}, enter sets, empty clears, esc cancels: {text} | nom pour {label}, enter valide, vide pour effacer, esc annule : {text} |  | |
| `prompt.name.short` | name for {label}: {text} | nom pour {label} : {text} |  | |
| `more` | +{n} more | +{n} de plus |  | |
| `above` | +{n} above | +{n} au-dessus |  | |
| `inbox.title` | Inbox: {count} | Boîte de réception : {count} |  | |
| `inbox.key` | (i) |  (i) |  | |
| `count.empty` | empty | vide |  | |
| `count.items` | one: {n} item / other: {n} items | one: {n} élément / other: {n} éléments |  | |
| `count.sessions` | one: {n} session / other: {n} sessions | one: {n} session / other: {n} sessions |  | |

### Messages: what could not be done, and why

A refusal reads "the action: the reason", for example `supprimer : la file est vide`. The actions (`verb.`) are the first word, and the reasons (`why.`) the second part.

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `verb.take` | take | confier |  | |
| `verb.remove` | remove | supprimer |  | |
| `verb.alias` | alias | nommer |  | |
| `verb.move` | move | déplacer |  | |
| `verb.pin` | pin | épingler |  | |
| `verb.unpin` | unpin | désépingler |  | |
| `verb.add` | add | ajouter |  | |
| `verb.edit` | edit | modifier |  | |
| `verb.queue` | queue | mettre en file |  | |
| `verb.copy` | copy | copier |  | |
| `verb.branch` | branch | brancher | New with Branches (1.6.0); not reviewed yet. | |
| `verb.resume` | resume | reprendre | New with resume (1.7.1); not reviewed yet. | |
| `verb.snooze` | snooze | mettre en sourdine |  | |
| `verb.prune` | prune | nettoyer |  | |
| `msg.refuse` | {verb}: {why} | {verb} : {why} |  | |
| `why.busy` | busy | occupé |  | |
| `why.refreshing` | refreshing | rafraîchissement en cours |  | |
| `why.readonly` | the dashboard is read-only | le tableau de bord est en lecture seule |  | |
| `why.gone` | the session is gone | la session a disparu |  | |
| `why.ended` | {name} has ended | {name} est terminée |  | |
| `why.running` | {name} is running; enter jumps to it | {name} est en cours ; enter y va | New with resume (1.7.1); not reviewed yet. | |
| `why.branch_no_tab` | no tab of {name} was found | aucun onglet de {name} n’a été trouvé | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_path` | the path of sitrep cannot be quoted for every shell | le chemin de sitrep ne peut pas être mis entre guillemets pour tous les shells | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_nowhere` | no terminal here can open a tab | aucun terminal ici ne peut ouvrir d’onglet | New with Branches (1.6.2); not reviewed yet. | |
| `why.branch_no_pane` | {app} opened a window but gave no pane to type into | {app} a ouvert une fenêtre, mais n’a donné aucun volet où taper | New with Branches (1.6.2); not reviewed yet. | |
| `why.resume_no_tab` | no tab of this dashboard was found | l’onglet de ce tableau de bord est introuvable | New with resume (1.7.1); not reviewed yet. | |
| `why.unusual_id` | this session's id looks unusual, so it is left alone | l'id de cette session semble inhabituel, elle est donc laissée de côté |  | |
| `why.queue_changed` | the queue changed | la file a changé |  | |
| `why.sessions_changed` | the sessions changed | les sessions ont changé |  | |
| `why.no_session_selected` | no session is selected | aucune session n'est choisie |  | |
| `why.no_session_to_take` | there is no session to take it into | aucune session à qui le confier |  | |
| `why.inbox_empty` | the inbox is empty | la boîte de réception est vide |  | |
| `why.queue_empty` | the queue is empty | la file est vide |  | |
| `why.not_editable_here` | the item holds a character this line cannot show; change it with sitrep edit | l’élément contient un caractère que cette ligne ne peut pas afficher ; modifiez-le avec sitrep edit | New in 1.6.3; not reviewed yet. | |
| `why.no_inbox_item` | no inbox item {n} | pas d'élément {n} dans la boîte |  | |
| `why.no_other_queue` | there is no other queue to send it to | il n'y a pas d'autre file où l'envoyer |  | |
| `why.first` | already first | déjà le premier |  | |
| `why.last` | already last | déjà le dernier |  | |
| `why.past_shown` | the next place is past the items shown | la position suivante n'est pas affichée |  | |
| `why.nothing_to` | nothing to {verb} | rien à {verb} |  | |
| `why.unchanged` | unchanged | inchangé |  | |
| `why.alias_grammar` | a name is lowercase letters, digits and hyphens, starting with a letter (32 at most) | un nom est fait de minuscules, de chiffres et de tirets, et commence par une lettre (32 caractères au plus) |  | |
| `why.nothing_to_set` | nothing to set | rien à régler |  | |
| `why.alias_running` | {text} is the name of {label}, which is running | {text} est le nom de {label}, qui est active |  | |
| `why.registry` | Claude Code's live-session registry cannot be read | le registre des sessions actives de Claude Code est illisible |  | |
| `why.unusual_copy` | this session's id looks unusual, so it is not copied | l'id de cette session semble inhabituel, il n'est donc pas copié |  | |
| `why.no_snooze` | {name} does not need you, so there is nothing to snooze | {name} n'a pas besoin de vous, il n'y a donc rien à mettre en sourdine |  | |

### Messages: what was done, and what a key does

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `say.t_inbox` | t takes an item out of the inbox: i opens it | t sort un élément de la boîte de réception : i l'ouvre |  | |
| `say.no_pin_inbox` | the inbox has no pinned items: {key} works in a session's queue | la boîte de réception n'a pas d'éléments épinglés : {key} agit dans la file d'une session |  | |
| `say.removed` | removed: {item} | supprimé : {item} |  | |
| `say.nothing_to_prune` | nothing to prune | rien à nettoyer |  | |
| `say.what_id` | session id | id de session |  | |
| `say.what_command` | command | commande |  | |
| `say.copied` | copied the {what}: {text} | copié ({what}) : {text} |  | |
| `say.branch_copied` | copied the command, as {why}: {text} | commande copiée, car {why} : {text} | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_opened` | opened a branch of {name} in a new tab | branche de {name} ouverte dans un nouvel onglet | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_maybe` | {app} took too long to answer, so a tab for the branch of {name} may have opened; look before you try again | {app} a trop tardé à répondre, un onglet pour la branche de {name} est peut-être ouvert ; vérifiez avant de réessayer | New with Branches (1.6.0); not reviewed yet. | |
| `say.resume_opened` | resumed {name} in a new tab | {name} reprise dans un nouvel onglet | New with resume (1.7.1); not reviewed yet. | |
| `say.resume_maybe` | {app} took too long to answer, so a tab resuming {name} may have opened; look before you try again | {app} a trop tardé à répondre, un onglet qui reprend {name} est peut-être ouvert ; vérifiez avant de réessayer | New with resume (1.7.1); not reviewed yet. | |
| `say.crashed` | one: {n} session stopped without ending; sitrep resume --crashed reopens it / other: {n} sessions stopped without ending; sitrep resume --crashed reopens them | one: {n} session s’est arrêtée sans se terminer ; sitrep resume --crashed la rouvre / other: {n} sessions se sont arrêtées sans se terminer ; sitrep resume --crashed les rouvre | New with resume (1.7.2); not reviewed yet. | |
| `say.unbound` | {key} is not bound, ? for help | {key} n'est pas attribuée, ? pour l'aide |  | |
| `say.ended_with` | {who} ended with {items}: p moves them to the inbox | {who} s'est terminée avec {items} : p les met dans la boîte de réception |  | |
| `filter.nomatch` | no session matches the filter | aucune session ne correspond au filtre |  | |
| `filter.ended_hidden` | ({n} ended hidden, press .) |  (terminées masquées : {n}, touche .) |  | |

### The detail view (`v` or space on a session)

The labels down the left (`detail.label.`), what is said after the state (`detail.state.`), the context window line (`detail.ctx.`, where {used} and {window} are token counts such as 80k and 200k, and {age} is a short age such as 2m), and the keys at the bottom (`dhint.`).

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `detail.label.session` | Session | Session |  | |
| `detail.label.message_as` | Agent | Agent | The name Claude Code gives the session among its peers, which SendMessage takes. New in 1.6.3; not reviewed yet. | |
| `detail.label.branch` | Branch of | Branche de | New with Branches (1.6.0); not reviewed yet. | |
| `detail.label.directory` | Directory | Dossier |  | |
| `detail.label.state` | State | État |  | |
| `detail.label.process` | Process | Processus |  | |
| `detail.label.quiet` | Quiet | Silence |  | |
| `detail.label.context` | Context | Contexte |  | |
| `detail.label.pinned` | Pinned | Épinglé |  | |
| `detail.label.objective` | Objective | Objectif |  | |
| `detail.label.progress` | Progress | Avancement |  | |
| `detail.label.now` | Now | Maintenant |  | |
| `detail.label.queue` | Queue | File |  | |
| `detail.state.dialog` | (waiting at a permission dialog) | (bloquée sur une demande d'autorisation) |  | |
| `detail.state.you` | (waiting for you) | (vous attend) |  | |
| `detail.state.snoozed` | (snoozed until it changes) | (en sourdine jusqu'à ce qu'elle change) |  | |
| `detail.proc.unknown` | not known here | inconnu ici |  | |
| `detail.proc.pid` | pid {n} | pid {n} |  | |
| `detail.pinned` | yes: the Objective is kept as set | oui : l'Objectif reste tel qu'il a été fixé |  | |
| `detail.queue.some` | {n} items, the first {m} shown | {n} éléments, {m} affichés |  | |
| `detail.ctx.text` | {used} / {window} tokens  ({pct}% used, {left}% left) | {used} / {window} jetons  ({pct} % utilisés, {left} % restants) |  | |
| `detail.ctx.now` | seen now |   vu à l'instant |  | |
| `detail.ctx.ago` | seen {age} ago |   vu il y a {age} |  | |
| `detail.ctx.none` | not reported yet (the status line records it) | pas encore signalé (la ligne d'état l'enregistre) |  | |
| `dhint.back` | esc back | esc retour |  | |
| `dhint.session` | h/l session | h/l session |  | |
| `dhint.jump` | enter jump | enter aller |  | |
| `dhint.snooze` | z snooze | z sourdine |  | |
| `dhint.queue` | q queue | q file |  | |
| `dhint.scroll` | j/k scroll | j/k défiler |  | |
| `dhint.ends` | gg/G ends | gg/G début/fin |  | |
| `dhint.copy` | y copy id | y copier l'id |  | |
| `dhint.branch` | b branch | b branche | New with Branches (1.6.0); not reviewed yet. | |
| `dhint.resume` | R resume | R reprendre | New with resume (1.7.1); not reviewed yet. | |
| `dhint.lines` | lines {a}-{b} of {c} | lignes {a}-{b} sur {c} |  | |

### Sizes (the S key)

How much each session shows on the Cards (full, medium, short, compact) and the size of a tile on the Wall (standard, roomy, compact). A note `size: …` appears above the list when a size was chosen.

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `size.label` | size: {name} | taille : {name} |  | |
| `size.full` | full | complète |  | |
| `size.medium` | medium | moyenne |  | |
| `size.short` | short | courte |  | |
| `size.compact` | compact | compacte |  | |
| `size.standard` | standard | standard |  | |
| `size.roomy` | roomy | large |  | |
| `say.table_no_size` | the Table has no size | le Tableau n'a pas de taille |  | |
| `help.k.size` | size: how much each session shows on the Cards (full, medium, short, compact), or the Wall's tile size | taille : ce que chaque session montre sur les Cartes (complète, moyenne, courte, compacte), ou la taille des tuiles |  | |

### The answers of the commands

The line that appears at the bottom of the dashboard after you snooze, add, move, rename and so on. {label} is the name or short id of a session, {n} a number, {text} and {item} text of the user's own.

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `cmd.queued` | queued on {label} (now {n}) | ajouté à la file de {label} ({n} en tout) |  | |
| `cmd.item` | item {n} on {label}: {text} | élément {n} de {label} : {text} |  | |
| `cmd.moved` | moved to {label}: {item} | déplacé vers {label} : {item} |  | |
| `cmd.pinned` | objective set on {label} | objectif de {label} fixé |  | |
| `cmd.unpinned` | objective on {label} will be summarized again | l'objectif de {label} sera de nouveau résumé |  | |
| `cmd.alias.set` | {label} is now called {name} | {label} s'appelle maintenant {name} |  | |
| `cmd.alias.same` | {label} is already called {name} | {label} s'appelle déjà {name} |  | |
| `cmd.alias.taken` | {label} is now called {name}, taken from {from}, which has ended | {label} s'appelle maintenant {name}, pris à {from}, qui est terminée |  | |
| `cmd.alias.off` | {label} is no longer called {old} | {label} ne s'appelle plus {old} |  | |
| `cmd.alias.none` | {label} has no alias | {label} n'a pas d'alias |  | |
| `cmd.snoozed` | snoozed {label} until it changes | {label} en sourdine jusqu'à ce qu'elle change |  | |
| `cmd.unsnoozed` | {label} is no longer snoozed | {label} n'est plus en sourdine |  | |
| `cmd.prune.would_mark` | would mark {who} ended | marquerait {who} comme terminée |  | |
| `cmd.prune.marked` | marked {who} ended | {who} marquée comme terminée |  | |
| `cmd.prune.would_ask` | would ask: move {n} item(s) from {who} to the inbox | demanderait : déplacer {n} élément(s) de {who} vers la boîte de réception |  | |
| `cmd.prune.kept` | kept {n} item(s) on {who} | {n} élément(s) gardé(s) dans la file de {who} |  | |
| `cmd.prune.would_total` | would mark {marked} ended, would ask about {asked} item(s) | marquerait {marked} session(s) comme terminée(s), poserait la question pour {asked} élément(s) |  | |
| `cmd.prune.total` | {marked} marked ended, {moved} item(s) moved to the inbox | {marked} session(s) marquée(s) terminée(s), {moved} élément(s) déplacé(s) vers la boîte de réception |  | |

### The status line under the prompt (what Claude Code shows below your input)

The lines of Objective, Progress and Now use the labels `label.objective`, `label.progress` and `label.now` from the card section above. Where the line has {name} it is the short id of the session, {count} is the number of queue items, {next} the first item, and {inbox} the inbox count.

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `status.objective_unset` | Objective: (set on your first prompt) | Objectif : (fixé à votre premier prompt) |  | |
| `status.queue` | Queue [id {name}]: {count} | File [id {name}] : {count} |  | |
| `status.queue.next` | Queue [id {name}]: {count}, next: {next} | File [id {name}] : {count}, suivant : {next} |  | |
| `status.queue.inbox` | Queue [id {name}]: {count}  Inbox: {inbox} | File [id {name}] : {count}  Boîte : {inbox} |  | |
| `status.queue.next.inbox` | Queue [id {name}]: {count}, next: {next}  Inbox: {inbox} | File [id {name}] : {count}, suivant : {next}  Boîte : {inbox} |  | |
| `status.update` | Update: sitrep {latest} is out (you have {current}); see the README, Updating | Mise à jour : sitrep {latest} est sorti (vous avez {current}) ; voir le README, section Updating |  | |
| `status.backup` | one: Backup: the last one was {n} day ago (sitrep backup) / other: Backup: the last one was {n} days ago (sitrep backup) | one: Sauvegarde : la dernière remonte à {n} jour (sitrep backup) / other: Sauvegarde : la dernière remonte à {n} jours (sitrep backup) |  | |

### The filter

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `filter.count` | ({a} of {b}) | ({a} sur {b}) |  | |
| `filter.typing` | filter, enter keeps, esc cancels, ctrl+u clears: {text}  {count} | filtre, enter garde, esc annule, ctrl+u efface : {text}  {count} |  | |
| `filter.typing.short` | filter, esc cancels: {text}  {count} | filtre, esc annule : {text}  {count} |  | |
| `filter.typing.min` | /{text}  {count} | /{text}  {count} |  | |
| `filter.kept` | /{text}  {count}  esc clears the filter | /{text}  {count}  esc efface le filtre |  | |
| `filter.kept.short` | /{text}  {count} | /{text}  {count} |  | |

### Prune screen

The screen that asks before sessions that are gone are marked ended and their queue items moved.

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `prune.title` | Prune the sessions that are gone | Nettoyer les sessions disparues |  | |
| `prune.looking` | looking… | recherche… |  | |
| `prune.working` | working… | en cours… |  | |
| `prune.y` | y   mark them ended, and move their queue items to the inbox |   y   les marquer terminées, et mettre les éléments de leur file dans la boîte de réception |  | |
| `prune.n` | n   mark them ended, and leave the items where they are |   n   les marquer terminées, et laisser les éléments où ils sont |  | |
| `prune.esc` | esc cancel |   esc annuler |  | |
| `prune.hint` | y yes  n keep items  esc cancel |  y oui  n garder les éléments  esc annuler  |  | |
| `prune.hint.busy` | prune |  nettoyage  |  | |

### Jump

What the dashboard says when it jumps to the terminal of a session, and why it cannot.

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `jump.done` | jumped to {label} | passé à {label} |  | |
| `jump.not_installed` | {name} is not installed | {name} n'est pas installé |  | |
| `jump.cmd_msg` | {name}: {msg} | {name} : {msg} |  | |
| `jump.cmd_failed` | {name} failed | {name} a échoué |  | |
| `jump.nowhere` | not in tmux, cmux, iTerm2 or Terminal: run the dashboard inside one to jump | pas dans tmux, cmux, iTerm2 ou Terminal : lancez le tableau de bord dans l'un d'eux pour y aller |  | |
| `jump.no_process` | sitrep does not know this session's process | sitrep ne connaît pas le processus de cette session |  | |
| `jump.several` | several terminals are attached to this session | plusieurs terminaux sont attachés à cette session |  | |
| `jump.nopane` | not in a pane here | n'est dans aucun volet ici |  | |
| `jump.nopane.attach` | not in a pane here; if it runs in the background, open it with: claude attach {id} | n'est dans aucun volet ici ; si elle tourne en arrière-plan, ouvrez-la avec : claude attach {id} |  | |
| `jump.nopane.cmux` | not in a pane here; cmux said: {err} | n'est dans aucun volet ici ; cmux a dit : {err} |  | |
| `jump.nopane.attach.cmux` | not in a pane here; if it runs in the background, open it with: claude attach {id}; cmux said: {err} | n'est dans aucun volet ici ; si elle tourne en arrière-plan, ouvrez-la avec : claude attach {id} ; cmux a dit : {err} |  | |
| `jump.macos` | macOS did not let this terminal control {app}: allow it in System Settings > Privacy & Security > Automation | macOS n'a pas permis à ce terminal de piloter {app} : autorisez-le dans Réglages Système > Confidentialité et sécurité > Automatisation |  | |
| `jump.ask_failed` | could not ask {app}: {err} | impossible d'interroger {app} : {err} |  | |
| `setting.queue_items` | how many queue items a listing shows | le nombre d'éléments de file affichés dans une liste |  | |
| `setting.status_lines` | which lines of the status line's block show | quelles lignes du bloc de la ligne d'état s'affichent |  | |
| `setting.highlight_seconds` | how long a session counts as recently active, in seconds (0 turns the highlight off) | combien de temps une session compte comme récemment active, en secondes (0 désactive la mise en évidence) |  | |
| `setting.highlight_sgr` | the highlight, as terminal SGR codes | la mise en évidence, en codes SGR du terminal |  | |
| `setting.attn_fade` | how long a session that needs you keeps the needs-you color, in seconds (0 never fades) | combien de temps une session qui vous attend garde sa couleur, en secondes (0 ne pâlit jamais) |  | |
| `setting.debounce` | the seconds between two summaries of a session (0 turns the wait off) | le délai en secondes entre deux résumés d'une session (0 supprime le délai) |  | |
| `setting.check_updates` | look once a day for a newer release | chercher une version plus récente une fois par jour |  | |
| `setting.theme` | the dashboard's color theme | le thème de couleurs du tableau de bord |  | |
| `setting.colors` | single colors of the theme | des couleurs du thème remplacées une à une |  | |
| `setting.tui_interval` | how often the dashboard refreshes | la fréquence de rafraîchissement du tableau de bord |  | |
| `setting.tui_readonly` | the dashboard and the color tool have no key that changes state | le tableau de bord et l'outil de couleurs n'ont aucune touche qui change l'état |  | |
| `setting.tui_bell` | the dashboard rings the bell when a session starts needing you | le tableau de bord sonne quand une session commence à vous attendre |  | |
| `setting.tui_hints` | the dashboard's bottom row names the keys when it is idle | la dernière ligne du tableau de bord nomme les touches quand elle est libre |  | |
| `setting.tui_mouse` | a click in the dashboard selects a row, and the wheel scrolls | un clic dans le tableau de bord choisit une ligne, la molette fait défiler | Changed in 1.6.4 (the wheel); not reviewed yet. | |
| `setting.tui_splash` | a radar sweeps while the dashboard starts; any key skips it | un radar tourne pendant le démarrage du tableau de bord ; toute touche le passe | New in 1.6.6; not reviewed yet. | |
| `setting.tui_wheel` | with the mouse on, the most steps a second the wheel makes in the dashboard | avec la souris activée, le nombre maximal de pas par seconde de la molette dans le tableau de bord | New in 1.6.5; not reviewed yet. | |
| `setting.log` | keep a history log of every change (it holds the text of items) | tenir un journal de chaque changement (il contient le texte des éléments) |  | |
| `setting.log_max` | the most megabytes the history log holds | le nombre maximal de mégaoctets du journal |  | |
| `setting.log_days` | the most days an entry of the history log is kept | le nombre maximal de jours qu'une entrée du journal est gardée |  | |
| `setting.queue_nudge` | the hooks tell Claude how many items are queued, so that it asks you before it starts the next | les hooks disent à Claude combien d'éléments sont en file, pour qu'il vous demande avant de commencer le suivant |  | |
| `setting.backup_warn` | say so when the last backup is more than this many days old (0 never says so) | le signaler quand la dernière sauvegarde date de plus de ce nombre de jours (0 ne le signale jamais) |  | |
| `setting.lang` | the language of the dashboard's own words | la langue des mots propres au tableau de bord |  | |
| `setting.summary_lang` | the language of the three lines of a summary | la langue des trois lignes d'un résumé |  | |

### Errors of a refresh and the help bar

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `msg.error` | error: {err} | erreur : {err} |  | |
| `msg.error.old` | error: {err} (showing data from {secs}s ago) | erreur : {err} (données d'il y a {secs}s) |  | |
| `verb.jump` | jump | aller |  | |
| `help.bar` | keys   any key closes this list |  touches   n'importe quelle touche ferme cette liste |  | |
| `help.bar.scroll` | keys   j/k scroll ({a}-{b} of {c})   any other key closes |  touches   j/k défiler ({a}-{b} sur {c})   toute autre touche ferme |  | |

### Words that are not in the lists above

| Key | English | Français (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `more.items` | +{n} more | +{n} de plus | | |
| `wall.queue.none` | no queue | pas de file | | |
| `wall.queue.count` | {n} queued | {n} en file | | |
| `wall.queue.first` | {n} queued: {item} | {n} en file : {item} | | |
| `colors.none` | (none) | (aucune) | | |
| `jump.background` | no terminal shows this background session; open it with: claude attach {id} | aucun terminal n'affiche cette session d'arrière-plan ; ouvrez-la avec : claude attach {id} | | |
