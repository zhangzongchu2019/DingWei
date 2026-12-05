# P2d-c 统一呈现、兼容合同与总门交件

- 实施／交件：k31t2075；request_id：`k31t2075-delivery-backlog-p2d-c-checkpoint-20261205-01`
- 分支：`k31t2075/delivery-backlog-p2d-20261204`
- 最终产品 SOURCE：`a020756974ef8904a76bceda99f3f544229a2205`
- 前片冻结：SOURCE `b260fe257470d513870ab83734af9652bc3b7f4c`，证据 `c1b190edeca9a0685c68792da4ce8bd3d6242960`
- main 核对：`c3423c47eb96ea5a8cce83d4105c3cddf7793b6c`
- 本件未合 main、未部署、未升版本位、未新增迁移；未实现外部 `dw-ext_` 状态／撤回，未改 token／OAuth。结论待独立复核。

## 1. 同源状态与 Console 只读呈现

`delivery_update` 加性携带 `delivery_state`、`queue_position`、`terminal_reason`、`withdrawn`。公共状态由 Hub 白名单投影生成；未知存储枚举只显示 unknown，私有原因不外发，队列位置未知为 `null` 而不是 0。发布路径不新增存储等待。

queued 直接撤回、sent／delivered 进入 withdrawing、最终撤回或不可撤均发布 SSE。Console integrated View 只读呈现“撤回处理中／已撤回／未能确认撤回／状态未知”；没有新增撤回写按钮，不自动重发。旧 cancelled 事件及缺少新字段的旧事件保持原语义。

Hub 撤回线协议继续保持旧 helper 可解析的四字段闭集；公共六字段结果在 helper／CLI 边界规范化。旧四字段或后续六字段均可接受，额外字段、未知枚举和矛盾状态拒绝并转 unknown。CLI 结果矩阵为：withdrawn／already_withdrawn rc0；not_withdrawable／upgrade_required／denied rc1；withdrawing／unknown rc2；所有结果均明确“不自动重发”。

## 2. 文书与后续接口边界

- `docs/design/delivery-backlog/P2D-CANCEL-WITHDRAW-DIFF.md`：逐项列旧 View cancel 与新 sender withdraw 的标识、授权、协议、持久状态、worker 竞争、helper 原子保证、断线恢复、CLI rc 与呈现差异；旧 cancel 不迁移、不扩大。
- `docs/design/delivery-backlog/P2D-L04-P2F-CONTRACT.md`：只写 L04／P2f 合同草案、严格 schema、授权、失败与兼容负例；不联调、不实现真实外部路由。
- OpenSpec design 已补公共投影与 Console 只读边界；tasks 按实际门读数勾选并注明 WebKit 环境限制。

## 3. 门读数

| 门 | 结果 | 证据 |
| --- | --- | --- |
| `scripts/run-build-tests.sh` | rc0（无并发重门最终轮）；两个 helper profile 各 1519／1519；`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2` | `evidence/gates/run-build-tests-final2.*` |
| OpenSpec `validate --all --strict --no-interactive` | rc0；93 passed／0 failed | `evidence/gates/openspec-final.*` |
| `internal/store` PG strict | rc0；顶层 485 PASS／0 FAIL／5 SKIP；含子测试 790 PASS／0 FAIL／5 SKIP | `evidence/gates/pg-store.*`、`pg-store-summary.json` |
| `internal/m8` PG strict | rc0；顶层 1132 PASS／0 FAIL／27 SKIP；含子测试 1948 PASS／0 FAIL／47 SKIP | `evidence/gates/pg-m8.*`、`pg-m8-summary.json` |
| `internal/datad` PG strict | rc0；顶层 41 PASS／0 FAIL／12 SKIP；含子测试 51 PASS／0 FAIL／12 SKIP | `evidence/gates/pg-datad.*`、`pg-datad-summary.json` |
| `cmd/workpulse` PG strict | rc0；顶层 199 PASS／0 FAIL／8 SKIP；含子测试 326 PASS／0 FAIL／8 SKIP | `evidence/gates/pg-workpulse.*` |
| helper 状态／撤回专项 | 21 tests OK；14 tests OK；均 rc0 | `evidence/gates/helper-delivery-*.log` |
| Hub／renderer 共享 golden | 定向 Go rc0；renderer_c2 rc0，HARD PASS 25，既有 KNOWN-DEFECT 4、形态变化 0 | `evidence/gates/golden-targeted.*`、`evidence/browser/renderer-c2-golden-chromium.*` |
| 新 Console 撤回格 Chromium | 7／7，rc0 | 全量诊断日志及 `evidence/browser/withdraw-chromium.*` |
| Console backlog Chromium | 10／10，rc0 | 全量诊断日志及 `evidence/browser/console-backlog-chromium.*` |
| runner 环境登记／PWA 路由自测 | 两项均 rc0 | `evidence/browser/runner-selftest-*` |
| 撤修刀 | 10／10 均红在具名业务断言；无编译错凑刀 | `evidence/mutations/results.json` |

所有具名 SKIP 见 `evidence/gates/PG-STRICT-SKIPS.md`；机器汇总从原始 Go JSON 生成，不用文本 PASS 代替进程 rc。store／datad 运行后唯一产品增量是共享浏览器 golden，Go 包内容不变；对应零差证明与命令原文一并保存。

## 4. 全量浏览器与环境归属

canonical `tools/run-browser-regressions.py` 在最终 SOURCE 真实启动，但 WebKit 预检因宿主缺库返回 rc3，98 套均未执行；这不是业务 PASS，原始错误、receipt 与 rc 保存在 `evidence/browser/full-runner.*`。未安装 root／系统依赖，WebKit 标 **ENV NOT_RUN**。

为取得其余套件的真实读数，`evidence/browser/run_all_after_webkit_preflight.py` 只跳过已记录失败的 WebKit 预检；每个实际 WebKit 套件仍执行并返回真实不可用码。首轮发现 `renderer_history_live_order_webkit` 在启动失败后因本地 server 未关闭而存活，故诊断包装器仅对显式 `--webkit` 命令加 20 秒环境保护，超时记 rc3＋`DIAGNOSTIC_WEBKIT_TIMEOUT`；Chromium 不缩短时限。首轮卡住与一次包装器 TypeError 设置失败原文均保留。该续跑明确只是诊断，不能替代 canonical runner 或宣称双引擎通过。

候选诊断 98／98 套均有 receipt，74 套 rc0；前片基线 96／96 套均有 receipt，亦 74 套 rc0。共同 96 套中 21 个非零项完全同码，唯一码变化 `console_specs_browser` 经候选 3／3、基线 1／1 独立 rc0 复跑，未稳定复现。新增 Chromium 撤回格 rc0／7 checks，新增 WebKit 格 ENV NOT_RUN。逐项归属与原始 rc 见 `evidence/browser/BROWSER-ATTRIBUTION.md`、`baseline-candidate-comparison.json`。本件不宣称全量双引擎 PASS。

既有 `delivery-ack-v2-browser-regression.js` 的 admission-unknown 文案红，以及全量格 `renderer_delivery_status` 第 115 行重投反馈等待超时，均在前片干净证据 tip `c1b190ed` 同环境复现；候选与基线原文均保留，不归本件。runner 的环境覆盖与 PWA 引擎路由自测均通过。

## 5. 撤修刀

| 刀 | 红在 |
| --- | --- |
| withdrawing 公共呈现撤修 | `P2D_WITHDRAWING_PRESENTATION` |
| 未知枚举按原样／零位置处理 | `P2D_UNKNOWN_PRESENTATION` |
| withdrawn 未离开等待区 | `P2D_WITHDRAWN_LEAVES_WAITING` |
| stale／缺字段事件伪造 fresh zero | `DBL_UNKNOWN_NOT_ZERO` |
| 私有 terminal reason 外发 | `P2D_CONSOLE_PUBLIC_STATUS` |
| CLI rc 矩阵错配 | `test_real_ipc_and_cli_exit_matrix_without_caller_journal` |
| 撤回自动写 caller journal／重发 | `caller journal used` |
| Hub 撤回线协议增加字段破坏旧 helper | `P2D_WITHDRAW_LEGACY_WIRE_RESULT` |
| withdrawing 不发布 | `P2D_CONSOLE_WITHDRAW_EVENT` |
| queued withdrawn 不发布 | `P2D_CONSOLE_WITHDRAW_EVENT` |

刀均在独立 detached 工作树或 fixture 内执行，逐案保留 diff、原始日志与 rc。首个造成未使用 import 的公共原因试验属于设置失败，未计入十刀。

## 6. 总门发现与修正

预最终 `m8` PG strict 找到 `TestHubDeliveryV2EventsMatchRendererGolden` 红：公共四字段已加到 Hub 事件，但共享 golden 未同步。最终 SOURCE 只对 helper_received／cli_injected／failed／cancelled 四个 delivery_update 补 `delivery_state`、`queue_position`、`terminal_reason`、`withdrawn`，未改业务代码、未放宽断言；随后定向 Hub、renderer_c2 与 m8 整包均转绿。首轮失败原文保留为 `pg-m8-pre-final-golden.*`。

完整 build 第一轮与 workpulse 整包并行，claude profile 的三项 dispatch 定时用例红、codex 1519／1519 绿；保留该轮 rc1 与负载原文。在无其他本席重门的第二轮，两 profile 各 1519／1519、build rc0，未改代码或放宽等待。

`cmd/workpulse` 首轮清洁环境未提供其真实本地 MCP 测试必填的 `DW_DESKTOP_INTEGRATION_PYTHON`，`TestExternalRealMCPHelperHubNativeQueryRoundTrip` 因缺少该输入失败。最终轮显式钉定既有 `/opt/dingwei/sessionhelper-venv/bin/python`，不连接真实 Feishu／AI／现网；首轮与最终轮分别保存。

## 7. 边界与证据完整性

- Console 只读；长期离线投递不自动终止；任何撤回结果不自动重发、换 ID 或复活历史终态。
- 老 helper 在线首次需参与的撤回仍提示升级；离线能力未知先持久 withdrawing，最终状态须 helper 证明。
- L04／P2f 合同草案不授权外部席位、token／OAuth 改动或真实联调。
- `SHA256SUMS` 覆盖本交件目录全部文件，strict 校验日志与自身 sha256 随交件报告。
- SOURCE 后只允许本证据目录与 OpenSpec tasks 变更；产品树零差命令原文见 `evidence/product-zero-diff-after-source.log`。
- 大门前后 df 原文见各门日志；最终 `/`、`/tmp`、`/data` 可用空间均高于 100GB。
