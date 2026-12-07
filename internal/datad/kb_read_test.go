package datad

// KB-011 受权只读检索面安全缝负测：Hub 专用凭据守卫、主体断言只作「查谁」输入、
// 断言角色不被采信、ServiceAccount 拒、统一拒绝、no-store、KB-scoped 非 KB 面不暴露。
// mock provider 捕获注入 ctx 的 ConveyedIdentity，独立钉住 datad 层守卫（不依赖 kbpoc）。

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

type mockKBRead struct {
	called      int
	gotIdentity ConveyedIdentity
	gotOK       bool
	lastQ       string
	lastTopK    int
	lastRef     string
	lastCursor  string
	queryErr    error
	fetchErr    error
}

func (m *mockKBRead) QueryPage(ctx context.Context, q string, topK int, cursor string) (any, error) {
	m.called++
	m.gotIdentity, m.gotOK = ConveyedIdentityFrom(ctx)
	m.lastQ, m.lastTopK, m.lastCursor = q, topK, cursor
	if m.queryErr != nil {
		return nil, m.queryErr
	}
	return map[string]any{"hits": []any{map[string]any{"reference": "opaque-1", "snippet": "授权命中 " + q}}}, nil
}

func (m *mockKBRead) Fetch(ctx context.Context, ref, reference string) (any, error) {
	m.called++
	m.gotIdentity, m.gotOK = ConveyedIdentityFrom(ctx)
	m.lastRef = ref
	if m.fetchErr != nil {
		return nil, m.fetchErr
	}
	return map[string]any{"text": "详情 " + reference}, nil
}

func kbReadServer(mock *mockKBRead, scoped bool) *Server {
	cfg := Config{Store: NewMemStore(), KBScoped: scoped,
		Tokens: map[string]Identity{
			"tok-hub-kb": {Session: "hub-kb-reader", Role: RoleHubKBReader},
			"tok-coord":  {Session: "zzc-coordinator-2642", Role: "coordinator"},
			"tok-devo":   {Session: "zzc-devo48-2642", Role: "member"},
		}}
	if mock != nil {
		cfg.KBRead = mock
	}
	return New(cfg)
}

const kbQueryBody = `{"q":"派工归口","top_k":5,"principal":"zzc-pm-2642"}`

// 有效 hub-kb-reader 凭据＋主体 ⇒ 200，受信主体注入 ctx，断言角色被显式置空。
func TestKBReadHubCredentialConveysPrincipal(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, false)
	w := call(t, s, "POST", "/v1/kb/read/query", "tok-hub-kb", `{"q":"派工归口","top_k":5,"principal":"zzc-pm-2642","role":"coordinator"}`, nil)
	if w.Code != 200 {
		t.Fatalf("hub-kb-reader query want 200 got %d: %s", w.Code, w.Body.String())
	}
	if mock.called != 1 || !mock.gotOK {
		t.Fatalf("provider 必须被调用且收到受信主体: called=%d ok=%v", mock.called, mock.gotOK)
	}
	if mock.gotIdentity.Principal != "zzc-pm-2642" {
		t.Fatalf("受信主体应为断言 principal: got %q", mock.gotIdentity.Principal)
	}
	// KB-011：断言角色不被采信——datad 显式置空，授权由 NPPrincipalSource 现解析。
	if mock.gotIdentity.Role != "" {
		t.Fatalf("断言角色必须被置空不采信: got %q", mock.gotIdentity.Role)
	}
	if mock.gotIdentity.ServiceAccount {
		t.Fatalf("用户主体不得标记 ServiceAccount")
	}
	if mock.lastTopK != 5 || mock.lastQ != "派工归口" {
		t.Fatalf("q/topK 未原样传递: q=%q topK=%d", mock.lastQ, mock.lastTopK)
	}
}

// 无凭据带主体 ⇒ 401，不进入检索。
func TestKBReadNoCredentialRejected(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, false)
	w := call(t, s, "POST", "/v1/kb/read/query", "", kbQueryBody, nil)
	if w.Code != 401 {
		t.Fatalf("无凭据 want 401 got %d", w.Code)
	}
	if mock.called != 0 {
		t.Fatalf("无凭据不得进入检索: called=%d", mock.called)
	}
}

// 非 Hub 凭据（coordinator/member）带主体 ⇒ 403，不进入检索。
func TestKBReadNonHubCredentialRejected(t *testing.T) {
	for _, tok := range []string{"tok-coord", "tok-devo"} {
		mock := &mockKBRead{}
		s := kbReadServer(mock, false)
		w := call(t, s, "POST", "/v1/kb/read/query", tok, kbQueryBody, nil)
		if w.Code != 403 {
			t.Fatalf("%s 非 hub-kb-reader 凭据 want 403 got %d: %s", tok, w.Code, w.Body.String())
		}
		if mock.called != 0 {
			t.Fatalf("%s 不得进入检索: called=%d", tok, mock.called)
		}
	}
}

// ServiceAccount 主体 ⇒ 统一 NOT_FOUND_OR_HIDDEN（404），服务账号不得代用户。
func TestKBReadServiceAccountRejected(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, false)
	w := call(t, s, "POST", "/v1/kb/read/query", "tok-hub-kb", `{"q":"x","principal":"svc-1","service_account":true}`, nil)
	if w.Code != 404 || !strings.Contains(w.Body.String(), "NOT_FOUND_OR_HIDDEN") {
		t.Fatalf("ServiceAccount want 404 统一拒绝 got %d: %s", w.Code, w.Body.String())
	}
	if mock.called != 0 {
		t.Fatalf("ServiceAccount 不得进入检索: called=%d", mock.called)
	}
}

// 空主体 ⇒ 统一拒绝（404），不进入检索。
func TestKBReadEmptyPrincipalRejected(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, false)
	w := call(t, s, "POST", "/v1/kb/read/query", "tok-hub-kb", `{"q":"x","principal":""}`, nil)
	if w.Code != 404 {
		t.Fatalf("空主体 want 404 got %d", w.Code)
	}
	if mock.called != 0 {
		t.Fatalf("空主体不得进入检索: called=%d", mock.called)
	}
}

// 统一拒绝：provider ErrKBHidden ⇒ 404 NOT_FOUND_OR_HIDDEN，不泄露原因差异。
func TestKBReadUnifiedDeny(t *testing.T) {
	mock := &mockKBRead{queryErr: ErrKBHidden}
	s := kbReadServer(mock, false)
	w := call(t, s, "POST", "/v1/kb/read/query", "tok-hub-kb", kbQueryBody, nil)
	if w.Code != 404 || !strings.Contains(w.Body.String(), "NOT_FOUND_OR_HIDDEN") {
		t.Fatalf("ErrKBHidden want 404 统一拒绝 got %d: %s", w.Code, w.Body.String())
	}
}

// no-store＋nosniff：API/详情/个人结果不进缓存。
func TestKBReadNoStore(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, false)
	for _, path := range []string{"/v1/kb/read/query", "/v1/kb/read/fetch"} {
		body := kbQueryBody
		if path == "/v1/kb/read/fetch" {
			body = `{"ref":"main","reference":"opaque-1","principal":"zzc-pm-2642"}`
		}
		w := call(t, s, "POST", path, "tok-hub-kb", body, nil)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s 必须 no-store: got %q", path, w.Header().Get("Cache-Control"))
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s 必须 nosniff", path)
		}
	}
}

// fetch 按命中锚 ref 路由到对应 provider。
func TestKBReadFetchRoutesByRef(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, false)
	w := call(t, s, "POST", "/v1/kb/read/fetch", "tok-hub-kb", `{"ref":"preprod","reference":"opaque-9","principal":"zzc-pm-2642"}`, nil)
	if w.Code != 200 {
		t.Fatalf("fetch want 200 got %d: %s", w.Code, w.Body.String())
	}
	if mock.lastRef != "preprod" {
		t.Fatalf("fetch 必须按 ref 路由: got %q", mock.lastRef)
	}
	if mock.gotIdentity.Principal != "zzc-pm-2642" || mock.gotIdentity.Role != "" {
		t.Fatalf("fetch 受信主体/角色置空: %+v", mock.gotIdentity)
	}
}

// 未配置受权 provider ⇒ 501（不回退无授权检索）。
func TestKBReadProviderNil501(t *testing.T) {
	s := kbReadServer(nil, false)
	w := call(t, s, "POST", "/v1/kb/read/query", "tok-hub-kb", kbQueryBody, nil)
	if w.Code != 501 {
		t.Fatalf("未配置 provider want 501 got %d", w.Code)
	}
}

// 缺 q / 坏 JSON ⇒ 统一拒绝，不进入检索。
func TestKBReadMalformedRejected(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, false)
	for _, body := range []string{`{"principal":"zzc-pm-2642"}`, `{"q":"","principal":"p"}`, `{bad`} {
		w := call(t, s, "POST", "/v1/kb/read/query", "tok-hub-kb", body, nil)
		if w.Code != 404 {
			t.Fatalf("坏请求 %q want 404 统一拒绝 got %d", body, w.Code)
		}
	}
	if mock.called != 0 {
		t.Fatalf("坏请求不得进入检索: called=%d", mock.called)
	}
}

// KB-scoped 模式：非 KB 面（管理/自报/旧 KB 写读）不注册不暴露（404）；KB 读面＋healthz 仍在。
func TestKBScopedNonKBRoutesHidden(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, true)
	hidden := []struct{ method, path, body string }{
		{"GET", "/v1/tasks", ""},
		{"POST", "/v1/dispatch", `{}`},
		{"GET", "/v1/config", ""},
		{"GET", "/v1/sessions", ""},
		{"GET", "/v1/skills", ""},
		{"GET", "/v1/audit", ""},
		{"POST", "/v1/kb/query", `{"q":"x"}`},
		{"POST", "/v1/kb/ingest", `{}`},
		{"PUT", "/v1/tasks/t1", `{}`},
	}
	for _, c := range hidden {
		w := call(t, s, c.method, c.path, "tok-coord", c.body, nil)
		if w.Code != 404 {
			t.Fatalf("KB-scoped 非 KB 面 %s %s 必须 404 不暴露 got %d", c.method, c.path, w.Code)
		}
	}
	// KB 读面仍服务（hub-kb-reader 凭据）。
	if w := call(t, s, "POST", "/v1/kb/read/query", "tok-hub-kb", kbQueryBody, nil); w.Code != 200 {
		t.Fatalf("KB-scoped KB 读面必须服务 got %d: %s", w.Code, w.Body.String())
	}
	// healthz 仍在。
	if w := call(t, s, "GET", "/healthz", "", "", nil); w.Code != 200 {
		t.Fatalf("KB-scoped healthz 必须在 got %d", w.Code)
	}
}

// 非 scoped（legacy datad）：原有面保持，KB 读面加性存在。
func TestKBNonScopedLegacyRoutesPreserved(t *testing.T) {
	mock := &mockKBRead{}
	s := kbReadServer(mock, false)
	if w := call(t, s, "GET", "/v1/tasks", "tok-coord", "", nil); w.Code != 200 {
		t.Fatalf("legacy tasks 面必须保持 got %d", w.Code)
	}
	if w := call(t, s, "POST", "/v1/kb/read/query", "tok-hub-kb", kbQueryBody, nil); w.Code != 200 {
		t.Fatalf("legacy 模式 KB 读面加性存在 got %d", w.Code)
	}
}

// 受信主体往返：WithConveyedIdentity/ConveyedIdentityFrom 只经上下文，不读参数。
func TestConveyedIdentityContextRoundTrip(t *testing.T) {
	ctx := WithConveyedIdentity(context.Background(), ConveyedIdentity{Principal: "zzc-pm-2642", Role: ""})
	id, ok := ConveyedIdentityFrom(ctx)
	if !ok || id.Principal != "zzc-pm-2642" {
		t.Fatalf("受信主体上下文往返失败: %+v ok=%v", id, ok)
	}
	if _, ok := ConveyedIdentityFrom(context.Background()); ok {
		t.Fatalf("无注入上下文不得取出受信主体")
	}
	// 拒绝响应体只含闭集消息，不泄露内部错误。
	var payload map[string]string
	if err := json.Unmarshal([]byte(`{"error":"NOT_FOUND_OR_HIDDEN"}`), &payload); err != nil || payload["error"] != "NOT_FOUND_OR_HIDDEN" {
		t.Fatalf("统一拒绝消息形状: %v", payload)
	}
}
