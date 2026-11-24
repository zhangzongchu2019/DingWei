## Why

手机访问 DingWei Console 目前需要在浏览器中反复定位入口，且没有受控的公开离线提示。主屏入口只能复用现有登录与授权流程；任何个人响应、认证信息或业务请求都不得进入离线缓存。本变更依照冻结的 S-PWA 设计，为公开静态资源建立严格白名单，并用可审计回归确保登出、换用户后没有前一用户内容残留。

需求来源：冻结设计 `review/coder56solzzc/r64-design-20261123@73cfe6e6295e6697e11a716df0c13d1e4867788f:docs/reviews/r64-design-20261123/S-PWA.md`；组长 S-PWA-IMPL 派单（业主裁定㊿-补153、㊿-补157）。

## What Changes

- 增加固定身份与路径的 Console manifest、公开图标、受认证 `/console/` 入口及仅用于网络失败导航的公开离线说明页。
- 增加窄作用域 Service Worker，只预缓存精确版本化公开资源；私有页面、API、SSE、登录响应、带凭据或 query 的资源保持 network-only。
- 接入安装提示、受控更新和缓存清理，登录与退出继续使用现有服务端认证。
- 增加 OpenSpec、Go 与浏览器回归，包含 A/B canary、断网、更新、路由、HTTP 头及缓存内容审计。

## Capabilities

### New Capabilities
- `console-pwa`: Console 主屏入口、公开资源缓存与离线说明。

### Modified Capabilities
- 无现有业务 API 或身份授权语义变更。

## Impact

影响 `cmd/workpulse/console_routes.go`、`internal/m8` Console 页面与静态资源、`view-service` 浏览器回归及全量浏览器 runner。版本仍为 0.2.3.44；不新增数据库迁移、离线业务写队列、推送或后台同步，不部署、不推 main。图标为可追溯 DW 文字草图，品牌图待业主确认。

## 待确认假设

- 本轮仅使用无商标含义的 DW 字母与纯色背景作为临时可追溯图稿；不将其称为最终品牌标志。

## 待 PM 决策

- 无新增功能决策；最终图标品牌素材由业主确认，真机 iOS/Android 安装验收由人工完成。
