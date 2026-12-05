package m8

// KB-006/KB-011 Console 只读检索面测试：主体只取已认证上下文、loopback 携 Hub 凭据传递主体、
// 统一拒绝、no-store、方法守卫、strict 查询白名单、CSP script-hash、凭据不进页面、默认关。

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type capturedDatad struct {
	auth      string
	path      string
	principal string
	q         string
	ref       string
	reference string
	called    int
}

func mockDatadKB(t *testing.T, capture *capturedDatad, status int, respBody string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capture.called++
		capture.auth = r.Header.Get("Authorization")
		capture.path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		if v, ok := body["principal"].(string); ok {
			capture.principal = v
		}
		if v, ok := body["q"].(string); ok {
			capture.q = v
		}
		if v, ok := body["ref"].(string); ok {
			capture.ref = v
		}
		if v, ok := body["reference"].(string); ok {
			capture.reference = v
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respBody))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func kbTestHub(srv *httptest.Server) *Hub {
	return &Hub{KBReader: &kbReadService{base: srv.URL, token: "test-hub-kb-token", client: srv.Client()}}
}

func kbPrincipalReq(method, target string, principal string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	if principal != "" {
		r = r.WithContext(context.WithValue(r.Context(), consolePrincipalContextKey{}, principal))
	}
	return r
}

// 默认关：DW_KB_READ_ENABLED 未设 ⇒ KBReader nil ⇒ 503，不暴露检索面。
func TestKBReadDefaultOff(t *testing.T) {
	t.Setenv("DW_KB_READ_ENABLED", "")
	h := &Hub{}
	h.configureKBRead()
	if h.KBReader != nil {
		t.Fatal("默认关时不得启用 KBReader")
	}
	for _, handler := range []http.HandlerFunc{h.HandleKBRead, h.HandleKBFetch, h.HandleKBReadPage} {
		w := httptest.NewRecorder()
		handler(w, kbPrincipalReq("GET", "/", "zzc-pm-2642"))
		if w.Code != 503 {
			t.Fatalf("默认关 want 503 got %d", w.Code)
		}
	}
}

// 主体只取已认证上下文，经 loopback 携 Hub 凭据传递给 datad；datad 收到的 principal＝上下文值。
func TestKBReadConveysAuthenticatedPrincipal(t *testing.T) {
	capture := &capturedDatad{}
	srv := mockDatadKB(t, capture, 200, `{"hits":[{"reference":"opaque-1","snippet":"授权命中","anchor":{"ref":"main","commit":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","path":"runbooks/guide.md","chunk":"c1"}}]}`)
	h := kbTestHub(srv)
	w := httptest.NewRecorder()
	h.HandleKBRead(w, kbPrincipalReq("GET", "/api/console/kb-read?q=needle&top_k=5", "zzc-pm-2642"))
	if w.Code != 200 {
		t.Fatalf("获权检索 want 200 got %d: %s", w.Code, w.Body.String())
	}
	if capture.called != 1 || capture.path != "/v1/kb/read/query" {
		t.Fatalf("必须经 loopback 调 datad 读面: %+v", capture)
	}
	if capture.auth != "Bearer test-hub-kb-token" {
		t.Fatalf("必须携 Hub 专用凭据: %q", capture.auth)
	}
	if capture.principal != "zzc-pm-2642" {
		t.Fatalf("datad 收到的主体须为已认证上下文值: %q", capture.principal)
	}
	if capture.q != "needle" {
		t.Fatalf("查询词传递: %q", capture.q)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("API 必须 no-store")
	}
}

// 无已认证主体 ⇒ 统一拒绝（404），不调 datad（绝不从参数取主体）。
func TestKBReadNoPrincipalUnifiedDeny(t *testing.T) {
	capture := &capturedDatad{}
	srv := mockDatadKB(t, capture, 200, `{"hits":[]}`)
	h := kbTestHub(srv)
	w := httptest.NewRecorder()
	h.HandleKBRead(w, kbPrincipalReq("GET", "/api/console/kb-read?q=needle", ""))
	if w.Code != 404 || !strings.Contains(w.Body.String(), "NOT_FOUND_OR_HIDDEN") {
		t.Fatalf("无主体 want 404 统一拒绝 got %d: %s", w.Code, w.Body.String())
	}
	if capture.called != 0 {
		t.Fatalf("无主体不得调 datad: called=%d", capture.called)
	}
}

// 浏览器自报主体参数不被采信：principal 参数不在白名单 ⇒ 400，且 datad 收到的是上下文主体。
func TestKBReadRejectsSelfReportedPrincipalParam(t *testing.T) {
	capture := &capturedDatad{}
	srv := mockDatadKB(t, capture, 200, `{"hits":[]}`)
	h := kbTestHub(srv)
	w := httptest.NewRecorder()
	h.HandleKBRead(w, kbPrincipalReq("GET", "/api/console/kb-read?q=needle&principal=evil", "zzc-pm-2642"))
	if w.Code != 400 {
		t.Fatalf("非白名单参数 want 400 got %d", w.Code)
	}
	if capture.called != 0 {
		t.Fatalf("坏参数不得调 datad")
	}
}

// datad 统一拒绝（404）⇒ Console 透传 NOT_FOUND_OR_HIDDEN。
func TestKBReadUnifiedDenyPassthrough(t *testing.T) {
	capture := &capturedDatad{}
	srv := mockDatadKB(t, capture, 404, `{"error":"NOT_FOUND_OR_HIDDEN"}`)
	h := kbTestHub(srv)
	w := httptest.NewRecorder()
	h.HandleKBRead(w, kbPrincipalReq("GET", "/api/console/kb-read?q=needle", "zzc-pm-2642"))
	if w.Code != 404 || !strings.Contains(w.Body.String(), "NOT_FOUND_OR_HIDDEN") {
		t.Fatalf("统一拒绝透传 got %d: %s", w.Code, w.Body.String())
	}
}

// datad 凭据/服务问题（403/503）⇒ Console fail-closed 503，不泄露内部差异。
func TestKBReadServiceFailureClosed(t *testing.T) {
	for _, status := range []int{401, 403, 501, 503} {
		capture := &capturedDatad{}
		srv := mockDatadKB(t, capture, status, `{"error":"internal-detail"}`)
		h := kbTestHub(srv)
		w := httptest.NewRecorder()
		h.HandleKBRead(w, kbPrincipalReq("GET", "/api/console/kb-read?q=needle", "zzc-pm-2642"))
		if w.Code != 503 {
			t.Fatalf("datad %d ⇒ Console want 503 got %d", status, w.Code)
		}
		if strings.Contains(w.Body.String(), "internal-detail") {
			t.Fatalf("不得泄露 datad 内部错误: %s", w.Body.String())
		}
	}
}

// 方法守卫：非 GET ⇒ 405（只读面）。
func TestKBReadMethodGuard(t *testing.T) {
	capture := &capturedDatad{}
	srv := mockDatadKB(t, capture, 200, `{}`)
	h := kbTestHub(srv)
	for _, method := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		w := httptest.NewRecorder()
		h.HandleKBRead(w, kbPrincipalReq(method, "/api/console/kb-read?q=needle", "zzc-pm-2642"))
		if w.Code != 405 {
			t.Fatalf("%s want 405 got %d", method, w.Code)
		}
	}
	if capture.called != 0 {
		t.Fatal("写方法不得调 datad")
	}
}

// fetch 按 ref＋reference 路由，主体取上下文。
func TestKBFetchConveysPrincipalAndRef(t *testing.T) {
	capture := &capturedDatad{}
	srv := mockDatadKB(t, capture, 200, `{"text":"详情正文","anchor":{"ref":"preprod","commit":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","path":"runbooks/guide.md","chunk":"c1"}}`)
	h := kbTestHub(srv)
	w := httptest.NewRecorder()
	h.HandleKBFetch(w, kbPrincipalReq("GET", "/api/console/kb-fetch?ref=preprod&reference=opaque-9", "zzc-pm-2642"))
	if w.Code != 200 {
		t.Fatalf("fetch want 200 got %d: %s", w.Code, w.Body.String())
	}
	if capture.path != "/v1/kb/read/fetch" || capture.ref != "preprod" || capture.reference != "opaque-9" || capture.principal != "zzc-pm-2642" {
		t.Fatalf("fetch 传递不符: %+v", capture)
	}
}

// 页面：CSP script-hash、no-store、img-src none、脚本内嵌；凭据不进页面正文。
func TestKBReadPagePolicyAndNoCredential(t *testing.T) {
	capture := &capturedDatad{}
	srv := mockDatadKB(t, capture, 200, `{}`)
	h := kbTestHub(srv)
	w := httptest.NewRecorder()
	h.HandleKBReadPage(w, kbPrincipalReq("GET", "/console/kb", "zzc-pm-2642"))
	if w.Code != 200 {
		t.Fatalf("page want 200 got %d", w.Code)
	}
	csp := w.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'sha256-") || !strings.Contains(csp, "img-src 'none'") || !strings.Contains(csp, "connect-src 'self'") {
		t.Fatalf("页面 CSP 不符: %q", csp)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("页面必须 no-store")
	}
	body := w.Body.String()
	if strings.Contains(body, "/*KB_SCRIPT*/") {
		t.Fatal("脚本未内嵌")
	}
	if strings.Contains(body, "test-hub-kb-token") {
		t.Fatal("服务凭据绝不得进页面正文")
	}
	if strings.Contains(body, "切换") || strings.Contains(body, "data-identity") {
		t.Fatal("合成身份切换器不得入生产页")
	}
}

// configureKBRead：非 loopback 地址 ⇒ 不启用（KB-011 只经 loopback）。
func TestConfigureKBReadLoopbackOnly(t *testing.T) {
	t.Setenv("DW_KB_READ_ENABLED", "1")
	t.Setenv("DW_KB_DATAD_ADDR", "0.0.0.0:8796")
	dir := t.TempDir()
	tokenFile := filepath.Join(dir, "token")
	if e := os.WriteFile(tokenFile, []byte("test-token"), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("DW_KB_DATAD_TOKEN_FILE", tokenFile)
	h := &Hub{}
	h.configureKBRead()
	if h.KBReader != nil {
		t.Fatal("非 loopback 地址不得启用")
	}
}

// configureKBRead：松权限凭据文件 ⇒ 不启用（凭据卫生）。
func TestConfigureKBReadTokenFile0600(t *testing.T) {
	t.Setenv("DW_KB_READ_ENABLED", "1")
	t.Setenv("DW_KB_DATAD_ADDR", "127.0.0.1:8796")
	dir := t.TempDir()
	tokenFile := filepath.Join(dir, "token")
	if e := os.WriteFile(tokenFile, []byte("test-token"), 0644); e != nil {
		t.Fatal(e)
	}
	t.Setenv("DW_KB_DATAD_TOKEN_FILE", tokenFile)
	h := &Hub{}
	h.configureKBRead()
	if h.KBReader != nil {
		t.Fatal("松权限凭据文件不得启用")
	}
	// 0600 ⇒ 启用，base 为 loopback。
	if e := os.Chmod(tokenFile, 0600); e != nil {
		t.Fatal(e)
	}
	h2 := &Hub{}
	h2.configureKBRead()
	if h2.KBReader == nil || !strings.HasPrefix(h2.KBReader.base, "http://127.0.0.1:") {
		t.Fatalf("0600 凭据＋loopback 应启用: %+v", h2.KBReader)
	}
}
