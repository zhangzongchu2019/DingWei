# Tasks

- [x] T-01 完成可信读取模型与接口盘点、入站①证据分类文案及回归；交首检查点。
- [ ] T-02 落实 UI-001～003 全量一致快照、分页和逐席授权读取。
- [ ] T-03 落实 UI-004～006 持久归档、重投幂等关联和并发安全。
- [ ] T-04 复核 UI-007 CLI 零写既有实现；实现 UI-008 存量分批盘点保护。
- [ ] T-05 增加入站② admitted 长尾只读对账入口，历史与当前运行分栏。
- [ ] T-06 为每条需求新增行为测试与至少 10 把业务断言撤修刀。
- [ ] T-07 执行全部作者门，记录 SKIP 条件、原始日志与摘要，交 qwen 复核。

## 交接记录

- 2026-11-24，togpt60lunazzc：完成基线与冻结需求读取；已开始 T-01，修改未知文案并更新现有浏览器断言。检查点待补读模型代码、测试依赖和首轮验证后提交。下一步：完成 read-model/API 边界盘点及正式需求映射。
- 2026-11-24，togpt60lunazzc：T-01 已完成 store 只读 reconciliation read model（按 owner key＋session scope、排除归档、不读 envelope，暴露 admitted/last progress/缺证据）及 seat-scope/body-free 用例；入站①三类证据文案与 browser assertions 更新。首检查点已于 `a87b6728ff4dd5cf1bf5cd595e5bc62a4b5a3544` 交付。续工新增 admitted 只读 API、全量只读快照与游标分页；定向 Go、浏览器回归与 OpenSpec strict 已初步通过。冻结设计要求迁移编号由组长分配，已询问，未获分配前不写持久写 API。下一步完成只读读取验收、等待分配后实现归档/重投事务并跑完整门。
- 2026-11-24，togpt60lunazzc：锁定 helper 环境 `PATH=/tmp/r64a-helper-venv/bin:$PATH scripts/run-build-tests.sh` rc0，两个 profile 各 1344/1344，Python 27、shell 2；原始日志 SHA256 `bee9bb66753baa67184b5b72d4edee104ae92e6a5d74f87efcfb33f5e50fa961`。全仓 browser runner 62/62 rc0；机器回执标记 HEAD `04bca4af9480c0038e50436cbff7e3755a996533`，运行中 renderer HTML 有尚未提交的首屏自动只读加载差异，故此轮作中间读数，最终源锚上须重跑。browser receipt SHA256 `b33a6d078808f74e98d644c726cabd840a2107b3033fc1e1b7cf67350000fa3b`，日志 SHA256 `080e0ac6d34a4f1f76fb0770bbce89deae436db65b6fc14bbec56200179d7f52`。当前读接口、文案与 393px 用例已过；持久写接口待组长分配迁移号。下一步补读侧缺口、等迁移编号并实现归档／幂等重投，然后在最终 tip 重跑全门。
