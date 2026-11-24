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
- 2026-11-24，togpt60lunazzc：T-01 已完成 store 只读 reconciliation read model（按 owner key＋session scope、排除归档、不读 envelope，暴露 admitted/last progress/缺证据）及 seat-scope/body-free 用例；入站①三类证据文案与 browser assertions 更新。Go 单测通过；Playwright 当前缺依赖，目标 browser 回归启动返回环境 rc3。下一步完成 admitted 只读 API、全量列表快照与授权面。
