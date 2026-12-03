# console-feishu-contacts-panel Specification

## Purpose
本变更把飞书联系人管理的单独整页入口从原有处理改为主页右侧属性页与保留的独立入口，目的是让联系人管理与既有管理页导航方式一致且不丢当前会话。涉及Console 共享表单和页签生命周期模块，不影响确认码、授权及撤销语义。

## Requirements

### Requirement: FCP-001 右侧页签和导航
Console MUST 让飞书联系人入口在主页打开与管理页相同的右侧页签，重复打开仅激活一个实例，关闭使用既有关闭机制；移动菜单选中后关闭，SHALL 保留独立页直达。

#### Scenario: FCP-S001 双引擎导航生命周期
- **WHEN** 用户从主页打开、重复打开、关闭或在窄屏菜单打开联系人
- **THEN** URL不离开Console，最多一个联系人tab，关闭移除对应pane，窄屏抽屉关闭且可操作；独立页仍可正常读取

### Requirement: FCP-002 同源表单和原权限
属性页与独立页 MUST 复用同一表单逻辑，保留生成码、已授权列表、撤销及错误处理，MUST NOT 自动重发写请求、把码放入URL/持久存储或改变API授权。

#### Scenario: FCP-S002 操作及失败
- **WHEN** 在两种入口生成码、查看联系人、撤销，随后API失败
- **THEN** 请求仍只含原agent/bot或grant字段，结果显示一致，失败不显示旧码；未经授权的服务响应不能被前端当成功

### Requirement: FCP-003 邻页与可达性
打开、切换或关闭联系人 MUST 保持既有五个会话iframe、src和草稿不变，SHALL 沿用管理页的移动布局及主题，不新增跨站可嵌入权限。

#### Scenario: FCP-S003 双引擎五邻页
- **WHEN** 五个会话已打开并有草稿，联系人与Agent管理、平台管理反复切换
- **THEN** 会话DOM与草稿保持，宽窄屏下联系人生成/撤销可达，关闭可返回原页签且无脚本错误
