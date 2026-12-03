# r71 冻结集合集成

## Why

业主与组长已经分别批准并独立复核了联系人中性文案、启动引导夹具两次修复与投递积压可见性。本变更把这些冻结输入按指定次序组合成可复核的同源发布候选，防止只凭各件单独门通过便断言集成也通过；同时固定版本、工具链与全量浏览器输入，保留所有真实失败和跳过，交独立复核后才由组长安排发布。

来源：组长S-R71-INTEGRATION，source_message_id b3abe9efc6794c92bf4898f33dfc379d，现行发版授权第108条；本件不授权部署或推main。

## What Changes

- 从main1d5941bc依次no-ff并0eaf8460、dbe172e2、70a8baf4；只纳入冻结集合。
- 独立版本0.2.3.56提交；补浏览器环境输入登记P2A_CONSOLE_SOURCE_ROOT。
- 同SOURCE build.sh、PG strict、OpenSpec与完整双引擎runner、四件及helper包摘要。

## Capabilities

### New Capabilities

无新产品能力，只对已复核集合增加发布组合验证记录。

### Modified Capabilities

- release-quality-gates：r71集合/工具链/不可变同源交件。

## Impact

另依组长61c65c690d3b493799b844706f97da06，追加S-R71-PWA-ANCHOR-FIX修复P2a与PWA的模板相邻串交互，只改PWA注入锚及常驻测试。只改变批准合入件、该明确授权修复、版本位、runner登记与文档。无新迁移，不并联系人B、P2bc、KB或文件树。

## 待确认假设

无额外产品假设。所有门当前NOT_RUN，不能以试合干净替代验证。

## 待 PM 决策

无新增项；集成冲突或任何非既有具名红须停报，不自行放宽。

## 集成新增授权

61c65c690d3b493799b844706f97da06：P2a插入积压区破坏PWA旧相邻串锚，原全量门发现真实回归。r71追加独立锚点修复，不动P2a冻结分支；新SOURCE重跑整门，集成复核作为第四点。
