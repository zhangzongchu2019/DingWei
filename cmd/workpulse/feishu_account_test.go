package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/feishuaccount"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFBStandardWebhookDoesNotSelfAttestAccount(t *testing.T) {
	raw := `{"schema":"2.0","header":{"token":"verification-canary","app_id":"app","tenant_key":"tenant","event_id":"event","event_type":"im.message.receive_v1"},"event":{"sender":{"sender_type":"user","tenant_key":"tenant","sender_id":{"open_id":"ou_account_123456789","union_id":"on_union_123456789"}},"message":{"message_id":"om_auth","chat_id":"oc_chat","chat_type":"p2p","message_type":"text","create_time":"1795478400000","content":"{\"text\":\"#login ABCDEFGH\"}"}}}`
	m, e := feishu.WebhookMessageFromPayload("bot", []byte(raw))
	if e != nil || m.FeishuAccount == nil || m.FeishuAccount.Verified {
		t.Fatal("FR1-009 parser self-attested account")
	}
	for _, tc := range []struct {
		name, token, app string
		want             bool
	}{{"verified", "verification-canary", "app", true}, {"unsigned", "", "app", false}, {"wrong-app", "verification-canary", "different", false}} {
		t.Run(tc.name, func(t *testing.T) {
			db, e := store.OpenSQLite(filepath.Join(t.TempDir(), "app.db"))
			if e != nil {
				t.Fatal(e)
			}
			defer db.Close()
			ctx := context.Background()
			if e = db.Migrate(ctx); e != nil {
				t.Fatal(e)
			}
			if e = db.UpsertBotChannel(ctx, model.BotChannel{ID: "bot", AppID: tc.app, VerificationToken: tc.token, Active: true, CanReceive: true}); e != nil {
				t.Fatal(e)
			}
			q := &fr1CaptureQueue{}
			req := httptest.NewRequest("POST", "/webhook/bot", strings.NewReader(raw))
			_, e = handleFeishuWebhook(ctx, nilLogger(), db, q, "bot", req, httptest.NewRecorder())
			if e != nil {
				t.Fatal(e)
			}
			if q.msg.FeishuAccount == nil || q.msg.FeishuAccount.Verified != tc.want {
				t.Fatal("FR1-009 webhook account trust not derived from verified app")
			}
		})
	}
}

type fbWiringStore struct {
	calls int
	last  feishuaccount.Proof
}

func (s *fbWiringStore) Observe(_ context.Context, p feishuaccount.Proof, _ time.Time) error {
	s.calls++
	s.last = p
	return errors.New("private_union_canary upstream_token_canary")
}
func (s *fbWiringStore) List(context.Context, string, time.Time) ([]feishuaccount.Record, error) {
	return nil, nil
}
func (s *fbWiringStore) Cleanup(context.Context, time.Time, int) error { return nil }
func TestFBProductionAuthenticationWiring(t *testing.T) {
	ctx := context.Background()
	h := newplatHub(t)
	st := identity.NewMemStore()
	if e := wireNewPlatform(ctx, http.NewServeMux(), h, newPlatformConfig{publicOrigin: "https://test.invalid"}, st, nil); e != nil {
		t.Fatal(e)
	}
	s := &fbWiringStore{}
	h.FeishuAccounts = &feishuaccount.Service{Store: s, LogResult: func(string) {}}
	h.FeishuReplies = &feishureply.Controller{Domains: map[string]feishureply.Domain{"bot": {AppID: "app", Tenant: "tenant", Epoch: "1"}}, CheckDomain: func(context.Context, feishureply.Scope) error { return nil }}
	t.Setenv("DW_FEISHU_ACCOUNT_OBSERVATION_ENABLED", "1")
	if e := configureFeishuAccounts(h, h.FeishuReplies); e != nil {
		t.Fatal(e)
	}
	if e := st.CreateUser(ctx, identity.User{UserID: "Alice", ShortName: "al", Type: identity.UserMember, State: identity.UserPendingBind}); e != nil {
		t.Fatal(e)
	}
	if e := st.CreateRegistrationCode(ctx, "alice", identity.HashSecret("ABCDEFGH"), h.Identity.Now().Add(time.Hour)); e != nil {
		t.Fatal(e)
	}
	run := func(text, id string) model.PrefixDispatchResult {
		content := `{"text":"` + text + `"}`
		hash := sha256.Sum256([]byte(content))
		m := model.Message{ID: id, BotChannelID: "bot", SenderOpenID: "ou_owner_123456789", Content: content, ChatType: model.ChatPersonal, IngressProvenance: model.IngressFeishuWSAuthenticated, FeishuAccount: &model.FeishuAccountProof{Verified: true, Bot: "bot", App: "app", Tenant: "tenant", SenderTenant: "tenant", Subject: "ou_owner_123456789", UnionID: "on_owner_123456789", MessageID: id, ContentSHA: hex.EncodeToString(hash[:]), SenderType: "user"}}
		r, e := h.Dispatch(ctx, m, text)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	r := run("#register ABCDEFGH", "register")
	if !strings.Contains(r.Reply, "绑定成功") || s.calls != 1 || s.last.Owner != "alice" || s.last.Issuer != "bot" {
		t.Fatal("FR1-009 production register observer missing or auth changed")
	}
	code, e := h.Onboarding.IssueLoginCode("Alice")
	if e != nil {
		t.Fatal(e)
	}
	r = run("#console "+code, "login")
	if !strings.Contains(r.Reply, "已确认以") || s.calls != 2 {
		t.Fatal("FR1-009 production login observer missing or failure affected login")
	}
	if token, ok := h.Onboarding.ClaimLogin(code); !ok || token == "" {
		t.Fatal("FR1-009 observation failure lost N3 session")
	}
}

func TestFBConfigurationDomainProof(t *testing.T) {
	h := newplatHub(t)
	st := &fbWiringStore{}
	h.FeishuAccounts = &feishuaccount.Service{Store: st, LogResult: func(string) {}}
	c := &feishureply.Controller{Domains: map[string]feishureply.Domain{"bot": {AppID: "app", Tenant: "tenant", Epoch: "1"}}, CheckDomain: func(context.Context, feishureply.Scope) error { return nil }}
	t.Setenv("DW_FEISHU_ACCOUNT_OBSERVATION_ENABLED", "1")
	if e := configureFeishuAccounts(h, c); e != nil {
		t.Fatal(e)
	}
	valid := feishuaccount.Proof{Kind: "bot", Issuer: "bot", AuthorityRef: "bot", Owner: "owner", App: "app", Tenant: "tenant", Subject: "ou_account_123456789", Epoch: "1"}
	for _, mut := range []func(*feishuaccount.Proof){func(p *feishuaccount.Proof) { p.Issuer = "another" }, func(p *feishuaccount.Proof) { p.App = "another" }, func(p *feishuaccount.Proof) { p.Tenant = "another" }, func(p *feishuaccount.Proof) { p.Epoch = "another" }} {
		p := valid
		mut(&p)
		h.FeishuAccounts.ObserveVerifiedAccount(context.Background(), p)
	}
	if st.calls != 0 {
		t.Fatal("FR1-009 live bot domain mismatch reached observer")
	}
	h.FeishuAccounts.ObserveVerifiedAccount(context.Background(), valid)
	if st.calls != 1 {
		t.Fatal("FR1-009 independent account observer depends on reply capture flag")
	}
	t.Setenv("DW_FEISHU_ACCOUNT_OBSERVATION_ENABLED", "invalid")
	if e := configureFeishuAccounts(h, c); e == nil {
		t.Fatal("FR1-009 invalid enabled flag accepted")
	}
}
