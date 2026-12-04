# 任务（S-KB-PHASE1 实施）

> 批次与门见 docs/design/kb-phase1-impl/PLAN.md；每批交件后别席交叉复核、组长核收再进下一批。人日为宽区间，低值不是承诺；不含授权/资料取得与审批等待。🔴 本 change 先交计划核准，未核准前不开始 B1 及以后的产品实现。

- [x] T-01 B0 准备：基线 main 1d5941bc；并入 DEF-GUIDE 修复 27efefd5（merge 94652d322）；建 kb-phase1-impl 变更记录与实施计划；openspec strict 89/89 绿；guide_staging 抽跑实读：claude 25/25 绿、codex 24/25（红格为负载敏感残余 O-B0-1，机制已定位、对候选逐字节相同、非并入回归，登记候组长裁定处置；见 PLAN.md B0）。（**0.5～1 人日**）
- [x] T-02 B1 PoC 基座并入＋旧面关闭/改造＋O-1：正式 merge b5e31412 再验干净；盘点并关闭/改造 internal/datad/kb.go 与 server.go:81-82 旧 query/ingest、server.go:120-130 void audit 的 fail-open 路径；关闭负测必红；run-k4-bundle.py canonical 段补离线 PG 参数＋README＋撤修刀。（**必做 1 2～4＋并入 0.5～1＋O-1 0.5～1 人日**）依赖：D-1 核准。
- [ ] T-03 B2 真实四 ref＋可信只读镜像：组长批真实仓库 ID 与四 ref 钉值（D-2）；本机 bare 克隆、对象完整性、路径白名单（含 rulings docs/rulings/**、板件仅 runbooks/**）、raw 任意深度排除、整代原子换代、失败不覆盖旧代；C1/C2/C5 只读前置核经组长转 prodops；真实体量实测再定限额。（**必做 2 3～5 人日**）依赖：D-2/D-3、镜像磁盘预算。
- [ ] T-04 B3 真实授权映射：首任务读码确认 NP 稳定主体缝；企业边界键＋principal＋visibility 先过滤后检索；统一 NOT_FOUND_OR_HIDDEN；cursor/fetch 主体/策略/代际绑定；撤权与版本变化负测；C4/C6 前置核。（**必做 3 4～7 人日**）依赖：T-03、C4/C6、SP3 词表。
- [ ] T-05 B4 Console 正式页：internal/m8 只读检索页＋只读 HTTP 面；复用 R5 授权与 specReadError 映射；独立 KB 开关命名空间；no-store、不进 SW/CacheStorage；保留 XSS/方法守卫/未知拒绝；合成身份切换器不入生产；双引擎回归新 runner 登记、旧全量 runner 不改。（**必做 4 3～6 人日**）依赖：T-03/T-04。
- [ ] T-06 B5 可信 Meta 准入＋内容 gate：Meta 从可信源生成，缺项默认拒；D-11 三件与 raw 排除不为召回率放宽；deploy 锚不得代替有效证据；§22.5 内容级 fail-closed；拒收反馈白名单三禁负测。（**配套 6 2～4 人日**）依赖：T-03/T-04。
- [ ] T-07 B5 正式审计：返回错误的审计 adapter 替换 void audit；成功读取在可靠审计后才返回正文；规定字段与授权后计数；不记无权正文/标题/路径/摘要/秘密匹配值；审计失败拒读负测；保留期按 D-4。（**配套 7 2～4 人日**）依赖：T-03/T-04、D-4。
- [ ] T-08 B6 部署配置＋运行手册：冻结服务组件、目录属主/权限、索引/审计位置、预算/保留期、开关、健康检查与回退；prodops 协同；预发启用另获组长核准、生产另获业主授权（D-5），本任务不含任何未授权部署。（**必做 5 3～5 人日**）依赖：T-02～T-07、D-5。
- [ ] T-09 B6 容量/质量＋独立验收：真实四 ref 规模时延/RSS/限额与重建；真实已知答案、角色/撤权/跨 ref 矩阵；冻结 §13 十一保护刀＋三拒收反馈刀；别席独立复核七条 Requirement 全场景（KB-005 另单）、分面证据、D-10 坐标、逐名 SKIP；整门 run-build-tests＋8 包 PG strict＋双引擎＋openspec strict。（**配套 8 3～6 人日**）依赖：T-02～T-08。

## 人日合计

K4 清单必做 15～27＋配套 7～14＝22～41；另 O-1 0.5～1、PoC 并入 0.5～1、B0 计划/记录 0.5～1 ≈ **23.5～44 人日**。清单明言条目可重叠，不能直接相加作上线承诺。KB-005（4～9）与 D-10 不在内。

## 交接记录

- 2026-12-03；执行者：qwen38mvb4.zzc；commit：本提交（交件以远端回读为准）。完成：B0 基线核验、DEF-GUIDE 修复并入（merge 94652d322）、PoC 试合干净（merge-tree 树 97dcf981）、实施计划 PLAN.md、本变更记录五件。阻塞：无；下一步：交计划候组长核准（D-1～D-8 与 §4 请示），核准前不开始 B1 产品实现。
- 2026-12-03；执行者：qwen38mvb4.zzc；commit：同上。完成：B0 门实跑——openspec strict 89/89；guide_staging 双 profile 抽跑（claude 25/25 绿；codex 全套件 24/25、单格 5 次 3 绿 2 红，loadavg≈10）；O-B0-1 机制定位（transport-unknown 恢复替换无夹具钩子的驱动；FakeProc 缺 kill 为次生症状，scratch 验证补 kill 不充分）；test/helper 对 27efefd5/c73fcac7 git diff 空确认预存。阻塞：无（O-B0-1 处置候组长裁定，不阻塞计划交件）；下一步：同上。
- 2026-12-03；执行者：qwen38mvb4.zzc；commit：本提交（交件以远端回读为准）。完成：B1——PoC 基座 b5e31412 正式 merge（889cb350d，树 21c2fcdd 与 merge-tree 预验逐字相同）；旧面关闭（7efbf6d67：FSGrepProvider 移除、ingest MUST 501、query 未配受权 provider 501、legacyKBEnv 恒 nil）；O-1 pgtest_wrapper 离线共享 PG 缓存；K2 测试对齐（fb7973ab3）。门：PG strict 128/0/0 rc0；openspec strict 94/94；canonical codex 1485 rc0、claude 1473＋12 具名红 1 格（guide 边界格＝DEF-GUIDE-002 残余，修复未并按组长令候复核 PASS）；python/shell 补跑 27＋2 全绿；C1/C2/C3＋KBK2-007 刀红、基线绿；O-1 探针绿/撤修红。报告 docs/reviews/kb-phase1-b1-20261203/REPORT.md。阻塞：无；下一步：候 coder56 交叉复核与组长核收；002 复核 PASS 后并入修复并复跑整门；B2 候 D-2 钉值清单报批。
- 2026-12-04；执行者：qwen38mvb4.zzc；commit：本提交（交件以远端回读为准）。完成：B2 机制——D-2/D-3 批准登记＋四 ref 体量实测（172fe2362）；D-3 甲 rulings docs/runbooks 扩展（1c4603ea5，policy kb-poc-path-v3）；mirror.go 可信制备/受信源刷新/D-6 只读探测＋collector.go 整代 Sync（有界重试、失败/缺 ref 保旧代 suspect）＋Builder.MarkSuspect＋6 测试＋3 刀（fd93c4520）。门：kbpoc 整包 PG strict rc0、build/vet rc0、刀红在业务断言还原绿。🔴 发现：真实四 ref 语料 RebuildRef 全 KBK_ADMISSION 整代失败——2409 候选 1613（67%）触 KBK_CONTENT（PoC 通用 contentSafe 未接真实词表）＋22 MANIFEST schema/parse；RebuildLocal 全有或全无语义。属 B2→B5 边界（ctx：B5 内容 gate 接真实词表；不擅自引入新语义）。报告 docs/reviews/kb-phase1-b2-20261204/REPORT.md §3～4。阻塞：真实规模成功成代候 B5 内容 gate＋组长对拒收语义裁定（REPORT §4 三问）；裁定前机制冻结 fd93c4520，不改 RebuildLocal/contentSafe。下一步：候组长裁定；C1/C2/C5 候 prodops（12-05T12:00Z）。
- 2026-12-04；执行者：qwen38mvb4.zzc；commit：本提交。完成：B2 落点设计增补 docs/design/kb-phase1-impl/B2-PLACEMENT-SUPPLEMENT.md（docs-only）——据 prodops 前置核 6b80509b（dw123 无 datad/DATAD_KB_DIR N/A/无检索进程、/data ~919GB）答四问：落点推荐甲 dw123 独立 dingwei-datad-kb 单元（现行 main、KB-scoped、本地配置、不连 t18 106.52.174.122），乙挂 Hub 需先确认宿主能力、丙 fileservice 被 §10 排除；datad/DATAD_KB_DIR 依赖逐条改写；sandbox guard /tmp→TrustedRoot 根泛化提案（候批）；配额 2GiB/预警 1.5GiB（与 ㊿-补256 100GB 下限相容）；rulings 首代 a4ffbe04、建成后 D-6 整代换当时 tip。阻塞：候组长核批落点/guard 泛化/配额；批前机制冻结 fd93c4520 不改产品。下一步：组长批后派 prodops 按新落点复核。
- [ ] T-10 B2 两项裁定实施（组长三问裁定 dw-dlv_7d301aa6＋落点核批 dw-dlv_a0a57e05）：KB-009 准入拒收按文档跳过＋闭标签计数＋防毒化护栏（常量阈值、首代占比、保旧代告警）＋Stats 拒收计数；KB-010 TrustedRoot 白名单泛化（默认 /tmp 不变）。Requirement 先行（本变更 specs 已补 KB-009／KB-010）；撤修刀：去跳过红、去护栏红、系统失败误当跳过红、根外放行红、0700 去掉红。真实语料内容准入归 B5（T-06）；dw123 部署不在本批。（**0.5～1 人日**）依赖：T-03 机制件 fd93c452。
- [ ] T-11 B2-R2 周期告警修复（F-KB-B2-01，复核 afadf2e5）：Sync 吞掉 RebuildRef／Refresh 失败与缺 ref suspect 事件，Run 告警缝收不到。修法取聚合口径：失败归约为闭标签哨兵后并入 Sync 返回值，Run 现有 OnError 缝每周期恰告警一次（理由：复用单一告警缝、避免持 c.mu 时回调重入、逐 ref 继续与退避不变）。Requirement 先行（KB-009 补「周期采集路径告警」「告警闭标签化」两场景）；契约测试：周期 90% 拒收告警恰一次＋旧代保留＋新代未发布；撤修刀：恢复吞错红、缺 ref 不告警红、原始错误直传红。（**0.5 人日**）依赖：T-10。
