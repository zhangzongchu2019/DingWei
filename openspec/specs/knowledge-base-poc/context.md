# 知识库 PoC 基线上下文

源码 `bce1e1ee2eba1dfd9a003d5886ebab37a78f1956` 的 `internal/datad/kb.go` 提供 KBProvider/无类型 Meta/子串检索；未接本 PoC。冻结一期设计在 `2e8f6561bd3c2950f9b60b98a488de970a4fc421:openspec/changes/kb-phase1/`，未因本次设计对齐而改写。主线没有本次新增的 kbpoc 包。

现有 datad query 未按文档先授权、Meta不落盘、audit失败只记录；不能用来冒充新KB已启用。生产 datad 是否启用未知，本任务不探测现网。

本 change 只交开工对齐与新包纯路径骨架，后续K1 reader/内容gate/代际尚未实现，K2～K4另交。源码与证据只经Git；无需helper改动、外部组件、对象存储或部署。r67集成优先。
