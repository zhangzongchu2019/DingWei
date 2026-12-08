# S-VERSION-030 实施交件报告

## 1. 坐标与结论

- 任务：S-VERSION-030（r73 版本号 0.3.0.0 与滚动升级兼容）。
- 分支：`k31t2075/version-030-20261206`。
- 基线：r72 SOURCE `a73d2715c010f4ae8b0df18314b7e9773056bfa1`。
- 实施／测试 SOURCE（本报告编写时的分支 tip）：`627662391736a0fd704463b68cc16bbec501a306`。
- SOURCE tree：`3b6aac6e7dc1d137a6f0290602bc388f183a4155`。
- 产品与主要测试提交：`1aacb38b1b9508bd637050acc47682d2bbc06386`；随后两提交只登记 helper 测试夹具范围，产品未变。
- 本提交之后只追加 tasks、报告与原始证据；证据追加后的分支 tip 以交件消息及 `ls-remote` 为准。
- 结论：六项裁定均已实施并完成指定验证，交独立复核；不推 main、不部署、不修改现网配置。本报告不冒称独立复核 PASS。

## 2. 实现内容

### 2.1 版本钉值与自动升级资格

- 八处当前版本钉值改为 `0.3.0.0`：`VERSION`、`internal/version/version.go`、`internal/version/helper_0233_test.go` 两处、`tools/sessionhelper/sessionhelper/__init__.py`、`test_setup.py` 一处、`test_sessionhelper.py` 两处。
- `lastReleased` 改为 `0.2.3.57`；历史发布夹具未批量改写。
- `helperUpdaterVersion` 复用严格四段解析，按四段数值要求不低于 `0.2.3.1`，不再限定 minor=2；非法与更低版本仍为 `manual_required`。
- Hub release 排序／offer、helper 自升级和 Console JS 均覆盖 `0.2.3.57 -> 0.3.0.0`；反向降级在 helper 下载前拒绝。
- 页面仍由服务端注入版本，没有把 `0.3.0.0` 写进页面源码。

### 2.2 WS 显式兼容表（不是数值大小门）

| Hub | helper | 结果 |
|---|---|---|
| 0.3.x.x | 0.3.x.x | 接受 |
| 0.3.x.x | 0.2.3.x | 接受（滚动升级特例） |
| 0.3.x.x | 0.2.1.x／0.2.4.x | 拒绝（不在特例，沿用原 A/B 规则） |
| 0.2.3.x | 0.3.x.x | 接受（滚动回退特例） |
| 0.2.3.x | 0.2.x.x | 接受（原 A/B 规则） |
| 其他 | 其他 | A/B 相同才接受，C/D 可漂移 |

旧 WS 门对 0.2.3.x 内没有 C/D 下限，因此特例接受全部 D 位；这与 Console 自动升级资格的 `0.2.3.1` 下限是两条独立判据。enforce 下的真实握手测试覆盖 0.3 Hub 接 0.2.3.57 helper 并保存实际上报版本。

只读检索 helper 实现与测试，未发现 helper 对 Hub 版本执行同类 A/B 拒绝门，故没有新增不必要的 helper 侧兼容代码。

### 2.3 enforce／warn 事实

- `internal/m8/hub.go` 的代码默认：只有显式 `WP_VERSION_ENFORCE=enforce` 才 enforce，其余为 `warn`。
- `cmd/workpulse/main.go` 的有效配置默认同样为 `warn`。
- `deploy/` 未找到 `WP_VERSION_ENFORCE` 的 enforce 覆盖。
- 以上仅为代码与 deploy 仓库事实；未读取现网 env，现网实际模式由组长另向 prodops 核实。

原文检索与位置见 `version-gate-config.txt`。

## 3. 撤修刀

六把刀全部非零且红在具名业务断言；结果与命令见 `mutations/results.json`，原始输出见同目录日志。

| 刀 | rc | 具名断言 |
|---|---:|---|
| K1 恢复 updater minor=2 锁 | 1 | `VERSION030_UPDATER_SUPPORTED_REJECTED "0.3.0.0"` |
| K2 撤掉 WS 新 Hub 接旧 helper | 1 | `VERSION030_HUB030_HELPER02357` |
| K3 撤掉 WS 回退兼容 | 1 | `VERSION030_HUB02357_HELPER030_ROLLBACK` |
| K4 撤掉 Hub release minor 数值比较 | 1 | `VERSION030_RELEASE_ORDER`、`VERSION030_CROSS_MINOR_OFFER` |
| K5 撤掉 helper 自升级 minor 数值比较 | 1 | `VERSION030_HELPER_DOWNGRADE_ACCEPTED` |
| K6 撤掉 Console JS minor 数值比较 | 1 | `VERSION030_JS_OLD_HELPER_NOT_ELIGIBLE` |

撤修基为 `1aacb38b1b9508bd637050acc47682d2bbc06386`；后续夹具 scope 提交不改变这些产品或判据。

## 4. 门读数

### 4.1 Go 改动包与反查依赖整包 PG strict：rc0

- 官方 Go 1.22.2，`GOMAXPROCS=2`，PG strict；开始 `2026-12-06T10:04:51Z`，结束 `10:46:01Z`。
- 反查请求 9 包；5 个含测试包全 PASS：`cmd/workpulse`、`internal/admin`、`internal/m8`、`internal/mcpgw`、`internal/version`。
- 共 3,033 个具名 PASS、0 FAIL、44 个具名 SKIP；另 4 包 `[no test files]`。
- 汇总：`gates/go-final-summary.json`；44 项名单：`gates/go-final-skips.txt`；每项条件与原始事件：`gates/go-final-pg-strict.jsonl`。
- rc：`gates/go-final-pg-strict.rc = 0`。旧环境诊断轮保留为 `go-reverse-*`、`go-diagnostic2-*`，不冒充最终门。

### 4.2 run-build-tests：rc0

- 隔离 HOME／venv、`env -i`；第二轮完整运行 `2026-12-06T11:04:32Z` 至 `11:22:45Z`。
- Claude：1619/1619，rc0；Codex：1619/1619，rc0；最终标记：`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`。
- 原始：`gates/run-build-tests.log`、`.rc`。
- 首轮 Codex `default_rules_client` 一格报 `no_cache`；候选与 r72 基线同环境单格各 3/3 绿，第二轮完整门转绿。首轮与六个对照日志均保留，未改无关业务代码。

### 4.3 全量浏览器双引擎：108/108 已执行，aggregate_rc=2

- Playwright 1.45.3；Chromium 127.0.6533.17／channel Chrome；WebKit 17.4。最终 runner 使用用户态 WebKit TLS/GIO 运行件与既有 Go module/build 缓存，未安装系统包。
- 最终 receipt 有 108 个 suite rc，102 个 rc0；`console_helper_update` rc0，`VERSION030 cross-minor default and eligibility` PASS。
- 六个非零及归属：

| suite | 全量候选 | 同环境补跑／r72 基线 | 归属读数 |
|---|---:|---|---|
| `feishu_contacts` | 1 | r72=1 | 同为 WebKit CSP `unsafe-eval` 错误 |
| `console_safari_ux_chromium` | 1 | r72=1 | 同为 5 项失败，含 393px `userAgent` 错误 |
| `console_safari_ux_webkit` | 1 | r72=1 | 同上 |
| `renderer_delivery_status` | 2 | r72=2 | 同在 `renderer-delivery-status-regression.js:115` 超时 |
| `feishu_account` | 1 | 候选单套=0；r72 单套=0 | 全量轮未复现于单套，保留原始红，不记为候选专属回归 |
| `console_specs_browser` | 1 | 候选单套=0；r72 单套=0 | 全量轮未复现于单套，220/220 补跑通过 |

- 因此不把全量门写成 rc0，也不为消红修改测试或放宽 CSP。汇总：`gates/browser-attribution.txt`；最终原始：`browser-full.log`、`browser-full.rc`、`browser-receipt.json`；基线与单套补跑原文均在 `gates/`。
- 运行件诊断轮也保留：首轮 WebKit 缺库 rc3；第二轮 TLS/GIO 缺失中止；第三轮 `env -i` 未带 Go 缓存中止。最终用户态 wrapper、包 SHA 与 HTTPS/H2 探针在 `runtime/`。

### 4.4 OpenSpec strict：rc0

- 钉版 OpenSpec 1.16.0，本地安装。
- 最终 tasks 更新后重跑：`Totals: 106 passed, 0 failed (106 items)`。
- 原文：`gates/openspec-strict.log`、`.rc`、`openspec-final-environment.txt`。

## 5. 证据地图与剩余边界

- `SOURCE.json`：基线、SOURCE、tree 与撤修基。
- `source-diff.names`、`source-diff.stat`：SOURCE 相对 r72 的差异范围。
- `reverse-packages.txt`：Go 反查依赖包清单。
- `run-mutations.py`、`mutations/`：撤修复现。
- `gates/`：所有最终门、诊断轮、基线对照与具名 SKIP。
- `runtime/`：WebKit 用户态运行件说明、wrapper、包 SHA 和探针。
- `SHA256SUMS`：证据包完整性；可用 `sha256sum -c --strict SHA256SUMS` 核。

未做：不并 main、不部署、不升现网版本位、不读取或修改现网 env、不新增迁移。全量浏览器的四项 r72 同签名非零仍是既有套件／运行件问题，不因本交件关闭。

跑门及交件时磁盘：`overlay 3.7T 2.9T 623G 83% /`（高于 100GB 规则下限）。
