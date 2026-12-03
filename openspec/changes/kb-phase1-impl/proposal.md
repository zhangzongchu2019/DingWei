# 提案：知识库一期实施（S-KB-PHASE1）

## Why

业主裁定 ㊿-补248 第②条批准知识库一期实施，范围以 K4 正式一期清单（必做五项＋配套三项）为权威，检索范围按业主决定包含 rulings 与 runbooks。K1～K4 PoC 已隔离验证采集、授权、演示与整包门并全部经独立复核 PASS，但旧 FSGrep 面仍在、四 ref 仍是合成对象、授权仍是合成身份、Console 未接线、审计仍 fail-open。本变更把冻结设计（2e8f6561）与 PoC 基座（b5e31412）落为正式实现：关闭或改造旧面、接真实四 ref 可信只读镜像、接真实授权映射、上 Console 正式只读页、落可信 Meta 准入与 fail-closed 审计，并完成部署配置与独立验收。

## What Changes

- 并入 DEF-GUIDE-STAGING-001 修复 27efefd5（已做，merge 94652d322），解决 PoC 期登记的 O-2 guide_staging 预存红。
- 并入 PoC 基座 b5e31412（internal/kbpoc 引擎缝、internal/kbpocdemo 隔离演示、tools/kb-poc 门/刀/回归、kb-poc-k1..k4 变更记录与证据）；试合 merge-tree 已验干净。演示面不入生产。
- 必做项 1：盘点并关闭或改造 internal/datad/kb.go FSGrep 旧面与 server.go 旧 query/ingest 端点、void audit；关闭负测必红。
- 必做项 2：真实仓库 ID 与四 ref 固定 commit（组长批），独立可信只读镜像、整代原子换代、路径白名单与体量实测。
- 必做项 3：NP 真实会话到稳定主体/企业/权限域映射，先过滤后检索，统一 NOT_FOUND_OR_HIDDEN，cursor/fetch 主体绑定。
- 必做项 4：Console 正式只读检索页＋只读 HTTP 面，独立 KB 开关命名空间，no-store，双引擎回归。
- 必做项 5＋配套项 8：部署配置与运行手册（prodops 协同）、容量/质量实测、别席独立验收。
- 配套项 6＋7：可信 Meta 准入＋内容级入站 fail-closed＋拒收反馈白名单；正式审计 adapter 替换 void audit，审计失败拒读。
- 修复 K4 O-1：tools/kb-poc/run-k4-bundle.py canonical 段补离线 PG 参数入口（--canonical-pg-cache 或 PGTEST_BIN 继承）＋README 说明。
- 本 change 规格增量为七条 ADDED Requirement（KB-001～004、KB-006～008），沿用冻结设计编号与场景；KB-006 场景一中「与 Agent 同一授权策略」的分面随 KB-005 另单交付，本 change 验收 Console 与只读 HTTP 分面（见 design.md 对齐说明）。
- KB-005（helper 两个只读工具 dw_kb_search/dw_kb_fetch）不在本 change：K4 清单未列，按 ㊿-补163 helper 少升级原则待 D-7 裁定后另建变更、另派实施、独立过门。外部 mcpgw 不加 KB 工具。

## Capabilities

### New Capabilities

- `knowledge-base`：企业内部研发知识的多 ref 采集、强类型 Meta、授权检索、锚定引用、Console 只读取用、入站安全与 fail-closed 审计（七条 Requirement；Agent 工具分面 KB-005 另单）。

### Modified Capabilities

无。console-spec-reading／specread 授权面只复用不改行为；helper、外部 mcpgw、PWA bootstrap、旧 renderer 不改。

## Impact

- 代码面：internal/datad（kb.go、server.go 端点与审计）、internal/kbpoc（PoC 缝接真实适配）、internal/m8（Console KB 页＋开关）、tools/kb-poc（O-1 入口）。新增真实镜像采集适配、NP 主体映射、部署配置/运行手册。
- 零新组件：不新起知识库进程、不引外部检索组件/向量库/连接器开放接口、不新增 Go 依赖；无新增外部服务、无新增凭据（ PLAN §4）。
- 数据面：datad 宿主本机 bare 克隆四 ref 的磁盘预算请 prodops 核定；索引/审计位置纳入既有清理。
- 发布面：预发启用需组长核准运行手册＋动作授权；生产启用另获业主明确授权；本 change 不自动触发任何部署。
- 人日：K4 清单 22～41＋O-1/并入/记录 1.5～3 ≈ 23.5～44；清单明言条目可重叠，低值不是承诺。

## 需求来源

- [业主裁定 ㊿-补248 第②条](https://git.code.tencent.com/wego-ai/dingwei/blob/986fbf9e/docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md)（rulings review/opus50tc2k/rulings，派单时 tip 13ae82ca）。
- 派单 S-KB-PHASE1（request_id dw-dlv_fb446cbd66ef1ca6eb301fc27e6a4d58，组长 opus50tc2k.zzc）：范围＝K4 清单；先交实施计划核准后按批实施；新增凭据/外部服务/现网步骤先请示。
- [K4 正式一期清单](https://git.code.tencent.com/wego-ai/dingwei/blob/b5e31412fc7e3ef251a5071d313d241fd0a50b95/docs/reviews/kb-poc-k4-20261202/FORMAL-PHASE1-CHECKLIST.md)；本席复核 PASS c2ff6982。
- 冻结设计 openspec/changes/kb-phase1/（commit 2e8f6561bd3c2950f9b60b98a488de970a4fc421，不改写冻结分支）。
- 实施计划 docs/design/kb-phase1-impl/PLAN.md（本分支，批次 B0～B6、决策 D-1～D-8、请示 §4）。
- 基线 main 1d5941bc（㊿-补249 快进）。

## 待确认假设

- NP 真实会话暴露稳定主体缝可直接映射（B3 首任务读码确认；不直接时经组长定授权来源，不拿服务账户代用户）。
- 四 ref 真实体量、Git 可执行件与资源上限未实测（B2 先实测再定限额；超限 fail-closed 给坐标不静默截断）。
- C1/C2/C5（datad 运行状态、DATAD_KB_DIR、既有检索进程）与 C4（R5 数字仓库 ID）、C6（SP3 词表是否重锚 SpecDoc v3.77）未关闭前不把生产前提写成事实；只读前置核经组长转 prodops/SP3 owner。
- D-10 文件服务非源码收口为独立外部依赖，其交付坐标与启用状态由依赖方提供；本 change 不代做、不计人日。
- PoC 并入与前进 main 无冲突（试合已验干净；B1 正式合并再验，冲突即报组长）。

## 待 PM 决策

- D-1 PoC 基座并入方式：甲 全量 merge b5e31412（保留 K1～K4 复核出处与证据）；乙 只提取代码目录子集。建议甲（试合干净、出处可追溯）。
- D-2 真实仓库 ID 与四 ref 固定 commit：需组长批准钉值清单（B2 交付物）；检索范围含 rulings 与 runbooks 已由业主裁定。
- D-3 docs/runbooks 别名（D-K1-01）：甲 一期不采别名路径；乙 经规格修订把别名纳入白名单。建议甲（冻结设计 §4 白名单不含别名，避免范围蔓延）。
- D-4 PM-KB-04 审计保留期与阅读角色：建议复用既有审计保留策略，拒绝理由仅组长与获授权审计角色可读，不新建审计库。
- D-5 PM-KB-05 预发/生产启用顺序：建议独立复核 PASS→组长核准运行手册→预发只读启用四 ref→生产另获业主明确授权；本 change 不含生产授权。
- D-6 PM-KB-01 探测周期与告警阈值：甲 datad 内定时 ls-remote 探测（初始 60 秒＋三次有界重试，组长按资源实测定）；乙 既有授权 webhook 加速。建议甲为基线、乙可选。
- D-7 PM-KB-02 helper 两工具交付：甲 读取契约审定后另派受控 helper 版本（冻结设计 KB-005/T-05，4～9 人日，独立过门）；乙 一期仅 Console＋只读 HTTP 面，工具延后。建议乙（K4 清单未列工具；㊿-补163 少升级原则）；外部 mcpgw 不加 KB 工具。
- D-8 K3 O-2 浏览器磁盘/OS 取证：列为容量/质量验收可选深度项，一期不做、不宣称补齐（O-3 四个自然改写漏召回同口径）。
