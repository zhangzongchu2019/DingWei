package m8

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/feishuaccount"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fbStore struct {
	calls  int
	owners []string
	rows   []feishuaccount.Record
	err    error
}

func (s *fbStore) Observe(_ context.Context, p feishuaccount.Proof, _ time.Time) error {
	s.calls++
	s.owners = append(s.owners, p.Owner)
	return s.err
}
func (s *fbStore) List(_ context.Context, owner string, _ time.Time) ([]feishuaccount.Record, error) {
	s.owners = append(s.owners, owner)
	return s.rows, s.err
}
func (s *fbStore) Cleanup(context.Context, time.Time, int) error { return nil }
func TestFBTrustedAuthenticationProof(t *testing.T) {
	for _, name := range []string{"valid", "unverified", "untrusted", "wrong-app", "wrong-tenant", "wrong-subject", "wrong-body", "wrong-event", "wrong-identity", "missing-proof"} {
		t.Run(name, func(t *testing.T) {
			r, _ := fr1HubFixture(t)
			s := &fbStore{err: errors.New("private_union_canary token_canary")}
			r.hub.FeishuAccounts = &feishuaccount.Service{Store: s, Enabled: true, CheckBot: func(context.Context, feishuaccount.Proof) error { return nil }, LogResult: func(string) {}}
			msg := model.Message{ID: "auth", BotChannelID: "devplatform", SenderOpenID: "ou_alice", Content: "#login CODE", IngressProvenance: model.IngressFeishuWSAuthenticated}
			hash := sha256.Sum256([]byte(msg.Content))
			msg.FeishuAccount = &model.FeishuAccountProof{Verified: true, Bot: "devplatform", App: "app", Tenant: "tenant", SenderTenant: "tenant", Subject: "ou_alice", UnionID: "on_union_canary_123456789", MessageID: msg.ID, ContentSHA: hex.EncodeToString(hash[:]), SenderType: "user"}
			ident := identity.Identity{Provider: "feishu", Issuer: "devplatform", Subject: "ou_alice"}
			switch name {
			case "unverified":
				msg.FeishuAccount.Verified = false
			case "untrusted":
				msg.IngressProvenance = model.IngressUntrusted
			case "wrong-app":
				msg.FeishuAccount.App = "another"
			case "wrong-tenant":
				msg.FeishuAccount.Tenant = "another"
			case "wrong-subject":
				msg.FeishuAccount.Subject = "other"
			case "wrong-body":
				msg.Content += " altered"
			case "wrong-event":
				msg.FeishuAccount.MessageID = "other"
			case "wrong-identity":
				ident.Subject = "other"
			case "missing-proof":
				msg.FeishuAccount = nil
			}
			r.hub.ObserveFeishuAuthentication(r.hub.accountProofContext(r.ctx, msg), "zzc", ident)
			want := 0
			if name == "valid" {
				want = 1
			}
			if s.calls != want {
				t.Fatalf("FR1-009 untrusted proof accepted or valid hook absent: calls=%d want%d", s.calls, want)
			}
		})
	}
}
func TestFBAccountN3OnlyMaskedRead(t *testing.T) {
	v := newViewEnv(t)
	s := &fbStore{rows: []feishuaccount.Record{{Proof: feishuaccount.Proof{Kind: "oauth", Owner: "zzc", Issuer: "app", Subject: "ou_owner_canary_123456789", UnionID: "on_owner_canary_123456789"}}, {Proof: feishuaccount.Proof{Kind: "oauth", Owner: "lbl", Issuer: "otherApp", Subject: "ou_other_canary_987654321"}}}}
	v.hub.FeishuAccounts = &feishuaccount.Service{Store: s}
	for _, tc := range []struct {
		name, method, token string
		want                int
	}{{"no-session", "GET", "", 401}, {"agent-bearer", "GET", "", 401}, {"current-owner", "GET", v.tokZZC, 200}, {"other-current-owner", "GET", v.tokLBL, 200}, {"post", "POST", v.tokZZC, 405}, {"delete", "DELETE", v.tokZZC, 405}} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/console/me/feishu-accounts?owner_lc=lbl&user_id=lbl", nil)
			req.Header.Set("Authorization", "Bearer agent-capability-canary")
			req.Header.Set("Accept", "text/html")
			if tc.token != "" {
				req.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: tc.token})
			}
			w := httptest.NewRecorder()
			v.hub.HandleFeishuAccounts(w, req)
			if w.Code != tc.want {
				t.Fatalf("FR1-010 N3 status=%d want%d", w.Code, tc.want)
			}
			if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") || w.Header().Get("Access-Control-Allow-Origin") != "" || w.Header().Get("Location") != "" {
				t.Fatal("FR1-010 cache/CORS/redirect leak")
			}
			for _, canary := range []string{"ou_owner_canary_123456789", "on_owner_canary_123456789", "ou_other_canary_987654321", "agent-capability-canary"} {
				if strings.Contains(w.Body.String(), canary) {
					t.Fatal("FR1-010 response leaked raw canary")
				}
			}
			if tc.name == "current-owner" && (s.owners[len(s.owners)-1] != "zzc" || strings.Contains(w.Body.String(), "otherApp")) {
				t.Fatal("FR1-010 owner override escaped current session")
			}
		})
	}
	if s.calls != 0 {
		t.Fatal("FR1-010 GET caused observation write")
	}
	pageReq := httptest.NewRequest("GET", "/console/account/feishu", nil)
	pageReq.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: v.tokZZC})
	page := httptest.NewRecorder()
	v.hub.HandleFeishuAccountPage(page, pageReq)
	digest := sha256.Sum256([]byte(feishuAccountJS))
	if page.Code != 200 || !strings.Contains(page.Header().Get("Content-Security-Policy"), base64.StdEncoding.EncodeToString(digest[:])) || strings.Contains(page.Body.String(), "ou_owner_canary_123456789") {
		t.Fatal("FR1-010 page CSP or server-side privacy invalid")
	}

	req := httptest.NewRequest("GET", "/api/console/me/feishu-accounts", nil)
	req.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: v.tokZZC})
	old := v.hub.Identity
	v.hub.Identity = nil
	v.hub.consoleAuthEnabled = false
	w := httptest.NewRecorder()
	v.hub.HandleFeishuAccounts(w, req)
	v.hub.Identity = old
	if w.Code != 403 {
		t.Fatal("FR1-010 legacy-off bypass")
	}
	// Existing N3 semantics hide revoked/disabled sessions as unauthenticated.
	if err := v.svc.Store.SetUserState(v.ctx, "zzc", identity.UserDisabled, v.svc.Now()); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	v.hub.HandleFeishuAccounts(w, req)
	if w.Code != 401 && w.Code != 403 {
		t.Fatal("FR1-010 disabled N3 session accepted")
	}
}

func TestFBMaintenanceOwnedLifecycle(t *testing.T) {
	h, _, _ := newTestHub(t)
	h.FeishuAccounts = &feishuaccount.Service{Store: &fbStore{}, Enabled: false}
	before := h.lifetime().background.Snapshot()["owned"]
	h.StartFeishuAccountMaintenance()
	h.StartFeishuAccountMaintenance()
	if h.lifetime().background.Snapshot()["owned"] != before+1 {
		t.Fatal("FR1-009 cleanup not registered once as owned")
	}
	h.Close()
	if h.lifetime().background.Snapshot()["owned"] != 0 {
		t.Fatal("FR1-009 account cleanup outlived Hub")
	}
}
