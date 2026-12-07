## MODIFIED Requirements

### Requirement: N6-004 View 提示可单独关闭并遵从时间线
View MUST 将失败提示作为与原 delivery lifecycle 分离的 presentation layer；提示可以单独关闭但关闭不得删除 durable notice 或改变原投递状态。提示 event MUST 用稳定 notice ID 去重并按 terminal event 后的历史顺序回放，不得伪装成带 provenance 的原始 user input。

提示呈现 MUST 为非阻塞气泡：role=status、无 aria-modal、不抢焦点、不遮挡输入；容器 aria-live=polite。同一交互轮次（轮次键＝既有事件字段 data.source_id；缺失时按 notice ID 自成一组）的多条失败 MUST 合并到一个气泡逐条列出；新失败到达 MUST 重置自动消失计时（从最后一条起 15 秒），总展示时长 MUST 不超过自第一条起 60 秒。并发气泡 MUST 不超过 3 条，超出移除最旧。自动消失、被挤出与手动关闭 MUST 同样按 notice ID 记「已展示」持久化，回放/刷新不重复弹出。每条 hub_failure_notice MUST 仍进错误看板（持久可回看记录，气泡消失后仍在）；看板记录不得被气泡化删除。

#### Scenario: 终态与提示进入同一会话时间线
- **WHEN** View 接收原 delivery 的 dead 状态及相应 N-6 notice event
- **THEN** 原卡仅更新既有状态，另显示一层非阻塞合并气泡提示
- **AND** dismiss 只隐藏提示层；时间线 notice 与看板卡仍可查，刷新/重连不重复弹出已关闭的 notice ID

#### Scenario: N-3 history 回放无来源证明
- **WHEN** N-6 synthetic failure notice 被写入 N-3 owner-scoped history 并刷新回放
- **THEN** history 以稳定 event ID 去重，提示关联原 delivery ID
- **AND** notice 不生成或继承 agent provenance 图标，也不被并入原输入卡/turn

#### Scenario: 非阻塞不抢焦点
- **WHEN** hub_failure_notice 气泡弹出时用户正聚焦输入框
- **THEN** 气泡 role=status、无 aria-modal，焦点仍在输入框；NT_TOAST_NON_MODAL 具名断言绿
- **AND** 恢复 alertdialog/抢焦点写法 ⇒ NT_TOAST_NON_MODAL 红

#### Scenario: 同轮合并与计时
- **WHEN** 同一 source_id 的两条失败先后到达
- **THEN** 只有一个气泡、逐条列出两条文案；第二条到达重置 15 秒计时；NT_TOAST_MERGE_SAME_SOURCE 具名断言绿
- **AND** 撤掉合并（按 notice ID 各自气泡）⇒ NT_TOAST_MERGE_SAME_SOURCE 红

#### Scenario: 15 秒自动消失与 60 秒总上限
- **WHEN** 气泡无新失败到达
- **THEN** 自最后一条起 15 秒后自动消失并记已展示；持续到达时总展示不超过自第一条起 60 秒；NT_TOAST_AUTO_DISMISS_15S／NT_TOAST_TOTAL_CAP_60S 具名断言绿
- **AND** 去掉自动消失计时 ⇒ NT_TOAST_AUTO_DISMISS_15S 红

#### Scenario: 并发上限与看板留痕
- **WHEN** 四个不同 source_id 的失败先后到达
- **THEN** 气泡至多 3 条、最旧被挤出并记已展示；错误看板保留全部 4 张卡；NT_TOAST_MAX3_EVICT／NT_TOAST_B_DOCK_RECORD 具名断言绿
- **AND** 去掉 renderError 的 appendDockCard 支 ⇒ NT_TOAST_B_DOCK_RECORD 红
