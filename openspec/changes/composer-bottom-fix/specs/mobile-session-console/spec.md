## ADDED Requirements

### Requirement: CF-001 隐藏标题栏后的输入贴底

Console嵌入会话隐藏标题栏后，renderer MUST 在短历史与长历史、桌面与手机视口下保留一个伸展历史区和按内容定高的输入区。输入区内容底边加既有页脚下内边距，与本iframe可视区底边的差 MUST ≤2px；独立页 MUST 保留原有标题栏和贴底行为，M2-001～010不得回退。

#### Scenario: CF-S001 短长历史与三档视口

- **WHEN** 在1280×900、1440×900和393×852加载一条或150条合成历史，分别从生产Console创建iframe及直接打开renderer
- **THEN** 输入贴底差≤2px，footer底与iframe底相合，无横向溢出，长历史在时间线真实滚动，Console外壳到iframe的高度链连续

#### Scenario: CF-S002 撤掉两轨修复

- **WHEN** 从修后renderer删除隐藏标题栏时的两轨规则
- **THEN** 短历史的嵌入页在桌面和393px均触发CF-S001输入贴底断言，独立页和长历史保持对照绿

### Requirement: CF-002 首屏主动加载与短页翻史

renderer MUST 在无需用户手势时主动请求最近一页历史，并显示Hub返回的正文。首屏内容不足一屏但has_older=true时，MOBILE-2上滑手势 MUST 能触发before分页，保留已有内容；首屏补足仅能在CF-003预算内主动取页，不得无界扫描历史。网络记录 MUST 区分本机合成Hub与真实现场，不以截图推断返回内容。

#### Scenario: CF-S003 首屏有短历史

- **WHEN** Hub最近页返回HTTP200、一条消息、has_older=true且内容不足一屏，用户尚未操作
- **THEN** 页面无需翻史手势即主动请求history并显示最近消息；可按CF-003补足历史，预算结束后桌面wheel或手机上滑仍能触发before分页

#### Scenario: CF-S004 删除首屏调用

- **WHEN** 删除startApp中的初次loadSessionHistory调用
- **THEN** 正式回归在任何手势之前报“initial history MUST load actively”失败，而不是把空白页面判为通过

### Requirement: CF-003 有界补足首屏可读内容

最近页成功后，renderer MUST 在可读正文区少于20且has_older时后台补更早页；最近页与补页合计至多5页，网络等待与发页受初次history请求起8秒预算约束，单页至多2.1秒。用户输入授权 MUST 不等待补页；初页失败、游标不前进、补页失败或用户在时间线交互 MUST 停自动补页。原上滑和缺史文案保持。

#### Scenario: CF-S005 控制事件首屏

- **WHEN** 首屏100个事件为97个state_change和3个tool_call，更早页有20个独立正文区
- **THEN** 无需翻史手势自动显示正文；更早页响应暂缓时，输入授权及输入草稿不被补页阻塞或重置

#### Scenario: CF-S006 页数与时间边界

- **WHEN** 持续返回无正文页，或迟延响应使8秒预算耗尽
- **THEN** 自动取页不超过5页，超时请求被取消且不自动重试；之后用户仍可手动向上翻史

#### Scenario: CF-S007 最近页失败与已有正文

- **WHEN** 最近页HTTP401/404/500失败，或最近页已有20个正文区
- **THEN** 不自动补旧页；错误提示仍按初页刷新语义，已有正文不触发额外自动请求

### Requirement: CF-004 相邻缺史标记合并

renderer MUST 把最终时间线里相邻的缺史标记合并为一行，保留既有“这段历史未保存”文字；实时事件与跨页相邻标记均适用。可见内容隔开的标记 MUST 保留分段，不能全局去重；内部来源条目计数 MUST 累加（允许跨页重复，不作为唯一缺口数展示），不改变底层历史事实。

#### Scenario: CF-S008 实时及单页缺口

- **WHEN** 单个history响应含100个gaps，或连续收到100个带_history_gap的隐藏状态事件
- **THEN** 各自只显示一行标记；实时合并保留100个来源条目计数，撤掉合并保护时后者必红

#### Scenario: CF-S009 跨页与内容边界

- **WHEN** 五个相邻纯控制页各含100个gaps，或两个缺口标记中间有可见正文
- **THEN** 前者仅一行并保留500个来源条目计数；后者仍两行、正文保留
