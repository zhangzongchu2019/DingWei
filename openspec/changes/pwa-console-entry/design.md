# 设计

固定公开资源前缀为 `/console/pwa/`，Console 主屏入口 `/console/` 继续通过 `RequireConsolePrincipal`；原 `/console` 链接保留。静态 handler 使用编译期嵌入资源和精确路由，不设置 Cookie；HTML 与 manifest 不可缓存，带 SHA 的图标及离线说明可设 immutable。Manifest 固定 `id=/console/`、`start_url=/console/`、`scope=/console/`、standalone，所有 API 仍走现有认证和绝对路径。

图标由仓内纯 Python 标准库 PNG 生成脚本绘制 DW 字样与纯色底：192、512 any、512 maskable、180 Apple touch。脚本、输出 SHA、尺寸和 maskable 安全区记录在任务交付证据。报告标注品牌图待业主确认。

Service Worker 固定在 `/console/pwa/sw.js`，作用域 `/console/`；仅安装缓存带内容 SHA 的三个公开图标和 `offline.html`，单版本不超过 6 项/2 MiB。安装预取使用 `credentials: omit`、`redirect: error`、`cache: no-store`，检查同源、无 query、状态、MIME 与 SHA；失败即删除候选缓存并使 install 失败。运行时不写 CacheStorage。公开资源之外一律直连网络；只有同源受控导航的网络 fetch reject 才回离线说明，HTTP 401/403/5xx 与 API/SSE 不转换。

缓存前缀独占 `dw-console-public-`。激活时仅删此前缀旧版本；退出流程通过受控消息清除此应用前缀，再导航回现有登录页。因为缓存内容只含公开文件，A/B 登录 canary、Cookie、API、HTML、SSE 与登录码均不应进入任何 CacheStorage。不存在个人内容缓存，也不存在业务请求重放。

正常更新不自动 `skipWaiting` 或 `clients.claim`。页面首次加载及每 15 分钟至多一次调用 `registration.update()`；新版本显示用户提示。用户确认后，当前页与同源受控窗口通过 MessageChannel 检查未提交表单/写操作，任一不安全则拒绝更新；全部确认后才向 waiting worker 发 `SKIP_WAITING`。controllerchange 每个页面最多 reload 一次。退役包沿用固定 SW URL，以专用脚本清理自身缓存并注销；回退保持旧 Hub/Console 登录行为与无迁移语义，不能撤销已离线设备上的旧 worker，等待其联网检查。

登录和 Console HTML 加 manifest/icon links 与外部脚本；仅增加同源 manifest/worker 所需 CSP directive，不扩大脚本或连接来源。新静态响应声明 no-cookie 与安全头，HTML、登录和 API 响应保持 no-store。标准 handler/认证包装器不改变其授权边界。
## REWORK-1 review notes

- Update safety is aggregated by the Console top-level document across every descendant iframe. Inaccessible, not-yet-monitored, or cross-origin frames reject activation; same-origin frame drafts and pending fetch/XHR writes are inspected.
- PWA controls are fixed-position and out of the Console body grid flow.
- The exact legacy `/console` document path may send same-origin cleanup/version messages. The service-worker scope remains `/console/`; other paths remain rejected.
- WebKit's retired-worker behavior may discard another application's cache response even with no `caches.delete` call. This is an engine compatibility boundary, not a PWA-003 cache-write behavior; the WebKit PWA-S006 cell is “engine boundary, recheck at real-device acceptance.”

## REWORK-2 review notes

- Console PWA controls are placed in the existing `.console-toprow` toolbar and remain in normal flow; they no longer use fixed positioning over the renderer interaction area. The fixed-position fallback applies only to pages without that toolbar.
- Renderer documents call the parent-provided frame monitor from an inline `<head>` bootstrap before renderer scripts run. A frame with no current, ready monitor makes update activation fail closed.
- An accepted `sendBeacon` remains pending because browser acceptance does not prove server completion. It clears only when its document is replaced or closed; normal monitored fetch/XHR completion behavior is unchanged.
- The WebKit iframe contract waits for the expected renderer-frame URL, complete document state, and draft element rather than accepting initial `about:blank` as complete. Business assertions are unchanged.
