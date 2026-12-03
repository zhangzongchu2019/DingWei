# B1 绑定表批（np_feishu_media_binding / PG 0125）

状态：候选，待独立复核。基线 main 1d5941bc。本批只加绑定表与状态机存储，不改入站派发接线（下一批）。

## 交付物

- internal/identity/feishu_inbound_media.sql 与 internal/store/migrate/migrations/0125_feishu_inbound_media.sql（逐字节相同，cmp 核过）。
- internal/identity/feishu_inbound_media.go：MediaBinding/MediaAsset；AcceptMediaBinding（pending，幂等受理）→ CompleteMediaBinding（pending→stored，同 manifest 幂等、异 manifest 冲突）→ MarkMediaDispatched（stored→dispatched，一次）；MarkMediaTerminal（pending|stored→failed/expired 墓碑）；MediaBindingByMessage；RecoverableMediaBindings（pending|stored 且未过期，崩溃恢复）。
- internal/identity/pgstore.go：PGSchemaSQL 追加 FeishuInboundMediaSchemaSQL；pgRequiredTables 增 np_feishu_media_binding。
- 迁移账本断言同步（migrate_test/ledger_test/domains_test/consent_test、cmd/workpulse/migrate_refuse_test、internal/m8/claim_client_integration_test）：账本 26→27、Hub 域 25→26、双轨表 66→67、升级场景 +53→+54 表/+23→+24 条。
- internal/identity/feishu_inbound_media_test.go：5 用例（受理完成幂等冲突、派发一次、墓碑、恢复、非法输入）。
- openspec/changes/feishu-image-slice1（proposal/tasks/design/context/specs，首片收窄，引用冻结设计 a8db63c8）。

## 状态机与设计对齐

设计 FIMG-004 命名 media_pending/validated/bound/expired；本实现映射 pending=media_pending、stored=validated、dispatched=bound、failed=rejected、expired=expired。唯一索引 (bot_channel_id,message_id,image_key) 保证受理与完成幂等；墓碑覆盖去重窗口，重放不重下载/不重投。pending 为受理持久记录，崩溃后 RecoverableMediaBindings 续投（pending 续下载、stored 续派发），dispatched/terminal 不返回。

## 关键修复

schema 注释内不得含分号：identitytest/pgschema.go 按 `;` 切分后再剥 `--` 注释，注释内分号会把注释后半截当 SQL（实测 syntax error at "terminal"，级联红 identity/workpulse/m8）。已把注释分号改句号。

## 门（官方 Go 1.22.2，PG strict，剥继承变量、隔离 HOME、短 TMPDIR、-p 1 串行）

- internal/store/migrate：ok 293.847s
- internal/identity：ok 939.233s（含 5 绑定用例；宿主慢，-timeout 30m）
- internal/m8 -run TestDeviceClaimAcrossActualClientAndPostgres：ok 91.381s
- cmd/workpulse：ok 1153.718s（短 TMPDIR=/tmp/qwt.IJOiJN 15B 复跑整包 rc0；首轮唯一红为 Unix socket 路径超长，非本改）

### workpulse socket 路径说明

首轮 TMPDIR=/tmp/qwen-imgprobe/shorttmp（28B）下 TestNotifySocketFirstStopPreservesNewListenerAtReboundPath 红：`listen unix .../TestNotifySocket...3120860835/001/notify.sock: bind: invalid argument`。该测试名长，socket 全路径 >108B Linux 上限；internal_notify_test.go 与本改无关。canonical run-build-tests.sh 即用 ≤40B 短 TMPDIR 规避。改用 TMPDIR=/tmp/qwt.IJOiJN（15B）复跑 workpulse 整包：ok 1153.718s rc0，socket 测试转绿，确认为路径长度环境因素、与本改无关。

## 撤修刀（红在业务断言，恢复绿）

见 BINDING-KNIVES.md / binding-knives.log：K-BIND-1 去冲突守卫、K-BIND-2 去派发一次守卫、K-BIND-3 墓碑改 DELETE、K-BIND-4 恢复去 pending。
