package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
)

// routeRecorder 记下真实注册了哪些路由，再交给 ServeMux。
type routeRecorder struct {
	mux      *http.ServeMux
	patterns []string
}

func (r *routeRecorder) HandleFunc(p string, h func(http.ResponseWriter, *http.Request)) {
	r.patterns = append(r.patterns, p)
	r.mux.HandleFunc(p, h)
}

// newPlatformAuthExempt 新平台模式下【不】按 N3 会话认人的路由，每条写明凭什么放行。
// 不在此表的路由一律按 N3 会话认人；新增路由若漏包认人中间件，下面的扫描用例必红（组长裁定 140013Z ③）。
var newPlatformAuthExempt = map[string]string{
	"GET /console/ext/{seatID}":                             "L03独立外部cookie守卫；未装配404，不按内部N3会话认人",
	"GET /api/console/ext/{seatID}/session":                 "L03独立外部cookie守卫；未装配404",
	"POST /api/console/ext/{seatID}/logout":                 "L03独立外部cookie/Origin/PG守卫；未装配404",
	"GET /api/agent/console/questions":                      "专属Agent凭据；当前任务或单问题最小授权，不取得PM答复权",
	"GET /api/agent/console/questions/{questionID}":         "专属Agent凭据；当前任务或单问题最小授权",
	"POST /api/agent/console/questions/{questionID}/inputs": "专属Agent凭据；仅技术材料，不得冒充人类PM决定",
	"POST /api/agent/console/tasks/{taskID}/questions":      "专属Agent凭据；仅自己当前任务提问题",

	"POST /api/enroll/claims":             "临时无属主申请：限频与短期码，不能匿名建号",
	"GET /api/enroll/claims/{id}":         "设备私有轮询凭证",
	"POST /api/enroll/claims/{id}/cancel": "设备私有轮询凭证；仅取消尚未认领申请，不撤销已发凭据",
	"POST /api/enroll/claims/{id}/ack":    "设备私有领取确认凭证",
	"POST /console/login/password":        "登录本身",
	"POST /console/login/code":            "登录本身（取登录码）",
	"GET /console/login/status":           "登录轮询，凭一次性登录码",
	"POST /console/logout":                "退出；无会话也幂等",
	"POST /api/console/account/password":  "改密：必须改密的会话正需要它；自身校验旧口令（另有一格：无会话 401）",
	"GET /ws/agent":                       "Agent 专属凭据",
	"POST /api/enroll/applications":       "客户端入网申请：凭配对码摘要",
	"GET /api/enroll/applications/{id}":   "客户端轮询：凭轮询令牌",
}

// newPlatformSpecTaskExempt spec／任务路由里【不】按 N3 会话认人的（R-V2-SPEC-TASK-SHIM-IMPL H1），口径同 095：
// 共享链接与静态资源公开读、写凭链接里的编辑能力令牌；Agent 侧凭专属凭据＋能力令牌。每条下面另有一格钉住无凭据时的应答。
var newPlatformSpecTaskExempt = map[string]string{
	"GET /api/agent/console/coordinate-reviews":                       "专属Agent bearer，R6当前逐主体仓库核权",
	"GET /api/agent/console/coordinate-reviews/{requestID}":           "专属Agent bearer，仅本人原坐标",
	"POST /api/agent/console/coordinate-reviews/{requestID}/{action}": "专属Agent bearer，可信打开及追加结果，R5固定commit读取",

	"GET /api/agent/console/questions/{questionID}/clarifications":                      "专属Agent凭据；当前任务／编组重核的新楼层只读",
	"POST /api/agent/console/questions/{questionID}/clarifications":                     "专属Agent凭据；仅带锚点技术说明，不授PM权威",
	"GET /api/agent/console/questions/{questionID}/clarifications/requests/{requestID}": "专属Agent凭据；仅当前本人提交状态",
	"GET /api/agent/console/questions/{questionID}/clarification-images/{fileID}":       "专属Agent凭据；当前问题ACL的私有图片读取",

	"GET /api/agent/console/spec-templates":            "专属Agent凭据；只列当前本人责任邀请",
	"GET /api/agent/console/spec-templates/{draftID}":  "专属Agent凭据；当前单模板邀请，不授任务权限",
	"POST /api/agent/console/spec-templates/{draftID}": "专属Agent凭据；仅本人执行或审查责任接受/撤回，不授业务签收",

	"GET /api/agent/console/tasks/{taskID}/blockers":                     "专属Agent凭据，当前任务和单卡答复授权重核，不授恢复执行",
	"GET /api/agent/console/tasks/{taskID}/blockers/{blockerID}":         "专属Agent凭据，当前任务和单卡答复授权重核，不授恢复执行",
	"POST /api/agent/console/tasks/{taskID}/blockers":                    "专属Agent凭据，当前任务和单卡答复授权重核，不授恢复执行",
	"POST /api/agent/console/tasks/{taskID}/blockers/{blockerID}":        "专属Agent凭据，当前任务和单卡答复授权重核，不授恢复执行",
	"GET /api/agent/console/project-context":                             "专属 Agent bearer 与事务内当前角色／编组重核，只读",
	"GET /api/agent/console/spec-review-requests":                        "专属Agent bearer；仅当前请求Agent读取",
	"POST /api/agent/console/spec-review-requests/{requestID}/result":    "专属Agent bearer；仅本人绑定请求回信",
	"GET /api/agent/console/pm-spec-assist-requests/{requestID}":         "专属Agent bearer与当前工作草稿／request绑定重核，只读",
	"POST /api/agent/console/pm-spec-assist-requests/{requestID}/result": "专属Agent bearer与当前工作草稿／request绑定重核，仅提交候选",
	"GET /api/agent/console/tasks":                                       "专属Agent bearer；拒人类cookie，不依赖人签capability",
	"PATCH /api/agent/console/tasks/{taskID}":                            "专属Agent bearer与当前指派／组成员事务重核",
	"POST /api/agent/console/tasks/{taskID}/cases/{caseAction}":          "专属Agent bearer与开发／审查角色校验",

	"GET /console/specs/{specID}":                                        "共享 spec 页（公开页，095 同）",
	"GET /console/spec-assets/{name}":                                    "spec 页静态资源（公开，095 同）",
	"GET /api/specs/shared/{specID}":                                     "共享 spec 读（公开，095 同）",
	"PATCH /api/specs/shared/{specID}":                                   "共享 spec 写：凭编辑能力令牌（无令牌按登录者判，均无 ⇒ 拒）",
	"POST /api/specs/shared/{specID}/versions":                           "共享 spec 开新版：同上",
	"GET /api/agent/console/task-driver/specs/{specID}/{revision}/tasks": "Agent 拉任务：专属凭据＋能力令牌",
	"POST /api/agent/console/specs":                                      "Agent 建 spec：专属凭据及 direct-v1 协议",
	"PATCH /api/agent/console/specs/{specID}":                            "Agent 改自建 spec：专属凭据及 direct-v1 协议",
	"POST /api/agent/console/specs/{specID}/inferences":                  "Agent 回推论：专属凭据＋能力令牌",
}

// R10 routes are additional to the legacy spec/task registry. Agent routes
// require their own bearer, including when a human must-change cookie exists.
// They remain in the sweep; this is an auth-class assertion, not an exemption.
var r10AgentCredentialRoutes = map[string]bool{
	"GET /api/agent/task-dispatch-locks":        true,
	"POST /api/agent/task-dispatch-locks":       true,
	"POST /api/agent/task-dispatch-locks/batch": true,
}
var r10ConsoleRoutes = map[string]bool{
	"GET /api/console/task-dispatch-locks":        true,
	"POST /api/console/task-dispatch-locks":       true,
	"POST /api/console/task-dispatch-locks/batch": true,
}

// newPlatformOptionalExempt 只在某些编译形态下才注册的公开路由：注册了 ⇒ 按豁免处理，并且必须真的公开（无会话 200）；
// 没注册 ⇒ 不要求（与 newPlatformAuthExempt 不同，后者要求「豁免项必须已注册」）。
var newPlatformOptionalExempt = map[string]string{
	// registerNewPlatformLoginPage 只在 Hub 带有登录页实现（tosonnet50ts/g3-enroll-client 合入）时注册；
	// 登录页本身必须不认人，否则未登录的人永远到不了登录页。
	"GET /console/login":                    "登录页本身（公开页）；仅在页面件合入后注册",
	"GET /console/pwa/manifest.webmanifest": "固定身份的公开 PWA manifest，不含用户状态",
	"GET /console/pwa/sw.js":                "公开 Service Worker 程序；不授予业务访问",
	"GET /console/pwa/retire-sw.js":         "运维回退载荷；只清理自身缓存并注销",
	"GET /console/pwa/client.js":            "公开安装与更新脚本；不含会话数据",
	"GET /console/pwa/assets/{asset}":       "SHA 固定的公开图标与通用离线说明",
}

// 新平台全路由扫描：路由取自 wireNewPlatform 与 registerConsoleRoutes 的【真实注册】（与 run 同一份），
// 对每条非豁免路由，以「无会话」与「必须改密的会话」各发 JSON 与 HTML 两种请求：
//
//	浏览器页面（GET＋text/html，非 /api/、非 WebSocket）⇒ 302 /console/login 与 /console/login#change
//	其余（含 /api/console/* 带 text/html）              ⇒ 401 unauthenticated 与 403 must_change_password
func TestNewPlatformRouteSweep(t *testing.T) {
	hub := newplatHub(t)
	rec := &routeRecorder{mux: http.NewServeMux()}
	const origin = "https://dw.szuma.net:55055"
	if err := wireNewPlatform(context.Background(), rec, hub, newPlatformConfig{publicOrigin: origin}, identity.NewMemStore(), nil); err != nil {
		t.Fatal(err)
	}
	registerConsoleRoutes(rec, hub, true)
	ctx := context.Background()
	if _, err := hub.Onboarding.BootstrapAdmin(ctx, "Root", "rt", ""); err != nil { // 初始化脚本建的管理用户：必须改密
		t.Fatal(err)
	}
	if err := hub.Identity.Store.CreateSession(ctx, identity.Session{TokenHash: identity.HashSecret("tok-must"), UserIDLC: "root", ExpiresAt: hub.Identity.Now().Add(identity.SessionTTL)}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rec.mux)
	defer srv.Close()
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	do := func(method, path, tok, accept string) (int, string, string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader("{}"))
		if tok != "" {
			req.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: tok})
		}
		req.Header.Set("Accept", accept)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		if strings.HasPrefix(path, "/ws/") {
			req.Header.Set("Upgrade", "websocket")
			req.Header.Set("Connection", "Upgrade")
		}
		res, err := noFollow.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b := make([]byte, 200)
		n, _ := res.Body.Read(b)
		return res.StatusCode, res.Header.Get("Location"), strings.TrimSpace(string(b[:n]))
	}
	for _, token := range []string{"", "tok-must"} {
		if status, location, _ := do("GET", "/console/pwa-unknown", token, "text/html,application/xhtml+xml"); status != http.StatusNotFound || location != "" {
			t.Errorf("unknown Console subpath token=%q: status=%d location=%q, want 404 without redirect", token, status, location)
		}
	}

	seen := map[string]bool{}
	for _, p := range rec.patterns {
		seen[p] = true
	}
	// 防空转：扫描必须真的拿到了路由（记录器坏了、注册函数被绕过时这里先红）。
	// 防空转，也是验收三格之①（板 003a5de4：新平台下 /console、/api/console/platform、/api/console/agent-groups 曾 404）。
	for _, must := range []string{"GET /console", "GET /api/console/platform", "GET /api/console/agent-groups", "GET /api/console/agents",
		"GET /api/console/enroll/applications", "GET /view/{sessionName}", "/view/{sessionName}/{rest...}", "GET /ws/view/{sessionName}"} {
		if !seen[must] {
			t.Fatalf("route %q not registered; recorded %d routes", must, len(rec.patterns))
		}
	}
	for p := range r10AgentCredentialRoutes {
		if !seen[p] {
			t.Errorf("R10 Agent route %q not registered", p)
		}
	}
	for p := range r10ConsoleRoutes {
		if !seen[p] {
			t.Errorf("R10 Console route %q not registered", p)
		}
	}
	// R-V2-SPEC-TASK-SHIM-IMPL G4（翻转原「一条都不能注册」）：spec 与任务路由在新平台全部注册，且与旧平台注册的是同一组。
	// 认人：非豁免的照常进下面的全路由扫描（无会话 401／302、必须改密 403）；豁免的逐条钉住无凭据应答。
	oldRec := &routeRecorder{mux: http.NewServeMux()}
	registerSpecTaskRoutes(oldRec, newplatHub(t))
	for _, p := range oldRec.patterns {
		if !seen[p] {
			t.Errorf("spec/task route %q not registered in new-platform mode", p)
		}
	}
	nSpecTask := 0
	for _, p := range rec.patterns {
		if specTaskRoute.MatchString(p) && !r10ConsoleRoutes[p] {
			nSpecTask++
		}
	}
	if nSpecTask != len(oldRec.patterns) || nSpecTask != 112 {
		t.Errorf("spec/task routes in new-platform mode=%d, registerSpecTaskRoutes=%d (want both 112: prior109 plus3 R6 coordinate-review routes)", nSpecTask, len(oldRec.patterns))
	}
	for p := range newPlatformSpecTaskExempt {
		if !seen[p] {
			t.Errorf("spec/task exempt route %q is not registered", p)
		}
		if _, dup := newPlatformAuthExempt[p]; dup {
			t.Errorf("%q is in two exempt lists", p)
		}
	}
	for _, c := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/console/specs/x", 200},             // 共享页外壳（内容由页面再取，取不到即提示）
		{"GET", "/console/spec-assets/nope.js", 404}, // 不认识的资源名
		{"GET", "/api/specs/shared/nope", 404},
		{"PATCH", "/api/specs/shared/nope", 404}, // 查无此 spec 先于判权
		{"POST", "/api/specs/shared/nope/versions", 404},
		{"GET", "/api/agent/console/task-driver/specs/x/1/tasks", 403},
		{"GET", "/api/agent/console/tasks", 401},
		{"GET", "/api/agent/console/questions/q/clarifications", 401},
		{"POST", "/api/agent/console/questions/q/clarifications", 401},
		{"GET", "/api/agent/console/questions/q/clarifications/requests/r", 401},
		{"GET", "/api/agent/console/questions/q/clarification-images/f", 401},
		{"GET", "/api/agent/console/project-context", 401},
		{"GET", "/api/agent/console/tasks/x/blockers", 401},
		{"POST", "/api/agent/console/tasks/x/blockers", 401},
		{"GET", "/api/agent/console/tasks/x/blockers/y", 401},
		{"POST", "/api/agent/console/tasks/x/blockers/y", 401},
		{"PATCH", "/api/agent/console/tasks/x", 401},
		{"POST", "/api/agent/console/tasks/x/cases/mark", 401},
		{"POST", "/api/agent/console/specs", 401},
		{"PATCH", "/api/agent/console/specs/x", 401},
		{"POST", "/api/agent/console/specs/x/inferences", 403},
	} {
		if st, loc, body := do(c.method, c.path, "", "application/json"); st != c.want {
			t.Errorf("exempt %s %s without credentials: %d loc=%q %s, want %d", c.method, c.path, st, loc, body, c.want)
		}
	}
	for _, route := range []struct{ method, path string }{{"GET", "/console/ext/x"}, {"GET", "/api/console/ext/x/session"}, {"POST", "/api/console/ext/x/logout"}} {
		for _, token := range []string{"", "tok-must"} {
			if status, _, _ := do(route.method, route.path, token, "application/json"); status != 404 {
				t.Errorf("L03_UNWIRED_EXTERNAL_ROUTES_FAIL_CLOSED %s %s status=%d", route.method, route.path, status)
			}
		}
	}

	// 可选豁免：注册了就必须真公开 —— 无会话、不跟随跳转地取 HTML，得 200（不是 302 回登录页、也不是 401）。
	for p := range newPlatformOptionalExempt {
		if _, dup := newPlatformAuthExempt[p]; dup {
			t.Errorf("%q is in both exempt lists", p)
		}
		if !seen[p] {
			continue
		}
		path := p[strings.Index(p, " ")+1:]
		path = strings.ReplaceAll(path, "{$}", "")
		path = strings.Replace(path, "{asset}", "icon-192-bb34012aa73c5a11.png", 1)
		if st, loc, _ := do("GET", path, "", "text/html,application/xhtml+xml"); st != 200 {
			t.Errorf("optional public route %s: %d loc=%q, want 200 without a session", p, st, loc)
		}
	}
	for p := range newPlatformAuthExempt {
		if !seen[p] {
			t.Errorf("exempt route %q is no longer registered; drop it from the exempt list", p)
		}
	}
	if st, _, body := do("POST", "/api/console/account/password", "", "application/json"); st != 401 || !strings.Contains(body, "unauthenticated") {
		t.Errorf("password change without session: %d %s", st, body)
	}

	param := regexp.MustCompile(`\{[^}]*\}`)
	keys := append([]string(nil), rec.patterns...)
	sort.Strings(keys)
	checked := 0
	for _, k := range keys {
		if _, ok := newPlatformAuthExempt[k]; ok {
			continue
		}
		if _, ok := newPlatformOptionalExempt[k]; ok {
			continue
		}
		if _, ok := newPlatformSpecTaskExempt[k]; ok {
			continue
		}
		methods, path := []string{"GET", "POST"}, k // 不带方法的模式两种都扫
		if i := strings.Index(k, " "); i > 0 {
			methods, path = []string{k[:i]}, k[i+1:]
		}
		path = strings.ReplaceAll(path, "{$}", "")
		concrete := param.ReplaceAllString(path, "x")
		for _, method := range methods {
			for _, accept := range []string{"application/json", "text/html,application/xhtml+xml"} {
				page := method == "GET" && strings.HasPrefix(accept, "text/html") && !strings.HasPrefix(concrete, "/api/") && !strings.HasPrefix(concrete, "/ws/")
				for _, c := range []struct {
					tok, wantLoc, wantErr string
					wantStatus            int
				}{
					{"", "/console/login", "unauthenticated", 401},
					{"tok-must", "/console/login#change", "must_change_password", 403},
				} {
					st, loc, body := do(method, concrete, c.tok, accept)
					checked++
					if r10AgentCredentialRoutes[k] {
						if st != 401 || !strings.Contains(body, "agent_auth_required") {
							t.Errorf("R10_AGENT_CREDENTIAL_GUARD %s [%s] cookie=%q: %d %s", k, accept, c.tok, st, body)
						}
						continue
					}
					if page {
						if st != 302 || loc != c.wantLoc {
							t.Errorf("%s %s [%s] session=%q: %d loc=%q, want 302 %s", method, path, accept, c.tok, st, loc, c.wantLoc)
						}
					} else if st != c.wantStatus || !strings.Contains(body, c.wantErr) {
						t.Errorf("%s %s [%s] session=%q: %d %s, want %d %s", method, path, accept, c.tok, st, body, c.wantStatus, c.wantErr)
					}
				}
			}
		}
	}
	t.Logf("routes recorded=%d exempt=%d requests checked=%d", len(rec.patterns), len(newPlatformAuthExempt), checked)
}

// The legacy task-board URL is a compatibility entrance into the Console
// workspace. Exercise the real registered route: the browser fixture covers
// the workspace consuming task_manager, but must not stand in for this router
// contract.
func TestConsoleTasksCompatibilityRoute(t *testing.T) {
	ctx := context.Background()
	hub := newplatHub(t)
	identities := identity.NewMemStore()
	rec := &routeRecorder{mux: http.NewServeMux()}
	const origin = "https://dw.example"
	if err := wireNewPlatform(ctx, rec, hub, newPlatformConfig{publicOrigin: origin}, identities, nil); err != nil {
		t.Fatal(err)
	}
	registerConsoleRoutes(rec, hub, true)
	now := hub.Identity.Now()
	if err := identities.CreateUser(ctx, identity.User{UserID: "owner", ShortName: "own", Type: identity.UserPlatformAdmin, State: identity.UserActive, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := identities.CreateSession(ctx, identity.Session{TokenHash: identity.HashSecret("task-route-token"), UserIDLC: "owner", ExpiresAt: now.Add(identity.SessionTTL)}); err != nil {
		t.Fatal(err)
	}

	do := func(path, token string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Accept", "text/html,application/xhtml+xml")
		req.Header.Set("Origin", origin)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: token})
		}
		rr := httptest.NewRecorder()
		rec.mux.ServeHTTP(rr, req)
		return rr
	}

	if rr := do("/console/tasks?embedded=1", "task-route-token"); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "<h1>任务管理</h1>") {
		t.Fatalf("embedded task board: status=%d body=%q", rr.Code, rr.Body.String())
	}
	for _, tc := range []struct {
		path, want string
	}{
		{"/console/tasks", "/console?task_manager=1"},
		{"/console/tasks?spec_id=spec%20x%2F%3F%26", "/console?task_manager=1&spec_id=spec+x%2F%3F%26"},
	} {
		rr := do(tc.path, "task-route-token")
		if rr.Code != http.StatusFound || rr.Header().Get("Location") != tc.want {
			t.Errorf("legacy %s: status=%d location=%q, want 302 %q", tc.path, rr.Code, rr.Header().Get("Location"), tc.want)
		}
	}
	for _, path := range []string{"/console/tasks?embedded=1", "/console/tasks?spec_id=spec-x"} {
		rr := do(path, "")
		if rr.Code != http.StatusFound || rr.Header().Get("Location") != "/console/login" {
			t.Errorf("anonymous %s: status=%d location=%q, want 302 /console/login", path, rr.Code, rr.Header().Get("Location"))
		}
	}
}

// specTaskRoute specs 与 task-board 两组功能的路由形状（页面、console 接口、Agent capability 接口、共享链接）。
var specTaskRoute = regexp.MustCompile(`/(console/spec-clarifications|console/clarification-return|console/pm-specs|console/specs|console/tasks|console/questions|console/spec-templates|console/spec-assets|api/console/pm-spec-flow|api/console/specs|api/console/task-|api/console/questions|api/console/spec-template|api/console/tasks|api/console/spec-editors|api/agent/console/|api/specs/shared)`)
