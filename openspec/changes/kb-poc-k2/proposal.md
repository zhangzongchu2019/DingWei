## Why

K1已完成可信本机源准入与完整代际构建并由独立席核收，但既有KBProvider仍没有文档级主体授权、同代引用关联和可靠的检索审计。K2需要在隔离沙箱新增受权适配器，证明先选候选再读体计分、分页及fetch逐次核权和审计失败关闭，避免把服务账号或旧FSGrep的全目录读取当作用户权限，也避免在生产入口尚未改造时误报全链路上线。

来源：组长恢复派工确认及原S-KB-POC K1核收＋K2开工令；原开工件docs/design/KB-POC-KICKOFF-20261126.md第2节与K2行，冻结设计2e8f6561bd3c2950f9b60b98a488de970a4fc421。

## What Changes

仅新增internal/kbpoc受权provider、合成绑定策略、可靠datad审计adapter、正式测试及隔离PG工具和本变更文档。沿用冻结datad.KBProvider，不改现网或既有包。

## Impact

无新依赖、无迁移、无服务注册、无UI/helper/Console变化。旧FSGrep及HTTP面保持历史事实，不挂载全索引；对新provider的未绑定HTTP调用失败关闭。

## 待确认假设

真实NP/SP3主体映射、生产KB配置和审计保留权限未核；仅用明确合成主体，不能外推生产授权。

## 待 PM 决策

生产入口接线、K3页面、正式审计保留、helper交付仍另单，不在K2扩大范围。
