# 临时编组菜单基线

固定基线 main `3ee430cfc`。`internal/m8/console_auth.go` 的 `renderTempGroups` 直接把 `tempGroupSnapshot` 全量渲染为左侧按钮；`tempGroupStatus` 已按 `dissolved_at` 和 `expires_at <= Date.now()` 显示解散/到期文字，但未过滤菜单。`renderTempGroupWorkspace` 单独渲染管理历史。既有 Agent 刷新每15秒带动临时编组刷新；API与权限判定由后端负责。

本能力只记录左栏显示，不覆盖 r68 已交付的外部会话隐藏、页签禁用或未来启动守卫。现有生产HTML夹具为 `view-service/console-hosted-page-fixture`；浏览器入口清单在 `tools/run-browser-regressions.py`。


## r691b归档后的当前行为

TGM-001/002已实现：解散或到期条目默认不出左栏，有效项保持；管理历史仍保留。TGM-BASE-001仅为3ee430cf历史基线描述，不是要求恢复旧菜单行为。业主对旧console-hide-dissolved-rework的现场重新验收仍单列未完成，不由本次代码与浏览器证据代替。
