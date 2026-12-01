## ADDED Requirements

### Requirement: HCG-001 相邻容量缺口在原事务中合并

系统 MUST 保持每Agent64MB限制；清理事件产生的agent_capacity缺口，MUST 只与同owner/agent/session/generation且缺失序号相邻的同类缺口合并，保留既有gap_id并准确扩展范围、时间与lost_event_count。其他reason、身份、代际、保留事件或真实失败边界 MUST NOT 被合并吞掉。合并和事件删除、配额扣减 MUST 同事务，失败回滚。系统 MUST NOT 因本变更自动遍历或离线压缩既有百万存量。

#### Scenario: HCG-S001 连续淘汰不再逐批增行

- **WHEN** 同一席位120次合成约600KB事件全部写入成功，原64MB限制连续淘汰14条旧事件
- **THEN** 容量缺口只有1行、lost_event_count为14，范围覆盖14条、保留106事件且字节不超过原上限

#### Scenario: HCG-S002 不同原因与事务失败不混并

- **WHEN** 相邻容量区间之间有persist_error缺口，或更新缺口事务发生真实写入错误
- **THEN** 真实失败标记保留独立；错误事务的事件删除、范围/计数/配额更新全部回滚

### Requirement: HCG-002 分页缺口按稳定身份去重

历史API SHALL 在既有授权下提供已持久化gap_id；容量缺口 SHOULD 在实际分页逻辑边界返回。View MUST 以generation和稳定缺口身份去重，多次读取同一旧缺口不重复插卡；同ID范围扩展只更新已有标记；去重映射和卡片反向键集合 MUST 同时受20,000身份上限约束。代际或无法确定身份的真实缺口 MUST NOT 被冒认完整，正文游标、分页锚点和邻页状态不变。

#### Scenario: HCG-S003 同一旧容量缺口跨页不重复

- **WHEN** 三次历史读取含同一gap_id，且后次范围/计数扩展
- **THEN** 该缺口最多显示一张更新后的提示卡，正文恰好回放一次、分页仍可继续，五个邻页的草稿与导航不变

### Requirement: HCG-003 容量清理与真实未保存分类展示

View MUST 将相邻且同代际/连续范围的agent_capacity缺口显示为一条“更早的历史因容量上限已清理”；MUST NOT 跨正文、非相邻区间或真实失败标记合并。persist_error、oversize及未知真实缺口 SHALL 保留明确的未保存提示，与容量文案分开。实时_history_gap仍按真实未保存处理，不能冒称容量淘汰。

#### Scenario: HCG-S004 混合容量和失败缺口

- **WHEN** 历史包含两段相邻容量缺口、一个persist_error和一个oversize
- **THEN** 两段容量合成批准文案，写入失败和过大事件各保留可区分提示，不显示虚构完整历史

#### Scenario: HCG-S005 独立失败卡增高后仍可手动翻页

- **WHEN** 五页控制事件包含100个独立persist_error提示，页面从短变长，观察器或贴底状态尚未更新，用户在顶部明确向上滚动
- **THEN** 只再读取一页并显示较早正文；100个真实失败提示仍独立，空闲时不自动翻完整库，草稿和只读边界不变

#### Scenario: HCG-S006 同批与同时间戳的真实失败边界

- **WHEN** 一批清理连续三条事件而真实persist_error位于其中未占序号的边界，或同时间戳的返回顺序把容量卡放到错误卡之前
- **THEN** 后端按已知失败点分为两行、合计lost=3且失败行/配额准确；View无论已知失败卡的DOM位置如何都不再跨该点新合并，真实失败仍独立可见
