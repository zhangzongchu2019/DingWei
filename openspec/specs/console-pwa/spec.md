# console-pwa Specification

## Purpose
本变更把积压面板组合后PWA控件从页面末尾的fixed兜底恢复到原工具栏流布局，目的是保持桌面和窄屏安装、更新及关闭按钮可点击；涉及Console页面装饰锚点和真实模板回归，不影响身份、持久投递、ACK或通用页面兼容。

## Requirements

### Requirement: BCP-001 积压面板不得破坏PWA工具栏

Console MUST 在tabs后存在积压面板等兄弟节点时仍将唯一PWA控件置于工具栏内，并保持积压面板与panes顺序；393px关闭及更新按钮SHALL位于视口内且可点击。没有tabs的通用页面保持原兜底，不修改样式阈值。

#### Scenario: BCP-S001 真实页面组合
- **WHEN** 真实Console同时包含tabs、积压面板、panes和PWA安装/更新提示
- **THEN** 控件唯一且在工具栏内；桌面布局为static；Safari双引擎393px控件中心在视口内且命中自身

#### Scenario: BCP-S002 撤去锚点保护
- **WHEN** 真实Console保护测试运行于旧邻接锚实现
- **THEN** 在PWA_REAL_CONSOLE_CONTROLS_IN_TOOLBAR业务断言转红；恢复独立tabs锚后同测试转绿
