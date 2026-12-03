package m8

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	dwversion "github.com/zhangzongchu2019/dingwei/internal/version"
)

const consoleSessionCookie = "dw_console_session"

const (
	// D1-b(组长 2026-09-18 裁,已报业主):滑动续期必须有绝对上限。
	// 『一直打开就不用重登』**不等于**『永远不用重登』——
	// 没有上限意味着一个被窃的 cookie 永久有效。
	consoleSessionAbsoluteTTL = 30 * 24 * time.Hour
	// 剩余不足一半才续:每会话最多每 consoleSessionTTL/2 写一次库,与开了几个标签页无关。
	consoleSessionRenewBelow = consoleSessionTTL / 2
	// 再加一道进程内节流,防同一瞬间多个标签页同时触发。
	consoleSessionTouchMin = time.Minute
)

// newConsoleSessionCookie 是【唯一】构造 console 会话 cookie 的地方。
//
// 🔴 登录与续期必须共用它。组长把这一条定为硬闸,理由照抄:
// 只延后 DB 里的 expires_at 是不够的 —— cookie 的 MaxAge 在登录那一刻写死,
// 到点浏览器自己就把它删了,服务端再宽松也收不到凭据。
// 而属性只要有一处不同就是一次**静默降级**:漏一个 Secure 不会让任何测试变红,
// 只会让 cookie 允许明文发送。共用一个构造器 ⇒ 属性不一致在结构上不可能发生。
func newConsoleSessionCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     consoleSessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(consoleSessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

func (h *Hub) now() time.Time {
	if h.NowFunc != nil {
		return h.NowFunc()
	}
	return time.Now()
}

// consoleTouchAllowed 是写放大闸:同一会话 consoleSessionTouchMin 内只放行一次落库。
func (h *Hub) consoleTouchAllowed(sessionID string, now time.Time) bool {
	h.consoleTouchMu.Lock()
	defer h.consoleTouchMu.Unlock()
	if last, ok := h.consoleTouched[sessionID]; ok && now.Sub(last) < consoleSessionTouchMin {
		return false
	}
	if h.consoleTouched == nil {
		// New() 里已初始化;这里只兜零值 Hub(测试直接构造)的情况。
		h.consoleTouched = make(map[string]time.Time)
	}
	h.consoleTouched[sessionID] = now
	return true
}

// renewConsoleSession 实现业主第 7 条:页面一直开着就不必到期重走飞书登录。
//
// 之所以不需要前端配合:console 页每 15s 打一次 /api/console/agents、
// 每个 view 页每 5s 打一次 /view/{s}/status,两者都经 authenticateConsole。
// 页面开着 ⇒ 服务端每几秒就见它一次 ⇒ 在这里续,就等于「开着即续」。
//
// D1-c(组长裁):**不要求「真人活动」**,页面在轮询即可 —— 业主原话就是『只要一直打开』。
func (h *Hub) renewConsoleSession(r *http.Request, w http.ResponseWriter, repo consoleAuthRepository, session *model.ConsoleSession, rawToken string, now time.Time) {
	if session.CreatedAt.IsZero() {
		// 算不出绝对上限就不续(fail-closed):宁可让用户重登,
		// 也不能让一个上限未知的会话被无限延长。
		return
	}
	if session.ExpiresAt.Sub(now) >= consoleSessionRenewBelow {
		return
	}
	newExpiry := now.Add(consoleSessionTTL)
	if cap := session.CreatedAt.Add(consoleSessionAbsoluteTTL); newExpiry.After(cap) {
		newExpiry = cap
	}
	if !newExpiry.After(session.ExpiresAt) {
		// 已经贴到 30 天绝对上限:不再延长,到点按原样过期。
		return
	}
	if !h.consoleTouchAllowed(session.ID, now) {
		return
	}
	if err := repo.TouchConsoleSession(r.Context(), session.ID, newExpiry, now); err != nil {
		// 续期失败不影响本次请求:凭据此刻仍然有效,下一次轮询还会再试。
		return
	}
	session.ExpiresAt = newExpiry
	// 🔴 DB 与 cookie 必须一起延 —— 只延一边就会「服务端明明是对的」却仍在第 12 小时失败。
	http.SetCookie(w, newConsoleSessionCookie(rawToken))
}

type consoleAuthRepository interface {
	ResolveConsoleSession(context.Context, string, time.Time) (*model.ConsoleSession, error)
	TouchConsoleSession(context.Context, string, time.Time, time.Time) error
	ResolveGrantedConsoleAgent(context.Context, string, string, string) (*model.ConsoleAgent, error)
	ListConsoleAgents(context.Context, string) ([]model.ConsoleAgent, error)
	RotateConsolePageCapability(context.Context, model.ConsolePageCapability, string, string, time.Time) error
	RevokeConsolePageCapability(context.Context, string, string, string, string, string, time.Time) (bool, error)
	ResolveConsolePageCapability(context.Context, string, string, string, time.Time) (*model.ConsolePageCapability, error)
}

type consolePrincipalContextKey struct{}
type consoleAgentContextKey struct{}
type consoleSessionContextKey struct{}

func hashConsoleToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type ConsoleAuthMode struct{ enabled bool }

func (m ConsoleAuthMode) Enabled() bool    { return m.enabled }
func ConsoleAuthDisabled() ConsoleAuthMode { return ConsoleAuthMode{} }

func ParseConsoleAuthEnabled(raw string) (ConsoleAuthMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "y", "on":
		return ConsoleAuthMode{enabled: true}, nil
	case "", "0", "false", "no", "n", "off":
		return ConsoleAuthMode{}, nil
	default:
		return ConsoleAuthMode{}, fmt.Errorf("invalid WP_CONSOLE_AUTH_ENABLED value %q", raw)
	}
}

func randomConsoleToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (h *Hub) authenticateConsole(w http.ResponseWriter, r *http.Request) (consoleAuthRepository, *model.ConsoleSession, bool) {
	repo, ok := h.Repo.(consoleAuthRepository)
	if !ok {
		http.Error(w, "console auth unavailable", http.StatusServiceUnavailable)
		return nil, nil, false
	}
	cookie, err := r.Cookie(consoleSessionCookie)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return nil, nil, false
	}
	now := h.now()
	session, err := repo.ResolveConsoleSession(r.Context(), hashConsoleToken(cookie.Value), now)
	if err != nil {
		http.Error(w, "console auth unavailable", http.StatusServiceUnavailable)
		return nil, nil, false
	}
	if session == nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return nil, nil, false
	}
	h.renewConsoleSession(r, w, repo, session, cookie.Value, now)
	return repo, session, true
}

func (h *Hub) RequireConsolePrincipal(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.Onboarding != nil {
			// 新平台：按 N3 会话认人（newplat_view.go newPlatformPrincipal）。
			// 认人后同步垫片（R-V2-SPEC-TASK-SHIM-IMPL）：放入 principal 与投影会话（文件归档 C15、推论辅助、capability 用）。
			if userLC, ok := h.newPlatformPrincipal(w, r); ok {
				if r2, ok := h.newPlatformConsoleContext(w, r, userLC); ok {
					next(w, r2)
				}
			}
			return
		}
		// 🔴 2026-09-15 修：开关关闭时【拒绝】，不再放行。
		//
		// 原来是 next(w, r) 直接放行，且**不设 principal 的 context 值** ——
		// 实测后果（本地试跑，非推理）：
		//   WP_CONSOLE_AUTH_ENABLED=false 时
		//     GET /console            ⇒ HTTP 200，**未登录即可拿到页面**
		//     GET /api/console/agents ⇒ **panic**（interface conversion: nil, not string），连接被关
		//     连打 5 次 ⇒ 累计 6 次 panic（服务不整体崩，但任何人无需凭据即可触发）
		//
		// ⚠️ 而「开关关闭」是【部署代码后、打开开关前】的必经状态，
		//    也是启用单写明的【回滚状态】 ⇒ 这个洞正好落在最该安全的那一格上。
		//
		// 为什么是拒绝而不是修 handler 了事：**控制台端点在开关关闭时没有任何合法用途**，
		// 放行既不服务任何人、又制造暴露面。404 而非 401：不泄露「这里有个控制台」。
		//
		// 🔴 本守卫**只**用于 /console 与 /api/console/agents（已逐条核过路由表）；
		//    **RequireConsoleAgent 不做同样改动** —— 它还包着 /view/{s} 与 /ws/view/{s}，
		//    而那条路径正是关掉开关后要回落的**旧飞书解锁通路**，改成拒绝会打断回滚。
		if !h.consoleAuthEnabled {
			http.NotFound(w, r)
			return
		}
		_, session, ok := h.authenticateConsole(w, r)
		if !ok {
			return
		}
		ctx := context.WithValue(r.Context(), consolePrincipalContextKey{}, session.PrincipalID)
		ctx = context.WithValue(ctx, consoleSessionContextKey{}, *session)
		next(w, r.WithContext(ctx))
	}
}

// RequireConsoleAgent protects every public view surface when unified auth is
// enabled. Authorization is derived only from the explicit principal grant;
// key_id and session_name are returned after authorization as runtime targets.
func (h *Hub) RequireConsoleAgent(permission string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.Onboarding != nil {
			// 新平台：路径段是 full_name，按新平台会话＋归属用户授权（newplat_view.go）。
			if h.newPlatformViewAuth(w, r) {
				if permission == "view" && strings.TrimSuffix(r.URL.Path, "/") == "/view/"+strings.TrimSpace(r.PathValue("sessionName")) {
					h.grantNewPlatformViewServiceInput(r.Context(), r.PathValue("sessionName"))
				}
				next(w, r)
			}
			return
		}
		if !h.consoleAuthEnabled {
			next(w, r)
			return
		}
		repo, session, ok := h.authenticateConsole(w, r)
		if !ok {
			return
		}
		sessionName := strings.TrimSpace(r.PathValue("sessionName"))
		agent, err := repo.ResolveGrantedConsoleAgent(r.Context(), session.PrincipalID, sessionName, permission)
		if err != nil {
			http.Error(w, "console auth unavailable", http.StatusServiceUnavailable)
			return
		}
		if agent == nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		ctx := context.WithValue(r.Context(), consolePrincipalContextKey{}, session.PrincipalID)
		ctx = context.WithValue(ctx, consoleSessionContextKey{}, *session)
		ctx = context.WithValue(ctx, consoleAgentContextKey{}, *agent)
		next(w, r.WithContext(ctx))
	}
}

// RequireConsoleAgentWithSession is the Console-agent guard for operations
// whose durable transaction also validates the projected Console session.
// In new-platform mode the owner is established from the N3 cookie and
// full_name route, then that same authenticated session is projected before
// the handler runs. No owner/session value is accepted from request data.
func (h *Hub) RequireConsoleAgentWithSession(permission string, next http.HandlerFunc) http.HandlerFunc {
	if h.Onboarding == nil {
		return h.RequireConsoleAgent(permission, next)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if !h.newPlatformViewAuth(w, r) {
			return
		}
		session, ok := h.newPlatformSessionProjection(w, r)
		if !ok || session == nil || session.PrincipalID == "" {
			newPlatformDeny(w, r, false)
			return
		}
		if err := h.syncNewPlatformUser(r.Context(), session.PrincipalID, session); err != nil {
			http.Error(w, "console auth unavailable", http.StatusServiceUnavailable)
			return
		}
		ctx := context.WithValue(r.Context(), consolePrincipalContextKey{}, session.PrincipalID)
		ctx = context.WithValue(ctx, consoleSessionContextKey{}, *session)
		next(w, r.WithContext(ctx))
	}
}

func (h *Hub) HandleConsolePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	setConsolePWAHeaders(w)
	page := strings.NewReplacer(
		"{{FEATURE_NEWPLAT_NAME_CHECK}}", strconv.FormatBool(h.Identity != nil),
		"{{FEATURE_TEMP_GROUPS}}", strconv.FormatBool(h.TempGroups != nil),
	).Replace(renderConsolePage(dwversion.Version, dwversion.Commit, h.consoleHostedPageAllowed(r)))
	if h.Identity != nil && h.Onboarding != nil {
		page = strings.Replace(page, "<div id=navFoot>", "<div id=navFoot><a id=feishuAccountLink href=/console/account/feishu style=\"display:block;min-height:44px;line-height:44px\">飞书账号资料</a>", 1)
	}
	if h.DefaultRules != nil {
		page = strings.Replace(page, "<div id=navFoot>", "<div id=navFoot><a id=defaultRulesLink href=/console/default-rules target=_blank rel=noopener style=\"display:block;min-height:44px;line-height:44px\">默认规则版本</a>", 1)
	}
	if h.consoleMux != nil {
		page = strings.Replace(page, "const CONSOLE_MUX_ENABLED = false;", "const CONSOLE_MUX_ENABLED = true;", 1)
		if subAgentFeatureEnabled() {
			page = strings.Replace(page, "const SUB_AGENT_TREE_ENABLED = false;", "const SUB_AGENT_TREE_ENABLED = true;", 1)
		}
		page += "<script>" + consoleMuxBrokerJS + "</script>"
	}
	if h.Onboarding != nil {
		page += "<script>" + consoleHelperUpdatesJS + "</script>"
	}
	// Both entry points mount the same owner-scoped contact form; no iframe permission change.
	page += "<template id=feishuContactsTemplate>" + feishuContactsFormHTML + "</template><script>" + feishuContactsJS + "</script>"
	page = addConsolePWAMetadata(page)
	fmt.Fprint(w, page)
}

// SetConsoleHostedPageEnabled receives the result of the server-side hosted assembly step.
// The browser never probes an endpoint to guess whether the feature exists.
func (h *Hub) SetConsoleHostedPageEnabled(enabled bool) { h.consoleHostedEnabled = enabled }

// Startup only, after policy storage and management routes are verified.
func (h *Hub) SetConsoleConsentTargetsTenant(tenant string) { h.consoleConsentTenant = tenant }

// SetConsoleHostedAccessCheck is installed from the same startup policy/session
// resolver as the hosted HTTP fence. A missing check is always closed.
func (h *Hub) SetConsoleHostedAccessCheck(check func(*http.Request) bool) {
	h.consoleHostedAccess = check
}

func (h *Hub) consoleHostedPageAllowed(r *http.Request) bool {
	return h.consoleHostedEnabled && h.consoleHostedAccess != nil && h.consoleHostedAccess(r)
}

// renderConsolePage 把版本号在【服务端】填进页面。
//
// 🔴 为什么必须服务端渲染、且模板里不许出现版本号字面量:
//
//	这一行的全部用处是回答业主那句「我屏幕上这份是哪一版」。若把版本号硬编码进前端字符串,
//	那么"页面是旧的"时【版本号也是旧的】—— 它会跟着旧页面一起骗人,等于没做。
//	守住这一点的是 TestConsolePageSourceCarriesNoVersionLiteral:模板里出现当前版本号即红。
//
// 🔴 为什么连 commit 一起显示(比业主原话多半步,理由在 internal/version/version.go 里已有实测):
//
//	0.2.0.7 发版锚 e741db4b 上线后,现网自报 version=0.2.0.5 commit=e741db4… ——
//	**commit 是新的、version 是旧的**。同理,同一版本号可以部署两次(修缺陷不抬号),
//	那时只看版本号【分辨不出新旧两份制品】,而这正是本次要消灭的那类来回。
//	commit 未注入时按 version.go 的既有口径只显版本号:宁可不显示,也不显示一个可能是错的来源。
func renderConsolePage(appVersion, commit string, hostedEnabled bool) string {
	text := appVersion
	if commit != "" && commit != "unknown" {
		short := commit
		if len(short) > 7 {
			short = short[:7]
		}
		text = appVersion + " · " + short
	}
	return strings.NewReplacer(
		"{{CONSOLE_VERSION_TEXT}}", htmlAttrEscape(text),
		"{{CONSOLE_VERSION}}", htmlAttrEscape(appVersion),
		"{{CONSOLE_COMMIT}}", htmlAttrEscape(commit),
		"{{FEATURE_HOSTED}}", strconv.FormatBool(hostedEnabled),
	).Replace(consolePageHTML)
}

// htmlAttrEscape:版本号与 commit 都来自构建期注入(-ldflags -X),不是用户输入,
// 但注入值仍是【外部字符串】,原样拼进 HTML 属性属于无谓的口子,故统一转义。
func htmlAttrEscape(v string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;").Replace(v)
}

// consolePageHTML 业主 2026-09-16 定:右侧改为**多 tab**,每点一个 Agent 增加一个属性页。
//
// 🔴 关键设计:切换 tab 用**显示/隐藏**,**不换 iframe 的 src**。
//
//	换 src 会把上一个 Agent 的页面整个销毁 —— 那正是业主此前每次切 Agent 都要重新加载的原因。
//
// 🔴 上限 8(业主定)。为什么必须有上限:每个 view 页是一条 **SSE 长连接**,
//
//	而浏览器对同一源的 **HTTP/1.1 并发连接上限是 6**(HTTP/2 多路复用后才不适用)。
//	⇒ **无上限时,第 7 个 tab 会直接卡住,且表现为「页面一直转圈」而非报错** —— 又一种没有声音的失败。
const consolePageHTML = `<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>DingWei Agent Console</title>
<style>
:root{--row-alt:#e9eef5}body{margin:0;display:grid;grid-template-columns:240px 1fr;height:100vh;font:14px sans-serif}
[hidden]{display:none!important}
#receiverBacklogPanel{padding:6px 12px;background:#eef4fb;color:#234;font-size:13px;overflow-wrap:anywhere}#receiverBacklogPanel[data-level=notice]{background:#fff4d3}#receiverBacklogPanel[data-level=alert]{background:#ffe1df;color:#91241d}
nav{overflow:auto;border-right:1px solid #ddd;padding:10px;display:flex;flex-direction:column}nav>*{flex:none}
/* 退出贴左栏底:列表短时 margin-top:auto 把它推到底,列表长时 sticky 让它不随列表滚走;它在流里排在列表之后,滚到底也不会盖住最后一项 */
#navFoot{margin-top:auto;position:sticky;bottom:0;background:#fff;border-top:1px solid #ddd;padding:8px 0 2px}
nav button{display:block;width:100%;margin:3px 0;text-align:left;padding:4px 6px}
#platform-items a{display:block;padding:4px 6px;margin:3px 0;border:1px solid #ddd;border-radius:4px;color:#174f8a;text-decoration:none}
#platform-actions{display:flex;flex-wrap:wrap;gap:4px;margin:6px 0 12px}
#platform-actions button{width:auto;margin:0;font-size:12px}
main{display:flex;flex-direction:column;min-width:0}
#tabs{display:flex;flex-wrap:wrap;gap:4px;border-bottom:1px solid #ddd;padding:6px;min-height:28px}
#tabs .tab{display:inline-flex;align-items:center;gap:6px;border:1px solid #ccc;border-radius:4px;
  padding:3px 8px;cursor:pointer;background:#f7f7f7;max-width:200px}
#tabs .tab.on{background:#fff;border-color:#4a90d9;font-weight:600}
#tabs .tab.offline{opacity:.5}
#agents-stale{color:#8a5a00;font-size:12px;margin:0 0 4px}
#a button.agent-stale{opacity:.6;border-style:dashed}
#tabs .tab .x{color:#999;font-weight:400}
#tabs .tab .x:hover{color:#c00}
#tabs .tab .tab-state{color:#9d1b1b;font-size:11px;font-weight:400}
#panes{flex:1;position:relative;min-height:0}
#panes iframe{position:absolute;inset:0;width:100%;height:100%;border:0}
.view-startup-notice{position:absolute;inset:0;z-index:3;align-items:center;justify-content:center;flex-direction:column;gap:12px;padding:24px;background:#fff;color:#222;text-align:center}.view-startup-notice[hidden]{display:none}.view-startup-notice button{min-height:40px;padding:6px 16px}
.agent-offline-reason{position:absolute;inset:0;z-index:2;align-items:center;justify-content:center;background:var(--bg);color:#9d1b1b;font-weight:600}
.group-workspace{position:absolute;inset:0;overflow:auto;padding:16px;background:inherit}
.feishu-contact-workspace article,.feishu-contact-workspace pre{padding:12px;border:1px solid #8893a0;border-radius:4px;overflow-wrap:anywhere;white-space:pre-wrap}
.group-workspace label{display:block;margin:8px 0}.group-workspace input,.group-workspace select{min-width:320px;padding:5px}
.group-workspace select{max-width:100%}.group-workspace input[type=checkbox]{min-width:0}.group-workspace [role=status]{overflow-wrap:anywhere}.group-workspace button{margin:4px;padding:5px 9px}.enroll-editor{border:1px solid #ccd;border-radius:6px;padding:10px;margin:8px 0}#hostedMask{position:fixed;inset:0;background:rgba(0,0,0,.45);display:flex;align-items:center;justify-content:center;z-index:50}#hostedMask[hidden]{display:none}.hosted-mask-box{background:#fff;color:#222;border-radius:8px;padding:18px 24px;min-width:300px}html[data-theme="dark"] .hosted-mask-box{background:#222;color:#eee}.hosted-stage{margin:6px 0}.hosted-stage[data-state="done"]{color:#1a7f37}.hosted-stage[data-state="current"]{font-weight:bold}.hosted-stage[data-state="failed"]{color:#9d1b1b;font-weight:bold}.hosted-stage[data-state="todo"]{opacity:.55}html[data-theme="dark"] .enroll-editor{border-color:#445}.agent-group{border:1px solid #ddd;border-radius:6px;padding:10px;margin:8px 0}
.group-toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}.group-toolbar h3{margin:8px 0}.group-toolbar button{white-space:nowrap}.console-table-scroll{max-width:100%;overflow-x:auto}.group-table{width:auto;table-layout:auto;border-collapse:collapse}#adminUsersTable{table-layout:auto}#quotaTable{table-layout:auto}#quotaTable td{vertical-align:top}.quota-limit{width:5.5em}.quota-note{font-size:12px;opacity:.85}#adminUsersTable th:nth-child(n+4),#adminUsersTable td:nth-child(n+4){white-space:nowrap}.group-table th,.group-table td{padding:7px;border-bottom:1px solid #ddd;text-align:left}.group-table tbody tr:nth-child(even){background:var(--row-alt)}.group-table th{white-space:nowrap}.group-table td:last-child{white-space:nowrap;min-width:7em}.group-table button{white-space:nowrap}.group-table .table-name{max-width:clamp(12rem,25vw,24rem);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.group-table .table-short{white-space:nowrap}.group-row{cursor:pointer}.group-member-row{display:flex;align-items:center;gap:18px;max-width:520px;min-height:34px}.group-member-remove{visibility:hidden}.group-member-row:hover .group-member-remove,.group-member-row:focus-within .group-member-remove{visibility:visible}
.agent-tree-group{margin:5px 0}.agent-tree-group-label{display:block;font-weight:700;padding:4px 6px}.agent-tree-members{padding-left:10px}.agent-tree-agent{width:100%;text-align:left}
.group-row .group-pick{margin-right:auto}.group-feedback{min-height:1.2em;color:#9d1b1b}.group-block{border-radius:7px;padding:12px;margin:10px 0}.group-block-list{background:#f4f7fb}.group-block-detail{background:#f8f5ff}.group-block-add{background:#eef8f1}
#hint{padding:10px;color:#888}
/* 🔴 版本角标(业主 2026-09-24 批「版本号显示 ---- 可以」)。
   立项实证:业主连报五条「改动没生效」,全部源于【他那个页面是部署之前打开的】——
   /console 虽是 no-store,但 no-store 只在【重新请求时】才起作用,旧标签页不会自己去问。
   业主此前没有任何办法判断「我屏幕上这份是哪一版」,组长也只能对新旧制品跑 strings 对照。
   🔴 pointer-events:none 是硬要求:角标永不吞点击 ⇒ 结构上不可能遮挡内容(不靠位置侥幸)。 */
#app-version{position:fixed;right:6px;bottom:4px;z-index:5;pointer-events:none;
  font-size:11px;line-height:1.4;color:#8a8a8a;font-family:ui-monospace,SFMono-Regular,Menlo,monospace}
html[data-theme="dark"] #app-version{color:#7c8896}
/* 🔴 日夜主题(0.2.1.7):暗色**只在** [data-theme=dark] 下覆盖,浅色声明一条没改
      ⇒ 业主看惯的浅色观感零变化(git diff 可自证:上面那些规则原样未动)。
      🔵 外壳必须跟着暗:否则"面板是夜里、左栏和 tab 条是白天"的花脸,正是本版要消灭的。
      色值取自 renderer 的 [data-theme=dark] 变量集(renderer-canary-sse.html:26-42),两处观感一致。 */
html[data-theme="dark"]{color-scheme:dark;--row-alt:#242a31}
html[data-theme="dark"] body{background:#111316;color:#eef2f6}
html[data-theme="dark"] .view-startup-notice{background:#111316;color:#eef2f6}
html[data-theme="dark"] nav{border-right-color:#38414c}
html[data-theme="dark"] #navFoot{background:#111316;border-top-color:#38414c}
html[data-theme="dark"] nav button{background:#1b1f24;color:#eef2f6;border:1px solid #38414c}
html[data-theme="dark"] nav button:disabled{color:#a8b0bb}
html[data-theme="dark"] #platform-items a{background:#1b1f24;border-color:#38414c;color:#6cb6ff}
html[data-theme="dark"] #platform-actions button{background:#1b1f24;color:#eef2f6;border:1px solid #38414c}
html[data-theme="dark"] #tabs{border-bottom-color:#38414c}
html[data-theme="dark"] #tabs .tab{background:#1b1f24;border-color:#38414c;color:#eef2f6}
html[data-theme="dark"] #tabs .tab.on{background:#242a31;border-color:#6cb6ff}
html[data-theme="dark"] #tabs .tab .x{color:#a8b0bb}
html[data-theme="dark"] #tabs .tab .x:hover{color:#ffb4a9}
html[data-theme="dark"] #hint{color:#a8b0bb}
html[data-theme="dark"] details,html[data-theme="dark"] summary{color:#a8b0bb}
html[data-theme="dark"] .group-block-list{background:#1b2530}html[data-theme="dark"] .group-block-detail{background:#252033}html[data-theme="dark"] .group-block-add{background:#182a22}
/* 🔴 nav button 那条是 display:block;width:100% ⇒ 不覆盖的话 ◐ 会变成一整条横杠 */
#themeBtn{display:inline-block;width:auto;margin:0;padding:2px 8px;flex:0 0 auto;font-size:13px;line-height:1.5}
/* S-R62-MOBILE（业主：PC 版到手机上难操作难阅读）：窄屏（≤768px）菜单改可折叠抽屉、
   标签页横向可滚、正文不横向溢出、点击目标≥40px。全部窄屏规则都在媒体查询内；
   新增的抽屉按钮与遮罩在 PC 上 display:none ⇒ PC 视口外观零变化（浅色声明一条未动）。 */
#navToggle{display:none}
#navClose{display:none}
.console-toprow{display:flex;align-items:center;min-width:0;gap:4px}
#tabs{flex:1;min-width:0}
#navMask{display:none}
@media(max-width:768px){
html,body{height:100%;overflow:hidden;overscroll-behavior:none}
body{grid-template-columns:1fr;position:fixed;top:var(--mobile-vv-top,0px);width:100%;height:var(--mobile-vv-height,100dvh)}
main{min-height:0;overflow:hidden}
.console-toprow{display:flex;align-items:center;min-width:0;flex:none;gap:2px;border-bottom:1px solid #ddd}
.console-toprow #tabs{flex:1;min-width:0;border-bottom:0;padding:3px;min-height:0}
#themeBtn{display:none!important}
nav{position:fixed;left:0;top:0;bottom:0;box-sizing:border-box;width:min(300px,80vw);z-index:40;background:#fff;
  transform:translateX(-105%);transition:transform .2s ease;box-shadow:2px 0 12px rgba(0,0,0,.18)}
nav.open{transform:none}
#navClose{display:block;align-self:flex-end;width:auto;min-width:40px;min-height:40px}
html[data-theme="dark"] nav{background:#111316}
#navMask{display:block;position:fixed;inset:0;z-index:30;background:rgba(0,0,0,.35)}
#navToggle{display:inline-flex;align-items:center;gap:6px;min-height:40px;min-width:40px;padding:6px 12px;margin:6px;font-size:15px}
#tabs{flex-wrap:nowrap;overflow-x:auto;-webkit-overflow-scrolling:touch}
#tabs .tab{flex:0 0 auto;min-height:40px;max-width:60vw}
#tabs .tab .x{display:inline-flex;align-items:center;justify-content:center;min-width:40px;min-height:40px;margin:-10px -8px -10px 0}
nav button{min-height:40px}
#platform-items a{min-height:40px;display:flex;align-items:center}
#themeBtn,#agentNavMode{min-height:40px;min-width:40px}
.group-workspace input,.group-workspace select{min-width:0;max-width:100%}
.group-workspace{padding:12px}
.group-workspace button{min-height:40px}

/* S-MOBILE-2: transparent 40px hit boxes around inset visual controls. */
nav{padding:5px}
input,select,textarea{font-size:16px}
nav label{display:block;min-height:40px}
#agents-row,#platform h3{margin:2px 0 4px!important}
#agents-stale{margin-bottom:2px}
#platform-actions{gap:2px;margin:3px 0 6px}#platform-actions:empty{margin:0}
#navToggle{margin:3px;padding:3px 6px}
nav button,#platform-items a{margin:1.5px 0;padding:2px 3px}
#hint{padding:5px}
.agent-tree-group{margin:2.5px 0}.agent-tree-group-label{padding:2px 3px}.agent-tree-members{padding-left:5px}
.group-workspace{padding:6px}.group-workspace input,.group-workspace select{padding:2.5px}.group-workspace label{min-height:40px;margin:4px 0}
.group-toolbar{gap:6px}.group-toolbar h3{margin:4px 0}
.group-block{padding:6px;margin:5px 0}.group-table th,.group-table td{padding:3.5px}
.group-feedback:empty{min-height:0}
#navToggle,nav button,#platform-items a,#tabs .tab,.group-workspace button{position:relative;isolation:isolate;box-sizing:border-box;min-height:40px;min-width:40px;background:transparent;border-color:transparent}
#navToggle::before,nav button::before,#platform-items a::before,#tabs .tab::before,.group-workspace button::before{content:'';position:absolute;inset:7px 0;z-index:-1;background:#f7f7f7;border:1px solid #ccc;border-radius:4px}
#tabs .tab.on{background:transparent;border-color:transparent}
#tabs .tab.on::before{background:#fff;border-color:#4a90d9}
#a button.agent-stale::before{border-style:dashed}
html[data-theme="dark"] nav button,html[data-theme="dark"] #platform-items a,html[data-theme="dark"] #tabs .tab,html[data-theme="dark"] #tabs .tab.on{background:transparent;border-color:transparent}
html[data-theme="dark"] #navToggle::before,html[data-theme="dark"] nav button::before,html[data-theme="dark"] #platform-items a::before,html[data-theme="dark"] #tabs .tab::before,html[data-theme="dark"] .group-workspace button::before{background:#1b1f24;border-color:#38414c}
html[data-theme="dark"] #tabs .tab.on::before{background:#242a31;border-color:#6cb6ff}
}
</style>
<div id=navMask hidden></div>
<nav aria-label="主菜单"><button id=navClose type=button aria-label="关闭菜单">关闭 ×</button><section id=platform><div style="display:flex;align-items:center;justify-content:space-between"><h3 style="margin:4px 0 8px">Work platform</h3><span><button id=bindFeishuBtn type=button>绑定飞书</button><span id=feishuBoundNote hidden style="font-size:12px;color:#666">飞书已绑定</span></span></div><section id=bindFeishuForm hidden style="border:1px solid #ccd;border-radius:6px;padding:6px 8px;margin:6px 0"><label>为确认是你本人，请输入当前口令 <input id=bindFeishuPw type=password autocomplete=current-password></label> <button id=bindFeishuGo type=button>获取绑定码</button></section><section id=bindFeishuBox hidden style="border:1px solid #ccd;border-radius:6px;padding:6px 8px;margin:6px 0"><div>在飞书里向机器人发送：<code id=bindFeishuCmd></code> <button id=bindFeishuCopy type=button>复制</button><span id=bindFeishuCopyFb class=group-feedback></span></div><div id=bindFeishuExpiry style="font-size:12px;color:#666"></div><button id=bindFeishuDone type=button>完成,关闭</button></section><div id=bindFeishuStatus class=group-feedback role=status></div><div id=platform-status role=status></div><button id=retryPlatform type=button hidden>重试</button><div id=platform-items></div><div id=platform-actions></div></section><div id=agents-row style="display:flex;align-items:center;justify-content:space-between;margin:4px 0 8px"><h3 id=agents style="margin:0">Agents</h3><span><button id=agentNavMode type=button title="切换编组树/纯 Agent 列表">列表</button><button id=themeBtn type=button title="切换黑夜/白天（整个控制台）" aria-label="切换黑夜或白天主题">◐</button></span></div><div id=agents-status role=status></div><button id=retryAgents type=button hidden>重试</button><div id=agents-stale role=status hidden></div><div id=a></div><section id=tempGroups data-enabled="{{FEATURE_TEMP_GROUPS}}" hidden><h3>与我相关的临时编组</h3><div id=tempGroupsList></div></section><div id=navFoot><button id=logoutBtn type=button>退出</button></div></nav>
<main><div class=console-toprow><button id=navToggle type=button aria-label="打开菜单" aria-expanded=false>☰ 菜单</button><div id=tabs></div></div><div id=receiverBacklogPanel hidden role=status></div><div id=panes><div id=hint>左栏选一个 Agent</div></div></main>
<div id=app-version data-version="{{CONSOLE_VERSION}}" data-commit="{{CONSOLE_COMMIT}}">{{CONSOLE_VERSION_TEXT}}</div>
<script>
// S-R62-MOBILE：窄屏抽屉开合（按钮开、遮罩／ESC／选中菜单项关）。PC 上按钮隐藏，此段惰性。
(function(){
  var navEl=document.querySelector('nav'),toggle=document.getElementById('navToggle'),mask=document.getElementById('navMask');
  if(!navEl||!toggle||!mask)return;
  function setNav(open){navEl.classList.toggle('open',open);mask.hidden=!open;toggle.setAttribute('aria-expanded',open?'true':'false');toggle.setAttribute('aria-label',open?'关闭菜单':'打开菜单');}
  toggle.onclick=function(){setNav(!navEl.classList.contains('open'));};
  mask.onclick=function(){setNav(false);};
  document.getElementById('navClose').onclick=function(){setNav(false);toggle.focus();};
  document.addEventListener('keydown',function(ev){if(ev.key==='Escape')setNav(false);});
  navEl.addEventListener('click',function(ev){var t=ev.target;if(t&&t.closest&&(t.closest('#platform-items a')||t.closest('#a button')||t.closest('.agent-tree-agent')))setNav(false);});
})();
</script>
<script>

// S-MOBILE-2: visualViewport follows Safari chrome and keyboard without scrolling the outer page.
(function(){
  if(typeof window==='undefined'||!window.addEventListener)return;
  var frame=null;
  function sync(){frame=null;var v=window.visualViewport;if(v&&v.scale!==1)return;var st=document.documentElement.style;st.setProperty('--mobile-vv-height',(v?v.height:window.innerHeight)+'px');st.setProperty('--mobile-vv-top',(v?v.offsetTop:0)+'px');}
  function schedule(){if(frame===null)frame=window.requestAnimationFrame(sync);}
  window.addEventListener('resize',schedule);
  if(window.visualViewport){window.visualViewport.addEventListener('resize',schedule);window.visualViewport.addEventListener('scroll',schedule);}
  sync();
})();

// 会话守卫(新平台 N3,第一期):接口回 401 {error:unauthenticated} ⇒ 回登录页;回 403 {error:must_change_password} ⇒ 登录页的改密表单。
// 旧平台的接口回的是纯文本、不是这种 JSON,所以对旧平台不起作用。window 不存在(测试把脚本抠出来在无 window 环境里求值)时跳过。
(function(){
  if(typeof window==='undefined'||typeof window.fetch!=='function')return;
  var raw=window.fetch.bind(window);
  window.fetch=async function(){
    var r=await raw.apply(null,arguments);
    if(r.status===401||r.status===403){
      try{
        var d=await r.clone().json();
        if(d&&d.error==='unauthenticated')location.assign('/console/login');
        else if(d&&d.error==='must_change_password')location.assign('/console/login#change');
      }catch(_){}
    }
    return r;
  };
})();
const CONSOLE_MUX_ENABLED = false;
const MAX_TABS = 8;   // 业主 2026-09-16 定;见上方注释:HTTP/1.1 每源 6 条长连接的硬限制
// 短名 = 三段式 <owner>-<name>-<suffix> 的中间段;取不到就原样显示(T-138,业主裁定命名归他)
function dwShortName(s){var p=String(s).split('-');return p.length===3?p[1]:s}
const tabs = new Map();   // session -> {tab, pane}
let agentSnapshot = new Map(); // session -> online;只描述左栏最新快照,不拥有 tab/pane
// ── 🔴 日夜主题:全局(整个控制台 ＋ 所有已开 pane)＋ 持久化(跨 tab、跨重启)── 0.2.1.7 ──
// 业主原话:「◐ 应该要**提出来,放在整个 Agent 列表**,而不是某一个 tab」
// ⇒ 开关的**归属**在 console(见上面 nav 里的 #themeBtn),renderer 侧只负责**接收并应用**。
//
// 传输用 BroadcastChannel(与 renderer 的 page-identity 同一手法,见其 setupPageIdentityChannel):
//   它一次覆盖两类"看不见就漏掉"的对象 ——
//   ① **隐藏的 pane**:切 tab 是 display:none,iframe **不重载**(实测:里面打的标记切完仍在)
//      ⇒ 靠"显示时刷新"永远救不到它,必须主动送过去;
//   ② **其他浏览器 tab**:同源即同频道。
// 🔴 写入方必须【自己立刻 apply】:BroadcastChannel 与 storage 事件都**不会**在写入方自己那份文档上触发
//   (已由 view-service/console-theme-global-regression.js 的 T3 用"同一个任务内就变暗"钉住)。
// 🔴 持久化用 localStorage,**不用 sessionStorage**:后者不跨 tab ⇒ 不满足业主"含持久化"
//   (闸 T4 专门有一条"新开一个 tab 必须仍是暗"的判别腿)。
// 🔵 本段全部特性探测 ＋ try/catch,不是防御性堆砌,有两个真实理由:
//   · 同一份源码会被 view-service/renderer-t145-tabs-regression.js 抽出去,放进**极简 DOM 替身**
//     (只有 createElement/getElementById;**没有** window、localStorage、documentElement、
//      querySelectorAll、addEventListener)求值 ⇒ 裸写这些名字会让那件八条**全红**,
//      而报错看起来像"tab 逻辑坏了"(错误消息指错方向)。
//   · 隐私模式下取用 localStorage **即抛**;那不该让控制台白屏。
var DW_THEME_KEY='dw-theme';
var dwThemeChannel=null;
function dwThemeStore(){
  try{ return (typeof window!=='undefined'&&window.localStorage)?window.localStorage:null; }catch(_){ return null }
}
function dwThemeRead(){
  var s=dwThemeStore(); if(!s) return null;
  try{ var v=s.getItem(DW_THEME_KEY); return (v==='dark'||v==='light')?v:null; }catch(_){ return null }
}
function dwThemeWrite(v){
  var s=dwThemeStore(); if(!s) return;
  try{ if(s.getItem(DW_THEME_KEY)!==v) s.setItem(DW_THEME_KEY,v); }catch(_){ /* 存不下不影响本次会话 */ }
}
function dwThemeShell(v){
  try{
    if(typeof document==='undefined') return;
    if(document.documentElement) document.documentElement.dataset.theme=v;   // CSS 走 html[data-theme=dark]
    if(document.body) document.body.dataset.theme=v;                          // 兜底:选择器改了也还有线索
  }catch(_){}
}
function dwThemePublish(v){
  try{ if(dwThemeChannel) dwThemeChannel.postMessage({type:'theme',theme:v}); }catch(_){}
}
function dwThemeApply(v,spread){
  if(v!=='dark'&&v!=='light') return;
  dwThemeShell(v);                                  // 🔴 自己先变:等不到自己的事件
  dwThemeWrite(v);
  if(spread!==false) dwThemePublish(v);             // 收到广播时传 false ⇒ 不成回环
}
function dwThemeToggle(){
  var cur='light';
  try{ if(document.documentElement&&document.documentElement.dataset.theme==='dark') cur='dark'; }catch(_){}
  dwThemeApply(cur==='dark'?'light':'dark');
}
function dwThemeInit(){
  // 🔴 四段**各自** try/catch,不共用一个。理由不是风格:共用一个的话,
  //    频道建不起来(老浏览器 / 被策略禁掉)会**连带跳过**后面的 storage 退路
  //    ⇒ "一条路坏了 ⇒ 两条路都没了",而报错只会指向先坏的那条(错误消息指错方向)。
  try{
    var systemTheme=window.matchMedia&&window.matchMedia('(prefers-color-scheme: dark)');
    var applySystemTheme=function(){if(!dwThemeRead())dwThemeShell(systemTheme&&systemTheme.matches?'dark':'light');};
    dwThemeShell(dwThemeRead()||(systemTheme&&systemTheme.matches?'dark':'light'));
    if(systemTheme){if(systemTheme.addEventListener)systemTheme.addEventListener('change',applySystemTheme);else if(systemTheme.addListener)systemTheme.addListener(applySystemTheme);}
  }catch(_){}   // 加载时读:重载/新开 tab 都得跟得上
  try{
    if(typeof document!=='undefined'&&document.getElementById){
      var btn=document.getElementById('themeBtn');
      if(btn&&btn.addEventListener) btn.addEventListener('click',dwThemeToggle);
    }
  }catch(_){}
  try{
    if(typeof window!=='undefined'&&('BroadcastChannel' in window)&&!dwThemeChannel){
      dwThemeChannel=new BroadcastChannel(DW_THEME_KEY);
      dwThemeChannel.onmessage=function(e){
        var v=e&&e.data&&e.data.theme;
        if(v!=='dark'&&v!=='light') return;
        dwThemeApply(v,false);   // 收到广播只应用,不再广播 ⇒ 不成回环
      };
    }
  }catch(_){ dwThemeChannel=null; }
  try{
    if(typeof window!=='undefined'&&window.addEventListener){
      // 别的文档绕过频道直接写了存储(例如 renderer 侧先落盘)也要跟随
      window.addEventListener('storage',function(e){
        if(!e||e.key!==DW_THEME_KEY) return;
        if(e.newValue==='dark'||e.newValue==='light') dwThemeApply(e.newValue,false);
      });
    }
  }catch(_){}
}
function renderPlatform(platform){
 hostedNodeAdmin=platform.hosted_node_admin===true;
 agentListAdmin=platform.agent_list_admin===true;
 var nextConsentTenant=typeof platform.consent_targets_tenant==='string'?platform.consent_targets_tenant:'';
 if(nextConsentTenant!==consentTenant)clearConsentTargetsView();consentTenant=nextConsentTenant;
 if(!consentTenant){var consentCap=document.querySelector('#adminMenu button[data-capability=consent-targets]');if(consentCap)consentCap.hidden=true;var consentView=document.getElementById('adminConsentTargets');if(consentView)consentView.hidden=true;}
 var bindingEntry=document.getElementById('openSpecBindingEntry');if(bindingEntry&&!agentListAdmin)bindingEntry.remove();
 if(!agentListAdmin){clearAllAgentView();var oldCap=document.querySelector('#adminMenu button[data-capability=all-agents]');if(oldCap)oldCap.hidden=true;var oldView=document.getElementById('adminAllAgents');if(oldView)oldView.hidden=true;}
  var items=document.getElementById('platform-items'); items.replaceChildren();
  (Array.isArray(platform.items)?platform.items:[]).forEach(function(item){
    var a=document.createElement('a'); a.textContent=item.title; a.href=item.href; a.dataset.itemId=item.id;
    if(item.target) a.target=item.target;
    if(item.id==='agent-groups') a.onclick=function(ev){ev.preventDefault();openGroupWorkspace();};
    if(item.id==='platform-admin') a.onclick=function(ev){ev.preventDefault();openPlatformAdminWorkspace();};
    if(item.status==='pending') a.dataset.status='pending';
    items.append(a);
  });
  var contacts=document.createElement('a');contacts.id='feishuContactsEntry';contacts.href='#feishu-contacts';contacts.textContent='Agent 飞书联系人';
  contacts.onclick=function(ev){ev.preventDefault();openFeishuContactsWorkspace();};items.append(contacts);
  var actions=document.getElementById('platform-actions'); actions.replaceChildren(); // B1:未接线五按钮退场;服务端权限动词不动
  document.documentElement.dataset.platformRole=platform.role||'';
}
async function refreshPlatform(){
  var status=document.getElementById('platform-status'),retry=document.getElementById('retryPlatform');
  status.textContent='工作台加载中…';retry.hidden=true;
  var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},consoleFetchTimeoutMs);
  try{
    var r=await fetch('/api/console/platform',{cache:'no-store',signal:controller.signal});
    if(!r.ok){var detail=(await r.text()).trim();throw new Error('HTTP '+r.status+(detail?': '+detail:''));}
    var data=await r.json();if(!data||!Array.isArray(data.items))throw new Error('响应格式无效');
    renderPlatform(data);if(window.applyFeishuBound)window.applyFeishuBound(data.feishu_bound);status.textContent=document.getElementById('platform-items').childElementCount?'':'没有可用工作台入口';retry.hidden=true;
  }catch(err){renderPlatform({items:[],role:document.documentElement.dataset.platformRole||''});status.textContent='工作台加载失败: '+String(err&&err.name==='AbortError'?'请求超时':err&&err.message||err);retry.hidden=false;
  }finally{clearTimeout(timer);}
}
// Fixed control messages only: no resource values, credentials, or capabilities.
var dwViewRefreshActive='', dwViewRefreshGeneration=0, dwViewRefreshLastTick=Date.now();
function notifyViewRefresh(kind,resource){
  tabs.forEach(function(v,key){
    var instance=v.pane.dataset.viewRefreshInstance;if(!instance)return;
    try{v.pane.contentWindow.postMessage({protocol:'dw-view-refresh/v1',instance:instance,generation:++dwViewRefreshGeneration,kind:kind,active:key===dwViewRefreshActive&&!document.hidden,resource:resource===true},location.origin);}catch(_){}
  });
}
window.addEventListener('message',function(ev){
  var d=ev.data;if(ev.origin!==location.origin||!d||d.protocol!=='dw-view-refresh/v1'||d.type!=='ready')return;
  tabs.forEach(function(v,key){if(ev.source!==v.pane.contentWindow||!v.pane.dataset.viewRefreshInstance||d.instance!==v.pane.dataset.viewRefreshInstance)return;completeViewStartup(key,v);try{ev.source.postMessage({protocol:'dw-view-refresh/v1',instance:d.instance,generation:++dwViewRefreshGeneration,kind:'visibility',active:key===dwViewRefreshActive&&!document.hidden,resource:false},location.origin);}catch(_){}});
});
setInterval(function(){if(!document.hidden){dwViewRefreshLastTick=Date.now();notifyViewRefresh('tick',true);}},300000);
document.addEventListener('visibilitychange',function(){var due=!document.hidden&&Date.now()-dwViewRefreshLastTick>=300000;if(due)dwViewRefreshLastTick=Date.now();notifyViewRefresh('visibility',due);});
window.addEventListener('pagehide',function(){tabs.forEach(function(e){clearTimeout(e.startupTimer);});notifyViewRefresh('invalidate',false);});
window.addEventListener('pageshow',function(ev){if(ev.persisted)tabs.forEach(function(e,key){if(e.startupNotice&&!e.startupReady&&!e.startupFailed)armViewStartup(key,e);});});
var consoleMentionSession='',consoleExternalMentionPending=null;
var receiverBacklogRequest=0,receiverBacklogAbort=null,receiverBacklogTimer=0;
function clearReceiverBacklog(){receiverBacklogRequest++;if(receiverBacklogAbort)receiverBacklogAbort.abort();clearTimeout(receiverBacklogTimer);var p=document.getElementById('receiverBacklogPanel');if(p){p.hidden=true;p.textContent='';}}
function renderReceiverBacklog(){
 var p=document.getElementById('receiverBacklogPanel'),e=tabs.get(dwViewRefreshActive);if(!p)return;
 clearTimeout(receiverBacklogTimer);
 if(!e||String(dwViewRefreshActive).startsWith('__')||!e.receiverBacklog){p.hidden=true;return;}
 var data=e.receiverBacklog,b=data.value,now=performance.now(),expired=now>=data.expires,reportExpired=now>=data.httpExpires,stale=b.stale||expired;
 function n(v){return Number.isSafeInteger(v)&&v>=0?String(v):'未知';}
 var busy=stale?'接收方状态未知（未报告或已过期）':b.receiver_long_turn===true?'长回合中':b.receiver_busy===true?'正忙':b.receiver_busy===false?'空闲':'忙态未知';
 var level=reportExpired?'unknown':data.level;if(!['normal','notice','alert','unknown'].includes(level))level='unknown';
 p.dataset.level=level;p.hidden=false;
 p.textContent=(level==='alert'?'积压告警：':level==='notice'?'排队提示：':'')+'Hub排队 '+(reportExpired?'未知':n(b.hub_queued))+' 条；本地待注入 '+(stale?'未知':n(b.receiver_local_pending))+' 条；'+busy+'；已知最老等待 '+n(b.oldest_pending_age_seconds)+' 秒'+(reportExpired?'（读取已过期）':'');
 var next=Math.min(stale?Infinity:data.expires,reportExpired?Infinity:data.httpExpires);if(Number.isFinite(next))receiverBacklogTimer=setTimeout(renderReceiverBacklog,Math.max(1,next-performance.now()));
}
async function refreshReceiverBacklog(){
 var session=dwViewRefreshActive,e=tabs.get(session);if(!e||String(session).startsWith('__')){clearReceiverBacklog();return;}
 var agent=agentListSnapshot.find(function(a){return a.full_name===session;});
 if(!agent||!agent.agent_id){e.receiverBacklog=null;renderReceiverBacklog();return;}
 var expected=agent.agent_id,seq=++receiverBacklogRequest,began=performance.now(),httpStatus=0;
 if(receiverBacklogAbort)receiverBacklogAbort.abort();var controller=new AbortController();receiverBacklogAbort=controller;
 var timer=setTimeout(function(){controller.abort()},3000);
 try{
  var r=await fetch('/api/console/agents/'+encodeURIComponent(session)+'/delivery-backlog',{cache:'no-store',signal:controller.signal});
  httpStatus=r.status;if(!r.ok)throw new Error('backlog unavailable');var x=await r.json();
  if(seq!==receiverBacklogRequest||tabs.get(session)!==e)return;
  var current=agentListSnapshot.find(function(a){return a.full_name===session;});
  if(!current||current.agent_id!==expected||x.agent_id!==expected)throw new Error('backlog subject changed');
  var b=x.receiver_backlog,keys=['hub_queued','receiver_local_pending','receiver_busy','receiver_long_turn','oldest_pending_age_seconds','as_of','stale'];
  if(!b||Object.keys(b).length!==7||!keys.every(function(k){return Object.prototype.hasOwnProperty.call(b,k)})||typeof b.stale!=='boolean')throw new Error('invalid backlog');
  ['hub_queued','receiver_local_pending','oldest_pending_age_seconds'].forEach(function(k){if(b[k]!==null&&(!Number.isSafeInteger(b[k])||b[k]<0))throw new Error('invalid count')});
  ['receiver_busy','receiver_long_turn'].forEach(function(k){if(b[k]!==null&&typeof b[k]!=='boolean')throw new Error('invalid state')});
  if(b.as_of!==null&&(typeof b.as_of!=='string'||!Number.isFinite(Date.parse(b.as_of))))throw new Error('invalid sample time');
  if(!b.stale&&(b.hub_queued===null||b.receiver_local_pending===null||b.as_of===null))throw new Error('incomplete sample');
  var budget=x.receiver_backlog_valid_for_ms;if(!Number.isFinite(budget)||budget<0||budget>15000)budget=0;
  e.receiverBacklog={value:b,level:x.receiver_backlog_level,expires:began+budget,httpExpires:began+15000};renderReceiverBacklog();
 }catch(err){if(seq===receiverBacklogRequest&&tabs.get(session)===e){e.receiverBacklog=[401,403,404].includes(httpStatus)?null:{value:{hub_queued:null,receiver_local_pending:null,receiver_busy:null,receiver_long_turn:null,oldest_pending_age_seconds:null,as_of:null,stale:true},level:'unknown',expires:0,httpExpires:began+15000};renderReceiverBacklog();}}
 finally{clearTimeout(timer);}
}
window.addEventListener('pagehide',function(){clearReceiverBacklog();tabs.forEach(function(e){e.receiverBacklog=null;});});
document.addEventListener('visibilitychange',function(){if(!document.hidden){renderReceiverBacklog();refreshReceiverBacklog();}});
window.addEventListener('pageshow',function(){refreshReceiverBacklog();});
function activate(session){
  var mentionEntry=tabs.get(session);if(mentionEntry&&mentionEntry.pane.tagName==='IFRAME'&&mentionEntry.pane.dataset.viewRefreshInstance&&!session.startsWith('__'))consoleMentionSession=session;
  dwTaskBoardActive=session;
  tabs.forEach(function(v,k){
    v.tab.classList.toggle('on', k===session);
    v.pane.style.display = (k===session) ? 'block' : 'none';
    if(v.startupNotice){v.startupNotice.hidden=!v.startupFailed;v.startupNotice.style.display=v.startupFailed&&k===session?'flex':'none';}
    if(v.offlineReason)v.offlineReason.style.display=(k===session&&!v.offlineReason.hidden)?'flex':'none';
  });
  dwViewRefreshActive=session;notifyViewRefresh('visibility',false);
  renderReceiverBacklog();refreshReceiverBacklog();
  var h=document.getElementById('hint'); if(h) h.style.display='none';
  dwTaskBoardNotify();
}
function closeTab(session){
  var e=tabs.get(session); if(!e) return;
  function cleanup(label,fn){try{fn();}catch(err){console.warn('Console tab cleanup failed: '+label,err);}}
  if(session==='__platform-admin')cleanup('admin',function(){clearAllAgentView();clearConsentTargetsView();});
  cleanup('view startup',function(){clearTimeout(e.startupTimer);if(e.startupNotice)e.startupNotice.remove();});
  cleanup('view refresh',function(){if(e.pane.dataset.viewRefreshInstance)e.pane.contentWindow.postMessage({protocol:'dw-view-refresh/v1',instance:e.pane.dataset.viewRefreshInstance,generation:++dwViewRefreshGeneration,kind:'invalidate',active:false,resource:false},location.origin);});
  cleanup('mux unsubscribe',function(){if(CONSOLE_MUX_ENABLED&&window.DWConsoleMux)window.DWConsoleMux.remove(session,true);});
  // Independent idempotent release also covers a failed unsubscribe/reset step.
  cleanup('mux release',function(){if(CONSOLE_MUX_ENABLED&&window.DWConsoleMux)window.DWConsoleMux.release(session);});
  cleanup('iframe stop',function(){e.pane.src='about:blank';});
  cleanup('tab',function(){if(e.tab.parentNode)e.tab.parentNode.removeChild(e.tab);});
  cleanup('pane',function(){if(e.pane.parentNode)e.pane.parentNode.removeChild(e.pane);});
  cleanup('offline notice',function(){if(e.offlineReason&&e.offlineReason.parentNode)e.offlineReason.parentNode.removeChild(e.offlineReason);});
  tabs.delete(session);
  var last=Array.from(tabs.keys()).pop();
  if(last) cleanup('activate remaining tab',function(){activate(last);});
  else { clearReceiverBacklog();var h=document.getElementById('hint'); if(h) h.style.display='block'; }
}
// Startup completion uses the existing source/origin/instance checked ready message.
const VIEW_STARTUP_TIMEOUT_MS = 30000;
function renderViewStartup(session,e){
  if(!e.startupNotice)return;
  e.startupNotice.hidden=!e.startupFailed;
  e.startupNotice.style.display=e.startupFailed&&dwViewRefreshActive===session?'flex':'none';
}
function armViewStartup(session,e){
  clearTimeout(e.startupTimer);e.startupReady=false;e.startupFailed=false;
  e.startupDetail.textContent='';renderViewStartup(session,e);
  var instance=e.pane.dataset.viewRefreshInstance;
  e.startupTimer=setTimeout(function(){
    if(tabs.get(session)!==e||e.pane.dataset.viewRefreshInstance!==instance||e.startupReady)return;
    e.startupTimer=null;e.startupFailed=true;renderViewStartup(session,e);
  },VIEW_STARTUP_TIMEOUT_MS);
}
function completeViewStartup(session,e){
  if(!e.startupNotice)return;
  clearTimeout(e.startupTimer);e.startupTimer=null;e.startupReady=true;e.startupFailed=false;
  renderViewStartup(session,e);
}
function startupReloadBlocked(pane){
  try{
    var child=pane.contentWindow,doc=child.document;
    var state=child[Symbol.for('dw.pwa.frameSafety')];
    if(state&&state.document===doc&&state.pendingWrites>0)return true;
    if(doc.querySelector('#draftAttachments')?.childElementCount)return true;
    return Array.from(doc.querySelectorAll('input,textarea,select,[contenteditable]:not([contenteditable="false"])')).some(function(el){
      if(el.matches('input[type=file]'))return el.files&&el.files.length>0;
      if(el.id==='humanInput'&&el.value)return true;
      if(el.disabled)return false;
      if(el.matches('input[type=checkbox],input[type=radio]'))return el.checked!==el.defaultChecked;
      if(el.tagName==='SELECT')return Array.from(el.options).some(function(o){return o.selected!==o.defaultSelected;});
      if(el.isContentEditable)return !('pwaInitialText' in el.dataset)||el.textContent!==el.dataset.pwaInitialText;
      return el.value!==(el.defaultValue||'');
    });
  }catch(_){return true;}
}
function createViewPane(session){
  var pane=document.createElement('iframe');
  pane.title='Agent view: '+session;
  var muxInstance=CONSOLE_MUX_ENABLED&&window.DWConsoleMux?window.DWConsoleMux.register(session,pane):'';
  var refreshInstance=Array.from(crypto.getRandomValues(new Uint8Array(16)),function(x){return x.toString(16).padStart(2,'0');}).join('');
  pane.dataset.viewRefreshInstance=refreshInstance;
  pane.src='/view/'+encodeURIComponent(session)+'?view_refresh_instance='+refreshInstance+(muxInstance?'&console_mux=1&iframe_instance='+muxInstance:'');
  pane.style.display='none';
  return pane;
}
function retryViewStartup(session,e){
  if(tabs.get(session)!==e||!e.startupFailed||e.startupReady)return;
  if(startupReloadBlocked(e.pane)){e.startupDetail.textContent='请先保存此页未发送的内容，或等待未确认操作结束，再重新加载。';return;}
  var old=e.pane,pane;
  try{
    // Release only this target's old subscription, before registering its replacement.
    old.contentWindow.postMessage({protocol:'dw-view-refresh/v1',instance:old.dataset.viewRefreshInstance,generation:++dwViewRefreshGeneration,kind:'invalidate',active:false,resource:false},location.origin);
    if(CONSOLE_MUX_ENABLED&&window.DWConsoleMux){try{window.DWConsoleMux.remove(session,true);}catch(_){}try{window.DWConsoleMux.release(session);}catch(_){}}
    pane=createViewPane(session);
  }catch(_){e.startupDetail.textContent='重新加载未完成，请重试。';return;}
  pane.style.display=old.style.display;pane.style.pointerEvents=old.style.pointerEvents;
  old.replaceWith(pane);e.pane=pane;
  old.src='about:blank';armViewStartup(session,e);notifyViewRefresh('visibility',false);
}
function setupViewStartup(session,e){
  var notice=document.createElement('div');notice.className='view-startup-notice';notice.hidden=true;notice.setAttribute('role','alert');
  var text=document.createElement('p');text.textContent='页面未完成加载。请重新加载。';
  var reload=document.createElement('button');reload.type='button';reload.textContent='重新加载';
  var detail=document.createElement('p');detail.setAttribute('role','status');
  notice.append(text,reload,detail);e.startupNotice=notice;e.startupDetail=detail;
  reload.onclick=function(){retryViewStartup(session,e);};
  document.getElementById('panes').append(notice);armViewStartup(session,e);
}
function openTab(session){
  if(tabs.has(session)){ activate(session); return; }      // 已开过 ⇒ 切过去,不重建
  if(tabs.size >= MAX_TABS){
    alert('最多同时打开 ' + MAX_TABS + ' 个 Agent。\n' +
          (CONSOLE_MUX_ENABLED?'聚合连接首期最多支持八个 Agent 页签。\n':'每个页面占一条长连接,超过浏览器上限后新页会一直转圈而不报错。\n') +
          '请先关掉一个再打开。');
    return;
  }
  var tab=document.createElement('span'); tab.className='tab'; tab.title=session;
  var label=document.createElement('span'); label.textContent=dwShortName(session);
  var x=document.createElement('span'); x.className='x'; x.textContent='×'; x.title='关闭';
  tab.append(label,x);
  tab.onclick=function(ev){ if(ev.target===x){ ev.stopPropagation(); closeTab(session); } else activate(session); };
  var pane=createViewPane(session);
  var offlineReason=document.createElement('div');offlineReason.className='agent-offline-reason';offlineReason.hidden=true;offlineReason.textContent='该 Agent 已离线，暂不可交互';
  document.getElementById('tabs').append(tab);
  document.getElementById('panes').append(pane,offlineReason);
  var entry={tab:tab,pane:pane,offlineReason:offlineReason};tabs.set(session,entry);
  setupViewStartup(session,entry);
  activate(session);
}
function applyAgentSnapshot(agents){
  agentSnapshot = new Map(agents.map(function(a){return [a.full_name, !!a.online]}));
  subAgentTrees.forEach(function(t){var rootOnline=agents.some(function(a){return a.full_name.toLowerCase()===t.full_name.toLowerCase()&&a.online===true});t.nodes.forEach(function(n){agentSnapshot.set(n.full_name,n.online===true&&rootOnline)})});   // 页签与成员一律按 full_name(名称.业主简称)
  // 🔴 只更新既有 tab 的可用状态。tab/pane 对象与 iframe src 均不得在列表刷新时改变。
  var dissolvedSessions=dissolvedTempGroupSessions();
  tabs.forEach(function(e,session){
    if(String(session).startsWith('__')) return; // Specs/编组是平台 tab,不是 Agent session
    var dissolved=dissolvedSessions.has(String(session).toLowerCase());
    // 临时组解散快照先于 Agent 在线列表刷新；已解散始终不可交互。
    var online=agentSnapshot.get(session)===true&&!dissolved;
    e.tab.classList.toggle('offline', !online);
    e.tab.setAttribute('aria-disabled', online?'false':'true');
    var state=e.tab.querySelector('.tab-state');if(!state){state=document.createElement('span');state.className='tab-state';e.tab.insertBefore(state,e.tab.querySelector('.x'));}
    state.textContent=online?'':(dissolved?'已解散':'离线，暂不可交互');state.hidden=online;
    e.tab.title=online?session:(session+' · '+(dissolved?'临时编组已解散':'Agent 离线，暂不可交互'));
    e.offlineReason.textContent=dissolved?'该临时编组已解散，会话不可再交互':'该 Agent 已离线，暂不可交互';
    e.offlineReason.hidden=online;e.offlineReason.style.display=online||!e.tab.classList.contains('on')?'none':'flex';
    e.pane.style.pointerEvents=online?'':'none';
  });
}
const SUB_AGENT_TREE_ENABLED = false;
var subAgentTrees=[],subAgentTreeRequest=0;
async function refreshSubAgentTrees(){
 if(!SUB_AGENT_TREE_ENABLED)return;
 var request=++subAgentTreeRequest;
 try{var r=await fetch('/api/console/agent-trees',{cache:'no-store'});if(!r.ok)throw new Error('tree unavailable');var d=await r.json();if(d.version!==1||!Array.isArray(d.trees))throw new Error('tree version');if(request!==subAgentTreeRequest)return;subAgentTrees=d.trees;}
 catch(e){if(request!==subAgentTreeRequest)return;subAgentTrees=[];var status=document.getElementById('agents-status');if(status)status.textContent='子 Agent 状态暂不可用，已停止子订阅，请刷新重试';}
 renderAgentNav();applyAgentSnapshot(agentListSnapshot);
}
function appendSubAgentTree(nav,root){
 var tree=subAgentTrees.find(function(t){return t.full_name===root.full_name;});
 if(!tree)return;
 tree.nodes.forEach(function(n){var b=document.createElement('button');b.className='sub-agent-node';b.dataset.nodeId=n.node_id;b.dataset.generation=String(n.generation);
 b.textContent=(root.name||root.full_name)+' → '+n.full_name.split('.')[0]+' · '+(n.state==='ended'?'ended':n.online?'在线':'离线')+(n.reason?' · '+n.reason:'');b.title=n.full_name;b.disabled=!n.online||!agentListSnapshot.some(function(a){return a.full_name.toLowerCase()===root.full_name.toLowerCase()&&a.online===true});b.onclick=function(){openTab(n.full_name)};nav.append(b);});
}
var agentListSnapshot=[],agentNavMode='tree',agentTreeAllowDuplicates=true;
function renderAgentList(agents){
  var nav=document.getElementById('a');
  nav.replaceChildren(); // 只重建左栏;右侧 tabs/panes 不在本函数所有权内
  function mk(a){
    var b=document.createElement('button');
    b.textContent=a.display_name?String(a.display_name)+' · '+(a.full_name||a.session_name||a.name||''):(a.name||a.full_name); b.title=a.full_name||a.session_name||a.name; b.disabled=!a.online;
    b.onclick=function(){ openTab(a.full_name) };
    return b;
  }
  var on=agents.filter(function(a){return a.online});
  var off=agents.filter(function(a){return !a.online});
  on.forEach(function(a){nav.append(mk(a));appendSubAgentTree(nav,a)});
  if(off.length){
    var d=document.createElement('details');
    var sm=document.createElement('summary'); sm.textContent='离线 ('+off.length+')';
    d.append(sm); off.forEach(function(a){d.append(mk(a));appendSubAgentTree(d,a)}); nav.append(d);
  }
  applyAgentStale();
}
// 编组成员的名字口径:full_name(名称.业主简称)。🔵 过渡:编组接口(旧形状)目前还只给 session_name,G3 后续让它也返回 full_name;
//    在那之前 memberName 退回 session_name,这样编组面板与现有 Hub 照常工作。编组接口迁完后删掉退回分支。
function memberName(member){return member.full_name||member.session_name;}
function memberShort(member){return member.full_name?String(member.full_name).split('.')[0]:dwShortName(member.session_name);}
function memberDisplayLabel(member){var full=memberName(member);return member.display_name?String(member.display_name)+' · '+full:full;}
function agentTreeMemberLabel(member,ownedIDs){return member.display_name?memberDisplayLabel(member):(ownedIDs.has(member.agent_id)?memberShort(member):memberName(member));}
function agentTreeMemberOnline(member){var fresh=agentListSnapshot.find(function(agent){return agent.full_name===memberName(member);});return fresh?fresh.online===true:member.online===true;}
function agentTreeMemberDisabled(member){return !agentTreeMemberOnline(member);}
function agentTreeCanOpen(member,ownedIDs){return ownedIDs.has(member.agent_id)&&agentTreeMemberOnline(member);}
function renderAgentNav(){
  if(agentNavMode==='flat'||!groupSnapshot.groups.length){renderAgentList(agentListSnapshot);return;}
  var nav=document.getElementById('a'),ownedIDs=new Set((groupSnapshot.owned_agents||[]).map(function(a){return a.id;})),seen=new Set();nav.replaceChildren();
  (groupSnapshot.groups||[]).forEach(function(group){var section=document.createElement('section');section.className='agent-tree-group';section.dataset.groupCode=group.code;var title=document.createElement('span');title.className='agent-tree-group-label';title.textContent=group.short_name||'历史组';var members=document.createElement('div');members.className='agent-tree-members';(group.members||[]).forEach(function(member){if(!agentTreeAllowDuplicates&&seen.has(member.agent_id))return;seen.add(member.agent_id);var b=document.createElement('button');b.type='button';b.className='agent-tree-agent';b.dataset.session=memberName(member);b.title=memberName(member);b.textContent=agentTreeMemberLabel(member,ownedIDs);b.disabled=agentTreeMemberDisabled(member);b.setAttribute('aria-disabled',b.disabled?'true':'false');if(agentTreeCanOpen(member,ownedIDs))b.onclick=function(){openTab(memberName(member));};members.append(b);appendSubAgentTree(members,{full_name:memberName(member),name:memberShort(member)});});section.append(title,members);nav.append(section);});
  applyAgentStale();
}
function agentNavSetMode(mode){agentNavMode=mode;document.getElementById('agentNavMode').textContent=mode==='tree'?'列表':'编组';renderAgentNav();}
// R-V2-0105-P1-LIST-UPLOAD：失败不清空已成功的列表，只标「可能已过期」；过期标与清标只看模块级的最后一次成功，
// 不看单次调用（15 s 定时器与各入口并发调用、无进行中守卫）。请求按发起序号：比最后一次成功更早发起的请求，回来什么都不动。
var agentsRequestSeq=0,agentsLastOkSeq=0,agentsLastSuccessAt=0,agentsStale=false;
function agentsClock(d){function p(n){return String(n).padStart(2,'0');}return p(d.getHours())+':'+p(d.getMinutes())+':'+p(d.getSeconds());}
function applyAgentStale(){
  var note=document.getElementById('agents-stale'),nav=document.getElementById('a');
  if(note){note.hidden=!agentsStale;note.textContent=agentsStale?'列表可能已过期（上次更新 '+agentsClock(new Date(agentsLastSuccessAt))+'）':'';}
  if(!nav)return;
  nav.querySelectorAll('button').forEach(function(b){var stale=agentsStale&&!b.disabled;b.classList.toggle('agent-stale',stale);if(stale)b.dataset.stale='1';else delete b.dataset.stale;});
}
async function refreshAgents(){
  var status=document.getElementById('agents-status'),retry=document.getElementById('retryAgents');
  var seq=++agentsRequestSeq;
  status.textContent='Agent 列表加载中…';retry.hidden=true;
  var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},consoleFetchTimeoutMs),httpStatus=0;
  try{
    var r=await fetch('/api/console/agents',{cache:'no-store',signal:controller.signal});
    if(!r.ok){httpStatus=r.status;var detail=(await r.text()).trim();throw new Error('HTTP '+r.status+(detail?': '+detail:''));}
    var x=await r.json();
    if(!x||!Array.isArray(x.agents))throw new Error('响应格式无效');
    if(seq<agentsLastOkSeq)return;
    var agents=x.agents;
    agentsLastOkSeq=seq;agentsLastSuccessAt=Date.now();agentsStale=false;
    agentListSnapshot=agents;renderAgentNav();if(groupMode)renderGroups();
    applyAgentSnapshot(agents);
    refreshReceiverBacklog();
    refreshSubAgentTrees();
    status.textContent=agents.length?'':'没有自己的 Agent';retry.hidden=true;
  }catch(err){
    if(seq<agentsLastOkSeq)return;
    var authFailed=httpStatus===401||httpStatus===403;
    // 401／403 不是「列表过期」：照旧清空并给原错误；从未成功过 ⇒ 空列表＋失败提示；已有成功快照 ⇒ 列表与在线标不动，只加过期标
    if(authFailed||!agentsLastSuccessAt){agentsStale=false;agentListSnapshot=[];subAgentTrees=[];subAgentTreeRequest++;renderAgentList([]);applyAgentSnapshot([]);}
    else{agentsStale=true;applyAgentStale();}
    status.textContent='Agent 列表加载失败: '+String(err&&err.name==='AbortError'?'请求超时':err&&err.message||err);retry.hidden=false;
  }finally{clearTimeout(timer);if(tempGroupsEnabled())refreshTempGroups();}
}
// Server-rendered capability; never probe a disabled route to discover it.
function tempGroupsEnabled(){return document.getElementById('tempGroups').dataset.enabled==='true';}
var tempGroupSnapshot=[],tempGroupRequestGeneration=0,tempGroupDetailRequest=0,tempGroupSelectedCode='',tempGroupDissolvePending=false;
function tempGroupStatus(group){
 if(group.dissolved_at)return '已解散'+(group.dissolve_reason?'（'+group.dissolve_reason+'）':'');
 var expires=Date.parse(group.expires_at||'');if(Number.isFinite(expires)&&expires<=Date.now())return '已到期';return '有效';
}
// S-CONSOLE-HIDE-DISSOLVED：已解散／已到期的临时编组外部会话集合（full_name 小写）。
// 与服务端左栏过滤同判据：dissolved_at 非空或 expires_at<=now；到期不等 worker 落 dissolved_at。
function dissolvedTempGroupSessions(){
  var out=new Set();
  (tempGroupSnapshot||[]).forEach(function(group){
    var full=group.external_full_name||'';if(!full)return;
    var expires=Date.parse(group.expires_at||'');
    if(group.dissolved_at||(Number.isFinite(expires)&&expires<=Date.now()))out.add(String(full).toLowerCase());
  });
  return out;
}
function tempGroupRemaining(group){
 if(group.dissolved_at)return '—';var expires=Date.parse(group.expires_at||'');if(!Number.isFinite(expires))return '未知';
 var seconds=Math.max(0,Math.floor((expires-Date.now())/1000));if(seconds<=0)return '0 分钟';
 var days=Math.floor(seconds/86400),hours=Math.floor(seconds%86400/3600),minutes=Math.floor(seconds%3600/60);
 if(days)return '剩余 '+days+' 天 '+hours+' 小时';if(hours)return '剩余 '+hours+' 小时 '+minutes+' 分钟';return '剩余 '+Math.max(1,minutes)+' 分钟';
}
function tempGroupTime(value){if(!value)return '—';var date=new Date(value);return Number.isFinite(date.getTime())?date.toLocaleString():String(value);}
function tempGroupSetTime(id,value){var element=document.getElementById(id);if(!element)return;element.dateTime=value||'';element.textContent=tempGroupTime(value);}
function tempGroupMenuActive(group){
 if(group.dissolved_at)return false;
 var expires=Date.parse(group.expires_at||'');return !Number.isFinite(expires)||expires>Date.now();
}
function renderTempGroups(){
 if(!tempGroupsEnabled())return;
 var section=document.getElementById('tempGroups'),list=document.getElementById('tempGroupsList');if(!section||!list)return;
 var groups=tempGroupSnapshot.filter(tempGroupMenuActive);section.hidden=groups.length===0;list.replaceChildren();
 groups.forEach(function(group){var item=document.createElement('button');item.type='button';item.className='temp-group-item';item.dataset.agCode=group.code;
  var name=document.createElement('span');name.textContent=group.code+' · '+(group.external_display_label||group.external_full_name||group.external_short_name||'');
  var meta=document.createElement('span');meta.className='temp-group-meta';meta.textContent=tempGroupRemaining(group)+' · '+tempGroupStatus(group);
  item.append(name,meta);item.onclick=function(){openGroupWorkspace();selectTempGroup(group.code);};list.append(item);
 });renderTempGroupWorkspace();
}
function consoleExternalFeedback(text){var e=document.getElementById('consoleExternalFeedback');if(e)e.textContent=text;}
function consoleExternalFullName(full){return typeof full==='string'&&full.length<=256&&/^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/.test(full);}
function copyExternalFullName(full){
 if(!consoleExternalFullName(full)){consoleExternalFeedback('完整全名暂不可用');return;}
 if(!navigator.clipboard||!navigator.clipboard.writeText){consoleExternalFeedback('复制失败，请手动选中复制');return;}
 navigator.clipboard.writeText(full).then(function(){consoleExternalFeedback('已复制全名');},function(){consoleExternalFeedback('复制失败，请手动选中复制');});
}
function mentionExternalFullName(full){
 var session=consoleMentionSession,e=tabs.get(session);
 if(!e||e.pane.tagName!=='IFRAME'||!e.pane.dataset.viewRefreshInstance){consoleExternalFeedback('请先打开一个会话输入框');return;}
 if(!consoleExternalFullName(full)){consoleExternalFeedback('完整全名暂不可用');return;}
 if(e.tab.getAttribute('aria-disabled')==='true'){consoleExternalFeedback('当前会话不可输入，请切换可输入会话');return;}
 if(consoleExternalMentionPending)clearTimeout(consoleExternalMentionPending.timer);
 var request=Array.from(crypto.getRandomValues(new Uint8Array(16)),function(x){return x.toString(16).padStart(2,'0');}).join('');
 var pending={entry:e,session:session,request:request};consoleExternalMentionPending=pending;
 pending.timer=setTimeout(function(){if(consoleExternalMentionPending===pending){consoleExternalMentionPending=null;consoleExternalFeedback('会话输入框尚未就绪，请稍后重试');}},3000);
 activate(session);
 e.pane.contentWindow.postMessage({protocol:'dw-console-mention/v1',type:'insert',instance:e.pane.dataset.viewRefreshInstance,request_id:request,full_name:full},location.origin);
}
window.addEventListener('message',function(ev){
 var p=consoleExternalMentionPending,d=ev.data;
 if(!p||ev.origin!==location.origin||ev.source!==p.entry.pane.contentWindow||tabs.get(p.session)!==p.entry||!d||d.protocol!=='dw-console-mention/v1'||d.type!=='result'||d.instance!==p.entry.pane.dataset.viewRefreshInstance||d.request_id!==p.request)return;
 clearTimeout(p.timer);consoleExternalMentionPending=null;
 consoleExternalFeedback(d.ok===true?'已插入提及':'当前会话不可输入，请切换可输入会话');
});
function renderTempGroupWorkspace(){
 if(!tempGroupsEnabled())return;
 var section=document.getElementById('tempGroupWorkspace');if(!section)return;var groups=tempGroupSnapshot,body=document.getElementById('tempGroupItems');
 section.hidden=groups.length===0;
 if(tempGroupSelectedCode&&!groups.some(function(group){return group.code===tempGroupSelectedCode;})){tempGroupSelectedCode='';tempGroupDetailRequest++;document.getElementById('tempGroupDetail').hidden=true;}
 var existing=new Map(Array.from(body.children).map(function(row){return [row.dataset.agCode,row];})),keep=new Set();
 groups.forEach(function(group,index){
  var row=existing.get(group.code),full=group.external_full_name||'';
  if(!row){row=document.createElement('tr');row.className='temp-group-row';row.dataset.agCode=group.code;for(var i=0;i<5;i++)row.append(document.createElement('td'));}
  keep.add(row);
  [group.code,group.external_display_label||full||group.external_short_name||'',tempGroupRemaining(group),tempGroupStatus(group)].forEach(function(value,i){var cell=row.children[i];if(cell.textContent!==String(value))cell.textContent=value;});
  var action=row.children[4];
  if(action.dataset.fullName!==full){
   action.replaceChildren();action.dataset.fullName=full;
   var copy=document.createElement('button');copy.type='button';copy.className='external-copy-full';copy.textContent='复制全名';copy.disabled=!consoleExternalFullName(full);copy.onclick=function(ev){ev.stopPropagation();copyExternalFullName(full);};
   var mention=document.createElement('button');mention.type='button';mention.className='external-mention';mention.textContent='提及';mention.disabled=!consoleExternalFullName(full);mention.onclick=function(ev){ev.stopPropagation();mentionExternalFullName(full);};
   action.append(copy,mention);
  }
  row.onclick=function(ev){var selection=getSelection();if(ev.target.closest('button')||(selection&&!selection.isCollapsed&&(row.contains(selection.anchorNode)||row.contains(selection.focusNode))))return;selectTempGroup(group.code);};
  if(body.children[index]!==row)body.insertBefore(row,body.children[index]||null);
 });
 Array.from(body.children).forEach(function(row){if(!keep.has(row))row.remove();});
}
async function refreshTempGroups(){
 if(!tempGroupsEnabled())return;
 var generation=++tempGroupRequestGeneration,controller=new AbortController(),timer=setTimeout(function(){controller.abort()},consoleFetchTimeoutMs);
 try{var response=await fetch('/api/console/temp-groups',{cache:'no-store',signal:controller.signal});if(!response.ok)throw new Error('HTTP '+response.status+': '+(await response.text()).trim());
  var data=await response.json();if(!data||!Array.isArray(data.temp_groups))throw new Error('响应格式无效');if(generation!==tempGroupRequestGeneration)return null;
  tempGroupSnapshot=data.temp_groups;renderTempGroups();applyAgentSnapshot(agentListSnapshot);return data;
 }catch(error){groupFeedback('tempGroupFeedback','临时编组加载失败: '+String(error&&error.name==='AbortError'?'请求超时':error&&error.message||error));return null;
 }finally{clearTimeout(timer);}
}
async function selectTempGroup(code){
 if(!tempGroupsEnabled())return;
 var generation=++tempGroupDetailRequest;tempGroupSelectedCode=code;renderTempGroupWorkspace();
 var detail=document.getElementById('tempGroupDetail');if(!detail)return;detail.hidden=false;document.getElementById('tempGroupDetailTitle').textContent=code+' 详情';groupFeedback('tempGroupFeedback','详情加载中…');
 var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},consoleFetchTimeoutMs);
 try{var response=await fetch('/api/console/temp-groups/'+encodeURIComponent(code),{cache:'no-store',signal:controller.signal});if(!response.ok)throw new Error('HTTP '+response.status+': '+(await response.text()).trim());
  var group=await response.json();if(!group||!Array.isArray(group.members)||group.members.length!==2)throw new Error('响应格式无效');if(generation!==tempGroupDetailRequest)return;
  document.getElementById('tempGroupDetailTitle').textContent=group.code+' · '+(group.external_display_label||group.external_full_name||group.external_short_name||'');
  var members=document.getElementById('tempGroupMembers');members.replaceChildren();group.members.forEach(function(member){var row=document.createElement('div');row.className='temp-group-member';row.textContent=(member.role==='external'?'外部':'内部')+' · '+(member.display_label||member.full_name)+(member.online?'（在线）':'（离线）');members.append(row);});
  document.getElementById('tempGroupCreator').textContent=group.created_by_display||group.owner_lc||'—';
  tempGroupSetTime('tempGroupCreatedAt',group.created_at);tempGroupSetTime('tempGroupLastUsedAt',group.last_used_at||(group.last_use&&group.last_use.at));tempGroupSetTime('tempGroupExpiresAt',group.expires_at);
  var dissolve=document.getElementById('tempGroupDissolve');dissolve.hidden=!group.can_dissolve||!!group.dissolved_at;dissolve.disabled=false;dissolve.onclick=function(){dissolveTempGroup(group);};
  groupFeedback('tempGroupFeedback','');
 }catch(error){if(generation===tempGroupDetailRequest)groupFeedback('tempGroupFeedback','临时编组详情加载失败: '+String(error&&error.name==='AbortError'?'请求超时':error&&error.message||error));
 }finally{clearTimeout(timer);}
}
async function dissolveTempGroup(group){
 if(!tempGroupsEnabled())return;
 if(!confirm('确认解散 '+group.code+'？解散后成员不可继续通信。'))return;if(tempGroupDissolvePending)return;
 tempGroupDissolvePending=true;var button=document.getElementById('tempGroupDissolve');button.disabled=true;groupFeedback('tempGroupFeedback','正在解散…');
 try{var response=await fetch('/api/console/temp-groups/'+encodeURIComponent(group.code)+'/dissolve',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:JSON.stringify({expected_expires_at:group.expires_at,reason:'owner'})});
  if(!response.ok){var raw=(await response.text()).trim(),message=raw;try{var data=JSON.parse(raw);if(data&&typeof data.message==='string'&&data.message)message=data.message;}catch(_){}
   if(!message)message=response.status===409?'临时编组已解散或已变化，请刷新后重试':'HTTP '+response.status;groupFeedback('tempGroupFeedback',message);return;
  }
  var refreshed=await refreshTempGroups('action');groupFeedback('tempGroupFeedback',refreshed?'解散成功':'解散成功；列表刷新失败，请重试');
 }catch(error){groupFeedback('tempGroupFeedback','解散请求失败: '+String(error&&error.message||error));
 }finally{tempGroupDissolvePending=false;button.disabled=false;}
}
var consoleFetchTimeoutMs=8000,groupMode=false,groupRequestGeneration=0,groupFetchTimeoutMs=8000,groupLeaderSelection='',groupPanelMode='',groupSnapshot={groups:[],owned_agents:[]};
function groupStatus(text){var status=document.getElementById('group-status');if(status)status.textContent=text;}
function setGroupSelectState(text,disabled){['groupLeader','groupJoinAgent','groupCodeJoinAgent'].forEach(function(id){var select=document.getElementById(id);if(!select)return;select.replaceChildren();var option=document.createElement('option');option.value='';option.textContent=text;select.append(option);select.disabled=disabled;});}
function groupFeedback(id,text){var e=document.getElementById(id);if(e)e.textContent=text||'';}
function setGroupPanelMode(mode){var selected=(groupSnapshot.groups||[]).some(function(group){return group.code===window.selectedGroupCode;});groupPanelMode=mode==='detail'&&!selected?'':mode;document.getElementById('groupDetail').hidden=groupPanelMode!=='detail';document.getElementById('groupAddPanel').hidden=groupPanelMode!=='add';document.getElementById('groupAddOpen').textContent=groupPanelMode==='add'?'取消添加':'⊕ 添加编组';if(groupPanelMode==='add')document.getElementById('groupShortName').focus();}
function groupAction(path,method,body,feedback){return fetch(path,{method:method,headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined}).then(async function(r){if(!r.ok){var raw=(await r.text()).trim(),msg=raw;try{var j=JSON.parse(raw);if(j&&typeof j.message==='string'&&j.message)msg=j.message;}catch(_){/* 旧的纯文本错误照原文显示 */}groupFeedback(feedback||'group-status',msg||('HTTP '+r.status));return false;}await refreshGroups('action');groupFeedback(feedback||'group-status','操作成功');return true;}).catch(function(e){groupFeedback(feedback||'group-status','请求失败: '+String(e&&e.message||e));return false;});}
// S5 historical removal remains recorded in console_platform.go. Current owner request restores only this explicit join UI.
var groupCodeJoinPending=false;
function groupJoinCandidates(){var seen=new Set();return (groupSnapshot.owned_agents||[]).concat(groupSnapshot.external_candidates||[]).filter(function(a){if(seen.has(a.id))return false;seen.add(a.id);return true;});}
async function joinGroupByCode(){
 if(groupCodeJoinPending)return;
 var input=document.getElementById('groupJoinCode'),select=document.getElementById('groupCodeJoinAgent'),button=document.getElementById('joinByCode'),code=input.value,id=select.value;
 if(!/^[a-zA-Z0-9_-]{32}$/.test(code)){groupFeedback('groupCodeJoinFeedback','请输入 32 位组码（区分大小写，仅字母、数字、- 和 _）');return;}
 if(select.disabled||!groupJoinCandidates().some(function(a){return a.id===id;})){groupFeedback('groupCodeJoinFeedback','请先加载并选择自己的 Agent');return;}
 groupCodeJoinPending=true;button.disabled=true;groupFeedback('groupCodeJoinFeedback','正在加入…');
 var controller=new AbortController(),timer=setTimeout(function(){controller.abort();},groupFetchTimeoutMs),joined=false;
 try{
  var r=await fetch('/api/console/agent-groups/'+encodeURIComponent(code)+'/members',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:JSON.stringify({agent_id:id}),signal:controller.signal});
  if(r.status!==204){var raw=(await r.text()).trim(),message=raw;try{var error=JSON.parse(raw);if(error&&typeof error.message==='string')message=error.message;}catch(_){}groupFeedback('groupCodeJoinFeedback',r.ok?'响应格式无效，加入结果未确认':message||('HTTP '+r.status));return;}
  joined=true;clearTimeout(timer);var snapshot=await refreshGroups('action');groupFeedback('groupCodeJoinFeedback',snapshot?'已加入编组':'已加入编组；列表刷新失败，请重试加载');
 }catch(error){groupFeedback('groupCodeJoinFeedback',joined?'已加入编组；列表刷新失败，请重试加载':error&&error.name==='AbortError'?'请求超时，加入结果未确认；请刷新编组列表核对':'请求失败，加入结果未确认；请刷新编组列表核对');}
 finally{clearTimeout(timer);groupCodeJoinPending=false;button.disabled=false;}
}
function groupShortName(s){var p=String(s).split('-');return p.length===3?p[1]:s;}
function ownedAgentLabel(agent){var full=agent.full_name||agent.session_name||agent.name||'';return agent.display_name?String(agent.display_name)+' · '+full:full;}
async function refreshGroups(source){var generation=++groupRequestGeneration;if(groupMode){var leader=document.getElementById('groupLeader');if(leader&&leader.value)groupLeaderSelection=leader.value;setGroupSelectState('加载中…',true);groupStatus('Agent 列表加载中…');}var controller=new AbortController();var timer=setTimeout(function(){controller.abort()},groupFetchTimeoutMs);try{var r=await fetch('/api/console/agent-groups',{cache:'no-store',signal:controller.signal});if(!r.ok){var detail=(await r.text()).trim();throw new Error('HTTP '+r.status+(detail?': '+detail:''));}var data=await r.json();if(!data||!Array.isArray(data.owned_agents)||!Array.isArray(data.groups))throw new Error('响应格式无效');if(generation!==groupRequestGeneration)return null;groupSnapshot=data;renderAgentNav();if(groupMode){renderGroups();if(!data.owned_agents.length&&!groupJoinCandidates().length){setGroupSelectState('没有自己的 Agent',true);groupStatus('没有自己的 Agent，无法建组或加入');}else if(source==='retry'){groupFeedback('groupRetryFeedback','已刷新 · '+data.groups.length+' 个编组');groupStatus('');}else groupStatus('');}return data;}catch(err){if(groupMode&&generation===groupRequestGeneration){setGroupSelectState('加载失败',true);var message='编组加载失败: '+String(err&&err.name==='AbortError'?'请求超时':err&&err.message||err);groupStatus(message);if(source==='retry')groupFeedback('groupRetryFeedback',message);}return null;}finally{clearTimeout(timer);}}
// G3 · Agent 管理 Tab 的两块新增区(自备 Agent 审核 / Agent 列表)。
// 接口按 runbooks/DESIGN-G3-ENROLL-AUTH-API-20261001.md v1 第三节(定稿);错误一律是 JSON {"error":机器码,...},
//    页面只认机器码、自己写中文,不显示 Hub 的原文(设计件第四节)。
//    不重写 refreshGroups/renderGroups —— 它们的三态文案、AbortController、generation 守卫由 group 回归守着。
//    本块自带同款守卫:加载中/空/失败三态、超时、过期应答丢弃;名称有效性、重名、核码一律由 Hub 判,前端不预判。
// 自备审核区开关(组长裁定 2026-10-01:托管先行,自备封存,第五期再打开)。关闭时该区块不渲染、不发任何请求。
var FEATURE_NEWPLAT_NAME_CHECK='{{FEATURE_NEWPLAT_NAME_CHECK}}'==='true';
var FEATURE_SELFHOST_REVIEW=true;    // 第一版入网批准走这块(业主实测:关着时第一版批准走不通)
// 绑定飞书(取甲:本人自取码):只给当前会话本人;码只在这个小块里显示,点完成/到期/再次点击前都不落盘、不进 storage。
(function(){
  var btn=document.getElementById('bindFeishuBtn'),box=document.getElementById('bindFeishuBox');if(!btn||!box)return;
  var timer=null;
  function say(t){document.getElementById('bindFeishuStatus').textContent=t||'';}
  function clearBox(){clearTimeout(timer);timer=null;box.hidden=true;delete box.dataset.code;document.getElementById('bindFeishuCmd').textContent='';document.getElementById('bindFeishuExpiry').textContent='';document.getElementById('bindFeishuCopyFb').textContent='';}
  // 已绑定 ⇒ 不显示按钮,原位只留一行不可点的小字;缺键(未知)或 false ⇒ 按钮照旧。绑定成功后点「完成,关闭」会重取一次状态。
  var note=document.getElementById('feishuBoundNote');
  window.applyFeishuBound=function(bound){
    var isBound=bound===true;btn.hidden=isBound;note.hidden=!isBound;
    if(isBound){clearBox();say('');var f=document.getElementById('bindFeishuForm');if(f){f.hidden=true;document.getElementById('bindFeishuPw').value='';}}
  };
  window.refreshFeishuBound=async function(){
    try{var r=await fetch('/api/console/platform',{cache:'no-store'});if(!r.ok)return;var d=await r.json();window.applyFeishuBound(d&&d.feishu_bound);}catch(_){}   // 取不到就保持现状,不乱改
  };
  document.getElementById('bindFeishuDone').onclick=function(){clearBox();say('');window.refreshFeishuBound();};
  document.getElementById('bindFeishuCopy').onclick=async function(){
    var code=box.dataset.code||'';if(!code)return;var fb=document.getElementById('bindFeishuCopyFb');
    try{await navigator.clipboard.writeText('#register '+code);fb.textContent='已复制';}catch(_){fb.textContent='复制失败,请手动选中复制';}
  };
  var form=document.getElementById('bindFeishuForm'),pw=document.getElementById('bindFeishuPw'),go=document.getElementById('bindFeishuGo');
  function closeForm(){form.hidden=true;pw.value='';}
  btn.onclick=function(){say('');clearBox();if(form.hidden){form.hidden=false;pw.focus();}else closeForm();};   // 再点一次收起表单,口令随之清掉
  pw.onkeydown=function(e){if(e.key==='Enter'){e.preventDefault();go.click();}};
  go.onclick=async function(){
    var password=pw.value;if(!password){say('请输入当前口令');return;}
    go.disabled=true;say('');clearBox();
    var res=await consolePost('/api/console/account/feishu-bind-code',{password:password});
    go.disabled=false;
    if(!res.ok){
      if(res.code==='already_bound'){closeForm();say('你已经绑定过飞书，无需再绑定');window.refreshFeishuBound();return;}   // 409 就是「已绑定」的事实:重取状态,按钮随之换成小字
      pw.value='';   // 失败一律清掉口令框,不留在页面里
      if(res.code==='bad_credentials')say('口令不对');
      else if(res.code==='rate_limited'){var w=res.data&&Number.isFinite(res.data.retry_after_s)?res.data.retry_after_s:null;say('尝试次数过多，'+(w===null?'请稍后再试':'请 '+w+' 秒后再试'));}
      else if(res.code==='forbidden')say('你没有权限绑定飞书');   // forbidden 的共用文案讲的是 Agent 归属,这里不适用
      else say(res.text);
      return;
    }
    closeForm();
    var code=String(res.data.registration_code||''),exp=Date.parse(res.data.code_expires_at||'');
    if(!code){say('没有拿到绑定码，请重试');return;}
    box.dataset.code=code;
    document.getElementById('bindFeishuCmd').textContent='#register '+code;
    document.getElementById('bindFeishuExpiry').textContent='有效至 '+enrollTime(res.data.code_expires_at)+'；用过或重新获取后旧码作废';
    box.hidden=false;
    if(Number.isFinite(exp))timer=setTimeout(function(){clearBox();say('绑定码已过期，请重新获取');},Math.max(0,exp-Date.now()));
  };
})();
(function(){var b=document.getElementById('logoutBtn');if(!b)return;b.onclick=async function(){
  b.disabled=true;
  try{var r=await fetch('/console/logout',{method:'POST'});if(r.ok||r.status===401){if(window.dwPwaPurgePrivateCache)await window.dwPwaPurgePrivateCache();location.assign('/console/login');return;}}catch(_){}
  b.disabled=false;var st=document.getElementById('platform-status');if(st)st.textContent='退出失败,请重试';
};})();
var FEATURE_HOSTED='{{FEATURE_HOSTED}}'==='true'; // 服务端按托管路由是否实际注册注入；源码夹具默认 false，页面不得探测 404 猜开关
var ENROLL_API={
  list:'/api/console/enroll/applications',
  approve:function(id){return '/api/console/enroll/applications/'+encodeURIComponent(id)+'/approve';},
  reject:function(id){return '/api/console/enroll/applications/'+encodeURIComponent(id)+'/reject';},
  revoke:function(id){return '/api/console/agents/'+encodeURIComponent(id)+'/revoke';},
  agents:'/api/console/agents'   // 设计件 3.2 新形状:{agents:[{agent_id,name,full_name,origin,group_code,online}]}
};
var ENROLL_GONE=['expired','not_pending','not_found','superseded','rejected'];
var enrollGeneration=0,enrollSnapshot=[],enrollOpenId='';
function enrollFeedback(id,text){var e=document.getElementById(id);if(e)e.textContent=text||'';}
function enrollTime(v){var d=new Date(v);return isNaN(d.getTime())?String(v||''):d.toLocaleString('zh-CN',{hour12:false});}
// R-V2-0102-GROUP-FIXES B：编组名规则提示全页只此一处定义（三处引用：CONSOLE_ERRORS、groupChoice、添加编组预检），
// 与 Hub newplat_groups.go 的 groupNameInvalidText 逐字相同（console_group_name_text_test.go 钉住）。
var GROUP_NAME_RULE_TEXT='编组名只能用 1～24 个字母、数字或下划线（可用中文、日文、韩文；不含空格、连字符、点号及其他符号）';
// 与 identity.NormalizeGroupName 同口径：去 Unicode 格式类字符（零宽等不可见字符）再去首尾空白。
function normalizeGroupName(s){return String(s==null?'':s).replace(/\p{Cf}/gu,'').trim();}
var CONSOLE_ERRORS={
  name_taken:'该名称已被你名下的 Agent 使用（不区分大小写），请换一个',
  group_name_taken:'这个编组名已被使用,请换一个',group_name_invalid:GROUP_NAME_RULE_TEXT,
  backup_failed:'销毁前备份数据卷失败,容器没有被删除,请稍后再试或联系管理员',params_invalid:'提交的内容不完整或格式不对,请刷新页面后重试',internal_error:'服务端出错了,请稍后再试',   // 以契约 4a8a7934 的第四节为准
  group_not_found:'所选编组不存在或已被删除,请刷新后重选',group_closed:'该编组已关闭添加,请换一个编组或新建',group_ambiguous:'编组只能二选一:选已有编组,或新建编组',   // 错误码以 Hub 的 g3-group-allowed 为准
  name_invalid:'名称只能用大小写字母和数字，2～32 位，且不能是渠道保留字',
  expired:'申请已超过 24 小时，已作废',
  not_pending:'该申请已被处理（已批准、已拒绝，或同设备的另一条已被批准）',
  not_found:'申请不存在',
  superseded:'同一设备的另一条申请已被批复，本条已作废',rejected:'该申请已被拒绝',
  not_owner:'这不是你名下的申请或 Agent',forbidden:'这不是你名下的 Agent',
  hosted_agent:'托管 Agent 请用托管操作（停用、销毁），不在这里吊销',origin_hosted:'托管 Agent 请用托管操作（停用、销毁），不在这里吊销',
  unauthenticated:'登录已失效，请重新登录',origin_mismatch:'请求来源不符，请刷新页面',
  combo_incompatible:'所选 CLI、LLM 和账号类型不兼容',combo_not_verified:'这个 CLI 与 LLM 的组合还没有验通，暂不能创建',forbidden_role:'你的角色不足以执行这个操作',plan_exceeds_quota:'所选资源套餐超出剩余额度',
  soft_quota_held:'磁盘保护已阻止启动，请联系业主处理；数据已保留',quota_exceeded:'配额不足，请联系管理员调整配额',node_no_capacity:'没有节点有足够的剩余资源',account_not_allowed:'你不能使用这个 LLM 账号',
  model_not_available:'所选模型当前没有在线节点支持，请换一个模型或稍后再试',model_not_supported:'这个 CLI 不支持指定模型，请选「默认」',   // 占位文案（B2，422），业主确认后替换
  node_offline:'该 Agent 所在节点离线，操作无法执行',invalid_state:'该 Agent 当前状态不允许这个操作',confirm_required:'这个操作需要先确认',
  upgrade_failed_rolled_back:'升级失败，已自动回滚到原版本',
  user_exists:'该用户 ID 或简称已被使用，请换一个',bad_request:'填写的内容不符合规则：用户 ID 2～32 位字母数字，简称 2～16 位字母数字',
  must_change_password:'请先修改初始密码，再使用平台管理',already_bound:'你已经绑定过飞书，无需再绑定',internal:'服务端出错了，请稍后再试'
};
var HOSTED_FAIL_REASONS={
  queue_timeout:'排队超时（超过 10 分钟）',pull_timeout:'拉取镜像超时（超过 30 分钟）',start_timeout:'启动超时（超过 5 分钟）',
  image_pull_failed:'拉取镜像失败',start_failed:'启动失败',credential_inject_failed:'凭据写入失败',node_offline:'节点离线',
  backup_failed:'销毁前备份数据卷失败，容器没有被删除',upgrade_failed_rolled_back:'升级失败，已自动回滚到原版本',invalid_state:'该 Agent 当前状态不允许这个操作',
  params_invalid:'提交的内容不完整或格式不对，请刷新页面后重试',not_owner:'这不是你名下的 Agent',confirm_required:'这个操作需要先确认',internal_error:'服务端出错了，请稍后再试'
};
function consoleErrorText(status,data){
  var code=data&&typeof data.error==='string'?data.error:'';
  if(code==='pairing_mismatch'){
    if(data&&data.rejected===true)return '错误次数过多，该申请已自动拒绝';
    var left=data&&Number.isFinite(data.remaining)?data.remaining:null;
    return '配对码不符'+(left===null?'':'（还可再试 '+left+' 次）');
  }
  if(code==='rate_limited'){var wait=data&&Number.isFinite(data.retry_after_s)?data.retry_after_s:null;return '操作过于频繁'+(wait===null?'，请稍后再试':'，请 '+wait+' 秒后再试');}
  if(code==='node_no_capacity'&&data&&Array.isArray(data.capacity_reasons)){
    var labels={cpu:'CPU',memory:'内存',disk:'磁盘',seat_limit:'席位数上限',load_unknown:'资源读数未知，暂停新建与启动'},parts=[];
    Object.keys(labels).forEach(function(k){if(data.capacity_reasons.indexOf(k)!==-1)parts.push(labels[k]);});
    if(parts.length)return '没有节点能容纳本次请求：'+parts.join('、');
  }
  if(code==='quota_exceeded'&&data&&data.remaining&&typeof data.remaining==='object'){   // 被触发的维度剩余为 0:按维度给具体文案
    var DIMS=[['agents','Agent 数量'],['vcpu','CPU'],['mem_gb','内存'],['disk_gb','磁盘']],used=[];
    DIMS.forEach(function(d){if(Number.isFinite(data.remaining[d[0]])&&data.remaining[d[0]]<=0)used.push(d[1]);});   // 契约把负数归 0;<=0 是组长采纳的防御写法;没有用完的维度时落到中性回退文案
    if(used.length)return '配额不足：'+used.join('、')+'已用完，请换小一点的规格或联系管理员调整配额';
  }
  return CONSOLE_ERRORS[code]||('操作失败（HTTP '+status+(code?'：'+code:'')+'）');
}
async function consolePost(path,body){
  try{
    var r=await fetch(path,{method:'POST',headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined});
    var data=null;try{data=await r.json();}catch(_){}
    if(r.ok)return {ok:true,text:'',data:data||{}};
    return {ok:false,status:r.status,text:consoleErrorText(r.status,data),code:data&&data.error||'',data:data||{}};
  }catch(err){return {ok:false,status:0,text:'请求失败: '+String(err&&err.message||err),code:''};}
}
function enrollCloseEditor(){
  enrollOpenId='';var ed=document.getElementById('enrollEditor');if(ed)ed.hidden=true;
  ['enrollCode','enrollName'].forEach(function(id){var i=document.getElementById(id);if(i)i.value='';});
}
// 编组可选已有,或就地新建(编组互锁取甲):选"新建编组…"出名字输入框,名字 1～24 个字母、数字或下划线(全局唯一由 Hub 判)。
// 🟡 新建时的请求字段名 NEW_GROUP_FIELD 是暂定值,待 opus50tc2k 的编组接口定稿后对齐(只改这一处)。
var NEW_GROUP='__new__',NEW_GROUP_RE=/^(?=.*[\p{L}\p{N}])[\p{L}\p{N}_]{1,24}$/u,NEW_GROUP_FIELD='new_group_name';
function groupAddNewOption(sel){var o=document.createElement('option');o.value=NEW_GROUP;o.textContent='新建编组…';sel.append(o);}
function groupWireNew(selId,boxId,inputId){
  var sel=document.getElementById(selId),box=document.getElementById(boxId);if(!sel||!box)return;
  sel.onchange=function(){box.hidden=sel.value!==NEW_GROUP;if(!box.hidden){var i=document.getElementById(inputId);if(i)i.focus();}};
  box.hidden=sel.value!==NEW_GROUP;
}
// 返回 {fields:{...}} 或 {error:'提示'}:不加入编组(默认,业主令:编组不是必须的) ⇒ {};已有编组 ⇒ {<existingKey>:code};新建 ⇒ {new_group_name:名}
function groupChoice(selId,inputId,existingKey){
  var v=document.getElementById(selId).value;
  if(v===NEW_GROUP){
    var n=normalizeGroupName(document.getElementById(inputId).value);
    if(!n)return {error:'请填写新编组的名字(1～24 个字母、数字或下划线)'};
    if(!NEW_GROUP_RE.test(n))return {error:GROUP_NAME_RULE_TEXT};
    var f={};f[NEW_GROUP_FIELD]=n;return {fields:f};
  }
  if(!v)return {fields:{}};
  var e={};e[existingKey]=v;return {fields:e};
}
function enrollFillGroups(){
  var sel=document.getElementById('enrollGroup');if(!sel)return;var keep=sel.value;sel.replaceChildren();
  var own=(groupSnapshot.groups||[]).filter(function(g){return g.can_manage;});
  var none=document.createElement('option');none.value='';none.textContent='不加入编组';sel.append(none);   // 默认项:编组不是必须的
  own.forEach(function(g){var o=document.createElement('option');o.value=g.code;o.textContent=g.short_name||'历史组';sel.append(o);});
  groupAddNewOption(sel);
  if(keep&&(keep===NEW_GROUP||own.some(function(g){return g.code===keep;})))sel.value=keep;
  groupWireNew('enrollGroup','enrollNewGroupBox','enrollNewGroup');
}
function enrollOpenEditor(app){
  enrollOpenId=app.application_id;var ed=document.getElementById('enrollEditor');if(!ed)return;
  document.getElementById('enrollEditorTitle').textContent='审核申请 · 来源 '+(app.source_ip||'未知')+' · '+enrollTime(app.requested_at);
  enrollFillGroups();enrollFeedback('enrollFeedback','');ed.hidden=false;
  document.getElementById('enrollCode').focus();
}
function renderEnroll(){
  var body=document.getElementById('enrollItems'),empty=document.getElementById('enrollEmpty');if(!body||!empty)return;
  body.replaceChildren();
  enrollSnapshot.forEach(function(app){
    var row=document.createElement('tr');row.className='enroll-row';row.dataset.applicationId=app.application_id;
    var fp=String(app.device_fingerprint||'');
    [app.source_ip||'',fp.slice(0,12),app.client_version||'',enrollTime(app.requested_at)].forEach(function(v,i){var td=document.createElement('td');td.textContent=v;if(i===1){td.title=fp;if(app.same_device_count>1){var same=document.createElement('span');same.className='enroll-same-device';same.textContent=' · 同一设备重复申请（共 '+app.same_device_count+' 条）';td.append(same);}}row.append(td);});
    var action=document.createElement('td'),open=document.createElement('button');open.type='button';open.className='enroll-open';open.textContent='审核';
    open.onclick=function(){enrollOpenEditor(app);};action.append(open);row.append(action);body.append(row);
  });
  empty.hidden=enrollSnapshot.length>0;
  if(enrollOpenId&&!enrollSnapshot.some(function(a){return a.application_id===enrollOpenId;})){enrollCloseEditor();enrollFeedback('enrollNotice','该申请已不在待审核列表(可能已处理,或同一设备的另一条已被批复)');}
}
async function refreshEnroll(){
  var generation=++enrollGeneration,status=document.getElementById('enrollStatus'),retry=document.getElementById('enrollRetry');
  if(!status||!retry)return null;
  status.textContent='自备 Agent 申请加载中…';retry.hidden=true;
  var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},groupFetchTimeoutMs);
  try{
    var r=await fetch(ENROLL_API.list,{cache:'no-store',signal:controller.signal});
    if(!r.ok){var detail=(await r.text()).trim();throw new Error('HTTP '+r.status+(detail?': '+detail:''));}
    var data=await r.json();if(!data||!Array.isArray(data.applications))throw new Error('响应格式无效');
    if(generation!==enrollGeneration)return null;
    enrollSnapshot=data.applications;renderEnroll();status.textContent='';return data;
  }catch(err){
    if(generation===enrollGeneration){enrollSnapshot=[];renderEnroll();document.getElementById('enrollEmpty').hidden=true;status.textContent='自备 Agent 申请加载失败: '+String(err&&err.name==='AbortError'?'请求超时':err&&err.message||err);retry.hidden=false;}
    return null;
  }finally{clearTimeout(timer);}
}
function enrollBusy(on){['enrollApprove','enrollReject'].forEach(function(id){var b=document.getElementById(id);if(b)b.disabled=on;});}
async function agentNameAvailable(name,feedback){
  // The legacy platform keeps its existing naming semantics.
  if(!FEATURE_NEWPLAT_NAME_CHECK)return true;
  var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},groupFetchTimeoutMs);
  try{
    var r=await fetch('/api/console/agent-name-used?name_lc='+encodeURIComponent(name.trim().toLowerCase()),{cache:'no-store',signal:controller.signal});
    if(!r.ok)throw new Error('HTTP '+r.status);
    var used=await r.json();if(typeof used!=='boolean')throw new Error('响应格式无效');
    if(used){enrollFeedback(feedback,'Agent 短名已被占用，请更换名称');return false;}
    return true;
  }catch(err){enrollFeedback(feedback,'短名查重失败，请重试：'+String(err&&err.message||err));return false;}
  finally{clearTimeout(timer);}
}
async function enrollApprove(){
  var code=document.getElementById('enrollCode').value.trim(),name=document.getElementById('enrollName').value.trim(),openedId=enrollOpenId;
  if(!code||!name){enrollFeedback('enrollFeedback','请填写客户端屏幕上的配对码和 Agent 名称');return;}
  var gc=groupChoice('enrollGroup','enrollNewGroup','group_code');
  if(gc.error){enrollFeedback('enrollFeedback',gc.error);return;}
  var abody=Object.assign({pairing_code:code,agent_name:name},gc.fields);
  enrollBusy(true);
  if(!await agentNameAvailable(name,'enrollFeedback')){enrollBusy(false);return;}
  var res=await consolePost(ENROLL_API.approve(openedId),abody);enrollBusy(false);
  if(!res.ok){var gone=ENROLL_GONE.indexOf(res.code)>=0||res.status===410||(res.code==='pairing_mismatch'&&res.data.rejected===true);if(!gone){enrollFeedback('enrollFeedback',res.text);return;}enrollCloseEditor();enrollFeedback('enrollNotice',res.text);refreshEnroll();return;}   // 申请保留、输入保留:业主改名/改码后可再点通过
  enrollCloseEditor();enrollFeedback('enrollNotice','');refreshEnroll();refreshRoster();refreshGroups('enroll');refreshAgents();
}
async function enrollReject(){
  if(!confirm('拒绝即踢走：该申请将作废,客户端需重新申请。确认拒绝？'))return;
  enrollBusy(true);var res=await consolePost(ENROLL_API.reject(enrollOpenId));enrollBusy(false);
  if(!res.ok){if(ENROLL_GONE.indexOf(res.code)<0&&res.status!==410){enrollFeedback('enrollFeedback',res.text);return;}enrollCloseEditor();enrollFeedback('enrollNotice',res.text);refreshEnroll();return;}
  enrollCloseEditor();enrollFeedback('enrollNotice','');refreshEnroll();
}
var rosterAgents=[],rosterGeneration=0;
async function refreshRoster(){
  var generation=++rosterGeneration;
  var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},groupFetchTimeoutMs);
  try{
    var r=await fetch(ENROLL_API.agents,{cache:'no-store',signal:controller.signal});
    if(!r.ok){var detail=(await r.text()).trim();throw new Error('HTTP '+r.status+(detail?': '+detail:''));}
    var d=await r.json();if(!d||!Array.isArray(d.agents))throw new Error('响应格式无效');
    if(generation!==rosterGeneration)return false;
    rosterAgents=d.agents.filter(function(a){return a&&a.agent_id;});renderRoster();enrollFeedback('rosterStatus','');return true;   // true＝这次读到并采用了最新列表；job 跟踪据此区分「行已不在」与「没读到列表」
  }catch(err){
    if(generation===rosterGeneration)enrollFeedback('rosterStatus','Agent 列表加载失败: '+String(err&&err.name==='AbortError'?'请求超时':err&&err.message||err));
    return false;
  }finally{clearTimeout(timer);}
}
function renderRoster(){
  var body=document.getElementById('rosterItems'),empty=document.getElementById('rosterEmpty');if(!body||!empty)return;
  body.replaceChildren();
  rosterAgents.forEach(function(a){
    var row=document.createElement('tr');row.className='roster-row';row.dataset.agentId=a.agent_id;
    var name=document.createElement('td');name.className='table-name';name.textContent=a.name||'';name.title=a.full_name||a.name||'';
    if(a.origin==='hosted'&&a.hosted&&typeof a.hosted.model==='string'){var ms=document.createElement('span');ms.className='roster-model';ms.textContent=' 模型：'+(a.hosted.model||'默认');name.append(ms);}   // B2：席位实际生效的模型（空串＝节点默认）
    if(a.origin==='hosted'&&a.hosted&&a.hosted.quota_mode==='soft'){var qs=document.createElement('span');qs.className='roster-quota';qs.textContent=' 无硬磁盘配额'+(a.hosted.quota_hold?'（磁盘保护，数据保留）':(a.hosted.quota_usage_unknown?'（磁盘测量暂不可用，暂停新建与启动）':(a.hosted.quota_warning?'（磁盘用量接近限额）':'')));name.append(qs);}
    name.title=(a.full_name||a.name||'')+name.textContent.slice(String(a.name||'').length);   // Ellipsis must retain model/quota notices in the full tooltip.
 var hs=a.origin==='hosted'?Object.assign({online:a.online},a.hosted||{},a.state==='suspended'?{state:'disabled'}:{}):null,st=document.createElement('td');   // 「是否停用」以顶层 state 为准(G3 口径):suspended ⇒ 已停用,不论有没有 hosted 子对象,也不论它说 running;hosted.state 只补运行细节
       // 托管生命周期在行里的 hosted 子对象(契约 v2:过渡形态)
    st.textContent=hostedOpInflight[a.agent_id]?hostedOpInflightText(hostedOpInflight[a.agent_id]):(hs?hostedStateText(hs):(a.state==='suspended'?'已停用':(a.online?'在线':'离线')));
    var action=document.createElement('td'),revoke=document.createElement('button');revoke.type='button';revoke.className='roster-revoke';revoke.textContent='吊销';revoke.hidden=a.origin==='hosted';
    if(hs)hostedOpButtons(a,hs).forEach(function(b){action.append(b);});
    revoke.onclick=async function(){
      if(!confirm('吊销 '+a.name+'：该 Agent 将在 5 秒内断开,凭据作废;重装后需重新申请。确认吊销？'))return;
      revoke.disabled=true;var res=await consolePost(ENROLL_API.revoke(a.agent_id));revoke.disabled=false;
      if(!res.ok){enrollFeedback('rosterFeedback',res.text);return;}
      enrollFeedback('rosterFeedback',res.data&&res.data.already_revoked?'已吊销':'');refreshRoster();refreshGroups('revoke');refreshAgents();
    };
    action.append(revoke);
    var kind=document.createElement('td'),host=document.createElement('td');kind.className='table-short';st.className='table-short';host.className='table-name';kind.textContent=a.origin==='hosted'?'托管':'自有';host.textContent=a.host||(a.hosted&&a.hosted.node_name)||'—';host.title=host.textContent;row.append(name,kind,host,st,action);body.append(row);
  });
  empty.hidden=rosterAgents.length>0;
}
// G3 · 托管 Agent 生成区、进度蒙版、托管生命周期操作(业主 2026-10-01 改序:托管先行)。
// 接口按 G4 契约 v2(runbooks/CONTRACT-G4-CONSOLE-API-DRAFT-20261001.md,草稿待冻结),全部集中在 HOSTED_API;托管行的生命周期状态
//    在 GET /api/console/agents 每行的 hosted 子对象里 {node_name,state,upgradable}(组长裁定:不另开读接口);Hub 掌握事实:
//    CLI×LLM 兼容与验通、套餐是否超额、节点可用与否都由应答给出,页面只据此置灰,不自己判定。
//    密钥永不出现:账号只显示名称与后四位。错误一律机器码,页面写中文。
// 账号包与账号登录「我的 LLM 账号」（R-V2-ACCOUNT-PER-USER＋R-V2-ACCOUNT-LOGIN-FLOW；业主文字即示意图）：
//    新增一行（LLM、方式＝账号登录或 API Key、邮箱或 Key）；列表（邮箱或 Key 末四位、LLM、方式、在用、状态、换 Key／重新登录、停用启用）。
//    账号登录＝codex 设备码：页面只显示可复制的链接与一次性码，用户自己在浏览器完成；凭证永不到浏览器。
var LLM_API={
  list:'/api/console/llm-accounts',register:'/api/console/llm-accounts',
  secret:function(id){return '/api/console/llm-accounts/'+encodeURIComponent(id)+'/secret';},
  state:function(id,on){return '/api/console/llm-accounts/'+encodeURIComponent(id)+(on?'/enable':'/disable');},
  login:'/api/console/llm-account-logins',
  loginGet:function(id){return '/api/console/llm-account-logins/'+encodeURIComponent(id);},
  loginCancel:function(id){return '/api/console/llm-account-logins/'+encodeURIComponent(id)+'/cancel';}
};
var LLM_ERRORS={
  account_name_taken:'你名下已有同名账号；要换凭据请在列表里点「重新登录」或「换 Key」',account_limit:'每人最多 20 个 LLM 账号',
  account_in_use:'该账号仍有 Agent 在用，不能停用',too_large:'内容过长',params_invalid:'填写的内容不完整或格式不对',
  email_invalid:'账号邮箱格式不对',login_in_progress:'你已有一个进行中的账号登录，请先完成或取消',
  login_rate_limited:'操作过于频繁，请 30 秒后再试',login_busy:'当前账号登录人数已满，请稍后再试',
  login_start_failed:'发起账号登录失败，请稍后再试',login_unavailable:'暂不支持账号登录',node_unsupported:'节点尚未升级，暂不支持账号登录',
  node_offline:'没有可用的节点，请稍后再试',not_found:'账号不存在或不是你名下的',combo_incompatible:'这个 LLM 不支持该方式'
};
var LLM_LOGIN_END={
  done:'已登录，账号已入池',expired:'已超时（15 分钟），请重新发起',cancelled:'已取消',
  failed:'登录未完成'
};
var LLM_LOGIN_REASONS={
  login_timeout:'登录超时',account_name_taken:'你名下已有同名账号，请在列表里对它点「重新登录」',account_limit:'账号数已达上限',
  node_offline:'节点离线',node_unsupported:'节点尚未升级',login_busy:'登录人数已满',credential_not_json:'登录结果格式不对',too_large:'登录结果过大'
};
var llmOpts=null,llmLoginId='',llmLoginTimer=null;
function llmErr(res){return LLM_ERRORS[res.code]||res.text;}
async function llmSend(method,path,body){
  try{
    var r=await fetch(path,{method:method,headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined});
    var data=null;try{data=await r.json();}catch(_){}
    if(r.ok)return {ok:true,data:data||{}};
    return {ok:false,status:r.status,code:data&&data.error||'',text:consoleErrorText(r.status,data)};
  }catch(err){return {ok:false,status:0,code:'',text:'请求失败: '+String(err&&err.message||err)};}
}
function llmMethods(llm){   // 方式＝该 LLM 在组合表里有的凭据形态：token_file＝账号登录（codex 设备码），api_key＝API Key
  var out=[];((llmOpts&&llmOpts.combos)||[]).forEach(function(c){
    if(c.llm!==llm)return;
    if(c.cred_kind==='token_file'&&c.cli==='codex'&&!out.some(function(x){return x.value==='account_login';}))out.push({value:'account_login',text:'账号登录'});
    if(c.cred_kind==='api_key'&&!out.some(function(x){return x.value==='api_key';}))out.push({value:'api_key',text:'API Key',cli:c.cli});
  });
  return out;
}
function llmRenderAdd(){
  var llms=[];((llmOpts&&llmOpts.combos)||[]).forEach(function(c){if(llms.indexOf(c.llm)<0)llms.push(c.llm);});
  hostedFill('llmAddLlm',llms.map(function(l){return {value:l,text:l};}),'请选择 LLM');
  llmRenderMethod();
}
function llmRenderMethod(){
  var llm=document.getElementById('llmAddLlm').value,ms=llmMethods(llm);
  hostedFill('llmAddMethod',ms.map(function(m){return {value:m.value,text:m.text};}),llm?'请选择方式':'请先选择 LLM');
  var m=document.getElementById('llmAddMethod').value;
  document.getElementById('llmAddEmailBox').hidden=m==='api_key';
  document.getElementById('llmAddKeyBox').hidden=m!=='api_key';
  document.getElementById('llmAddLabelBox').hidden=m!=='api_key';
  document.getElementById('llmTermsNote').hidden=m!=='account_login';
}
function llmRow(a){
  var tr=document.createElement('tr'),td=function(t){var c=document.createElement('td');c.textContent=t;tr.append(c);return c;};
  var login=a.method==='account_login';
  var account=td(login?(a.email||a.name):(a.last4?'…'+a.last4:a.name));account.className='table-name';account.title=account.textContent;
  td(a.llm);td(login?'账号登录':'API Key');td(String(a.in_use||0));td(a.state==='disabled'?'已停用':'可用');
  var ops=td(''),mk=function(text,fn){var b=document.createElement('button');b.type='button';b.textContent=text;b.onclick=fn;ops.append(b);return b;};
  if(login)mk('重新登录',function(){llmStartLogin({account_id:a.id,email:a.email||''});});
  else mk('换 Key',function(){   // 页内密码框（组长 LOGIN-IMPL-R1 第 9 条：不用 window.prompt 明文）
    if(ops.querySelector('.llm-rekey'))return;
    var box=document.createElement('span');box.className='llm-rekey';
    var inp=document.createElement('input');inp.type='password';inp.autocomplete='off';inp.placeholder='新的 API Key';
    var ok=document.createElement('button');ok.type='button';ok.textContent='确定';
    var no=document.createElement('button');no.type='button';no.textContent='取消';no.onclick=function(){inp.value='';box.remove();};
    ok.onclick=async function(){
      var k=inp.value.trim();if(!k){enrollFeedback('llmFeedback','请填写新的 API Key');return;}
      ok.disabled=true;var res=await llmSend('PUT',LLM_API.secret(a.id),{secret:k});k='';inp.value='';ok.disabled=false;
      if(!res.ok){enrollFeedback('llmFeedback',llmErr(res));return;}
      box.remove();var n=res.data&&res.data.in_use||0;
      enrollFeedback('llmFeedback','已换 Key'+(n>0?'；在跑的 '+n+' 个 Agent 须逐个「刷新凭据」才生效':''));llmRefresh();
    };
    box.append(inp,ok,no);ops.append(box);inp.focus();
  });
  mk(a.state==='disabled'?'启用':'停用',async function(){
    var res=await llmSend('POST',LLM_API.state(a.id,a.state==='disabled'));
    enrollFeedback('llmFeedback',res.ok?'':llmErr(res));llmRefresh();if(res.ok)refreshHostedOptions();
  });
  return tr;
}
async function llmRefresh(){
  var tb=document.getElementById('llmItems');if(!tb)return;
  try{
    var r=await fetch(LLM_API.list,{cache:'no-store'});if(!r.ok)throw new Error('HTTP '+r.status);
    var list=await r.json();if(!Array.isArray(list))throw new Error('响应格式无效');window.llmLast=list;
    tb.replaceChildren.apply(tb,list.map(llmRow));
    document.getElementById('llmEmpty').hidden=list.length>0;enrollFeedback('llmStatus','');
  }catch(err){enrollFeedback('llmStatus','加载 LLM 账号失败：'+String(err&&err.message||err));}
}
function llmShowLogin(v){
  var box=document.getElementById('llmLoginBox');if(!box)return;
  var active=v&&(v.state==='starting'||v.state==='waiting_user');
  box.hidden=!active;
  if(active){
    var a=document.getElementById('llmLoginUrl');a.textContent=v.url||'';a.href=(v.url&&v.url.indexOf('https://')===0)?v.url:'#';
    document.getElementById('llmLoginCode').textContent=v.user_code||'';
  }
}
function llmLoginStop(){if(llmLoginTimer){clearInterval(llmLoginTimer);llmLoginTimer=null;}llmLoginId='';}
function llmLoginEnded(v){
  llmShowLogin(null);llmLoginStop();
  var msg=LLM_LOGIN_END[v.state]||v.state;
  if(v.state==='failed'&&v.reason)msg+='：'+(LLM_LOGIN_REASONS[v.reason]||v.reason);
  if(v.state==='done'&&v.reason==='email_mismatch')msg+='（注意：实际登录的账号与填写的邮箱不一致）';
  enrollFeedback('llmFeedback',msg);
  if(v.state==='done'){llmRefresh();refreshHostedOptions();}
}
async function llmPollLogin(){
  if(!llmLoginId)return;
  if(!document.getElementById('llmLoginBox')){llmLoginStop();return;}
  try{
    var r=await fetch(LLM_API.loginGet(llmLoginId),{cache:'no-store'});if(!r.ok)return;
    var v=await r.json();
    if(v.state==='starting'||v.state==='waiting_user')llmShowLogin(v);else if(v.state==='completing'){llmShowLogin(null);enrollFeedback('llmFeedback','登录完成，正在入池…');}else llmLoginEnded(v);
  }catch(_){}
}
async function llmStartLogin(body){
  if(body.account_id&&!body.email){var e=prompt('输入要登录的账号邮箱');if(!e)return;body.email=e;}
  var res=await llmSend('POST',LLM_API.login,body);
  if(!res.ok){enrollFeedback('llmFeedback',llmErr(res));return;}
  enrollFeedback('llmFeedback','');llmLoginId=String(res.data.id||'');llmShowLogin(res.data);
  if(llmLoginTimer)clearInterval(llmLoginTimer);llmLoginTimer=setInterval(llmPollLogin,3000);
}
async function llmAdd(){
  var llm=document.getElementById('llmAddLlm').value,m=document.getElementById('llmAddMethod').value;
  if(!llm||!m){enrollFeedback('llmFeedback','请选择 LLM 和方式');return;}
  if(m==='account_login'){
    var email=document.getElementById('llmAddEmail').value.trim();
    if(!email){enrollFeedback('llmFeedback','请填写账号邮箱');return;}
    await llmStartLogin({llm:llm,email:email});return;
  }
  var ki=document.getElementById('llmAddKey'),key=ki.value.trim();
  if(!key){enrollFeedback('llmFeedback','请填写 API Key');return;}
  var cli=(llmMethods(llm).filter(function(x){return x.value==='api_key';})[0]||{}).cli||'';
  // 名字不含任何密钥内容（管理员看得到名字；组长 LOGIN-IMPL-R1 第 1 条）：用户自填标签，不填则「LLM＋序号」
  var li=document.getElementById('llmAddLabel'),label=li.value.trim();
  if(!label){var n=1,names={};((window.llmLast||[])).forEach(function(a){names[a.name]=1;});while(names[llm+' API Key '+n])n++;label=llm+' API Key '+n;}
  var res=await llmSend('POST',LLM_API.register,{name:label,kind:'api_key',cli:cli,llm:llm,secret:key});
  ki.value='';key='';if(res.ok)li.value='';
  if(!res.ok){enrollFeedback('llmFeedback',llmErr(res));return;}
  enrollFeedback('llmFeedback','已新增');llmRefresh();refreshHostedOptions();
}
function llmCopy(id){
  var t=document.getElementById(id);var text=t?t.textContent:'';if(!text)return;
  if(navigator.clipboard)navigator.clipboard.writeText(text).then(function(){enrollFeedback('llmFeedback','已复制');},function(){enrollFeedback('llmFeedback','复制失败，请手动选中复制');});
}
function llmAcctMount(){
  if(!document.getElementById('llmAccounts'))return;
  document.getElementById('llmRefresh').onclick=function(){llmRefresh();refreshHostedOptions();};   // 选项与托管生成区共用一次加载（不另取）
  document.getElementById('llmAddLlm').onchange=llmRenderMethod;document.getElementById('llmAddMethod').onchange=llmRenderMethod;
  document.getElementById('llmAddBtn').onclick=llmAdd;
  document.getElementById('llmLoginUrlCopy').onclick=function(){llmCopy('llmLoginUrl');};
  document.getElementById('llmLoginCodeCopy').onclick=function(){llmCopy('llmLoginCode');};
  document.getElementById('llmLoginCancel').onclick=async function(){
    if(!llmLoginId)return;var id=llmLoginId;var res=await llmSend('POST',LLM_API.loginCancel(id));
    if(res.ok)llmLoginEnded(res.data);else enrollFeedback('llmFeedback',llmErr(res));
  };
  if(hostedOptions){llmOpts=hostedOptions;llmRenderAdd();}llmRefresh();
}
var HOSTED_API={
  options:'/api/console/hosted/options',
  create:'/api/console/hosted/agents',
  job:function(id){return '/api/console/hosted/jobs/'+encodeURIComponent(id);},
  op:function(id,op){return '/api/console/hosted/agents/'+encodeURIComponent(id)+'/'+op;}
};
var HOSTED_STAGES=[['queued','排队'],['pulling','拉镜像'],['starting','启动'],['online','上线']];
var hostedOptions=null,hostedOptionsGeneration=0,hostedJobTimer=null,hostedPollMs=2000;
function hostedStateText(hs){
  if(!hs.state)return hs.online?'在线':'离线';   // 后端尚未给生命周期状态时,只显示在线与否,不编造状态
  var t={running:'运行中',disabled:'已停用',abnormal:'异常',busy:'处理中…'}[hs.state]||hs.state;
  return t+(hs.upgradable&&hs.state!=='busy'?'（可升级）':'');
}
function hostedFill(id,items,placeholder){
  var sel=document.getElementById(id);if(!sel)return;var keep=sel.value;sel.replaceChildren();
  var ph=document.createElement('option');ph.value='';ph.textContent=placeholder;sel.append(ph);
  items.forEach(function(it){var o=document.createElement('option');o.value=it.value;o.textContent=it.text;o.disabled=!!it.disabled;sel.append(o);});
  if(keep&&items.some(function(it){return it.value===keep&&!it.disabled;}))sel.value=keep;
}
function hostedModelList(opts){
  var out=[];(Array.isArray(opts.models)?opts.models:[]).forEach(function(m){
    if(typeof m==='string'&&m&&out.indexOf(m)<0)out.push(m);});   // B2 契约：options.models＝字符串数组（在线节点并集、已去重；无则 []）；只认字符串
  return out;
}
function hostedNodeCapacityText(n){
  var c=n.seat_capacity;
  if(!c||c.version!==1)return n.quota_mode==='soft'?'【未发布席位容量规则】':'';
  if(!c.known)return '【容量规则 v1：读数未知，暂停新建与启动】';
  function amount(d,unit){return d&&Number.isFinite(d.available)?String(Number((d.available/unit).toFixed(2))):'未知';}
  var names={cpu:'CPU',memory:'内存',disk:'磁盘',seat_limit:'节点席位上限',load_unknown:'容量读数未知',policy_invalid:'容量配置无效'};
  var reason=(Array.isArray(c.reasons)?c.reasons:[]).map(function(r){return names[r]||'容量读数未知';});
  return '【容量规则 v1：容量 '+c.total_slots+' 席，已占 '+c.occupied+'，可新增 '+c.available_slots+
    '；CPU 可用 '+amount(c.cpu,1000)+' 核／内存 '+amount(c.memory,1073741824)+'GiB／盘 '+amount(c.disk,1073741824)+'GiB'+
    (reason.length?'；拒绝原因：'+reason.join('、'):'')+'】';
}
function renderHostedForm(){
  var opts=hostedOptions;if(!opts)return;
  var combos=opts.combos||[],clis=[];combos.forEach(function(c){if(clis.indexOf(c.cli)<0)clis.push(c.cli);});
  hostedFill('hostedNode',(opts.nodes||[]).map(function(n){return {value:n.id,text:n.name+'（剩余 '+n.free_mem_gb+'G / '+n.free_vcpu+'C'+(n.free_disk_gb!==undefined?' / 盘 '+n.free_disk_gb+'G':'')+'）'+(n.quota_mode==='soft'?'【无硬磁盘配额】':'')+hostedNodeCapacityText(n)+(n.online?'':'（离线）'),disabled:!n.online||n.quota_eligible===false};}),'自动');
  hostedFill('hostedCli',clis.map(function(c){var ok=combos.some(function(x){return x.cli===c&&x.verified;});return {value:c,text:c+(ok?'':'（未验通）'),disabled:!ok};}),'请选择 CLI');
  renderHostedLlm();
  hostedFill('hostedPlan',(opts.plans||[]).map(function(p){return {value:p.id,text:p.name+(p.fits?'':'（超出剩余额度）'),disabled:!p.fits};}),'请选择资源套餐');
  var models=hostedModelList(opts);   // B2：可选模型由节点上报、Hub 汇总进 options.models；选「默认」＝请求不带 model，沿用节点默认（占位文案，业主确认后替换）
  hostedFill('hostedModel',models.map(function(m){return {value:m,text:m};}),models.length?'默认':'默认（当前没有可选模型）');
  var own=(groupSnapshot.groups||[]).filter(function(g){return g.can_manage;});
  var hg=document.getElementById('hostedGroup'),wasNew=hg&&hg.value===NEW_GROUP;
  hostedFill('hostedGroup',own.map(function(g){return {value:g.code,text:g.short_name||'历史组'};}),'不加入编组');
  if(hg){groupAddNewOption(hg);if(wasNew)hg.value=NEW_GROUP;}
  groupWireNew('hostedGroup','hostedNewGroupBox','hostedNewGroup');
  var rem=(opts.quota&&opts.quota.remaining)||{};
  document.getElementById('hostedQuota').textContent='剩余额度:Agent '+rem.agents+' 个 · vCPU '+rem.vcpu+' · 内存 '+rem.mem_gb+'G · 磁盘 '+rem.disk_gb+'G';
}
// combos 是 CLI×LLM×凭据形态(cred_kind)的唯一事实源:不在表里=不兼容(不列);verified=false=未验通(置灰)。
function renderHostedLlm(){
  var opts=hostedOptions||{},cli=document.getElementById('hostedCli').value,seen=[];
  var rows=(opts.combos||[]).filter(function(c){return c.cli===cli;}),llms=[];
  rows.forEach(function(c){if(seen.indexOf(c.llm)<0){seen.push(c.llm);llms.push({value:c.llm,ok:rows.some(function(x){return x.llm===c.llm&&x.verified;})});}});
  hostedFill('hostedLlm',llms.map(function(l){return {value:l.value,text:l.value+(l.ok?'':'（未验通）'),disabled:!l.ok};}),cli?'请选择 LLM':'请先选择 CLI');
  renderHostedAccounts();
}
function renderHostedAccounts(){
  var opts=hostedOptions||{},cli=document.getElementById('hostedCli').value,llm=document.getElementById('hostedLlm').value;
  var rows=(opts.accounts||[]).filter(function(a){return a.llm===llm;});
  // 账号可选 ⇔ 存在 (该 CLI, 该 LLM, 该账号的凭据形态) 且已验通的组合
  // 账号包：同一账号本人可多席共用——in_use>0 时选项末尾提示「（已被 N 个 Agent 使用）」，只提示不拦（组长 IMPL-R1 第 5 条）
  var items=rows.map(function(a){var ok=(opts.combos||[]).some(function(c){return c.cli===cli&&c.llm===llm&&c.verified&&(!a.kind||c.cred_kind===a.kind);});return {value:a.id,text:a.name+'（…'+a.last4+'）'+(ok?'':'（未验通）')+(a.in_use>0?'（已被 '+a.in_use+' 个 Agent 使用）':''),disabled:!ok};});
  hostedFill('hostedAccount',items,!llm?'请先选择 LLM':(rows.length?'请选择账号':'（该 LLM 暂无可用团队账号）'));
  renderHostedAccountWarn();
}
// R-V2-0103-SMALLFIXES B：所选账号是 token_file 且已有 Agent 在用 ⇒ 提示同一登录态共用会互相顶掉；只提示不拦、不改请求体。
var HOSTED_SHARED_LOGIN_WARN='同一登录态多个 Agent 共用可能互相顶掉，建议一号一席';
function renderHostedAccountWarn(){
  var el=document.getElementById('hostedAccountWarn'),sel=document.getElementById('hostedAccount');if(!el||!sel)return;
  var id=sel.value,a=((hostedOptions||{}).accounts||[]).find(function(x){return x.id===id;});
  var show=!!a&&a.kind==='token_file'&&a.in_use>0;
  el.textContent=show?HOSTED_SHARED_LOGIN_WARN:'';el.hidden=!show;
}
async function refreshHostedOptions(){
  if(!FEATURE_HOSTED||!document.getElementById('hostedForm'))return null;
  var generation=++hostedOptionsGeneration,status=document.getElementById('hostedStatus'),retry=document.getElementById('hostedRetry'),form=document.getElementById('hostedForm');
  if(!status||!retry||!form)return null;
  status.textContent='托管选项加载中…';retry.hidden=true;
  var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},groupFetchTimeoutMs);
  try{
    var r=await fetch(HOSTED_API.options,{cache:'no-store',signal:controller.signal});
    if(!r.ok){var detail=(await r.text()).trim();throw new Error('HTTP '+r.status+(detail?': '+detail:''));}
    var data=await r.json();if(!data||!Array.isArray(data.combos)||!Array.isArray(data.plans))throw new Error('响应格式无效');
    if(generation!==hostedOptionsGeneration)return null;
    hostedOptions=data;form.hidden=false;status.textContent='';renderHostedForm();llmOpts=data;if(document.getElementById('llmAddLlm'))llmRenderAdd();return data;
  }catch(err){
    if(generation===hostedOptionsGeneration){hostedOptions=null;form.hidden=true;status.textContent='托管选项加载失败: '+String(err&&err.name==='AbortError'?'请求超时':err&&err.message||err);retry.hidden=false;}
    return null;
  }finally{clearTimeout(timer);}
}
function hostedCreateFailText(reason,reasons){
  if(reason==='node_no_capacity')return consoleErrorText(409,{error:reason,capacity_reasons:reasons});
  return HOSTED_FAIL_REASONS[reason]||('原因码 '+(reason||'未知'));
}
function hostedMaskRender(name,stage,failReason,lastStage,reasons){
  var box=document.getElementById('hostedMaskBox');if(!box)return;box.replaceChildren();
  var title=document.createElement('h3');title.textContent='创建 Agent：'+name;box.append(title);
  var at=HOSTED_STAGES.findIndex(function(x){return x[0]===(stage==='failed'?lastStage:stage);});
  HOSTED_STAGES.forEach(function(x,i){
    var row=document.createElement('div');row.className='hosted-stage';row.dataset.stage=x[0];
    var state=stage==='failed'?(i<at?'done':(i===at?'failed':'todo')):(stage==='online'?'done':(i<at?'done':(i===at?'current':'todo')));
    row.dataset.state=state;row.textContent=(state==='done'?'✓ ':state==='failed'?'✗ ':state==='current'?'… ':'○ ')+x[1];box.append(row);
  });
  var line=document.createElement('div');line.id='hostedMaskResult';
  if(stage==='failed')line.textContent='创建失败：'+(failReason==='node_no_capacity'?hostedCreateFailText(failReason,reasons):(HOSTED_FAIL_REASONS[failReason]||('创建失败（原因码 '+(failReason||'未知')+'）')));
  else if(stage==='online')line.textContent='已上线';
  var hint=document.createElement('div');hint.className='group-feedback';hint.textContent='点击任意处关闭（不影响后台创建）';
  box.append(line,hint);
}
function hostedMaskHide(){var m=document.getElementById('hostedMask');if(m)m.hidden=true;}
async function hostedTrackJob(jobId,name){
  var mask=document.getElementById('hostedMask');if(!mask)return;mask.hidden=false;
  var lastStage='queued';hostedMaskRender(name,'queued','',lastStage);
  clearTimeout(hostedJobTimer);
  async function tick(){
    if(!document.getElementById('hostedMask'))return;   // 面板已关
    var stage='',reason='';
    try{
      var r=await fetch(HOSTED_API.job(jobId),{cache:'no-store'});
      if(!r.ok)throw new Error('HTTP '+r.status);
      var d=await r.json();stage=String(d.stage||'');reason=String(d.reason||'');
    }catch(err){hostedJobTimer=setTimeout(tick,hostedPollMs);return;}   // 网络抖动:继续轮询,不当成失败
    if(stage==='failed'){hostedMaskRender(name,'failed',reason,lastStage,d.capacity_reasons);enrollFeedback('hostedFeedback','创建 '+name+' 失败：'+hostedCreateFailText(reason,d.capacity_reasons));return;}
    if(HOSTED_STAGES.some(function(x){return x[0]===stage;}))lastStage=stage;
    hostedMaskRender(name,stage,'',lastStage);
    if(stage==='online'){enrollFeedback('hostedFeedback',name+' 已上线');refreshGroups('hosted');refreshAgents();refreshRoster();refreshHostedOptions();return;}
    hostedJobTimer=setTimeout(tick,hostedPollMs);
  }
  tick();
}
// 托管生命周期操作 job 化（R-V2-SEAT-ITEMS 包 C2，Hub 侧 A1）：点升级／重启／停用／启用／销毁后，POST 返回 202＋{job_id}（入队前的非法状态仍是同步 422 invalid_state）；
// 页面在该 Agent 行里显示「<操作>中…」并轮询 GET jobs/{job_id}：failed ⇒ 失败（中文原因＋原因码）；completed ⇒ 成功并刷新；queued／running ⇒ 进行中；契约之外的状态名连续 5 次 ⇒ 可见提示并停止跟踪（不替 Hub 编阶段名，也不静默等满 15 分钟）。
// 兼容：POST 若仍是同步成功（无 job_id），按旧口径直接刷新。进行中状态存在内存表里，行重绘（15 秒刷新、列表重取）不丢；单个 job 最多轮询 15 分钟。
var HOSTED_OPS={upgrade:'升级',restart:'重启',disable:'停用',enable:'启用',destroy:'销毁'};
// 状态名与失败码以 A1 契约为准（runbooks/CONTRACT-R-V2-SEAT-A1-JOBVIEW-*.md）：lifecycle job 只有 queued／running／completed／failed 四态；restart／enable 的 running 含等 Agent 重连。
var HOSTED_OP_RUNNING=['queued','running'],HOSTED_OP_UNKNOWN_MAX=5;   // 连续 5 次拿到契约之外的状态名 ⇒ 给可见提示并停止跟踪，不静默等满 15 分钟
var hostedOpInflight={},HOSTED_OP_MAX_MS=15*60*1000;
function hostedOpInflightText(inf){
  return HOSTED_OPS[inf.op]+'中…'+(inf.stage==='queued'?'（排队）':'');
}
function hostedOpFail(inf,reason,reasons){
  if(reason==='node_no_capacity')return HOSTED_OPS[inf.op]+' '+inf.name+' 失败：'+consoleErrorText(409,{error:reason,capacity_reasons:reasons});
  return HOSTED_OPS[inf.op]+' '+inf.name+' 失败：'+(Object.prototype.hasOwnProperty.call(HOSTED_FAIL_REASONS,reason)?HOSTED_FAIL_REASONS[reason]:'操作未成功')+'（原因码 '+(reason||'未知')+'）';
}
function hostedOpTrack(a,op,jobId){
  var inf={op:op,name:a.name||'',jobId:jobId,stage:'queued',started:Date.now(),timer:null};
  hostedOpInflight[a.agent_id]=inf;renderRoster();
  function end(){if(hostedOpInflight[a.agent_id]===inf)delete hostedOpInflight[a.agent_id];}
  async function tick(){
    if(hostedOpInflight[a.agent_id]!==inf)return;
    if(!document.getElementById('rosterItems')){end();return;}   // 面板已关
    if(Date.now()-inf.started>HOSTED_OP_MAX_MS){end();enrollFeedback('rosterFeedback',HOSTED_OPS[op]+' '+inf.name+'：仍在处理，请稍后刷新查看');renderRoster();return;}
    var stage='',reason='';
    try{
      var r=await fetch(HOSTED_API.job(jobId),{cache:'no-store'});
      if(!r.ok)throw new Error('HTTP '+r.status);
      var d=await r.json();stage=String(d.stage||'');reason=String(d.reason||'');
    }catch(err){inf.timer=setTimeout(tick,hostedPollMs);return;}   // 网络抖动：继续轮询，不当成失败
    if(hostedOpInflight[a.agent_id]!==inf)return;
    if(stage==='failed'){end();enrollFeedback('rosterFeedback',hostedOpFail(inf,reason,d.capacity_reasons));renderRoster();refreshRoster();return;}
    if(stage==='completed'){   // 成功终态只按 A1 契约判定：前端不猜、不替后端兜 busy／销毁的错
      end();enrollFeedback('rosterFeedback',HOSTED_OPS[op]+' '+inf.name+' 已完成');renderRoster();refreshRoster();refreshGroups('hosted-op');refreshAgents();return;
    }
    if(HOSTED_OP_RUNNING.indexOf(stage)<0){
      inf.unknown=(inf.unknown||0)+1;
      if(inf.unknown>=HOSTED_OP_UNKNOWN_MAX){end();enrollFeedback('rosterFeedback',HOSTED_OPS[op]+' '+inf.name+'：收到无法识别的任务状态（'+(stage||'空')+'），请刷新页面查看结果');renderRoster();refreshRoster();return;}
    }else inf.unknown=0;
    inf.stage=stage;renderRoster();inf.timer=setTimeout(tick,hostedPollMs);
  }
  tick();
}
async function hostedCreate(){
  var v=function(id){return document.getElementById(id).value.trim();};
  var body={name:v('hostedName'),node_id:v('hostedNode')||'auto',cli:v('hostedCli'),llm:v('hostedLlm'),account_id:v('hostedAccount'),plan_id:v('hostedPlan')};
  var softConsent=document.getElementById('hostedAllowSoft');if(softConsent&&softConsent.checked)body.allow_soft=true;
  var model=v('hostedModel');if(model)body.model=model;   // 不选＝不带键（老形态）
  var fillMsg='请填写名称并选择 CLI、LLM、账号和资源套餐';
  if(!body.name||!body.cli||!body.llm||!body.account_id||!body.plan_id){enrollFeedback('hostedFeedback',fillMsg);return;}
  var gc=groupChoice('hostedGroup','hostedNewGroup','group_id');
  if(gc.error){enrollFeedback('hostedFeedback',gc.error);return;}
  Object.assign(body,gc.fields);
  var btn=document.getElementById('hostedCreateBtn');btn.disabled=true;
  if(!await agentNameAvailable(body.name,'hostedFeedback')){btn.disabled=false;return;}
  var res=await consolePost(HOSTED_API.create,body);btn.disabled=false;
  if(!res.ok){enrollFeedback('hostedFeedback',res.text);return;}   // 输入保留,业主改名/改选后可再点创建
  enrollFeedback('hostedFeedback','');document.getElementById('hostedName').value='';
  hostedTrackJob(String(res.data.job_id||''),body.name);
}
function hostedOpButtons(a,hs){
  if(!FEATURE_HOSTED)return [];
  var name=a.name,busy=hs.state==='busy'||!!hostedOpInflight[a.agent_id],list=[];
  var ops=hs.state==='disabled'
    ?[['enable','启用',true],['destroy','销毁',true]]   // 停用中:容器已停,重启无意义;暂停中不能升级,须先启用(f0fe9794)——给了也只会被 Hub 拒绝
    :[['upgrade','升级',false],['restart','重启',false],['disable','停用',true],['destroy','销毁',true]];
  ops.forEach(function(d){
    var b=document.createElement('button');b.type='button';b.className='hosted-op';b.dataset.op=d[0];b.textContent=hostedOpInflight[a.agent_id]&&hostedOpInflight[a.agent_id].op===d[0]?HOSTED_OPS[d[0]]+'中':d[1];b.disabled=busy;   // 进行中态按钮字（占位，业主确认后替换）：被点的那个按钮写「停用中／启用中／重启中／升级中／销毁中」
   
    b.onclick=async function(){
      var body={};
      if(d[0]==='destroy'){if(!confirm('销毁 '+name+'：容器将被删除,凭据立即吊销;数据卷会先备份一次并保留 14 天,到期删除;备份不占你的配额。确认销毁？'))return;body.confirm=true;}
      if(d[0]==='disable'){if(!confirm('停用 '+name+'：容器将停止,数据卷保留,可再启用;该 Agent 离线且凭据暂停、无法再接入;停用期间仍计配额。确认停用？'))return;body.confirm=true;}
      list.forEach(function(x){x.disabled=true;});
      var res=await consolePost(HOSTED_API.op(a.agent_id,d[0]),body);
      if(!res.ok){enrollFeedback('rosterFeedback',res.text);list.forEach(function(x){x.disabled=busy;});if(res.code==='invalid_state')refreshRoster();return;}   // 状态在别处已变：重取，让按钮跟上真实状态
      enrollFeedback('rosterFeedback','');
      var jobId=res.data&&typeof res.data.job_id==='string'?res.data.job_id:'';
      if(jobId){hostedOpTrack(a,d[0],jobId);return;}
      refreshRoster();refreshGroups('hosted-op');refreshAgents();
    };
    list.push(b);
  });
  return list;
}
function mountEnrollPanels(pane){
  var anchor=pane.querySelector('#group-status');if(!anchor)return;
  anchor.insertAdjacentHTML('beforebegin',(FEATURE_SELFHOST_REVIEW?'<section id=enrollReview class="group-block"><div class=group-toolbar><h3>自备 Agent 审核</h3><span><button id=enrollRefresh type=button>刷新</button></span></div><div class=console-table-scroll tabindex=0 role=region aria-label="表格，可横向滚动"><table id=enrollTable class=group-table><thead><tr><th>IP 来源</th><th>设备指纹</th><th>客户端版本</th><th>申请时间</th><th>操作</th></tr></thead><tbody id=enrollItems></tbody></table></div><div id=enrollEmpty hidden>暂无待审核的自备 Agent 申请。</div><div id=enrollStatus role=status></div><button id=enrollRetry type=button hidden>重试加载</button><div id=enrollNotice class=group-feedback role=status></div><section id=enrollEditor class=enroll-editor hidden><h4 id=enrollEditorTitle></h4><label>配对码 <input id=enrollCode maxlength=6 inputmode=numeric autocomplete=off placeholder="照客户端屏幕填写 6 位配对码"></label><label>Agent 名称 <input id=enrollName autocomplete=off placeholder="大小写字母和数字"></label><label>Agent 编组 <select id=enrollGroup></select></label><label id=enrollNewGroupBox hidden>新编组名 <input id=enrollNewGroup autocomplete=off placeholder="1～24 个字母、数字或下划线"></label><button id=enrollApprove type=button>通过</button><button id=enrollReject type=button>拒绝</button><button id=enrollCancel type=button>收起</button><div id=enrollFeedback class=group-feedback></div></section></section>':'')+'<section id=hostedCreate class="group-block"><div class=group-toolbar><h3>托管 Agent 生成</h3><span><button id=hostedRefresh type=button>刷新</button></span></div><div id=hostedStatus role=status></div><button id=hostedRetry type=button hidden>重试加载</button><div id=hostedForm hidden><label>节点 <select id=hostedNode></select></label><label><input id=hostedAllowSoft type=checkbox>允许使用无硬磁盘配额的过渡节点（可能超用、停席或影响共享磁盘）</label><label>CLI <select id=hostedCli></select></label><label>LLM <select id=hostedLlm></select></label><label>LLM 账号 <select id=hostedAccount></select></label><div id=hostedAccountWarn class=group-feedback role=status hidden></div><label>运行资源套餐 <select id=hostedPlan></select></label><label>模型 <select id=hostedModel></select></label><label>Agent 名称 <input id=hostedName autocomplete=off placeholder="大小写字母和数字"></label><label>Agent 编组 <select id=hostedGroup></select></label><label id=hostedNewGroupBox hidden>新编组名 <input id=hostedNewGroup autocomplete=off placeholder="1～24 个字母、数字或下划线"></label><button id=hostedCreateBtn type=button>创建</button><div id=hostedQuota role=status></div><div id=hostedFeedback class=group-feedback></div></div></section><section id=llmAccounts class="group-block"><div class=group-toolbar><h3>我的 LLM 账号</h3><span><button id=llmRefresh type=button>刷新</button></span></div><div id=llmAddRow><label>LLM <select id=llmAddLlm></select></label><label>方式 <select id=llmAddMethod></select></label><label id=llmAddEmailBox>账号邮箱 <input id=llmAddEmail autocomplete=off placeholder="登录用的账号邮箱"></label><label id=llmAddKeyBox hidden>API Key <input id=llmAddKey type=password autocomplete=off></label><label id=llmAddLabelBox hidden>标签（可选） <input id=llmAddLabel maxlength=64 autocomplete=off placeholder="不填则按 LLM＋序号"></label><button id=llmAddBtn type=button>新增</button></div><p class=group-feedback id=llmTermsNote hidden>账号登录使用你自己的订阅账号；订阅类账号用于平台的条款由你自行判断。同一账号被多个 Agent 共用时可能互相顶掉登录，建议一号一席。</p><section id=llmLoginBox class="group-block" hidden><div>1. 在你自己的浏览器打开：<a id=llmLoginUrl target=_blank rel="noopener noreferrer"></a> <button id=llmLoginUrlCopy type=button>复制链接</button></div><div>2. 登录后输入一次性码：<code id=llmLoginCode></code> <button id=llmLoginCodeCopy type=button>复制码</button></div><div id=llmLoginNote style="font-size:12px;color:#666">链接与码 15 分钟内有效，只显示给你本人；完成后此处会自动更新。</div><button id=llmLoginCancel type=button>取消登录</button></section><div class=console-table-scroll tabindex=0 role=region aria-label="表格，可横向滚动"><table id=llmTable class=group-table><thead><tr><th>邮箱 / Key</th><th>LLM</th><th>方式</th><th>在用</th><th>状态</th><th>操作</th></tr></thead><tbody id=llmItems></tbody></table></div><div id=llmEmpty hidden>还没有 LLM 账号。</div><div id=llmStatus role=status></div><div id=llmFeedback class=group-feedback role=status></div></section><section id=agentRoster class="group-block"><div id=rosterToolbar class=group-toolbar><h3>Agent 列表</h3></div><div class=console-table-scroll tabindex=0 role=region aria-label="表格，可横向滚动"><table id=rosterTable class=group-table><thead><tr><th>Agent</th><th>类型</th><th>主机</th><th>状态</th><th>操作</th></tr></thead><tbody id=rosterItems></tbody></table></div><div id=rosterStatus role=status></div><div id=rosterEmpty hidden>没有自己的 Agent。</div><div id=rosterFeedback class=group-feedback></div></section>');
  if(FEATURE_SELFHOST_REVIEW){
    document.getElementById('enrollRefresh').onclick=refreshEnroll;document.getElementById('enrollRetry').onclick=refreshEnroll;
    document.getElementById('enrollApprove').onclick=enrollApprove;document.getElementById('enrollReject').onclick=enrollReject;
    document.getElementById('enrollCancel').onclick=enrollCloseEditor;
  }
  if(!FEATURE_HOSTED){var hc=pane.querySelector('#hostedCreate');if(hc)hc.remove();var la=pane.querySelector('#llmAccounts');if(la)la.remove();refreshRoster();if(FEATURE_SELFHOST_REVIEW)refreshEnroll();var rt0=setInterval(function(){if(!document.getElementById('rosterItems')){clearInterval(rt0);return;}refreshRoster();},15000);return;}
  var mask=document.createElement('div');mask.id='hostedMask';mask.hidden=true;mask.innerHTML='<div id=hostedMaskBox class=hosted-mask-box></div>';mask.onclick=hostedMaskHide;pane.append(mask);
  document.getElementById('hostedRefresh').onclick=refreshHostedOptions;document.getElementById('hostedRetry').onclick=refreshHostedOptions;
  document.getElementById('hostedCli').onchange=renderHostedLlm;document.getElementById('hostedLlm').onchange=renderHostedAccounts;document.getElementById('hostedAccount').onchange=renderHostedAccountWarn;
  document.getElementById('hostedCreateBtn').onclick=hostedCreate;
  llmAcctMount();
  refreshRoster();if(FEATURE_SELFHOST_REVIEW)refreshEnroll();refreshHostedOptions();
  var rosterTimer=setInterval(function(){if(!document.getElementById('rosterItems')){clearInterval(rosterTimer);return;}refreshRoster();},15000);
}
// 平台管理 Tab(组长令 2026-10-01:外壳 + 第一期的「新用户注册邀请」,示意图「平台管理 Tab」)。
// 入口只发给管理用户(服务端按角色下发);可见面不是授权面——接口自己再按用户类型判一次,403 forbidden 时这里只说"没有权限"。
// 接口按 G3 设计件 3.3:POST /api/console/platform/users 返回的注册码【只此一次】,页面只在"结果块"里显示、点完成即清掉,
// 不写 localStorage、不进日志。能力菜单只放已做的项(没有动作的假入口不放),以后每开放一项加一行。
var ADMIN_API={
  users:'/api/console/platform/users',
  regen:function(id){return '/api/console/platform/users/'+encodeURIComponent(id)+'/registration-code';},
  quotas:'/api/console/admin/quotas',
  quota:function(id){return '/api/console/admin/quotas/'+encodeURIComponent(id);}
};
// 能力菜单只放已做的项；「托管配额」随托管面一起开（FEATURE_HOSTED 由服务端按托管路由是否实际注册注入）。
var ADMIN_CAPABILITIES=[{id:'invite',title:'新用户注册邀请'}].concat(FEATURE_HOSTED?[{id:'quota',title:'托管配额'}]:[]);
var ADMIN_USER_STATE={pending_bind:'待绑定飞书',active:'正常',disabled:'已停用'};
var ADMIN_USER_TYPE={member:'普通用户',manager:'管理用户',platform_admin:'平台管理员'};
var adminUsersGeneration=0;
function adminErrText(code,fallback){return code==='forbidden'?'你没有管理用户的权限':fallback;}   // forbidden 在这里指"不是管理用户",共用文案里指别的
function adminShowCode(user,res){
  var box=document.getElementById('inviteResult');if(!box)return;
  var code=String(res.registration_code||'');
  document.getElementById('inviteResultUser').textContent=user;
  document.getElementById('inviteCode').textContent=code;
  document.getElementById('inviteCmd').textContent='#register '+code;
  document.getElementById('inviteExpiry').textContent='有效至 '+enrollTime(res.code_expires_at)+'；重新生成会让旧码作废';
  enrollFeedback('inviteCopyFeedback','');box.hidden=false;
}
function adminToggleInvite(){
  var body=document.getElementById('inviteBody'),btn=document.getElementById('inviteToggle');if(!body||!btn)return;
  var open=body.hidden;body.hidden=!open;btn.setAttribute('aria-expanded',open?'true':'false');
  document.getElementById('inviteArrow').textContent=open?'▾':'▸';document.getElementById('inviteToggleHint').textContent=open?'点击收起':'点击展开';
}
var adminRowTimers=[];
// 待绑定行的注册码:只在 Hub 带了 registration_code 与 code_expires_at 两个键、且未过期时显示;键缺失(已用/过期/重新生成/无密钥)就不显示,不缓存、不落盘。
function adminRowCode(u,cell){
  var code=typeof u.registration_code==='string'?u.registration_code:'',exp=Date.parse(u.code_expires_at||'');
  if(!code||!Number.isFinite(exp)||exp<=Date.now())return;
  var box=document.createElement('div');box.className='admin-row-codebox';
  var c=document.createElement('code');c.className='admin-row-code';c.textContent=code;
  var t=document.createElement('span');t.className='admin-row-expiry';t.textContent=' 有效至 '+enrollTime(u.code_expires_at)+' ';
  var b=document.createElement('button');b.type='button';b.className='admin-row-copy';b.textContent='复制';
  var fb=document.createElement('span');fb.className='group-feedback admin-row-copyfb';
  b.onclick=async function(){try{await navigator.clipboard.writeText(code);fb.textContent='已复制';}catch(_){fb.textContent='复制失败,请手动选中复制';}};
  box.append(c,t,b,fb);cell.append(box);
  adminRowTimers.push(setTimeout(function(){box.remove();},exp-Date.now()+50));   // 到期当场消失,不等下次刷新
}
function adminClearCode(){
  var box=document.getElementById('inviteResult');if(!box)return;
  ['inviteResultUser','inviteCode','inviteCmd','inviteExpiry'].forEach(function(id){document.getElementById(id).textContent='';});
  enrollFeedback('inviteCopyFeedback','');box.hidden=true;
}
async function adminCopyCode(){
  var code=document.getElementById('inviteCode').textContent;if(!code)return;
  try{await navigator.clipboard.writeText(code);enrollFeedback('inviteCopyFeedback','已复制注册码');}
  catch(_){enrollFeedback('inviteCopyFeedback','复制失败,请手动选中注册码复制');}
}
async function adminCreateUser(){
  var v=function(id){return document.getElementById(id).value.trim();};
  var body={display_name:v('inviteName'),user_id:v('inviteUserId'),short_name:v('inviteShort'),type:v('inviteType')};
  if(!body.display_name||!body.user_id||!body.short_name){enrollFeedback('inviteFeedback','请填写用户名、用户 ID 和用户 ID 简称');return;}
  var btn=document.getElementById('inviteCreate');btn.disabled=true;
  var res=await consolePost(ADMIN_API.users,body);btn.disabled=false;
  if(!res.ok){enrollFeedback('inviteFeedback',adminErrText(res.code,res.text));return;}   // 输入保留,改完可再点
  enrollFeedback('inviteFeedback','');
  ['inviteName','inviteUserId','inviteShort'].forEach(function(id){document.getElementById(id).value='';});
  adminShowCode(String(res.data.user_id||body.user_id),res.data);refreshAdminUsers();
}
async function adminRegen(userId){
  var res=await consolePost(ADMIN_API.regen(userId));
  if(!res.ok){enrollFeedback('adminUsersFeedback',adminErrText(res.code,res.text));return;}
  enrollFeedback('adminUsersFeedback','');adminShowCode(userId,res.data);refreshAdminUsers();   // 行内旧码随之换新
}
function renderAdminUsers(users){
  var body=document.getElementById('adminUsersItems'),empty=document.getElementById('adminUsersEmpty');if(!body||!empty)return;
  body.replaceChildren();adminRowTimers.forEach(clearTimeout);adminRowTimers=[];
  users.forEach(function(u){
    var row=document.createElement('tr');row.className='admin-user-row';row.dataset.userId=u.user_id;
    [u.user_id,u.display_name||'',u.short_name||'',ADMIN_USER_TYPE[u.type]||u.type||'',ADMIN_USER_STATE[u.state]||u.state||''].forEach(function(t,i){var td=document.createElement('td');td.textContent=t;if(i===4&&u.state==='pending_bind')adminRowCode(u,td);row.append(td);});
    var action=document.createElement('td');
    if(u.state==='pending_bind'){var b=document.createElement('button');b.type='button';b.className='admin-regen';b.textContent='重新生成注册码';b.onclick=function(){adminRegen(u.user_id);};action.append(b);}
    row.append(action);body.append(row);
  });
  empty.hidden=users.length>0;
}
async function refreshAdminUsers(){
  var generation=++adminUsersGeneration,status=document.getElementById('adminUsersStatus'),retry=document.getElementById('adminUsersRetry');
  if(!status||!retry)return null;
  status.textContent='用户列表加载中…';retry.hidden=true;
  var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},groupFetchTimeoutMs);
  try{
    var r=await fetch(ADMIN_API.users,{cache:'no-store',signal:controller.signal});
    var data=null;try{data=await r.json();}catch(_){}
    if(!r.ok)throw new Error(adminErrText(data&&data.error,consoleErrorText(r.status,data)));
    if(!data||!Array.isArray(data.users))throw new Error('响应格式无效');
    if(generation!==adminUsersGeneration)return null;
    renderAdminUsers(data.users);status.textContent='';return data;
  }catch(err){
    if(generation===adminUsersGeneration){renderAdminUsers([]);document.getElementById('adminUsersEmpty').hidden=true;status.textContent='用户列表加载失败: '+String(err&&err.name==='AbortError'?'请求超时':err&&err.message||err);retry.hidden=false;}
    return null;
  }finally{clearTimeout(timer);}
}
// 托管配额页（T-G4-41，契约 ae6b6443；「平台管理」Tab 的第二项）：入口随平台管理 Tab 只发给管理用户；可见面不是授权面——接口自己再按用户类型判，
// 非管理用户 403 ⇒ 这里只说「没有权限」，不显示 Hub 原文。GET 返回数组，每行 user{id,short_name}＋四项 used/limit（agents／vcpu／mem_gb／disk_gb，
// 内存与磁盘单位 GB）；PUT 四键齐全才收（agents_limit／vcpu_limit／mem_gb_limit／disk_gb_limit，整数 ≥0）。新上限低于已用量允许保存（只限制新建，
// 已有 Agent 不动），页面在输入时就地提醒。已用量与上限一律以服务端为准：保存成功后重新取一遍。
var QUOTA_KEYS=[['agents','agents_limit','Agent 数',''],['vcpu','vcpu_limit','vCPU',''],['mem_gb','mem_gb_limit','内存','G'],['disk_gb','disk_gb_limit','磁盘','G']];
var quotaGeneration=0,quotaRows=[],quotaSavedId='',quotaSavedTimer=null;
async function consolePut(path,body){
  try{
    var r=await fetch(path,{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
    var data=null;try{data=await r.json();}catch(_){}
    if(r.ok)return {ok:true,text:'',data:data||{}};
    return {ok:false,status:r.status,text:consoleErrorText(r.status,data),code:data&&data.error||'',data:data||{}};
  }catch(err){return {ok:false,status:0,text:'请求失败: '+String(err&&err.message||err),code:''};}
}
function quotaNum(x){var n=Number(x);return Number.isFinite(n)?n:0;}
async function refreshAdminQuotas(){
  var status=document.getElementById('quotaStatus'),retry=document.getElementById('quotaRetry'),body=document.getElementById('quotaItems'),empty=document.getElementById('quotaEmpty');
  if(!status||!retry||!body||!empty)return;
  var generation=++quotaGeneration;status.textContent='配额加载中…';retry.hidden=true;
  var controller=new AbortController(),timer=setTimeout(function(){controller.abort()},groupFetchTimeoutMs);
  try{
    var r=await fetch(ADMIN_API.quotas,{cache:'no-store',signal:controller.signal});
    var data=null;try{data=await r.json();}catch(_){}
    if(!r.ok)throw new Error(r.status===403?'你没有管理用户的权限':(r.status===401?'登录已失效，请重新登录':consoleErrorText(r.status,data)));
    if(!Array.isArray(data))throw new Error('响应格式无效');
    if(generation!==quotaGeneration)return;
    quotaRows=data;status.textContent='';renderAdminQuotas();
  }catch(err){
    if(generation===quotaGeneration){quotaRows=[];body.replaceChildren();empty.hidden=true;status.textContent='配额加载失败: '+String(err&&err.name==='AbortError'?'请求超时':err&&err.message||err);retry.hidden=false;}
  }finally{clearTimeout(timer);}
}
function quotaNote(tr){
  var low=[];QUOTA_KEYS.forEach(function(k){var inp=tr.querySelector('input[data-key='+k[1]+']'),used=quotaNum(inp.dataset.used),raw=inp.value.trim();if(/^\d{1,7}$/.test(raw)&&Number(raw)<used)low.push(k[2]);});
  tr.querySelector('.quota-note').textContent=low.length?('上限低于已用量（'+low.join('、')+'）：已有 Agent 不受影响，只限制新建'):'';
}
function renderAdminQuotas(){
  var body=document.getElementById('quotaItems'),empty=document.getElementById('quotaEmpty');if(!body||!empty)return;
  body.replaceChildren();empty.hidden=quotaRows.length>0;
  quotaRows.forEach(function(row){
    var u=row.user||{},uid=String(u.id||''),tr=document.createElement('tr');tr.className='quota-row';tr.dataset.userId=uid;
    var who=document.createElement('td');who.className='quota-user';who.textContent=(u.short_name?String(u.short_name)+'（'+uid+'）':uid);tr.append(who);
    QUOTA_KEYS.forEach(function(k){
      var cell=row[k[0]]||{},td=document.createElement('td'),used=document.createElement('span');used.className='quota-used';used.textContent='已用 '+quotaNum(cell.used)+k[3]+' / 上限 ';
      var inp=document.createElement('input');inp.type='number';inp.min='0';inp.step='1';inp.required=true;inp.className='quota-limit';inp.dataset.key=k[1];inp.dataset.used=String(quotaNum(cell.used));inp.value=String(quotaNum(cell.limit));
      inp.setAttribute('aria-label',(u.short_name||uid)+' 的'+k[2]+'上限'+(k[3]?'（'+k[3]+'B）':''));
      inp.oninput=function(){quotaNote(tr);};inp.onkeydown=function(e){if(e.key==='Enter'){e.preventDefault();save.click();}};
      td.append(used,inp);if(k[3]){var unit=document.createElement('span');unit.textContent=' GB';td.append(unit);}tr.append(td);
    });
    var act=document.createElement('td'),save=document.createElement('button');save.type='button';save.className='quota-save';save.textContent='保存';
    var fb=document.createElement('span');fb.className='group-feedback quota-fb';var note=document.createElement('div');note.className='quota-note';note.setAttribute('role','status');
    save.onclick=function(){adminQuotaSave(uid,tr);};act.append(save,fb,note);tr.append(act);body.append(tr);
    quotaNote(tr);if(quotaSavedId&&quotaSavedId===uid)fb.textContent='已保存';
  });
}
async function adminQuotaSave(uid,tr){
  var fb=tr.querySelector('.quota-fb'),btn=tr.querySelector('.quota-save'),body={},bad='';
  QUOTA_KEYS.forEach(function(k){var raw=tr.querySelector('input[data-key='+k[1]+']').value.trim();if(!bad&&!/^\d{1,7}$/.test(raw))bad=k[2]+'上限须为 0 或正整数';else if(!bad)body[k[1]]=Number(raw);});
  if(bad){fb.textContent=bad;return;}
  btn.disabled=true;fb.textContent='保存中…';
  var res=await consolePut(ADMIN_API.quota(uid),body);btn.disabled=false;
  if(!res.ok){fb.textContent=res.status===403?'你没有管理用户的权限':res.text;return;}
  quotaSavedId=uid;clearTimeout(quotaSavedTimer);quotaSavedTimer=setTimeout(function(){quotaSavedId='';var f=document.querySelector('.quota-row[data-user-id="'+uid+'"] .quota-fb');if(f&&f.textContent==='已保存')f.textContent='';},5000);
  refreshAdminQuotas();
}
var consentTenant='',consentRevision=0,consentSelected=new Set(),consentCandidates=new Map(),consentNext='',consentGeneration=0,consentAbort=null;
function consentTargetsSection(){return '<section id=adminConsentTargets class="group-block" hidden><h3>实时可协作目标</h3><p>仅提供当前名单中的有效内部 Agent。空名单不提供内部目标；无目标接入仍按原有规则处理。</p><button id=consentRefresh type=button>刷新名单</button><div id=consentState role=status></div><div id=consentTargetItems></div><button id=consentMore type=button disabled>加载更多内部 Agent</button><div id=consentCount></div><label>变更说明 <input id=consentReason maxlength=64 autocomplete=off></label><button id=consentSave type=button disabled>保存名单</button><div id=consentFeedback role=status></div></section>';}
function clearConsentTargetsView(){consentGeneration++;if(consentAbort)consentAbort.abort();consentAbort=null;consentSelected.clear();consentCandidates.clear();consentNext='';consentRevision=0;var rows=document.getElementById('consentTargetItems');if(rows)rows.replaceChildren();var count=document.getElementById('consentCount');if(count)count.textContent='';var save=document.getElementById('consentSave');if(save)save.disabled=true;var reason=document.getElementById('consentReason');if(reason)reason.value='';}
async function consentRequest(path,method,body,signal){var timer,controller=new AbortController();function cancel(){controller.abort();}if(signal)signal.addEventListener('abort',cancel,{once:true});try{timer=setTimeout(cancel,10000);var options={method:method,cache:'no-store',credentials:'same-origin',signal:controller.signal};if(body!==undefined){options.headers={'Content-Type':'application/json'};options.body=JSON.stringify(body);}var r=await fetch(path,options),d=await r.json();if(!r.ok){var error=new Error(d.message||(r.status===403?'权限不足，请刷新页面。':'名单暂不可用，请稍后重试。'));error.status=r.status;throw error;}return d;}finally{clearTimeout(timer);if(signal)signal.removeEventListener('abort',cancel);}}
function renderConsentTargets(){var rows=document.getElementById('consentTargetItems'),count=document.getElementById('consentCount');if(!rows||!count)return;rows.replaceChildren();consentCandidates.forEach(function(a,id){var label=document.createElement('label'),box=document.createElement('input'),text=document.createElement('span');box.type='checkbox';box.checked=consentSelected.has(id);box.dataset.agentId=id;box.disabled=a.available===false&&!box.checked;text.textContent=a.label+(a.available===false?'（当前不可用，请移除）':'');box.onchange=function(){if(box.checked&&consentSelected.size>=64){box.checked=false;document.getElementById('consentFeedback').textContent='每租户最多配置64个可协作目标，请先移除已有目标';return;}if(box.checked)consentSelected.add(id);else consentSelected.delete(id);count.textContent='已选择 '+consentSelected.size+' / 64';};label.append(box,text);rows.append(label,document.createElement('br'));});count.textContent='已选择 '+consentSelected.size+' / 64';var more=document.getElementById('consentMore');if(more)more.disabled=!consentNext;}
async function loadConsentCandidates(after,generation,signal){var data=await consentRequest('/api/console/platform/agents?limit=200'+(after?'&after='+encodeURIComponent(after):''),'GET',undefined,signal);if(generation!==consentGeneration)return;(data.agents||[]).forEach(function(a){if(a.state!=='active'||a.agent_type==='external'||typeof a.agent_id!=='string')return;var known=consentCandidates.get(a.agent_id);if(known&&known.available===false)return;consentCandidates.set(a.agent_id,{label:(a.display_name?a.display_name+' — ':'')+a.full_name,available:true});});consentNext=typeof data.next_after==='string'?data.next_after:'';renderConsentTargets();}
async function refreshConsentTargets(){if(!consentTenant)return;clearConsentTargetsView();var generation=consentGeneration,tenant=consentTenant,controller=new AbortController();consentAbort=controller;var state=document.getElementById('consentState'),feedback=document.getElementById('consentFeedback');if(!state||!feedback)return;state.textContent='加载中…';feedback.textContent='';try{var data=await consentRequest('/api/console/platform/consent-targets/'+encodeURIComponent(tenant),'GET',undefined,controller.signal);if(generation!==consentGeneration)return;var p=data.policy;if(!p||!Number.isSafeInteger(p.revision)||p.revision<0||data.max_targets!==64)throw new Error('名单响应无效，请刷新页面。');consentRevision=p.revision;(p.targets||[]).forEach(function(t){consentSelected.add(t.agent_id);consentCandidates.set(t.agent_id,{label:(t.display_name?t.display_name+' — ':'')+(t.full_name||'已失效目标'),available:t.available===true});});state.textContent=p.initialized?'名单版本 '+p.revision:'尚未初始化，保留现有接入方式；保存后按本名单生效。';renderConsentTargets();await loadConsentCandidates('',generation,controller.signal);if(generation===consentGeneration)document.getElementById('consentSave').disabled=false;}catch(error){if(generation!==consentGeneration)return;clearConsentTargetsView();state.textContent='名单未加载，不能保存。';feedback.textContent=error.name==='AbortError'?'加载超时，请重试。':error.message;}}
async function saveConsentTargets(){var button=document.getElementById('consentSave'),feedback=document.getElementById('consentFeedback');if(!consentTenant||!button||button.disabled)return;if(consentSelected.size>64){feedback.textContent='每租户最多配置64个可协作目标，请先移除已有目标';return;}var generation=consentGeneration,tenant=consentTenant;button.disabled=true;feedback.textContent='保存中…';try{await consentRequest('/api/console/platform/consent-targets/'+encodeURIComponent(tenant),'PUT',{expected_revision:consentRevision,agent_ids:Array.from(consentSelected).sort(),reason:document.getElementById('consentReason').value.trim()||'平台管理更新'});if(generation===consentGeneration){await refreshConsentTargets();feedback.textContent='已保存';}}catch(error){if(generation!==consentGeneration)return;if(error.status===403)clearConsentTargetsView();else button.disabled=false;feedback.textContent=error.name==='AbortError'?'结果暂不确定，请先刷新名单确认，不要重复提交。':error.message;}}
function initConsentTargets(){document.getElementById('consentRefresh').onclick=refreshConsentTargets;document.getElementById('consentSave').onclick=saveConsentTargets;document.getElementById('consentMore').onclick=async function(){if(!consentNext||!consentTenant)return;var button=this,generation=consentGeneration;button.disabled=true;try{await loadConsentCandidates(consentNext,generation,consentAbort&&consentAbort.signal);}catch(error){if(generation===consentGeneration){document.getElementById('consentFeedback').textContent='目标列表暂不可用，请刷新后重试。';button.disabled=false;}}};}
var agentListAdmin=false,allAgentNext='',allAgentGeneration=0,allAgentAbort=null;
function allAgentsSection(){return '<section id=adminAllAgents class="group-block" hidden><h3>全部 Agent（只读）</h3><button id=allAgentRefresh type=button>刷新</button><div class=console-table-scroll tabindex=0 role=region aria-label="表格，可横向滚动"><table class=group-table><thead><tr><th>所有者</th><th>Agent 全名</th><th>类型</th><th>主机 / 来源 IP</th><th>在线</th><th>状态</th></tr></thead><tbody id=allAgentItems></tbody></table></div><div id=allAgentStatus role=status></div><button id=allAgentNext type=button disabled>下一页</button></section>';}
function clearAllAgentView(){allAgentGeneration++;if(allAgentAbort)allAgentAbort.abort();allAgentAbort=null;allAgentNext='';var body=document.getElementById('allAgentItems');if(body)body.replaceChildren();var next=document.getElementById('allAgentNext');if(next)next.disabled=true;}
async function refreshAllAgents(after){
 if(!agentListAdmin)return;
 clearAllAgentView();var generation=allAgentGeneration,body=document.getElementById('allAgentItems'),status=document.getElementById('allAgentStatus'),next=document.getElementById('allAgentNext');if(!body||!status||!next)return;
 var controller=new AbortController();allAgentAbort=controller;var timer=setTimeout(function(){controller.abort();},10000);status.textContent='加载中…';
 try{
  var query=new URLSearchParams({limit:'100'});if(after)query.set('after',after);
  var response=await fetch('/api/console/platform/agents?'+query.toString(),{cache:'no-store',credentials:'same-origin',signal:controller.signal});
  if(!response.ok)throw new Error(response.status===403?'仅平台管理员可查看全部 Agent':response.status===401?'登录已失效，请重新登录':'加载失败，请重试');
  var data=await response.json();if(!Array.isArray(data.agents)||typeof data.next_after!=='string')throw new Error('响应格式无效');
  if(generation!==allAgentGeneration||!agentListAdmin)return;
  data.agents.forEach(function(a){var row=document.createElement('tr'),owner=a.owner||{};[owner.user_id+(owner.short_name?'（'+owner.short_name+'）':''),a.display_label||a.full_name,a.agent_type==='hosted'?'托管':'自有',a.host||'未知',a.online?'在线':'离线',({active:'有效',suspended:'已停用',revoked:'已吊销'})[a.state]||'未知'].forEach(function(value){var cell=document.createElement('td');cell.textContent=value;row.append(cell);});body.append(row);});
  allAgentNext=data.next_after;next.disabled=!allAgentNext;status.textContent=data.agents.length?'本页 '+data.agents.length+' 个 Agent':'暂无 Agent';
 }catch(error){if(generation===allAgentGeneration){body.replaceChildren();allAgentNext='';next.disabled=true;status.textContent=error.name==='AbortError'?'请求超时，请重试':error.message;}}
 finally{clearTimeout(timer);if(generation===allAgentGeneration)allAgentAbort=null;}
}
var hostedNodeAdmin=false,hostedNodeEditing='';
function hostedNodesSection(){return '<section id=adminNodes class="group-block" hidden><h3>托管主机</h3><button id=nodeRefresh type=button>刷新</button><div class=console-table-scroll tabindex=0 role=region aria-label="表格，可横向滚动"><table class=group-table><thead><tr><th>名称 / 池</th><th>地址</th><th>访问范围</th><th>在线 / 调度</th><th>操作</th></tr></thead><tbody id=nodeItems></tbody></table></div><div id=nodeStatus role=status></div><h4 id=nodeFormTitle>登记主机</h4><form id=nodeForm><label>ID <input id=nodeId required maxlength=64></label><label>名称 <input id=nodeName required maxlength=80></label><label>池 <input id=nodePool maxlength=64></label><label>配额模式 <select id=nodeMode><option value=hard>硬配额</option><option value=soft>软配额</option></select></label><label>策略 revision <input id=nodeRevision required pattern="[0-9a-f]{64}" maxlength=64></label><label>地址（可选） <input id=nodeAddress maxlength=255></label><label>访问范围 <select id=nodeScope><option value=admin_only>仅管理员</option><option value=public>全部用户</option><option value=restricted>指定用户或编组</option></select></label><label>用户 ID（逗号分隔） <input id=nodeUsers></label><label>编组码（逗号分隔） <input id=nodeGroups></label><button type=submit id=nodeSave>登记并显示凭据</button><button type=button id=nodeReset>新登记</button></form><section id=nodeCredentialBox hidden><p>节点凭据只显示这一次，请妥善保存。</p><pre id=nodeCredential></pre><button id=nodeCredentialDone type=button>完成并清除</button></section></section>';}
function clearNodeCredential(){var el=document.getElementById('nodeCredential');if(el)el.textContent='';var box=document.getElementById('nodeCredentialBox');if(box)box.hidden=true;}
function resetHostedNodeForm(){hostedNodeEditing='';clearNodeCredential();var form=document.getElementById('nodeForm');if(!form)return;form.reset();['nodeId','nodeName','nodePool','nodeMode','nodeRevision'].forEach(function(id){document.getElementById(id).disabled=false;});document.getElementById('nodeFormTitle').textContent='登记主机';document.getElementById('nodeSave').textContent='登记并显示凭据';}
function editHostedNode(n){resetHostedNodeForm();hostedNodeEditing=n.id;var values={nodeId:n.id,nodeName:n.name,nodePool:n.pool,nodeMode:n.quota_mode,nodeRevision:n.quota_policy_revision,nodeAddress:n.address,nodeScope:n.access.scope,nodeUsers:(n.access.users||[]).join(','),nodeGroups:(n.access.groups||[]).join(',')};Object.keys(values).forEach(function(id){document.getElementById(id).value=values[id]||'';});['nodeId','nodeName','nodePool','nodeMode','nodeRevision'].forEach(function(id){document.getElementById(id).disabled=true;});document.getElementById('nodeFormTitle').textContent='编辑 '+n.name;document.getElementById('nodeSave').textContent='保存范围与地址';}
async function nodeRequest(method,path,body){try{var r=await fetch(path,{method:method,cache:'no-store',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body)}),data=await r.json();if(!r.ok)throw new Error(r.status===403?'仅平台管理员可管理托管主机':(data.error==='node_exists'?'主机 ID 或名称已存在':CONSOLE_ERRORS[data.error]||'主机操作失败'));return data;}catch(e){document.getElementById('nodeStatus').textContent=e.message;return null;}}
async function refreshHostedNodes(){if(!hostedNodeAdmin)return;var data=await nodeRequest('GET','/api/console/admin/hosted/nodes');if(!data)return;var body=document.getElementById('nodeItems');if(!body)return;body.replaceChildren();(data.nodes||[]).forEach(function(item){var n=item.node,row=document.createElement('tr');[n.name+' / '+(n.pool||'—'),n.address||'—',({admin_only:'仅管理员',public:'全部用户',restricted:'指定用户或编组'}[n.access.scope]||'不可用'),(item.online?'在线':'离线')+' / '+({enabled:'接收新席',disabled:'已停用',draining:'排空中'}[n.scheduling_state]||'不可用')].forEach(function(text){var td=document.createElement('td');td.textContent=text;row.append(td);});var ops=document.createElement('td'),edit=document.createElement('button');edit.textContent='范围 / 地址';edit.onclick=function(){editHostedNode(n);};ops.append(edit);[['enabled','启用'],['disabled','停用'],['draining','排空']].forEach(function(pair){var b=document.createElement('button');b.textContent=pair[1];b.disabled=n.scheduling_state===pair[0];b.onclick=async function(){b.disabled=true;var r=await nodeRequest('PATCH','/api/console/admin/hosted/nodes/'+encodeURIComponent(n.id),{scheduling_state:pair[0]});if(r){document.getElementById('nodeStatus').textContent='已更新；已有席位保持运行';refreshHostedNodes();}else b.disabled=false;};ops.append(b);});row.append(ops);body.append(row);});}
function initHostedNodes(){if(!hostedNodeAdmin)return;document.getElementById('nodeRefresh').onclick=refreshHostedNodes;document.getElementById('nodeReset').onclick=resetHostedNodeForm;document.getElementById('nodeCredentialDone').onclick=clearNodeCredential;document.getElementById('nodeForm').onsubmit=async function(ev){ev.preventDefault();clearNodeCredential();var get=function(id){return document.getElementById(id).value.trim();},list=function(id){return get(id).split(',').map(function(v){return v.trim();}).filter(Boolean);},scope=get('nodeScope'),access={scope:scope,users:scope==='restricted'?list('nodeUsers'):[],groups:scope==='restricted'?list('nodeGroups'):[]},body={address:get('nodeAddress'),access:access},method=hostedNodeEditing?'PATCH':'POST',path='/api/console/admin/hosted/nodes'+(hostedNodeEditing?'/'+encodeURIComponent(hostedNodeEditing):'');if(!hostedNodeEditing)Object.assign(body,{id:get('nodeId'),name:get('nodeName'),pool:get('nodePool'),quota_mode:get('nodeMode'),quota_policy_revision:get('nodeRevision')});var button=document.getElementById('nodeSave');button.disabled=true;var data=await nodeRequest(method,path,body);button.disabled=false;if(!data)return;if(data.credential){document.getElementById('nodeCredential').textContent=data.credential;document.getElementById('nodeCredentialBox').hidden=false;}document.getElementById('nodeStatus').textContent=hostedNodeEditing?'已保存':'已登记';refreshHostedNodes();};}

function adminShowCapability(pane,id){
  var inv=pane.querySelector('#adminInvite'),q=pane.querySelector('#adminQuota');
  if(inv)inv.hidden=id!=='invite';if(q)q.hidden=id!=='quota';var n=pane.querySelector('#adminNodes');if(n)n.hidden=id!=='nodes';if(id!=='nodes')clearNodeCredential();var consent=pane.querySelector('#adminConsentTargets');if(consent)consent.hidden=id!=='consent-targets';var all=pane.querySelector('#adminAllAgents');if(all)all.hidden=id!=='all-agents';if(id!=='all-agents')clearAllAgentView();
  pane.querySelectorAll('#adminMenu button').forEach(function(b){if(b.dataset.capability===id)b.setAttribute('aria-current','true');else b.removeAttribute('aria-current');});
  if(id==='quota')refreshAdminQuotas();if(id==='nodes')refreshHostedNodes();if(id==='all-agents')refreshAllAgents('');if(id==='consent-targets')refreshConsentTargets();
}
function openFeishuContactsWorkspace(){
  if(tabs.has('__feishu-contacts')){activate('__feishu-contacts');return;}
  var template=document.getElementById('feishuContactsTemplate');
  if(!template||typeof mountFeishuContacts!=='function')return;
  var tab=document.createElement('span');tab.className='tab';tab.title='Agent 飞书联系人';
  var label=document.createElement('span'),x=document.createElement('span');label.textContent='Agent 飞书联系人';x.className='x';x.textContent='×';x.title='关闭';tab.append(label,x);
  var pane=document.createElement('section');pane.className='group-workspace feishu-contact-workspace';
  pane.append(template.content.cloneNode(true));
  tab.onclick=function(ev){if(ev.target===x){ev.stopPropagation();closeTab('__feishu-contacts');}else activate('__feishu-contacts');};
  document.getElementById('tabs').append(tab);document.getElementById('panes').append(pane);tabs.set('__feishu-contacts',{tab:tab,pane:pane});
  activate('__feishu-contacts');mountFeishuContacts(pane);
}
function openPlatformAdminWorkspace(){
  if(tabs.has('__platform-admin')){activate('__platform-admin');return;}
  var tab=document.createElement('span');tab.className='tab';tab.title='平台管理';
  var label=document.createElement('span'),x=document.createElement('span');label.textContent='平台管理';x.className='x';x.textContent='×';tab.append(label,x);
  var pane=document.createElement('section');pane.className='group-workspace';
  pane.innerHTML='<h2>平台管理</h2><nav id=adminMenu></nav><section id=adminInvite class="group-block"><h3><button id=inviteToggle type=button aria-expanded=true aria-controls=inviteBody style="font:inherit;font-weight:600;background:none;border:0;cursor:pointer;padding:0"><span id=inviteArrow aria-hidden=true>▾</span> 新用户注册邀请 <span id=inviteToggleHint style="font-weight:400;font-size:12px;color:#666">点击收起</span></button></h3><div id=inviteBody>'
   +'<label>用户名 <input id=inviteName autocomplete=off placeholder="显示名称,如 张三"></label>'
   +'<label>用户 ID <input id=inviteUserId autocomplete=off placeholder="2～32 位大小写字母和数字"></label>'
   +'<label>用户 ID 简称 <input id=inviteShort autocomplete=off placeholder="2～16 位大小写字母和数字"></label>'
   +'<label>用户类型 <select id=inviteType><option value=member>普通用户</option><option value=manager>管理用户</option></select></label>'
   +'<button id=inviteCreate type=button>生成注册码</button><div id=inviteFeedback class=group-feedback></div>'
   +'<section id=inviteResult class=enroll-editor hidden><h4>注册码(只显示这一次)</h4><div>用户 <b id=inviteResultUser></b></div><div><code id=inviteCode></code> <button id=inviteCopy type=button>复制注册码</button><span id=inviteCopyFeedback class=group-feedback></span></div><div id=inviteExpiry></div><div>让该用户在飞书里向机器人发送：<code id=inviteCmd></code></div><button id=inviteDone type=button>完成,关闭</button></section></div>'
   +'<h4>用户</h4><div class=console-table-scroll tabindex=0 role=region aria-label="表格，可横向滚动"><table id=adminUsersTable class=group-table><thead><tr><th>用户 ID</th><th>用户名</th><th>简称</th><th>类型</th><th>状态</th><th>操作</th></tr></thead><tbody id=adminUsersItems></tbody></table></div><div id=adminUsersEmpty hidden>暂无用户。</div><div id=adminUsersStatus role=status></div><button id=adminUsersRetry type=button hidden>重试加载</button><div id=adminUsersFeedback class=group-feedback></div></section>'
   +(FEATURE_HOSTED?'<section id=adminQuota class="group-block" hidden><h3>托管配额</h3><p class=group-feedback>每个用户一行：「已用 / 上限」并排，改完点该行的「保存」。内存与磁盘单位为 GB。新上限低于已用量也可保存，只限制新建，已有 Agent 不受影响。</p><div class=console-table-scroll tabindex=0 role=region aria-label="表格，可横向滚动"><table id=quotaTable class=group-table><thead><tr><th>用户</th><th>Agent 数</th><th>vCPU</th><th>内存</th><th>磁盘</th><th>操作</th></tr></thead><tbody id=quotaItems></tbody></table></div><div id=quotaEmpty hidden>暂无用户。</div><div id=quotaStatus role=status></div><button id=quotaRetry type=button hidden>重试加载</button></section>':'');
  if(hostedNodeAdmin)pane.insertAdjacentHTML('beforeend',hostedNodesSection());
  if(agentListAdmin)pane.insertAdjacentHTML('beforeend',allAgentsSection());
  if(consentTenant)pane.insertAdjacentHTML('beforeend',consentTargetsSection());
  tab.onclick=function(e){if(e.target===x){clearNodeCredential();clearConsentTargetsView();e.stopPropagation();closeTab('__platform-admin');}else activate('__platform-admin');};
  document.getElementById('tabs').append(tab);document.getElementById('panes').append(pane);tabs.set('__platform-admin',{tab:tab,pane:pane});
  var menu=pane.querySelector('#adminMenu');
  if(agentListAdmin){var bindingLink=document.createElement('a');bindingLink.id='openSpecBindingEntry';bindingLink.href='/console/openspec-bindings';bindingLink.textContent='GitHub 身份绑定';menu.append(bindingLink);}
  ADMIN_CAPABILITIES.concat(hostedNodeAdmin?[{id:'nodes',title:'托管主机'}]:[]).concat(agentListAdmin?[{id:'all-agents',title:'全部 Agent'}]:[]).concat(consentTenant?[{id:'consent-targets',title:'可协作目标'}]:[]).forEach(function(c,i){var b=document.createElement('button');b.type='button';b.dataset.capability=c.id;b.textContent=c.title;if(i===0)b.setAttribute('aria-current','true');b.onclick=function(){adminShowCapability(pane,c.id);};menu.append(b);});
  document.getElementById('inviteToggle').onclick=adminToggleInvite;document.getElementById('inviteCreate').onclick=adminCreateUser;document.getElementById('inviteCopy').onclick=adminCopyCode;document.getElementById('inviteDone').onclick=adminClearCode;
  document.getElementById('adminUsersRetry').onclick=refreshAdminUsers;
  var quotaRetryBtn=document.getElementById('quotaRetry');if(quotaRetryBtn)quotaRetryBtn.onclick=refreshAdminQuotas;
  if(hostedNodeAdmin)initHostedNodes();
  if(consentTenant)initConsentTargets();
  if(agentListAdmin){document.getElementById('allAgentRefresh').onclick=function(){refreshAllAgents('');};document.getElementById('allAgentNext').onclick=function(){if(allAgentNext)refreshAllAgents(allAgentNext);};}
  activate('__platform-admin');refreshAdminUsers();
}
function openSpecsWorkspace(){if(tabs.has('__specs')){activate('__specs');return;}var tab=document.createElement('span');tab.className='tab';tab.title='Specs';var label=document.createElement('span');label.textContent='Specs';var x=document.createElement('span');x.className='x';x.textContent='×';x.title='关闭';tab.append(label,x);var pane=document.createElement('iframe');pane.title='Specs workspace';pane.src='/console/specs?embedded=1';pane.style.display='none';tab.onclick=function(ev){if(ev.target===x){ev.stopPropagation();closeTab('__specs');}else activate('__specs');};document.getElementById('tabs').append(tab);document.getElementById('panes').append(pane);tabs.set('__specs',{tab:tab,pane:pane});activate('__specs');}
// DW-TASK-BOARD-VISIBILITY BEGIN
var dwTaskBoardActive='',dwTaskBoardVisibilityGeneration=0;
function dwTaskBoardNotify(invalidate){var e=tabs.get('__task-board');if(!e||!e.pane.contentWindow)return;try{e.pane.contentWindow.postMessage({protocol:'dw-task-board/v1',type:invalidate?'invalidate':'visibility',instance:e.pane.dataset.boardInstance,generation:++dwTaskBoardVisibilityGeneration,active:!invalidate&&dwTaskBoardActive==='__task-board'&&!document.hidden},location.origin);}catch(_){} }
window.addEventListener('message',function(ev){var e=tabs.get('__task-board'),d=ev.data;if(ev.origin!==location.origin||!e||ev.source!==e.pane.contentWindow||!d||d.protocol!=='dw-task-board/v1'||d.instance!==e.pane.dataset.boardInstance||d.type!=='ready')return;dwTaskBoardNotify();});
document.addEventListener('visibilitychange',function(){dwTaskBoardNotify();});
window.addEventListener('pagehide',function(){dwTaskBoardNotify(true);});
// DW-TASK-BOARD-VISIBILITY END
function openTaskBoardWorkspace(specID){if(tabs.has('__task-board')){activate('__task-board');return;}var tab=document.createElement('span');tab.className='tab';tab.title='任务管理';var label=document.createElement('span');label.textContent='任务管理';var x=document.createElement('span');x.className='x';x.textContent='×';x.title='关闭';tab.append(label,x);var pane=document.createElement('iframe');pane.title='任务管理';pane.dataset.boardInstance=Array.from(crypto.getRandomValues(new Uint8Array(16)),function(x){return x.toString(16).padStart(2,'0')}).join('');pane.src='/console/tasks?embedded=1&board_instance='+pane.dataset.boardInstance+(specID?'&spec_id='+encodeURIComponent(specID):'');pane.style.display='none';tab.onclick=function(ev){if(ev.target===x){ev.stopPropagation();closeTab('__task-board');}else activate('__task-board');};document.getElementById('tabs').append(tab);document.getElementById('panes').append(pane);tabs.set('__task-board',{tab:tab,pane:pane});activate('__task-board');}
dwThemeInit();   // 🔴 主题先行:先把已存偏好应用到外壳,再渲染列表(否则先白一下再变暗)
var dwConsoleTaskParams=new URLSearchParams(location.search);if(dwConsoleTaskParams.get('task_manager')==='1')openTaskBoardWorkspace(dwConsoleTaskParams.get('spec_id')||'');
document.getElementById('retryPlatform').onclick=refreshPlatform;
document.getElementById('retryAgents').onclick=refreshAgents;
var agentNavModeButton=document.getElementById('agentNavMode');if(agentNavModeButton)agentNavModeButton.onclick=function(){agentNavSetMode(agentNavMode==='tree'?'flat':'tree');};
refreshPlatform();
refreshAgents();
refreshGroups();
setInterval(refreshAgents,15000);

function renderGroupShareCode(selected){
 var panel=document.getElementById('groupShareCode'),value=document.getElementById('selectedGroupCode'),button=document.getElementById('copyGroupCode'),feedback=document.getElementById('groupCodeCopyFeedback');
 if(!panel||!value||!button||!feedback)return;
 var code=selected&&typeof selected.code==='string'&&/^[a-zA-Z0-9_-]{32}$/.test(selected.code)?selected.code:'';
 panel.hidden=!code;value.textContent=code;feedback.textContent='';button.disabled=!code;button.onclick=null;
 if(!code)return;
 button.onclick=async function(){
  var current=(groupSnapshot.groups||[]).find(function(g){return g.code===window.selectedGroupCode;});
  if(!current||current.code!==code)return;
  button.disabled=true;
  try{await navigator.clipboard.writeText(code);if(value.textContent===code&&!panel.hidden)feedback.textContent='已复制';}
  catch(_){if(value.textContent===code&&!panel.hidden)feedback.textContent='复制失败，请手动选择组码复制';}
  finally{if(value.textContent===code&&!panel.hidden)button.disabled=false;}
 };
}
function renderGroups(){
 var body=document.getElementById('groupListItems'),detail=document.getElementById('groupDetail');if(!body||!detail)return;
 body.replaceChildren();var groups=groupSnapshot.groups||[],owned=groupSnapshot.owned_agents||[],selected=groups.find(function(g){return g.code===window.selectedGroupCode;});if(!selected&&groups.length){selected=groups[0];window.selectedGroupCode=selected.code;}
 groups.forEach(function(g){var row=document.createElement('tr');row.className='group-row';row.onclick=function(e){if(e.target.closest('button'))return;window.selectedGroupCode=g.code;renderGroups();setGroupPanelMode('detail');};[g.short_name||'历史组',groupShortName(g.leader_session_name),g.owner_display_name||''].forEach(function(v){var td=document.createElement('td');td.className='table-name';td.textContent=v;td.title=v;row.append(td);});var action=document.createElement('td');if(g.can_manage){var del=document.createElement('button');del.type='button';del.className='group-delete';del.textContent='删除';del.onclick=function(){if(confirm('确认删除该编组？'))groupAction('/api/console/agent-groups/'+encodeURIComponent(g.code),'DELETE',null,'groupManageFeedback');};action.append(del);}row.append(action);body.append(row);});
 document.getElementById('groupEmptyCreate').hidden=groups.length>0;function fill(id,agents,empty){var s=document.getElementById(id);s.replaceChildren();if(!agents.length){var n=document.createElement('option');n.value='';n.textContent=empty;s.append(n);}else agents.forEach(function(a){var o=document.createElement('option');o.value=a.id;o.textContent=ownedAgentLabel(a)+(a.enrollment?' · '+a.enrollment+' · 配对'+a.pairing+' · 目标'+a.target:'')+(a.online?'':'（offline）');s.append(o);});s.disabled=!agents.length;}fill('groupLeader',owned,'没有自己的 Agent');var codeAgent=document.getElementById('groupCodeJoinAgent'),previousCodeAgent=codeAgent.value;fill('groupCodeJoinAgent',groupJoinCandidates(),'没有可管理的 Agent');if(groupJoinCandidates().some(function(a){return a.id===previousCodeAgent;}))codeAgent.value=previousCodeAgent;var leaders=document.getElementById('groupLeader');if(groupLeaderSelection&&Array.from(leaders.options).some(function(o){return o.value===groupLeaderSelection;}))leaders.value=groupLeaderSelection;setGroupPanelMode(groupPanelMode);renderGroupShareCode(selected);if(!selected)return;
 document.getElementById('selectedGroupName').textContent=selected.short_name||'历史组';var members=document.getElementById('groupMembers');members.replaceChildren();var ordered=(selected.members||[]).slice().sort(function(a,b){var al=a.key_id===selected.leader_key_id&&a.session_name===selected.leader_session_name,bl=b.key_id===selected.leader_key_id&&b.session_name===selected.leader_session_name;return al===bl?0:(al?-1:1);});ordered.forEach(function(m){var leader=m.key_id===selected.leader_key_id&&m.session_name===selected.leader_session_name,row=document.createElement('div'),label=document.createElement('span');row.className='group-member-row';row.dataset.agentId=m.agent_id;label.textContent=memberDisplayLabel(m)+(leader?'（组长）':'')+(agentTreeMemberOnline(m)?'':'（offline）');row.append(label);if(selected.can_manage&&!leader){var rm=document.createElement('button');rm.type='button';rm.className='group-member-remove';rm.textContent='剔除';rm.onclick=function(){if(confirm('确认剔除该 Agent？该 Agent 与本组成员的消息可达性会变。'))groupAction('/api/console/agent-groups/'+encodeURIComponent(selected.code)+'/members/'+encodeURIComponent(m.agent_id),'DELETE',null,'groupMemberFeedback');};row.append(rm);}members.append(row);});var ids=new Set((selected.members||[]).map(function(m){return m.agent_id;}));fill('groupJoinAgent',groupJoinCandidates().filter(function(a){return !ids.has(a.id);}), '没有可加入的 Agent');document.getElementById('groupMemberAdd').hidden=!selected.can_manage;var toggle=document.getElementById('groupAdditionsToggle');toggle.hidden=!selected.can_manage;toggle.textContent=selected.additions_closed?'开放添加':'关闭添加';toggle.onclick=function(){groupAction('/api/console/agent-groups/'+encodeURIComponent(selected.code)+'/additions','POST',{closed:!selected.additions_closed},'groupManageFeedback');};var communication=document.getElementById('groupCommunicationToggle');communication.hidden=!selected.can_manage||typeof selected.leader_only!=='boolean';communication.textContent=selected.leader_only?'通讯模式：仅组长互通（点击改为组内互通）':'通讯模式：组内互通（点击改为仅组长互通）';communication.onclick=function(){groupAction('/api/console/agent-groups/'+encodeURIComponent(selected.code)+'/communication','POST',{leader_only:!selected.leader_only},'groupManageFeedback');};
}
function openGroupWorkspace(){
 if(tabs.has('__agent-groups')){activate('__agent-groups');return;}var tab=document.createElement('span');tab.className='tab';tab.title='Agent 管理';var label=document.createElement('span'),x=document.createElement('span');label.textContent='Agent 管理';x.className='x';x.textContent='×';tab.append(label,x);var pane=document.createElement('section');pane.className='group-workspace';
 pane.innerHTML='<h2>Agent 管理</h2><section class="group-block group-block-list"><div class=group-toolbar><h3>编组列表</h3><span><button id=groupAddOpen type=button>⊕ 添加编组</button></span></div><div class=console-table-scroll tabindex=0 role=region aria-label="表格，可横向滚动"><table id=groupListTable class=group-table><thead><tr><th>组名</th><th>组长</th><th>业主</th><th>操作</th></tr></thead><tbody id=groupListItems></tbody></table></div><div id=groupEmptyCreate>尚无编组，可以添加第一个编组。</div><div id=groupRetry><button id=retryGroups type=button>重试加载</button><div id=groupRetryFeedback class=group-feedback></div></div></section><section id=groupCodeJoin class="group-block group-block-add"><h3>凭组码加入编组</h3><label>32 位组码 <input id=groupJoinCode maxlength=32 autocomplete=off spellcheck=false></label><label>可管理的 Agent <select id=groupCodeJoinAgent disabled></select></label><button id=joinByCode type=button>加入编组</button><div id=groupCodeJoinFeedback class=group-feedback role=status></div></section><section id=groupAddPanel class="group-block group-block-add" hidden><label>编组名（1～24 个字母、数字或下划线） <input id=groupShortName maxlength=48></label><label>指定组长 <select id=groupLeader disabled></select></label><button id=createGroup type=button>创建编组</button><div id=groupNameFeedback class=group-feedback></div></section><section id=groupDetail class="group-block group-block-detail" hidden><h3 id=selectedGroupName></h3><div id=groupShareCode hidden>组码（邀请码）：<code id=selectedGroupCode></code> <button id=copyGroupCode type=button>复制</button><span id=groupCodeCopyFeedback class=group-feedback role=status></span><p>把组码发给其他业主，对方在「凭组码加入编组」里填入即可；不想再有人加入时点「关闭添加」。</p></div><h4>成员列表</h4><div id=groupMembers></div><div id=groupMemberFeedback class=group-feedback></div><section id=groupMemberAdd class="group-block group-block-add"><h4>继续添加新成员</h4><select id=groupJoinAgent disabled></select><button id=joinGroup type=button>添加</button><div id=groupJoinFeedback class=group-feedback></div></section><button id=groupAdditionsToggle type=button></button><button id=groupCommunicationToggle type=button hidden></button><div id=groupManageFeedback class=group-feedback></div></section><section id=tempGroupWorkspace class="group-block group-block-list" hidden><h3>临时编组</h3><div class=console-table-scroll tabindex=0 role=region aria-label="临时编组表格，可横向滚动"><table class=group-table><thead><tr><th>AG 码</th><th>对端外部全名</th><th>剩余有效期</th><th>状态</th><th>操作</th></tr></thead><tbody id=tempGroupItems></tbody></table></div><div id=consoleExternalFeedback class=group-feedback role=status></div><div id=tempGroupFeedback class=group-feedback role=status></div><section id=tempGroupDetail class="group-block group-block-detail" hidden><h4 id=tempGroupDetailTitle></h4><h4>两名成员</h4><div id=tempGroupMembers></div><dl><dt>创建者归属名</dt><dd id=tempGroupCreator></dd><dt>创建时刻</dt><dd><time id=tempGroupCreatedAt></time></dd><dt>最后使用时刻</dt><dd><time id=tempGroupLastUsedAt></time></dd><dt>预计解散时刻</dt><dd><time id=tempGroupExpiresAt></time></dd></dl><button id=tempGroupDissolve type=button>解散</button></section></section><div id=group-status></div>';
 tab.onclick=function(e){if(e.target===x){e.stopPropagation();closeTab('__agent-groups');}else activate('__agent-groups');};document.getElementById('tabs').append(tab);document.getElementById('panes').append(pane);tabs.set('__agent-groups',{tab:tab,pane:pane});groupMode=true;document.getElementById('groupAddOpen').onclick=function(){setGroupPanelMode(groupPanelMode==='add'?'':'add');};document.getElementById('retryGroups').onclick=function(){refreshGroups('retry');};document.getElementById('createGroup').onclick=function(){var input=document.getElementById('groupShortName'),name=normalizeGroupName(input.value),id=document.getElementById('groupLeader').value;if(!name){groupFeedback('groupNameFeedback','请输入团队名称');return;}if(!NEW_GROUP_RE.test(name)){groupFeedback('groupNameFeedback',GROUP_NAME_RULE_TEXT);return;}groupAction('/api/console/agent-groups','POST',{agent_id:id,short_name:name},'groupNameFeedback').then(function(ok){if(ok){input.value='';setGroupPanelMode('detail');}});};document.getElementById('joinGroup').onclick=function(){var g=(groupSnapshot.groups||[]).find(function(v){return v.code===window.selectedGroupCode;}),id=document.getElementById('groupJoinAgent').value;if(g&&id)groupAction('/api/console/agent-groups/'+encodeURIComponent(g.code)+'/members','POST',{agent_id:id},'groupJoinFeedback');};document.getElementById('joinByCode').onclick=joinGroupByCode;mountEnrollPanels(pane);activate('__agent-groups');refreshGroups('initial');renderTempGroupWorkspace();
}

	</script>`

func (h *Hub) HandleConsoleAgents(w http.ResponseWriter, r *http.Request) {
	repo := h.Repo.(consoleAuthRepository)
	// 🔴 深度防御：即使守卫被改动或被绕过，handler 也不得 panic。
	// 「任何 handler 都不该因为缺一个 context 值而 panic」——
	// 上面那道闸去掉暴露面，这一行保证即便闸失效也只是 500，不是 panic。
	principal, ok := r.Context().Value(consolePrincipalContextKey{}).(string)
	if !ok || principal == "" {
		http.Error(w, "console unavailable", 500)
		return
	}
	agents, err := repo.ListConsoleAgents(r.Context(), principal)
	if err != nil {
		http.Error(w, "console unavailable", 503)
		return
	}
	type item struct {
		ID      string `json:"id"`
		Session string `json:"session"`
		Online  bool   `json:"online"`
	}
	out := make([]item, 0, len(agents))
	h.mu.Lock()
	for _, a := range agents {
		out = append(out, item{ID: a.ID, Session: a.SessionName, Online: h.sessionClients[a.KeyID] != nil && h.sessionClients[a.KeyID][a.SessionName] != nil})
	}
	h.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"agents": out})
}

const (
	ConsoleAgentCapabilitySpecsNew = "console-specs:new"
	ConsoleAgentCapabilityTasks    = "console-tasks"
)

func ConsoleAgentSpecCapabilityPage(specID string) string {
	return "console-spec:" + strings.TrimSpace(specID)
}

// ConsoleAgentCapabilityPageAllowed is the route-wiring registry. It prevents
// Agent handlers from deriving their expected page id from caller-controlled
// input. The signing endpoint deliberately accepts opaque view page ids: an
// issued capability is usable only where a consumer derives that exact id.
func ConsoleAgentCapabilityPageAllowed(pageID string) bool {
	pageID = strings.TrimSpace(pageID)
	if pageID == ConsoleAgentCapabilitySpecsNew || pageID == ConsoleAgentCapabilityTasks {
		return true
	}
	if !strings.HasPrefix(pageID, "console-spec:") {
		return false
	}
	specID := strings.TrimPrefix(pageID, "console-spec:")
	// The concrete route derives this id from net/http PathValue and owns the
	// existence/principal checks. Character preferences here cannot expand what
	// a capability consumer will accept.
	return specID != ""
}

func (h *Hub) HandleConsoleCapability(w http.ResponseWriter, r *http.Request) {
	// 新平台不发页面 capability：写操作已由 RequireConsoleAgent 按 cookie＋Origin 授权，
	// 写权仍走飞书 ＃unlock（「登录即可写」须业主定）。页面收到 404 即按无 capability 处理（只读看 can_write）。
	// 例外（R-V2-SPEC-TASK-SHIM-IMPL，复验方先审一）：spec／任务三类页面 id 新平台照签，Agent 侧 spec 与拉任务要它。
	if h.Identity != nil {
		h.handleNewPlatformCapability(w, r)
		return
	}
	// 🔴 本 handler 挂在 RequireConsoleAgent 下，而该守卫在开关关闭时**仍然放行**
	//    （它同时包着 /view/* 这条回滚路径，**不能**改成拒绝）
	//    ⇒ 本 handler 在开关关闭时**确实会被无凭据请求打到**，下面这几行不是多余的。
	// 🔵 合并取 coder56solzzc 版（0f4f8e04）：它比组长版**多检一项 repoOK**
	//    （组长版 `h.Repo.(consoleAuthRepository)` 是**无检查断言**，类型不对会 panic），
	//    且加了「开关关闭 ⇒ 404」，与 RequireConsolePrincipal 的改动一致。
	repo, repoOK := h.Repo.(consoleAuthRepository)
	session, sessionOK := r.Context().Value(consoleSessionContextKey{}).(model.ConsoleSession)
	agent, agentOK := r.Context().Value(consoleAgentContextKey{}).(model.ConsoleAgent)
	if !h.consoleAuthEnabled || !repoOK || !sessionOK || !agentOK {
		http.NotFound(w, r)
		return
	}
	var req struct {
		PageID string `json:"page_id"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || strings.TrimSpace(req.PageID) == "" {
		http.Error(w, "page_id required", 400)
		return
	}
	req.PageID = strings.TrimSpace(req.PageID)
	raw, err := randomConsoleToken()
	if err != nil {
		http.Error(w, "capability unavailable", 503)
		return
	}
	id, err := randomConsoleToken()
	if err != nil {
		http.Error(w, "capability unavailable", 503)
		return
	}
	now := time.Now()
	capability := model.ConsolePageCapability{ID: id, SessionID: session.ID, PrincipalID: session.PrincipalID, AgentID: agent.ID, PageID: req.PageID, TokenHash: hashConsoleToken(raw), ExpiresAt: now.Add(5 * time.Minute)}
	if err := repo.RotateConsolePageCapability(r.Context(), capability, agent.KeyID, agent.SessionName, now); err != nil {
		http.Error(w, "forbidden", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"page_id": req.PageID, "capability": raw, "expires_in": 300})
}

// consoleControlPageMatches binds the ticket header to the control body without
// consuming/replacing the downstream payload. A mismatch withholds attestation;
// new-platform manual page authorization remains available in view-service.
func consoleControlPageMatches(r *http.Request) bool {
	rest := strings.Trim(r.PathValue("rest"), "/")
	if (rest != "control" && rest != "interrupt") || r.Header.Get("X-DW-Console-Capability") == "" {
		return true
	}
	if r.Body == nil {
		return false
	}
	original := r.Body
	raw, err := io.ReadAll(io.LimitReader(original, (1<<20)+1))
	r.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(raw), original), original}
	if err != nil || len(raw) > 1<<20 {
		return false
	}
	var body struct {
		PageID string `json:"page_id"`
	}
	return json.Unmarshal(raw, &body) == nil && body.PageID != "" && body.PageID == strings.TrimSpace(r.Header.Get("X-DW-Console-Page"))
}

func (h *Hub) RequireConsoleViewSubPath(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// This is an internal trust marker. Strip it before every branch,
		// including the compatibility path where unified auth is disabled.
		r.Header.Del("X-DW-Console-Capability-Verified")
		r.Header.Del("X-DW-Console-Principal")
		if h.Onboarding != nil {
			// 新平台：先按会话＋属主授权并校验写操作 Origin；写类子路径再核本页能力票。
			// 有效票转换成只供内网 view-service 信任的头；无效/缺票不伪造写权，交给页面锁路径拒绝。
			if h.newPlatformViewAuth(w, r) {
				h.grantNewPlatformViewServiceInput(r.Context(), r.PathValue("sessionName"))
				if r.Method != http.MethodGet && consoleCapabilityRequired(r.PathValue("rest")) && consoleControlPageMatches(r) {
					verified, err := h.newPlatformViewCapability(w, r)
					if err != nil {
						http.Error(w, "console auth unavailable", http.StatusServiceUnavailable)
						return
					}
					if verified {
						r.Header.Set("X-DW-Console-Capability-Verified", "1")
					}
				}
				next(w, r)
			}
			return
		}
		permission := "view"
		if r.Method != http.MethodGet {
			permission = "interact"
		}
		h.RequireConsoleAgent(permission, func(w http.ResponseWriter, r *http.Request) {
			if !h.consoleAuthEnabled || r.Method == http.MethodGet || !consoleCapabilityRequired(r.PathValue("rest")) {
				next(w, r)
				return
			}
			repo, repoOK := h.Repo.(consoleAuthRepository)
			agent, agentOK := r.Context().Value(consoleAgentContextKey{}).(model.ConsoleAgent)
			pageID := strings.TrimSpace(r.Header.Get("X-DW-Console-Page"))
			raw := strings.TrimSpace(r.Header.Get("X-DW-Console-Capability"))
			if !repoOK || !agentOK || pageID == "" || raw == "" || !consoleControlPageMatches(r) {
				http.Error(w, "console capability required", http.StatusForbidden)
				return
			}
			capability, err := repo.ResolveConsolePageCapability(r.Context(), hashConsoleToken(raw), agent.ID, pageID, time.Now())
			if err != nil {
				http.Error(w, "console auth unavailable", http.StatusServiceUnavailable)
				return
			}
			if capability == nil {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			r.Header.Set("X-DW-Console-Capability-Verified", "1")
			if session, ok := r.Context().Value(consoleSessionContextKey{}).(model.ConsoleSession); ok {
				r.Header.Set("X-DW-Console-Principal", session.PrincipalID)
			}
			next(w, r)
		})(w, r)
	}
}

func (h *Hub) RequireConsoleSpecAgentCapability(pageID func(*http.Request) string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.Identity != nil {
			h.newPlatformSpecAgentCapability(pageID, next, w, r)
			return
		}
		repo, repoOK := h.Repo.(consoleAuthRepository)
		specRepo, specOK := h.consoleSpecs()
		keyID := strings.TrimSpace(r.Header.Get("X-DW-Agent-Key-ID"))
		sessionName := strings.TrimSpace(r.Header.Get("X-DW-Agent-Session"))
		secret := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		meta, authErr := h.Repo.ResolveServiceAPISecret(r.Context(), keyID, HashAPIKey(secret))
		agent, agentErr := specRepo.ResolveConsoleAgentByEndpoint(r.Context(), keyID, sessionName)
		raw := strings.TrimSpace(r.Header.Get("X-DW-Console-Capability"))
		expectedPage := pageID(r)
		if !h.consoleAuthEnabled || !repoOK || !specOK || keyID == "" || sessionName == "" || secret == "" || authErr != nil || meta == nil || agentErr != nil || agent == nil || !agent.Active || raw == "" || expectedPage == "" {
			http.Error(w, "console capability required", http.StatusForbidden)
			return
		}
		capability, err := repo.ResolveConsolePageCapability(r.Context(), hashConsoleToken(raw), agent.ID, expectedPage, time.Now())
		if err != nil {
			http.Error(w, "console auth unavailable", http.StatusServiceUnavailable)
			return
		}
		if capability == nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		ctx := context.WithValue(r.Context(), consolePrincipalContextKey{}, capability.PrincipalID)
		ctx = context.WithValue(ctx, consoleSpecActorContextKey{}, consoleSpecActor{ID: capability.AgentID, Kind: "agent"})
		next(w, r.WithContext(ctx))
	}
}

func consoleCapabilityRequired(rest string) bool {
	switch strings.Trim(strings.TrimSpace(rest), "/") {
	case "input", "control", "interrupt":
		return true
	default:
		return false
	}
}
