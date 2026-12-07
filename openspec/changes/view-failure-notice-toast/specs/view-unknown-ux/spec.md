## MODIFIED Requirements

### Requirement: VUX-004 过期未知条目收起
页面 MUST 使用一个 24 小时时限常量；未知/未确认条目 MUST 移渲右侧边栏「未确认投递」分节（见 VUX-011），超过该时限的条目在边栏与「查看未知条目」列表中标明「已超 24 小时」，但 MUST NOT 自动删除或隐藏——保留至用户标记已阅或收到终态投影。时间源 MUST 可由浏览器回归注入。

#### Scenario: 过期项仍可查看
- WHEN 注入时钟使未知条目年龄超过 24 小时并触发刷新
- THEN 边栏条目仍在并标「已超 24 小时」，未知列表仍显示并标「已超 24 小时」

## ADDED Requirements

### Requirement: VUX-011 未知条目移右侧边栏并写明消失规则
View MUST 在既有右侧边栏看板（workspace-dock）增「未确认投递」分节；isUnknownDelivery 为真的等待条目 MUST 从消息流等待区移渲到该分节，正常在途条（尚未判未知）MUST 留在消息流。每条边栏条目 MUST 含含义文案（可能未被处理；需要时请发送方重发）、投递号、已等待时长与「标记已阅」动作；标记已阅 MUST 复用既有本地不再跟踪持久化（30 天、上限 500 条），仅改变本浏览器显示，MUST NOT 发送写请求或修改 Hub 投递状态，MUST NOT 自动重发。分节 MUST 写明消失规则：条目保留至标记已阅或终态到达；超 24 小时标注但不自动删除；标记已阅立即隐藏（本地保存 30 天、上限 500 条）；不自动重发。终态事件（含项5 愈合）到达时条目 MUST 走既有摘除路径从边栏移除。

#### Scenario: 未知条目移边栏
- **WHEN** 等待条进入 model_admission_unknown／unconfirmed_retryable 未知态
- **THEN** 该条出现在 workspace-dock [data-dock-section="unconfirmed"]，消息流等待区不再显示它；正常在途条仍在等待区；NT_SIDEBAR_UNKNOWN_MOVED 具名断言绿
- **AND** 撤掉移渲（仍留消息流）⇒ NT_SIDEBAR_UNKNOWN_MOVED 红

#### Scenario: 标记已阅本地持久
- **WHEN** 用户点击边栏条目的「标记已阅」
- **THEN** 条目立即隐藏、写入既有 untrack localStorage（30 天/500），刷新后仍隐藏；网络请求记录不增加；NT_SIDEBAR_MARK_READ 具名断言绿

#### Scenario: 终态摘除
- **WHEN** 边栏条目对应投递收到 turn_processed（v2/driver 证据齐全）或经项5 愈合取回终态
- **THEN** 条目从边栏摘除、时间线出现终态卡；NT_SIDEBAR_TERMINAL_REMOVAL 具名断言绿

#### Scenario: 消失规则文案
- **WHEN** 边栏「未确认投递」分节渲染
- **THEN** 分节含消失规则文案（保留至标记已阅或终态、超 24 小时标注不删除、标记已阅本地保存 30 天/上限 500、不自动重发）；NT_SIDEBAR_COPY 具名断言绿
