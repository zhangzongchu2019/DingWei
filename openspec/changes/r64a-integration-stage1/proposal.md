## Why
r64a 第一段需要在新 main 上保留已批准的手机端精简与回程身份、归档零写修复，形成可以独立复核的组合源。两个冻结件原先分别验证，仍需实跑完整构建、数据库与全量浏览器门以发现交叉影响；helper 返工件尚未合入，不能提前宣称正式发版或抬版本。

需求来源：组长2026-11-23 S-R64A-INT，rulings ㊿-补153 8964a626。固定输入80ce1356261ae038eaffb3d90e96bb816a5e26c6、74311126a776759078d2200668d6aa2580f9c5f8；基2c16b482f210a4a454032aff9353a113cf5510fc。

## What Changes
只以no-ff merge并入两个冻结件并记录组合验证，无新增产品需求。既有能力规格见mobile2、r64a-reply-identity-archive-readonly与release-quality-gates。

## Capabilities
本集成无新增规格增量；不重复改写两个被集成变更的需求。

## Impact
Console/View和回程/归档组合验证；不合helper件，不改VERSION，不出发布构建件、不部署、不推main。

## 待确认假设
无新增产品假设；WebKit首轮滚动读数须留证和对照，不以重跑覆盖失败。

## 待 PM 决策
无新增范围决策；组合件仍待独立复核。
