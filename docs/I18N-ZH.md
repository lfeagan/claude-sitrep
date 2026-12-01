# Chinese wording to review (zh-Hans, draft)

These are the words that the dashboard shows when `SITREP_LANG=zh_CN` (or the locale is Chinese). I wrote the Chinese as a first draft, and it needs a native reader. For each line, please say if it is right, or write what you would say. The English is on the left so you can see what it means; the third column says where it appears.

You do not need to read any code. Send the corrections as a list (the key, and the new Chinese), or write them in the last column.

## What to look at first

1. **"需要你" (need you).** `● 2 个需要你` is the count of sessions that are stopped and waiting for the user. Is this the natural way to say it? Another way would be "待处理" or "等你回复".

2. **"滞留" (stranded).** Queue items that were left behind when a session ended. Is "滞留" clear, or is there a better word?

3. **"可能空闲" (idle?).** In English "idle?" means the session is working but its transcript has been quiet for ten minutes, so it may have been interrupted. The question mark says "maybe".

4. **"看板" for the Wall tab.** It is a screen of tiles, one per session. "看板" suggests a kanban board; "总览" or "平铺" are other choices.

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
| `tab.wall` | Wall | 看板 | The three tabs at the top left. | |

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
| `cluster.need` | ● {n} need you | ● {n} 个需要你 | Top row: how many sessions are waiting for the user. The ● is part of it. | |
| `cluster.running` | {n} running | {n} 个运行中 | Top row: how many sessions are running. | |
| `cluster.ended` | {n} ended | {n} 个已结束 | Top row: how many sessions have ended. | |
| `cluster.inbox` | inbox {n} | 收件箱 {n} | Top row, on the Table and the Wall: how many items are in the inbox (the list of work that has no session yet). | |
| `cluster.stranded` | {n} stranded (p) | {n} 项滞留 (p) | Top row: items left in the queues of ended sessions. (p) is the key that moves them to the inbox. | |
| `cluster.backup` | backup {n}d old | 备份已 {n} 天 | Top row: the last backup is {n} days old. | |
| `cluster.stale` | ! data {age} old | ! 数据 {age} 未更新 | Top row, in red: the numbers on screen have not been refreshed for {age} (12s, 3m, 2h). | |
| `cluster.waiting` | waiting for sitrep… | 等待 sitrep… | Top row, at start: nothing has been read yet. | |
| `cluster.demo` | DEMO: made-up sessions | 演示：示例会话 | Top row, when the sessions are made up for a demo. | |
| `cluster.demo.short` | DEMO | 演示 | Top row, when the sessions are made up for a demo. | |

### The keys at the bottom

| Key | English | 中文 (draft) | Where it appears | Your correction |
| --- | --- | --- | --- | --- |
| `hint.quit` | :q quit | :q 退出 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.jump` | enter jump | enter 跳转 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.sort` | s sort | s 排序 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
| `hint.size` | s size | s 大小 | The bottom row, when nothing else is happening: a key, then what it does. The key stays in Latin letters. | |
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
