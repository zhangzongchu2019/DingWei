# 发现：tenant-isolation-gate 乙组四项负测前置闸 rc1（切片级阻断，需组长裁定）

## 现象

scripts/tenant-isolation-gate.sh rc1。repo-boundary-gate rc0、dependency-ratchet rc0。该闸是 run-build-tests.sh 的第三道质量闸（set -e，前两闸过后即停），故 run-build-tests 整门当前被它阻断。

## 触发源（本切片引入，非基线既有）

闸按领域扫描 DDL 租户列，逐领域要求四个具名负测标记同时存在于 internal/**/*_test.go：
YIZU_PEP_BEFORE_RESOLVE(<domain>) / YIZU_DENY_NOT_EMPTY_SET(<domain>) / YIZU_EXISTENCE_INDISTINGUISHABLE(<domain>) / YIZU_MINIMAL_DENY_AUDIT(<domain>)。

本切片新增两处租户列触发两个领域：
- fileservice：internal/fileservice/repository.go:59 feishu_private_media.tenant（私有存储批 c7fa5add9 引入）。
- identity：internal/identity/feishu_inbound_media.sql:1 np_feishu_media_binding.tenant（绑定表批 658c69b5f 引入）。

基线 main 1d5941bc 无这两表/列，故基线该两领域不被触发；extseat、store 两领域四项已就位（internal/extseat/tenant_deny_test.go、internal/store/tenant_deny_test.go）。本切片前两批引入租户列时未同步乙组四项负测，闸现拦下。

## 设计张力（为何不能照搬 extseat/store 范式直接补标记）

extseat/store 范式测的是【不可信外部主体】的租户 PEP：外国租户请求在【任何资源查询之前】被拒（spy.resources==0 / resolves==0），拒绝写最小化审计，存在性不可区分。本切片媒体路径的隔离机制不同：

- fileservice 读路径（feishu_media.go read）：服务认证（Bearer＝IssuerToken，调用方是可信 Hub），tenant 由 Hub 按绑定派生并经查询参数传入；隔离靠【租户过滤查询】`SELECT ... WHERE id=? AND tenant=?`，外国租户得空集→统一 hide(w)。资源查询【确实执行】（spy.resources≠0），且 read 路径不写拒绝审计。故 PEP_BEFORE_RESOLVE（查询前拒、spy=0）与 MINIMAL_DENY_AUDIT（拒绝审计）两项按现有设计无法真实成立。
- identity 绑定存储（feishu_inbound_media.go）：按 (bot_channel_id,message_id,image_key) 或 id 查询，tenant 是清单绑定的【描述性数据】而非过滤谓词；存储层无请求方租户 PEP。真正的租户/身份隔离在 Hub orchestrator 的证明门 feishuImageProof（internal/m8，m8 领域），先于任何绑定操作。故 identity 领域的四项负测若照搬存储层 PEP 范式无处落点。

闸自身写明：只判标记【存在性】，语义正确性归乙域人审（§22.2a）。因此不能仅植标记充数（不诚实，且人审会判语义不符），也不宜在未授权下重构已交存储层的租户 enforcement。

## 建议（请组长裁定，二选一或另示）

A. 认可媒体路径为【服务认证＋租户过滤查询＋Hub 证明门】隔离模型，由乙域门方按该模型人审四项语义；承办据此补【真实】负测：fileservice 验租户过滤下存在性不可区分＋统一 hide＋无泄漏（PEP 项按服务认证模型解释或经乙域同意调整判据），identity 验 Hub 证明门先于绑定操作（标记落 m8 测试，域归属按闸口径仍记 identity）。需乙域门方先确认判据适配，避免「断言作用域大于实际覆盖」。
B. 若坚持 extseat/store 的【查询前拒＋拒绝审计】范式，则需对媒体路径做存储层增强：fileservice read 增加查询前租户授权 PEP＋最小拒绝审计（需独立于查询参数的请求方租户来源，可能耦合 identity 绑定）；identity 绑定存储增加请求方租户校验 PEP。此为已交存储批的设计变更，超出接线批最小范围，需另开授权单。

承办倾向 A（媒体路径调用方为可信 Hub，威胁模型与不可信外部主体不同），但判据适配须乙域门方/组长确认，不自行改闸或植假标记。

## 对本批交件的影响

接线批（B1 orchestrator）自身按已核准切片计划 B1 门（m8/store/fileservice/identity＋cmd/workpulse PG strict、刀 K1/K7/K8、openspec strict）验证；这些门绿。tenant-isolation-gate 属 run-build-tests 整门（B4 口径），现被本切片前两批引入的租户列阻断，列为切片级待裁项，不阻断接线批本身的功能正确性，但阻断切片整体 run-build-tests 通过。
