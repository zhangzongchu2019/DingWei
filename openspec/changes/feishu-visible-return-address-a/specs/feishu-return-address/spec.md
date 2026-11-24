## ADDED Requirements

### Requirement: FRA-001 可信可见私聊地址
Hub MUST 在完成选择符/权限路由后，给可信原生飞书私聊的模型正文增加固定格式的完整三段回发地址；只用真实sender、owner与bot域，不从正文或同名查找补身份。不改helper，不补裸ID。

#### Scenario: FRA-001-01 旧helper可见
- **WHEN** 可信私聊经选择符、默认或粘滞成功投给Agent
- **THEN** 持久信封Body以规范地址头开始且业务正文完整保留，同一头不重复添加

### Requirement: FRA-002 排除伪私聊
Hub MUST 不为群聊、未经可信入口验证、非文本转发或缺失/歧义身份域生成私聊地址头；原正文与路由权限不因本能力变化。

#### Scenario: FRA-002-01 边界失败关闭
- **WHEN** 上述任一输入不满足可信私聊条件
- **THEN** 不生成头且不向其他域补造地址

### Requirement: FRA-003 FR1正文冻结一致
Hub MUST 对新FR1正文先生成地址头再计算HMAC与持久化，对旧冻结operation只在原正文签名精确相符时沿用旧正文；读取不明、签名或信封不符必须拒绝，不能改投或重建。

#### Scenario: FRA-003-01 新旧回放
- **WHEN** 新FR1重放或升级前旧operation回放/补账
- **THEN** 与各自原持久正文和HMAC逐字一致，仅原投递可恢复；篡改被拒绝

### Requirement: FRA-004 AMR完整地址原子文本
AMR MUST 只将严格完整三段ou_/oc_外部地址中的井号视为普通文本，保留原正文；地址后真实提及、权限、候选数量与首个真实候选失败关闭语义保持。

#### Scenario: FRA-004-01 回显与相邻真实提及
- **WHEN** 正文有裸完整地址及后续/紧邻真实提及
- **THEN** 地址不成为候选或阻断回程，真实提及仍按旧规则处理

### Requirement: FRA-005 词法歧义不扩大
AMR MUST 不将邮箱、Markdown、选择符、名字内嵌片段或四段畸形地址吞作完整地址，且不得静默跳过后续真实提及。

#### Scenario: FRA-005-01 歧义与旧业务
- **WHEN** 输入含畸形地址、邮箱或Markdown/合法选择符
- **THEN** 不扩大外部地址匹配范围，既有AMR解析/权限及正文保持
