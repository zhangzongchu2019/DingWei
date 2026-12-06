# Context

原toolbarMarker依赖tabs之后立即闭合工具栏并进入panes。积压面板插入后邻接条件不成立，PWA控件被附加到页面末尾，失去工具栏布局。

# Decisions

- BCP-001只绑定稳定tabs自身并紧随插入控件，保留其工具栏class；不要求后续兄弟节点紧邻。
- 用真实consolePageHTML测试控件位置、唯一性以及积压面板/panes顺序，防止合成简化页面漏检。
- 保留没有tabs的通用页面兜底；不更改CSS或业务接口。
