## ADDED Requirements

### Requirement: ESD-001 配对签发自动复用
服务 SHALL 在已验证主体对同一目标 Agent 再次配对签发时，于既有主体事务锁内自动复用原席位与原 AG，保留原地址与成员，只签发新令牌；去重键为主体四元组哈希与目标 Agent ID，MUST NOT 含本次短名或 client_id，MUST NOT 按显示名或名字匹配目标。

#### Scenario: ESD-S001 同人同目标再授权
- **WHEN** 同一四元组主体经自动流（两次短名不同）对同一目标 ID 完成两次配对签发
- **THEN** 两次返回同一席位 ID、同一 AG 码与同一全名， bearer 不同，且第二次不新增 np_extseat／np_temp_group／np_agent 行

#### Scenario: ESD-S002 不同目标与不同主体
- **WHEN** 同主体选择另一目标，或另一主体选择同名目标
- **THEN** 各新建独立席位与 AG，不复用、不合并

### Requirement: ESD-002 复用边界可判定
服务 SHALL 仅在候选席位未撤销、Agent 与属主均 active，且（原配对组未解散未到期且代际一致，或席位 routing_enabled 且有普通组成员）时复用；任一不满足即按既有路径新建席位与 AG。已撤销席位 MUST NOT 被自动恢复；原配对组期限 MUST NOT 因复用而续期。

#### Scenario: ESD-S003 已撤销席位
- **WHEN** 原席位已被 Revoke，同主体同目标再授权
- **THEN** 新建席位与 AG，原撤销行不变

#### Scenario: ESD-S004 组失效且无普通组
- **WHEN** 原配对组已解散或已到期，席位无普通组成员
- **THEN** 新建席位与 AG，原组行与席位行不被修改或复活

#### Scenario: ESD-S005 组失效但有普通组
- **WHEN** 原配对组已失效，席位 routing_enabled 且为普通组成员
- **THEN** 复用原席位，普通组通信可用，原配对组期限与成员不变

### Requirement: ESD-003 复用令牌多活与上限（丙）
服务 SHALL 在任一路径复用既有席位（配对自动、无配对自动、手选恢复）时不抬升 auth_generation，按现 generation 签发新令牌，旧令牌保持有效；每席位活令牌（revoked_at IS NULL ∧ 未过期）上限 N＝4（代码常量，测试钉值，MUST NOT 经 env 或配置改变），超限 MUST 于同事务吊销最旧一枚（按签发时刻最早，置其 revoked_at）；签发与淘汰 MUST 入审计（client_id 入 detail，不作安全边界、不进去重键，不记 bearer）。新开户代际仍为 1；席位 Revoke 仍一键吊销全部令牌；load() 逐枚 revoked_at 与代际校验不变。复用事务失败 MUST NOT 吊销任何既有令牌、MUST NOT 留下可用新令牌；并发与锁等待下活令牌 MUST NOT 超 N、MUST NOT 重复淘汰；锁等待期间被淘汰或吊销的令牌提交新业务前 MUST 被 load() 复核拒绝。复用事务内任何失败（含下游只读策略复核）MUST 整体回滚，包括已执行的 cap 淘汰。

#### Scenario: ESD-S006 复用保留旧令牌（多活）
- **WHEN** 复用签发完成后，持旧 bearer 与新 bearer 分别调用 Authenticate（活令牌数未超 N）
- **THEN** 两者均认证成功（代际未抬），席位活令牌数 ≤N

#### Scenario: ESD-S015 上限淘汰最旧
- **WHEN** 席位已有 N＝4 枚活令牌，复用签发第 5 枚
- **THEN** 签发时刻最早一枚 revoked_at 被置、下次使用返回 ErrTokenRevoked，其余 3 枚与新枚不受影响，审计含签发与淘汰行（client_id detail、无 bearer）

#### Scenario: ESD-S016 席位 Revoke 全吊销
- **WHEN** 多活令牌席位被 Revoke
- **THEN** 全部令牌下次使用返回 ErrTokenRevoked，席位与 Agent 撤销态不变

#### Scenario: ESD-S007 冻结恢复语义不回归
- **WHEN** 运行 GROUPS 既有恢复格（过期令牌恢复原席位、无配对稳定身份）
- **THEN** 原断言全绿：身份、地址、成员与 AG 期限保留，另一主体与已撤销席位仍不能恢复

#### Scenario: ESD-S017 复用事务失败零吊销
- **WHEN** 任一复用入口（配对自动、无配对自动、手选恢复）的事务在淘汰判断后失败（如新令牌 INSERT 约束冲突）
- **THEN** 全部既有令牌 revoked_at 不变且仍可用，无可用新令牌残留，席位行与代际不变

#### Scenario: ESD-S018 并发与锁等待复核
- **WHEN** 同席位并发复用，或认证后等待锁期间发生淘汰／Revoke
- **THEN** 活令牌数 ≤N、同一最旧枚不被重复淘汰（审计淘汰行唯一），被淘汰／吊销的令牌提交新业务前被 load() 复核拒绝

#### Scenario: ESD-S021 策略复核失败回滚淘汰
- **WHEN** 复用命中且事务内已发生 cap 淘汰，签发事务内只读策略复核（LIVE-TARGETS 名单钩子或其模拟桩）失败
- **THEN** 整体回滚，全部既有令牌 revoked_at 不变且仍可用，无新令牌，席位行与代际不变

### Requirement: ESD-004 无配对复用键
服务 SHALL 把无配对自动复用键定为主体四元组哈希（ag_code IS NULL 且未撤销），忽略本次短名；多候选时按确定性排序取唯一席位，保留原地址。0113 既有唯一索引不删除。此改为开户键、不改授权：候选集 MUST NOT 混入有 AG 席位、MUST NOT 合并历史候选的授权（落选席位令牌与成员不合并、不迁移）；复用保留已有普通组成员、抄送偏好与既有消息绑定，MUST NOT 把新短名写回旧地址；复用前后当前授权仍独立校验，去重命中不直接放行。

#### Scenario: ESD-S008 自动短名不同的无配对再授权
- **WHEN** 同主体两次选择不配对，自动短名因时间戳不同，原席位已入普通组并显式设置抄送偏好
- **THEN** 复用同一无临时配对席位（可已有普通组），不新增席位行，原地址、普通组成员、抄送偏好与既有消息绑定保留，新短名不写回旧地址

### Requirement: ESD-005 邻片接口不变
去重 SHALL 不创建、不修改任何组成员关系，不借用显式组授权；复用保留 agent_id，故 COPY 按 Agent 的抄送偏好与收件人解析不变；DCR client_id MUST NOT 进入去重键或身份；LIVE-TARGETS 名单与签发前复核在去重之上独立生效。复用 MUST NOT 续消息期限、MUST NOT 创建默认目标、MUST NOT 改变已受理 send_key 绑定（route_ref／generation／target）；显式失效组请求 MUST NOT 借用另一合法组。

#### Scenario: ESD-S009 抄送偏好随复用保留
- **WHEN** 席位被显式关闭抄送后发生复用
- **THEN** 该 Agent 抄送偏好仍为关闭，收件人解析结果不变

#### Scenario: ESD-S010 不借组授权
- **WHEN** 复用席位尝试向非原配对目标且无共享普通组的 Agent 发送
- **THEN** 拒绝，且去重过程未新增任何 np_group_member 行

#### Scenario: ESD-S019 显式失效组不借授权与已受理绑定不变
- **WHEN** 复用席位的原显式组已失效，请求持已受理 send_key 或指向另一合法组
- **THEN** route_ref／generation／target 不变，不借用另一合法组；普通组直发仍可用、非共享组仍拒

#### Scenario: ESD-S020 无有效组拒绝与跨客户端复用
- **WHEN** 复用席位无任何有效组时通信，或同主体经不同 client_id 再授权
- **THEN** 前者 403／1003／not_permitted 且不泄露正文；后者仍复用同一席位（不跨主体、不新建）

### Requirement: ESD-006 迁移与回退
本变更 SHALL 仅新增 0116 索引迁移（np_extseat 主体部分索引，无数据回填、无新列、无新状态），并同步迁移账本断言；旧二进制 MUST 能在迁移后 schema 上正常签发与认证，复用席位对旧二进制表现为普通席位行。

#### Scenario: ESD-S011 旧二进制回退
- **WHEN** 迁移 0116 已应用后回退到变更前二进制
- **THEN** 启动、签发、认证不报错，复用席位的令牌代际校验按既有逻辑生效

#### Scenario: ESD-S012 迁移幂等与账本
- **WHEN** 重复执行迁移并运行账本测试
- **THEN** 不重复建索引，账本断言含 0116 且全绿

### Requirement: ESD-007 可观测与存量处置
服务 SHALL 为配对自动复用写入审计动作 extseat.dedup_reused（只记稳定 ID，不记 bearer 与正文）；存量重复席位 MUST NOT 被本变更自动撤销或修改，多候选复用按 last_seen_at DESC NULLS LAST、created_at DESC、agent_id DESC 确定性取首。

#### Scenario: ESD-S013 复用审计
- **WHEN** 配对自动复用成功
- **THEN** audit_log 新增一行 actor＝属主、action＝extseat.dedup_reused、target＝席位 ID

#### Scenario: ESD-S014 存量重复不动
- **WHEN** 同主体同目标存在两个历史席位且再授权
- **THEN** 按确定性排序复用其一，另一席位的行与令牌代际不变
