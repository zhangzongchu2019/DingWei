# KB 一期 B2 两项裁定实施（拒收跳过＋防毒化护栏；TrustedRoot 白名单）

承办：qwen38mvb4.zzc。分支 qwen38mvb4/kb-phase1-20261203（自 B2 增补 34329605 追加；本批先并入 main c3423c47，merge 7564eeb82，零冲突）。依据：组长三问裁定 dw-dlv_7d301aa6（问2 批准附条件 a～d、问3 Stats 同 Requirement）＋落点核批 dw-dlv_a0a57e05（三、TrustedRoot 批准条件）。Requirement 先行：openspec/changes/kb-phase1-impl/specs/knowledge-base/spec.md 已补 KB-009／KB-010（含全部裁定场景），tasks.md 补 T-10。

## 1. KB-009 准入拒收按文档跳过＋闭标签计数＋防毒化护栏

产品改动（internal/kbpoc）：
- generation.go：Stats 新增 `Rejected`（总数）与 `Rejections`（闭标签分布，仅 KBK_META／KBK_CONTENT，未知标签 fail-closed 拒）；`countRejection` 闭集校验；常量 `guardMaxRejectPercent=80`、`guardMinPassPercent=50`；`ErrGuard`（KBK_GUARD）；`poisonGuard`：拒收占比 >80%（含首代）或较上一成功代通过数下降 >50%（整数比较 newPass*100 < prevPass*50）⇒ 返回 ErrGuard:reject_ratio／ErrGuard:pass_drop，不发布。上一代读取失败＝完整性失败 ErrSource 中止。护栏在整代 marshal／发布之前、零文档拒之前。
- metadata.go：`classifyMeta` 把结构性／完整性失败（nil gate、snapshot 不符、tree 条目不符、路径准入不符）与准入拒收分开：前者 error 整代中止，后者闭标签 KBK_META 按文档跳过；`metadata` 行为不变（重构出 admittedMeta 共享 body）。
- RebuildLocal 文档循环：Meta 仍先于正文读取（classifyMeta）；KBK_META 跳过计数；ReadBlob 错误、尺寸不符、ctx 取消、限额仍整代中止（系统失败不得被当作跳过）；正文后 g.Check 给 KBK_CONTENT 闭标签跳过计数；document 阶段剩余失败（manifest JSON 完整性、分块限额）整代中止。整代原子发布（stage＋rename＋指针一次切换）逐字未动。
- 跳过文档不回显路径或命中值：Stats 只含计数与闭标签；ErrGuard 只含闭原因词；Collector.OnError 既有告警缝输出 KBK_GUARD:原因（无路径）。
- 保旧代：护栏触发时新代不写盘、指针不动；旧代按既有失败语义保留（suspect 标记，LoadCurrent 仍可读取原 commit 文档），Sync 经 OnError 告警。

契约测试更新（单列供复核）：pipeline_test.go TestGenerationDoesNotBypassContent 原断言「含拒收内容即整代不发布」编码旧契约；KB-009 裁定改为按文档跳过，故更新为「混合语料正常成代、被拒文档绝不入索引、KBK_CONTENT 计数=1」。TestGenerationRejectsMissingMetadataBeforeBody 不变仍绿（全拒=占比护栏中止，且正文零读取）。

新增测试（kb009_kb010_test.go，9 例）：
- TestKB009RejectionSkipClosedLabels：好/坏内容/缺 Meta 三文档 ⇒ 只发布好文档，Rejected=2、KBK_META=1、KBK_CONTENT=1，标签闭集。
- TestKB009StructuralFailureAbortsWholeGen：gate tree 条目 Mode 被篡改（结构性不符）⇒ ErrAdmission 整代中止、不发布。
- TestKB009SystemReadFailureAborts：取消 ctx ⇒ 系统失败中止、不计护栏、不发布。
- TestKB009GuardRejectRatioFirstGen：1 好 9 坏（90%>80%）首代 ⇒ ErrGuard:reject_ratio、不发布。
- TestKB009GuardPassDropKeepsOldGen：首代 4 文档→新 tip 仅 1 文档（降 75%>50%）⇒ ErrGuard:pass_drop，旧代 4 文档原 commit 保留。
- TestKB009FirstGenLowRatioPublishes：1 好 1 坏（50%≤80%）首代正常发布（护栏不过度触发）。
- TestKB010TrustedRootWhitelist／TestKB010WhitelistValidation／TestKB010Non0700Rejected（见 §2）。

## 2. KB-010 TrustedRoot 白名单泛化

- local_git.go：`SetTrustedRoots`（可信接线配置，非查询参数；校验绝对/clean/非根/去重/非 symlink/实存目录，1～16 条）；默认 ["/tmp"] 行为不变；`withinTrustedRoot` 严格内部判定；privateWithin 的 /tmp 硬编码改为白名单判定，其余 guard（symlink 逐分量拒、0700、sandbox 内路径）逐字保留。
- mirror.go：validSandbox 同改白名单判定，0700 与 symlink 检查保留。
- alternates/grafts/commondir/worktrees 拒、refs/replace 拒、config 白名单形状、指纹封条、只读 git 环境剥离：全部未动（既有测试仍绿）。
- 测试：白名单外根拒（privateWithin/validSandbox/NewBuilder 三面）、白名单加入后放行、默认 /tmp 不变；白名单非法值（空/相对/根/重复/不存在/symlink 根）拒；非 0700 拒。
- dw123 落点（/data/dingwei-kb-bare）部署时经 SetTrustedRoots 配置白名单；本批不含部署（核批六）。

## 3. 撤修刀（五把，红在具名业务断言，字节级快照恢复）

evidence/run-knives-b2r.py，读数 evidence/knives.log（ALL_KNIVES_OK，五刀各红在具名断言、字节级恢复后复绿）：
- K-B2R-SKIP（去跳过回整代中止）⇒ TestKB009RejectionSkipClosedLabels 红 KB009_REJECTION_ABORTED_WHOLE_GEN。
- K-B2R-GUARD（去护栏）⇒ TestKB009GuardRejectRatioFirstGen 红 KB009_RATIO_GUARD_NOT_TRIPPED。
- K-B2R-SYSFAIL（结构性系统失败误当跳过）⇒ TestKB009StructuralFailureAbortsWholeGen 红 KB009_STRUCTURAL_FAILURE_NOT_ABORT。
- K-B2R-ROOT（根外放行）⇒ TestKB010TrustedRootWhitelist 红 KB010_OUT_OF_WHITELIST_ACCEPTED。
- K-B2R-0700（去 0700 检查）⇒ TestKB010Non0700Rejected 红 KB010_NON_0700_ACCEPTED。

## 4. 门（读数 evidence/）

- go build ./... rc0（build.log）；go vet ./internal/kbpoc ./internal/datad ./cmd/dingwei-datad rc0（vet-scoped.log）。全树 go vet 红为 main 既有 O-VET-FEISHU-STICKY（feishu_sticky 测试 unkeyed fields，本分支对这两文件零差，组长已登记 main 同报、不在 KB 修；vet-full.log）。
- internal/kbpoc＋internal/datad 整包 PG strict：KB_RC=0（kbpoc ok 26.485s、datad ok 14.186s；kb-gates.log）。
- openspec validate --all --strict：rc0，95 passed／0 failed（openspec.log）。
- 并入 main c3423c47 后 Go 有变相关整包（m8/store）随图片 B6 批重跑（见该批报告）；本批 kbpoc/datad 为直接受影响包。

## 5. 边界

- 真实语料内容准入（真实批准词表、人判、MANIFEST 适配）归 B5/T-06（问1）；本批机制用合成语料验证。
- 阈值常量调整须再报（裁定 a）；首代只用占比护栏（已实现）。
- 不部署、不开凭据、不连旧地址；dw123 单元/用户/目录随集成版本另发 GO。
