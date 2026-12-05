package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
)

// Temporary r72 integration probe (not part of the candidate): records the real
// route registry under default-off environment and the responses of new entry
// paths without credentials. Run on main and candidate; compare outputs.
func TestR72ZeroExposureProbe(t *testing.T) {
	out := os.Getenv("R72_PROBE_OUT")
	if out == "" {
		t.Skip("R72_PROBE_OUT not set")
	}
	hub := newplatHub(t)
	rec := &routeRecorder{mux: http.NewServeMux()}
	const origin = "https://dw.szuma.net:55055"
	if err := wireNewPlatform(context.Background(), rec, hub, newPlatformConfig{publicOrigin: origin}, identity.NewMemStore(), nil); err != nil {
		t.Fatal(err)
	}
	registerConsoleRoutes(rec, hub, true)
	patterns := append([]string{}, rec.patterns...)
	sort.Strings(patterns)
	srv := httptest.NewServer(rec.mux)
	defer srv.Close()
	type reqRec struct {
		Method  string            `json:"method"`
		Path    string            `json:"path"`
		Status  int               `json:"status"`
		Body    string            `json:"body"`
		Headers map[string]string `json:"headers"`
	}
	var reqs []reqRec
	for _, c := range []struct{ method, path string }{
		{"GET", "/console/ext/x"},
		{"GET", "/api/console/ext/x/session"},
		{"POST", "/api/console/ext/x/logout"},
		{"GET", "/console/kb"},
		{"GET", "/api/console/kb-read"},
		{"GET", "/api/console/kb-fetch"},
		{"GET", "/console/feishu-image"},
		{"GET", "/api/console/feishu-image"},
	} {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, strings.NewReader("{}"))
		req.Header.Set("Accept", "application/json")
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		res.Body.Close()
		hdrs := map[string]string{}
		for _, k := range []string{"Content-Type", "Cache-Control", "Referrer-Policy", "X-Frame-Options", "Content-Security-Policy", "X-Content-Type-Options"} {
			if v := res.Header.Get(k); v != "" {
				hdrs[k] = v
			}
		}
		reqs = append(reqs, reqRec{c.method, c.path, res.StatusCode, string(body), hdrs})
	}
	payload := struct {
		Patterns []string `json:"patterns"`
		Requests []reqRec `json:"requests"`
	}{patterns, reqs}
	buf, err := json.MarshalIndent(payload, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, buf, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("patterns=%d written to %s", len(patterns), out)
}
