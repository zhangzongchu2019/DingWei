# 文件树 B P3-b 检查点（弹窗与管理页，待独立复核）

## 范围与坐标

SOURCE `91a8787094b704d331ee16678a893998458a0651`，父件为已送审 P3-a `efe14db71b15d849e1b6986f9d9fe0105345cea7`。切件前只读核对远端 main 仍为 `1d5941bc690182d7c54250833e665229f9614cb5`，且已是本分支祖先，无更新可 merge、无冲突。

本次无迁移、无版本位、无真实镜像／凭据／同步，不合 main、不部署。外部 lite 继续按 C-03 **BLOCKED／NOT_RUN**。

## 实现

- 预览链接闭集补齐 `mailto:`；共享 `md-render-core.js` 与 renderer 生成副本同步，嵌入资产 pin 按新字节更新。srcdoc 二次消毒只保留 HTTP(S)／mailto，统一 `target=_blank`、`rel=noreferrer noopener`。
- iframe sandbox 与 CSP 未放宽，仍无 `allow-scripts`／`allow-same-origin`。自动弹出数为 0；真实点击 HTTPS 仅弹出一次，外网由测试 route 拦截；弹窗路径 CLI 写入为 0。
- 新增独立 `GET /console/repo-grants` 管理页，生产路由为主 principal＋平台管理员双门。页面使用 go:embed、脚本 SHA CSP、no-store／nosniff／no-referrer，只调用既有 GET/POST `/api/console/repo-grants`。
- 授予／撤销均先显示精确对象再确认；principal generation 固定 0，group generation 由管理员显式填写并仍由服务端现核。仓库与主体输入有长度／字符闭集；列表与错误使用安全 DOM／textContent，失败不冒成功。

## 浏览器实测

Playwright 1.45.3；Chromium 151.0.7922.108；WebKit 17.4（build 2035）。

| 套件 | Chromium | WebKit |
| --- | --- | --- |
| preview 正常格 | rc=0；auto=0、真实点击=1、CLI=0 | rc=0；同左 |
| preview 14 把刀 | 14/14 具名业务红 | 14/14 具名业务红 |
| admin 正常格 | rc=0；principal、group generation=7、失败与撤销 | rc=0；同左 |
| admin 5 把刀 | 5/5 具名业务红 | 5/5 具名业务红 |
| copy / panel / CLI | 均 rc=0；CLI G1～G13 | 均 rc=0；CLI G1～G13 |

preview 刀：pixel-budget、byte-budget、count-budget、duplicate-image、image-concurrency、frame-lifecycle、preview-abort、late-response、closed-set-image、danger-scheme、html-escape、script-execution、rel-noopener、auto-popup。新增关键断言为 `P3_AUTO_POPUP_COUNT`、`P3_REAL_CLICK_POPUP_COUNT`、`P3_DANGEROUS_SCHEME_ANCHOR`、`P3_LINK_REL_NOOPENER_NREFERRER`；全部既有刀也在同一最终 SOURCE 重跑，未沿用旧夹具的失效 rc0。

admin 刀：xss、confirm-required、failure-success、principal-generation、input-closed-set，分别红在 `P3_ADMIN_TEXT_MUST_NOT_BE_HTML`、`P3_ADMIN_UNCONFIRMED_POST_COUNT`、`P3_ADMIN_FAILURE_MUST_NOT_REPORT_SUCCESS`、`P3_ADMIN_PRINCIPAL_GENERATION_ZERO`、`P3_ADMIN_INVALID_INPUT_NO_CONFIRM`。

每把刀均由套件参数在加载前改源码字符串，不修改被审工作树；rc 非零且日志含业务 AssertionError，不以启动错误或超时充当刀红。

## 其它门

- `go test ./internal/m8 -run TestRepoTree -count=1` rc=0；生产路由管理员／manager／member／匿名四格 rc=0。
- md-render-core Python 12 项 rc=0；Chromium 行为 parity 103/103 rc=0。
- 浏览器 runner 的 environment 与 PWA engine routing 两项自测均 rc=0；admin 双引擎已登记 SUITES／SUITE_ARGS。
- OpenSpec 1.16.0 `validate --all --strict --no-interactive` rc=0，88/0。

原始日志与逐项 rc 在 `raw/`，复算命令见 `COMMANDS.md`。

## 本检查点未宣称的总门

P3-c 才交完整 build rc0、六包 PG strict、全量浏览器 runner、真实 Console PWA 双引擎与 flood 至少三对 main→candidate 配对读数。本检查点不把这些项目写成 PASS；最终交件前仍会再次核对并 merge 当时 main，冲突即停报。
