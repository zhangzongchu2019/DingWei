# B1 绑定表撤修刀（红在业务断言，恢复绿）

环境：官方 Go 1.22.2，PG strict，隔离 HOME、短 TMPDIR，knife worktree /tmp/qwen-imgprobe/knife-binding @ 658c69b5f。每刀去掉一处守卫→跑对应用例必红→git checkout 恢复→复跑绿。原始日志 binding-knives.log。

| 刀 | 撤掉的守卫 | 必红业务断言 | 恢复 |
|---|---|---|---|
| K-BIND-1 | CompleteMediaBinding 异 manifest 冲突守卫（return ErrMediaBindingConflict → return nil） | feishu_inbound_media_test.go:71 swapped manifest err=<nil> want conflict | ok rc0 |
| K-BIND-2 | MarkMediaDispatched 的 state='stored' 守卫（WHERE id=$1 AND state='stored' → WHERE id=$1） | feishu_inbound_media_test.go:99 re-dispatch err=<nil> want ErrMediaState | ok rc0 |
| K-BIND-3 | MarkMediaTerminal 墓碑保留（UPDATE SET state → DELETE，参数同步改 id） | feishu_inbound_media_test.go:129 tombstone replay created=true（墓碑被物理删除，重放复活） | ok rc0 |
| K-BIND-4 | RecoverableMediaBindings 的 pending 恢复（state IN ('pending','stored') → state IN ('stored')） | feishu_inbound_media_test.go:167 recoverable=1 want 2（pending 不再被恢复） | ok rc0 |

说明：K-BIND-3 首次尝试只改 SQL 不改参数，红在 `mismatched param and argument count`（SQL 参数错，非业务断言），判为无效刀；已修正为 UPDATE→DELETE 同时把参数 (id,state) 改 (id)，使 DELETE 合法执行、墓碑被删，红在「重放复活」业务断言。日志保留首次无效尝试与修正后两段以供核。
