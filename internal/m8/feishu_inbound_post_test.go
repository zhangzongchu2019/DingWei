package m8

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func deliveryEnv(t *testing.T, d model.SessionDelivery) model.Envelope {
	t.Helper()
	var env model.Envelope
	if err := json.Unmarshal([]byte(d.Envelope), &env); err != nil {
		t.Fatal(err)
	}
	return env
}

func (r *imgRig) enablePost(v2 bool) {
	r.e.hub.FeishuInboundPostEnabled = true
	r.e.hub.mu.Lock()
	client := r.e.hub.sessionClients[AgentKeyID("zzc")]["opus50ts"]
	r.e.hub.mu.Unlock()
	if client != nil {
		client.stateMu.Lock()
		client.feishuImageInputV2 = v2
		client.stateMu.Unlock()
	}
}

func (r *imgRig) postMsg(id, content string) model.Message {
	digest := sha256.Sum256([]byte(content))
	return model.Message{
		ID: id, FeishuMsgID: id, BotChannelID: "devplatform",
		ChatEntityID: "devplatform:personal:ou_alice", ChatType: model.ChatPersonal,
		SenderOpenID: "ou_alice", Direction: model.DirectionIn,
		IngressProvenance: model.IngressFeishuWSAuthenticated, Content: content,
		FeishuAccount: &model.FeishuAccountProof{Verified: true, Bot: "devplatform", App: "app", Tenant: "tenant", SenderTenant: "tenant", Subject: "ou_alice", SenderType: "user", MessageID: id, ContentSHA: hex.EncodeToString(digest[:])},
	}
}

func postContent(text, key string) string {
	return `{"content":[[{"tag":"text","text":"` + text + `"},{"tag":"img","image_key":"` + key + `"}]]}`
}

func TestParseSelectorFullWidth(t *testing.T) {
	name, body, ok := parseSelector("＃opus50ts look")
	if !ok || name != "opus50ts" || body != "look" {
		t.Fatalf("FULLWIDTH_SELECTOR name=%q body=%q ok=%v", name, body, ok)
	}
	// half-width byte-identical behavior
	name2, body2, ok2 := parseSelector("#opus50ts look")
	if !ok2 || name2 != name || body2 != body {
		t.Fatalf("HALFWIDTH_PARITY %q %q %v", name2, body2, ok2)
	}
	// full-width inside session name refused
	if _, _, ok := parseSelector("#opus＃50ts look"); ok {
		t.Fatal("FULLWIDTH_IN_NAME_ACCEPTED")
	}
	// mid-text full-width not a selector
	if _, _, ok := parseSelector("look ＃opus50ts"); ok {
		t.Fatal("MIDTEXT_FULLWIDTH_SELECTOR")
	}
}

func TestFeishuPostHappyPathOnceAndReplaySilent(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_post1", postContent("look", "img_p1"))
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("POST_ACCEPT_ACK_LOST %+v", res)
	}
	cur := r.waitState("om_post1", "", "dispatched")
	if cur.Kind != "post" || cur.ManifestSHA == "" {
		t.Fatalf("POST_BINDING %+v", cur)
	}
	ds := r.deliveriesFor("om_post1")
	if len(ds) != 1 {
		t.Fatalf("POST_DISPATCH_ONCE got %d", len(ds))
	}
	if !strings.Contains(deliveryEnv(t, ds[0]).Body, "look") || !strings.Contains(deliveryEnv(t, ds[0]).Body, "[飞书图片1，") {
		t.Fatalf("POST_BODY %q", deliveryEnv(t, ds[0]).Body)
	}
	// replay silent, no second delivery
	res2 := r.dispatch(msg)
	if !res2.Matched || res2.Reply != "" {
		t.Fatalf("POST_REPLAY_NOT_SILENT %+v", res2)
	}
	if len(r.deliveriesFor("om_post1")) != 1 {
		t.Fatal("POST_REPLAY_REDISPATCH")
	}
}

func TestFeishuPostFullWidthSelectorRoutes(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_post_fw", postContent("＃opus50ts look", "img_fw"))
	// full-width selector lives in the text run; build content with it leading
	msg = r.postMsg("om_post_fw", `{"content":[[{"tag":"text","text":"＃opus50ts look"},{"tag":"img","image_key":"img_fw"}]]}`)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("FW_POST_ACCEPT %+v", res)
	}
	r.waitState("om_post_fw", "", "dispatched")
	ds := r.deliveriesFor("om_post_fw")
	if len(ds) != 1 {
		t.Fatalf("FW_POST_DISPATCH %d", len(ds))
	}
	if strings.Contains(deliveryEnv(t, ds[0]).Body, "＃opus50ts") || strings.Contains(deliveryEnv(t, ds[0]).Body, "#opus50ts") {
		t.Fatalf("FW_SELECTOR_NOT_STRIPPED %q", deliveryEnv(t, ds[0]).Body)
	}
	if ds[0].SessionName != "opus50ts" {
		t.Fatalf("FW_SELECTOR_TARGET %q", ds[0].SessionName)
	}
}

// R2 F-FIS2-01: a zero-image post enters the unified (bot,message) arbitration
// lifecycle (accept -> terminal empty-parts Complete -> stored -> close-out
// dispatch with no descriptor), never a direct re-entry bypass.
func TestFeishuPostTextOnlyLifecycleAndReplay(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_post_text", `{"content":[[{"tag":"text","text":"hello world"}]]}`)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("TEXT_POST_NOT_ACCEPTED %+v", res)
	}
	cur := r.waitState("om_post_text", "", "dispatched")
	if cur.Kind != "post" || cur.ManifestSHA == "" {
		t.Fatalf("TEXT_POST_BINDING_MISSING %+v", cur)
	}
	payload, err := inboundimage.ParseParts(cur.PartsJSON)
	if err != nil || len(payload.Parts) != 0 {
		t.Fatalf("TEXT_POST_PARTS_NOT_EMPTY %+v err=%v", payload, err)
	}
	if r.deliveryCount() != 1 {
		t.Fatalf("TEXT_POST_DISPATCH %d", r.deliveryCount())
	}
	ds := r.deliveriesFor("om_post_text")
	if len(ds) != 1 || !strings.Contains(deliveryEnv(t, ds[0]).Body, "hello world") || strings.Contains(deliveryEnv(t, ds[0]).Body, "[飞书图片") {
		t.Fatalf("TEXT_POST_BODY_NOT_PURE_TEXT %d %q", len(ds), deliveryEnv(t, ds[0]).Body)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatalf("TEXT_POST_DOWNLOADED %v", r.downloadPaths())
	}
	// replay: dispatched row -> silent, never a second delivery
	res2 := r.dispatch(msg)
	if !res2.Matched || res2.Reply != "" {
		t.Fatalf("TEXT_POST_REPLAY_NOT_SILENT %+v", res2)
	}
	if r.deliveryCount() != 1 {
		t.Fatalf("TEXT_POST_REPLAY_REDISPATCH %d", r.deliveryCount())
	}
}

func TestFeishuPostGroupRefused(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_post_grp", postContent("look", "img_g"))
	msg.ChatType = model.ChatGroup
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuPostRefuseGroup {
		t.Fatalf("GROUP_POST_REFUSE %+v", res)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatal("GROUP_POST_DOWNLOADED")
	}
}

func TestFeishuPostControlCommandRefused(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_post_cmd", `{"content":[[{"tag":"text","text":"#在线"},{"tag":"img","image_key":"img_c"}]]}`)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuPostRefuseCommand {
		t.Fatalf("COMMAND_POST_REFUSE %+v", res)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatal("COMMAND_POST_DOWNLOADED")
	}
	if b := r.binding("om_post_cmd", ""); b != nil {
		t.Fatal("COMMAND_POST_BOUND")
	}
	msg2 := r.postMsg("om_post_cmd2", `{"content":[[{"tag":"text","text":"#清单"},{"tag":"img","image_key":"img_c2"}]]}`)
	res2 := r.dispatch(msg2)
	if !res2.Matched || res2.Reply != feishuPostRefuseCommand {
		t.Fatalf("ROSTER_COMMAND_POST_REFUSE %+v", res2)
	}
	if b := r.binding("om_post_cmd2", ""); b != nil {
		t.Fatal("ROSTER_COMMAND_POST_BOUND")
	}
}

func TestFeishuPostOverCapPartial(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	var nodes []string
	nodes = append(nodes, `{"tag":"text","text":"look"}`)
	for i := 1; i <= 5; i++ {
		nodes = append(nodes, `{"tag":"img","image_key":"img_oc` + string(rune('0'+i)) + `"}`)
	}
	content := `{"content":[[` + strings.Join(nodes, ",") + `]]}`
	msg := r.postMsg("om_post_oc", content)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("OC_POST_ACCEPT %+v", res)
	}
	cur := r.waitState("om_post_oc", "", "dispatched")
	payload, err := inboundimage.ParseParts(cur.PartsJSON)
	if err != nil || len(payload.Parts) != 5 {
		t.Fatalf("OC_PARTS %+v err=%v", payload, err)
	}
	if payload.Parts[4].Status != inboundimage.PartFailed || payload.Parts[4].Reason != inboundimage.ReasonOverCap {
		t.Fatalf("OC_FIFTH_NOT_OVERCAP %+v", payload.Parts[4])
	}
	ds := r.deliveriesFor("om_post_oc")
	if len(ds) != 1 || !strings.Contains(deliveryEnv(t, ds[0]).Body, "超出每条4张图片限制") {
		t.Fatalf("OC_BODY %d %q", len(ds), deliveryEnv(t, ds[0]).Body)
	}
}

func TestFeishuPostFlagOffZeroChange(t *testing.T) {
	r := imgFixture(t)
	// post flag stays off; image flag on (fixture default)
	msg := r.postMsg("om_post_off", postContent("look", "img_off"))
	res := r.dispatch(msg)
	// R2 F-FIS2-03 row 9: pin the literal refusal bytes, not only the constant.
	if !res.Matched || res.Reply != "请私聊发送单张 PNG/JPEG 图片" {
		t.Fatalf("FLAG_OFF_POST_REFUSE %+v", res)
	}
	if b := r.binding("om_post_off", ""); b != nil {
		t.Fatal("FLAG_OFF_POST_BOUND")
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatal("FLAG_OFF_POST_DOWNLOADED")
	}
}

func TestFeishuPostV1SeatTextPreserved(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(false) // v1 only
	msg := r.postMsg("om_post_v1", postContent("look", "img_v1"))
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("V1_POST_ACCEPT %+v", res)
	}
	r.waitState("om_post_v1", "", "dispatched")
	ds := r.deliveriesFor("om_post_v1")
	if len(ds) != 1 {
		t.Fatalf("V1_POST_DISPATCH %d", len(ds))
	}
	if !strings.Contains(deliveryEnv(t, ds[0]).Body, "look") {
		t.Fatalf("V1_TEXT_LOST %q", deliveryEnv(t, ds[0]).Body)
	}
	if !strings.Contains(deliveryEnv(t, ds[0]).Body, "该席位驱动不支持图片输入") {
		t.Fatalf("V1_UNSUPPORTED_PLACEHOLDER_MISSING %q", deliveryEnv(t, ds[0]).Body)
	}
	if strings.Contains(deliveryEnv(t, ds[0]).Body, "随本条输入提供") {
		t.Fatalf("V1_SUCCESS_CLAIM_LEAKED %q", deliveryEnv(t, ds[0]).Body)
	}
}

func TestFeishuPostAllImagesFailedNoText(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	r.mu.Lock()
	r.serveCode = http.StatusForbidden
	r.mu.Unlock()
	msg := r.postMsg("om_post_fail", `{"content":[[{"tag":"img","image_key":"img_f"}]]}`)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("FAIL_POST_ACCEPT %+v", res)
	}
	r.waitState("om_post_fail", "", "failed")
	if len(r.deliveriesFor("om_post_fail")) != 0 {
		t.Fatal("FAIL_POST_DISPATCHED")
	}
	if len(r.noticeTexts()) == 0 {
		t.Fatal("FAIL_POST_NO_NOTICE")
	}
}

func TestFeishuPostReplaySwappedContentFirstWins(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_post_swap", postContent("look", "img_s"))
	r.dispatch(msg)
	r.waitState("om_post_swap", "", "dispatched")
	// same message_id, different content replay → ignored, no second dispatch
	msg2 := r.postMsg("om_post_swap", postContent("different", "img_s2"))
	res := r.dispatch(msg2)
	if !res.Matched || res.Reply != "" {
		t.Fatalf("SWAP_REPLAY_NOT_SILENT %+v", res)
	}
	if len(r.deliveriesFor("om_post_swap")) != 1 {
		t.Fatal("SWAP_REPLAY_REDISPATCH")
	}
	_ = time.Second
}

// K8 business assertion: a post without a valid account proof is refused at
// the identity gate with zero resource queries and zero binding writes.
func TestFeishuPostProofGateRefused(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_post_noproof", postContent("look", "img_np"))
	msg.FeishuAccount = nil
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageRefuseIdentity {
		t.Fatalf("POST_PROOF_GATE_NOT_ENFORCED %+v", res)
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatal("POST_PROOF_GATE_DOWNLOADED")
	}
	if b := r.binding("om_post_noproof", ""); b != nil {
		t.Fatal("POST_PROOF_GATE_BOUND")
	}
}

// K11 business assertion: a reply-channel post is never intercepted by the
// post path; the baseline reply/text hard gates keep their behavior.
func TestFeishuPostReplyChannelPassthrough(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	msg := r.postMsg("om_post_reply", postContent("look", "img_rp"))
	msg.FeishuReply = &model.FeishuReplyMetadata{
		Authenticated: true, ParentID: "om_parent", MessageID: "om_post_reply",
		MessageType: "post", Tenant: "tenant", AppID: "app",
	}
	res := r.dispatch(msg)
	if res.Reply == feishuImageAcceptAck || res.Reply == feishuPostRefuseGroup || res.Reply == feishuPostRefuseCommand {
		t.Fatalf("POST_REPLY_INTERCEPTED %+v", res)
	}
	if b := r.binding("om_post_reply", ""); b != nil {
		t.Fatal("POST_REPLY_BOUND")
	}
	if len(r.downloadPaths()) != 0 {
		t.Fatal("POST_REPLY_DOWNLOADED")
	}
}

// K13 business assertion: the same image_key at two positions downloads once
// but keeps both positions and both byte-budget counts.
func TestFeishuPostSharedKeySingleDownload(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	content := `{"content":[[{"tag":"text","text":"look"},{"tag":"img","image_key":"img_dup"},{"tag":"img","image_key":"img_dup"}]]}`
	msg := r.postMsg("om_post_dup", content)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("DUP_POST_ACCEPT %+v", res)
	}
	cur := r.waitState("om_post_dup", "", "dispatched")
	payload, err := inboundimage.ParseParts(cur.PartsJSON)
	if err != nil || len(payload.Parts) != 2 {
		t.Fatalf("DUP_PARTS %+v err=%v", payload, err)
	}
	if payload.Parts[0].Status != inboundimage.PartStored || payload.Parts[1].Status != inboundimage.PartStored {
		t.Fatalf("DUP_PARTS_NOT_STORED %+v", payload.Parts)
	}
	if payload.Parts[0].AssetSHA != payload.Parts[1].AssetSHA {
		t.Fatal("DUP_PARTS_DIFFERENT_ASSETS")
	}
	if len(r.downloadPaths()) != 1 {
		t.Fatalf("DUP_DOWNLOAD_COUNT got=%d want=1", len(r.downloadPaths()))
	}
	body := deliveryEnv(t, r.deliveriesFor("om_post_dup")[0]).Body
	if !strings.Contains(body, "[飞书图片1，") || !strings.Contains(body, "[飞书图片2，") {
		t.Fatalf("DUP_BODY_POSITIONS %q", body)
	}
}

// FIS2-S007 / K5 business assertion: one part download fails, the text and the
// other image still dispatch once; the failed position carries an honest
// placeholder and the sender gets one consolidated notice naming it.
func TestFeishuPostPartialDownloadFailureKeepsText(t *testing.T) {
	r := imgFixture(t)
	r.enablePost(true)
	r.mu.Lock()
	r.keyCodes = map[string]int{"img_bad": http.StatusForbidden}
	r.mu.Unlock()
	content := `{"content":[[{"tag":"text","text":"look"},{"tag":"img","image_key":"img_ok"},{"tag":"img","image_key":"img_bad"}]]}`
	msg := r.postMsg("om_post_partial", content)
	res := r.dispatch(msg)
	if !res.Matched || res.Reply != feishuImageAcceptAck {
		t.Fatalf("PARTIAL_POST_ACCEPT %+v", res)
	}
	cur := r.waitState("om_post_partial", "", "dispatched")
	payload, err := inboundimage.ParseParts(cur.PartsJSON)
	if err != nil || len(payload.Parts) != 2 {
		t.Fatalf("PARTIAL_PARTS %+v err=%v", payload, err)
	}
	if payload.Parts[0].Status != inboundimage.PartStored {
		t.Fatalf("PARTIAL_FIRST_NOT_STORED %+v", payload.Parts[0])
	}
	if payload.Parts[1].Status != inboundimage.PartFailed || payload.Parts[1].Reason != inboundimage.ReasonForbidden {
		t.Fatalf("PARTIAL_SECOND_NOT_FORBIDDEN %+v", payload.Parts[1])
	}
	ds := r.deliveriesFor("om_post_partial")
	if len(ds) != 1 {
		t.Fatalf("PARTIAL_DISPATCH_ONCE got=%d", len(ds))
	}
	body := deliveryEnv(t, ds[0]).Body
	if !strings.Contains(body, "look") || !strings.Contains(body, "[飞书图片1，") {
		t.Fatalf("PARTIAL_TEXT_OR_IMAGE_LOST %q", body)
	}
	if !strings.Contains(body, "[飞书图片2未提供：") || strings.Contains(body, "[飞书图片2，") {
		t.Fatalf("PARTIAL_FAILED_PLACEHOLDER_MISSING %q", body)
	}
	notices := r.noticeTexts()
	if len(notices) != 1 || !strings.Contains(notices[0], "第2张") {
		t.Fatalf("PARTIAL_CONSOLIDATED_NOTICE %+v", notices)
	}
}
