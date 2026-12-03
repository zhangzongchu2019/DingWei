# 六类核心与增补刀矩阵

本轮共34把：7路径＋15K1＋9K2＋3K3。Go基线为同一SOURCE完整相关包绿；policy/K1恢复为完整包绿，K2逐刀三相，K3逐刀浏览器恢复。所有变异日志均实际命中业务断言，不是编译/依赖失败。锚计数不符拒绝；额外的故意缺锚探针raw rc1只证明验证器拒空转，不计刀数。

|核心类|组/刀|结果|
|---|---|---|
|ref|policy/ref|baseline0 → 业务红1 → restore0|
|raw|policy/raw|baseline0 → 业务红1 → restore0|
|Meta|K1/metadata-required|baseline0 → 业务红1 → restore0|
|deploy|K1/deploy-anchor|baseline0 → 业务红1 → restore0|
|先过滤|K2/KBK2-002-selector|baseline0 → 业务红1 → restore0|
|统一拒绝|K2/KBK2-006-uniform|baseline0 → 业务红1 → restore0|

|组|刀|目标测试/断言|三相rc|原始日志（相对evidence）|
|---|---|---|---|---|
|policy|ref|TestApprovedRefMatrix: unapproved ref admitted|0/1/0|bundle/policy-cuts.log|
|policy|raw|TestRawAtEveryDepth: raw admitted|0/1/0|bundle/policy-cuts.log|
|policy|evidence|TestEvidenceNamesOnly: evidence scope widened|0/1/0|bundle/policy-cuts.log|
|policy|tasks|TestTasksRunbooksOnly: tasks scope widened|0/1/0|bundle/policy-cuts.log|
|policy|mode|TestGitModes: unsafe Git mode admitted|0/1/0|bundle/policy-cuts.log|
|policy|sensitive|TestSensitivePathsBeforeEvidence: sensitive path admitted|0/1/0|bundle/policy-cuts.log|
|policy|canonical|TestCanonicalGitPath: noncanonical Git path admitted|0/1/0|bundle/policy-cuts.log|
|K1|chunk-allocation|TestChunkAndSerializationAllocationBounds: chunk allocation exceeded ceiling|0/1/0|bundle/k1-cuts/chunk-allocation.log|
|K1|serialization-bound|TestChunkAndSerializationAllocationBounds: serialized store bound ignored|0/1/0|bundle/k1-cuts/serialization-bound.log|
|K1|docs-runbooks-domain|TestCanonicalGitPath: docs/runbooks expanded to unapproved ref|0/1/0|bundle/k1-cuts/docs-runbooks-domain.log|
|K1|reader-before-body|TestReaderRejectsBeforeBody: excluded path caused a blob read|0/1/0|bundle/k1-cuts/reader-before-body.log|
|K1|reader-size-before-body|TestReaderObjectBindingAndBounds: pre-read size limit was bypassed|0/1/0|bundle/k1-cuts/reader-size-before-body.log|
|K1|reader-entry-binding|TestReaderObjectBindingAndBounds: forged entry accepted|0/1/0|bundle/k1-cuts/reader-entry-binding.log|
|K1|reader-seal|TestReaderRejectsMutatedClone: mutable clone accepted after seal|0/1/0|bundle/k1-cuts/reader-seal.log|
|K1|content|TestContentAndMetadataFailClosed: content gate admitted secret-shaped fixture|0/1/0|bundle/k1-cuts/content.log|
|K1|content-at-publication|TestGenerationDoesNotBypassContent: generation published rejected content|0/1/0|bundle/k1-cuts/content-at-publication.log|
|K1|metadata-required|TestContentAndMetadataFailClosed: invalid metadata admitted: owner|0/1/0|bundle/k1-cuts/metadata-required.log|
|K1|deploy-anchor|TestContentAndMetadataFailClosed: invalid metadata admitted: deploy|0/1/0|bundle/k1-cuts/deploy-anchor.log|
|K1|anchor-binding|TestContentAndMetadataFailClosed: invalid metadata admitted: anchor-ref|0/1/0|bundle/k1-cuts/anchor-binding.log|
|K1|total-budget|TestMissingGateAndBudgetsKeepOld: build limit ignored: bytes|0/1/0|bundle/k1-cuts/total-budget.log|
|K1|failure-fence|TestAtomicGenerationAndFailure: injected publication failure ignored|0/1/0|bundle/k1-cuts/failure-fence.log|
|K1|atomic-pointer|TestStatePointerNeverExposesTruncation: non-atomic pointer exposed truncation or partial generation|0/1/0|bundle/k1-cuts/atomic-pointer.log|
|K2|KBK2-003-snippet|TestK2SnippetKeepsLateUnicodeMatch: bounded snippet lost late Unicode query match|0/1/0|bundle/k2-cuts/KBK2-003-snippet-mutant.log|
|K2|KBK2-002-selector|TestK2AuthorizedBeforeBodyAndScoring: unauthorized source reached engine enumeration|0/1/0|bundle/k2-cuts/KBK2-002-selector-mutant.log|
|K2|KBK2-003-meta|TestK2CatalogRejectsMissingOrCrossGenerationMeta: nonuniform hidden/notfound error|0/1/0|bundle/k2-cuts/KBK2-003-meta-mutant.log|
|K2|KBK2-004-binding|TestK2CursorBindsQueryPrincipalScopePolicy: nonuniform hidden/notfound error|0/1/0|bundle/k2-cuts/KBK2-004-binding-mutant.log|
|K2|KBK2-004-generation|TestK2GenerationChangeRejectsOldCatalogAndReferences: nonuniform hidden/notfound error|0/1/0|bundle/k2-cuts/KBK2-004-generation-mutant.log|
|K2|KBK2-005-audit|TestK2AuditFailureClosedAndPolicyRace: nonuniform hidden/notfound error|0/1/0|bundle/k2-cuts/KBK2-005-audit-mutant.log|
|K2|KBK2-005-denied-audit|TestK2UniformDenialAndNoDefaultPrincipal: denied request missing audit|0/1/0|bundle/k2-cuts/KBK2-005-denied-audit-mutant.log|
|K2|KBK2-006-uniform|TestK2UniformDenialAndNoDefaultPrincipal: nonuniform hidden/notfound error|0/1/0|bundle/k2-cuts/KBK2-006-uniform-mutant.log|
|K2|KBK2-007-ingest|TestK2NoLegacyQueryOrIngestBypass: nonuniform hidden/notfound error|0/1/0|bundle/k2-cuts/KBK2-007-ingest-mutant.log|
|K3|K3-XSS|browser: K3_XSS_ESCAPE|0/1/0|bundle/k3-cuts/K3-XSS/mutant/raw.log|
|K3|K3-CACHE|browser: K3_NO_STORE|0/1/0|bundle/k3-cuts/K3-CACHE/mutant/raw.log|
|K3|K3-READONLY|browser: K3_READONLY|0/1/0|bundle/k3-cuts/K3-READONLY/mutant/raw.log|

K3三刀在Chromium执行，专项另外在Chromium/WebKit各跑7格，未把三刀说成两引擎各三刀。完整结构化读数及anchor信息见evidence/KNIFE-MATRIX.json。
