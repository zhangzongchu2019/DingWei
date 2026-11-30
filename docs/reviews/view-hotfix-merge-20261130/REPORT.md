# S-VIEW-HOTFIX-MERGE 复核交付

## 范围与变更

- 基线：`main` closure `80c6e75d`。
- 现网热修来源：`47f9ac6a0ba1b24eb9b4efbf6990dd1614e8237b`，原父提交 `3ee430cf`；移植到新基线的提交为 `2370ec66f93604081f6e8d94f5a16af2e140b9db`。
- 浏览器回归、OpenSpec 与本报告提交：`6d4d9f37306ca5c16ef8e24eb76b5840e3d8fdb2`。
- `view-service/renderer-canary-sse.html` SHA-256：`ca9b180d827cc0c97a2490b0f12e8c1e1711f06bbe9b1f4a79931029c8085552`，与现网热修锚一致；原始热修提交内同一路径字节的 SHA-256 相同。
- O-1：在 `tools/run-browser-regressions.py` 注册 `renderer_history_live_order_chromium` 和 `renderer_history_live_order_webkit`。两个 runner case 均运行同一条排序断言。
- O-2：夹具包含不同 generation 且无 `ts` 的旧历史，以及无 `ts` 的新实时回复。候选 Chromium、WebKit 均输出 `HISTORY_LIVE_ORDER_OK`。对基线 `origin/main` 的 renderer 覆盖执行同一回归，rc=1，业务断言观察到 `OLD_LAST` index 4 晚于实时回复 index 1，明确排序错误；日志 `/tmp/view-hotfix-negative-final.log`。

## 门读数

### run-build-tests

在锁定隔离 Python venv `/tmp/r64a-helper-venv` 中执行完整 `scripts/run-build-tests.sh`，最终 rc=0。汇总标记 `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`。Helper Claude 与 Codex 各 1368/1368；Python 27 个文件，unittest 汇总 314 项（另有两个自定义输出脚本）；Shell 2 个脚本。最终日志 `/tmp/view-hotfix-run-build-tests-r64a.log`。此前三个环境尝试因全局 `.pth` helper hook 与默认解释器不兼容而失败；均保留在 `/tmp/view-hotfix-run-build-tests*.log`，未更改源码绕过。

### 全量浏览器 runner

未传 suite 过滤参数执行 `python3 tools/run-browser-regressions.py`。注册并执行 78/78 suites；76 个 rc=0，`console_pwa_webkit` 与 `console_pwa_real_webkit` 各 rc=3。runner 总 rc=3 / `aggregate_rc=3`，所以完整矩阵没有全绿。

这两条既有 PWA WebKit suite 的日志均为 `ENVIRONMENT_UNAVAILABLE`：Playwright 报宿主缺 WebKit 系统依赖（GTK 4、GStreamer/AVIF 等）。runner 其他 WebKit legs 正常，包括本次新增的历史排序 WebKit；新增 Chromium/WebKit 两个 case 都是 rc=0。已使用上次复核环境中的临时 WebKit wrapper 与 Xvfb（`:78`）；PWA 两脚本自行启动 bundled WebKit，没有读取 `PW_WEBKIT_EXECUTABLE`，因此仍触发宿主依赖检测。完整日志 `/tmp/view-hotfix-browser-runner-final.log`。

### OpenSpec

执行 `OPENSPEC_TELEMETRY=0 openspec validate --all --strict --no-interactive`，rc=0，73 passed / 0 failed。日志 `/tmp/view-hotfix-openspec-strict-committed.log`。

## 结论与交付边界

热修字节、O-1/O-2 与新增回归通过。隔离 build 门、OpenSpec strict 通过；全量浏览器 runner 因两条非本次新增的 PWA WebKit legs 环境不可用而 rc=3，不能记为整包绿。本分支尚未推 main；只交指定复核分支，供业主决定是否接受这两条环境缺口。
