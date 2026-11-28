# S-GROUP-COMM-ANY-ALLOW-20261127 — 实现＋自测报告

- 席位：qwen38mvb4.zzc（承办）
- 基线：main `3ee430cfc95f11b1543e060eb227d0e4793241aa`
- 分支：`qwen38mvb4/group-comm-any-allow-20261127`
- 期限：2026-11-27T20:00:00Z
- 范围：内部＋外部通信授权「按组生效（any-allow）」小修；实现＋自测；**不部署**。
- 业主裁定原话：「可以 imagemvd 是组内互通的，他们之间不论是谁当组长，不都一样吗？」

## 结论

PASS（自测）。产品改动 2 件（`internal/identity/group.go`、`internal/identity/communication.go`），
测试改动 4 件。内部 `AgentsCanCommunicate` 与外部 `AuthorizeCommunicationTx` 同口径改为按组生效；
在线清单／目标目录因共用同一授权函数自动同步，无需另改。七把撤修刀均红于业务断言、恢复绿。
全门复跑读数见 §6。

## 改法一句

把「任一共同 leader_only 组且双方非组长 ⇒ 整体拒」改为「leader_only 只约束经由该组的通信；
只要存在一个共同组允许直连（开放组，或 leader_only 但一方是该组组长）即放行，并以该组为本次
授权／路由归属；无任何允许组时才拒」。

## §1 根因与产品改法

根因（派单已定位，本席实核）：
- `internal/identity/group.go` `AgentsCanCommunicate`：遍历共同组，遇 leader_only 且双方非组长
  原为 `return false, nil`（一票否决）。
- `internal/identity/communication.go` `AuthorizeCommunicationTx`：原置 `blocked=true`，循环后
  `if blocked { return out, deny }`（同样一票否决，且压住其后的 AG 临时配对授权）。

改法（最小）：
1. `group.go`：leader_only 阻断分支由 `return false, nil` 改 `continue`；循环对任一允许的共同组
   置 `allowed=true`，遍历结束返回 `allowed`。doc 注释同步改为按组生效语义。
2. `communication.go` `AuthorizeCommunicationTx`：删除 `blocked` 变量与循环后的 `if blocked` 拒分支；
   leader_only 阻断组改 `continue`（跳过该组）。`selected` 取第一个允许组（direct 模式）或匹配
   `choice.Ref` 的组（group 模式）。 ordinary 查询本就以 `NOT EXISTS(np_temp_group)` 排除 AG 镜像，
   故普通组无允许组时仍自然回落到 AG 临时配对查询——**临时编组逻辑零改动**。
3. `communication.go` `RecheckCommunicationTx`：仅补注释（行为不变，见 §3）。

权限边界不变：租户准入、主体认证、锁序（两端 `ORDER BY a.id`）、AG 真实双成员配对、跨 owner 等
前置检查全部保留；本改只放宽「leader_only 的一票否决」，不新增任何降级或通用放行。

## §2 可见性／目标目录同口径

在线清单与所有路由前置共用 `AgentsCanCommunicate`（外部经 `ExternalAgentsCanCommunicate` →
`AuthorizeCommunicationTx(direct)`），故 §1 两处核心改动即令「能发⇔能看到」同步，无需另改目录代码。
实核调用点（r64b 同源，行号对基线 3ee430cf）：
- `internal/m8/newplat_directory.go:83`（在线清单）
- `internal/m8/newplat_grouping.go:43`（路由前置）
- `internal/m8/inbox_lag.go:236`
- `internal/m8/view_mention_reply.go:241`（mention 目录）
- `internal/m8/outbound_recovery.go:131`、`:244`
- `internal/identity/group.go:368` `MentionCandidates` 亦调 `AgentsCanCommunicate`。

## §3 RecheckCommunicationTx 行为写明

重核钉死 `previous.Ref` 那一组（`Mode=group, Kind=previous.Kind, Ref=previous.Ref`），**不**做 direct
重新选择。该组若变为 leader_only 且双方非组长，则本次重核拒（不回退到其它允许组）——在途消息的
路由归属不随语义放宽而漂移；丢组即拒的旧保证保留。新增用例 `TestExternalGroupsAnyAllowPerGroupPG`
末段以同 ID 重放验证：原授权 Ref＝aa-open（后转 leader_only）即便 aa-restricted 因一方为组长而允许，
重放仍拒。撤修刀 K7（重核改 direct）红于此断言。

## §4 测试

新增／更新（每条撤修刀必红，见 §5）：
- 内部 `internal/identity/group_communication_test.go` `TestGroupLeaderOnlyCommunicationAndBypass`：
  bypass 开放组建立后由旧「拒＋mention 泄漏检查」翻转为「放行＋mention 含 b」；只同在 leader_only 组
  仍拒、组长侧放行、关 leader_only 恢复、outsider 拒等原断言保留。
- 外部 `internal/extseat/group_routing_pg_test.go`：
  - `TestExternalGroupsLegacyAndDirectShareLeaderOnlyGuardPG` 重构为两段：① AG 有效＋leader_only 普通组
    ⇒ 旧协议/direct/helper 入站经 AG 放行，direct 路由归属断言 Ref＝AG（kind=temporary）；指定
    Ref＝leader_only 普通组仍拒。② AG 解散（`dissolved_at`＋`dissolve_reason`，满足 check 约束）后唯一
    共同组为 leader_only ⇒ 旧协议/direct/helper/投影四路回到硬拒（投影 dead=group_unavailable，did=true、
    投影 ids=0）。
  - 新增 `TestExternalGroupsAnyAllowPerGroupPG`：只同在 leader_only 组拒＋可见性 false；加开放组 ⇒
    direct 放行 Ref＝aa-open（kind=ordinary）、对端实收；指定 Ref＝开放组放行、指定 Ref＝leader_only 组拒；
    一方为组长 ⇒ leader_only 组也允许（Ref＝aa-restricted，反向亦放行）＋可见性 true；重核钉死原 Ref（§3）。
  - `TestExternalGroupsTenantAndLeaderOnlyRemainHardBoundariesPG` 无需改（a↔peer 仅共同 leader_only 组，
    无 AG、无允许组 ⇒ 仍拒；租户准入第二段不变）——实跑确认仍绿。
- 在线清单 `internal/m8/newplat_directory_policy_test.go` 新增
  `TestNewPlatformDirectoryAnyAllowVisibilitySync`：leader_only 组＋开放组 ⇒ 授权放行、路由放行、
  广播在线清单彼此可见；第二组也转 leader_only（双方均非组长）⇒ 授权拒、路由拒、清单同步隐藏。
  既有 `TestNewPlatformDirectoryLeaderOnlyAndReplacement` 不变（单共同组）实跑仍绿。
- 契约 `internal/identity/identitytest/contract.go` 新增 `G_group_communication_any_allow_per_group`
  （`groupCommunicationAnyAllow`），注册进 `Run` 表，MemStore 与 PG 两实现同跑：只 leader_only 拒、
  组长侧放行、加开放组放行＋mention 含、两组均 leader_only 拒＋mention 不含、组长侧仍放行。

其余 m8 leader_only 用例（group_reply／group_cross_owner／hosted_body_send／inbox_lag／
desktop_mcp_roundtrip）经实核均为「单一共同组」场景，新语义下结论不变，未改、随整包复跑。

## §5 撤修刀（7 把，均红于业务断言，恢复绿）

每把：精确字节替换产品文件 → 跑聚焦用例 → 记录 rc 与首条业务断言 → 还原。还原后整树即交件 diff。
脚本 `knives.py`、汇总 `knives-summary.txt`、逐把日志 `knife-*.log` 均在证据目录。

| 刀 |  mutation（产品） | 红于业务断言 | rc |
|---|---|---|---|
| K1 | group.go leader_only 分支 `continue`→`return false,nil`（撤内部 any-allow） | group_communication_test.go:48 Alpha→Beta false want true | 1 |
| K2 | communication.go leader_only 分支 `continue`→`return out,deny`（撤外部 any-allow） | group_routing_pg_test.go:442 leader-only ordinary group suppressed valid AG path | 1 |
| K3 | communication.go 去掉 leader_only 跳过（`continue`→`_ = leaderOnly`，leader_only 不再约束） | group_routing_pg_test.go:295 leader-only restriction bypassed | 1 |
| K4 | communication.go Ref 匹配去掉（`selected=="" && (direct||Ref==ref)`→`selected==""`） | group_routing_pg_test.go:525 explicit leader-only Ref borrowed another grant | 1 |
| K5 | group.go 去掉组长豁免（`g.LeaderOnly && 双方非组长`→`g.LeaderOnly`） | group_communication_test.go:35 Lead→Alpha false want true | 1 |
| K6 | communication.go 去掉组长豁免（`leaderOnly && 双方非组长`→`leaderOnly`） | group_routing_pg_test.go:537 leader-side leader-only group refused | 1 |
| K7 | RecheckCommunicationTx `Mode:group,Ref:previous.Ref`→`Mode:direct`（重核漂移） | group_routing_pg_test.go:550 replay drifted from pinned leader-only Ref | 1 |

覆盖：内部 any-allow（K1）、外部 any-allow（K2）、leader_only 硬边界（K3）、Ref 钉死（K4）、
内部组长豁免（K5）、外部组长豁免（K6）、重核不漂移（K7）。七把恢复后聚焦用例全绿（§6 整包含盖）。

## §6 门读数

规范环境：官方 go1.22.2（`readlink -f` 见 `toolchain.log`），`env -i` 剥继承 env、隔离 HOME
`/tmp/gcaa-home`（预置 PG 缓存 `.embedded-postgres-go`＋`.cache/dingwei-pgtest`），`GOMAXPROCS=2`、
`-p 1`、`HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0`、`GOFLAGS=-mod=readonly`。

- **OpenSpec strict**：`validate --all --strict` rc0，**70 passed / 0 failed**（`strict.log`）。
- **Go 整包 PG strict**（`./internal/identity/... ./internal/extseat ./internal/m8 ./cmd/workpulse`，
  `go test -json -count=1 -p 1`）：rc0，**2582 pass / 37 skip / 0 fail**（`go-full.jsonl`、`go-parse.json`）。
  包结果：identity pass、httpapi pass、extseat pass、m8 pass、cmd/workpulse pass（identitytest 为契约库包，
  包级 skip 属正常，其用例经 identity 的 MemStore/PG 契约跑）。
  **SKIP 双向差集＝空**：与同基线 3ee430cf 的 S-CONSOLE-HIDE-DISSOLVED 门（`base-go-parse.json`）逐名比对，
  37 个 SKIP 完全一致（新增 0、消失 0），均为环境门（DW_SPEC_E2E_PYTHON／浏览器／真实 CLI 等），与 leader_only 无关。
  本改相关用例（内部 any-allow、外部 AnyAllowPerGroupPG／LegacyAndDirect guard、在线清单 AnyAllowVisibilitySync、
  契约 G_group_communication_any_allow_per_group 双实现）全绿。
- **run-build-tests（helper 双 profile）**：rc0，`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`；
  两 profile 均 `actual=1368 expected=1368 files=100 groups〔1356,12〕 rc0`（claude＋codex，`helper-all.log`）。
  与派单「main 上 1368」一致。helper/scripts/deploy/view-service 相对基线 **零 diff**（`git diff --name-only` 仅 6 个 Go 件）。

负载说明（如实留档）：本机负载被他席进程驱动波动（实测 5→34→6）。
- Go：attempt2 于负载峰值（~34）命中 m8 `TestExternalSeatSenderReplyRoundTripPGAndHub` 的 PG 40P01 死锁
  （已登记 r64b O-2 负载敏感项；该用例不含 leader_only，prior 同基线门 pass 8.73s）。attempt3 于负载回落整门重跑
  **全绿**（该用例 pass 8.75s），即本报告 §6 的干净读数。
- helper：attempt2/3/4 于负载波动下单 profile 偶发 rc1，逐次定位均为**已登记 r64b O-2 基线项**、与本改无关
  （helper 零 diff）：① codex `test_guide_staging…user_frame_boundary` 隔离复跑稳定复现基线缺陷
  `'_DeliveryStore' object has no attribute 'get_by_envelope'`（openCodeDriver，r64b O-2；全套件中因状态隔离时红时绿）；
  ② `test_update_release_core…hung_candidate_deadline` 为负载敏感计时 flake（隔离 3 次 2 绿 1 红）。
  计数恒 1368/1368。**attempt5 于低负载（~5-6）整门重跑 BUILD_TESTS_OK 双 profile rc0**，即本报告干净读数。
- 首跑（attempt1）PATH 漏 venv 致 websockets 环境红（§9），已修。attempt1-4 日志与隔离日志均留档。

## §7 计数更正（1356 与 1368）

派单要求核双 profile 用例数与 main 上 1368 一致。查清：run-build-tests 门计总数为 **1368**
（`HELPER_GATE_RESULT` groups 〔1356, 12〕＝1356 例 Python 单测＋12 例驱动/shell 组），
expected=1368、actual=1368、files=100。1356 只是 Python 子组（`Ran 1356 tests` 行），不是门计总数。
本席先前回执预告的「不一致」系误读，已另信更正（request_id a0d5c1eac4be44768830b81ae76aa118）。
本单 helper 件零改动，预期仍 1368/1368。

## §8 边界与未做

- 临时编组（AG）逻辑零改动；ordinary 查询排除 AG 镜像的既有约束保留。
- 不部署、不触现网、不动他人分支、不推 main。
- 浏览器回归：本单为服务端授权小修，无 renderer／页面改动，派单门未要求浏览器 runner，故未跑
  （如组长要求可补）。
- 指定 Ref＝leader_only 组且双方非组长 ⇒ 拒（group 模式只看该组）；direct 模式选允许组作 out.Ref。

## §9 首跑环境错误与更正（如实留档）

首跑（attempt1，08:10Z）本席 gates.sh 的 go/helper 环境块 PATH 漏了 `/tmp/qwen-fout-venv/bin`，
致两处**环境**红（非产品）：
- m8 `TestExternalTargetOldAndNewHelperPG`：该用例 `exec.Command("python3",…)` 取 PATH 上的 python3，
  落到 `/usr/bin/python3`（无 websockets）⇒ `ModuleNotFoundError: No module named 'websockets'`。
- run-build-tests：`HELPER_GATE_START python=/usr/bin/python3` ⇒ helper case discovery failed（两 profile）。
对照：同基线 3ee430cf 的 S-CONSOLE-HIDE-DISSOLVED 门（PATH 含该 venv）该两格均绿
（go-full 该用例 pass 6.07s；helper 1368/1368）。venv python 实测 websockets 15.0.1。
更正：gates.sh 三处 PATH 补回 `/tmp/qwen-fout-venv/bin`（与既有规范门一致），整门重跑（attempt2）。
attempt1 日志留档 `attempt1-*`。产品与测试代码零改动。
