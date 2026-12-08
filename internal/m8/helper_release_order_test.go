package m8

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestHelperReleaseOrderDecimalComparison(t *testing.T) {
	for _, tc := range []struct {
		left, right string
		want        int
		known       bool
	}{
		{"0.2.3.9", "0.2.3.41", -1, true}, {"0.2.3.041", "0.2.3.41", 0, true},
		{"0.2.4.0", "0.2.3.999", 1, true}, {"0.3.0.0", "0.2.3.57", 1, true},
		{"0.2.3.57", "0.3.0.0", -1, true}, {"0.2.3.999999999999999999999999999999", "0.2.3.41", 1, true},
		{"0.2.3", "0.2.3.41", 0, false}, {"0.2.3.-1", "0.2.3.41", 0, false}, {"", "0.2.3.41", 0, false},
	} {
		got, known := compareHelperUpdateVersions(tc.left, tc.right)
		if got != tc.want || known != tc.known {
			t.Fatalf("compare %q/%q=%d,%v want%d,%v", tc.left, tc.right, got, known, tc.want, tc.known)
		}
	}
}

func TestHelperReleaseOrderCatalogNewestAndDuplicatePackages(t *testing.T) {
	v := newViewEnv(t)
	for _, c := range []struct{ sha, version string }{{"a", "0.2.3.9"}, {"b", "0.2.3.3"}, {"c", "0.2.3.57"}, {"d", "0.2.3.3"}, {"f", "0.3.0.0"}} {
		if err := v.hub.RegisterHelperUpdateCatalog(v.ctx, "ops", HelperUpdateCatalog{SHA256: strings.Repeat(c.sha, 64), LockSHA256: strings.Repeat("e", 64), Version: c.version, URL: "https://files.example/helper.tgz", FileServiceOrigin: "https://files.example", Platform: "linux"}); err != nil {
			t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	v.hub.listConsoleHelperUpdates(w, httptest.NewRequest("GET", "/", nil), "zzc")
	var out struct {
		Releases []struct {
			SHA     string `json:"sha256"`
			Version string `json:"version"`
		} `json:"releases"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &out) != nil {
		t.Fatalf("list=%d %s", w.Code, w.Body.String())
	}
	want := []string{"f", "c", "a", "b", "d"}
	if len(out.Releases) != len(want) {
		t.Fatal(out.Releases)
	}
	for i, r := range out.Releases {
		if r.SHA != strings.Repeat(want[i], 64) {
			t.Fatalf("VERSION030_RELEASE_ORDER index%d=%s want%s", i, r.SHA, want[i])
		}
	}
}

func TestHelperReleaseOrderRejectsWithoutJobOrOffer(t *testing.T) {
	for _, online := range []bool{false, true} {
		for _, target := range []string{"0.2.3.9", "0.2.3.41", "0.2.3.42"} {
			t.Run(target+map[bool]string{false: "/offline", true: "/online"}[online], func(t *testing.T) {
				e := newAgentEnv(t)
				digest := strings.Repeat("a", 64)
				if err := e.hub.RegisterHelperUpdateCatalog(e.ctx, "ops", HelperUpdateCatalog{SHA256: digest, LockSHA256: digest, Version: target, URL: "https://files.example/helper.tgz", FileServiceOrigin: "https://files.example", Platform: "linux"}); err != nil {
					t.Fatal(err)
				}
				if online {
					conn, _, raw := e.dial(e.cred, "version=0.2.3.41&os=linux")
					if conn == nil {
						t.Fatal(raw)
					}
					defer conn.CloseNow()
					waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "opus50ts")
					e.sendEnv(conn, model.Envelope{ID: "release-caps", From: "opus50ts#enrolled", To: "workpulse#enrolled", Meta: map[string]any{"type": "session_capabilities", "helper_update_v1": true}})
					waitFor(t, time.Second, "capability", func() bool { return testSessionSupportsHelperUpdate(e.hub, AgentKeyID("zzc"), "opus50ts") })
				} else if err := e.hub.Repo.UpsertSessionEndpoint(e.ctx, model.SessionEndpoint{KeyID: AgentKeyID("zzc"), SessionName: "opus50ts", Version: "0.2.3.41"}); err != nil {
					t.Fatal(err)
				}
				before, err := e.hub.Repo.ListRecentAudit(e.ctx, "helper_update_offered", 100)
				if err != nil {
					t.Fatal(err)
				}
				job, err := e.hub.IssueHelperUpdate(e.ctx, "zzc", e.agID, digest)
				if target == "0.2.3.42" {
					if err != nil || job == nil {
						t.Fatalf("new version rejected: %v", err)
					}
					return
				}
				if err == nil || err.Error() != "version_not_new" || job != nil {
					t.Fatalf("non-new version created offer: job=%+v err=%v", job, err)
				}
				if online {
					w := httptest.NewRecorder()
					req := httptest.NewRequest("POST", "/api/console/helper-updates", strings.NewReader(`{"release_sha256":"`+digest+`","agent_ids":["`+e.agID+`"]}`))
					req.Header.Set("Content-Type", "application/json")
					e.hub.issueConsoleHelperUpdates(w, req, "zzc")
					if w.Code != 200 || !strings.Contains(w.Body.String(), `"error":"version_not_new"`) {
						t.Fatalf("Console lost fixed rejection: %d %s", w.Code, w.Body.String())
					}
				}
				if stored, _, err := e.hub.helperUpdateJob(e.ctx, e.agID); err != nil || stored != nil {
					t.Fatalf("non-new version persisted job=%+v err=%v", stored, err)
				}
				after, err := e.hub.Repo.ListRecentAudit(e.ctx, "helper_update_offered", 100)
				if err != nil || len(before) != len(after) {
					t.Fatalf("offered audit changed: %v", err)
				}
			})
		}
	}
}

func TestHelperReleaseOrderCrossMinorOffer(t *testing.T) {
	e := newAgentEnv(t)
	digest := strings.Repeat("f", 64)
	if err := e.hub.RegisterHelperUpdateCatalog(e.ctx, "ops", HelperUpdateCatalog{SHA256: digest, LockSHA256: digest, Version: "0.3.0.0", URL: "https://files.example/helper.tgz", FileServiceOrigin: "https://files.example", Platform: "linux"}); err != nil {
		t.Fatal(err)
	}
	if err := e.hub.Repo.UpsertSessionEndpoint(e.ctx, model.SessionEndpoint{KeyID: AgentKeyID("zzc"), SessionName: "opus50ts", Version: "0.2.3.57"}); err != nil {
		t.Fatal(err)
	}
	job, err := e.hub.IssueHelperUpdate(e.ctx, "zzc", e.agID, digest)
	if err != nil || job == nil || job.Version != "0.3.0.0" || job.Stage != "offered" {
		t.Fatalf("VERSION030_CROSS_MINOR_OFFER job=%+v err=%v", job, err)
	}
}

func TestHelperReleaseOrderUnknownKeepsOfflineBehavior(t *testing.T) {
	for _, version := range []string{"", "unknown"} {
		name := "invalid"
		if version == "" {
			name = "empty"
		}
		// Avoid testing's generated #00 name: writable SQLite paths currently
		// interpret a literal # as a URI fragment rather than a filename.
		t.Run(name, func(t *testing.T) {
			e := newAgentEnv(t)
			digest := strings.Repeat("1234", 16)
			if err := e.hub.RegisterHelperUpdateCatalog(e.ctx, "ops", HelperUpdateCatalog{SHA256: digest, LockSHA256: digest, Version: "0.2.3.41", URL: "https://files.example/helper.tgz", FileServiceOrigin: "https://files.example", Platform: "linux"}); err != nil {
				t.Fatal(err)
			}
			if err := e.hub.Repo.UpsertSessionEndpoint(e.ctx, model.SessionEndpoint{KeyID: AgentKeyID("zzc"), SessionName: "opus50ts", Version: version}); err != nil {
				t.Fatal(err)
			}
			if job, err := e.hub.IssueHelperUpdate(e.ctx, "zzc", e.agID, digest); err != nil || job == nil {
				t.Fatalf("unknown changed behavior: %v", err)
			}
		})
	}
}
