# mobile-session-console 增量规格

## ADDED Requirements

### Requirement: M2-001 异常状态

窄屏状态栏 MUST 在健康时不占位，仅在事件流断开/补收、注入未知/滞后、资源告警/过期显示一行细提示；时钟 SHALL 不显示，自动重连保持。

#### Scenario: M2-S001 异常状态验收

- **WHEN** 健康后出现注入未知
- **THEN** 健康时栏高为0，未知时有提示且时钟不可见

### Requirement: M2-002 系统主题

Console与View MUST 默认跟随系统配色，PC手选优先；手机 SHALL 隐藏主题按钮。

#### Scenario: M2-S002 系统主题验收

- **WHEN** 系统变暗且无手选
- **THEN** 两页跟随变暗；有手选时后续系统变更不覆盖

### Requirement: M2-003 不可输入

输入不可用时 textarea与发送 MUST 即时禁用置灰，仅显示短提示；手机 SHALL 不出现复制解锁指令。

#### Scenario: M2-S003 不可输入验收

- **WHEN** 输入聚焦后权限失效
- **THEN** 输入和发送立即禁用，手机没有解锁按钮

### Requirement: M2-004 嵌入标题

isConsoleView 时会话页 MUST 隐藏 header.topbar；独立页 MUST 保留，PC同样适用。

#### Scenario: M2-S004 嵌入标题验收

- **WHEN** 分别嵌入与独立打开
- **THEN** 只有嵌入页标题隐藏

### Requirement: M2-005 输入属性

textarea MUST 设置autocomplete/autocorrect/autocapitalize为off及spellcheck为false；不做PWA。

#### Scenario: M2-S005 输入属性验收

- **WHEN** 检查输入DOM
- **THEN** 四属性为指定值

### Requirement: M2-006 间距触控

393宽下只展示元素间距 MUST 约减半且正文不缩；点击区 MUST ≥40px并用透明区域避免视觉加胖。

#### Scenario: M2-S006 间距触控验收

- **WHEN** 测量timeline和发送按钮
- **THEN** gap由10降5，正文14px，按钮区域≥40px且背景内缩

### Requirement: M2-007 历史分页

顶部哨兵 MUST 用IntersectionObserver接近顶部自动加载更早历史，保留锚点/防重入/失败提示与再滑重试；无IO、键盘和读屏 MUST 有入口，PC同样适用。

#### Scenario: M2-S007 历史分页验收

- **WHEN** 向上滑到历史顶部或无IO按Enter
- **THEN** 独占游标正确、锚点差≤2px、失败可重试、辅助入口有效

#### Scenario: M2-S007b 短页和点按

- **WHEN** 历史尚有更早条目但当前页不满屏，用户向上滚动或向下移动手指
- **THEN** 可加载更早页；无位移点按不加载，同手势不重入

### Requirement: M2-008 可视高度

窄屏外层 MUST 不滚动，iframe填满可视高度减顶行；Safari地址栏和键盘改变可视区后输入框 MUST 留在屏内。

#### Scenario: M2-S008 可视高度验收

- **WHEN** 可视区由852缩到500
- **THEN** 外层无滚动且输入页脚底部在可视区内

### Requirement: M2-009 单行顶栏

窄屏菜单按钮与属性页标签 MUST 在同一行，标签可横滚。

#### Scenario: M2-S009 单行顶栏验收

- **WHEN** 打开多个属性页
- **THEN** 菜单与tabs同一行且document无横向溢出

### Requirement: M2-010 抽屉关闭

抽屉总宽 MUST ≤min(80vw,300px)，右侧留可点遮罩；关闭按钮、遮罩及菜单选择 MUST 收起。

#### Scenario: M2-S010 抽屉关闭验收

- **WHEN** 展开后分别走三关闭路径
- **THEN** 宽度满足且三路径均关闭，PC隐藏抽屉控件

