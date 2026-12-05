# B3 首任务：NP 稳定主体缝读码确认（T-04）

承办：qwen38mvb4.zzc；UTC：2026-12-05T01:0xZ；基：KB 分支 f88db7a6（B2 冻结，main c3423c47 已并入）。
本件为只读读码结论＋B3 映射层设计依据；坐标以本分支（＝main c3423c47 产品树）为准。

## 一、NP 会话 → 稳定主体的既有缝（逐字坐标）

1. **旧平台（hosted）Console 会话**：`internal/m8/console_auth.go:179` `RequireConsolePrincipal`：
   - 开关关闭 ⇒ 404（不放行、不泄露控制台存在）。
   - `authenticateConsole(w, r)` 逐请求认证会话（cookie → 会话存储），失败即拒。
   - 成功后 `ctx = context.WithValue(r.Context(), consolePrincipalContextKey{}, session.PrincipalID)`（console_auth.go:217），并注入完整会话 `consoleSessionContextKey{}`。
   - `consolePrincipalContextKey` 定义于 console_auth.go:121。
2. **新平台（N3）**：同一中间件分支 `h.Onboarding != nil` ⇒ `newPlatformPrincipal(w, r)` 认人 ＋ `newPlatformConsoleContext` 投影会话，注入同一 `consolePrincipalContextKey`（newplat_console.go:27-28 消费同键）。
3. **读取面**：`internal/m8/console_platform.go:122` `platformPrincipal(r)` 只读上下文值，绝不读请求参数/头部。Console 各 handler（openspec read、agent groups、helper updates 等）一律经它取 actor。
4. **R5 授权围栏**：`internal/specread/permission.go:8` `AuthorizeRead(ctx, actor, Coordinate)`：
   - 逐次现解析 `Bindings.SpecReadBinding(ctx, actor, provider, instance)`，不缓存授权；
   - `b.Principal != actor` 即拒（绑定必须属于本人）；
   - 仓库白名单 `s.Repositories[provider:instance:repository]` 先核；
   - `p.Authorize(ctx, repo, *b)` 由 provider 现核远端权限；注释明言「不经服务账号放权」。
5. **错误映射**：`internal/m8/console_openspec_read.go:44` `specReadError` 只放行闭集错误串；`HandleOpenSpecRead` no-store＋nosniff，actor＝platformPrincipal(r)。

**结论**：NP 稳定主体缝存在且直接可用——`RequireConsolePrincipal` 注入的 `consolePrincipalContextKey` 值即稳定 principal；KB 映射层不得新造身份来源，不得从查询参数/正文/浏览器自报取主体。B4 Console 接线时以该上下文值为唯一主体输入。

## 二、B3 映射层设计（internal/kbpoc/access_np.go）

- `NPPrincipalSource.AuthenticatedNPIdentity(ctx)`：装配侧实现的已认证身份缝（B4 以 consolePrincipalContextKey 实现；kbpoc 不 import m8，避免环）。返回 `NPIdentity{Principal, ServiceAccount}`；`ServiceAccount=true` 一律拒（服务账号不得代用户）。
- `OwnerGrantSource.GrantsFor(ctx, principal)`：可信 owner 词表映射，逐次现读、只返回该 principal 自己的授权＋revision。`FileOwnerGrants` 为 0600 文件实现：每次调用现读（不缓存）、≤1MiB、模式严格等于 0600（非 0600 一律拒，B3-R2 按 F-KB-B3-01 收紧）、严格 JSON（拒未知字段/尾随内容）、未知 principal 默认零授权、无效项 fail-closed。**文件形状为占位机制：C6 已裁不重锚（旧 Spec 冻结只读，10-31 决议），正式词表按冻结版本取、与人判准入归 B5；本批不宣称生产词表已接。**
- `NewNPResolveAccess(enterprise, ids, owners)`：企业边界键只来自可信装配配置（与 Builder.enterprise 相等由 Provider.access 再核）；每次解析＝身份现认证 → 授权现读 → 身份复核（中途撤权即拒）→ 逐项校验 grants；`Access.PolicyVersion = NPAccessPolicyVersion("kb-np-access-v1")`（独立于路径策略 kb-poc-path-v3）；任何失败统一 ErrHidden。
- Provider 既有机制不改：先过滤后检索（view）、统一 NOT_FOUND_OR_HIDDEN、cursor/source HMAC 绑定 accessFingerprint（含 principal/enterprise/policy/revision/grants）＋generation＋scope、fetch 现解析、record 前后双复核、拒绝审计闭标签。

## 三、与派单判据的对应

- 先过滤后检索：TestNPMatrixRolesAndFilterFirst（readSpy＋engine 双守卫，未授权源不得进入枚举/读体）。
- 统一拒绝/侧信道：TestNPUniformDenyNoSideChannel（零授权与无匹配同串；拒绝审计无候选计数/来源）。
- cursor/fetch 主体绑定：TestNPCrossPrincipalCursorRejected、TestNPCrossRefCursorRejected、TestNPRevisionChangeInvalidatesCursor。
- 撤权/版本变化：TestNPRevocationInvalidatesCursorAndFetch、TestFileOwnerGrantsFreshnessAndRevocation、TestNPIdentityRevokedMidResolution。
- 服务账号/自报身份：TestNPServiceAccountRejected、TestNPInvalidPrincipalRejected、TestNPGrantsForReceivesAuthenticatedPrincipalOnly。
- 默认零授权/fail-closed：TestNPUnknownPrincipalZeroGrants、TestFileOwnerGrantsLooseModeRejected、TestFileOwnerGrantsFailClosed。
- 八刀（overlay，不改受测树）：K-B3-SERVICE／RECHECK／FILEMODE／ZEROFAIL（新层四刀）＋K-B3-SELECTOR／UNIFORM／BINDING／FRESH（先过滤、统一拒绝、主体绑定、逐次现解析/fetch 复核，经 NP 解析器复跑）。

## 四、边界与未决

- C4／C6 前置核已回（交件后追记，见 REPORT.md 第 9 节）：C4＝R5 数字仓库 ID 1441460280 指向 GitHub 私有仓 zhangzongchu2019/dingwei-dev（node_id R_kgDOVerwOA），三次一致核（prodops 只读核 ops/prodops-kb-c4-readonly-20261205 tip e50b2c68，本席 ls-remote 复核一致）；既有授权面只在预发 Hub 开启，现网主 Hub 未配 R5，不得写成现网已启用。C6＝组长裁不重锚：旧 Spec 冻结只读（研发管理委员会 10-31 决议），一期按冻结只读原样纳入，SP3 词表按冻结版本取。本批映射机制不变；真实词表接入与人判准入仍归 B5。
- 受权 provider 的服务装配（cmd/dingwei-datad 注释「随 B2/B3 交付」）：按已批落点增补（B2-PLACEMENT-SUPPLEMENT.md，dw123 独立 dingwei-datad-kb 单元），服务接线与部署配置归 B4/B6（Console 面＋GO），本批不接现网、不部署。
- SandboxPolicy 仍只供合成测试身份；生产解析一律走 NewNPResolveAccess。
