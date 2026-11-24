## Purpose

本变更把 Console 从仅浏览器定位的入口扩展为固定身份的可安装主屏入口，并增加仅公开资源的有界离线说明；涉及 Hub Console 页面、静态资源路由、Service Worker 与浏览器回归，不改变登录、身份授权、消息写入和现有 API 行为。

## ADDED Requirements

### Requirement: PWA-001 固定主屏身份与受保护入口

Hub MUST 提供无个人信息的 manifest，固定 `id`、`start_url` 与 `scope` 为 `/console/`，显示名称 DingWei；新增 `/console/` 必须复用现有认证，旧 `/console` 保持兼容，未知子路径不得退化为已认证页面。

#### Scenario: PWA-S001 登录与未登录打开
- **WHEN** 已登录或未登录用户从主屏入口打开
- **THEN** 已登录进入自己的 Console，未登录沿现有登录流程；未知 `/console/xxx` 不返回 Console 200，原 `/console` 链接仍可用。

### Requirement: PWA-002 固定图标与安装提示

Hub MUST 提供 192 PNG、512 PNG（any）、512 PNG（maskable）及 180 Apple touch icon，全部同源、可追溯且不含用户标识。安装引导 MUST 在支持时使用 `beforeinstallprompt`，iOS 显示 Safari 分享菜单指引；standalone 时隐藏，拒绝安装不影响网页使用。

#### Scenario: PWA-S002 两类浏览器的图标入口
- **WHEN** Console 登录页或工作台在 393px viewport 加载
- **THEN** manifest 图标和 apple-touch-icon 的尺寸、MIME、SHA 与资产一致；安装提示按平台能力显示，登录和发送继续可用。

### Requirement: PWA-003 Service Worker 仅缓存公开白名单

Service Worker MUST 仅缓存构建钉定的公开图标与通用离线页，且每项必须匹配精确同源路径、无 query、GET、200、MIME 和 SHA；不得缓存任何携带凭据的请求响应。API、HTML、登录/登出、SSE、个人页面与跨域请求 MUST network-only。CacheStorage 不得包含 Cookie、Authorization、登录码、canary 或业务响应。

#### Scenario: PWA-S003 登出和切换用户无私密残留
- **WHEN** A 在同一 delivery/turn 使用 API、历史及 SSE canary 后登出，随后 B 登录并检查全部 CacheStorage 内容
- **THEN** 只能发现白名单公开文件，不含 A/B canary、Cookie、登录码、消息或 API 响应；带 query 或凭据的请求不写入缓存。

### Requirement: PWA-004 离线只显示通用说明

Worker MUST 只在同源受控 HTML navigation 的网络失败时返回通用离线页；不得将 HTTP 错误、API、SSE 或失败写入替换为成功缓存，也不得排队或重放业务写请求。

#### Scenario: PWA-S004 网络失败与恢复
- **WHEN** 页面离线后发生 navigation/API 错误并恢复联网
- **THEN** navigation 只显示无身份的公开说明，API/SSE保留失败语义，恢复只重新鉴权与读取，任何发送、归档或重投都不自动重放。

### Requirement: PWA-005 用户确认后更新

Worker MUST 保持 waiting 更新，直至用户明确确认且所有同源窗口没有未提交写操作；不得自动 `skipWaiting` 或 `clients.claim`。每 15 分钟最多检查一次，controllerchange 每页最多重载一次。

#### Scenario: PWA-S005 两窗口更新
- **WHEN** V2 到达且至少一个窗口有未发送草稿
- **THEN** 页面不强制刷新或提交；拒绝更新时继续使用旧版本，所有窗口确认后才激活，激活后每页只重载一次。

### Requirement: PWA-006 回退与退役兼容

回退 MUST 保留固定 manifest 身份与静态路由兼容资源；专用退役 worker 仅删除自己前缀缓存并注销自身，不写业务数据、不改其他应用缓存。回退不得执行数据库迁移逆操作。

#### Scenario: PWA-S006 已安装版本回退
- **WHEN** V2 客户端联网后获取兼容回退或退役 worker
- **THEN** Console 与登录继续可用，自身旧缓存清空或保持当前公开兼容资源；Chromium 中其他缓存不受影响。WebKit 退役后的旁应用缓存响应内容存在引擎兼容边界（即使没有调用 `caches.delete` 也可能丢失），该现象不作为本件阻断；S006 的 WebKit 自动化格标记为“引擎边界，真机验收时复核”。离线设备仅标记待联网收敛。

### Requirement: PWA-007 登录与响应头保持安全

PWA MUST 复用既有登录、改密、飞书、时限和撤权流程；登录态、个人 HTML、API 与 SSE MUST `no-store`。SW/manifest CSP 仅允许同源来源，不得扩大脚本、连接或身份授权边界。

#### Scenario: PWA-S007 登录状态与 CSP
- **WHEN** 用户执行密码、首次改密、飞书确认、退出、过期或撤权
- **THEN** 服务端授权与普通网页一致；PWA 不持久化凭据，CSP 允许同源 worker 及 manifest 但拒绝扩大的来源，未授权响应不得被离线页覆盖。
