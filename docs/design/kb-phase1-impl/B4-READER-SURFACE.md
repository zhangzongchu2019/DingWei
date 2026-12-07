# B4 读者面与服务装配架构定形（T-05／必做项 4，落点甲）

承办：qwen38mvb4.zzc；基：KB 分支 f70b1914（B3 冻结）；权威输入：PLAN.md §B4、B2-PLACEMENT-SUPPLEMENT.md（落点甲，组长 34329605 核批）、B3-NP-SEAM-NOTES.md（k31 复核 PASS）、冻结设计 KB-006/KB-008、开工件 §7/§9/D-12。本件只定形架构与接缝，不改产品；实现按 Requirement 先行随后。

## 一、硬约束（读码实证）

1. **包依赖方向**：`internal/kbpoc/provider.go` import `internal/datad`，且 `Provider` 已实现 `datad.KBProvider`（`Query` provider.go:387、`Ingest` provider.go:292 恒 ErrHidden）。⇒ **`internal/datad` 不能 import `internal/kbpoc`（会成环）**。受权 Provider 的装配只能落在 `cmd/dingwei-datad`（main 包，顶层）或 `internal/m8`（m8→kbpoc→datad，无环）。
2. **主体唯一来源**（B3 缝§一/§二，已复核）：稳定 principal ＝ `RequireConsolePrincipal` 注入的 `consolePrincipalContextKey`（console_auth.go:217）；`platformPrincipal(r)`（console_platform.go:122）只读上下文，绝不读参数/头部/浏览器自报。`NPPrincipalSource.AuthenticatedNPIdentity(ctx)` 由装配侧实现；`ServiceAccount=true` 一律拒。
3. **落点甲**（B2-PLACEMENT-SUPPLEMENT §2，已批）：采集＋换代＋受权 KBProvider 读者面宿主＝dw123 独立 `dingwei-datad-kb` 单元（现行 main cmd/dingwei-datad 二进制，KB-scoped，非 KB 面不启用不暴露）；镜像根 `/data/dingwei-kb-bare` 属 datad 服务用户 0700；**读者面＝datad loopback HTTP 受权 KBProvider；helper/Console 经同一受权读取面，不各自绕过滤镜读索引目录**。dw123 部署（建用户/目录/单元/凭据 provisioning）归 B6/prodops，本批不做。
4. **Console 主读面**（D-12）＋KB-006：Console 只读检索页＋只读 HTTP 面用**同一授权策略**，展示 ref/完整 commit/path/锚/active-suspect/索引时刻；复用 R5 登录/CSP/Markdown 同步规则与 specReadError 映射；无权统一 NOT_FOUND_OR_HIDDEN；一期无编辑/ingest/导出/推送。no-store、不进 SW/CacheStorage、不覆盖 PWA bootstrap、不退回旧 renderer。
5. **审计 fail-closed**（KB-008）：成功读取在可靠审计后才返回正文；datad 现 void audit（server.go:120-130）fail-open 不满足，KB 路径须接返回错误的审计 adapter（B5 正式化；B4 接线不得产生无审计成功读取）。

## 二、架构定形（落点甲的忠实实现）

```
浏览器 ──(登录会话 cookie)──> m8 Console KB 页/只读 HTTP 面
                                  │  RequireConsolePrincipal → consolePrincipalContextKey（唯一主体源）
                                  │  no-store/CSP/XSS/方法守卫/specReadError 映射/统一拒绝
                                  ▼  (Hub 服务凭据 ＋ 已认证 principal，loopback/既有反代)
                            datad KB-scoped 受权读者面（cmd/dingwei-datad 装配 kbpoc.Provider）
                                  │  NPPrincipalSource ← 受信传递的 principal（仅信 authenticated Hub 服务身份）
                                  │  OwnerGrantSource = FileOwnerGrants(0600)
                                  │  NewNPResolveAccess → 先过滤后检索/统一拒绝/cursor 绑定/fetch 复核
                                  ▼  fail-closed 审计 adapter（KB-008）
                            Builder/catalog ←  bare 镜像 /data/dingwei-kb-bare（datad 用户 0700，采集器换代）
```

- **datad 侧**（cmd/dingwei-datad main 装配，避环）：KB-scoped 开关（独立命名空间，避开 DW_OPENSPEC_*，拟 `DW_KB_*`）启用时装配 kbpoc.Provider（Builder over `KB_MIRROR_ROOT`、NPResolveAccess、fail-closed audit），注入 `datad.Config.KB`；受权读端点只听 loopback；非 KB 面（assignment/dispatch/config/skill 等）在 KB-scoped 模式不注册/不暴露。`DATAD_KB_DIR` 维持 legacy 恒 nil（B1）。
- **Console 侧**（m8）：KB 页＋只读 HTTP handler 经 `RequireConsolePrincipal` 取 principal，调 datad loopback 受权读面，渲染命中/锚；复用 R5 渲染/CSP/错误映射。m8 新增 datad KB 只读 client（m8→datad，无环）。
- **主体传递接缝（安全敏感，新面）**：Console 把 `consolePrincipalContextKey` 的 principal 经**仅 authenticated Hub 服务身份可信**的通道传给 datad；datad `NPPrincipalSource` 只从该受信传递取 principal，**拒绝非 Hub 服务调用方自带的 principal 断言、拒绝 ServiceAccount、fail-closed**。principal 的权威源仍是 consolePrincipalContextKey（满足 B3 缝），datad 不另造身份源、不从查询参数/正文取主体。

## 三、须组长确认/请示的点（PLAN §4：新面/新凭据先请示）

1. **读者面架构**：上「datad 宿主受权 Provider ＋ Console loopback 代理」是否即落点甲的预期实现？（B3 缝「NPPrincipalSource 以 consolePrincipalContextKey 实现」理解为**主体权威源在 Console 边**，datad 侧实现读受信传递值；若组长预期 Console 进程内直接装配 Provider 读镜像，则与落点甲「不各自绕过滤镜读索引目录／镜像 datad 用户 0700」冲突，请裁定取舍。）
2. **Hub→datad 服务凭据**：Console 代理需一个 datad 服务身份（DATAD_TOKENS_FILE 条目，仅信其 principal 断言）。生产 provisioning 归 B6/prodops（本批不开通）；B4 开发/测试用隔离测试 token。是否需新增凭据类别或复用既有 coordinator token，请组长定。
3. **KB 开关命名空间**：拟 `DW_KB_READ_ENABLED`／`DW_KB_MIRROR_ROOT`／`DW_KB_OWNER_GRANTS_FILE`／`DW_KB_ENTERPRISE` 等（避开 DW_OPENSPEC_*）。确认命名。

## 四、本批边界

- 只交代码＋测试＋刀＋文档＋门；不接现网、不部署、不开通凭据；dw123 单元/用户/目录/反代路由归 B6/prodops。
- 合成身份切换器（kbpocdemo）不入生产；保留其 XSS/方法守卫/未知拒绝。
- 浏览器双引擎新 runner 登记、旧全量 runner 不改；只读/XSS/no-store 刀＋无编辑/ingest/导出/推送入口证明。
- 真实 owner 词表/Meta 准入/正式审计归 B5；B4 owner 映射仍 FileOwnerGrants 机制占位（C6 冻结词表接入归 B5）。
