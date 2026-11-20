# F1 round1 环境红归因与残留处置（2026-11-20T09:2xZ）

## 读数
- F1 focused count3（focused-extseat-count3.log，rc=1）：唯一 FAIL＝TestReviewDedupGroupExpiresWhileWaitingForFreshAGLock 第 1 轮（3.09s，起库阶段失败，非业务断言）；第 2 轮 PASS 12.36s、第 3 轮 PASS 12.90s。其余 131 PASS／0 SKIP。
- F2 extshared count1 rc=0；F3 focused race rc=0（0 DATA RACE）。
- 锚：HEAD b5a276e270b5cdd172e643370010f9e3f42489be（focused-head.txt）；窗口 2026-11-20T08:50:59Z～09:12:05Z。

## 失败机理（日志逐字）
- pgtest 起 PG 失败（端口 41423）：FATAL lock file "/tmp/.s.PGSQL.41423.lock" already exists；HINT Is another postmaster (PID 551854) using socket file "/tmp/.s.PGSQL.41423"。
- 失败格留证目录 RUNTIME=/tmp/dingwei-pgtest-2132706109、LOGDIR=/tmp/dingwei-pgtest-log-909441021 在本席 09:19Z 核查时已不存在（同 run 后续用例清扫）；失败全文已在 gate log 内留存。

## 残留归属（本席自身历史泄漏，非他席）
- /tmp/.s.PGSQL.41423.lock 逐字：PID 551854；datadir /tmp/r60rev1/tmp/dingwei-pgtest-1839370479/data；start 1794878843（2026-11-17T01:27:23Z）；port 41423；socketdir /tmp。r60rev1＝本席 R60 复核隔离 TMPDIR。
- /tmp/.s.PGSQL.42503.lock 逐字：PID 106366；datadir /tmp/rv8/dingwei-pgtest-1308131819/data；start 1794645907（2026-11-14T08:45:07Z）；port 42503；socketdir /tmp。rv8＝本席更早复核隔离 TMPDIR。
- 两 PID 于 09:19Z～09:2xZ 两次 ps 核验均已不存在（非僵尸）；全机当前 0 个存活 postgres/pg_ctl 进程。
- 成因类：容器 PID 1 为 sleep infinity 不收孤儿 ⇒ pgtest postmaster 泄漏后长期存活，随机端口撞上 stale socket 即起库失败。与旧平台 pgtest-reap 家族同类；本单不修 pgtest 本体，仅处置本席残留并披露。

## 处置（增量判）
- 处置前 socket 清单：41423（Nov 16 17:27 PST）＋42503（Nov 14 00:45 PST）两组，均死 PID。
- 删除：/tmp/.s.PGSQL.41423{,.lock}、/tmp/.s.PGSQL.42503{,.lock}（仅本席死残留，未动任何存活进程）。
- 处置后清单：空（见本件末追记）。
- 代码零改动：service.go 等 sha256 与 focused-source-sha.txt 逐字同（r2 起跑了 focused-source-sha-r2.txt 复核）。
- 决定：F1 整体重跑 round2（同口径 count3、同隔离 env、串行 -p 1）；F2/F3 读数沿用 round1（同 HEAD 同源码，rc=0）。round1 日志原样归档不覆盖。
