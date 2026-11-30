# send-target-resolution Specification

## Purpose
本变更把内部向外部发送时依赖完整全名的分散解析改为发送方可发送范围内的统一唯一补全，目的是按业主裁定补足短名、AG编号和可信显示名，并固定重连幂等目标。涉及identity、Hub与helper，不改变现有运行期授权、Hub缓存或部署状态。

## ADDED Requirements

### Requirement: SAR-001 权限范围
系统 SHALL 仅在认证发送方当前可发送的有效身份集合内解析目标；在线状态、同属主或LIVE-TARGETS名单 MUST NOT 代替真实组授权。

#### Scenario: SAR-001-S01 边界验证
- **WHEN** 发送方输入与越权对象同名
- **THEN** 仅返回有权候选，数据库故障显式失败且不回退全库搜索

### Requirement: SAR-002 四形态唯一性
系统 SHALL 接受精确full、短名、真实有效AG号和可信显示名，按稳定ID去重；多个命中 MUST 返回歧义及有权候选，外部 MUST NOT 前缀或模糊猜测。

#### Scenario: SAR-002-S01 边界验证
- **WHEN** 输入同时匹配两个有权对象或同对象多个alias
- **THEN** 前者报歧义，后者作为唯一对象；无效full不回落

### Requirement: SAR-003 解析协商
Hub/helper SHALL 仅在协商后交换只读解析请求，绑定真实source、当前连接和两层nonce；解析控制帧 MUST NOT 投入业务或携带正文。

#### Scenario: SAR-003-S01 边界验证
- **WHEN** 旧连接或伪Hub返回解析结果
- **THEN** 拒绝结果且不提交业务，旧Hub未协商不收新帧

#### Scenario: SAR-003-S02 未协商普通路由保持基线
- **WHEN** 当前认证连接未请求、显式关闭、撤回target_resolve_v1，或重连使用旧helper
- **THEN** 服务端普通addressSession/selector不得启用四形态新解析，走edb83a83原路径；裸短名/AG/显示名的路由错误、真实WS失败文案和入队数逐格与同一基线测试一致，精确全名旧路径保留

#### Scenario: SAR-003-S03 连接绑定与启用正例
- **WHEN** 当前认证连接已完成协商，或调用没有该连接上下文
- **THEN** 前者在既有授权内支持四形态，后者不得借同名席位的已协商连接开启解析；撤去协商判定必须红在旧路径业务断言

### Requirement: SAR-004 稳定接管
helper MUST 在持久接管前固定唯一stable ID；已接管请求重连/重试 MUST 保留原ID、目标和digest，不重新猜收件人。

#### Scenario: SAR-004-S01 边界验证
- **WHEN** 接管后同名被另一身份复用或重连
- **THEN** 旧请求仍绑定原对象或被拒，不能换投

### Requirement: SAR-005 提交再授权
Hub和extseat SHALL 在提交时复核现有身份、组、代际、容量与幂等；解析结果 MUST NOT 扩展权限或取代提交事务。

#### Scenario: SAR-005-S01 边界验证
- **WHEN** 解析后退组或撤销
- **THEN** 不向目标新增投递；离线有效外部仍可入持久队列

### Requirement: SAR-006 兼容与分批
Hub SHALL 保留旧完整全名发送，helper新解析按席位缺省关闭并经协商启用；旧.47 full MUST 可入队，无新增部署授权。

#### Scenario: SAR-006-S01 边界验证
- **WHEN** 新Hub接旧.47或新helper接旧Hub
- **THEN** 完整full原路可用，不向未协商对端发新解析帧

### Requirement: SAR-007 可见失败与限额
系统 SHALL 有界处理输入/候选/请求频率并区分不存在、歧义和暂不可用；错误 MUST 不含正文、凭据或越权候选。

#### Scenario: SAR-007-S01 边界验证
- **WHEN** 候选过多、重复alias或解析源不可用
- **THEN** 显式有界失败，不截断后假称唯一、不覆盖为最后一项

### Requirement: SAR-008 证据与定因
交件 SHALL 按补223将EXT-OUT-1收口为缺地址补全，并提交真测试与业务断言撤修；MUST NOT 宣称另修Hub缓存或自行验收上线。

#### Scenario: SAR-008-S01 边界验证
- **WHEN** 独立核查报告和源码
- **THEN** 能复算各门SOURCE/读数，五类撤修红在对应业务断言，部署未执行
