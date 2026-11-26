# S-KB-POC-KICKOFF-20261126 开工交付

**本次开工范围已完成**：对齐/里程碑/最小骨架与规定门完成，交别席复核；完整K1尚未完成，不宣称自验收通过。

## 输入与本次源

- 基线：`bce1e1ee2eba1dfd9a003d5886ebab37a78f1956`；分支 `coder56solzzc/kb-poc-k1-20261126`。
- 冻结设计：`2e8f6561bd3c2950f9b60b98a488de970a4fc421`；预研：`c37a01d9a9a8ac1203925b26d9b404873d64b284`。
- 产品初稿 `44d99cf7950c70e7fe2719b0e35fce4967f1d823`、隐藏路径补强 `eca6bc44bb6940867181b45ca97aa258cc159c9b`；测试初稿 `da61ae81da6662954b8c843d05847a3c5349a0a1`、补格 `028a45f2872c1b18530a0e849c5102ebfbca54d1`；最终门源 `f0f8655d7a23fec07e2c0b3e462c9e01f2534e25`（对齐/规格/README亦已提交）。交付最后一提交只收本报告/证据/任务T-05回写。
- 对齐及里程碑主件：`docs/design/KB-POC-KICKOFF-20261126.md`；代码 `internal/kbpoc`；工具说明 `tools/kb-poc/README.md`。

## 派单逐项交付

| 项 | 本次结果 | 明确未做 |
|---|---|---|
| 旧设计→新main | 对照旧03b248ba到bce1e1ee；datad与specread均零差异，列Meta不持久/Query全目录/审计不失败关闭、Console/PWA/NP身份/归档/helper少升级等影响 | 不改冻结2e8f分支、不改原KBProvider或线上配置 |
| K1～K4 | 每段交付/可判定格/刀/人日/依赖完整；K1 3～5、K2 1.5～3、K3 1～2、K4 1～2，合计6.5～12人日 | 不把6.5～12当完整一期工期，也不把骨架门当K1已交 |
| K1接口/目录/常量 | 新包纯路径gate、四ref/三件/排除常量，Snapshot/Reader/ContentGate/Builder草案；正式负测8例、七把刀 | 无Git reader、内容/Meta/锚实现、索引/换代、query/fetch、UI、后台进程或服务注册 |

基线→门源 **14件全新增，既有文件修改/删除0/0**。报告与证据也只新增；T-05只写本次新建任务文件。未改go.mod/go.sum、VERSION、helper、datad、m8、Console、文件服务或部署。新包仅stdlib，无外部组件/新依赖/新增服务进程。

## 决策待定与默认窄范围

D-K1-01：main有根runbooks 128项，另有docs/runbooks 23项（Git tree元数据）。冻结设计列根runbooks，建议组长明确是否将docs/runbooks纳入main/preprod；**本次代码默认拒该别名**，不阻塞按窄范围做将来K1。tasks仍仅根runbooks，不能顺带扩。其余原PM-KB-01～05仍待原设计裁定。

四ref当前均在wego-ai/dingwei，source-audit.json记录本席只读元数据：main bce1e1ee（29574路径），preprod 49c1257d（1204），rulings 785b38ba（2368），tasks/v0.1-B fb20373e（8437）。NUL解析，不受Git路径引号/换行影响。此为**全部tree路径数**，不是候选数、正文体量或权限结论；未读取raw/凭据/禁读恢复文件正文。

## 测试、变异与隔离边界

最终门汇总在 GATES.json，原始日志/命令/UTC/UID/白名单环境在 evidence/。普通UID1001、lock Python venv、隔离HOME、短TMPDIR、TZ=UTC；HUB_TEST_PG_STRICT=1/skip_ok=0，不透传在线helper或生产凭据。

| 门 | 读数 |
|---|---|
| `scripts/run-build-tests.sh` | **rc0**，557.311s；claude/codex各1368/1368、inventory100；另Python27文件/313用例、shell2门；不以Go包测试代替 |
| 新包 kbpoc | 8 PASS / 0 FAIL / 0 SKIP |
| 既有 datad整包 | 51 PASS / 0 FAIL / **12 SKIP**；下表逐名 |
| 当前七刀＋隐藏目录回退刀 | 七刀各rc1且业务红，总控rc0；另撤泛化隐藏路径修复亦rc1，恢复新包rc0 |
| OpenSpec 1.16.0 strict | 71 PASS / 0 FAIL（基线69 + 新基线spec/新change各1） |

本次没有启动新服务/端口/采集器，没有真实Git沙箱reader或进程清理可验，不能把纯函数测试写成“真实clone采集已通过”。full canonical 的本地测试夹具由隔离环境管理，实际命令见日志。本次不做浏览器（无页面改动）、不访问现网、无helper升级。后续完整K1须新增本机clone、真实HOME不写、blob读取计数和限额、原子代际与PID收尾等正式用例，清单见主件及未勾T-06～08。

### datad 12个具名 SKIP

均因 **DATAD_TEST_PG_DSN未配置**；三角色ACL/GC面另依赖 DATAD_TEST_PG_ASSIGN_DSN、DATAD_TEST_PG_GC_DSN 和回溯造账的 DATAD_TEST_PG_SETUP_DSN。没有连接真实datad库，也没创建或申请这些生产凭据。本单只新增纯路径骨架、datad未改；MemStore通过不能代替下面真实PG/ACL证明。`HUB_TEST_PG_STRICT` 不是这些旧测试的门控，不把该环境值写成“datad PG已strict通过”。

1. TestPGAssignFull
2. TestPGA2ConcurrentUnique
3. TestPGACLThreeRoles
4. TestPGRoleNoLeak
5. TestPGGCFirstResults
6. TestPGMigrateOnly
7. TestPGB3CrossTask
8. TestPGB4PutAssignInterleave
9. TestPGC1CrossTaskConcurrentSameRID
10. TestPGC1ResponseLossRetry
11. TestPGC1LockOrderNoDeadlock
12. TestPGIntegration

### 当前七刀红句

| 撤掉 | 正式测试 | 必须命中的业务红句 |
|---|---|---|
| ref白名单 | TestApprovedRefMatrix | unapproved ref admitted |
| 任意深度raw拒绝 | TestRawAtEveryDepth | raw admitted |
| 三件证据限制 | TestEvidenceNamesOnly | evidence scope widened |
| tasks仅runbooks | TestTasksRunbooksOnly | tasks scope widened |
| 普通Git mode限制 | TestGitModes | unsafe Git mode admitted |
| 敏感/禁读路径限制 | TestSensitivePathsBeforeEvidence | sensitive path admitted |
| 规范Git路径限制 | TestCanonicalGitPath | noncanonical Git path admitted |

每刀锚计数恰好1，否则报错；Go overlay只写临时文件，原件不修改，恢复后完整新包过。

补反例：开发源6882959fd上新增 `.aws/.kube/.config/.claude/.codex` 用例，先红于 `sensitive path admitted: openspec/.aws/README.md`（hidden-before，rc1）。产品改为保守拒所有隐藏路径段后，最终源再用overlay把判断恢复为仅 `.env`，同句业务红、恢复绿（hidden-rollback-final，总控rc0，子刀rc1/恢复0）。初轮canonical属于688开发记录，最终以f0f8655d的canonical-final为准。它们**不覆盖尚未实现的内容安全/Meta/deploy/先授权/统一拒收/审计/换代**；这些刀明确分配到K1/K2/K3/K4，不借现有七刀冒称全PoC验收。

## 验证与下一步

`python3 docs/reviews/kb-poc-kickoff-20261126/VERIFY.py` 离线核证据SHA、门读数、输入commit与新增范围。重放相关Go/七刀/strict及完整canonical的方式见工具README与GATES命令；不能把原始日志里的私有临时工具路径误当部署路径。跨机器须准备对应lock venv/Go/OpenSpec，不照搬在线环境。

开工单交件后等待组长核对/另令完整K1，不自动实现reader，不启用生产。若r67令到即暂停本单，保留提交/日志及本席测试PID真实状态，先做r67，不操作在线服务。不部署、不推main、不改别席冻结件。send.py派单/交件通信与隔离测试链路分离。

最终canonical UTC：2026-11-26T13:54:03.940433+00:00 ～ 2026-11-26T14:03:21.249964+00:00。最终源与交件的产品/测试差异为0；首轮688开发日志仅历史记录，不与最终读数混报。

证据说明：原go-final启动记录dirty=true，业务rc0仍保留但不充当最终源证明；相关Go门另在独立清洁detached f0f8655d7上重跑（go-final-verified）。未改原始dirty标志，完整canonical/七刀/补充刀/strict沿用其同一源clean启动的原始证据。
