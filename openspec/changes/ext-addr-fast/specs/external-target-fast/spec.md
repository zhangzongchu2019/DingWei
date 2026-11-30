# External target fast Specification

## Purpose
本变更把helper外部寻址从仅查既有完整名别名改为在已收到授权目录内补全四种精确形态，目的是快速支持lgx验证并保持稳定身份和现有权限边界。涉及helper解析与责任队列接线，不影响Hub、现网部署、内部解析和原别名表语义。

## ADDED Requirements

### Requirement: EAF-001 仅收到的授权目录
helper MUST 只使用已收到授权目录的外部条目，不查询全库或在线名单；目录外同名不得命中。

#### Scenario: EAF-001-S01 验证
- **WHEN** 目录外存在同名对象而targets中没有它
- **THEN** 返回target_not_found且不接管正文

### Requirement: EAF-002 四形态唯一
helper SHALL 精确匹配full、short、从full取得的AG、已存display；同ID/full合并，唯一才回显实际full，多个报target_ambiguous和有权候选，缺display报not_found。不得模糊或前缀匹配。

#### Scenario: EAF-002-S01 验证
- **WHEN** 四形态唯一或两个外部同名
- **THEN** 唯一固定对应ID/full；同名报歧义不选人

### Requirement: EAF-003 原路径兼容
helper MUST 保持完整全名和内部目标原解析路径，包括显式full未命中的原错误语义；新增解析不得覆盖其成功结果，显式飞书地址不受影响。

#### Scenario: EAF-003-S01 验证
- **WHEN** 原full离线缓存或内部short/full可发送
- **THEN** 走原路径接管并保持实际收件人

### Requirement: EAF-004 不写别名表并固定ID
新函数 MUST 不写outbound_target，不改aliases前两项；新别名唯一结果在原责任事务固定ID/full，原输入摘要保留，重连同请求不得重新解歧换目标。

#### Scenario: EAF-004-S01 验证
- **WHEN** 新别名成功后目录换人或断线
- **THEN** 原表字节不变，已有请求返回同source/target，不重发或改投

### Requirement: EAF-005 可验证候选
交件 MUST 固定SOURCE跑完整构建和两个helper配置；每条判据有业务撤修，原失败及SKIP如实保存。Hub无改动，版本与包内容只作建议，不部署、不推main、不自验收。

#### Scenario: EAF-005-S01 验证
- **WHEN** 组长收到候选与证据
- **THEN** 可独立复跑，显示名缺失边界明确，发布另行安排

