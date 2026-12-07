package fileservice

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"
)

func feishuPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func newFeishuRepo(t *testing.T) *Repository {
	t.Helper()
	repo, err := OpenRepository(filepath.Join(t.TempDir(), "files.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { repo.Close() })
	return repo
}

func postMedia(h FeishuMediaHandler, tenant string, body []byte, auth bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/internal/files/feishu-media?tenant="+tenant, bytes.NewReader(body))
	if auth {
		req.Header.Set("Authorization", "Bearer "+h.Token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestFeishuMediaRequiresAuth(t *testing.T) {
	h := FeishuMediaHandler{Repo: newFeishuRepo(t), Token: "SYNTHETIC"}
	w := postMedia(h, "t1", feishuPNG(t, 20, 20), false)
	if w.Code != 404 {
		t.Fatalf("FEISHU_MEDIA_NO_AUTH got %d", w.Code)
	}
}

func TestFeishuMediaStoreAndRead(t *testing.T) {
	h := FeishuMediaHandler{Repo: newFeishuRepo(t), Token: "SYNTHETIC"}
	body := feishuPNG(t, 640, 200)
	w := postMedia(h, "t1", body, true)
	if w.Code != 200 {
		t.Fatalf("store got %d %s", w.Code, w.Body)
	}
	var res map[string]any
	json.Unmarshal(w.Body.Bytes(), &res)
	if _, hasURL := res["url"]; hasURL {
		t.Fatal("FEISHU_MEDIA_PUBLIC_URL")
	}
	id, _ := res["file_id"].(string)
	if id == "" || res["sha256"] == "" || res["width"].(float64) != 640 {
		t.Fatalf("bad manifest %v", res)
	}
	req := httptest.NewRequest("GET", "/internal/files/feishu-media?file_id="+id+"&tenant=t1", nil)
	req.Header.Set("Authorization", "Bearer "+h.Token)
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != 200 || !bytes.Equal(rw.Body.Bytes(), body) {
		t.Fatalf("read got %d equal=%v", rw.Code, bytes.Equal(rw.Body.Bytes(), body))
	}
	if rw.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("FEISHU_MEDIA_CACHEABLE")
	}
}

func TestFeishuMediaTenantIsolation(t *testing.T) {
	h := FeishuMediaHandler{Repo: newFeishuRepo(t), Token: "SYNTHETIC"}
	w := postMedia(h, "t1", feishuPNG(t, 20, 20), true)
	var res map[string]any
	json.Unmarshal(w.Body.Bytes(), &res)
	id := res["file_id"].(string)
	req := httptest.NewRequest("GET", "/internal/files/feishu-media?file_id="+id+"&tenant=t2", nil)
	req.Header.Set("Authorization", "Bearer "+h.Token)
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != 404 {
		t.Fatalf("FEISHU_MEDIA_CROSS_TENANT got %d", rw.Code)
	}
}

func TestFeishuMediaRejectsSmallAndOversize(t *testing.T) {
	h := FeishuMediaHandler{Repo: newFeishuRepo(t), Token: "SYNTHETIC"}
	if w := postMedia(h, "t1", feishuPNG(t, 9, 9), true); w.Code != 415 {
		t.Fatalf("9x9 got %d want 415", w.Code)
	}
	big := make([]byte, (5<<20)+1)
	copy(big, feishuPNG(t, 10, 10))
	if w := postMedia(h, "t1", big, true); w.Code != 413 {
		t.Fatalf("oversize got %d want 413", w.Code)
	}
}

func TestFeishuMediaBadTenant(t *testing.T) {
	h := FeishuMediaHandler{Repo: newFeishuRepo(t), Token: "SYNTHETIC"}
	for _, tenant := range []string{"", "bad tenant", "a/b"} {
		query := url.Values{}
		query.Set("tenant", tenant)
		req := httptest.NewRequest("POST", "/internal/files/feishu-media?"+query.Encode(), bytes.NewReader(feishuPNG(t, 20, 20)))
		req.Header.Set("Authorization", "Bearer "+h.Token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 404 {
			t.Fatalf("tenant %q got %d want 404", tenant, w.Code)
		}
	}
}

func TestFeishuMediaExpiryRefusedAndReclaimed(t *testing.T) {
	base := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	clock := base
	h := FeishuMediaHandler{Repo: newFeishuRepo(t), Token: "SYNTHETIC",
		Retention: time.Hour, Now: func() time.Time { return clock }}
	w := postMedia(h, "t1", feishuPNG(t, 20, 20), true)
	var res map[string]any
	json.Unmarshal(w.Body.Bytes(), &res)
	id := res["file_id"].(string)
	read := func() int {
		req := httptest.NewRequest("GET", "/internal/files/feishu-media?file_id="+id+"&tenant=t1", nil)
		req.Header.Set("Authorization", "Bearer "+h.Token)
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, req)
		return rw.Code
	}
	if read() != 200 {
		t.Fatal("fresh resource should be readable")
	}
	clock = base.Add(2 * time.Hour) // past 1h retention
	if read() != 404 {
		t.Fatal("FEISHU_MEDIA_EXPIRED_SERVED")
	}
	n, err := h.Repo.DeleteExpiredFeishuMedia(context.Background(), clock)
	if err != nil || n != 1 {
		t.Fatalf("reclaim n=%d err=%v", n, err)
	}
}

func TestFeishuMediaTenantQuota(t *testing.T) {
	h := FeishuMediaHandler{Repo: newFeishuRepo(t), Token: "SYNTHETIC", TenantQuota: 10}
	body := feishuPNG(t, 20, 20) // > 10 bytes
	if w := postMedia(h, "t1", body, true); w.Code != 507 {
		t.Fatalf("quota got %d want 507", w.Code)
	}
}

func TestFeishuMediaMountedOnInternalHandler(t *testing.T) {
	m, _, _ := testManager(t, 1<<20)
	s := &Service{Manager: m, IssuerToken: "SYNTHETIC", AuditToken: "SYNTHETIC_AUDIT"}
	mux := s.InternalHandler()
	body := feishuPNG(t, 20, 20)
	req := httptest.NewRequest("POST", "/internal/files/feishu-media?tenant=t1", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+s.IssuerToken)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("FEISHU_MEDIA_NOT_MOUNTED got %d body %s", w.Code, w.Body)
	}
	var res map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || res["file_id"] == "" {
		t.Fatalf("mount receipt err=%v body=%s", err, w.Body)
	}
	// unauthenticated access stays hidden through the mounted route
	req = httptest.NewRequest("POST", "/internal/files/feishu-media?tenant=t1", bytes.NewReader(body))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 404 {
		t.Fatalf("FEISHU_MEDIA_MOUNT_AUTH_BYPASS got %d", w.Code)
	}
}

func TestFeishuMediaSweeperReclaimsExpired(t *testing.T) {
	m, clock, _ := testManager(t, 1<<20)
	base := clock.Now()
	h := FeishuMediaHandler{Repo: m.Repo, Token: "SYNTHETIC", Retention: time.Hour, Now: func() time.Time { return clock.Now() }}
	w := postMedia(h, "t1", feishuPNG(t, 20, 20), true)
	if w.Code != 200 {
		t.Fatalf("store got %d", w.Code)
	}
	clock.Time = base.Add(2 * time.Hour)
	s := &Service{Manager: m, IssuerToken: "SYNTHETIC"}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	s.RunSweeper(ctx, 10*time.Millisecond, func(err error) { t.Errorf("sweeper: %v", err) })
	var n int64
	if err := m.Repo.db.QueryRow(`SELECT count(*) FROM feishu_private_media`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("FEISHU_MEDIA_EXPIRED_NOT_RECLAIMED n=%d err=%v", n, err)
	}
}
