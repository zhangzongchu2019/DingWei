# S-LITE-HELPER-IMPL 切片提案

## Why

外部席位当前依赖客户端轮询和人工恢复，冻结设计已确定复用helper、唯一席位令牌、Hub侧本人View与本地CLI并用。本变更先把实施拆为可独立审查的文件范围、正常及撤修判据、双profile与浏览器影响和预算，避免把旧设计已复用能力重复计费或把mock当作真实外部闭环，也为主分支快进、迁移号协调及R8插队提供可恢复的检查点。

需求来源：[组长派单及冻结输入](../../../docs/implementation/ext-helper-lite/INPUTS.json)，实施计划[SLICING-PLAN](../../../docs/implementation/ext-helper-lite/SLICING-PLAN.md)。本次只交docs-only计划，不提交产品或迁移实现。

## What Changes

- 固化9条来自既定设计的实施边界；详细产品增量按L01–L08各自创建不超过10条的OpenSpec小变更。
- 分八片列拟新增/复用文件、门、业务撤修刀、双profile和双引擎影响，预算总计31.5–53.5人日。
- 指定0126只是候选号；迁移写前报号。记录后续merge main、资源停报及插队恢复规则。

## Impact

本次仅docs与OpenSpec文档。未来涉及tools/sessionhelper、internal/extconsole/m8/mcpgw、一次经报号加性PG迁移及外部View；各片对应范围与门以计划为准。不开第二套worker、不改变Hub多令牌模型。

## 待确认假设

- P2f实际外部接口尚须在L04开写/验收前核其源码与wire，尤其本地pending原scope复核；不足时停报，不假定已有接口。
- Mac原生机、真实OAuth测试身份、运维发布根与公开目录资源需组长安排；未安排不记真实E2E通过。
- 已有签名验证后端的跨平台可用性在L01核；缺依赖先报，不自行安装系统包或手写密码算法。

## 待 PM 决策

无新增架构决策。TOFU A、无本地View降级页、D1/D2/D4/D7/D8/D9均已定；上述为执行资源和接口核查，不重开已闭合设计。真实凭据/服务/系统包的请求按既有停报纪律另提。
