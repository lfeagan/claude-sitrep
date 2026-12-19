# Korean wording to review (ko, draft)

These are the words that the dashboard shows when `SITREP_LANG=ko` is set (or the locale is `ko_KR`). They are a first draft made by machine, and they need a native reader. For each line, please say if it is right, or write what you would say. The English is on the left, the draft Korean next to it, and where the text appears after that.

You do not need to read any code. Send the corrections as a list (the key, and the new Korean), or write them in the last column, and open an issue on GitHub.

## What to look at first

1. **No particle after a name or a value.** A placeholder such as `{label}`, `{name}` or `{to}` is filled in when the program runs, so the draft cannot know whether 이/가, 을/를, 은/는 or (으)로 fits after it. Those lines put a colon or a particle that does not change (에, 의, 에서) after the placeholder, or move it to the end: `종료됨: {name}`, `{label}의 이름: 이제 {name}`, `{n}번 항목을 {to} 대기열로 옮길까요?`. Say where a line reads stiff, and how you would write it without a particle after the placeholder.

2. **The speech level.** States and messages end in a noun form (`삭제함`, `바뀜`, `읽기 전용임`), the hints at the bottom are nouns (`이동`, `정렬`), questions are polite (`삭제할까요?`), and a line that asks the user to do something is polite too (`고르세요`). Say if the noun forms read too terse.

3. **Native words where Korean software has one, loanwords where it does not.** `대기열` for the queue (as in 인쇄 대기열), `받은 편지함` for the inbox (as in Gmail and Outlook), and the loanwords `세션`, `토큰`, `컨텍스트` and `프롬프트`. Would `큐` be clearer than `대기열` to a developer? A first review suggested `수신함` (as in Notion) for the inbox, which is about half as wide; say which you prefer.

4. **"권한 대기" for blocked.** A session is blocked only while it waits at a permission dialog, so the draft says that and not `차단됨`, which reads as refused.

5. **"응답 필요" for needs you**, in the top row (`● 응답 필요 1`) and in the help.

6. **"타일" for the Wall tab** (a screen of tiles), **"가져오기"** for take (keys 1 to 9 put an inbox item at the end of the selected session's queue), **"미루기"** for snooze, **"점프"** for jump (`바로 가기` reads as a shortcut icon), and **"고정" and "고정 해제"** for pin and unpin.

7. **The labels of a card** are `목표:`, `진행:`, `현재:`, `대기열:` at every size, except that the narrowest cards write `큐:` (`대기:` would read as the waiting state).

8. **Counts use 개** (`항목 3개`, `세션 2개`), and Korean has no plural, so there is one text for every number.

9. **Ages stay short and English** (`3m`, `2h`, `5d`): the code writes them, not the catalog.

10. **The keys are Latin letters.** In Hangul input mode a key such as `q` sends `ㅂ`, which the dashboard does not know yet: switch to English input (한/영) to use it.

## The words

The key is only for finding the line in the code. A placeholder such as {n} is a number, and {age} is a short age such as 12s, 3m or 2h; they must stay in the line.

### Tabs

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `tab.cards` | Cards | 카드 | The three tabs at the top left. | |
| `tab.table` | Table | 표 | The three tabs at the top left. | |
| `tab.wall` | Wall | 타일 | The three tabs at the top left. | |

### State words

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `state.working` | working | 작업 중 | The state of a session, in the STATE column and on the cards. The age follows it, as in "대기 중 3m". | |
| `state.waiting` | waiting | 대기 중 | The state of a session, in the STATE column and on the cards. The age follows it, as in "대기 중 3m". | |
| `state.idle` | idle? | 유휴? | The state of a session, in the STATE column and on the cards. The age follows it, as in "대기 중 3m". | |
| `state.ended` | ended | 종료 | The state of a session, in the STATE column and on the cards. The age follows it, as in "대기 중 3m". | |
| `state.running` | running | 실행 중 | The state of a session, in the STATE column and on the cards. The age follows it, as in "대기 중 3m". | |
| `state.blocked` | blocked | 권한 대기 | The state of a session, in the STATE column and on the cards. The age follows it, as in "대기 중 3m". | |

### The top row

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `cluster.need` | ● {n} need you | ● 응답 필요 {n} | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | 실행 중 {n} | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | 종료 {n} | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | 받은 편지함 {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | 남은 항목 {n}개 (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | 백업 {n}일 전 | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! {age} 전 데이터 | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | sitrep을 기다리는 중… | Top row, at start: nothing has been read yet. | |
| `splash.loading` | reading your sessions… | 세션을 읽는 중… | Under the radar while the dashboard starts. New in 1.6.6; not reviewed yet. | |
| `cluster.demo` | DEMO: made-up sessions | 데모: 가상의 세션 | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | 데모 | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | x exit | x 종료 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter 점프 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s 정렬 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | S size | S 크기 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.move` | hjkl move | hjkl 이동 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.name` | n name | n 이름 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.filter` | / filter | / 필터 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.take` | 1-9 take | 1-9 가져오기 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.show_ended` | . show ended | . 종료 세션 보기 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.hide_ended` | . hide ended | . 종료 세션 숨기기 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.tab` | tab switch | tab 전환 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.help` | ? help | ? 도움말 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |

### The Table tab headings and the sort note

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `col.id` | ID | ID | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.directory` | DIRECTORY | 디렉터리 | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.state` | STATE | 상태 | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.queue` | QUEUE | 대기열 | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.ctx` | CTX | CTX | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.now` | NOW | 현재 | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `sort.label` | sort: {name} | 정렬: {name} | The Table and the Cards say how they are sorted. | |

### The sort names

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `sort.activity` | activity | 활동 | The ways to sort. | |
| `sort.state` | state | 상태 | The ways to sort. | |
| `sort.directory` | directory | 디렉터리 | The ways to sort. | |
| `sort.queue` | queue | 대기열 | The ways to sort. | |
| `sort.name` | name | 이름 | The ways to sort. | |

### The words on a card

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `label.objective` | Objective: | 목표: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress` | Progress: | 진행: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now` | Now: | 현재: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue` | Queue: | 대기열: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.m` | Obj: | 목표: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.m` | Prog: | 진행: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.m` | Now: | 현재: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.m` | Queue: | 대기열: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.s` | O: | 목표: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.s` | P: | 진행: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.s` | N: | 현재: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.s` | Q: | 큐: | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |

### The ? help screen

The `?` key lists the marks, the keys and the tabs. The keys themselves (`gg`, `ctrl+d`, `:q`) stay as they are typed, and only what each one does is translated. A line that ends in `.more` is the second line of the one before it.

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `help.title.marks` | Marks and colors (default theme) |  표시와 색 (기본 테마) | A heading of the help screen. | |
| `help.title.keys` | Keys |  키 | A heading of the help screen. | |
| `help.title.tabs` | Tabs |  탭 | A heading of the help screen. | |
| `help.readonly` | This dashboard is read-only. | 이 대시보드는 읽기 전용입니다. | Last line, when the dashboard is read-only. | |
| `help.m.attn.key` | ┃ ● pink-red | ┃ ● 분홍빛 빨강 | The marks and colors, with the color name in the first column. | |
| `help.m.attn` | Claude has stopped and the next move is yours, until you reply | Claude가 멈춤: 답할 때까지 내 차례 | The marks and colors, with the color name in the first column. | |
| `help.m.attn.more` | the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays | 10분이 지나면 막대가 옅어짐 (SITREP_ATTN_FADE); ●는 남음 | The marks and colors, with the color name in the first column. | |
| `help.m.attn.key.role` | ┃ ● needs you | ┃ ● 응답 필요 | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.recent.key.role` | ┃ recent | ┃ 최근 | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.other.key.role` | ┃ other | ┃ 기타 | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.snoozed` | snoozed: waiting, but you said it can wait | 미룸: 대기 중이지만, 기다려도 된다고 정함 | The marks and colors, with the color name in the first column. | |
| `help.m.selected` | the selected session: an arrow and a rail down its card | 선택한 세션: 화살표와, 카드를 따라 내려가는 막대 | The marks and colors, with the color name in the first column. | |
| `help.m.recent.key` | ┃ gray | ┃ 회색 | The marks and colors, with the color name in the first column. | |
| `help.m.recent` | the session changed in the last minute (a · without color) | 최근 1분 안에 바뀐 세션 (색이 없으면 ·) | The marks and colors, with the color name in the first column. | |
| `help.m.other.key` | ┃ dim gray | ┃ 어두운 회색 | The marks and colors, with the color name in the first column. | |
| `help.m.other` | any other session: the bracket shows where its card is | 그 밖의 세션: 괄호가 카드의 위치를 보여 줌 | The marks and colors, with the color name in the first column. | |
| `help.m.idle` | working, but quiet for 10 minutes: it may have been interrupted | 작업 중이지만 10분째 조용함: 중단되었을 수 있음 | The marks and colors, with the color name in the first column. | |
| `help.m.branch` | a Branch: ⑂ names the session it was forked from, and └ sits under it | 분기: ⑂ 뒤는 분기한 원래 세션, └ 는 그 아래에 표시 | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.move` | move the selection (the ▶ arrow and bar) | 선택 이동 (▶ 화살표와 막대) | A key, and what it does. | |
| `help.k.arrows` | the same, as in vi and top | 같은 기능, vi나 top처럼 | A key, and what it does. | |
| `help.k.enter` | jump to its tmux pane or cmux surface | 그 세션의 tmux pane이나 cmux surface로 점프 | A key, and what it does. | |
| `help.k.copy` | copy the id, or its sitrep resume command | ID 또는 sitrep resume 명령 복사 | A key, and what it does. | |
| `help.k.branch` | start a Branch of the session in a new tab beside it in tmux, cmux or iTerm2, with a topic if you type one; elsewhere copy the command: sitrep branch | tmux, cmux, iTerm2에서 세션의 분기를 옆의 새 탭에서 시작 (입력하면 주제 포함); 그 밖에는 명령 복사: sitrep branch | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.resume` | resume an ended session in a new tab | 종료된 세션을 새 탭에서 재개 | New with resume (1.7.1); not reviewed yet. | |
| `help.k.view` | the selected session in full (esc closes; q, i: queues) | 선택한 세션 전체 보기 (esc로 닫기; q, i: 대기열) | A key, and what it does. | |
| `help.k.tabs` | switch tab (left and right too) | 탭 전환 (왼쪽, 오른쪽 키도 가능) | A key, and what it does. | |
| `help.k.wall` | on the Wall: the tile left, right, above, below | 타일 화면에서: 왼쪽, 오른쪽, 위, 아래 타일로 | A key, and what it does. | |
| `help.k.wall.more` | (left of the first and right of the last: the tab) | (첫 타일의 왼쪽과 마지막 타일의 오른쪽: 탭 전환) | A key, and what it does. | |
| `help.k.take` | take that inbox item into the selected session | 받은 편지함의 그 항목을 선택한 세션으로 가져오기 | A key, and what it does. | |
| `help.k.ended` | show or hide ended sessions | 종료된 세션 표시 또는 숨김 | A key, and what it does. | |
| `help.k.sort` | cycle the sort of the sessions (Cards and Wall together, the Table on its own) | 세션 정렬 순서 바꾸기 (카드와 타일은 함께, 표는 따로) | A key, and what it does. | |
| `help.k.filter` | filter the sessions; enter keeps it, esc clears it | 세션 필터; enter로 유지, esc로 해제 | A key, and what it does. | |
| `help.k.line` | in a line: move; ctrl+w ctrl+u ctrl+k delete | 줄 안에서: 이동; ctrl+w ctrl+u ctrl+k 삭제 | A key, and what it does. | |
| `help.k.queues` | the inbox, or the session's queue; in a queue, the other one | 받은 편지함, 또는 세션의 대기열; 대기열 안에서는 다른 쪽으로 | A key, and what it does. | |
| `help.k.edit` | add, edit, remove (asks), move up, down, top | 추가, 편집, 삭제 (먼저 물어봄), 위로, 아래로, 맨 위로 | A key, and what it does. | |
| `help.k.send` | take an inbox item; pin, unpin; m sends it on | 받은 편지함 항목 가져오기; 고정, 고정 해제; m으로 다른 대기열에 보내기 | A key, and what it does. | |
| `help.k.name` | name the selected session (an alias); empty clears it | 선택한 세션에 이름(별칭) 붙이기; 비우면 해제 | A key, and what it does. | |
| `help.k.snooze` | snooze it until it changes; z again ends it | 바뀔 때까지 미루기; z를 다시 누르면 해제 | A key, and what it does. | |
| `help.k.colors` | choose the colors: a preview, a picker, and a write to sitrep.conf | 색 고르기: 미리 보기, 선택기, sitrep.conf에 쓰기 | A key, and what it does. | |
| `help.k.prune` | prune the sessions that are gone (asks first) | 사라진 세션 정리 (먼저 물어봄) | A key, and what it does. | |
| `help.k.refresh` | refresh now | 지금 새로 고침 | A key, and what it does. | |
| `help.k.help` | this list, from any screen | 이 목록, 어느 화면에서나 | A key, and what it does. | |
| `help.k.quit` | exit the program (esc goes back; ctrl+c works too) | 프로그램 종료 (esc는 뒤로; ctrl+c도 가능) | A key, and what it does. | |
| `help.t.cards` | every session as a block: Objective, Progress, Now and the queue | 세션마다 한 덩어리: 목표, 진행, 현재, 대기열 | What each tab shows. | |
| `help.t.table` | one line per session (CTX: context left) | 세션마다 한 줄 (CTX: 남은 컨텍스트) | What each tab shows. | |
| `help.t.wall` | the sessions as tiles of one size, many to a screen, those that need you first | 같은 크기의 타일로 세션을 한 화면에 여럿, 응답이 필요한 세션이 먼저 | What each tab shows. | |

### The color tool (`sitrep colors`, and `C` in the dashboard)

The names of the colors in the list (`accent`, `dim`, `hot`, `attn`, `error`, `snoozed`) are the names that are written in the settings file, so they stay in English; the tool shows them as they are. Everything else around them is translated. Where a line has {path}, {err}, {name} or {saved}, that part is filled in by the program (a file name, a system message) and may be English.

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `colors.too_short` | make the window taller ({rows} rows) to choose colors; esc leaves | 색을 고르려면 창을 더 높게 ({rows}줄); esc로 나가기 |  | |
| `colors.kind.light` | light | 밝은 |  | |
| `colors.kind.dark` | dark | 어두운 |  | |
| `colors.head` | Colors   theme: {theme}   preview: {tab}, {kind} terminal (tab, t switch) |  색   테마: {theme}   미리 보기: {tab}, {kind} 터미널 (tab, t로 전환) |  | |
| `colors.sample_error` | error: a sample error (showing data from 12s ago) | 오류: 예시 오류 (12초 전 데이터 표시 중) |  | |
| `colors.gallery.head` | Themes   preview: {kind} terminal (t switches) |  테마   미리 보기: {kind} 터미널 (t로 전환) |  | |
| `colors.gallery.footer` | j/k move  enter choose  t light/dark  esc back   ✓ is the theme now |  j/k 이동  enter 선택  t 밝게/어둡게  esc 뒤로   ✓ 현재 테마 |  | |
| `colors.gallery.accent` | accent |  강조  |  | |
| `colors.gallery.recent` | recent |  최근  |  | |
| `colors.gallery.needs` | ● needs you |  ● 응답 필요  |  | |
| `colors.gallery.snoozed` | ○ snoozed | ○ 미룸 |  | |
| `colors.gallery.dim` | dim | 흐림 |  | |
| `colors.gallery.error` | error |  오류  |  | |
| `colors.mono` | (mono has no colors) | (mono에는 색이 없음) |  | |
| `colors.footer.quit` | quit without writing?  y/n |  저장하지 않고 끝낼까요?  y/n |  | |
| `colors.footer.write` | y write these lines  n cancel |  y 이 줄 쓰기  n 취소 |  | |
| `colors.footer.edit` | {name} ({kind} terminal): {text}▏{numbers}  h/l hue  j/k light  H/L chroma  enter keeps  esc cancels |  {name} ({kind} 터미널): {text}▏{numbers}  h/l 색상  j/k 명도  H/L 채도  enter 유지  esc 취소 |  | |
| `colors.footer.rows` | j/k move  enter edit  r reset  t light/dark  w write  esc leave  x exit |  j/k 이동  enter 편집  r 초기화  t 밝게/어둡게  w 쓰기  esc 뒤로  x 종료 |  | |
| `colors.footer.theme` | j/k move  enter themes  h/l next theme  r reset  t light/dark  w write  esc leave  x exit |  j/k 이동  enter 테마 목록  h/l 다음 테마  r 초기화  t 밝게/어둡게  w 쓰기  esc 뒤로  x 종료 |  | |
| `colors.msg.mono` | mono has no colors: pick another theme first | mono에는 색이 없음: 먼저 다른 테마를 고르세요 |  | |
| `colors.msg.notcolor` | not a color: use #rrggbb or a number from 0 to 255 | 색이 아님: #rrggbb 또는 0에서 255 사이의 숫자를 쓰세요 |  | |
| `colors.msg.readonly` | read-only: nothing is written | 읽기 전용: 아무것도 저장하지 않음 |  | |
| `colors.msg.cannot_read` | cannot read {path}: {err} | 읽을 수 없음: {path}: {err} |  | |
| `colors.msg.changed_looking` | the file changed while you looked: check the lines again | 보는 동안 파일이 바뀜: 줄을 다시 확인하세요 |  | |
| `colors.msg.no_backup` | nothing written, no backup could be made: {err} | 저장하지 않음, 백업을 만들 수 없음: {err} |  | |
| `colors.msg.changed_now` | the file changed just now: nothing was written, try again | 파일이 방금 바뀜: 저장하지 않았으니 다시 시도하세요 |  | |
| `colors.msg.not_written` | nothing written: {err} | 저장하지 않음: {err} |  | |
| `colors.msg.written_unread` | written, but the file could not be read back to check it ({saved}) | 저장했지만, 확인하려고 파일을 다시 읽을 수 없음 ({saved}) |  | |
| `colors.msg.written_bad` | written, but the file is not as it should be: check it ({saved}) | 저장했지만, 파일 내용이 예상과 다름: 확인하세요 ({saved}) |  | |
| `colors.msg.written` | written ({saved}); sitrep dash shows it at its next refresh | 저장함 ({saved}); sitrep dash가 다음 새로 고침 때 반영함 |  | |
| `colors.msg.not_offered` | colors: not on offer here; run sitrep colors | 색: 여기서는 쓸 수 없음; sitrep colors를 실행하세요 |  | |
| `colors.saved.empty` | no backup, the file was empty | 백업 없음, 파일이 비어 있었음 |  | |
| `colors.saved.backup` | backup {name} | 백업 {name} |  | |
| `colors.q.title` | Write to {path}: |  쓸 파일: {path} |  | |
| `colors.q.was` | was |    이전   |  | |
| `colors.q.now` | now |    이후   |  | |
| `colors.q.slash1` | In a/b: a is for a light terminal, b for a dark one. |  a/b 형식: a는 밝은 터미널, b는 어두운 터미널용. |  | |
| `colors.q.slash2` | A side you did not set is the theme's own color. |  정하지 않은 쪽은 테마 자체의 색을 씀. |  | |
| `colors.q.dropped` | {n} later line(s) of the same setting are removed: the first one counts |  같은 설정의 뒤쪽 {n}줄은 지워짐: 첫 줄이 유효함 |  | |
| `colors.q.empty` | Everything else stays as it is. The file is empty, so there is nothing to back up. |  나머지는 그대로 둡니다. 파일이 비어 있어 백업할 것이 없습니다. |  | |
| `colors.q.backup` | Everything else stays as it is. A backup is made first. |  나머지는 그대로 둡니다. 먼저 백업을 만듭니다. |  | |
| `colors.q.taller` | … make the window taller to see all of it |  … 전부 보려면 창을 더 높게 |  | |
| `colors.msg.nothing` | nothing to write: the file already holds this | 저장할 내용 없음: 파일에 이미 들어 있음 |  | |

### The inbox and the queue screens, and their questions

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `ask.name` | y/n  name {who} {item}, taking it from {from}, which has ended? | y/n  {who}의 새 이름: {item}  (종료된 {from}에서 가져올까요?) |  | |
| `ask.take` | y/n  move inbox item {n} to {to}?  {item} | y/n  받은 편지함의 {n}번 항목을 {to} 대기열로 옮길까요?  {item} |  | |
| `ask.remove` | remove item {n}? | {n}번 항목을 삭제할까요? |  | |
| `ask.move` | move item {n} to {to}? | {n}번 항목을 {to} 대기열로 옮길까요? |  | |
| `ask.resume` | y/n  resume {name} in a new tab? | y/n  {name}을(를) 새 탭에서 재개할까요? | New with resume (1.7.1); not reviewed yet. | |
| `prompt.branch` | branch of {name} in a new tab beside it (or the command copied); topic, enter starts, esc cancels: {text} | {name}의 분기를 옆 새 탭에서 (안 되면 명령 복사). 주제, Enter 시작, Esc 취소: {text} | New in 1.6.3; not reviewed yet. | |
| `prompt.branch.short` | branch of {name}, topic: {text} | {name}의 분기, 주제: {text} | New in 1.6.3; not reviewed yet. | |
| `queue.inbox` | Inbox | 받은 편지함 |  | |
| `queue.title` | Queue {label} {dir} | 대기열 {label} {dir} |  | |
| `queue.gone` | Queue (the session is gone) | 대기열 (세션이 사라짐) |  | |
| `queue.send` | Send item {n} to | {n}번 항목을 보낼 곳 |  | |
| `queue.first` | the first {a} of {b} | {b}개 중 처음 {a}개 |  | |
| `qhint.back` | esc back | esc 뒤로 |  | |
| `lhint.save` | enter save | Enter 저장 | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.full` | full: {n} characters at most | 최대 {n}자 | First on the line's footer when typed or pasted text did not all fit. New in 1.6.7; not reviewed yet. | |
| `lhint.cancel` | esc cancel | Esc 취소 | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.move` | ←→↑↓ move | ←→↑↓ 이동 | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `lhint.delete` | ctrl+w ctrl+u ctrl+k delete | ctrl+w ctrl+u ctrl+k 삭제 | The footer while a line is open. New in 1.6.3; not reviewed yet. | |
| `qhint.move` | j/k move | j/k 이동 |  | |
| `qhint.readonly` | (read-only) | (읽기 전용) |  | |
| `qhint.take` | t take into {target} | t {target}에 넣기 |  | |
| `qhint.add` | o add | o 추가 |  | |
| `qhint.edit` | enter edit | enter 편집 |  | |
| `qhint.remove` | dd remove | dd 삭제 |  | |
| `qhint.send` | m send | m 보내기 |  | |
| `qhint.reorder` | K J T move | K J T 순서 |  | |
| `qhint.session` | q session queue | q 세션 대기열 |  | |
| `qhint.notarget` | (no session to take into) | (가져올 세션 없음) |  | |
| `qhint.pin` | P pin | P 고정 |  | |
| `qhint.unpin` | U unpin | U 고정 해제 |  | |
| `qhint.inbox` | i inbox | i 받은 편지함 |  | |
| `qhint.sendhere` | enter send here | enter 여기로 보내기 |  | |
| `qhint.choose` | j/k choose | j/k 선택 |  | |
| `qhint.cancel` | esc cancel | esc 취소 |  | |
| `prompt.name` | name for {label}, enter sets, empty clears, esc cancels: {text} | {label}의 이름, enter로 정하기, 비우면 해제, esc로 취소: {text} |  | |
| `prompt.name.short` | name for {label}: {text} | {label}의 이름: {text} |  | |
| `more` | +{n} more | +{n}개 더 |  | |
| `above` | +{n} above | 위에 +{n}개 |  | |
| `inbox.title` | Inbox: {count} | 받은 편지함: {count} |  | |
| `inbox.key` | (i) |  (i) |  | |
| `count.empty` | empty | 비어 있음 |  | |
| `count.items` | one: {n} item / other: {n} items | 항목 {n}개 |  | |
| `count.sessions` | one: {n} session / other: {n} sessions | 세션 {n}개 |  | |

### Messages: what could not be done, and why

A refusal reads "the action: the reason", for example `supprimer : la file est vide`. The actions (`verb.`) are the first word, and the reasons (`why.`) the second part.

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `verb.take` | take | 가져오기 |  | |
| `verb.remove` | remove | 삭제 |  | |
| `verb.alias` | alias | 이름 붙이기 |  | |
| `verb.move` | move | 이동 |  | |
| `verb.pin` | pin | 고정 |  | |
| `verb.unpin` | unpin | 고정 해제 |  | |
| `verb.add` | add | 추가 |  | |
| `verb.edit` | edit | 편집 |  | |
| `verb.queue` | queue | 대기열에 추가 |  | |
| `verb.copy` | copy | 복사 |  | |
| `verb.branch` | branch | 분기 | New with Branches (1.6.0); not reviewed yet. | |
| `verb.resume` | resume | 재개 | New with resume (1.7.1); not reviewed yet. | |
| `verb.snooze` | snooze | 미루기 |  | |
| `verb.prune` | prune | 정리 |  | |
| `msg.refuse` | {verb}: {why} | {verb}: {why} |  | |
| `why.busy` | busy | 처리 중 |  | |
| `why.refreshing` | refreshing | 새로 고치는 중 |  | |
| `why.readonly` | the dashboard is read-only | 대시보드가 읽기 전용임 |  | |
| `why.gone` | the session is gone | 세션이 사라짐 |  | |
| `why.ended` | {name} has ended | 종료됨: {name} |  | |
| `why.running` | {name} is running; enter jumps to it | 실행 중: {name}. enter로 점프 | New with resume (1.7.1); not reviewed yet. | |
| `why.branch_no_tab` | no tab of {name} was found | {name}의 탭을 찾지 못함 | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_path` | the path of sitrep cannot be quoted for every shell | sitrep 경로를 모든 셸에 맞게 인용할 수 없음 | New with Branches (1.6.0); not reviewed yet. | |
| `why.branch_nowhere` | no terminal here can open a tab | 여기에는 탭을 열 수 있는 터미널이 없음 | New with Branches (1.6.2); not reviewed yet. | |
| `why.branch_no_pane` | {app} opened a window but gave no pane to type into | {app}이(가) 창을 열었지만 입력할 패널을 알려 주지 않음 | New with Branches (1.6.2); not reviewed yet. | |
| `why.resume_no_tab` | no tab of this dashboard was found | 이 대시보드의 탭을 찾지 못함 | New with resume (1.7.1); not reviewed yet. | |
| `why.unusual_id` | this session's id looks unusual, so it is left alone | 이 세션의 ID가 특이해서 건드리지 않음 |  | |
| `why.queue_changed` | the queue changed | 대기열이 바뀜 |  | |
| `why.sessions_changed` | the sessions changed | 세션이 바뀜 |  | |
| `why.no_session_selected` | no session is selected | 선택한 세션이 없음 |  | |
| `why.no_session_to_take` | there is no session to take it into | 가져올 세션이 없음 |  | |
| `why.inbox_empty` | the inbox is empty | 받은 편지함이 비어 있음 |  | |
| `why.queue_empty` | the queue is empty | 대기열이 비어 있음 |  | |
| `why.not_editable_here` | the item holds a character this line cannot show; change it with sitrep edit | 항목에 이 줄이 보여 줄 수 없는 문자가 있음. sitrep edit로 바꾸세요 | New in 1.6.3; not reviewed yet. | |
| `why.no_inbox_item` | no inbox item {n} | 받은 편지함에 {n}번 항목이 없음 |  | |
| `why.no_other_queue` | there is no other queue to send it to | 보낼 다른 대기열이 없음 |  | |
| `why.first` | already first | 이미 맨 위 |  | |
| `why.last` | already last | 이미 맨 아래 |  | |
| `why.past_shown` | the next place is past the items shown | 다음 자리가 표시된 항목 밖에 있음 |  | |
| `why.nothing_to` | nothing to {verb} | {verb}: 대상 없음 |  | |
| `why.unchanged` | unchanged | 바뀐 것 없음 |  | |
| `why.alias_grammar` | a name is lowercase letters, digits and hyphens, starting with a letter (32 at most) | 이름: 영문 소문자·숫자·하이픈, 영문자로 시작 (최대 32자) |  | |
| `why.nothing_to_set` | nothing to set | 정할 것 없음 |  | |
| `why.alias_running` | {text} is the name of {label}, which is running | {text}: 실행 중인 {label}의 이름 |  | |
| `why.registry` | Claude Code's live-session registry cannot be read | Claude Code의 실행 중 세션 목록을 읽을 수 없음 |  | |
| `why.unusual_copy` | this session's id looks unusual, so it is not copied | 이 세션의 ID가 특이해서 복사하지 않음 |  | |
| `why.no_snooze` | {name} does not need you, so there is nothing to snooze | 응답이 필요하지 않아 미룰 것이 없음: {name} |  | |

### Messages: what was done, and what a key does

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `say.t_inbox` | t takes an item out of the inbox: i opens it | t는 받은 편지함에서 항목을 꺼냄: i로 받은 편지함 열기 |  | |
| `say.no_pin_inbox` | the inbox has no pinned items: {key} works in a session's queue | 받은 편지함에는 고정 항목이 없음: {key} 키는 세션의 대기열에서 씀 |  | |
| `say.removed` | removed: {item} | 삭제함: {item} |  | |
| `say.nothing_to_prune` | nothing to prune | 정리할 것 없음 |  | |
| `say.what_id` | session id | 세션 ID |  | |
| `say.what_command` | command | 명령 |  | |
| `say.copied` | copied the {what}: {text} | 복사함 ({what}): {text} |  | |
| `say.branch_copied` | copied the command, as {why}: {text} | 명령을 복사함 ({why}): {text} | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_opened` | opened a branch of {name} in a new tab | 새 탭에서 {name}의 분기를 열었음 | New with Branches (1.6.0); not reviewed yet. | |
| `say.branch_maybe` | {app} took too long to answer, so a tab for the branch of {name} may have opened; look before you try again | {app} 응답이 너무 늦어 {name}의 분기 탭이 열렸을 수 있음. 다시 하기 전에 확인하세요 | New with Branches (1.6.0); not reviewed yet. | |
| `say.resume_opened` | resumed {name} in a new tab | 새 탭에서 {name}을(를) 재개했음 | New with resume (1.7.1); not reviewed yet. | |
| `say.resume_maybe` | {app} took too long to answer, so a tab resuming {name} may have opened; look before you try again | {app} 응답이 너무 늦어 {name}을(를) 재개하는 탭이 열렸을 수 있음. 다시 하기 전에 확인하세요 | New with resume (1.7.1); not reviewed yet. | |
| `say.crashed` | one: {n} session stopped without ending; sitrep resume --crashed reopens it / other: {n} sessions stopped without ending; sitrep resume --crashed reopens them | 세션 {n}개가 종료되지 않고 멈춤. sitrep resume --crashed로 다시 열 수 있음 | New with resume (1.7.2); not reviewed yet. | |
| `say.unbound` | {key} is not bound, ? for help | {key} 키에는 기능이 없음, ?로 도움말 |  | |
| `say.ended_with` | {who} ended with {items}: p moves them to the inbox | 종료된 {who}에 {items} 남음: p로 받은 편지함에 옮기기 |  | |
| `filter.nomatch` | no session matches the filter | 필터에 맞는 세션 없음 |  | |
| `filter.ended_hidden` | ({n} ended hidden, press .) |  (종료된 세션 {n}개 숨김, . 키로 보기) |  | |

### The detail view (`v` or space on a session)

The labels down the left (`detail.label.`), what is said after the state (`detail.state.`), the context window line (`detail.ctx.`, where {used} and {window} are token counts such as 80k and 200k, and {age} is a short age such as 2m), and the keys at the bottom (`dhint.`).

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `detail.label.session` | Session | 세션 |  | |
| `detail.label.message_as` | Agent | 에이전트 | The name Claude Code gives the session among its peers, which SendMessage takes. New in 1.6.3; not reviewed yet. | |
| `detail.label.branch` | Branch of | 분기 원본 | New with Branches (1.6.0); not reviewed yet. | |
| `detail.label.directory` | Directory | 디렉터리 |  | |
| `detail.label.state` | State | 상태 |  | |
| `detail.label.process` | Process | 프로세스 |  | |
| `detail.label.quiet` | Quiet | 무활동 |  | |
| `detail.label.context` | Context | 컨텍스트 |  | |
| `detail.label.pinned` | Pinned | 고정 |  | |
| `detail.label.objective` | Objective | 목표 |  | |
| `detail.label.progress` | Progress | 진행 |  | |
| `detail.label.now` | Now | 현재 |  | |
| `detail.label.queue` | Queue | 대기열 |  | |
| `detail.state.dialog` | (waiting at a permission dialog) | (권한 확인 창에서 대기 중) |  | |
| `detail.state.you` | (waiting for you) | (응답 대기 중) |  | |
| `detail.state.snoozed` | (snoozed until it changes) | (바뀔 때까지 미룸) |  | |
| `detail.proc.unknown` | not known here | 여기서는 알 수 없음 |  | |
| `detail.proc.pid` | pid {n} | pid {n} |  | |
| `detail.pinned` | yes: the Objective is kept as set | 예: 목표를 정한 그대로 유지 |  | |
| `detail.queue.some` | {n} items, the first {m} shown | 항목 {n}개, 처음 {m}개 표시 |  | |
| `detail.ctx.text` | {used} / {window} tokens  ({pct}% used, {left}% left) | {used} / {window} 토큰  (사용 {pct}%, 남음 {left}%) |  | |
| `detail.ctx.now` | seen now |   방금 확인 |  | |
| `detail.ctx.ago` | seen {age} ago |   {age} 전 확인 |  | |
| `detail.ctx.none` | not reported yet (the status line records it) | 아직 보고 없음 (상태 표시줄이 기록함) |  | |
| `dhint.back` | esc back | esc 뒤로 |  | |
| `dhint.session` | h/l session | h/l 세션 |  | |
| `dhint.jump` | enter jump | enter 점프 |  | |
| `dhint.snooze` | z snooze | z 미루기 |  | |
| `dhint.queue` | q queue | q 대기열 |  | |
| `dhint.scroll` | j/k scroll | j/k 스크롤 |  | |
| `dhint.ends` | gg/G ends | gg/G 처음/끝 |  | |
| `dhint.copy` | y copy id | y ID 복사 |  | |
| `dhint.branch` | b branch | b 분기 | New with Branches (1.6.0); not reviewed yet. | |
| `dhint.resume` | R resume | R 재개 | New with resume (1.7.1); not reviewed yet. | |
| `dhint.lines` | lines {a}-{b} of {c} | {a}-{b}줄 / 전체 {c}줄 |  | |

### Sizes (the S key)

How much each session shows on the Cards (full, medium, short, compact) and the size of a tile on the Wall (standard, roomy, compact). A note `size: …` appears above the list when a size was chosen.

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `size.label` | size: {name} | 크기: {name} |  | |
| `size.full` | full | 전체 |  | |
| `size.medium` | medium | 중간 |  | |
| `size.short` | short | 짧음 |  | |
| `size.compact` | compact | 간략 |  | |
| `size.standard` | standard | 표준 |  | |
| `size.roomy` | roomy | 넓음 |  | |
| `say.table_no_size` | the Table has no size | 표에는 크기가 없음 |  | |
| `help.k.size` | size: how much each session shows on the Cards (full, medium, short, compact), or the Wall's tile size | 크기: 카드에 세션마다 얼마나 보일지 (전체, 중간, 짧음, 간략), 또는 타일의 크기 |  | |

### The answers of the commands

The line that appears at the bottom of the dashboard after you snooze, add, move, rename and so on. {label} is the name or short id of a session, {n} a number, {text} and {item} text of the user's own.

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `cmd.queued` | queued on {label} (now {n}) | {label}의 대기열에 추가함 (지금 {n}개) |  | |
| `cmd.item` | item {n} on {label}: {text} | {label}의 {n}번 항목: {text} |  | |
| `cmd.moved` | moved to {label}: {item} | {label} 대기열로 옮김: {item} |  | |
| `cmd.pinned` | objective set on {label} | {label}의 목표를 고정함 |  | |
| `cmd.unpinned` | objective on {label} will be summarized again | {label}의 목표 고정 해제: 다음에 다시 요약됨 |  | |
| `cmd.alias.set` | {label} is now called {name} | {label}의 이름: 이제 {name} |  | |
| `cmd.alias.same` | {label} is already called {name} | {label}의 이름: 이미 {name} |  | |
| `cmd.alias.taken` | {label} is now called {name}, taken from {from}, which has ended | {label}의 이름: 이제 {name} (종료된 {from}에서 가져옴) |  | |
| `cmd.alias.off` | {label} is no longer called {old} | {label}의 이름 {old} 해제함 |  | |
| `cmd.alias.none` | {label} has no alias | {label}에는 별칭이 없음 |  | |
| `cmd.snoozed` | snoozed {label} until it changes | {label}: 바뀔 때까지 미룸 |  | |
| `cmd.unsnoozed` | {label} is no longer snoozed | {label}: 미루기 해제함 |  | |
| `cmd.prune.would_mark` | would mark {who} ended | 종료로 표시할 예정: {who} |  | |
| `cmd.prune.marked` | marked {who} ended | 종료로 표시함: {who} |  | |
| `cmd.prune.would_ask` | would ask: move {n} item(s) from {who} to the inbox | 물어볼 예정: {who}의 항목 {n}개를 받은 편지함에 옮길지 |  | |
| `cmd.prune.kept` | kept {n} item(s) on {who} | {who}에 항목 {n}개 남김 |  | |
| `cmd.prune.would_total` | would mark {marked} ended, would ask about {asked} item(s) | 세션 {marked}개를 종료로 표시하고, 항목 {asked}개를 물어볼 예정 |  | |
| `cmd.prune.total` | {marked} marked ended, {moved} item(s) moved to the inbox | 세션 {marked}개를 종료로 표시하고, 항목 {moved}개를 받은 편지함에 옮김 |  | |

### The status line under the prompt (what Claude Code shows below your input)

The lines of Objective, Progress and Now use the labels `label.objective`, `label.progress` and `label.now` from the card section above. Where the line has {name} it is the short id of the session, {count} is the number of queue items, {next} the first item, and {inbox} the inbox count.

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `status.objective_unset` | Objective: (set on your first prompt) | 목표: (첫 프롬프트 때 정해짐) |  | |
| `status.queue` | Queue [id {name}]: {count} | 대기열 [id {name}]: {count} |  | |
| `status.queue.next` | Queue [id {name}]: {count}, next: {next} | 대기열 [id {name}]: {count}, 다음: {next} |  | |
| `status.queue.inbox` | Queue [id {name}]: {count}  Inbox: {inbox} | 대기열 [id {name}]: {count}  받은 편지함: {inbox} |  | |
| `status.queue.next.inbox` | Queue [id {name}]: {count}, next: {next}  Inbox: {inbox} | 대기열 [id {name}]: {count}, 다음: {next}  받은 편지함: {inbox} |  | |
| `status.update` | Update: sitrep {latest} is out (you have {current}); see the README, Updating | 업데이트: sitrep {latest} 출시 (현재 {current}); README의 Updating 참고 |  | |
| `status.backup` | one: Backup: the last one was {n} day ago (sitrep backup) / other: Backup: the last one was {n} days ago (sitrep backup) | 백업: 마지막 백업은 {n}일 전 (sitrep backup) |  | |

### The filter

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `filter.count` | ({a} of {b}) | ({b}개 중 {a}개) |  | |
| `filter.typing` | filter, enter keeps, esc cancels, ctrl+u clears: {text}  {count} | 필터, enter로 유지, esc로 취소, ctrl+u로 지우기: {text}  {count} |  | |
| `filter.typing.short` | filter, esc cancels: {text}  {count} | 필터, esc로 취소: {text}  {count} |  | |
| `filter.typing.min` | /{text}  {count} | /{text}  {count} |  | |
| `filter.kept` | /{text}  {count}  esc clears the filter | /{text}  {count}  esc로 필터 해제 |  | |
| `filter.kept.short` | /{text}  {count} | /{text}  {count} |  | |

### Prune screen

The screen that asks before sessions that are gone are marked ended and their queue items moved.

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `prune.title` | Prune the sessions that are gone | 사라진 세션 정리 |  | |
| `prune.looking` | looking… | 찾는 중… |  | |
| `prune.working` | working… | 처리 중… |  | |
| `prune.y` | y   mark them ended, and move their queue items to the inbox |   y   종료로 표시하고, 대기열 항목을 받은 편지함에 옮기기 |  | |
| `prune.n` | n   mark them ended, and leave the items where they are |   n   종료로 표시하고, 항목은 그대로 두기 |  | |
| `prune.esc` | esc cancel |   esc 취소 |  | |
| `prune.hint` | y yes  n keep items  esc cancel |  y 예  n 항목 두기  esc 취소  |  | |
| `prune.hint.busy` | prune |  정리  |  | |

### Jump

What the dashboard says when it jumps to the terminal of a session, and why it cannot.

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `jump.done` | jumped to {label} | 이동함: {label} |  | |
| `jump.not_installed` | {name} is not installed | 설치되어 있지 않음: {name} |  | |
| `jump.cmd_msg` | {name}: {msg} | {name}: {msg} |  | |
| `jump.cmd_failed` | {name} failed | 실패: {name} |  | |
| `jump.nowhere` | not in tmux, cmux, iTerm2 or Terminal: run the dashboard inside one to jump | tmux, cmux, iTerm2, Terminal 중 어디에서도 실행 중이 아님: 점프하려면 그중 하나에서 대시보드를 실행하세요 |  | |
| `jump.no_process` | sitrep does not know this session's process | sitrep이 이 세션의 프로세스를 모름 |  | |
| `jump.several` | several terminals are attached to this session | 이 세션에 연결된 터미널이 여러 개임 |  | |
| `jump.nopane` | not in a pane here | 여기에는 이 세션의 pane이 없음 |  | |
| `jump.nopane.attach` | not in a pane here; if it runs in the background, open it with: claude attach {id} | 여기에는 이 세션의 pane이 없음; 백그라운드에서 실행 중이면 여는 명령: claude attach {id} |  | |
| `jump.nopane.cmux` | not in a pane here; cmux said: {err} | 여기에는 이 세션의 pane이 없음; cmux의 응답: {err} |  | |
| `jump.nopane.attach.cmux` | not in a pane here; if it runs in the background, open it with: claude attach {id}; cmux said: {err} | 여기에는 이 세션의 pane이 없음; 백그라운드에서 실행 중이면 여는 명령: claude attach {id}; cmux의 응답: {err} |  | |
| `jump.macos` | macOS did not let this terminal control {app}: allow it in System Settings > Privacy & Security > Automation | macOS가 이 터미널의 {app} 제어를 허용하지 않음: 시스템 설정 > 개인정보 보호 및 보안 > 자동화에서 허용하세요 |  | |
| `jump.ask_failed` | could not ask {app}: {err} | {app}에 요청할 수 없음: {err} |  | |
| `setting.queue_items` | how many queue items a listing shows | 목록에 보일 대기열 항목의 수 |  | |
| `setting.status_lines` | which lines of the status line's block show | 상태 표시줄 블록에 보일 줄 |  | |
| `setting.highlight_seconds` | how long a session counts as recently active, in seconds (0 turns the highlight off) | 세션을 최근 활동으로 볼 시간, 초 단위 (0이면 강조 없음) |  | |
| `setting.highlight_sgr` | the highlight, as terminal SGR codes | 강조 표시, 터미널 SGR 코드로 |  | |
| `setting.attn_fade` | how long a session that needs you keeps the needs-you color, in seconds (0 never fades) | 응답이 필요한 세션이 그 색을 유지하는 시간, 초 단위 (0이면 옅어지지 않음) |  | |
| `setting.debounce` | the seconds between two summaries of a session (0 turns the wait off) | 한 세션의 요약 사이 최소 간격, 초 단위 (0이면 기다리지 않음) |  | |
| `setting.check_updates` | look once a day for a newer release | 하루에 한 번 새 버전 확인 |  | |
| `setting.theme` | the dashboard's color theme | 대시보드의 색 테마 |  | |
| `setting.colors` | single colors of the theme | 테마의 개별 색 |  | |
| `setting.tui_interval` | how often the dashboard refreshes | 대시보드를 새로 고치는 간격 |  | |
| `setting.tui_readonly` | the dashboard and the color tool have no key that changes state | 대시보드와 색 도구에 상태를 바꾸는 키를 두지 않음 |  | |
| `setting.tui_bell` | the dashboard rings the bell when a session starts needing you | 세션이 응답을 기다리기 시작하면 대시보드가 벨을 울림 |  | |
| `setting.tui_hints` | the dashboard's bottom row names the keys when it is idle | 대시보드의 맨 아래 줄이 비어 있을 때 키를 보여 줌 |  | |
| `setting.tui_mouse` | a click in the dashboard selects a row, and the wheel scrolls | 대시보드에서 클릭하면 줄을 선택하고 휠로 스크롤함 | Changed in 1.6.4 (the wheel); not reviewed yet. | |
| `setting.tui_splash` | a radar sweeps while the dashboard starts; any key skips it | 대시보드가 시작하는 동안 레이더가 돎. 아무 키나 누르면 건너뜀 | New in 1.6.6; not reviewed yet. | |
| `setting.tui_wheel` | with the mouse on, the most steps a second the wheel makes in the dashboard | 마우스가 켜져 있을 때 대시보드에서 휠이 1초에 움직이는 최대 단계 수 | New in 1.6.5; not reviewed yet. | |
| `setting.log` | keep a history log of every change (it holds the text of items) | 모든 변경의 기록을 남김 (항목의 글이 들어 있음) |  | |
| `setting.log_max` | the most megabytes the history log holds | 기록의 최대 크기, 메가바이트 단위 |  | |
| `setting.log_days` | the most days an entry of the history log is kept | 기록 항목을 보관하는 최대 일수 |  | |
| `setting.queue_nudge` | the hooks tell Claude how many items are queued, so that it asks you before it starts the next | 훅이 Claude에게 대기열 항목 수를 알려, 다음 항목을 시작하기 전에 묻게 함 |  | |
| `setting.backup_warn` | say so when the last backup is more than this many days old (0 never says so) | 마지막 백업이 이 일수보다 오래되면 알림 (0이면 알리지 않음) |  | |
| `setting.lang` | the language of the dashboard's own words | 대시보드 자체 문구의 언어 |  | |
| `setting.summary_lang` | the language of the three lines of a summary | 요약 세 줄의 언어 |  | |

### Errors of a refresh and the help bar

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- |
| `msg.error` | error: {err} | 오류: {err} |  | |
| `msg.error.old` | error: {err} (showing data from {secs}s ago) | 오류: {err} ({secs}초 전 데이터 표시 중) |  | |
| `verb.jump` | jump | 점프 |  | |
| `help.bar` | keys   any key closes this list |  키   아무 키나 누르면 이 목록이 닫힘 |  | |
| `help.bar.scroll` | keys   j/k scroll ({a}-{b} of {c})   any other key closes |  키   j/k 스크롤 ({a}-{b} / {c}줄)   다른 키를 누르면 닫힘 |  | |

### Words that are not in the lists above

| Key | English | 한국어 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `more.items` | +{n} more | +{n}개 더 | | |
| `wall.queue.none` | no queue | 대기열 없음 | | |
| `wall.queue.count` | {n} queued | 대기열 {n}개 | | |
| `wall.queue.first` | {n} queued: {item} | 대기열 {n}개: {item} | | |
| `colors.none` | (none) | (없음) | | |
| `jump.background` | no terminal shows this background session; open it with: claude attach {id} | 이 백그라운드 세션을 보여 주는 터미널이 없음; 여는 명령: claude attach {id} | | |
