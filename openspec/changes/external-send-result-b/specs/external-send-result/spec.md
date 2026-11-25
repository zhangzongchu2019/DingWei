# external-send-result Specification

## Purpose
本变更把飞书主动外发从仅一次WS且结果未知改为Hub持久API结果与helper可查询确认，目的是降低结果不明而不重复执行。涉及Hub、SQLite及helper旁表，不影响既有Agent队列、FR1权限和其它渠道。

## ADDED Requirements

### Requirement: FRB-001 可选能力与旧版兼容
Hub/helper MUST 仅在当前WS验证external_send_receipt_v1及external_send_cap_nonce后启用B；无能力才保留旧one-shot unknown，已协商后权限或仓储失败不得降级。Agent能力原语义、.41本地限制、旧.44/.45行为均不改变。

#### Scenario: FRB-S001 主要边界
- **WHEN** 新helper对旧Hub且无B能力
- **THEN** 发送最多一次并保留unknown；新Hub与旧helper仍只旧路径，不把托管ID当API确认

#### Scenario: FRB-S001 scoped legacy fallback
- **WHEN** 新helper已请求B但等待能力超时，或同一连接还执行自动回程/镜像
- **THEN** 普通一次性回退只加false传输标记；已宣告B的Hub按legacy实际地址解析拒绝降级，关B的Hub与旧Hub保持原一次性unknown；不把自动回程/镜像/producer/控制帧纳入B结果协议

### Requirement: FRB-002 认证身份与业务绑定
Hub MUST 以认证稳定sender＋owner域＋source_message_id为K，独立job_id连接出站；request_digest沿用旧fence作关联标签，Hub另算服务端semantic_digest并与K/scope及payload用版本化HMAC绑定，不信任标签作正文校验。查询不采信自报身份，同名新Agent、换owner、撤权、异摘要均不得获得别人的结果或改写原意图。

#### Scenario: FRB-S002 主要边界
- **WHEN** 不同认证sender使用相同source ID或同K改正文
- **THEN** 不同sender独立job且无互泄；同K冲突零新路由/发送，返回idempotency_conflict

### Requirement: FRB-003 持久准入与原子队列
Hub MUST 在Route前持久preparing且仅首个准入者路由一次；FR1 Prepare失败/提交不明不得新入队。queued与message须同SQLite事务提交，不把异步内存接受当durable。preparing重启不补路由；重复同K只读原态，AMR不重新扇出。

#### Scenario: FRB-S003 主要边界
- **WHEN** PG Prepare提交不明、或SQLite队列事务失败
- **THEN** 零新飞书API，保留可判定unknown或拒绝，不能由query或重复提交补路由

### Requirement: FRB-004 物理发送栅栏
Hub MUST 持久CAS queued→sending并绑定attempt后才调用一次Gateway；sending/unknown/terminal不可被Fail、lease、RecoverProcessing或重启重复发送。FR1既有权限/HMAC/PG guard全部保留，Gateway不确定错误一律unknown，只可查询/补结果。

#### Scenario: FRB-S004 主要边界
- **WHEN** API接受但回包丢失后重启、租约恢复、同ID重查
- **THEN** 该K物理API累计仍一次，结果保持unknown而不是自动重发

### Requirement: FRB-005 API事实与回执顺序
Hub MUST 在API返回非空原生msg_id后立即持久B结果，随后才Ack/回执；queued不等于external_sent。FR1结果完成失败不抹去B已落API事实，B失败只用同次msg_id有界写重试或精确PG补证，不重调API。API接受不得称真人已读。

#### Scenario: FRB-S005 主要边界
- **WHEN** 结果已落但Ack/WS失败，或B/FR1其中一库回填失败
- **THEN** 查询可恢复已有精确证据；无证据保持unknown，零第二次API，FR1映射未知单列

### Requirement: FRB-006 helper回执与代际
helper MUST 先注册pending再WS写，按WS/generation/nonce/source/digest/认证域验控制帧，先落旁表再交caller。所有控制帧不得进inbox；外部路径不进Agent重投step。保留取消、flock撤权和writer generation守卫。

#### Scenario: FRB-S006 主要边界
- **WHEN** 成功回执早到、迟到旧WS或错误nonce/digest
- **THEN** 早到有效帧可存结果；旧代/伪帧不改本地事实，不入模型，资源有界清理

### Requirement: FRB-007 只读查询与结果形状
external_send_status_query_v1 MUST 不触发业务路由、发送或入队，重认证后按同K和request_digest取结果；仅允许按确切既有PG事实幂等补B结果，普通查询不修改业务状态。external_sent/feishu_api/accepted仅非空持久msg_id才rc0；rejected/none/definitive_failure为rc1；unknown/unknown/unknown为rc2且不许可自动重发。MCP与CLI相同。

#### Scenario: FRB-S007 主要边界
- **WHEN** IPC丢回执/断线后按原request_id执行--status
- **THEN** 只查原source，持久事实恢复；缺失/过期/权限失败不伪造成功或新建发送

### Requirement: FRB-008 迁移与容量
Hub加性SQLite与helper旁表 MUST 保留旧五列表和全部未知fence；容量满拒新K，不删除未知或tombstone换容量。同ID查询/结果提交仍可用。详细结果到期不开放K重用，旧fence缺稳定身份不得按同名批量绑定。

#### Scenario: FRB-S008 主要边界
- **WHEN** 旧helper回退使用固定五值INSERT，或满额后查询原意图
- **THEN** 旧helper可写五列表且原ID不重发，旁表保留；满额不丢旧意图

### Requirement: FRB-009 运维和安全回退
实现 MUST 记录固定原因枚举、不输出密钥/token/正文/完整外部身份；只有native且稳定凭据可声明B。Hub降级前隔离所有Bjob并验证旧worker不能取出，保留新表及fence；双库快照回滚的反重放损失须明示并冻结出口对账。

#### Scenario: FRB-S009 主要边界
- **WHEN** 带B未决队列降级旧Hub或shared-key/代理连接
- **THEN** 降级演练先冻结隔离，无B重放；不支持域无B能力且不伪装API确认

### Requirement: FRB-010 窗口与unknown测量
实现报告 MUST 给出API返回至结果commit的单调时钟时长分位、故障点独立N/U与物理API次数、正常样本U/N和置信界；不把强制窗口故障与无故障样本混算。任一unknown不自动重发，SLO>1‰或无法证明时须报告而非假绿。

#### Scenario: FRB-S010 主要边界
- **WHEN** 故意在API成功后commit前终止进程
- **THEN** 无其它持久证据则unknown、API一次；该条件比例如实报告，可100%，不宣称正常SLO已被此实验保证
