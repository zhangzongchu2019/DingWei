# S-CONSOLE-HIDE-DISSOLVED-20261127 交付报告

席位：qwen38mvb4.zzc ｜ 基：main `3ee430cfc95f11b1543e060eb227d0e4793241aa` ｜ 分支：`qwen38mvb4/console-hide-dissolved-20261127`
业主原话：「已经解散的，就不要在左侧菜单里出现了」。只实现＋自测，不部署。

## 一、定位（要求 1）

左侧 Agents 菜单数据链路（新平台，生产路径）：

- 平铺列表：Console 页内嵌 JS（`internal/m8/console_auth.go`）`refreshAgents` 每 15 秒取 **`GET /api/console/agents`** →
  `agentListSnapshot` → `renderAgentList`／`renderAgentNav`。服务端 handler 为
  `internal/identity/httpapi/httpapi.go` `listAgents`（路由注册 :71）→ `identity.Service.ListAgents` →
  `PGStore.ListAgents`（`internal/identity/pgstore.go:769`，`state IN ('active','suspended')` 全量，**不看临时编组状态**）。
- 编组树：`GET /api/console/agent-groups` → `internal/m8/newplat_groups.go` `handleNewPlatformAgentGroups`；
  AG 码（临时编组）本来就被 `extshared.ParseAGCode` 跳过，不进树。
- 「与我相关的临时编组」管理区：`GET /api/console/temp-groups` → `internal/tempgroup/console.go` `List/Detail`，
  状态文案 `tempGroupStatus`（console_auth.go :848 一带）。**本单不改此区**（保留历史）。

**根因**：临时编组解散（`internal/tempgroup/console.go` `dissolve`）只写 `np_temp_group.dissolved_at` 并删 AG 镜像
`np_group` 行；外部 Agent 的 `np_agent` 行仍 active ⇒ `GET /api/console/agents` 照常返回 ⇒ 平铺左栏仍列出
AG1～AG11 的外部 Agent（树模式下它们不属任何常规组、本就不显示；业主所见为平铺／无常规组形态）。

**已解散判据字段**：`np_temp_group.dissolved_at IS NOT NULL`（worker `internal/tempgroup/worker.go` `Expire` 对
`expires_at<=now` 落 `dissolve_reason='expired'`；主动解散 reason='owner'；吊销 reason='revoked'）。
本单判据取 **`dissolved_at` 非空 或 `expires_at<=now`**：到期即隐藏，不等 Expire worker 扫描（要求 3 的「页面打开期间到期」）。

## 二、改法（要求 2、3）

产品改动 3 文件（+31／−3）：

1. `internal/identity/console_visibility.go`（新增）：Store 可选能力 `ConsoleDissolvedTempGroupAgents`，
   `PGStore.DissolvedTempGroupOnlyAgentIDs(ctx, ownerLC, now)` 返回「仅属已解散／已到期临时编组、且无任何常规编组
   成员关系」的属主外部 Agent 集合。SQL 要点：
   - `m.role='external' AND a.owner_lc=$1 AND a.origin='external'`（属主隔离；internal 成员永不隐藏）；
   - `g.dissolved_at IS NOT NULL OR g.expires_at<=$2`；
   - `NOT EXISTS(np_group_member … 且非 AG 镜像码)`：外部 Agent 若同时在常规编组（`JoinExternalGroup` 路径）仍显示；
     排除 AG 镜像是因为「到期未解散」窗口镜像行仍在，不得据此判有效。
   - 唯一索引 `np_temp_group_member_external` 保证一个外部 Agent 至多属一个临时编组，无「多临时编组」歧义。
2. `internal/identity/httpapi/httpapi.go` `listAgents`（+11）：存储实现该能力时取隐藏集并跳过；未实现（MemStore 等）
   行为逐字不变；查询失败按既有 `mapErr` 口径整列表失败（不出部分列表）。
3. `internal/m8/console_auth.go`（+20／−3）：
   - `dissolvedTempGroupSessions()`：由 `tempGroupSnapshot` 算已解散／已到期外部会话集合（与服务端同判据）；
   - `applyAgentSnapshot`：命中会话的既有页签状态文案改「已解散」、title 带「临时编组已解散」、
     提示条「该临时编组已解散，会话不可再交互」；普通离线 Agent 文案逐字保留（「离线，暂不可交互」／「该 Agent 已离线，暂不可交互」）；
   - `refreshTempGroups` 成功后追加 `applyAgentSnapshot(agentListSnapshot)`：临时编组快照晚于 Agent 列表到达时也能落到页签。
   - 列表移出本身由服务端过滤＋既有 15 秒 `refreshAgents` 完成，无新定时器、无报错路径变化。

页面源码无版本号字面量（`TestConsolePageSourceCarriesNoVersionLiteral` 既有钉值继续生效）。
迁移：无。helper：零改动。openspec：无变更。

## 三、测试与撤修刀（要求 4）

### 新增测试

- `internal/identity/httpapi/console_visibility_test.go`（3 例，MemStore 包装）：
  CV1 命中集合隐藏、保留项字段原样、now/owner 传参正确；CV2 无能力存储全量不变；CV3 查询失败 500 internal 整列表失败。
- `internal/identity/console_visibility_pg_test.go`（2 例，pgtest 真 PG，identity 基线＋0105＋0106 DDL）：
  CV-PG1 判据集合＝{已解散, 到期未解散}；到期前一秒只剩已解散；属主隔离（bob 只见自己的）；
  CV-PG2 真实 handler 端到端：隐藏 2、保留 4（internal、有效临时编组、已解散但同时在常规组、无临时编组外部）。
- `view-service/console-hide-dissolved-regression.js`（HD1～HD6，真生产 Console HTML＋本地 JSON 桩，Chromium＋WebKit）：
  初始全列；解散后刷新移出、有效组外部与内部保留、管理区历史保留且显「已解散」；已开页签「已解散」提示（非空白、非普通离线文案）；
  普通离线文案不变；`expires_at` 已过未落 `dissolved_at` 同样移出＋提示；全程零 pageerror。
  注册 `tools/run-browser-regressions.py` 两格（chromium／webkit），套件 74→76。

### 撤修刀（8 把，全部红在业务断言，恢复绿）

浏览器 4 把 × 双引擎（`--mutate=`，改真实产品字节）：
| 刀 | 改法 | 红点 |
|---|---|---|
| dissolved-hint | 页签状态回退普通离线文案 | HD3／HD5 等不到「已解散」 |
| dissolved-reason | 删提示条文案覆盖 | HD3 提示条文案断言 |
| expiry-criterion | 集合只看 dissolved_at | HD5 到期未解散页签不显「已解散」 |
| temp-refresh-apply | 删 refreshTempGroups 的快照重放 | HD3 晚到快照不落页签 |

Go 4 把（改产品源码后跑 CV-PG1／CV-PG2，恢复后 rc0）：
| 刀 | 改法 | 红点 |
|---|---|---|
| go-hide-filter | `if false && hidden[ag.ID]` | CV-PG2 ex_dissolved 仍列出 |
| go-expiry-criterion | 到期分支恒假 | CV-PG1 缺 ex_expired；CV-PG2 同 |
| go-regular-group-guard | 删常规组成员豁免 | CV-PG1 多隐藏 ex_regular；CV-PG2 保留项丢失 |
| go-owner-scope | owner_lc=$1 改 <>$1 | CV-PG1 集合串属主；CV-PG2 隐藏失效 |

读数见 evidence/（browser-<engine>-<knife>.log、go-<knife>.log、go-restored-green.log）。

## 四、门（规范环境，独立自跑）

工具链：官方 go1.22.2（readlink 与 SHA 见 evidence/toolchain.log）；隔离 HOME 预置 embedded-postgres 缓存；
env -i、GOMAXPROCS=2、-p 1、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0。

- OpenSpec strict：**70 passed / 0 failed，rc0**（evidence/strict.log）。
- Go 整包 PG strict（`./internal/identity/... ./internal/m8 ./cmd/workpulse`，-count=1 -p 1）：
  **2466 pass / 0 fail / 37 SKIP，rc0**（04:10:25Z→04:42:28Z；evidence/go-full.jsonl.gz、go-summary.json）。
  包结果：identity pass、identity/httpapi pass、identitytest skip（无测试文件）、m8 pass、cmd/workpulse pass。
  37 SKIP 逐名见 go-summary.json skip_names；均为既有环境门（可选集成夹具未注入：CHANGEFLOW_PLAYWRIGHT、
  DW_SPEC_E2E_PYTHON、DW_DCR_OLD_BINARY、真实 CLI／helper 自更新端到端等），与本改无关，无新增 SKIP。
- run-build-tests 完整：**rc0**（04:42:28Z→04:55:48Z；BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；
  inventory files=100；双 profile 各 **Ran 1356 tests … OK**；evidence/helper-all.log）。
- 全量浏览器 runner（不选格，Chromium＋WebKit，76 套）：
  - attempt1（04:55:48Z→05:31:05Z）：**75/76 rc0，aggregate rc3**——唯一环境红
    `renderer_idle_stream_http2_webkit` 全 11 例「TLS support is not available」（系统缺 glib-networking GIO TLS 后端；
    本席 playwright shim 硬编码 webkit executablePath，PW_WEBKIT_EXECUTABLE 覆盖无效）。**非产品缺陷**，与 r67-browser-supp §2.1 同症。
  - 环境修（不动共享安装）：复用 r67supp 私有 GIO TLS 模块 `/tmp/r67supp-h2-tls/gio/libgiognutls.so`
    （SHA256 `2a2cad94…d77c3`，与 r67supp WEBKIT-TLS-ENVIRONMENT.json 逐字节一致），`GIO_EXTRA_MODULES` 注入。
    `--http2 --webkit --quick` 探针 rc0、10/10、零 ENVIRONMENT_UNAVAILABLE（evidence/tls-probe-webkit-h2.log、tls-environment.json）。
  - attempt2（05:34:48Z→06:14:11Z，带 GIO_EXTRA_MODULES 重跑全量）：**76/76 rc0，aggregate_rc=0**
    （evidence/browser-full.receipt、browser-full.log）。`renderer_idle_stream_http2_webkit` 转绿 11/11；
    idle 四腿真墙钟 IDLE_WALL_MS≈180149／180188／180128／180185（各约 180 秒）；新增 console_hide_dissolved 双引擎 HD1～HD6 全过。
    无套件删除、无过滤、无 aggregate 口径改动；commit_sha=3ee430cf（基）。
- 负载记录：门期间宿主 load 5～11；Go／helper 门一次通过；浏览器 attempt1 唯一红为 WebKit H2 TLS 环境类（非负载、非产品），attempt2 见上。

## 五、边界与不改面

- 「与我相关的临时编组」管理区（侧栏区块＋属性页）原样保留历史，含已解散条目。
- `agent-groups` 的 owned_agents／external_candidates（建组／加组管理面板）不改：管理用途，非左栏会话菜单。
- 旧平台分支（h.Identity==nil）不改；MemStore 等未实现能力的存储行为逐字不变。
- 无迁移、无 helper 改动、无版本位改动、不部署。
