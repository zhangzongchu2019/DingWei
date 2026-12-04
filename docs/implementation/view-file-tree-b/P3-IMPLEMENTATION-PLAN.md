# 文件树 B P3 实施计划（复制确认／显式弹窗／管理页／总门）

- 执行者：k31t2075.zzc；计划日期：2026-12-04 UTC。
- 分支：`k31t2075/view-file-tree-b-p3-20261204`。
- 冻结基线：`36fc4b5bfad2710f9dd0a3074115944b0e811243`；P2-R2 由 coder56 `13c9cdef` 复核 PASS。
- 权威设计：`docs/design/view-file-tree-b/DESIGN.md@dacf78cd61b2697db0eb99a2120ce2732c4ada97` 的 R5 最终口径，及 ㊿-补250 C-01～C-04。
- 范围：RTR-010 的复制冻结确认与真实点击弹窗、平台管理页、内部完整面板总门；外部 lite 依 C-03 保持 403／不可用并标 **BLOCKED／NOT_RUN**。
- 估算：4–7 人日，沿用原 15–23 人日总估算，不另加费用。最终交件不晚于原计划 **2026-12-30T12:00Z**；下述中间点是计划检查点，不是提前放行。
- 边界：不合 main、不部署、不升版本位，不接真实镜像／凭据／同步，不启用现网授权，不做路线 A、写 API、Git push、动画页内播放或全树搜索。

## 1. P2 现状实读与 P3 入口

1. 服务端 `internal/repotree/preview.go` 已返回授权原文、snippet/image 闭集、每个 snippet 的精确 text/hash；父页 `view-service/renderer-canary-sse.html` 已把 snippet 放入当前预览实例的 `pc.snippets`，不需要子页回传任意 text。
2. P2 按 C-01 甲在父页执行 md-render-core，iframe `sandbox="allow-popups allow-popups-to-escape-sandbox"`，没有 `allow-scripts`／`allow-same-origin`；srcdoc CSP 为 `default-src 'none'`，P2-R2 实测脚本执行计数为 0。当前 Markdown `.copy-code` 按钮被隐藏并 disabled，复制产品路径留待 P3。
3. 当前 `closePreview()` 已取消读取、释放图片、移除 iframe；文件树关闭、目录／分支／仓切换均经过实例失效路径。P3 复用该实例代次，不另开常驻 iframe，不放宽 sandbox/CSP。
4. 管理 API 已在 `internal/m8/console_repotree.go`：GET/POST `/api/console/repo-grants`，双管理员门、同源 Origin/JSON/Fetch Metadata/query 拒绝、16KiB 严格 JSON；`internal/repotree/grants.go` 已有 grant/revoke/List 和追加审计。0123 已含 `repo_grants` 与不可改审计表，因此管理页只是既有 API 的可信 UI，不需新域表。
5. 当前预览链接只保留 HTTP(S) 并设置 `target=_blank`、`rel=noreferrer noopener`；P3 按 RTR-010 补 mailto 与真实点击／自动弹出计数门，不改既有 CLI 输入通道。
6. 外部 lite 尚无批准的 Console-principal 适配；`repoTreeActor` 已明确失败关闭。本片不伪造外部会话或把内部 principal 映射成外部授权。

## 2. 开工前待裁定冲突 P3-01（不自行改设计）

**冲突**：冻结 R5 13.1／14.1 与 RTR-S010 描述“iframe 内复制按钮发 postMessage，父页接收当前实例的 snippetId”；但已批准并经 P2-R2 PASS 的 C-01 甲明确禁止 `allow-scripts`，当前 srcdoc CSP 也禁所有脚本。无脚本 iframe 不能执行复制桥或发出合法 postMessage，父页也无法在 opaque origin 中给子页按钮绑事件。仅保留现有 postMessage 监听器不会有可用的用户复制路径。

可选处置：

- **甲（建议）**：继续禁止 `allow-scripts`／`allow-same-origin`，把“选择 snippet、发起复制请求”的按钮／列表放到父页可信 DOM；仍只引用当前实例服务端 snippet 闭集，父页确认条与 `(request_id,snippetId,hash,instance)` 冻结规则不变。iframe 来的任意 text／snippetId 只作负例并一律忽略。此方案是 R5 复制入口的另一次批准偏差，须同步修订设计／RTR-S010 后实施。
- **乙（不建议）**：为 iframe 恢复 `allow-scripts` 并另定 nonce CSP，使原复制桥可运行。这会推翻 C-01 甲和 P2 的零脚本边界，需要重新审整个 srcdoc 威胁模型，本计划不默认采用。

在组长明确裁定前，不实现任一复制入口，不擅自放宽 sandbox；管理页与既有弹窗负例可先做。若裁甲，浏览器“合法请求”从父页 snippet 控件发起，同时保留错误 source／同源伪造／旧实例等负例；若裁乙，须另收完整安全门与复核要求后再排实施。

## 3. 分片实施

### P3-a：复制确认事务与实例生命周期（2–3 人日；P3-01 裁定后）

**预定文件**

- `view-service/renderer-canary-sse.html`：按裁定接复制入口、父页确认条、不可变快照、权限失败与手动选文；在 `closePreview()` 和账号／实例切换处清确认态。
- `internal/repotree/preview.go`、`preview_test.go`：仅在闭集／字节范围或 hash 契约需要补齐时改动；不采信子页 DOM/text，不新增写 API。
- `internal/m8/console_repotree.go` 及测试：仅当闭集响应需要补服务端字段时改动；授权与预览端点顺序不变。
- 新增 `view-service/repo-tree-copy-regression.js`，登记进 `tools/run-browser-regressions.py` 的 Chromium／WebKit 两套。

**事务实现门**

1. 确认出现即冻结 `(request_id,snippetId,sha256(text),instance)` 与精确原文；确认按钮只读该闭包快照，写前重算 hash，不读可覆盖的“当前片段”变量。
2. 待确认期间后续请求一律忽略：不替换、不排队、不累计；完成或关闭后才接受下一请求。账号切换、预览关闭、仓／分支／目录变化和实例销毁均使 request_id 失效。
3. `navigator.clipboard.writeText` 只在父页真实确认后调用；权限拒绝显示失败并提供父页选文手动复制，不写成功状态。复制、聚焦、弹窗均不写 CLI。
4. 若裁甲，父页 snippet 列表只从 `pc.snippets` 生成，按钮含来源 repo/commit/path 和精确片段预览；iframe 没有合法写剪贴板路径。若裁乙，另按批准协议核 source、null origin、type、instance、nonce 与 snippetId。

### P3-b：真实点击弹窗与平台管理页（1–2 人日）

**预定文件**

- `view-service/renderer-canary-sse.html`：mailto 闭集和链接行为的最小补齐；维持 HTTP(S) 的 `noreferrer noopener` 与 sandbox 令牌。
- `view-service/repo-tree-preview-regression.js`：扩充真实点击／自动弹出／危险 scheme／CLI 零写入断言。
- 新增 `internal/m8/console_repotree_admin_page.go`、`console_repotree_admin.html`、`console_repotree_admin.js`：复用独立管理页 go:embed、脚本 SHA CSP、no-store/no-sniff/no-referrer 模式。
- `cmd/workpulse/console_routes.go` 与路由扫描：新增 `GET /console/repo-grants`，仍为主 principal＋平台管理员双门；不改现有 API 路径和权限语义。
- 新增 `internal/m8/console_repotree_admin_page_test.go`、`view-service/repo-tree-admin-regression.js`，并登记双引擎套件。

**管理页门**

- 只调用既有 GET/POST API；repo、subject kind/id/generation、operation、request_id 采用固定输入闭集和长度限制，授予／撤销前显示精确对象，响应失败不报成功。
- 列表与错误一律用 textContent／安全 DOM，不把 principal、repo 或审计文本拼进 HTML；页面不显示凭据，不提供真实镜像同步或默认授权开关。
- 同源 JSON、无 query、Fetch Metadata、平台管理员和审计追加继续由服务端强制；隐藏按钮不算授权。principal generation 固定 0，AG generation 不由 UI 猜算，必须由管理员从既有已核身份来源填写／选择并经服务端现核。

### P3-c：外部失败关闭、总门与证据（1–2 人日）

- 外部 lite 只保留现有 403／不可用回归，浏览器格标 **BLOCKED／NOT_RUN**，注明等待 L-R1-01 与另单补验；不以内部 principal 通过冒充外部 PASS。
- 汇总 P1/P2/P3 的实际用例数、具名 SKIP、变异红绿、浏览器矩阵和已知性能观察；证据放 `docs/reviews/view-file-tree-b-p3-20261204/`，含 SOURCE、命令、UTC、原始日志、rc、SHA256SUMS。
- 交件前 fetch 并 merge 当时 main；有冲突即停报。推送后核 `ls-remote`，只报 Git 坐标，不合 main、不部署。

## 4. 迁移与依赖

- **P3 预计无新增迁移**。0123 已有授权与审计表，复制确认是浏览器内存事务，弹窗和管理页不需要新持久字段；因此当前不申请 0126。
- 若实读发现确需新 PG 迁移，开写前另向组长报号登记，以当时登记为准；不直接占用 0126，不改旧 `internal/store/migrations`。
- 只用既有 md-render-core、Playwright 和本地临时 PG／Git／principal。无新外部服务、真实凭据、系统依赖升级或生产配置。

## 5. 测试矩阵与撤修刀

| 面 | 正常断言 | 必做撤修刀（红在业务断言） |
| --- | --- | --- |
| 伪造复制 | 任意 text、未知 snippet、错误 source／instance／nonce（适用时）无确认、写计数 0 | 分别撤 source／instance 守卫与 snippet 闭集；不得以另一守卫挡住冒充单刀 |
| 明确确认 | 合法 snippet 未确认时写计数 0，确认后内容等于闭集原文 | 请求到达即自动写 ⇒ 红在未经确认不得写 |
| 冻结竞态 | ONE 确认条显示后，mousedown→mouseup 期间合法 TWO 被忽略且不排队；最终仍复制 ONE | 允许待确认覆盖 ⇒ 红在“复制内容＝ONE 快照／hash” |
| 快照完整 | 写前 hash 一致；实例退出／账号切换后旧确认无效 | 写前不核 hash 或旧实例未清 ⇒ 红在原快照／旧实例不得写 |
| 权限失败 | 显式拒绝时显示失败与手动选文，不报成功 | 把 reject 当成功 ⇒ 红；成功格先显式授予剪贴板权限，避免权限掩盖刀 |
| 弹窗 | 仅真实点击打开允许 scheme，自动弹出 0；危险 scheme 无入口；CLI 写 0 | 撤真实点击或 scheme/rel 守卫 ⇒ 各红在弹窗计数／结构断言 |
| 管理页 | 非管理员 403；跨站、query、错 Content-Type 拒；输入闭集、失败如实、审计追加 | 撤管理员门、Origin/Fetch Metadata 或输入闭集 ⇒ 各红在越权／CSRF／非法对象断言 |
| 生命周期 | 关闭预览移除 iframe、取消请求、清确认与图片；PWA 更新不受影响 | 撤清理 ⇒ 红在旧确认／旧 iframe／迟到响应不得生效 |

浏览器至少覆盖：copy、preview、panel、admin 的 Chromium／WebKit 专项；renderer CLI 像素门、真实 Console PWA 双引擎；最后不选格跑全量 runner。新增套件全部登记 `SUITES`／`SUITE_ARGS`，不以专项替代全量。

Go／文档门：`scripts/run-build-tests.sh`；`internal/repotree`、`internal/store`、`internal/store/migrate`、`internal/specread`、`internal/m8`、`cmd/workpulse` 六包完整 PG strict（不是只跑新用例）；OpenSpec 1.16.0 `validate --all --strict`。记录所有具名 SKIP，不能把 NOT_RUN 记 PASS。

## 6. O-TREEB-FLOOD-PERF 配对读数

P3-a／P3-b 会改 renderer，因此最终证据必须附 flood 配对，不因 P2-R2 PASS 省略：

1. 先写固定 PLAN，再在同机、同 Node／Playwright／Chromium、同测试源码与默认工作量下，按 `main-1 → candidate-1 → main-2 → candidate-2 → main-3 → candidate-3` 完整跑至少三对；不挑轮、不跑到绿、不改 5000/s 阈值、工作量或断言。
2. main 锚为交件时合并的 main，candidate 为同一合并结果上的 P3 SOURCE；记录两者 commit、renderer／压力脚本 SHA，逐秒 loadavg、起止 UTC、flood push/s、late-order push/s、全部业务断言和原 rc。
3. 不与本席其它长门并行；保留红绿和宿主负载差异。若 candidate 相对相邻 main 继续约 9% 或更差，只如实报性能观察／阻塞，不自行归为噪声、不重基门。
4. 配对读数是性能证据，不能替代全量 runner 中的 `renderer_flood_stress`；全量原始 aggregate rc 也照实交。

## 7. 检查点与交件

| 检查点 | 预计时刻 | 内容 |
| --- | --- | --- |
| 本计划 | 2026-12-04T03:59Z 前 | 实读、P3-01 冲突、切片／门／性能计划；只交文档 |
| P3-a | 2026-12-11T12:00Z 前，以 P3-01 已裁定为前提 | 复制确认与生命周期检查点；未裁定则报 BLOCKED，先做 P3-b |
| P3-b | 2026-12-18T12:00Z 前 | 弹窗、管理页及双引擎专项 |
| P3-c | 2026-12-23T12:00Z 前 | 六包 strict、build、OpenSpec、全量 runner、flood 配对和证据 |
| 最终截止 | 2026-12-30T12:00Z | 留作返工与 main 更新缓冲；复核意见只追加修复 |

每 24 小时用一两行报进度。任何设计冲突、迁移需求、现网／凭据／外部服务需求先停报；不自行扩权或改冻结门。
