# S-R64A-FIX 实现与自测交审

基 main `2c16b482f210a4a454032aff9353a113cf5510fc`，只交工作分支 `coder56solzzc/r64a-fix-20261123`；不部署、不推 main，结论待独立复核。先行 S-R64-DESIGN 小修已交 `73cfe6e6295e6697e11a716df0c13d1e4867788f`，本分支不混入设计件。

## 修复与提交

- `3de5944727101f402403cb93f43fdf605bc3c162`（产品）：reply_to_origin 重建后台 context 时传 job.sourceAgentID、KeyID、Session；原请求只决定回程目标，不能充当当前发送者。CLI 缺省不用可写 opener/Migrate，显式 apply 保留现状。
- `f522c2e49056f5833b308158ef1273391f2cd1cc`（产品）：为只读 SQLite 增加 SHM 保护。
- `97f1f694c88002202065c09a285b507d293226f1`（测试）：真实已认证 A→B 请求、B 的 AMR 普通输出→A，直接读 durable reply，断言 source_agent_id 为 B 而非 A；两截止来源的独立 CLI 子进程物理/逻辑零写、缺库与旧结构拒绝。
- `481f9e88189cb02535c7f47e6f81f624d851fab8`（产品）：兼容性检查发现全局 readonly_shm 会让已关闭 WAL 库的旧只读检查拒绝；改为归档专用 OpenSQLiteZeroWrite，普通 OpenSQLiteReadOnly 不变，旧用例恢复。

产品与测试分别提交；后续仅规格、报告、日志。

## 身份边界

新回归 `TestR64AReplyToOriginPersistsTurnSenderIdentity` 不手工填 reply/source ID：经过真实认证 WS、可靠请求投递、AMR turn_completed，再读取 SQLite durable reply。原请求身份断言是 A，reply 身份断言是 B。实现只携带入口冻结值，不读取原请求 SourceAgentID，不新增端点身份查询；缺身份沿既有 fail-closed 逻辑。既有同名重注册/部分 turn、通知身份防串投回归仍由 internal/m8 全包覆盖；新测试自身不声称复现同名重注册竞态。

## 物理零写边界

缺省 preview 用转义的字面 URI，mode=ro、query_only、readonly_shm=1；不存在的库、旧结构、不可只读打开的 WAL 元数据均拒绝，不创建或迁移，不降级。显式 apply 仍需原有 operator/资格/expected-total 保护。

测试保持独立 writer 打开的已提交 WAL，独立 CLI 进程读取候选 total=3；比较 DB、WAL、SHM、其余目录文件的 SHA256/size/mtime/mode 以及父目录 mtime。预先故意删去 0082 迁移账本行，预览不得修复；另查原 delivery 状态和 apply 审计零变更。缺库/旧结构还使用含 `?`/`#` 的字面路径，防 URI 参数串入。

这是独立运维 CLI 进程的承诺；同进程已缓存可写 SHM 的 writer 不属于严格 opener 使用方式。严格模式可能拒绝没有可读 SHM 的已关闭 WAL 库，不能为提高可用性自动创建文件；本片不提供对活跃库使用 immutable 的降级。未对生产库执行 CLI。

SQLite 驱动固定 modernc.org/sqlite v1.34.1，选项依据模块 Unix VFS 与 testdata/tcl/walro.test；[SQLite WAL 文档](https://www.sqlite.org/wal.html)说明只读 WAL 所需元数据条件，[URI 文档](https://www.sqlite.org/uri.html)说明 immutable 会禁用锁和变化检测，因此不用于运行中库。未升级依赖。

## 变异

隔离 worktree，同一组新增测试，详见 evidence/KNIVES.json 和原始日志。每把刀恢复源码后校验工作树零差异。

| 刀 | rc | 红句 |
|---|---:|---|
| 去掉回程冻结身份传递 | 1 | R64A_REPLY_SENDER_IDENTITY |
| CLI 恢复基线可写打开 + 无条件 Migrate | 1 | R64A_DRY_RUN_PHYSICAL_WRITE |
| 去掉 readonly_shm | 1 | R64A_DRY_RUN_PHYSICAL_WRITE（SHM 摘要改变） |
| 恢复回程 | 0 | 定向绿 |
| 恢复归档 | 0 | 定向绿 |

最初 mode=ro 的物理失败与全局 SHM 方案的兼容性失败分别保留日志；它们是已修复探索读数，不计最终门绿。

## 门与 SKIP

完整 run-build-tests rc0，helper 两 profile 各 1299，Python 27 文件与 shell 2 套完成；OpenSpec strict 57/0。三包 PG strict 全包均 rc0，详细命令/UTC/耗时见 GATES.json，含子项与顶层计数见 SUMMARY.json，逐项跳过原因见 SKIPS.json。

- cmd-workpulse：顶层 {'pass': 185, 'fail': 0, 'skip': 8}；含子项 {'pass': 297, 'fail': 0, 'skip': 8}。
- internal-m8：顶层 {'pass': 1007, 'fail': 0, 'skip': 27}；含子项 {'pass': 1684, 'fail': 0, 'skip': 45}。
- internal-store：顶层 {'pass': 432, 'fail': 0, 'skip': 5}；含子项 {'pass': 705, 'fail': 0, 'skip': 5}。

所有 Go 测试由 UID1001 普通用户运行，HOME 隔离、Go 缓存复用、无生产 DSN，HUB_TEST_PG_STRICT=1 / HUB_TEST_PG_SKIP_OK=0。无真机、部署或生产验收；不涉及浏览器场景。测试子进程 helper 在父进程常规枚举时有显式 SKIP，实际 dry-run 父用例会启动它执行。其余 SKIP 包括冻结旧二进制、专用浏览器/实际 helper 集成、性能/故障矩阵及未裁定旧任务格；部分跨运行时用例由 canonical shell 门执行，未独立执行的可选矩阵不声称已验收。没有因 PostgreSQL 无法启动而跳过本次 PG 门。

复核：`python3 docs/reviews/r64a-fix-20261123/VERIFY.py`。证据自校验不替代独立复核。
