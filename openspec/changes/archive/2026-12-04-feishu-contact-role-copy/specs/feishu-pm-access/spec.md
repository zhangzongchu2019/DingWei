## ADDED Requirements

### Requirement: FCR-001 联系人中性称呼
Console联系人页面、确认码说明及生成状态 MUST 使用中性的“联系人”称呼，不要求PM职位。既有身份域、所有者、一次性、六十分钟、撤销及双向授权校验 MUST 保持不变；其他规格决策通道的PM角色不受本要求影响。

#### Scenario: FCR-001-S1 页面与确认码提示
- **WHEN** owner在Console属性页或独立页生成确认码
- **THEN** 说明及状态显示指定联系人而非指定PM，API请求载荷、TTL及原有生成撤销行为不变

#### Scenario: FCR-001-S2 飞书绑定
- **WHEN** 联系人在可信飞书私聊绑定或提交无效码
- **THEN** 成功与失败提示不限制PM职位，原授权校验不变，不给联系人平台或Console权限
