# 提案

## Why

知识库一期设计仍以旧主线为基础，后来 Console、PWA、helper 生命周期和发布结项均已变化。直接照搬旧接口无法满足元数据持久化、先授权后检索和审计失败关闭。本开工单依据组长授权，将冻结设计对齐到指定新主线，拆出可判定的小里程碑，并在不接现网和不改既有包的前提下提供隔离沙箱的接口及路径边界骨架，给后续完整 K1 实施和独立复核提供准确起点。

## What Changes

- 新增开工对齐文档与 K1～K4 人日/验收/变异/依赖清单。
- 新增 internal/kbpoc 路径候选准入、四ref与排除常量、固定源reader、强Meta/锚/内容与完整代际，不改现有 datad、Console、helper 或版本。
- 新增路径正式负测和七把 Go overlay 撤修刀；续做完整 K1 reader/内容gate/代际；独立复核仍待组长另派，K2～K4不在本次骨架实现范围。

## Capabilities

### New Capabilities

- `knowledge-base-poc`：独立本机沙箱的可测准入与后续K1契约。

### Modified Capabilities

无。

## 需求来源

组长派单 S-KB-POC-KICKOFF-20261126；业主范围见 [㊿-补147 A2](https://git.code.tencent.com/wego-ai/dingwei/blob/785b38ba2eeefbfe804af967324017e52bb86ba8/docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md)。冻结设计 `2e8f6561bd3c2950f9b60b98a488de970a4fc421`、预研 `c37a01d9a9a8ac1203925b26d9b404873d64b284`；本单源 `bce1e1ee2eba1dfd9a003d5886ebab37a78f1956`，详 docs/design/KB-POC-KICKOFF-20261126.md。

## Impact

只新增代码/测试/工具/文档，不修改既有文件、包或 go.mod，不启用服务，不安装外部依赖。完整K1只在临时目录/本机Git克隆运行，生产与helper接入另授权。r67集成令到立即暂停本单。

## 待确认假设

- 当前四个逻辑ref均在同一Git仓，索引仍需固定可信RepositoryID，不能用ref名代替仓库身份。
- 沙箱预算与K1 3～5人日为待实测估算，尚无正文体量/召回或生产KB状态事实。

## 待 PM 决策

D-K1-01已裁定：main/preprod增加docs/runbooks Markdown；tasks仍只根runbooks，rulings不扩。其余原 PM-KB-01～05 沿用冻结设计，不提前启用生产配置。
