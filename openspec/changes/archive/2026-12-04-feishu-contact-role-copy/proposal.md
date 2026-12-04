## Why

联系人绑定原本不限制PM、测试经理或运维角色，但Console与确认码提示仍使用指定PM的旧称，会让授权人误以为只允许一种职位。按业主㊿-补247，本变更只统一用户可见称呼为联系人，避免误导，同时保留所有既有身份、租户、所有者和双向授权校验，不把文案中立化变成授权放宽。

来源：rulings分支review/opus50tc2k/rulings提交9e5ca49b条㊿-补247；S-FEISHU-CONTACT-ROLE A，基r70.1 b8f440c39ef91dd6362839ec9bcbf96afa8fca80。

## What Changes

- 共享联系人HTML、确认码notice与生成状态提示称呼改为联系人。
- 既有PG与浏览器回归断言覆盖页面、API notice及共享面板状态，保留原CRUD/TTL/安全断言。
- 排查飞书绑定成功失败文案，已中性者不改；规格决策等真正的PM角色词不改。

## Capabilities

### Modified Capabilities
- `feishu-pm-access`：增加中性称呼与授权不变的表现契约。

## Impact

只改Hub页面文案与常驻回归；不改helper、VERSION、迁移、授权、TTL或发布配置。B身份字段与名单查询仅另出设计，不实施，不部署。

## 待确认假设

无新增实施假设。

## 待 PM 决策

A已批，无待决项；B另稿待业主确认，不由本变更实施。
