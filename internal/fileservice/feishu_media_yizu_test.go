package fileservice

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"modernc.org/sqlite"
)

// yizuQuerySpy counts every resource query/exec reaching the SQLite driver so
// the credential PEP can assert zero resource queries before authentication.
type yizuQuerySpy struct {
	mu      sync.Mutex
	queries int
	execs   int
	log     []string
}

func (s *yizuQuerySpy) record(kind, query string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if kind == "query" {
		s.queries++
	} else {
		s.execs++
	}
	s.log = append(s.log, kind+": "+query)
}

func (s *yizuQuerySpy) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queries, s.execs, s.log = 0, 0, nil
}

func (s *yizuQuerySpy) snapshot() (int, int, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.queries, s.execs, append([]string(nil), s.log...)
}

type yizuConnector struct {
	dsn string
	spy *yizuQuerySpy
}

func (c yizuConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := (&sqlite.Driver{}).Open(c.dsn)
	if err != nil {
		return nil, err
	}
	return yizuConn{Conn: conn, spy: c.spy}, nil
}
func (c yizuConnector) Driver() driver.Driver { return &sqlite.Driver{} }

type yizuConn struct {
	driver.Conn
	spy *yizuQuerySpy
}

func (c yizuConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.spy.record("query", query)
	return c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
}
func (c yizuConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.spy.record("exec", query)
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}

func newYizuRepo(t *testing.T) (*Repository, *yizuQuerySpy) {
	t.Helper()
	spy := &yizuQuerySpy{}
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "yizu.db")) + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db := sql.OpenDB(yizuConnector{dsn: dsn, spy: spy})
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS feishu_private_media (
id TEXT PRIMARY KEY, tenant TEXT NOT NULL, media_type TEXT NOT NULL, sha256 TEXT NOT NULL,
body BLOB NOT NULL, size_bytes INTEGER NOT NULL, created_at TEXT NOT NULL, expires_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	spy.reset()
	return &Repository{db: db}, spy
}

func yizuSeed(t *testing.T, repo *Repository, id, tenant string, body []byte, expires int64) {
	t.Helper()
	if _, err := repo.db.Exec(`INSERT INTO feishu_private_media(id,tenant,media_type,sha256,body,size_bytes,created_at,expires_at) VALUES(?,?,?,?,?,?,?,?)`,
		id, tenant, "image/png", "synthetic-sha", body, int64(len(body)), "2026-12-03T12:00:00Z", expires); err != nil {
		t.Fatal(err)
	}
}

func yizuHandler(repo *Repository, now time.Time, deny *[]MediaDenyAudit) FeishuMediaHandler {
	h := FeishuMediaHandler{Repo: repo, Token: "SYNTHETIC", Now: func() time.Time { return now }}
	if deny != nil {
		h.OnDeny = func(rec MediaDenyAudit) { *deny = append(*deny, rec) }
	}
	return h
}

func yizuRead(h FeishuMediaHandler, fileID, tenant string, auth bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/internal/files/feishu-media?file_id="+fileID+"&tenant="+tenant, nil)
	if auth {
		req.Header.Set("Authorization", "Bearer SYNTHETIC")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

var yizuNow = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

// YIZU_PEP_BEFORE_RESOLVE(fileservice)
func TestYizuFeishuMediaPEPBeforeResolve(t *testing.T) {
	repo, spy := newYizuRepo(t)
	id := strings.Repeat("ab", 32)
	body := feishuPNG(t, 20, 20)
	yizuSeed(t, repo, id, "t1", body, yizuNow.Add(time.Hour).UnixNano())
	spy.reset()
	h := yizuHandler(repo, yizuNow, nil)

	// (a) missing or invalid service credential is refused before any resource query.
	w1 := yizuRead(h, id, "t1", false)
	req := httptest.NewRequest("GET", "/internal/files/feishu-media?file_id="+id+"&tenant=t1", nil)
	req.Header.Set("Authorization", "Bearer WRONG")
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, req)
	if q, e, _ := spy.snapshot(); q != 0 || e != 0 {
		t.Fatalf("PEP_RESOURCE_QUERY_BEFORE_AUTH queries=%d execs=%d want0", q, e)
	}
	if w1.Code != 404 || w2.Code != 404 {
		t.Fatalf("PEP_AUTH_DENY_CODE %d/%d", w1.Code, w2.Code)
	}

	// (b) tenant comes only from the Hub-derived query param; a foreign tenant
	// param yields the empty set via the tenant-filtered query, never a cross-tenant read.
	spy.reset()
	w := yizuRead(h, id, "foreign", true)
	if w.Code != 404 || bytes.Equal(w.Body.Bytes(), body) {
		t.Fatalf("PEP_FOREIGN_TENANT_LEAK code=%d equal=%v", w.Code, bytes.Equal(w.Body.Bytes(), body))
	}
	q, _, log := spy.snapshot()
	if q != 1 {
		t.Fatalf("PEP_TENANT_FILTER_QUERY_COUNT %d want1", q)
	}
	if !strings.Contains(log[0], "WHERE id=? AND tenant=?") {
		t.Fatalf("PEP_QUERY_NOT_TENANT_FILTERED %q", log[0])
	}
}

// YIZU_DENY_NOT_EMPTY_SET(fileservice)
func TestYizuFeishuMediaDenyNotEmptySet(t *testing.T) {
	repo, spy := newYizuRepo(t)
	id := strings.Repeat("ab", 32)
	yizuSeed(t, repo, id, "t1", feishuPNG(t, 20, 20), yizuNow.Add(time.Hour).UnixNano())
	spy.reset()
	h := yizuHandler(repo, yizuNow, nil)

	// Foreign tenant is a unified hide (deny), never success plus an empty set.
	w := yizuRead(h, id, "foreign", true)
	if w.Code != 404 || w.Body.String() != "not found\n" {
		t.Fatalf("DENY_NOT_HIDE code=%d body=%q", w.Code, w.Body.String())
	}
	if w.Code == 200 {
		t.Fatal("DENY_SUCCESS_EMPTY_SET")
	}

	// Expired resource is likewise refused, not served as an empty success.
	expired := strings.Repeat("ef", 32)
	yizuSeed(t, repo, expired, "t1", feishuPNG(t, 20, 20), yizuNow.Add(-time.Hour).UnixNano())
	if w := yizuRead(h, expired, "t1", true); w.Code != 404 || w.Body.String() != "not found\n" {
		t.Fatalf("DENY_EXPIRED_NOT_HIDE code=%d body=%q", w.Code, w.Body.String())
	}
}

// YIZU_EXISTENCE_INDISTINGUISHABLE(fileservice)
func TestYizuFeishuMediaExistenceIndistinguishable(t *testing.T) {
	repo, spy := newYizuRepo(t)
	existing := strings.Repeat("ab", 32)
	missing := strings.Repeat("cd", 32)
	yizuSeed(t, repo, existing, "t1", feishuPNG(t, 20, 20), yizuNow.Add(time.Hour).UnixNano())
	h := yizuHandler(repo, yizuNow, nil)

	// exists-but-other-tenant
	spy.reset()
	w1 := yizuRead(h, existing, "foreign", true)
	q1, e1, log1 := spy.snapshot()
	// not-exists
	spy.reset()
	w2 := yizuRead(h, missing, "t1", true)
	q2, e2, log2 := spy.snapshot()

	if w1.Code != w2.Code || !bytes.Equal(w1.Body.Bytes(), w2.Body.Bytes()) {
		t.Fatalf("EXISTENCE_DENY_SHAPE_DIFFERS code=%d/%d body=%q/%q", w1.Code, w2.Code, w1.Body.String(), w2.Body.String())
	}
	if !reflect.DeepEqual(w1.Header(), w2.Header()) {
		t.Fatalf("EXISTENCE_HEADERS_DIFFER %v %v", w1.Header(), w2.Header())
	}
	if q1 != q2 || e1 != e2 || !reflect.DeepEqual(log1, log2) {
		t.Fatalf("EXISTENCE_TIMING_PATH_DIFFERS q=%d/%d e=%d/%d log=%v/%v", q1, q2, e1, e2, log1, log2)
	}
}

// YIZU_MINIMAL_DENY_AUDIT(fileservice)
func TestYizuFeishuMediaMinimalDenyAudit(t *testing.T) {
	repo, _ := newYizuRepo(t)
	id := strings.Repeat("ab", 32)
	yizuSeed(t, repo, id, "t1", feishuPNG(t, 20, 20), yizuNow.Add(time.Hour).UnixNano())
	var deny []MediaDenyAudit
	h := yizuHandler(repo, yizuNow, &deny)

	if w := yizuRead(h, id, "foreign", true); w.Code != 404 {
		t.Fatalf("AUDIT_DENY_CODE %d", w.Code)
	}
	if len(deny) != 1 {
		t.Fatalf("MINIMAL_DENY_AUDIT_MISSING n=%d", len(deny))
	}
	rec := deny[0]
	if rec.Domain != "fileservice" || rec.Reason != "tenant_or_missing" || !rec.At.Equal(yizuNow) {
		t.Fatalf("MINIMAL_DENY_AUDIT_SHAPE %+v", rec)
	}
	b, _ := json.Marshal(rec)
	for _, secret := range []string{id, "foreign", "t1", "image_key", "file_id", "synthetic-sha"} {
		if strings.Contains(string(b), secret) {
			t.Fatalf("MINIMAL_DENY_AUDIT_LEAK %s in %s", secret, b)
		}
	}

	// Credential denial is audited too, with the same minimal shape.
	deny = nil
	if w := yizuRead(h, id, "t1", false); w.Code != 404 {
		t.Fatalf("AUDIT_AUTH_DENY_CODE %d", w.Code)
	}
	if len(deny) != 1 || deny[0].Reason != "service_auth" || deny[0].Domain != "fileservice" {
		t.Fatalf("AUTH_DENY_AUDIT_SHAPE %+v", deny)
	}
}
