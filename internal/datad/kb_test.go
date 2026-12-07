package datad

// kb-phase1 B1:旧 fsgrep 旁路关闭负测(设计 §14)＋KBProvider 可测接口边界＋P8 token 轮换。

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func testServerKB(t *testing.T) *Server {
	t.Helper()
	ms := NewMemStore()
	return New(Config{Store: ms,
		Tokens: map[string]Identity{
			"tok-coord": {Session: "zzc-public11-2642", Role: "coordinator"},
			"tok-devo":  {Session: "zzc-public21-2642", Role: "member"},
		}})
}

// stubAuthorizedKB 模拟受权 provider(先过滤后检索在 provider 内完成,如 internal/kbpoc):
// 只用于钉住 KBProvider 接口可测边界,不是产品实现。
type stubAuthorizedKB struct{ lastTopK int }

func (s *stubAuthorizedKB) Query(_ context.Context, q string, topK int) ([]KBHit, error) {
	s.lastTopK = topK
	return []KBHit{{Source: "opaque-ref-1", Chunk: "授权命中 " + q, Score: 1}}, nil
}

func (s *stubAuthorizedKB) Ingest(context.Context, KBDoc) error {
	return errors.New("ingest retired")
}

// 设计 §14:旧写口改造完成前 MUST 关闭——任何角色一律 501,不得只凭 coordinator 绕过。
func TestKBIngestClosedMUST(t *testing.T) {
	doc := `{"source":"rules-22.md","content":"规约22:派工归口coordinator,发版归口终校。"}`
	s := testServerKB(t)
	for _, tok := range []string{"tok-devo", "tok-coord"} {
		if w := call(t, s, "POST", "/v1/kb/ingest", tok, doc, nil); w.Code != 501 {
			t.Fatalf("%s ingest 旧写口必须关闭(501),got %d: %s", tok, w.Code, w.Body.String())
		}
	}
	// 未认证仍 401(withAuth 边界保留)。
	if w := call(t, s, "POST", "/v1/kb/ingest", "", doc, nil); w.Code != 401 {
		t.Fatalf("无 token ingest want 401 got %d", w.Code)
	}
	// 关闭与 provider 配置无关:即使配了受权 provider,旧写口也不得复活。
	s2 := New(Config{Store: NewMemStore(), KB: &stubAuthorizedKB{},
		Tokens: map[string]Identity{"tok-coord": {Session: "zzc-public11-2642", Role: "coordinator"}}})
	if w := call(t, s2, "POST", "/v1/kb/ingest", "tok-coord", doc, nil); w.Code != 501 {
		t.Fatalf("配置 provider 后旧写口仍必须 501,got %d", w.Code)
	}
}

// 设计 §14:旧无授权 query 不得继续作旁路——未配置受权 provider 时一律 501,
// 不回退全目录扫描(FSGrepProvider 已从本包移除,无法再被接线)。
func TestKBLegacyQueryBypassClosed(t *testing.T) {
	s := testServerKB(t)
	for _, tok := range []string{"tok-devo", "tok-coord"} {
		if w := call(t, s, "POST", "/v1/kb/query", tok, `{"q":"派工归口"}`, nil); w.Code != 501 {
			t.Fatalf("token=%s 未配置受权 provider 时 query 必须 501(旧旁路关闭),got %d: %s", tok, w.Code, w.Body.String())
		}
	}
	if w := call(t, s, "POST", "/v1/kb/query", "", `{"q":"x"}`, nil); w.Code != 401 {
		t.Fatalf("无 token query want 401 got %d", w.Code)
	}
}

// 冻结 §6:KBProvider 接口保留可测边界——受权 provider 经 Config.KB 接线后 query 可服务,
// topK 原样传递;旧写口保持关闭。
func TestKBProviderInterfaceBoundary(t *testing.T) {
	stub := &stubAuthorizedKB{}
	s := New(Config{Store: NewMemStore(), KB: stub,
		Tokens: map[string]Identity{"tok-devo": {Session: "zzc-public21-2642", Role: "member"}}})
	w := call(t, s, "POST", "/v1/kb/query", "tok-devo", `{"q":"派工归口","top_k":3}`, nil)
	if w.Code != 200 {
		t.Fatalf("受权 provider query got %d: %s", w.Code, w.Body.String())
	}
	if stub.lastTopK != 3 {
		t.Fatalf("topK 未原样传递:got %d", stub.lastTopK)
	}
	if !strings.Contains(w.Body.String(), "opaque-ref-1") {
		t.Fatalf("命中应来自受权 provider:%s", w.Body.String())
	}
}

func TestP8TokenRotation(t *testing.T) {
	s, _ := testServer()
	// 双活窗:新旧同表→旧新都通
	s.ReloadTokens(map[string]Identity{
		"tok-devo":     {Session: "zzc-public21-2642", Role: "member"},
		"tok-devo-new": {Session: "zzc-public21-2642", Role: "member"},
	})
	if w := call(t, s, "GET", "/v1/tasks", "tok-devo", "", nil); w.Code != 200 {
		t.Fatalf("双活窗旧token got %d", w.Code)
	}
	if w := call(t, s, "GET", "/v1/tasks", "tok-devo-new", "", nil); w.Code != 200 {
		t.Fatalf("双活窗新token got %d", w.Code)
	}
	// 窗末:仅新
	s.ReloadTokens(map[string]Identity{
		"tok-devo-new": {Session: "zzc-public21-2642", Role: "member"},
	})
	if w := call(t, s, "GET", "/v1/tasks", "tok-devo", "", nil); w.Code != 401 {
		t.Fatalf("轮换后旧token want 401 got %d", w.Code)
	}
	if w := call(t, s, "GET", "/v1/tasks", "tok-devo-new", "", nil); w.Code != 200 {
		t.Fatalf("轮换后新token got %d", w.Code)
	}
}
