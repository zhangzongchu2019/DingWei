# P2d-c 全量浏览器读数与归属

## canonical runner

最终 SOURCE `a020756974ef8904a76bceda99f3f544229a2205` 上运行 canonical `tools/run-browser-regressions.py`，rc3。WebKit 预检缺宿主库，receipt 中 98 套全部 rc3，实际业务套件 0 套执行；这不是 PASS。未安装 root／系统依赖，WebKit 为 **ENV NOT_RUN**。原文：`full-runner.log`、`full-runner.receipt`、`full-runner.rc`。

## 诊断续跑

`run_all_after_webkit_preflight.py` 仅跳过上述已记录失败的预检，实际套件逐个执行。显式 `--webkit` 命令有 20 秒环境保护；两个夹具在启动失败后未关闭本地 server，因此留下 `DIAGNOSTIC_WEBKIT_TIMEOUT` 并记 rc3。Chromium 未缩短任何业务等待。

- 候选：98／98 套有 receipt，74 套 rc0；aggregate rc3。
- 前片干净基线 `c1b190edeca9a0685c68792da4ce8bd3d6242960`：96／96 套有 receipt，74 套 rc0；aggregate rc3。
- 新增 `renderer_delivery_withdraw_chromium` rc0，7／7；新增 WebKit 格 rc3／ENV NOT_RUN。
- Console backlog Chromium 10／10、renderer_c2 HARD PASS 25、PWA Chromium 与真实 PWA Chromium 均 rc0。

机器读数：`full-diagnostic-summary.json`、`baseline-full-diagnostic-summary.json`、`baseline-candidate-comparison.json`。

## 共同套件逐项比较

共同 96 套中，21 套候选非零与基线**完全同码**；唯一码变化为 `console_specs_browser` 基线 0、候选 1。该格随后独立复跑：候选 3／3 rc0（每次 assertions=220、failed=0），基线 1／1 rc0。完整诊断的一次 `no-reply` 100ms 文案读数失败未稳定复现，原文保留，不伪称首轮全绿，也没有稳定新增业务红。

候选与基线同码的非零包括：

| 套件 | 候选／基线 | 归属摘要 |
| --- | --- | --- |
| `renderer_delivery_status` | 2／2 | 两边均在既有第 115 行“已建立 1 条关联重投”等待超时；另独立 `delivery-ack-v2` admission-unknown 文案探针也在两边复现 |
| `renderer_cli_view` | 2／2 | 两边 G12 flood／late-order 页面未收齐；G1～G11、G13 与像素门均通过 |
| `renderer_flood_stress` | 1／1 | 两边高负载下 flood 收齐／calm 完整性红，receipt 记录 loadavg；不归本件新增 |
| `console_safari_ux_chromium` | 1／1 | 两边同样 11 PASS／5 FAIL，失败均为既有 `userAgent` undefined |
| `feishu_contacts` | 1／1 | 两边同为 CSP 禁止 unsafe-eval |
| `console_feishu_contacts_panel` | 1／1 | 两边 Chromium 业务断言已 PASS，临时 Go module 目录清理 EACCES |
| `feishu_account` | 1／1 | Chromium 两宽度通过，随后 WebKit 缺库 |
| 其余 WebKit／双引擎格 | 同码 | 同一宿主 WebKit 缺库；不同旧脚本以 rc1、rc2 或 rc3 表达，未把非零码一律冒充同一业务原因 |

`console_pwa_webkit`、`console_pwa_real_webkit`、新增撤回 WebKit 及 `renderer_history_live_order_webkit`／`inbox_lag_webkit` 的诊断保护均为 ENV，不是业务 PASS。完整日志保留所有原始错误，复核方应在具备 WebKit 宿主库的环境重跑 canonical 双引擎总门。

## 诊断设置失败保留

- `full-diagnostic-stuck.*`：第一轮在 `renderer_history_live_order_webkit` 启动失败后夹具不退出，主动终止本席诊断进程组，rc143。
- `full-diagnostic-wrapper-error.*`：首次加超时时误向 runner 包装函数传 `timeout`，TypeError；未计入业务结果。
- 最终 `full-diagnostic.*` 才是上述 98 套完整诊断 receipt。
