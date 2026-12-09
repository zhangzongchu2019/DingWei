# delivery-backlog Specification

## Purpose
本变更把接收端投递积压从发送方不可见改为经 helper 快照、Hub 权威队列合并后在 send.py 与 Console 统一呈现，目的是显示等待、新鲜度与长期积压且不改变投递结果。涉及只读聚合、身份绑定和兼容展示，不实施撤回、自动重发或后续状态机改造。

## Requirements

### Requirement: DBL-001 本席快照与加性附挂
helper MUST 只报告本席未确认注入的持久待处理数、忙态/长回合与最老等待龄，附挂既有ACK/心跳；观测异常不得阻断ACK、改变受理或触发重放。旧Hub SHALL 保持原行为。

#### Scenario: 未注入与已注入区分
- **WHEN** 本席和另一席共用库且含待处理、未知、已注入和终态行
- **THEN** 只计本席未注入行，异常样本为未知；原ACK和投递行为不改变

### Requirement: DBL-002 受权合并与新鲜度
Hub MUST 以真实连接/Agent绑定归属快照、拒绝旧连接和乱序重放，用自身权威队列合并七字段receiver_backlog；旧helper、缺失、过期或读取失败不得伪造新鲜零，不得泄露正文、私有代际或投递ID。

#### Scenario: 重连与失效
- **WHEN** 快照乱序、连接替换、过期或身份撤权后读取
- **THEN** 旧快照不能刷新新连接或向无权发送方泄露，独立视图的未知值为空且stale为true，既有回执/查单在快照未就绪时省略附加对象且不等待

### Requirement: DBL-003 统一呈现与兼容
send.py 与 Console SHALL 呈现同一合并对象，超30分钟提示、超4小时告警并可配置。观测与状态查询 MUST 保持 accepted／unknown／definitive_failure 的原 rc 与受理事实。显式 --status REQUEST_ID MUST 只读 caller request_id 的本地受理投影，不得发起 Hub 状态 RPC；自动恢复轮询同样只读本地。显式 --backlog DELIVERY_ID／delivery_status_v1 MUST 仅按内部 delivery_id 经既有连接做有界实时 Hub 查询，失败或撤权不得缓存越权视图或重发正文。原发送受理与恢复 MUST NOT 因状态查询增加等待。撤回由 DBL-005 约束，不自动重发或终止长期离线投递。

#### Scenario: 混合版本与超阈
- **WHEN** 新旧 helper/send.py 混用且排队年龄越阈或快照失效
- **THEN** rc 与原受理事实相同，唯一权威字段可复核，未知不显示零，告警不终止投递或自动重发

#### Scenario: 积压读取挂起不拖慢原查单
- **WHEN** 本地已有 accepted 与 delivery_id，而 Hub 状态 RPC 将会延迟、超时或拒绝
- **THEN** --status 与自动恢复均不发起该 RPC，本地 accepted 与原 rc 保持，正文与 delivery_id 不重发

#### Scenario: delivery_id 显式实时查询保持有界
- **WHEN** 用户以 --backlog 或 delivery_status_v1 查询内部 delivery_id，而 Hub 状态 RPC 成功、延迟、超时或拒绝
- **THEN** 该入口发起一次既有有界实时查询并按结果或 unknown 返回；它不得改走 request_id 本地投影、重发正文或影响原发送受理

### Requirement: DBL-004 Hub 权威单件状态与队列位置
Hub MUST 在既有发送方归属、不可变原身份和当前授权检查后加性返回 delivery_state、queue_position、terminal_reason、withdrawn；实时目标主事件与原发送方副本 MUST 经同一检查后才可附字段。delivery_state 与 withdrawn 来自持久账，phase 仅为 helper 观测；queue_position 只表示当前等待派发候选的一基位置，非候选或未知为 null；terminal_reason MUST 只来自公共白名单。

#### Scenario: 状态与观测不一致
- **WHEN** helper 快照仍显示旧阶段，而 Hub 行已 dead、cancelled 或 withdrawn
- **THEN** delivery_state 反映 Hub 持久态，phase 不伪造成模型执行证据，queue_position 为 null，原始内部错误与正文不泄露

#### Scenario: 队列位置与 Claim 一致
- **WHEN** 同目标含新件、重试、同刻 ID、退避及活跃发送
- **THEN** queue_position 按 Claim 的候选集合和次序计算，从 1 开始；非候选、退避、活跃发送阻塞或读取失败为 null，不与 hub_queued 混用

#### Scenario: request_id 与 delivery_id 不双义
- **WHEN** 调用 --status、--backlog 或查询外部 dw-ext_ ID
- **THEN** --status 仅按 caller request_id 读本地受理，--backlog 仅按内部 delivery_id 查 Hub；本批不把 dw-ext_ 送入内部 session_delivery 查询

#### Scenario: 不可变原身份先于权威状态
- **WHEN** 持久 SourceAgentID／TargetAgentID 与当前同名地址的不可变身份不一致或仅部分缺失
- **THEN** 响应与不存在同口径，不读取或暴露 delivery_state、queue_position、terminal_reason、withdrawn；历史双缺失行仅保留旧观测字段，撤回修改仍拒绝

#### Scenario: 实时发布不绕原身份与当前授权
- **WHEN** 合法目标 ACK 已持久结算，但原源或原目标地址已由新身份重建，或双方当前通信授权已撤销
- **THEN** 目标主事件与原发送方副本均只保留旧 delivery_update，不附四个公共字段；合法结算不回滚，旧 View cancel 也不凭地址补出权威投影

### Requirement: DBL-005 持久撤回与旧版本拒撤
发送方 MUST 能按内部 delivery_id 幂等撤回尚未注入的投递。Hub 尚未发出的行须以事务 CAS 阻止 Claim；已交 helper 的行须持久 withdrawing，经版本化能力、nonce、目标和当前连接绑定，由 helper 同锁确认未 dispatch／未注入并持久取消后，Hub 才落 withdrawn。已注入、处理或结果不明不得伪称撤回；旧 helper 不可保证时须 upgrade_required。离线、重启和 ACK 丢失不得使 withdrawing 重入发送 worker。

#### Scenario: 撤回与注入竞争
- **WHEN** Claim、helper claim 与撤回以不同次序竞争
- **THEN** 只有撤回先取得对应原子边界才返回 withdrawn 且模型提交为零；已 dispatch／admitted／injected／processed 或 admission unknown 均不伪成功

#### Scenario: 断线恢复与旧版本
- **WHEN** helper 取消后 ACK 丢失、Hub/helper 重启、旧连接迟到 ACK，或目标为旧 helper
- **THEN** 同 nonce 与 delivery_id 幂等续办，旧连接无效，withdrawing 不重发正文；旧版本初次请求不改成撤回成功并提示升级

#### Scenario: 离线首次撤回也持久并续办
- **WHEN** sent／delivered 的目标离线且无法确认 helper 版本，或目标随后以新能力重连
- **THEN** 初次请求先持久 withdrawing、原 nonce、目标与非零连接代际并返回 withdrawing，不重入发送 worker；重连推进连接代际后按原 nonce 续办，ACK 后向原发送方回报结果
- **AND** 在线旧 helper 只提示 upgrade_required，不虚构成功或丢弃持久意图

#### Scenario: 撤回修改核不可变原身份
- **WHEN** 同地址重建发送方或目标试图撤回原身份投递，或历史行缺少不可变身份
- **THEN** Hub 在 CAS 前统一拒绝且原状态不变，不把地址级状态查询通过当作修改授权

#### Scenario: 旧 View cancel 不迁移
- **WHEN** 调用既有 View cancel 或新 send.py --withdraw
- **THEN** 两者状态与协议边界不混用，旧入口原合同不变，新入口不借旧 received 状态绕过 dispatch intent 检查
