# S-VIEW-FILE-TREE-B-IMPL 实施计划

- 执行者：k31t2075.zzc；计划时间：2026-12-03 UTC。
- 冻结设计：`qwen38mvb4/view-file-tree-b-20261201` tip `dacf78cd61b2697db0eb99a2120ce2732c4ada97`，`docs/design/view-file-tree-b/DESIGN.md`，设计 SHA256 `c8070f4bd589957f5f028e02317ffe961cc07d70af0d5ede63ca8beaf1ed6ab4`；最终设计复核 `170987293af688c769887b845cd6c3b44d421bdd` PASS。
- 业主决定：㊿-补248 第③条，rulings `986fbf9e`；**全部仓默认零授权**。
- 实施基线：`coder56solzzc/closeout-r70-r701-20261203` tip `1d5941bc690182d7c54250833e665229f9614cb5`。
- 实施分支：`k31t2075/view-file-tree-b-impl-20261203`。
- 估算：一名实施者 15–23 人日，已包含复制、图片预算、pin 等 R4/R5 细项，不另加费用。下列时刻以第 5 节冲突在 2026-12-04T12:00Z 前得到答复、无其它派单插入为前提；否则先报阻塞，不自改设计或默默扩期。
- 边界：只读已提交 Git 内容；不并 main、不部署、不升版本位，不执行现网 fetch/授权/建目录，不申请或写入真实凭据。v1 不做动画页内播放、全树搜索、路线 A、写 API、Git push、source-relay。

## 1. 基线实读与装配结论

1. 当前树没有 `internal/repotree`、`repo_grants`、`repo_read` 或现成 repotree 下载端点。旧 `specread` 只服务 OpenSpec/GitHub binding，按冻结设计保持其产品代码与 `ValidPath` 政策不动，仅增加 N1–N4 不回归断言。
2. Hub 装配点是 `internal/m8/hub.go:503` 的启动配置及 `internal/m8/hub.go` 的 `Hub` 字段；新增独立 `configureRepoTree`，不把本地 Git 塞进 `specread.Service`。未配置注册表、镜像或 cursor key 时服务为 nil，所有入口失败关闭。
3. 路由集中在 `cmd/workpulse/console_routes.go`，全路由扫描在 `cmd/workpulse/console_routes_test.go`。新内容 API 直接挂在 Hub 的 `/api/console/repo-*`，用 `RequireConsolePrincipal`；管理 API/页用 `RequireConsolePrincipal＋RequireConsolePlatformAdmin`。不把仓读 API 混进 `/view/{sessionName}` 的终端解锁或 view-service 反代。View 面板只在浏览器内同源调用 Hub；旧 Console 关闭或没有可认 principal 时面板不可用，不能借终端票放行。
4. View 页经 `internal/m8/terminal.go` 反代到 `view-service/view_service.py`，前端单一事实源为 `view-service/renderer-canary-sse.html`；Markdown 共享件为 `view-service/md-render-core.js`，同步副本和漂移闸必须保留。新增面板接线、预览桥和回归，不改 View 页现有 CSP、CLI 输入通道或终端帧协议。
5. 当前迁移有两套目录。本功能属于 Hub PG 的 `internal/store/migrate/migrations`，identity 号段现有最大 **0122**；暂拟 **0123_repo_grants.sql**。不动旧 `internal/store/migrations`（其 0085 属另一套账本）。每次实施前重新 fetch 并核号，若 0123 已被占用则顺延并在交件说明，不改域表、不新建域。
6. 当前基线没有 lite L-R1-01 外部 Console 会话/`repo_read` 装配。内部 View 可先交付；外部 lite 仅保留独立授权接口和失败关闭测试，不把内部 principal、service account、AG 通讯授权或终端授权推导成仓读授权。

## 2. 切片总表

| 片 | 范围与人日 | 预计交件时刻 | 进入条件 |
| --- | --- | --- | --- |
| P1 | 授权与零授权默认、镜像原子发布、LocalGit 只读树浏览；6–8 人日 | 2026-12-11T12:00Z | C-02 有裁定；本地测试仓即可，不需现网镜像 |
| P2 | 文件预览、下载、Markdown/CSP、图片解码预算；5–8 人日 | 2026-12-18T12:00Z | P1 交审；C-01 有裁定 |
| P3 | 剪贴板确认事务、弹窗、管理页完善、外部 lite 适配及总门；4–7 人日 | 2026-12-30T12:00Z | P2 交审；外部部分另受 C-03 约束 |
| 合计 | **15–23 人日** | — | 每片只追加提交，复核意见回来前该片冻结 |

每片先补对应 OpenSpec change（`openspec/changes/view-file-tree-b/` 的 proposal/design/tasks/spec deltas 与 context），规范只取冻结设计最新 R5 口径；历史 R1–R4 被替代段不拼回合同。设计变更只能由组长/业主另件裁定。

## 3. 分片文件、迁移、测试与浏览器格

### P1：授权与零授权默认＋仓库只读树浏览（6–8 人日）

**实现文件（预定）**

- `internal/repotree/`：`service.go`、`manifest.go`、`sync.go`、`localgit.go`、`cursor.go`、`pins.go`、`cache.go`、`errors.go` 及对应 `_test.go`。
- `internal/store/repo_grants.go`、`*_test.go`；`internal/store/migrate/migrations/0123_repo_grants.sql`；迁移账本/域测试所需的最小更新。
- `internal/m8/console_repotree.go`、`console_repotree_admin.go`、页面资源与整包测试；`internal/m8/hub.go` 仅增加独立装配字段/启动配置。
- `cmd/workpulse/console_routes.go`、`console_routes_test.go`；`cmd/workpulse` 如需独立同步子命令，只增加本地命令装配，不开现网动作。
- `view-service/renderer-canary-sse.html` 的树面板、分支选择、按目录分页和 stale/last_sync/commit 展示；新增 `view-service/repo-tree-browser-regression.js`；登记 `tools/run-browser-regressions.py` 的 `repo_tree_chromium`、`repo_tree_webkit`。
- `internal/specread` 只加 N1–N4 政策不回归测试，不改 `service.go`、`ValidPath`、`Binding`、旧 handler。
- 配置样例/runbook 只写名称和权限要求：`DW_REPOTREE_ENABLED`（默认关）、仓注册表、bare 根、同步周期、cursor key 私有状态路径；不写真实路径授权或凭据值。

**功能边界**

- 注册表 allowlist → 默认无 grant 即 403；principal/AG 显式 grant；principal/tenant/AG 有效性与世代现核；慢读后二次核权；授权永不缓存。
- 分代 staging fetch → 旧代先留存 → `dw-published.json` fsync＋rename；reader 只认 published∪retained，持每仓稳定 flock 登记 pin；K=2、每仓并发 8、pin 总上限 64、真实总 deadline 120s、v1 不 prune 对象。
- `Branches/ListDir/ReadBlob` 固定 40hex commit 与 blob OID；`ls-tree -l -z --full-tree`、受限 `cat-file`；路径/模式闭集、8MB/2MB+1 流界、单进程 15s、目录 10 万、每页 500。
- cursor 固定字段序 JSON＋HMAC-SHA256，绑 repo/commit/dir/last_name/iat；TTL 1800s、未来容差 60s、常数时间比较；授权先于 ETag/304，响应 `private, no-store`。

**PG strict／单元与集成**

- `HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 go test -v -count=1 -p=2 -timeout=60m ./internal/repotree ./internal/store ./internal/store/migrate ./internal/specread ./internal/m8 ./cmd/workpulse`。
- 临时 PG 覆盖迁移、默认零授权、principal/AG grant、撤权、世代变化、两实例并发与回滚；本地临时 bare 仓覆盖双分支部分 fetch 失败、崩溃残留、pin 跨进程、乱序/超时/超限 Git 输出。交件记录实际用例数与具名 SKIP；非环境缺不得 SKIP。

**撤修刀（恢复前必须红在业务断言）**

- 删 grant/读后复核 ⇒ 越权读、慢读中途撤权仍 200 红；授权后移 304 ⇒ 撤权条件请求 304 红。
- 删路径/commit/mode 校验 ⇒ `..`、绝对路径、闭集外 commit、symlink/submodule 红；删 cursor 上下文绑定 ⇒ N5 跨 commit 跳项红；另做 HMAC、TTL 刀。
- writer＋reader 同撤 manifest 机制 ⇒ 双分支混代红在 `PUBLISHED_SNAPSHOT_MUST_BE_COHERENT`；truncate 半写专刀用测试栅栏，不靠随机竞态。
- 撤 pin 锁内计数/120s 取消 ⇒ 同仓第 65 个 pin、超时后正文红；锁/时钟不可读必须不清理。

**浏览器格**

- Chromium＋WebKit：无 grant 不见内容、管理员授予后出现、分支切换、目录懒加载/翻页/cursor 失效重头来、stale 横幅、撤权后 403 而非 304。
- 新套件双引擎过后，再跑不选格的全量 `python3 tools/run-browser-regressions.py`；既有 OpenSpec/specread 浏览器格不回归。

### P2：文件预览与解码预算（5–8 人日）

**实现文件（预定）**

- `internal/repotree`：blob 元数据/正文/下载响应、私有不可变 LRU、二进制与 UTF-8、1MB 软限/2MB 硬限。
- `internal/m8`：预览、授权图片、授权下载 API 与闭集 image/snippet 登记；响应错误闭集、授权后 304、二次核权。
- `view-service`：md-render-core 消费接线、sandbox iframe/srcdoc、nonce CSP、授权图片桥、格式头检查与预算管理；新增本地合成图片夹具及双引擎回归。
- OpenSpec deltas 与 runbook 更新；不改公共 Markdown 的既有转义/图片政策，不新增外网资源。

**功能边界**

- 预览 iframe 仅 `allow-scripts allow-popups allow-popups-to-escape-sandbox`，无 same-origin/top-navigation；`img-src data:`，链接仅 http/https/mailto 且 noreferrer/noopener；XSS 刀只断言注入节点，不关 CSP。
- 图片每请求完整授权；MIME 闭集 png/jpeg/gif/webp，SVG 拒；单图 2MB、整页压缩 8MB、50 张、取图并发 2。
- 头部四步不可调：有界前缀并按 16,777,216 像素保守预占 → 真实头改预占 → 2MB 余流 → 解码前同格式一致性复核；宽高各 4096、单图 16,777,216、整页 67,108,864 像素；去重/引用计数/取消与实例释放。
- 动画 GIF/WebP 只占位，不页内播放；下载原文件走新 repotree 下载端点的同一 repo_grants、commit/path/mode/blob 绑定和双次核权，不借其它文件 URL，不回流预览。
- 已送字节不可远程收回；撤权后的新请求 403，切账号/实例退出清理并丢弃迟到响应。

**测试与刀**

- PG strict 包同 P1，另覆盖图片/下载撤权与缓存命中后撤权；单元测试覆盖声明≠实际、NUL、非 UTF-8、超软硬限、伪造 PNG/JPEG/GIF/WebP 头、不一致格式、流中止和预算释放。
- 必红刀：大小上限、NUL、HTML 转义、href scheme、单图像素、整页预占、重复 imageId、并发 2、迟到响应、服务端授权链。每刀保留正常/撤守卫/恢复三档及业务断言原文。

**浏览器格**

- Chromium＋WebKit：Markdown/代码预览、XSS 结构、链接 scheme、无外网请求、图片正常/超限/伪造头/超总预算/动画只下载、撤权与切实例清理、下载不再内联。
- 跑新双引擎套件及全量浏览器 runner；`md_render_core_sync/parity`、既有图片/注入格必须全绿。

### P3：剪贴板／确认事务／弹窗与收口（4–7 人日）

**实现文件（预定）**

- `view-service`：postMessage 来源/实例/nonce 校验、snippetId 闭集、可信原文映射、父页确认条、权限失败与手动选文、实例销毁；链接真实点击与弹窗回归。
- `internal/m8`：预览实例和片段登记所需服务端配合；管理授予页的 Origin/CSRF/输入闭集与审计。
- 外部 lite 仅在 C-03 闭合后接独立 `repo_read`；无依赖时只交失败关闭和内部完整面板，不伪造外部验收。
- `docs/reviews/view-file-tree-b-impl/`：SOURCE、门日志、变异清单、浏览器矩阵、具名 SKIP、交接记录。

**测试与刀**

- 同一 iframe 伪造任意 text/错误 snippetId ⇒ 忽略且无确认条；合法 snippetId 未经父页确认 ⇒ 写计数 0；权限拒绝 ⇒ 明确失败，不报成功。
- 确认条冻结 `(request_id,snippetId,hash,instance)`；mousedown→mouseup 期间合法 TWO 请求也忽略、不排队不替换；撤守卫后复制 TWO 必须红在“复制内容=ONE 快照”。
- 错误 source 与同源伪造分开下刀；浏览器先显式授予剪贴板权限，避免权限拒绝掩盖守卫变异；另测权限拒绝格。
- 弹窗只在真实用户点击发生，无自动弹出；预览聚焦/复制/确认不写 CLI；账号切换/实例退出使旧确认失效。
- 全量 Go/PG strict、run-build-tests、OpenSpec strict、双引擎专项与全量浏览器 runner；汇总各片实际用例数、SKIP 和变异红绿。

**预计交件内容**

- 内部 View 完整三片；外部 lite 若依赖未闭合，单列为 BLOCKED/NOT_RUN，不以内部结果冒充。最终只交实施分支，不合 main、不部署、不升版本位。

## 4. 每片统一交件门与证据

1. `SOURCE`：40 位 tip/tree、父提交、冻结设计/业主裁定/基线坐标、工作树干净状态、环境版本和 UTC。
2. `scripts/run-build-tests.sh` 原始日志与 rc0；相关 PG strict **整包**，列用例数、具名 SKIP 与原因；OpenSpec 1.16.0 `validate view-file-tree-b --strict` 和 `--all --strict`。
3. 浏览器 Chromium/WebKit 专项原始日志、浏览器版本、权限前提、SKIP；全量 runner 不选格。新增套件必须先登记 `SUITES`。
4. 每把撤修刀保存正常绿、撤守卫业务红、恢复绿及 patch；红必须落在对应业务断言，编译失败、超时或测试没跑到不算。
5. 只追加提交、普通 push；推送后以 `git ls-remote` 原行核对 tip，再报坐标。复核意见回来前不继续改该片；不以自测代替别席验收。

## 5. 读到装配/路由后的冲突与待裁定（先报，不自改设计）

### C-01（阻断 P2）：冻结设计要求服务端生成预览，但现有 md-render-core 是浏览器 JS

- 设计 §12.1 要求“服务端生成预览 HTML”时做 scheme 消毒、图片占位和片段登记；当前 `view-service/md-render-core.js` 只产 HTML 字符串，现有消费方都在浏览器执行，仓内没有 Go/SSR Markdown 装配。其在非浏览器环境还会因缺少 `location` 静默改变图片结果，不能直接在 Node SSR 中当作等价路径。
- 请组长裁定：**甲（建议）**允许在 View 父页可信上下文运行同一 md-render-core 生成 srcdoc，服务端仍负责授权原文、不可变 snippet/image 闭集与响应，另做浏览器结构门；**乙**坚持服务端渲染，则另批 SSR 运行时/依赖、部署进程和预算。未裁定前不实现 P2 预览，不擅自把“服务端”改成“父页”。

### C-02（阻断 P1 的 AG grant）：repo_grants 字段未显式包含 AG 世代

- 设计 §2.2 的表字段只有 repo_id/subject_kind/subject_id/permission，但 §9.4 又要求 AG 过期、解散、世代变更即时失效，新 AG 须重新授予。现有身份模型把 `ag_code` 与 `ag_generation` 分列；只存 code 会使同 code 新世代继承旧 grant。
- 建议在 0123 增加 `subject_generation`（principal 固定 0；group 记录授予时 AG generation），授权 SQL 同时匹配 code＋generation＋有效期＋未解散＋席位未吊销。请确认这是冻结设计的实现补全，而非另改授权模型；未确认前只实现 principal grant 和 AG fail-closed，不交 P1 完整件。

### C-03（仅阻断外部 lite 验收）：L-R1-01 不在实施基线

- 当前代码没有外部 Console 受限 principal 会话或 `repo_read` capability。请给可依赖的 lite 合入坐标与 principal/tenant/AG 解析合同；在其到达前，外部路径保持 403/不可用，不借内部 N3、终端票或 AG 通讯权推导。P3 的外部浏览器格和端到端只能标 BLOCKED/NOT_RUN。

### C-04（运维前提，不是自授权项）：镜像与私有状态需要平台配置

- 需要 prodops/组长提供并批准：repo_id→bare 路径注册表、Hub host 控制目录及读服务/同步进程权限、只读上游凭据的保管位置、是否复用 SYNC_OK 工具、同步启用窗口。真实 fetch、webhook、建 bare、授予 grant、部署均不在本单授权内。
- cursor HMAC key 可由实现生成本机随机 32 字节的测试件；生产 key 的持久路径/轮换仍按平台密钥管理，不写入 Git、manifest、日志或响应。

## 6. 当前结论

装配与路由可按独立 repotree＋Hub REST 实现，旧 specread 和终端协议无需改动；目前没有发现必须推翻路线 B 的代码冲突。P1 的 AG grant 需 C-02 澄清，P2 必须等 C-01，外部 lite 等 C-03。内部只读树可先用本地临时仓和 principal grant 开工；任何未裁定项均保持失败关闭，不用实现选择冒充设计决定。
