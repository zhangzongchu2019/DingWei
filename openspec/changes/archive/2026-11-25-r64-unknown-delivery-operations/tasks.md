# Tasks

- [x] T-01 完成可信读取模型与接口盘点、入站①证据分类文案及回归；交首检查点。
- [x] T-02 落实 UI-001～003 全量一致快照、分页和逐席授权读取。
- [x] T-03 落实 UI-004～006 持久归档、重投幂等关联和并发安全。
- [x] T-04 复核 UI-007 CLI 零写既有实现；实现 UI-008 存量分批盘点保护。
- [x] T-05 增加入站② admitted 长尾只读对账入口，历史与当前运行分栏。
- [x] T-06 为每条需求新增行为测试与至少 10 把业务断言撤修刀。
- [x] T-07 执行全部作者门，记录 SKIP 条件、原始日志与摘要，交 qwen 复核。

## 交接记录

- 2026-11-24，togpt60lunazzc：完成基线与冻结需求读取；已开始 T-01，修改未知文案并更新现有浏览器断言。检查点待补读模型代码、测试依赖和首轮验证后提交。下一步：完成 read-model/API 边界盘点及正式需求映射。
- 2026-11-24，togpt60lunazzc：T-01 已完成 store 只读 reconciliation read model（按 owner key＋session scope、排除归档、不读 envelope，暴露 admitted/last progress/缺证据）及 seat-scope/body-free 用例；入站①三类证据文案与 browser assertions 更新。首检查点已于 `a87b6728ff4dd5cf1bf5cd595e5bc62a4b5a3544` 交付。续工新增 admitted 只读 API、全量只读快照与游标分页；定向 Go、浏览器回归与 OpenSpec strict 已初步通过。冻结设计要求迁移编号由组长分配，已询问，未获分配前不写持久写 API。下一步完成只读读取验收、等待分配后实现归档/重投事务并跑完整门。
- 2026-11-24，togpt60lunazzc：锁定 helper 环境 `PATH=/tmp/r64a-helper-venv/bin:$PATH scripts/run-build-tests.sh` rc0，两个 profile 各 1344/1344，Python 27、shell 2；原始日志 SHA256 `bee9bb66753baa67184b5b72d4edee104ae92e6a5d74f87efcfb33f5e50fa961`。全仓 browser runner 62/62 rc0；机器回执标记 HEAD `04bca4af9480c0038e50436cbff7e3755a996533`，运行中 renderer HTML 有尚未提交的首屏自动只读加载差异，故此轮作中间读数，最终源锚上须重跑。browser receipt SHA256 `b33a6d078808f74e98d644c726cabd840a2107b3033fc1e1b7cf67350000fa3b`，日志 SHA256 `080e0ac6d34a4f1f76fb0770bbce89deae436db65b6fc14bbec56200179d7f52`。当前读接口、文案与 393px 用例已过；持久写接口待组长分配迁移号。下一步补读侧缺口、等迁移编号并实现归档／幂等重投，然后在最终 tip 重跑全门。
- 2026-11-24，togpt60lunazzc：组长 request fd85c051 分配应用 SQLite 0084；基线缺少飞书 A 的 0083，连续性门若拒绝跳号则保留 0084 并记录门原文；PG 0120 仅在必要时使用。本地已开始持久写侧：新增操作预演/确认事务、归档与关联重投记录、目标稳定身份、路由与浏览器操作；定向 Go 用例通过。写侧仍未提交，完整作者门未跑，当前读数不代表交件验收。下一步审查并发/授权/幂等边界，补齐行为格与撤修刀，再跑全部作者门。
- 2026-11-24，togpt60lunazzc：写侧与需求格完成；SQLite 使用 0084（不新增 PG 迁移），11 把撤修刀均在业务断言层失败且恢复后目标格通过。Go strict：m8 1011 顶层 PASS／45 SKIP，store/... 826 PASS／5 SKIP，cmd/workpulse 296 PASS／9 SKIP；helper 两 profile、Python 与 shell 子门通过；全量浏览器 runner 62 套件 aggregate rc0，未知投递浏览器 20/20；OpenSpec strict 通过。WebKit 因本机未安装 `pw_run.sh` 记具名 SKIP，见 `docs/reviews/r64-unknown-delivery-operations/SKIPS.md`。证据与原始日志摘要见同目录，待 qwen 独立复核。
- 2026-11-24，togpt60lunazzc：qwen 复核 b46f9a47 提出 F1 newplat 投影会话缺失、F2 派生件链式重投两项阻断；另按 O-1 对齐快照 cutoff，O-3 加真实竞争提交格，O-4 使用实际 collector 计数并校正浏览器套件数，O-5 统一空 target 重投资格。当前改动尚未交付；下一步补两种模式 HTTP 格与撤修刀，跑目标门，再跑完整作者门并追加交件报告/原始证据。
- 2026-11-24，togpt60lunazzc：REWORK-1 完成。newplat N3 身份投影、派生件拒绝、快照 cutoff、同批竞争与空 target 一致性均已加实现和回归。F1/F2 及四把点名刀的业务红记录在 rework1/evidence；Go strict 为 m8 1695/45 SKIP、store/... 830/5 SKIP、cmd/workpulse 296/9 SKIP，均 rc0；helper canonical 与 OpenSpec strict rc0；修正 Go module cache 路径后的 Chromium 全量 62/62 rc0，unknown-delivery collector 31 checks。完整读数与 SHA256SUMS 见 `docs/reviews/r64-unknown-delivery-operations/rework1/`，待复核。

## r64b清账交接（2026-11-25）

- 执行者coder56solzzc.zzc；发布源434e151837100ff262ccfa994677940f6bafb2da，清账基62a75ebc；当前承载commit由交件回执给出。
- 完成：逐条核7项，补勾无；其余原已勾保持原实现/设计/自测层次，不据上线扩大为真实QA。
- 可取证据：docs/reviews/unknown-impl-rereview1-20261124/REVIEW.md @ 776ab3a78d88f5bb20e0c9d95404619792f4555d。
- 未完成/边界：作者七任务均完成，独立qwen PASS，集成门及正式发布证据齐；业主Console未知预览已在㊿-补169明示可选、不阻断结项。
- 下一步：全部任务已勾，执行openspec archive -y；不把归档当业务自验收。
