# extseat-dedup Specification

## Purpose
本变更把同一已验证外部主体对同一目标的重复配对从新建席位改为受锁与有效性检查保护的复用，目的是保持稳定地址并按甲策略使旧令牌失效。涉及外部席位签发、PG索引和授权提示，不影响显示名或普通组权限。

## Requirements

### Requirement: ESD-001 配对签发自动复用
服务 SHALL 在已验证主体对同一目标 Agent 再次配对签发时，于既有主体事务锁内自动复用原席位与原 AG，保留原地址与成员，只签发新令牌；去重键为主体四元组哈希与目标 Agent ID，MUST NOT 含本次短名或 client_id，MUST NOT 按显示名或名字匹配目标。

#### Scenario: ESD-S001 同人同目标再授权
- **WHEN** 同一四元组主体经自动流（两次短名不同）对同一目标 ID 完成两次配对签发
- **THEN** 两次返回同一席位 ID、同一 AG 码与同一全名， bearer 不同，且第二次不新增 np_extseat／np_temp_group／np_agent 行

#### Scenario: ESD-S002 不同目标与不同主体
- **WHEN** 同主体选择另一目标，或另一主体选择同名目标
- **THEN** 各新建独立席位与 AG，不复用、不合并

### Requirement: ESD-002 复用边界可判定
服务 SHALL 仅在候选席位未撤销、Agent 与属主均 active，且（原配对组未解散未到期且代际一致，或席位 routing_enabled 且有普通组成员）时复用；任一不满足即按既有路径新建席位与 AG。已撤销席位 MUST NOT 被自动恢复；原配对组期限 MUST NOT 因复用而续期。复用判定钟 MUST 在取得主体 advisory 锁后与候选席位行锁（FOR UPDATE）后重新采样；锁等待期间 AG 到期的候选 MUST NOT 被复用。配对候选的 AG 状态 MUST 在取得席位行锁后以新语句 FOR UPDATE 重读并锁定（不得沿用候选 SELECT 起始的 JOIN 快照）；一个事务锁多个候选 AG 时 MUST 按 AG 主键 code 升序加锁，再按候选优先级重判；全部候选 AG 锁取得后 MUST 再次重采样判定钟再重判到期谓词，AG 锁等待期间到期的候选 MUST NOT 被复用。新枚有效期起点（复用与新建两路）MUST 在最后一把可能阻塞的行锁取得后采样。

#### Scenario: ESD-S003 已撤销席位
- **WHEN** 原席位已被 Revoke，同主体同目标再授权
- **THEN** 新建席位与 AG，原撤销行不变

#### Scenario: ESD-S004 组失效且无普通组
- **WHEN** 原配对组已解散或已到期，席位无普通组成员
- **THEN** 新建席位与 AG，原组行与席位行不被修改或复活

#### Scenario: ESD-S005 组失效但有普通组
- **WHEN** 原配对组已失效，席位 routing_enabled 且为普通组成员
- **THEN** 复用原席位，普通组通信可用，原配对组期限与成员不变

#### Scenario: ESD-S022 锁等待跨到期不复用
- **WHEN** 签发请求真实等待主体 advisory 锁或候选席位行锁（pg_stat_activity Lock 观测），等待期间测试钟跨过原配对组到期整点后释放锁
- **THEN** 不复用该过期候选，按既有路径新建席位与 AG（无普通组时），原组行与席位行不被修改

#### Scenario: ESD-S024 席位锁等待期解散不复用与候选 AG 固定锁序
- **WHEN** 签发请求真实等待候选席位行锁期间另一事务提交解散原配对组（持久写＋提交后读回），或两席并发复用且候选 AG 集合交叉（持锁者锁住 code 较小的 AG）
- **THEN** 前者不复用已解散配对、新建席位且不绑原 AG；后者两事务均先候较小 AG（两条真实 Lock 等待）且不得先持较大 AG（FOR UPDATE NOWAIT 探针成功），释放后均按候选优先级复用成功、无死锁

#### Scenario: ESD-S025 AG 锁等待跨到期不复用
- **WHEN** 签发请求真实等待候选 AG 的 FOR UPDATE 行锁（pg_stat_activity 实观测新 AG SELECT 的 Lock 等待），持锁事务只锁不写，等待期间测试钟跨过该 AG 到期整点后释放锁
- **THEN** 不复用该过期候选，按既有路径新建席位与 AG，新枚有效期起点在锁后采样

### Requirement: ESD-003 复用令牌代际独占（甲）
服务 SHALL 在三路复用（配对自动、无配对自动、手选恢复）任一路径复用既有席位时，于同一事务抬升 auth_generation＋1 并按新代际签发新令牌；旧令牌 MUST 于下次使用经 load() 代际比对即返回 ErrTokenRevoked，MUST NOT 物理删除或改写其 revoked_at。新开户代际为 1；席位 Revoke 仍一键吊销全部令牌；load() 各项校验不变。签发 MUST 入审计（detail 含 token_id、client_id、auth_generation，不记 bearer；client_id 不作安全边界、不进去重键）。复用事务任何失败（含下游只读策略复核）MUST 整体回滚代际与新令牌；并发复用经席位行锁串行，代际按提交顺序递增，最终仅最新一枚有效。丙的每席四枚上限与最旧淘汰随切甲退役（MaxLiveTokensPerSeat 常量移除）；每人（ph）4 席配额归 PM05A 另片。

#### Scenario: ESD-S006 复用抬代际旧枚即失效
- **WHEN** 复用签发完成后，持旧 bearer 与新 bearer 分别调用 Authenticate
- **THEN** 新枚认证成功、旧枚返回 ErrTokenRevoked，席位代际＋1，旧令牌行不物理删除、revoked_at 不被改写

#### Scenario: ESD-S015 存量多枚收敛
- **WHEN** 席位经旧路径合法积累六枚同代际未过期令牌（基线公开 API 可达），任一路径再授权
- **THEN** 六枚旧令牌全数 ErrTokenRevoked、仅新枚有效，代际＋1，无淘汰审计，签发审计含新代际

#### Scenario: ESD-S016 席位 Revoke 全吊销
- **WHEN** 持多枚有效令牌（含夹具构造的同代际令牌）的席位被 Revoke
- **THEN** 全部令牌下次使用返回 ErrTokenRevoked，席位与 Agent 撤销态不变

#### Scenario: ESD-S007 冻结恢复语义不回归
- **WHEN** 运行 GROUPS 既有恢复格（过期令牌恢复原席位、无配对稳定身份）
- **THEN** 原断言全绿：身份、地址、成员与 AG 期限保留，另一主体与已撤销席位仍不能恢复

#### Scenario: ESD-S017 复用事务失败零误杀
- **WHEN** 任一复用入口的事务在代际抬升后失败（如新令牌 INSERT 约束冲突）
- **THEN** 整体回滚：代际不变、无可用新令牌残留、既有令牌行不物理删除，失败前最新有效令牌仍可用

#### Scenario: ESD-S018 并发代际串行与锁等待复核
- **WHEN** 同席位并发复用，或认证后等待锁期间发生吊销／代际抬升
- **THEN** 代际按提交顺序递增且审计签发代际唯一，最终仅一枚有效令牌，无淘汰审计；被吊销／代际已抬升的令牌提交新业务前被 load() 复核拒绝

#### Scenario: ESD-S021 策略复核失败回滚代际
- **WHEN** 复用命中且事务内已抬代际，签发事务内只读策略复核（LIVE-TARGETS 名单钩子或其模拟桩）失败
- **THEN** 整体回滚：代际还原、无新令牌、失败前最新有效令牌仍可用，旧枚保持因此前成功复用而失效的状态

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
- **THEN** 前者 403／1003／not_permitted 且不泄露正文；后者仍复用同一席位（不跨主体、不新建），旧客户端令牌按 ESD-003 失效

#### Scenario: ESD-S023 手选恢复按 LT 契约传空目标
- **WHEN** 原配对组目标非空的席位经手选恢复（Reauthenticate），策略复核桩执行 LIVE-TARGETS 无目标恢复契约（非空 target 必拒）
- **THEN** 恢复成功：复核恰被调用一次且 target 为空、代际＋1、旧枚 ErrTokenRevoked、新枚有效；组目标 MUST NOT 被强加于无目标恢复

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
