## ADDED Requirements

### Requirement: SU-001 安装提示可关闭
非standalone手机的安装帮助 SHALL 可关闭并以localStorage记住；存储失败也能本页关闭。桌面 MUST 默认不显示移动安装帮助，支持beforeinstallprompt的原按钮保留。

#### Scenario: SU-S001 平台与关闭
- **WHEN** 桌面/手机打开、手机关闭后刷新，或存储被拒绝
- **THEN** 桌面帮助隐藏；手机关闭即时生效且可持久时重载不再显示；帮助/安装/更新三项共存时关闭与更新按钮中心在视口内且命中自身，不互相遮挡

### Requirement: SU-002 更新反馈与状态同步
waiting消失、activated/redundant或controllerchange时按钮 MUST 隐藏；点击时无waiting MUST 提示并只在用户同意后刷新。保留全窗口安全守卫，拒绝/超时/异常 MUST 显示原因且不静默刷新、保留草稿。

#### Scenario: SU-S002 竞争与拒绝
- **WHEN** 按钮显示后waiting改变或安全检查返回activated=false
- **THEN** 状态变化隐藏；点击缺waiting可见提示与确认后刷新；不安全说明未保存/写入/页面未确认并允许重试，草稿不丢

### Requirement: SU-003 输入控件一致与平台边界
textarea MUST 继承主题字体、有可计算行高与非原生外观、无横向滚动条占位，保留42～140px高度和垂直草稿滚动；Chromium/WebKit在桌面/393px两主题 MUST 容纳完整一行。WPE与macOS差异不得冒充现场像素复现。

#### Scenario: SU-S003 几何与长草稿
- **WHEN** 可输入iframe打开或输入长草稿
- **THEN** 内容可用高不小于一行、短输入无横溢，长草稿高不超过140且可竖滚；MOBILE-2权限/输入属性保持

### Requirement: SU-004 登录目的地明确
旧/新两登录页及说明 MUST 明确在飞书发给UnifiedRobot机器人，不要发进Agent对话。Agent正文拦截本单仅方案，不实现。

#### Scenario: SU-S004 两登录页
- **WHEN** 浏览器打开任一登录页并显示登录码说明
- **THEN** 可见文字同时包含UnifiedRobot与不要发进Agent对话；撤掉任一路文案该浏览器断言必红
