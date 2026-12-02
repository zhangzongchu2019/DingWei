package kbpocdemo

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/kbpoc"
)

func setup(t *testing.T) *Demo {
	t.Helper()
	root, err := os.MkdirTemp("/tmp", "kb3-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	d, e := Build(root)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close() })
	return d
}
func actor(d *Demo, name string) context.Context {
	for _, s := range d.sessions {
		if s.name == name {
			return s.ctx
		}
	}
	panic("unknown fixture")
}
func request(d *Demo, method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	d.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}
func TestK3FrozenTwenty(t *testing.T) {
	d := setup(t)
	var set struct {
		Questions []struct {
			ID, Identity, Query, Kind string
			Expected                  []struct{ Ref, Commit, Path, Chunk string }
		}
	}
	if json.Unmarshal(FrozenAnswers(), &set) != nil || len(set.Questions) != 20 {
		t.Fatal("frozen twenty input missing")
	}
	for _, q := range set.Questions {
		t.Run(q.ID, func(t *testing.T) {
			hits, e := d.Search(actor(d, q.Identity), q.Query)
			if e != nil {
				t.Fatal(e)
			}
			expected := map[string]bool{}
			for _, a := range q.Expected {
				expected[a.Ref+"@"+a.Commit+":"+a.Path+"#"+a.Chunk] = true
			}
			matched := 0
			unexpected := 0
			for _, h := range hits {
				if expected[coordinate(h)] {
					matched++
				} else {
					unexpected++
				}
				if h.Anchor.Commit == "" || h.Anchor.Chunk == "" {
					t.Fatal("immutable coordinate missing")
				}
			}
			// The four frozen natural-language paraphrases are known retrieval limits,
			// not a semantic test to force green by changing answers or engine.
			t.Logf("K3_MEASURE %s identity=%s expected=%d returned=%d hit=%d miss=%d false_positive=%d", q.ID, q.Identity, len(expected), len(hits), matched, len(expected)-matched, unexpected)
			if unexpected != 0 {
				t.Fatal("K3_UNEXPECTED_HIT")
			}
			if q.Kind == "must_not_hit" && len(hits) != 0 {
				t.Fatal("K3_RAW_OR_PRIVATE_LEAK")
			}
		})
	}
}
func TestK3IdentitySwitchAndReference(t *testing.T) {
	d := setup(t)
	paths := d.SessionPaths()
	hits, e := d.Search(actor(d, "beta"), "私有金丝雀")
	if e != nil || len(hits) != 1 {
		t.Fatal("private positive control")
	}
	if w := request(d, "GET", paths["alpha"]+"?identity=beta&q=私有金丝雀"); strings.Contains(w.Body.String(), "<pre class=\"snippet\"># 私有") {
		t.Fatal("request principal must not bind identity")
	}
	importPath := paths["alpha"] + "fetch?ref=main&source=" + hits[0].Reference
	if w := request(d, "GET", importPath); w.Code != 404 || strings.Contains(w.Body.String(), "私有金丝雀") {
		t.Fatal("K3_STALE_IDENTITY_REFERENCE")
	}
	if w := request(d, "GET", paths["alpha"]+"?q=私有金丝雀"); strings.Contains(w.Body.String(), "<pre class=\"snippet\"># 私有") {
		t.Fatal("K3_IDENTITY_CANARY")
	}
}
func TestK3NoStoreAndReadonly(t *testing.T) {
	d := setup(t)
	p := d.SessionPaths()["alpha"]
	for _, route := range []string{"/", p, p + "?q=蓝鲸发布", p + "fetch?ref=bad", "/not-found"} {
		w := request(d, "GET", route)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("K3_NO_STORE", route)
		}
	}
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE", "OPTIONS", "TRACE"} {
		w := request(d, method, p+"?q=蓝鲸发布")
		if w.Code != 405 || strings.Contains(w.Body.String(), "回退只切") {
			t.Fatal("K3_READONLY", method, w.Code)
		}
	}
	w := request(d, "HEAD", p+"?q=蓝鲸发布")
	if w.Code != 200 || w.Body.Len() != 0 {
		t.Fatal("HEAD must not return body")
	}
}
func TestK3EscapeAndAuditFailure(t *testing.T) {
	d := setup(t)
	p := d.SessionPaths()["alpha"]
	w := request(d, "GET", p+"?q=转义探针")
	if strings.Contains(w.Body.String(), "<img src=x") || !strings.Contains(w.Body.String(), "&lt;img") {
		t.Fatal("K3_XSS_ESCAPE")
	}
	// Close the durable writer: even if another ref had a hit, no partial body.
	d.audit.file.Close()
	w = request(d, "GET", p+"?q=蓝鲸发布")
	if w.Code != 404 || strings.Contains(w.Body.String(), "回退只切") {
		t.Fatal("K3_AUDIT_FAIL_CLOSED")
	}
}
func TestK3FreshSandboxOnly(t *testing.T) {
	p := t.TempDir()
	os.WriteFile(p+"/sentinel", []byte("untouched"), 0600)
	if d, e := Build(p); e == nil {
		d.Close()
		t.Fatal("nonempty root accepted")
	}
	b, _ := os.ReadFile(p + "/sentinel")
	if string(b) != "untouched" {
		t.Fatal("existing root modified")
	}
}

var _ kbpoc.AuditSink = (*durableAudit)(nil)
