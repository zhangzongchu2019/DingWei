package m8

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
	"github.com/zhangzongchu2019/dingwei/internal/inboundpost"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// r2BindingSpy counts the durable acceptance/completion/dispatch-mark calls the
// Hub makes (setup calls through r.s stay uncounted) so the R2 crash-window and
// first-wins assertions can pin exact call counts, not only end-state rows.
type r2BindingSpy struct {
	*identity.PGStore
	mu        sync.Mutex
	accepts   int
	completes int
	marks     int
}

func (s *r2BindingSpy) AcceptMediaBinding(ctx context.Context, b identity.MediaBinding, now time.Time) (bool, error) {
	s.mu.Lock()
	s.accepts++
	s.mu.Unlock()
	return s.PGStore.AcceptMediaBinding(ctx, b, now)
}

func (s *r2BindingSpy) CompleteMediaBinding(ctx context.Context, id string, a identity.MediaAsset, now time.Time) error {
	s.mu.Lock()
	s.completes++
	s.mu.Unlock()
	return s.PGStore.CompleteMediaBinding(ctx, id, a, now)
}

func (s *r2BindingSpy) MarkMediaDispatched(ctx context.Context, id, d string, now time.Time) error {
	s.mu.Lock()
	s.marks++
	s.mu.Unlock()
	return s.PGStore.MarkMediaDispatched(ctx, id, d, now)
}

func (s *r2BindingSpy) counts() (int, int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.accepts, s.completes, s.marks
}

func r2ImgSpy(t *testing.T) (*imgRig, *r2BindingSpy) {
	t.Helper()
	r := imgFixture(t)
	spy := &r2BindingSpy{PGStore: r.s}
	r.e.svc.Store = spy
	return r, spy
}

func (r *imgRig) bindingCount(messageID string) int {
	var n int
	row, err := r.pool.QueryRow(r.e.ctx, r.access, `SELECT count(*) FROM np_feishu_media_binding WHERE bot_channel_id=$1 AND message_id=$2`, "devplatform", messageID)
	if err != nil {
		r.t().Fatal(err)
	}
	if err := row.Scan(&n); err != nil {
		r.t().Fatal(err)
	}
	return n
}

func r2ShapeBinding(r *imgRig, messageID, shape string) identity.MediaBinding {
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: messageID,
		Tenant: "tenant", SenderOpenID: "ou_alice", AppID: "app",
		ContentSHA: strings.Repeat("d", 64), Expires: r.now.Add(7 * 24 * time.Hour),
	}
	switch shape {
	case "image":
		b.ImageKey = "img_shape"
	case "post":
		b.Kind = "post"
		b.TextContent = "shape text" + inboundpost.ImageMarker(1)
		b.PartsJSON = inboundimage.PartsJSON(inboundimage.PostParts{Source: "content", Parts: []inboundimage.ManifestPart{{Position: 1, ImageKey: "img_shape", Status: "pending"}}})
	case "text":
		b.Kind = "post"
		b.TextContent = "shape text only"
		b.PartsJSON = inboundimage.PartsJSON(inboundimage.PostParts{Source: "content", Parts: []inboundimage.ManifestPart{}})
	}
	return b
}

// ONE_MESSAGE_ONE_FIRST_WIN (R2 F-FIS2-01; R4 full pair set, frozen design
// f36ccd2b §18.1/§18.4): concurrent cross-shape acceptance of the same
// (bot,message) yields exactly one binding, one immutable manifest and one
// business delivery; the loser replays through the matrix on the winner row.
// R4 adds the single-image x zero-image-post pair (CROSS_SHAPE_SINGLE_X_ZEROIMG_POST,
// k31 ee2873a1 item 1) in both first-arrival orders; "text" shape is the
// zero-image post (kind=post, parts=[]).
func TestFeishuPostCrossShapeFirstWins(t *testing.T) {
	pairs := []struct{ name, winner, loser string }{
		{"image_x_post", "image", "post"},
		{"post_x_image", "post", "image"},
		{"post_x_text", "post", "text"},
		{"text_x_post", "text", "post"},
		{"image_x_text", "image", "text"},
		{"text_x_image", "text", "image"},
	}
	for _, pair := range pairs {
		t.Run(pair.name, func(t *testing.T) {
			r, spy := r2ImgSpy(t)
			r.enablePost(true)
			id := "om_xshape_" + pair.name
			wb := r2ShapeBinding(r, id, pair.winner)
			lb := r2ShapeBinding(r, id, pair.loser)
			var wg sync.WaitGroup
			start := make(chan struct{})
			results := make([]bool, 2)
			errs := make([]error, 2)
			for i, b := range []identity.MediaBinding{wb, lb} {
				wg.Add(1)
				go func(i int, b identity.MediaBinding) {
					defer wg.Done()
					<-start
					results[i], errs[i] = spy.AcceptMediaBinding(r.e.ctx, b, r.now)
				}(i, b)
			}
			close(start)
			wg.Wait()
			created := 0
			winnerIdx := 0
			for i := range results {
				if errs[i] != nil {
					t.Fatalf("XSHAPE_ACCEPT_ERR %v", errs[i])
				}
				if results[i] {
					created++
					winnerIdx = i
				}
			}
			if created != 1 || r.bindingCount(id) != 1 {
				t.Fatalf("ONE_MESSAGE_ONE_FIRST_WIN created=%d bindings=%d", created, r.bindingCount(id))
			}
			// The loser shape replays through the Hub: matrix on the winner row,
			// never a second binding, never the loser content downloaded.
			shapes := []identity.MediaBinding{wb, lb}
			winner, loser := shapes[winnerIdx], shapes[1-winnerIdx]
			var replay model.Message
			if loser.Kind != "post" {
				replay = r.imageMsg(id, "img_loser")
			} else if strings.Contains(loser.TextContent, inboundpost.ImageMarker(1)) {
				replay = r.postMsg(id, postContent("loser text", "img_loser"))
			} else {
				replay = r.postMsg(id, `{"content":[[{"tag":"text","text":"loser text only"}]]}`)
			}
			res := r.dispatch(replay)
			if !res.Matched {
				t.Fatalf("XSHAPE_REPLAY_NOT_MATCHED %+v", res)
			}
			cur := r.waitState(id, winner.ImageKey, "dispatched")
			if cur.ManifestSHA == "" {
				t.Fatalf("ONE_MESSAGE_ONE_FIRST_WIN manifest missing")
			}
			if r.bindingCount(id) != 1 {
				t.Fatalf("ONE_MESSAGE_ONE_FIRST_WIN bindings=%d", r.bindingCount(id))
			}
			if r.deliveryCount() != 1 {
				t.Fatalf("ONE_MESSAGE_ONE_FIRST_WIN deliveries=%d", r.deliveryCount())
			}
			for _, p := range r.downloadPaths() {
				if strings.Contains(p, "img_loser") {
					t.Fatalf("ONE_MESSAGE_ONE_FIRST_WIN loser downloaded %v", r.downloadPaths())
				}
			}
			if _, completes, _ := spy.counts(); completes != 1 {
				t.Fatalf("ONE_MESSAGE_ONE_FIRST_WIN completes=%d", completes)
			}
		})
	}
}

// r2SetupRow creates an image-post binding in the requested state through the
// raw store (no Hub worker), mirroring the established recovery-test pattern.
func r2SetupRow(t *testing.T, r *imgRig, id, state string) identity.MediaBinding {
	t.Helper()
	b := r2ShapeBinding(r, id, "post")
	b.TextContent = "matrix text" + inboundpost.ImageMarker(1)
	b.PartsJSON = inboundimage.PartsJSON(inboundimage.PostParts{Source: "content", Parts: []inboundimage.ManifestPart{{Position: 1, ImageKey: "img_matrix", Status: "pending"}}})
	if created, err := r.s.AcceptMediaBinding(r.e.ctx, b, r.now); err != nil || !created {
		t.Fatalf("matrix accept created=%v err=%v", created, err)
	}
	if state == "pending" {
		return b
	}
	if state == "failed" || state == "expired" {
		if err := r.s.MarkMediaTerminal(r.e.ctx, b.ID, state, r.now); err != nil {
			t.Fatal(err)
		}
		return b
	}
	part := inboundimage.ManifestPart{Position: 1, ImageKey: "img_matrix", Status: inboundimage.PartStored, AssetSHA: strings.Repeat("b", 64), FileID: strings.Repeat("c", 64), Media: "image/png", Width: 64, Height: 48, Size: 100}
	asset := feishuPostTerminalAsset(b, "content", "", []inboundimage.ManifestPart{part}, 100)
	if err := r.s.CompleteMediaBinding(r.e.ctx, b.ID, asset, r.now); err != nil {
		t.Fatal(err)
	}
	if state == "dispatched" {
		env := model.Envelope{ID: id, To: "session:opus50ts", From: "feishu:ou_alice", Body: "matrix text", TS: r.now.Unix()}
		payload, _ := json.Marshal(env)
		if err := r.e.hub.Repo.EnqueueSessionDelivery(r.e.ctx, model.SessionDelivery{ID: "dlv_" + id, KeyID: AgentKeyID("zzc"), SessionName: "opus50ts", Envelope: string(payload), SourceMessageID: id, SourceType: "feishu", State: "queued", CreatedAt: r.now}); err != nil {
			t.Fatal(err)
		}
		if err := r.s.MarkMediaDispatched(r.e.ctx, b.ID, "dlv_"+id, r.now); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

// R2 cross-shape replay matrix: the existing row alone decides the outcome for
// any replay shape; replay content is never downloaded or dispatched.
func TestFeishuPostCrossShapeReplayMatrix(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	for _, state := range []string{"pending", "stored", "dispatched", "failed", "expired"} {
		for _, shape := range []string{"image", "post", "text"} {
			id := "om_mx_" + state + "_" + shape
			r2SetupRow(t, r, id, state)
			before := r.deliveryCount()
			var replay model.Message
			if shape == "image" {
				replay = r.imageMsg(id, "img_replay")
			} else if shape == "post" {
				replay = r.postMsg(id, postContent("replay text", "img_replay"))
			} else {
				replay = r.postMsg(id, `{"content":[[{"tag":"text","text":"replay text only"}]]}`)
			}
			res := r.dispatch(replay)
			if !res.Matched {
				t.Fatalf("MATRIX_NOT_MATCHED %s/%s %+v", state, shape, res)
			}
			switch state {
			case "dispatched":
				if res.Reply != "" {
					t.Fatalf("MATRIX_DISPATCHED_NOT_SILENT %s/%s %q", state, shape, res.Reply)
				}
			case "failed":
				if res.Reply != feishuImageFailedNotice {
					t.Fatalf("MATRIX_FAILED_NOTICE %s/%s %q", state, shape, res.Reply)
				}
			case "expired":
				if res.Reply != feishuImageExpiredNotice {
					t.Fatalf("MATRIX_EXPIRED_NOTICE %s/%s %q", state, shape, res.Reply)
				}
			default:
				if res.Reply != feishuImageAcceptAck {
					t.Fatalf("MATRIX_ACK %s/%s %q", state, shape, res.Reply)
				}
				r.waitState(id, "", "dispatched")
			}
			time.Sleep(150 * time.Millisecond)
			if r.bindingCount(id) != 1 {
				t.Fatalf("MATRIX_SECOND_BINDING %s/%s n=%d", state, shape, r.bindingCount(id))
			}
			for _, p := range r.downloadPaths() {
				if strings.Contains(p, "img_replay") {
					t.Fatalf("MATRIX_REPLAY_DOWNLOADED %s/%s %v", state, shape, r.downloadPaths())
				}
			}
			switch state {
			case "pending":
				if r.deliveryCount() != before+1 {
					t.Fatalf("MATRIX_PENDING_DELIVERY %s/%s %d", state, shape, r.deliveryCount())
				}
			case "stored":
				if r.deliveryCount() != before+1 {
					t.Fatalf("MATRIX_STORED_DELIVERY %s/%s %d", state, shape, r.deliveryCount())
				}
				for _, p := range r.downloadPaths() {
					if strings.Contains(p, id) {
						t.Fatalf("MATRIX_STORED_REDOWNLOADED %s/%s %v", state, shape, r.downloadPaths())
					}
				}
			default:
				if r.deliveryCount() != before {
					t.Fatalf("MATRIX_TERMINAL_DELIVERY %s/%s %d", state, shape, r.deliveryCount())
				}
			}
		}
	}
}

// TEXT_POST_REPLAY_REDISPATCH (R2 counterexample B, k16): an image-post still
// pending must not be overtaken by a text-only replay of the same message; the
// replay hits the matrix and dispatches nothing of its own.
func TestFeishuPostTextOnlyReplayFirstWins(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	id := "om_textfirst_b"
	r2SetupRow(t, r, id, "pending")
	replay := r.postMsg(id, `{"content":[[{"tag":"text","text":"overtake text"}]]}`)
	res := r.dispatch(replay)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("TEXT_POST_REPLAY_REDISPATCH %+v", res)
	}
	if r.bindingCount(id) != 1 {
		t.Fatalf("TEXT_POST_REPLAY_REDISPATCH bindings=%d", r.bindingCount(id))
	}
	cur := r.waitState(id, "", "dispatched")
	payload, _ := inboundimage.ParseParts(cur.PartsJSON)
	if len(payload.Parts) != 1 || payload.Parts[0].ImageKey != "img_matrix" {
		t.Fatalf("TEXT_POST_REPLAY_REDISPATCH winner replaced %+v", payload.Parts)
	}
	if r.deliveryCount() != 1 {
		t.Fatalf("TEXT_POST_REPLAY_REDISPATCH deliveries=%d", r.deliveryCount())
	}
	ds := r.deliveriesFor(id)
	if len(ds) != 1 || strings.Contains(deliveryEnv(t, ds[0]).Body, "overtake text") {
		t.Fatalf("TEXT_POST_REPLAY_REDISPATCH body %q", deliveryEnv(t, ds[0]).Body)
	}
	// reverse order: text-only dispatched first, image-post replay stays silent
	id2 := "om_textfirst_rev"
	txt := r.postMsg(id2, `{"content":[[{"tag":"text","text":"first text"}]]}`)
	r.dispatch(txt)
	r.waitState(id2, "", "dispatched")
	res2 := r.dispatch(r.postMsg(id2, postContent("late image text", "img_late")))
	if !res2.Matched || res2.Reply != "" {
		t.Fatalf("TEXT_FIRST_IMAGE_REPLAY_NOT_SILENT %+v", res2)
	}
	if r.bindingCount(id2) != 1 || len(r.deliveriesFor(id2)) != 1 {
		t.Fatalf("TEXT_FIRST_IMAGE_REPLAY_SECOND n=%d d=%d", r.bindingCount(id2), len(r.deliveriesFor(id2)))
	}
	for _, p := range r.downloadPaths() {
		if strings.Contains(p, "img_late") {
			t.Fatalf("TEXT_FIRST_IMAGE_REPLAY_DOWNLOADED %v", r.downloadPaths())
		}
	}
}

// R2: a zero-image post with the media binding store unavailable refuses safely
// (never a silent direct text dispatch bypassing arbitration).
func TestFeishuPostTextOnlyUnavailable(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	r.e.svc.Store = struct{ identity.Store }{r.s}
	msg := r.postMsg("om_text_unavail", `{"content":[[{"tag":"text","text":"hello"}]]}`)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageUnavailable {
		t.Fatalf("TEXT_POST_UNAVAILABLE_NOT_REFUSED %+v", res)
	}
	if r.deliveryCount() != 0 {
		t.Fatalf("TEXT_POST_UNAVAILABLE_DISPATCHED %d", r.deliveryCount())
	}
}

// r2StoredSetup accepts+completes an image-post binding through the spy (so the
// completion is counted) and optionally pre-enqueues a committed delivery.
func r2StoredSetup(t *testing.T, r *imgRig, spy *r2BindingSpy, id string, preDelivered bool) identity.MediaBinding {
	t.Helper()
	b := r2ShapeBinding(r, id, "post")
	b.TextContent = "crash text" + inboundpost.ImageMarker(1)
	b.PartsJSON = inboundimage.PartsJSON(inboundimage.PostParts{Source: "content", Parts: []inboundimage.ManifestPart{{Position: 1, ImageKey: "img_cw", Status: "pending"}}})
	if created, err := spy.AcceptMediaBinding(r.e.ctx, b, r.now); err != nil || !created {
		t.Fatalf("cw accept created=%v err=%v", created, err)
	}
	part := inboundimage.ManifestPart{Position: 1, ImageKey: "img_cw", Status: inboundimage.PartStored, AssetSHA: strings.Repeat("b", 64), FileID: strings.Repeat("c", 64), Media: "image/png", Width: 64, Height: 48, Size: 100}
	asset := feishuPostTerminalAsset(b, "content", "", []inboundimage.ManifestPart{part}, 100)
	if err := spy.CompleteMediaBinding(r.e.ctx, b.ID, asset, r.now); err != nil {
		t.Fatal(err)
	}
	if preDelivered {
		env := model.Envelope{ID: id, To: "session:opus50ts", From: "feishu:ou_alice", Body: "crash text", TS: r.now.Unix()}
		payload, _ := json.Marshal(env)
		if err := r.e.hub.Repo.EnqueueSessionDelivery(r.e.ctx, model.SessionDelivery{ID: "dlv_" + id, KeyID: AgentKeyID("zzc"), SessionName: "opus50ts", Envelope: string(payload), SourceMessageID: id, SourceType: "feishu", State: "queued", CreatedAt: r.now}); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

// STORED_RECOVERY_DOWNLOAD_ZERO / COMPLETE_EXACTLY_ONCE / DELIVERY_EXACTLY_ONCE
// (R2 F-FIS2-02). CW1: Complete committed, dispatch not yet — recovery closes out
// from the terminal parts read-only (zero re-download, zero re-Complete).
func TestFeishuPostStoredRecoveryCW1(t *testing.T) {
	r, spy := r2ImgSpy(t)
	r.enablePost(true)
	id := "om_cw1"
	r2StoredSetup(t, r, spy, id, false)
	r.e.hub.StartFeishuInboundImageRecovery()
	waitFor(r.t(), 10*time.Second, "cw1 settle", func() bool {
		b := r.binding(id, "")
		return b != nil && (b.State == "dispatched" || b.State == "failed" || b.State == "expired")
	})
	if len(r.downloadPaths()) != 0 {
		t.Fatalf("STORED_RECOVERY_DOWNLOAD_ZERO %v", r.downloadPaths())
	}
	if _, completes, _ := spy.counts(); completes != 1 {
		t.Fatalf("COMPLETE_EXACTLY_ONCE %d", completes)
	}
	cur := r.binding(id, "")
	if cur.State != "dispatched" || cur.DeliveryID == "" {
		t.Fatalf("CW1_NOT_DISPATCHED state=%s", cur.State)
	}
	if len(r.deliveriesFor(id)) != 1 {
		t.Fatalf("DELIVERY_EXACTLY_ONCE %d", len(r.deliveriesFor(id)))
	}
}

// CW2: dispatch committed, MarkMediaDispatched not yet — recovery reconciles the
// existing delivery read-only and never dispatches a second one.
func TestFeishuPostStoredRecoveryCW2(t *testing.T) {
	r, spy := r2ImgSpy(t)
	r.enablePost(true)
	id := "om_cw2"
	r2StoredSetup(t, r, spy, id, true)
	r.e.hub.StartFeishuInboundImageRecovery()
	cur := r.waitState(id, "", "dispatched")
	if cur.DeliveryID != "dlv_"+id {
		t.Fatalf("CW2_DID_NOT_BIND_EXISTING %s", cur.DeliveryID)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatalf("STORED_RECOVERY_DOWNLOAD_ZERO %v", r.downloadPaths())
	}
	if _, completes, _ := spy.counts(); completes != 1 {
		t.Fatalf("COMPLETE_EXACTLY_ONCE %d", completes)
	}
	if len(r.deliveriesFor(id)) != 1 {
		t.Fatalf("DELIVERY_EXACTLY_ONCE %d", len(r.deliveriesFor(id)))
	}
}

// R2: a zero-image post crashed between Accept and the synchronous Complete is
// recovered from the empty skeleton (zero download) and closed out as pure text.
func TestFeishuPostTextOnlyPendingRecovery(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	id := "om_text_pending_rec"
	b := r2ShapeBinding(r, id, "text")
	b.TextContent = "pure recovery text"
	if created, err := r.s.AcceptMediaBinding(r.e.ctx, b, r.now); err != nil || !created {
		t.Fatalf("text pending accept created=%v err=%v", created, err)
	}
	r.e.hub.StartFeishuInboundImageRecovery()
	r.waitState(id, "", "dispatched")
	if len(r.downloadPaths()) != 0 {
		t.Fatalf("TEXT_PENDING_RECOVERY_DOWNLOADED %v", r.downloadPaths())
	}
	ds := r.deliveriesFor(id)
	if len(ds) != 1 || !strings.Contains(deliveryEnv(t, ds[0]).Body, "pure recovery text") || strings.Contains(deliveryEnv(t, ds[0]).Body, "[飞书图片") {
		t.Fatalf("TEXT_PENDING_RECOVERY_BODY %d %q", len(ds), deliveryEnv(t, ds[0]).Body)
	}
}

// RAW_OVERCAP_NOT_REFUSED / TEXT_OVERCAP_NOT_REFUSED / NODE_OVERCAP_NOT_REFUSED
// (R2 F-FIS2-03 row 1, k19): parser limits refuse the whole post, never truncate.
func TestFeishuPostParserLimitsRefuseNoTruncation(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	cases := []struct{ name, content, assertion string }{
		{"raw", `{"content":[[{"tag":"text","text":"` + strings.Repeat("a", 130<<10) + `"}]]}`, "RAW_OVERCAP_NOT_REFUSED"},
		{"text", `{"content":[[{"tag":"text","text":"` + strings.Repeat("a", 33<<10) + `"}]]}`, "TEXT_OVERCAP_NOT_REFUSED"},
		{"nodes", `{"content":[` + strings.Repeat(`[{"tag":"text","text":"x"}],`, 257) + `[{"tag":"text","text":"x"}]]}`, "NODE_OVERCAP_NOT_REFUSED"},
	}
	for _, c := range cases {
		msg := r.postMsg("om_limit_"+c.name, c.content)
		res, err := r.e.hub.Dispatch(r.e.ctx, msg, msg.Content)
		if err != nil || !res.Matched || res.Reply != feishuPostRefuseParse {
			t.Fatalf("%s err=%v res=%+v", c.assertion, err, res)
		}
		if b := r.binding("om_limit_"+c.name, ""); b != nil {
			t.Fatalf("%s_BOUND %+v", c.assertion, b)
		}
	}
	if len(r.downloadPaths()) != 0 || r.deliveryCount() != 0 {
		t.Fatalf("PARSER_LIMIT_DOWNLOADED_OR_DISPATCHED %v d=%d", r.downloadPaths(), r.deliveryCount())
	}
}

// V2_NOT_PREFERRED (R2 F-FIS2-03 row 2, k20): content_v2 wins over content.
func TestFeishuPostContentV2Preferred(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	content := `{"content":[[{"tag":"text","text":"oldflat"}]],"content_v2":[[{"tag":"text","text":"newv2"},{"tag":"img","image_key":"img_v2pref"}]]}`
	msg := r.postMsg("om_v2pref", content)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("V2_POST_ACCEPT %+v", res)
	}
	cur := r.waitState("om_v2pref", "", "dispatched")
	payload, err := inboundimage.ParseParts(cur.PartsJSON)
	if err != nil || payload.Source != "content_v2" {
		t.Fatalf("V2_NOT_PREFERRED source=%q err=%v", payload.Source, err)
	}
	ds := r.deliveriesFor("om_v2pref")
	if len(ds) != 1 || !strings.Contains(deliveryEnv(t, ds[0]).Body, "newv2") || strings.Contains(deliveryEnv(t, ds[0]).Body, "oldflat") {
		t.Fatalf("V2_NOT_PREFERRED body %q", deliveryEnv(t, ds[0]).Body)
	}
}

// MD_DERIVED_DOWNLOAD_NONZERO (R2 F-FIS2-03 row 3, k21): md/a tags never derive a
// download; only the explicit img position is fetched.
func TestFeishuPostMdNoDerivedDownload(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	content := `{"content":[[{"tag":"md","text":"img_derived_key"},{"tag":"a","text":"link","href":"https://link.example"},{"tag":"img","image_key":"img_md"}]]}`
	msg := r.postMsg("om_md", content)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("MD_POST_ACCEPT %+v", res)
	}
	r.waitState("om_md", "", "dispatched")
	paths := r.downloadPaths()
	if len(paths) != 1 || !strings.Contains(paths[0], "img_md") {
		t.Fatalf("MD_DERIVED_DOWNLOAD_NONZERO %v", paths)
	}
	for _, p := range paths {
		if strings.Contains(p, "img_derived_key") || strings.Contains(p, "link.example") {
			t.Fatalf("MD_DERIVED_DOWNLOAD_NONZERO %v", paths)
		}
	}
	ds := r.deliveriesFor("om_md")
	if len(ds) != 1 || !strings.Contains(deliveryEnv(t, ds[0]).Body, "img_derived_key") {
		t.Fatalf("MD_TEXT_NOT_VERBATIM %q", deliveryEnv(t, ds[0]).Body)
	}
}

// UNKNOWN_TAG_LEAKED / UNSUPPORTED_POST_DISPATCHED (R2 F-FIS2-03 row 4, k22):
// unknown/media nodes become the closed-set placeholder, never raw text; an
// all-unsupported post is refused whole.
func TestFeishuPostUnknownTagClosedSet(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	content := `{"content":[[{"tag":"text","text":"keep"},{"tag":"script","text":"<script>alert(1)</script>"},{"tag":"media"},{"tag":"img","image_key":"img_unk"}]]}`
	msg := r.postMsg("om_unk", content)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("UNK_POST_ACCEPT %+v", res)
	}
	r.waitState("om_unk", "", "dispatched")
	ds := r.deliveriesFor("om_unk")
	if len(ds) != 1 {
		t.Fatalf("UNK_DISPATCH %d", len(ds))
	}
	body := deliveryEnv(t, ds[0]).Body
	if !strings.Contains(body, "[不支持的内容]") || !strings.Contains(body, "keep") {
		t.Fatalf("UNKNOWN_TAG_PLACEHOLDER_MISSING %q", body)
	}
	if strings.Contains(body, "<script>") || strings.Contains(body, "alert(1)") {
		t.Fatalf("UNKNOWN_TAG_LEAKED %q", body)
	}
	for _, p := range r.downloadPaths() {
		if !strings.Contains(p, "img_unk") {
			t.Fatalf("UNKNOWN_TAG_DOWNLOADED %v", r.downloadPaths())
		}
	}
	all := r.postMsg("om_unk_all", `{"content":[[{"tag":"media"},{"tag":"script","text":"x"}]]}`)
	res2, err := r.e.hub.Dispatch(r.e.ctx, all, all.Content)
	if err != nil || !res2.Matched || res2.Reply != feishuPostRefuseParse {
		t.Fatalf("UNSUPPORTED_POST_DISPATCHED err=%v res=%+v", err, res2)
	}
	if r.binding("om_unk_all", "") != nil || len(r.deliveriesFor("om_unk_all")) != 0 {
		t.Fatal("UNSUPPORTED_POST_DISPATCHED")
	}
}

// GROUP_POST_DOWNLOADED / GROUP_POST_DISPATCHED (R2 F-FIS2-03 row 5, k23).
func TestFeishuPostGroupZeroDownloadZeroDispatch(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_grp_zero", postContent("look", "img_grp"))
	msg.ChatType = model.ChatGroup
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != "请私聊发送文字或图片" {
		t.Fatalf("GROUP_POST_DISPATCHED %+v", res)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatalf("GROUP_POST_DOWNLOADED %v", r.downloadPaths())
	}
	if r.deliveryCount() != 0 || r.binding("om_grp_zero", "") != nil {
		t.Fatalf("GROUP_POST_DISPATCHED d=%d", r.deliveryCount())
	}
}

// CONTROL_POST_DOWNLOADED / CONTROL_POST_EXECUTED (R2 F-FIS2-03 row 6, k24).
func TestFeishuPostControlZeroDownloadZeroExec(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_ctl_zero", `{"content":[[{"tag":"text","text":"#在线"},{"tag":"img","image_key":"img_ctl"}]]}`)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != "控制命令请纯文字发送，本条未执行" {
		t.Fatalf("CONTROL_POST_EXECUTED %+v", res)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatalf("CONTROL_POST_DOWNLOADED %v", r.downloadPaths())
	}
	if r.deliveryCount() != 0 || r.binding("om_ctl_zero", "") != nil {
		t.Fatalf("CONTROL_POST_EXECUTED d=%d", r.deliveryCount())
	}
}
