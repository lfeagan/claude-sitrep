# Chinese wording to review (zh-Hans, draft)

These are the words that the dashboard shows when `SITREP_LANG=zh_CN` (or the locale is Chinese). I wrote the Chinese as a first draft, and it needs a native reader. For each line, please say if it is right, or write what you would say. The English is on the left so you can see what it means; the third column says where it appears.

You do not need to read any code. Send the corrections as a list (the key, and the new Chinese), or write them in the last column.

## What to look at first

1. **"待审核" (decided; the draft said "需要你", need you).** `● 2 个待审核` is the count of sessions that are stopped and waiting for the user. Is this the natural way to say it? Another way would be "待处理" or "等你回复".

2. **"滞留" (stranded).** Queue items that were left behind when a session ended. Is "滞留" clear, or is there a better word?

3. **"可能空闲" (idle?).** In English "idle?" means the session is working but its transcript has been quiet for ten minutes, so it may have been interrupted. The question mark says "maybe".

4. **The Wall tab (decided: "总览").** It is a screen of tiles, one per session. The draft said "看板", which suggests a kanban board, and the reviewer chose "总览". "看板" stays for the dashboard as a whole (`help.readonly`, `why.readonly`, `jump.nowhere`).

5. **"取出" (take).** The keys 1 to 9 take an item out of the inbox and put it at the end of the selected session's queue. Is "取出" the right verb, or "领取" or "移入"?

6. **The colons.** I used the fullwidth colon "：" for the labels of a card (目标：). The key hints use a plain ":" because they are keys.

7. **Spaces.** I put a space between a number and the words after it, and between a key and its meaning (`enter 跳转`), as English does. Say if you would not.

## The words

The key is only for finding the line in the code. A placeholder such as {n} is a number, and {age} is a short age such as 12s, 3m or 2h; they must stay in the line.

### Tabs

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `tab.cards` | Cards | 卡片 | The three tabs at the top left. | |
| `tab.table` | Table | 表格 | The three tabs at the top left. | |
| `tab.wall` | Wall | 总览 | The three tabs at the top left. | |

### State words

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `state.working` | working | 工作中 | The state of a session, in the STATE column and on the cards. The age follows it, as in "等待中 3m". | |
| `state.waiting` | waiting | 等待中 | The state of a session, in the STATE column and on the cards. The age follows it, as in "等待中 3m". | |
| `state.idle` | idle? | 可能空闲 | The state of a session, in the STATE column and on the cards. The age follows it, as in "等待中 3m". | |
| `state.ended` | ended | 已结束 | The state of a session, in the STATE column and on the cards. The age follows it, as in "等待中 3m". | |
| `state.running` | running | 运行中 | The state of a session, in the STATE column and on the cards. The age follows it, as in "等待中 3m". | |
| `state.blocked` | blocked | 受阻 | The state of a session, in the STATE column and on the cards. The age follows it, as in "等待中 3m". | |

### The top row

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `cluster.need` | ● {n} need you | ● {n} 个待审核 | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | {n} 个运行中 | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | {n} 个已结束 | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | 收件箱 {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | {n} 项滞留 (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | 备份已 {n} 天 | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! 数据 {age} 未更新 | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | 等待 sitrep… | Top row, at start: nothing has been read yet. | |
| `splash.loading` | reading your sessions… | 正在读取会话… | Under the radar while the dashboard starts. New in 1.6.6; not reviewed yet. |
| `cluster.demo` | DEMO: made-up sessions | 演示：示例会话 | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | 演示 | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | x exit | x 退出 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter 跳转 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s 排序 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | S size | S 大小 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.move` | hjkl move | hjkl 移动 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.name` | n name | n 命名 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.filter` | / filter | / 筛选 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.take` | 1-9 take | 1-9 取出 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.show_ended` | . show ended | . 显示已结束 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.hide_ended` | . hide ended | . 隐藏已结束 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.tab` | tab switch | tab 切换 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.help` | ? help | ? 帮助 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |

### The Table tab headings and the sort note

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `col.id` | ID | ID | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.directory` | DIRECTORY | 目录 | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.state` | STATE | 状态 | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.queue` | QUEUE | 队列 | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.ctx` | CTX | CTX | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `col.now` | NOW | 当前 | The headings of the Table tab. ID and CTX stay as they are (CTX is the context window left). | |
| `sort.label` | sort: {name} | 排序：{name} | The Table and the Cards say how they are sorted. | |

### The sort names

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `sort.activity` | activity | 活动 | The ways to sort. | |
| `sort.state` | state | 状态 | The ways to sort. | |
| `sort.directory` | directory | 目录 | The ways to sort. | |
| `sort.queue` | queue | 队列 | The ways to sort. | |
| `sort.name` | name | 名称 | The ways to sort. | |

### The words on a card

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `label.objective` | Objective: | 目标： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress` | Progress: | 进度： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now` | Now: | 现在： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue` | Queue: | 队列： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.m` | Obj: | 目标： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.m` | Prog: | 进度： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.m` | Now: | 现在： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.m` | Queue: | 队列： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.objective.s` | O: | 目标： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.progress.s` | P: | 进度： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.now.s` | N: | 现在： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |
| `label.queue.s` | Q: | 队列： | The words that head the lines of a card. The long form, then the middle and the short form, by the width of the window; in Chinese the three are the same. | |

### The ? help screen

The `?` key lists the marks, the keys and the tabs. The keys themselves (`gg`, `ctrl+d`, `:q`) stay as they are typed, and only what each one does is translated. A line that ends in `.more` is the second line of the one before it.

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `help.title.marks` |  Marks and colors (default theme) |  标记与颜色（默认主题） | A heading of the help screen. | |
| `help.title.keys` |  Keys |  键位 | A heading of the help screen. | |
| `help.title.tabs` |  Tabs |  标签页 | A heading of the help screen. | |
| `help.readonly` | This dashboard is read-only. | 此看板为只读。 | Last line, when the dashboard is read-only. | |
| `help.m.attn.key` | ┃ ● pink-red | ┃ ● 粉红 | The marks and colors, with the color name in the first column. | |
| `help.m.attn` | Claude has stopped and the next move is yours, until you reply | Claude 已停下，轮到你了，直到你回复 | The marks and colors, with the color name in the first column. | |
| `help.m.attn.more` | the bar weakens after 10 minutes (SITREP_ATTN_FADE); the ● stays | 10 分钟后竖条逐渐变淡（SITREP_ATTN_FADE）；● 保留 | The marks and colors, with the color name in the first column. | |
| `help.m.attn.key.role` | ┃ ● needs you | ┃ ● 待审核 | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.recent.key.role` | ┃ recent | ┃ 最近 | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.other.key.role` | ┃ other | ┃ 其他 | When the theme is not the stock one, the mark is named by what it is for, because the color name would not be true. | |
| `help.m.snoozed` | snoozed: waiting, but you said it can wait | 已暂缓：仍在等待，但你说可以等 | The marks and colors, with the color name in the first column. | |
| `help.m.selected` | the selected session: an arrow and a rail down its card | 当前选中的会话：一个箭头，和卡片旁的竖线 | The marks and colors, with the color name in the first column. | |
| `help.m.recent.key` | ┃ gray | ┃ 灰色 | The marks and colors, with the color name in the first column. | |
| `help.m.recent` | the session changed in the last minute (a · without color) | 会话在最近一分钟内有变化（无颜色时显示 ·） | The marks and colors, with the color name in the first column. | |
| `help.m.other.key` | ┃ dim gray | ┃ 暗灰 | The marks and colors, with the color name in the first column. | |
| `help.m.other` | any other session: the bracket shows where its card is | 其他会话：括号标出它的卡片位置 | The marks and colors, with the color name in the first column. | |
| `help.m.idle` | working, but quiet for 10 minutes: it may have been interrupted | 正在工作，但已安静 10 分钟：可能被中断了 | The marks and colors, with the color name in the first column. | |
| `help.m.branch` | a Branch: ⑂ names the session it was forked from, and └ sits under it | 分支：⑂ 后是它的来源会话，└ 表示它列在来源会话下方 | New with Branches (1.6.0); fixed in 1.6.7, where the draft said the reverse (that ⑂ names the session forked off it); not reviewed yet. | |
| `help.k.move` | move the selection (the ▶ arrow and bar) | 移动选择（▶ 箭头和竖条） | A key, and what it does. | |
| `help.k.arrows` | the same, as in vi and top | 同上，与 vi 和 top 相同 | A key, and what it does. | |
| `help.k.enter` | jump to its tmux pane or cmux surface | 跳转到它的 tmux 窗格或 cmux 界面 | A key, and what it does. | |
| `help.k.copy` | copy the id, or its sitrep resume command | 复制会话 id，或它的 sitrep resume 命令 | A key, and what it does. | |
| `help.k.branch` | start a Branch of the session in a new tab beside it in tmux, cmux or iTerm2, with a topic if you type one; elsewhere copy the command: sitrep branch | 在 tmux、cmux 或 iTerm2 中旁边的新标签页开始该会话的分支（输入则带主题）；否则复制命令：sitrep branch | New with Branches (1.6.0); not reviewed yet. | |
| `help.k.resume` | resume an ended session in a new tab | 在新标签页恢复已结束的会话 | New with resume (1.7.1); not reviewed yet. | |
| `help.k.view` | the selected session in full (esc closes; q, i: queues) | 完整查看所选会话（esc 关闭；q、i：队列） | A key, and what it does. | |
| `help.k.tabs` | switch tab (left and right too) | 切换标签页（也可用左右键） | A key, and what it does. | |
| `help.k.wall` | on the Wall: the tile left, right, above, below | 在总览中：向左、右、上、下选择卡片 | A key, and what it does. | |
| `help.k.wall.more` | (left of the first and right of the last: the tab) | （在第一个的左边、最后一个的右边：切换标签页） | A key, and what it does. | |
| `help.k.take` | take that inbox item into the selected session | 把该收件箱条目取出，放入所选会话 | A key, and what it does. | |
| `help.k.ended` | show or hide ended sessions | 显示或隐藏已结束的会话 | A key, and what it does. | |
| `help.k.sort` | cycle the sort of the sessions (Cards and Wall together, the Table on its own) | 切换会话的排序（卡片和总览一起，表格单独） | A key, and what it does. | |
| `help.k.filter` | filter the sessions; enter keeps it, esc clears it | 筛选会话；enter 保留，esc 清除 | A key, and what it does. | |
| `help.k.line` | in a line: move; ctrl+w ctrl+u ctrl+k delete | 在行中：移动；ctrl+w ctrl+u ctrl+k 删除 | A key, and what it does. | |
| `help.k.queues` | the inbox, or the session's queue; in a queue, the other one | 收件箱，或该会话的队列；在队列中切换到另一个 | A key, and what it does. | |
| `help.k.edit` | add, edit, remove (asks), move up, down, top | 添加、编辑、删除（会确认）、上移、下移、置顶 | A key, and what it does. | |
| `help.k.send` | take an inbox item; pin, unpin; m sends it on | 取出收件箱条目；固定、取消固定；m 转到其他队列 | A key, and what it does. | |
| `help.k.name` | name the selected session (an alias); empty clears it | 为所选会话命名（别名）；留空则清除 | A key, and what it does. | |
| `help.k.snooze` | snooze it until it changes; z again ends it | 暂缓到它有变化为止；再按 z 取消 | A key, and what it does. | |
| `help.k.colors` | choose the colors: a preview, a picker, and a write to sitrep.conf | 选择颜色：预览、选择器，并写入 sitrep.conf | A key, and what it does. | |
| `help.k.prune` | prune the sessions that are gone (asks first) | 清理已结束的会话（先询问） | A key, and what it does. | |
| `help.k.refresh` | refresh now | 立即刷新 | A key, and what it does. | |
| `help.k.help` | this list, from any screen | 此列表，任何界面都可打开 | A key, and what it does. | |
| `help.k.quit` | exit the program (esc goes back; ctrl+c works too) | 退出程序（esc 返回；ctrl+c 也可以） | A key, and what it does. | |
| `help.t.cards` | every session as a block: Objective, Progress, Now and the queue | 每个会话一块：目标、进度、现在和队列 | What each tab shows. | |
| `help.t.table` | one line per session (CTX: context left) | 每个会话一行（CTX：剩余上下文） | What each tab shows. | |
| `help.t.wall` | the sessions as tiles of one size, many to a screen, those that need you first | 会话以相同大小的卡片平铺，一屏多个，待审核的在前 | What each tab shows. | |

### The color tool (`sitrep colors`, and `C` in the dashboard)

The names of the colors in the list (`accent`, `dim`, `hot`, `attn`, `error`, `snoozed`) are the names that are written in the settings file, so they stay in English; the tool shows them as they are. Everything else around them is translated. Where a line has {path}, {err}, {name} or {saved}, that part is filled in by the program (a file name, a system message) and may be English.

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `colors.too_short` | make the window taller ({rows} rows) to choose colors; esc leaves | 请把窗口调高（至少 {rows} 行）以选择颜色；按 esc 离开 | |
| `colors.kind.light` | light | 浅色 | |
| `colors.kind.dark` | dark | 深色 | |
| `colors.head` |  Colors   theme: {theme}   preview: {tab}, {kind} terminal (tab, t switch) |  颜色   主题：{theme}   预览：{tab}，{kind}终端（tab、t 切换） | |
| `colors.sample_error` | error: a sample error (showing data from 12s ago) | 错误：这是一条示例错误（显示的是 12 秒前的数据） | |
| `colors.gallery.head` |  Themes   preview: {kind} terminal (t switches) |  主题   预览：{kind}终端（t 切换） | |
| `colors.gallery.footer` |  j/k move  enter choose  t light/dark  esc back   ✓ is the theme now |  j/k 移动  enter 选择  t 浅色/深色  esc 返回   ✓ 是当前主题 | |
| `colors.gallery.accent` |  accent  |  主色  | |
| `colors.gallery.recent` |  recent  |  最近活动  | |
| `colors.gallery.needs` |  ● needs you  |  ● 待审核  | |
| `colors.gallery.snoozed` | ○ snoozed | ○ 已暂缓 | |
| `colors.gallery.dim` | dim | 暗淡 | |
| `colors.gallery.error` |  error  |  错误  | |
| `colors.mono` | (mono has no colors) | （mono 主题没有颜色） | |
| `colors.footer.quit` |  quit without writing?  y/n |  不写入就退出吗？  y/n | |
| `colors.footer.write` |  y write these lines  n cancel |  y 写入这些行  n 取消 | |
| `colors.footer.edit` |  {name} ({kind} terminal): {text}▏{numbers}  h/l hue  j/k light  H/L chroma  enter keeps  esc cancels |  {name}（{kind}终端）：{text}▏{numbers}  h/l 色相  j/k 明度  H/L 色度  enter 确定  esc 取消 | |
| `colors.footer.rows` |  j/k move  enter edit  r reset  t light/dark  w write  esc leave  x exit |  j/k 移动  enter 编辑  r 重置  t 浅色/深色  w 写入  esc 离开  x 退出 | |
| `colors.footer.theme` |  j/k move  enter themes  h/l next theme  r reset  t light/dark  w write  esc leave  x exit |  j/k 移动  enter 选主题  h/l 上/下一个主题  r 重置  t 浅色/深色  w 写入  esc 离开  x 退出 | |
| `colors.msg.mono` | mono has no colors: pick another theme first | mono 没有颜色：请先选择其他主题 | |
| `colors.msg.notcolor` | not a color: use #rrggbb or a number from 0 to 255 | 不是颜色：请用 #rrggbb，或 0 到 255 的数字 | |
| `colors.msg.readonly` | read-only: nothing is written | 只读：不会写入 | |
| `colors.msg.cannot_read` | cannot read {path}: {err} | 无法读取 {path}：{err} | |
| `colors.msg.changed_looking` | the file changed while you looked: check the lines again | 文件在你查看时被改动了：请重新检查这些行 | |
| `colors.msg.no_backup` | nothing written, no backup could be made: {err} | 未写入，无法做备份：{err} | |
| `colors.msg.changed_now` | the file changed just now: nothing was written, try again | 文件刚刚被改动：未写入，请重试 | |
| `colors.msg.not_written` | nothing written: {err} | 未写入：{err} | |
| `colors.msg.written_unread` | written, but the file could not be read back to check it ({saved}) | 已写入，但无法读回文件进行核对（{saved}） | |
| `colors.msg.written_bad` | written, but the file is not as it should be: check it ({saved}) | 已写入，但文件内容不对：请检查（{saved}） | |
| `colors.msg.written` | written ({saved}); sitrep dash shows it at its next refresh | 已写入（{saved}）；sitrep dash 会在下次刷新时显示 | |
| `colors.msg.not_offered` | colors: not on offer here; run sitrep colors | 颜色：此处不可用；请运行 sitrep colors | |
| `colors.saved.empty` | no backup, the file was empty | 无备份，文件原本为空 | |
| `colors.saved.backup` | backup {name} | 备份 {name} | |
| `colors.q.title` |  Write to {path}: |  写入 {path}： | |
| `colors.q.was` |    was   |    原来   | |
| `colors.q.now` |    now   |    现在   | |
| `colors.q.slash1` |  In a/b: a is for a light terminal, b for a dark one. |  a/b 中：a 用于浅色终端，b 用于深色终端。 | |
| `colors.q.slash2` |  A side you did not set is the theme's own color. |  你没有设置的一侧使用主题自带的颜色。 | |
| `colors.q.dropped` |  {n} later line(s) of the same setting are removed: the first one counts |  同一设置之后的 {n} 行将被删除：以第一行为准 | |
| `colors.q.empty` |  Everything else stays as it is. The file is empty, so there is nothing to back up. |  其余内容保持不变。文件是空的，因此无需备份。 | |
| `colors.q.backup` |  Everything else stays as it is. A backup is made first. |  其余内容保持不变。写入前会先做备份。 | |
| `colors.q.taller` |  … make the window taller to see all of it |  … 请把窗口调高以看到全部内容 | |
| `colors.msg.nothing` | nothing to write: the file already holds this | 无需写入：文件已是这些内容 | |

### The inbox and the queue screens, and their questions

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `ask.name` | y/n  name {who} {item}, taking it from {from}, which has ended? | y/n  把 {who} 命名为 {item}？这个名称原属已结束的 {from}，会从它那里取走 | |
| `ask.take` | y/n  move inbox item {n} to {to}?  {item} | y/n  把收件箱第 {n} 项移到 {to}？  {item} | |
| `ask.remove` | remove item {n}? | 删除第 {n} 项？ | |
| `ask.move` | move item {n} to {to}? | 把第 {n} 项移到 {to}？ | |
| `ask.resume` | y/n  resume {name} in a new tab? | y/n  在新标签页中恢复 {name}？ | New with resume (1.7.1); not reviewed yet. | |
| `prompt.branch` | branch of {name} in a new tab beside it (or the command copied); topic, enter starts, esc cancels: {text} | 在旁边新标签页中开始 {name} 的分支（无法打开则复制命令）；主题，Enter 开始，Esc 取消：{text} | New in 1.6.3; not reviewed yet. |
| `prompt.branch.short` | branch of {name}, topic: {text} | {name} 的分支，主题：{text} | New in 1.6.3; not reviewed yet. |
| `queue.inbox` | Inbox | 收件箱 | |
| `queue.title` | Queue {label} {dir} | 队列 {label} {dir} | |
| `queue.gone` | Queue (the session is gone) | 队列（会话已不存在） | |
| `queue.send` | Send item {n} to | 把第 {n} 项发送到 | |
| `queue.first` | the first {a} of {b} | 前 {a} 项，共 {b} 项 | |
| `qhint.back` | esc back | esc 返回 | |
| `lhint.save` | enter save | Enter 保存 | The footer while a line is open. New in 1.6.3; not reviewed yet. |
| `lhint.full` | full: {n} characters at most | 已满：最多 {n} 个字符 | First on the line's footer when typed or pasted text did not all fit. New in 1.6.7; not reviewed yet. |
| `lhint.cancel` | esc cancel | Esc 取消 | The footer while a line is open. New in 1.6.3; not reviewed yet. |
| `lhint.move` | ←→↑↓ move | ←→↑↓ 移动 | The footer while a line is open. New in 1.6.3; not reviewed yet. |
| `lhint.delete` | ctrl+w ctrl+u ctrl+k delete | ctrl+w ctrl+u ctrl+k 删除 | The footer while a line is open. New in 1.6.3; not reviewed yet. |
| `qhint.move` | j/k move | j/k 移动 | |
| `qhint.readonly` | (read-only) | （只读） | |
| `qhint.take` | t take into {target} | t 取出到 {target} | |
| `qhint.add` | o add | o 添加 | |
| `qhint.edit` | enter edit | enter 编辑 | |
| `qhint.remove` | dd remove | dd 删除 | |
| `qhint.send` | m send | m 发送 | |
| `qhint.reorder` | K J T move | K J T 移动 | |
| `qhint.session` | q session queue | q 会话队列 | |
| `qhint.notarget` | (no session to take into) | （没有可放入的会话） | |
| `qhint.pin` | P pin | P 固定 | |
| `qhint.unpin` | U unpin | U 取消固定 | |
| `qhint.inbox` | i inbox | i 收件箱 | |
| `qhint.sendhere` | enter send here | enter 发送到这里 | |
| `qhint.choose` | j/k choose | j/k 选择 | |
| `qhint.cancel` | esc cancel | esc 取消 | |
| `prompt.name` | name for {label}, enter sets, empty clears, esc cancels: {text} | {label} 的名称，enter 确定，留空清除，esc 取消：{text} | |
| `prompt.name.short` | name for {label}: {text} | {label} 的名称：{text} | |
| `more` | +{n} more | 还有 {n} 个 | |
| `above` | +{n} above | 上方还有 {n} 个 | |
| `inbox.title` | Inbox: {count} | 收件箱：{count} | |
| `inbox.key` |  (i) |  (i) | |
| `count.empty` | empty | 空 | |
| `count.items` | one: {n} item / other: {n} items | {n} 项 | |
| `count.sessions` | one: {n} session / other: {n} sessions | {n} 个会话 | |

### Messages: what could not be done, and why

A refusal reads "the action: the reason", for example `删除：队列是空的`. The actions (`verb.`) are the first word, and the reasons (`why.`) the second part.

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `verb.take` | take | 取出 | |
| `verb.remove` | remove | 删除 | |
| `verb.alias` | alias | 命名 | |
| `verb.move` | move | 转移 | |
| `verb.pin` | pin | 固定 | |
| `verb.unpin` | unpin | 取消固定 | |
| `verb.add` | add | 添加 | |
| `verb.edit` | edit | 编辑 | |
| `verb.queue` | queue | 队列 | |
| `verb.copy` | copy | 复制 | |
| `verb.branch` | branch | 分支 | New with Branches (1.6.0); not reviewed yet. |
| `verb.resume` | resume | 恢复 | New with resume (1.7.1); not reviewed yet. | |
| `verb.snooze` | snooze | 暂缓 | |
| `verb.prune` | prune | 清理 | |
| `msg.refuse` | {verb}: {why} | {verb}：{why} | |
| `why.busy` | busy | 忙碌中 | |
| `why.refreshing` | refreshing | 刷新中 | |
| `why.readonly` | the dashboard is read-only | 看板为只读 | |
| `why.gone` | the session is gone | 会话已不存在 | |
| `why.ended` | {name} has ended | {name} 已结束 | |
| `why.running` | {name} is running; enter jumps to it | {name} 正在运行；按 enter 跳转过去 | New with resume (1.7.1); not reviewed yet. | |
| `why.branch_no_tab` | no tab of {name} was found | 未找到 {name} 的标签页 | New with Branches (1.6.0); not reviewed yet. |
| `why.branch_path` | the path of sitrep cannot be quoted for every shell | sitrep 的路径无法为所有 shell 加引号 | New with Branches (1.6.0); not reviewed yet. |
| `why.branch_nowhere` | no terminal here can open a tab | 这里没有可以打开标签页的终端 | New with Branches (1.6.2); not reviewed yet. |
| `why.branch_no_pane` | {app} opened a window but gave no pane to type into | {app} 打开了窗口，但没有给出可输入的窗格 | New with Branches (1.6.2); not reviewed yet. |
| `why.resume_no_tab` | no tab of this dashboard was found | 未找到此仪表板的标签页 | New with resume (1.7.1); not reviewed yet. | |
| `why.unusual_id` | this session's id looks unusual, so it is left alone | 此会话的 id 不寻常，所以不处理 | |
| `why.queue_changed` | the queue changed | 队列已变化 | |
| `why.sessions_changed` | the sessions changed | 会话已变化 | |
| `why.no_session_selected` | no session is selected | 没有选中的会话 | |
| `why.no_session_to_take` | there is no session to take it into | 没有可放入的会话 | |
| `why.inbox_empty` | the inbox is empty | 收件箱是空的 | |
| `why.queue_empty` | the queue is empty | 队列是空的 | |
| `why.not_editable_here` | the item holds a character this line cannot show; change it with sitrep edit | 该项含有这一行无法显示的字符；请用 sitrep edit 修改 | New in 1.6.3; not reviewed yet. |
| `why.no_inbox_item` | no inbox item {n} | 收件箱没有第 {n} 项 | |
| `why.no_other_queue` | there is no other queue to send it to | 没有其他队列可以发送 | |
| `why.first` | already first | 已在最前 | |
| `why.last` | already last | 已在最后 | |
| `why.past_shown` | the next place is past the items shown | 下一个位置超出了所显示的条目 | |
| `why.nothing_to` | nothing to {verb} | 没有内容可{verb} | |
| `why.unchanged` | unchanged | 没有改动 | |
| `why.alias_grammar` | a name is lowercase letters, digits and hyphens, starting with a letter (32 at most) | 名称只能用小写字母、数字和连字符，以字母开头（最多 32 个字符） | |
| `why.nothing_to_set` | nothing to set | 没有可设置的内容 | |
| `why.alias_running` | {text} is the name of {label}, which is running | {text} 是 {label} 的名称，而它正在运行 | |
| `why.registry` | Claude Code's live-session registry cannot be read | 无法读取 Claude Code 的在线会话登记 | |
| `why.unusual_copy` | this session's id looks unusual, so it is not copied | 此会话的 id 不寻常，所以不复制 | |
| `why.no_snooze` | {name} does not need you, so there is nothing to snooze | {name} 不需要你，所以无需暂缓 | |

### Messages: what was done, and what a key does

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `say.t_inbox` | t takes an item out of the inbox: i opens it | t 把条目从收件箱取出：按 i 打开收件箱 | |
| `say.no_pin_inbox` | the inbox has no pinned items: {key} works in a session's queue | 收件箱没有固定项：{key} 在会话的队列中使用 | |
| `say.removed` | removed: {item} | 已删除：{item} | |
| `say.nothing_to_prune` | nothing to prune | 没有可清理的内容 | |
| `say.what_id` | session id | 会话 id | |
| `say.what_command` | command | 命令 | |
| `say.copied` | copied the {what}: {text} | 已复制{what}：{text} | |
| `say.branch_copied` | copied the command, as {why}: {text} | 已复制命令（{why}）：{text} | New with Branches (1.6.0); not reviewed yet. |
| `say.branch_opened` | opened a branch of {name} in a new tab | 已在新标签页中打开 {name} 的分支 | New with Branches (1.6.0); not reviewed yet. |
| `say.branch_maybe` | {app} took too long to answer, so a tab for the branch of {name} may have opened; look before you try again | {app} 响应太慢，{name} 分支的标签页可能已打开；重试前请先查看 | New with Branches (1.6.0); not reviewed yet. |
| `say.resume_opened` | resumed {name} in a new tab | 已在新标签页中恢复 {name} | New with resume (1.7.1); not reviewed yet. | |
| `say.resume_maybe` | {app} took too long to answer, so a tab resuming {name} may have opened; look before you try again | {app} 响应太慢，恢复 {name} 的标签页可能已打开；重试前请先查看 | New with resume (1.7.1); not reviewed yet. | |
| `say.crashed` | one: {n} session stopped without ending; sitrep resume --crashed reopens it / other: {n} sessions stopped without ending; sitrep resume --crashed reopens them | {n} 个会话未结束就停止了；sitrep resume --crashed 可重新打开 | New with resume (1.7.2); not reviewed yet. | |
| `say.unbound` | {key} is not bound, ? for help | {key} 没有功能，按 ? 查看帮助 | |
| `say.ended_with` | {who} ended with {items}: p moves them to the inbox | {who} 已结束，还留有 {items}：按 p 移到收件箱 | |
| `filter.nomatch` | no session matches the filter | 没有会话匹配该筛选 | |
| `filter.ended_hidden` |  ({n} ended hidden, press .) | （有 {n} 个已结束的被隐藏，按 . 显示） | |

### The detail view (`v` or space on a session)

The labels down the left (`detail.label.`), what is said after the state (`detail.state.`), the context window line (`detail.ctx.`, where {used} and {window} are token counts such as 80k and 200k, and {age} is a short age such as 2m), and the keys at the bottom (`dhint.`).

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `detail.label.session` | Session | 会话 | |
| `detail.label.message_as` | Agent | 代理名 | The name Claude Code gives the session among its peers, which SendMessage takes. New in 1.6.3; not reviewed yet. |
| `detail.label.branch` | Branch of | 分支自 | New with Branches (1.6.0); not reviewed yet. |
| `detail.label.directory` | Directory | 目录 | |
| `detail.label.state` | State | 状态 | |
| `detail.label.process` | Process | 进程 | |
| `detail.label.quiet` | Quiet | 安静 | |
| `detail.label.context` | Context | 上下文 | |
| `detail.label.pinned` | Pinned | 已固定 | |
| `detail.label.objective` | Objective | 目标 | |
| `detail.label.progress` | Progress | 进度 | |
| `detail.label.now` | Now | 现在 | |
| `detail.label.queue` | Queue | 队列 | |
| `detail.state.dialog` | (waiting at a permission dialog) | （正在权限对话框处等待） | |
| `detail.state.you` | (waiting for you) | （等你处理） | |
| `detail.state.snoozed` | (snoozed until it changes) | （已暂缓，直到它有变化） | |
| `detail.proc.unknown` | not known here | 此处未知 | |
| `detail.proc.pid` | pid {n} | pid {n} | |
| `detail.pinned` | yes: the Objective is kept as set | 是：目标保持你设定的内容 | |
| `detail.queue.some` | {n} items, the first {m} shown | {n} 项，显示前 {m} 项 | |
| `detail.ctx.text` | {used} / {window} tokens  ({pct}% used, {left}% left) | {used} / {window} tokens  （已用 {pct}%，剩余 {left}%） | |
| `detail.ctx.now` |   seen now |   刚刚更新 | |
| `detail.ctx.ago` |   seen {age} ago |   {age} 前更新 | |
| `detail.ctx.none` | not reported yet (the status line records it) | 尚未报告（由状态行记录） | |
| `dhint.back` | esc back | esc 返回 | |
| `dhint.session` | h/l session | h/l 切换会话 | |
| `dhint.jump` | enter jump | enter 跳转 | |
| `dhint.snooze` | z snooze | z 暂缓 | |
| `dhint.queue` | q queue | q 队列 | |
| `dhint.scroll` | j/k scroll | j/k 滚动 | |
| `dhint.ends` | gg/G ends | gg/G 首尾 | |
| `dhint.copy` | y copy id | y 复制 id | |
| `dhint.branch` | b branch | b 分支 | New with Branches (1.6.0); not reviewed yet. |
| `dhint.resume` | R resume | R 恢复 | New with resume (1.7.1); not reviewed yet. | |
| `dhint.lines` | lines {a}-{b} of {c} | 第 {a}-{b} 行，共 {c} 行 | |

### Sizes (the S key)

How much each session shows on the Cards (full, medium, short, compact) and the size of a tile on the Wall (standard, roomy, compact). A note `size: …` appears above the list when a size was chosen.

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `size.label` | size: {name} | 大小：{name} | |
| `size.full` | full | 完整 | |
| `size.medium` | medium | 适中 | |
| `size.short` | short | 精简 | |
| `size.compact` | compact | 紧凑 | |
| `size.standard` | standard | 标准 | |
| `size.roomy` | roomy | 宽松 | |
| `say.table_no_size` | the Table has no size | 表格没有大小可调 | |
| `help.k.size` | size: how much each session shows on the Cards (full, medium, short, compact), or the Wall's tile size | 大小：卡片中每个会话显示多少（完整、适中、精简、紧凑），或总览的卡片大小 | |

### The answers of the commands

The line that appears at the bottom of the dashboard after you snooze, add, move, rename and so on. {label} is the name or short id of a session, {n} a number, {text} and {item} text of the user's own.

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `cmd.queued` | queued on {label} (now {n}) | 已添加到 {label}（现在共 {n} 项） | |
| `cmd.item` | item {n} on {label}: {text} | {label} 的第 {n} 项：{text} | |
| `cmd.moved` | moved to {label}: {item} | 已移到 {label}：{item} | |
| `cmd.pinned` | objective set on {label} | 已固定 {label} 的目标 | |
| `cmd.unpinned` | objective on {label} will be summarized again | {label} 的目标将重新总结 | |
| `cmd.alias.set` | {label} is now called {name} | {label} 现在名为 {name} | |
| `cmd.alias.same` | {label} is already called {name} | {label} 已经名为 {name} | |
| `cmd.alias.taken` | {label} is now called {name}, taken from {from}, which has ended | {label} 现在名为 {name}，取自已结束的 {from} | |
| `cmd.alias.off` | {label} is no longer called {old} | {label} 不再名为 {old} | |
| `cmd.alias.none` | {label} has no alias | {label} 没有名称 | |
| `cmd.snoozed` | snoozed {label} until it changes | 已暂缓 {label}，直到它有变化 | |
| `cmd.unsnoozed` | {label} is no longer snoozed | {label} 不再暂缓 | |
| `cmd.prune.would_mark` | would mark {who} ended | 将把 {who} 标记为已结束 | |
| `cmd.prune.marked` | marked {who} ended | 已把 {who} 标记为已结束 | |
| `cmd.prune.would_ask` | would ask: move {n} item(s) from {who} to the inbox | 将询问：是否把 {who} 的 {n} 项移到收件箱 | |
| `cmd.prune.kept` | kept {n} item(s) on {who} | {who} 的 {n} 项保持不动 | |
| `cmd.prune.would_total` | would mark {marked} ended, would ask about {asked} item(s) | 将标记 {marked} 个为已结束，并询问 {asked} 项 | |
| `cmd.prune.total` | {marked} marked ended, {moved} item(s) moved to the inbox | 已标记 {marked} 个为已结束，{moved} 项已移到收件箱 | |

### The status line under the prompt (what Claude Code shows below your input)

The lines of Objective, Progress and Now use the labels `label.objective`, `label.progress` and `label.now` from the card section above. Where the line has {name} it is the short id of the session, {count} is the number of queue items, {next} the first item, and {inbox} the inbox count.

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `status.objective_unset` | Objective: (set on your first prompt) | 目标：（在你第一次输入时设定） | |
| `status.queue` | Queue [id {name}]: {count} | 队列 [id {name}]：{count} | |
| `status.queue.next` | Queue [id {name}]: {count}, next: {next} | 队列 [id {name}]：{count}，下一项：{next} | |
| `status.queue.inbox` | Queue [id {name}]: {count}  Inbox: {inbox} | 队列 [id {name}]：{count}  收件箱：{inbox} | |
| `status.queue.next.inbox` | Queue [id {name}]: {count}, next: {next}  Inbox: {inbox} | 队列 [id {name}]：{count}，下一项：{next}  收件箱：{inbox} | |
| `status.update` | Update: sitrep {latest} is out (you have {current}); see the README, Updating | 更新：sitrep {latest} 已发布（你用的是 {current}）；见 README 的“更新”一节 | |
| `status.backup` | one: Backup: the last one was {n} day ago (sitrep backup) / other: Backup: the last one was {n} days ago (sitrep backup) | 备份：上一次备份在 {n} 天前（sitrep backup） | |

### The filter

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `filter.count` | ({a} of {b}) | （{a}/{b}） | |
| `filter.typing` | filter, enter keeps, esc cancels, ctrl+u clears: {text}  {count} | 筛选，enter 保留，esc 取消，ctrl+u 清空：{text}  {count} | |
| `filter.typing.short` | filter, esc cancels: {text}  {count} | 筛选，esc 取消：{text}  {count} | |
| `filter.typing.min` | /{text}  {count} | /{text}  {count} | |
| `filter.kept` | /{text}  {count}  esc clears the filter | /{text}  {count}  esc 清除筛选 | |
| `filter.kept.short` | /{text}  {count} | /{text}  {count} | |

### Prune screen

The screen that asks before sessions that are gone are marked ended and their queue items moved.

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `prune.title` | Prune the sessions that are gone | 清理已不存在的会话 | |
| `prune.looking` | looking… | 查找中… | |
| `prune.working` | working… | 处理中… | |
| `prune.y` |   y   mark them ended, and move their queue items to the inbox |   y   标记为已结束，并把它们队列中的条目移到收件箱 | |
| `prune.n` |   n   mark them ended, and leave the items where they are |   n   标记为已结束，条目留在原处 | |
| `prune.esc` |   esc cancel |   esc 取消 | |
| `prune.hint` |  y yes  n keep items  esc cancel  |  y 是  n 保留条目  esc 取消  | |
| `prune.hint.busy` |  prune  |  清理  | |

### Jump

What the dashboard says when it jumps to the terminal of a session, and why it cannot.

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `jump.done` | jumped to {label} | 已跳转到 {label} | |
| `jump.not_installed` | {name} is not installed | 未安装 {name} | |
| `jump.cmd_msg` | {name}: {msg} | {name}：{msg} | |
| `jump.cmd_failed` | {name} failed | {name} 执行失败 | |
| `jump.nowhere` | not in tmux, cmux, iTerm2 or Terminal: run the dashboard inside one to jump | 不在 tmux、cmux、iTerm2 或 Terminal 中：请在其中之一里运行看板才能跳转 | |
| `jump.no_process` | sitrep does not know this session's process | sitrep 不知道此会话的进程 | |
| `jump.several` | several terminals are attached to this session | 有多个终端连接着此会话 | |
| `jump.nopane` | not in a pane here | 这里没有对应的窗格 | |
| `jump.nopane.attach` | not in a pane here; if it runs in the background, open it with: claude attach {id} | 这里没有对应的窗格；如果它在后台运行，请用 claude attach {id} 打开 | |
| `jump.nopane.cmux` | not in a pane here; cmux said: {err} | 这里没有对应的窗格；cmux 说：{err} | |
| `jump.nopane.attach.cmux` | not in a pane here; if it runs in the background, open it with: claude attach {id}; cmux said: {err} | 这里没有对应的窗格；如果它在后台运行，请用 claude attach {id} 打开；cmux 说：{err} | |
| `jump.macos` | macOS did not let this terminal control {app}: allow it in System Settings > Privacy & Security > Automation | macOS 不允许此终端控制 {app}：请在“系统设置 > 隐私与安全性 > 自动化”中允许 | |
| `jump.ask_failed` | could not ask {app}: {err} | 无法询问 {app}：{err} | |
| `setting.queue_items` | how many queue items a listing shows | 列表中显示的队列项数 | |
| `setting.status_lines` | which lines of the status line's block show | 状态栏显示哪些行 | |
| `setting.highlight_seconds` | how long a session counts as recently active, in seconds (0 turns the highlight off) | 会话在多少秒内算“最近活跃”（0 为关闭高亮） | |
| `setting.highlight_sgr` | the highlight, as terminal SGR codes | 高亮使用的终端 SGR 代码 | |
| `setting.attn_fade` | how long a session that needs you keeps the needs-you color, in seconds (0 never fades) | 待审核颜色保留多少秒（0 为不褪色） | |
| `setting.debounce` | the seconds between two summaries of a session (0 turns the wait off) | 两次摘要之间相隔的秒数（0 为不等待） | |
| `setting.check_updates` | look once a day for a newer release | 每天检查一次是否有新版本 | |
| `setting.theme` | the dashboard's color theme | 看板的配色主题 | |
| `setting.colors` | single colors of the theme | 覆盖主题中的单个颜色 | |
| `setting.tui_interval` | how often the dashboard refreshes | 看板的刷新间隔 | |
| `setting.tui_readonly` | the dashboard and the color tool have no key that changes state | 看板和配色工具没有任何会改变状态的按键 | |
| `setting.tui_bell` | the dashboard rings the bell when a session starts needing you | 有会话开始需要你时，看板响铃 | |
| `setting.tui_hints` | the dashboard's bottom row names the keys when it is idle | 看板空闲时，底部一行提示按键 | |
| `setting.tui_mouse` | a click in the dashboard selects a row, and the wheel scrolls | 在看板中点击可选中一行，滚轮可滚动 | Changed in 1.6.4 (the wheel); not reviewed yet. |
| `setting.tui_splash` | a radar sweeps while the dashboard starts; any key skips it | 看板启动时显示旋转的雷达；按任意键跳过 | New in 1.6.6; not reviewed yet. |
| `setting.tui_wheel` | with the mouse on, the most steps a second the wheel makes in the dashboard | 开启鼠标时，看板中滚轮每秒最多移动的步数 | New in 1.6.5; not reviewed yet. |
| `setting.log` | keep a history log of every change (it holds the text of items) | 保留每次变更的历史记录（含队列项的文字） | |
| `setting.log_max` | the most megabytes the history log holds | 历史记录最多占用的兆字节数 | |
| `setting.log_days` | the most days an entry of the history log is kept | 历史记录条目最多保留的天数 | |
| `setting.queue_nudge` | the hooks tell Claude how many items are queued, so that it asks you before it starts the next | 钩子告诉 Claude 队列里有几项，让它开始下一项前先问你 | |
| `setting.backup_warn` | say so when the last backup is more than this many days old (0 never says so) | 上次备份超过这么多天时提醒（0 为不提醒） | |
| `setting.lang` | the language of the dashboard's own words | 看板自身文字使用的语言 | |
| `setting.summary_lang` | the language of the three lines of a summary | 摘要三行文字使用的语言 | |

### Errors of a refresh and the help bar

| Key | English | 中文 (draft) | Your correction |
| --- | --- | --- | --- |
| `msg.error` | error: {err} | 错误：{err} | |
| `msg.error.old` | error: {err} (showing data from {secs}s ago) | 错误：{err}（显示的是 {secs} 秒前的数据） | |
| `verb.jump` | jump | 跳转 | |
| `help.bar` |  keys   any key closes this list |  键位   按任意键关闭此列表 | |
| `help.bar.scroll` |  keys   j/k scroll ({a}-{b} of {c})   any other key closes |  键位   j/k 滚动（第 {a}-{b} 行，共 {c} 行）   按其他任意键关闭 | |

## Notes from a persona run (not a native reviewer)

`docs/personas/chinese.md` is a brief for a Claude subagent that reads the screens as a Chinese developer. Its notes are a guess, not a review, and where it disagrees with the draft above, the native reader decides. It found these doubts, from most to least sure:

| Key words | In the draft | The persona would write | Why |
| --- | --- | --- | --- |
| `1-9 取出` and `t` in the inbox | 取出 | 移入 | 取出 reads as taking an item out of the session, which is the reverse; the help already says 放入所选会话, and the question says 移到 |
| The Wall's tab name | 看板 | 总览 (done, the reviewer agrees) | 看板 means a kanban board, and the Wall is an overview |
| The Table's column for the Now line | 当前 | 现在 (not done: the reviewer prefers 当前) | 当前 can mean the current session, and the cards say 现在 for the same field |
| Sort by activity | 活动 | 最近活动 | The color gallery already says 最近活动 |
| The label's colon | `目标： …` | `目标：…` | Chinese puts no space after a fullwidth colon; a space stays between a Latin word or number and Chinese |
| Stranded | 滞留 | no better word found (被遗留, 待迁移) | Understood, a little stiff |
| Help line for `?` | 此列表，任何界面都可打开 | 显示本帮助，任何界面都可打开 | 此列表 reads like a translation |

The persona kept 可能空闲, 队列, 筛选 and 收件箱.
