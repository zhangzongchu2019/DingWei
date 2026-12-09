package m8

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/fileservice"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

type imgTokenSource struct {
	mu   sync.Mutex
	bots []string
}

func (s *imgTokenSource) ResourceToken(_ context.Context, bot string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bots = append(s.bots, bot)
	return "SYNTHETIC_TEST_TOKEN", nil
}

type imgNotice struct{ issuer, subject, id, text string }

// imgRepo records every durable delivery enqueue (the established stickyFaultRepo
// pattern) so tests can assert exactly-once dispatch without a product test hook.
type imgRepo struct {
	*store.SQLite
	mu   sync.Mutex
	sent []model.SessionDelivery
}

func (r *imgRepo) EnqueueSessionDelivery(ctx context.Context, d model.SessionDelivery) error {
	if err := r.SQLite.EnqueueSessionDelivery(ctx, d); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sent = append(r.sent, d)
	return nil
}

func (r *imgRepo) forSource(sourceID string) []model.SessionDelivery {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []model.SessionDelivery
	for _, d := range r.sent {
		if d.SourceMessageID == sourceID {
			out = append(out, d)
		}
	}
	return out
}

type imgRig struct {
	e         *agentEnv
	s         *identity.PGStore
	pool      *repo.Pool
	access    repo.AccessCtx
	now       time.Time
	fs        *fileservice.Repository
	api       *httptest.Server
	repo      *imgRepo
	mu        sync.Mutex
	paths     []string
	notices   []imgNotice
	tokens    *imgTokenSource
	serveBody []byte
	serveCode int
	keyCodes  map[string]int
}

func imgPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func imgFixture(t *testing.T) *imgRig {
	t.Helper()
	t.Setenv("FCS_RPC_URL", "")
	t.Setenv("DW_FEISHU_STICKY_ENABLED", "1")
	e := newAgentEnv(t)
	pool := pgtest.Pool(t)
	a, x := repo.NewAccessCtx("imgslice1", "synthetic first-slice real Hub PG fixture")
	if x != nil {
		t.Fatal(x)
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	ag, x := e.svc.Store.GetAgent(e.ctx, e.agID)
	if x != nil {
		t.Fatal(x)
	}
	ddl := `CREATE TABLE audit_log(id bigserial PRIMARY KEY,actor text,action text,target text,after_json text,ts timestamptz);` + identity.PGSchemaSQL
	if _, x = pool.Exec(e.ctx, a, ddl); x != nil {
		t.Fatal(x)
	}
	if _, x = pool.Exec(e.ctx, a, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES('zzc','zzc','zzc','zzc','member','active',$1)`, now); x != nil {
		t.Fatal(x)
	}
	if _, x = pool.Exec(e.ctx, a, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at) VALUES($1,'zzc',$2,$3,'selfhost','active',$4,$5)`, ag.ID, ag.Name, strings.ToLower(ag.Name), ag.CredentialHash, now); x != nil {
		t.Fatal(x)
	}
	s := identity.NewPGStore(pool)
	digest := "img-registration-digest"
	if x = s.CreateRegistrationCode(e.ctx, "zzc", digest, now.Add(time.Hour)); x != nil {
		t.Fatal(x)
	}
	if _, x = s.RedeemRegistrationCode(e.ctx, digest, identity.Identity{Provider: "feishu", Issuer: "devplatform", Subject: "ou_alice"}, now); x != nil {
		t.Fatal(x)
	}
	svc := identity.NewService(s, func() time.Time { return now }, nil)
	svc.OnRevoked = e.hub.DisconnectAgent
	svc.OnSuspended = e.hub.DisconnectAgent
	svc.OnCredentialIssued = e.hub.DisconnectAgentRotated
	e.svc = svc
	e.hub.Identity = svc
	e.hub.NowFunc = func() time.Time { return now }
	e.hub.RegisterBot("devplatform", "UnifiedRobot")

	r := &imgRig{e: e, s: s, pool: pool, access: a, now: now, tokens: &imgTokenSource{}, serveBody: imgPNG(t, 64, 48), serveCode: http.StatusOK}
	r.repo = &imgRepo{SQLite: e.hub.Repo.(*store.SQLite)}
	e.hub.Repo = r.repo
	fs, x := fileservice.OpenRepository(filepath.Join(t.TempDir(), "files.db"))
	if x != nil {
		t.Fatal(x)
	}
	t.Cleanup(func() { fs.Close() })
	r.fs = fs
	fileSrv := httptest.NewServer(fileservice.FeishuMediaHandler{Repo: fs, Token: "SYNTHETIC"})
	t.Cleanup(fileSrv.Close)
	issuer, x := NewHTTPFileTicketIssuer(fileSrv.URL, fileSrv.URL, "SYNTHETIC")
	if x != nil {
		t.Fatal(x)
	}
	e.hub.SetFileTicketIssuer(issuer)
	r.api = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		r.paths = append(r.paths, req.URL.Path)
		body, code := r.serveBody, r.serveCode
		for key, keyCode := range r.keyCodes {
			if strings.Contains(req.URL.Path, key) {
				code = keyCode
				break
			}
		}
		r.mu.Unlock()
		if code != http.StatusOK {
			http.Error(w, "synthetic refusal", code)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(body)
	}))
	t.Cleanup(r.api.Close)
	e.hub.FeishuImageDownloader = &feishu.ResourceDownloader{BaseURL: r.api.URL}
	e.hub.FeishuImageTokens = r.tokens
	e.hub.FeishuImageNoticeSender = func(_ context.Context, issuer, subject, id, text string) (string, error) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.notices = append(r.notices, imgNotice{issuer, subject, id, text})
		return "om_notice", nil
	}
	e.hub.FeishuInboundImageEnabled = true

	conn, status, body := e.dial(e.cred, "")
	if conn == nil {
		t.Fatalf("img fixture dial %d %s", status, body)
	}
	t.Cleanup(func() { conn.CloseNow() })
	waitSessionOnline(t, e.hub, AgentKeyID("zzc"), "opus50ts")
	waitFor(t, time.Second, "stable image connection ID", func() bool {
		e.hub.mu.Lock()
		defer e.hub.mu.Unlock()
		c := e.hub.sessionClients[AgentKeyID("zzc")]["opus50ts"]
		return c != nil && c.metricsAgentID == e.agID
	})
	e.hub.mu.Lock()
	client := e.hub.sessionClients[AgentKeyID("zzc")]["opus50ts"]
	e.hub.mu.Unlock()
	client.stateMu.Lock()
	client.deliveryACKV1 = true
	client.helperReady = true
	client.feishuImageInputV1 = true
	client.stateMu.Unlock()
	return r
}

func (r *imgRig) imageMsg(id, key string) model.Message {
	content := `{"image_key":"` + key + `"}`
	digest := sha256.Sum256([]byte(content))
	return model.Message{
		ID: id, FeishuMsgID: id, BotChannelID: "devplatform",
		ChatEntityID: "devplatform:personal:ou_alice", ChatType: model.ChatPersonal,
		SenderOpenID: "ou_alice", Direction: model.DirectionIn,
		IngressProvenance: model.IngressFeishuWSAuthenticated, Content: content,
		FeishuAccount: &model.FeishuAccountProof{Verified: true, Bot: "devplatform", App: "app", Tenant: "tenant", SenderTenant: "tenant", Subject: "ou_alice", SenderType: "user", MessageID: id, ContentSHA: hex.EncodeToString(digest[:])},
	}
}

func (r *imgRig) dispatch(msg model.Message) model.PrefixDispatchResult {
	r.t().Helper()
	res, err := r.e.hub.Dispatch(r.e.ctx, msg, msg.Content)
	if err != nil {
		r.t().Fatal(err)
	}
	return res
}

func (r *imgRig) t() *testing.T { return r.e.t }

func (r *imgRig) binding(id, key string) *identity.MediaBinding {
	b, err := r.s.MediaBindingByMessage(r.e.ctx, "devplatform", id, key)
	if err != nil {
		r.t().Fatal(err)
	}
	return b
}

func (r *imgRig) waitState(id, key, state string) *identity.MediaBinding {
	var got *identity.MediaBinding
	waitFor(r.t(), 10*time.Second, "binding state "+state, func() bool {
		got = r.binding(id, key)
		return got != nil && got.State == state
	})
	return got
}

func (r *imgRig) downloadPaths() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.paths...)
}

func (r *imgRig) noticeTexts() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, n := range r.notices {
		out = append(out, n.text)
	}
	return out
}

func (r *imgRig) deliveriesFor(sourceID string) []model.SessionDelivery {
	return r.repo.forSource(sourceID)
}

func (r *imgRig) deliveryCount() int {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	return len(r.repo.sent)
}

func TestFeishuImageSlice1HappyPathOnceAndReplaySilent(t *testing.T) {
	r := imgFixture(t)
	msg := r.imageMsg("om_img1", "img_v2_x")
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("IMAGE_ACCEPT_ACK_LOST %+v", res)
	}
	b := r.waitState("om_img1", "img_v2_x", "dispatched")
	if b.DeliveryID == "" || b.ManifestSHA == "" || b.ManifestJSON == "" || b.AppID != "app" || b.ContentSHA == "" {
		t.Fatalf("IMAGE_BINDING_INCOMPLETE %+v", b)
	}
	paths := r.downloadPaths()
	if len(paths) != 1 || paths[0] != "/open-apis/im/v1/messages/om_img1/resources/img_v2_x" {
		t.Fatalf("IMAGE_DOWNLOAD_NOT_MESSAGE_KEY_BOUND %v", paths)
	}
	dlvs := r.deliveriesFor("om_img1")
	if len(dlvs) != 1 || dlvs[0].ID != b.DeliveryID {
		t.Fatalf("IMAGE_NOT_EXACTLY_ONE_DELIVERY n=%d binding=%s", len(dlvs), b.DeliveryID)
	}
	var env model.Envelope
	if err := json.Unmarshal([]byte(dlvs[0].Envelope), &env); err != nil {
		t.Fatal(err)
	}
	placeholder := "[飞书图片1，PNG，64×48，随本条输入提供]"
	if !strings.Contains(env.Body, placeholder) {
		t.Fatalf("IMAGE_PLACEHOLDER_NOT_ROUTED %q", env.Body)
	}
	if strings.Contains(dlvs[0].Envelope, "img_v2_x") || strings.Contains(dlvs[0].Envelope, b.FileID) {
		t.Fatal("IMAGE_RESOURCE_KEY_OR_FILE_ID_LEAKED_TO_ENVELOPE")
	}
	if strings.Contains(dlvs[0].Envelope, "manifest_json") {
		t.Fatal("IMAGE_MANIFEST_JSON_LEAKED_TO_ENVELOPE")
	}
	// manifest digest is over the exact persisted canonical bytes
	if sha := sha256.Sum256([]byte(b.ManifestJSON)); hex.EncodeToString(sha[:]) != b.ManifestSHA {
		t.Fatal("IMAGE_MANIFEST_SHA_NOT_OVER_PERSISTED_BYTES")
	}
	// replay: silent, no second download, no second delivery
	res = r.dispatch(msg)
	if !res.Matched || res.Reply != "" {
		t.Fatalf("IMAGE_REPLAY_NOT_SILENT %+v", res)
	}
	time.Sleep(300 * time.Millisecond)
	if len(r.downloadPaths()) != 1 || len(r.deliveriesFor("om_img1")) != 1 {
		t.Fatal("IMAGE_REPLAY_RE_DOWNLOADED_OR_RE_DISPATCHED")
	}
}

func TestFeishuImageSlice1FlagOffKeepsBaseline(t *testing.T) {
	r := imgFixture(t)
	r.e.hub.FeishuInboundImageEnabled = false
	msg := r.imageMsg("om_off", "img_v2_x")
	res := r.dispatch(msg)
	if res.Matched && res.Reply == feishuImageAcceptAck {
		t.Fatal("IMAGE_FLAG_OFF_ACCEPTED")
	}
	if b := r.binding("om_off", "img_v2_x"); b != nil {
		t.Fatal("IMAGE_FLAG_OFF_CREATED_BINDING")
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatal("IMAGE_FLAG_OFF_DOWNLOADED")
	}
}

func TestFeishuImageSlice1RefusalMatrixZeroDownload(t *testing.T) {
	r := imgFixture(t)
	group := r.imageMsg("om_grp", "img_v2_x")
	group.ChatType = model.ChatGroup
	group.ChatEntityID = "devplatform:group:oc_g"
	noProof := r.imageMsg("om_noproof", "img_v2_x")
	noProof.FeishuAccount = nil
	badKey := r.imageMsg("om_badkey", "img_v2_x")
	badKey.Content = `{"image_key":"../escape"}`
	post := r.imageMsg("om_post", "img_v2_x")
	post.Content = `{"title":"","content":[[{"tag":"img","image_key":"img_v2_x"}]]}`
	multi := r.imageMsg("om_multi", "img_v2_x")
	multi.Content = `{"image_key":"img_v2_x","extra":"1"}`
	unbound := r.imageMsg("om_unbound", "img_v2_x")
	unbound.SenderOpenID = "ou_stranger"
	unbound.ChatEntityID = "devplatform:personal:ou_stranger"
	unbound.FeishuAccount.Subject = "ou_stranger"
	cases := []struct {
		msg  model.Message
		want string
	}{
		{group, feishuImageRefuseRich},
		{noProof, feishuImageRefuseIdentity},
		{badKey, feishuImageRefuseRich},
		{post, feishuImageRefuseRich},
		{multi, feishuImageRefuseRich},
		{unbound, "你的账号未绑定或已停用，无法投递消息"},
	}
	for i, tc := range cases {
		res := r.dispatch(tc.msg)
		if !res.Matched || res.Reply != tc.want {
			t.Fatalf("REFUSAL_%d got %+v want %q", i, res, tc.want)
		}
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatalf("REFUSED_IMAGE_DOWNLOADED %v", r.downloadPaths())
	}
	for _, id := range []string{"om_grp", "om_noproof", "om_badkey", "om_post", "om_multi", "om_unbound"} {
		if b := r.binding(id, "img_v2_x"); b != nil {
			t.Fatalf("REFUSED_IMAGE_BOUND %s", id)
		}
	}
}

func TestFeishuImageSlice1TextUnchanged(t *testing.T) {
	r := imgFixture(t)
	content := `{"text":"普通文字消息"}`
	digest := sha256.Sum256([]byte(content))
	msg := model.Message{ID: "om_txt", FeishuMsgID: "om_txt", BotChannelID: "devplatform", ChatEntityID: "devplatform:personal:ou_alice", ChatType: model.ChatPersonal, SenderOpenID: "ou_alice", Direction: model.DirectionIn, IngressProvenance: model.IngressFeishuWSAuthenticated, Content: content, FeishuAccount: &model.FeishuAccountProof{Verified: true, Bot: "devplatform", App: "app", Tenant: "tenant", SenderTenant: "tenant", Subject: "ou_alice", SenderType: "user", MessageID: "om_txt", ContentSHA: hex.EncodeToString(digest[:])}}
	res, err := r.e.hub.Dispatch(r.e.ctx, msg, "普通文字消息")
	if err != nil {
		t.Fatal(err)
	}
	if res.Reply == feishuImageAcceptAck || strings.Contains(res.Reply, "图片") {
		t.Fatalf("TEXT_MESSAGE_TOUCHED_BY_IMAGE_PATH %+v", res)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatal("TEXT_MESSAGE_DOWNLOADED")
	}
}

// F1 disposition (a): the raw Feishu MessageID in Envelope.ID /
// source_message_id is the pre-existing TEXT inbound convention
// (feishu.go messageFromEvent -> dispatchDefaultPersonalSession ->
// routeToSession), shared verbatim by the image path. The image envelope
// must not expose any sensitive field beyond what text already exposes,
// and its only extra Meta key is the closed opaque feishu_media descriptor.
func TestFeishuImageSlice1EnvelopeIDMatchesTextConvention(t *testing.T) {
	r := imgFixture(t)
	content := `{"text":"普通文字消息"}`
	digest := sha256.Sum256([]byte(content))
	txt := model.Message{ID: "om_txt", FeishuMsgID: "om_txt", BotChannelID: "devplatform", ChatEntityID: "devplatform:personal:ou_alice", ChatType: model.ChatPersonal, SenderOpenID: "ou_alice", Direction: model.DirectionIn, IngressProvenance: model.IngressFeishuWSAuthenticated, Content: content, FeishuAccount: &model.FeishuAccountProof{Verified: true, Bot: "devplatform", App: "app", Tenant: "tenant", SenderTenant: "tenant", Subject: "ou_alice", SenderType: "user", MessageID: "om_txt", ContentSHA: hex.EncodeToString(digest[:])}}
	if _, err := r.e.hub.Dispatch(r.e.ctx, txt, "普通文字消息"); err != nil {
		t.Fatal(err)
	}
	tdlvs := r.deliveriesFor("om_txt")
	if len(tdlvs) != 1 {
		t.Fatalf("TEXT_NOT_EXACTLY_ONE_DELIVERY n=%d", len(tdlvs))
	}
	var tenv model.Envelope
	if err := json.Unmarshal([]byte(tdlvs[0].Envelope), &tenv); err != nil {
		t.Fatal(err)
	}
	if tenv.ID != "om_txt" || tdlvs[0].SourceMessageID != "om_txt" || metaString(tenv.Meta, "source_message_id") != "om_txt" {
		t.Fatalf("TEXT_ENVELOPE_ID_NOT_RAW_MESSAGE_ID id=%q src=%q meta=%q", tenv.ID, tdlvs[0].SourceMessageID, metaString(tenv.Meta, "source_message_id"))
	}
	if _, ok := tenv.Meta["feishu_media"]; ok {
		t.Fatal("TEXT_ENVELOPE_HAS_MEDIA_DESCRIPTOR")
	}

	msg := r.imageMsg("om_img1", "img_v2_x")
	r.dispatch(msg)
	b := r.waitState("om_img1", "img_v2_x", "dispatched")
	r.repo.mu.Lock()
	var idlv *model.SessionDelivery
	for i := range r.repo.sent {
		if r.repo.sent[i].ID == b.DeliveryID {
			idlv = &r.repo.sent[i]
			break
		}
	}
	r.repo.mu.Unlock()
	if idlv == nil {
		t.Fatal("IMAGE_DELIVERY_NOT_FOUND_BY_BINDING_ID")
	}
	var ienv model.Envelope
	if err := json.Unmarshal([]byte(idlv.Envelope), &ienv); err != nil {
		t.Fatal(err)
	}
	if ienv.ID != "om_img1" || idlv.SourceMessageID != "om_img1" || metaString(ienv.Meta, "source_message_id") != "om_img1" {
		t.Fatalf("IMAGE_ENVELOPE_ID_CONVENTION_DIFFERS_FROM_TEXT id=%q src=%q meta=%q", ienv.ID, idlv.SourceMessageID, metaString(ienv.Meta, "source_message_id"))
	}
	imgContent := `{"image_key":"img_v2_x"}`
	imgDigest := sha256.Sum256([]byte(imgContent))
	for _, secret := range []string{"img_v2_x", b.FileID, b.Tenant, b.ID, b.ContentSHA, b.ManifestJSON, hex.EncodeToString(imgDigest[:])} {
		if secret != "" && strings.Contains(idlv.Envelope, secret) {
			t.Fatalf("IMAGE_ENVELOPE_EXPOSES_SENSITIVE_FIELD %q", secret)
		}
	}
	var extra []string
	for key := range ienv.Meta {
		if _, ok := tenv.Meta[key]; !ok {
			extra = append(extra, key)
		}
	}
	if len(extra) != 1 || extra[0] != "feishu_media" {
		t.Fatalf("IMAGE_META_KEYS_BEYOND_TEXT_PLUS_MEDIA %v", extra)
	}
	desc, ok := ienv.Meta["feishu_media"].(map[string]any)
	if !ok {
		t.Fatal("IMAGE_MEDIA_DESCRIPTOR_NOT_OBJECT")
	}
	closed := map[string]bool{"manifest_sha": true, "asset_id": true, "asset_sha": true, "media_type": true, "width": true, "height": true, "size": true, "expires_at": true}
	if len(desc) != len(closed) {
		t.Fatalf("IMAGE_MEDIA_DESCRIPTOR_FIELD_SET_NOT_CLOSED n=%d", len(desc))
	}
	for key := range desc {
		if !closed[key] {
			t.Fatalf("IMAGE_MEDIA_DESCRIPTOR_FIELD_SET_NOT_CLOSED key=%q", key)
		}
	}
	if desc["manifest_sha"] != b.ManifestSHA || desc["asset_id"] != b.AssetSHA || desc["asset_sha"] != b.AssetSHA {
		t.Fatal("IMAGE_DESCRIPTOR_NOT_OPAQUE_DIGESTS")
	}
}

func TestFeishuImageSlice1DownloadRefusalTerminalAndReplay(t *testing.T) {
	r := imgFixture(t)
	r.mu.Lock()
	r.serveCode = http.StatusForbidden
	r.mu.Unlock()
	msg := r.imageMsg("om_403", "img_v2_x")
	r.dispatch(msg)
	b := r.waitState("om_403", "img_v2_x", "failed")
	if b.DeliveryID != "" {
		t.Fatal("FAILED_BINDING_DISPATCHED")
	}
	waitFor(t, 5*time.Second, "failure notice", func() bool {
		for _, n := range r.noticeTexts() {
			if n == feishuImageFailedNotice {
				return true
			}
		}
		return false
	})
	// permanent refusal: exactly one download attempt, no retry storm
	if len(r.downloadPaths()) != 1 {
		t.Fatalf("PERMANENT_REFUSAL_RETRIED %v", r.downloadPaths())
	}
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageFailedNotice {
		t.Fatalf("FAILED_REPLAY_NOT_STABLE %+v", res)
	}
	if len(r.downloadPaths()) != 1 || len(r.deliveriesFor("om_403")) != 0 {
		t.Fatal("FAILED_REPLAY_RE_DOWNLOADED_OR_DISPATCHED")
	}
}

func TestFeishuImageSlice1PolicyViolationsNotice(t *testing.T) {
	cases := []struct {
		name string
		body []byte
		want string
	}{
		{"small", imgPNG(t, 9, 9), "图片尺寸不符合要求（每边不少于10像素），请重发"},
		{"format", []byte("GIF89a-not-really"), "仅支持 PNG/JPEG 图片，请转换格式后重发"},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := imgFixture(t)
			r.mu.Lock()
			r.serveBody = tc.body
			r.mu.Unlock()
			id := fmt.Sprintf("om_pol%d", i)
			r.dispatch(r.imageMsg(id, "img_v2_x"))
			r.waitState(id, "img_v2_x", "failed")
			waitFor(t, 5*time.Second, "policy notice", func() bool {
				for _, n := range r.noticeTexts() {
					if n == tc.want {
						return true
					}
				}
				return false
			})
			if len(r.deliveriesFor(id)) != 0 {
				t.Fatal("POLICY_VIOLATION_DISPATCHED")
			}
		})
	}
}

func TestFeishuImageSlice1RecoveryResumesPendingAndStored(t *testing.T) {
	r := imgFixture(t)
	// pending: accepted before a simulated crash (no worker ran)
	pending := identity.MediaBinding{ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_rec_p", ImageKey: "img_v2_x", Tenant: "tenant", SenderOpenID: "ou_alice", AppID: "app", ContentSHA: strings.Repeat("a", 64), Expires: r.now.Add(7 * 24 * time.Hour)}
	if created, err := r.s.AcceptMediaBinding(r.e.ctx, pending, r.now); err != nil || !created {
		t.Fatalf("accept pending created=%v err=%v", created, err)
	}
	// stored: download completed before crash, delivery already enqueued but
	// binding never marked (the dispatch-committed/unmarked window)
	stored := pending
	stored.ID = identity.ContactRandom()
	stored.MessageID = "om_rec_s"
	if created, err := r.s.AcceptMediaBinding(r.e.ctx, stored, r.now); err != nil || !created {
		t.Fatalf("accept stored created=%v err=%v", created, err)
	}
	body := imgPNG(t, 64, 48)
	media, w, h, err := inboundimage.Validate(body)
	if err != nil {
		t.Fatal(err)
	}
	manifest := inboundimage.Manifest{
		V: inboundimage.ManifestVersion, BotChannelID: stored.BotChannelID, AppID: stored.AppID,
		Tenant: stored.Tenant, SenderOpenID: stored.SenderOpenID, MessageID: stored.MessageID,
		ContentSHA: stored.ContentSHA, ImageKey: stored.ImageKey, AssetSHA: inboundimage.AssetSHA(body),
		Media: media, Width: w, Height: h, Size: int64(len(body)),
	}
	asset := identity.MediaAsset{ManifestSHA: manifest.SHA(), AssetSHA: manifest.AssetSHA, FileID: strings.Repeat("f", 64), Media: media, Width: w, Height: h, Size: int64(len(body)), ManifestJSON: string(manifest.CanonicalJSON())}
	if err := r.s.CompleteMediaBinding(r.e.ctx, stored.ID, asset, r.now); err != nil {
		t.Fatal(err)
	}
	// pre-existing delivery for the stored binding (simulates committed dispatch)
	env := model.Envelope{ID: "om_rec_s", To: "session:opus50ts", From: "feishu:ou_alice", Body: "[飞书图片1，PNG，64×48，随本条输入提供]", TS: r.now.Unix()}
	payload, _ := json.Marshal(env)
	if err := r.e.hub.Repo.EnqueueSessionDelivery(r.e.ctx, model.SessionDelivery{ID: "dlv_preexisting", KeyID: AgentKeyID("zzc"), SessionName: "opus50ts", Envelope: string(payload), SourceMessageID: "om_rec_s", SourceType: "feishu", State: "queued", CreatedAt: r.now}); err != nil {
		t.Fatal(err)
	}
	before := len(r.downloadPaths())
	r.e.hub.StartFeishuInboundImageRecovery()
	r.waitState("om_rec_p", "img_v2_x", "dispatched")
	got := r.waitState("om_rec_s", "img_v2_x", "dispatched")
	if got.DeliveryID != "dlv_preexisting" {
		t.Fatalf("RECOVERY_DID_NOT_BIND_EXISTING_DELIVERY %s", got.DeliveryID)
	}
	if len(r.deliveriesFor("om_rec_s")) != 1 {
		t.Fatal("RECOVERY_CREATED_SECOND_DELIVERY")
	}
	// only the pending binding downloaded; the stored one resumed dispatch
	paths := r.downloadPaths()
	if len(paths)-before != 1 || !strings.Contains(paths[len(paths)-1], "om_rec_p") {
		t.Fatalf("RECOVERY_DOWNLOAD_SCOPE_WRONG %v", paths)
	}
}

func TestFeishuImageSlice1RoutingRefusalTerminal(t *testing.T) {
	r := imgFixture(t)
	// suspend the owner: routing refuses, binding must go terminal with notice
	if err := r.s.SetUserState(r.e.ctx, "zzc", identity.UserDisabled, r.now); err != nil {
		t.Fatal(err)
	}
	msg := r.imageMsg("om_susp", "img_v2_x")
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != "你的账号已停用，无法投递消息" {
		t.Fatalf("SUSPENDED_SENDER_ACCEPTED %+v", res)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatal("SUSPENDED_SENDER_DOWNLOADED")
	}
}
