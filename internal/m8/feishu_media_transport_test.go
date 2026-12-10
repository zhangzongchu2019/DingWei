package m8

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// transportRig binds a dispatched media binding to a durable delivery targeting
// the fixture's authenticated session, then drives chunk requests directly.
type transportRig struct {
	rig        *imgRig
	client     *sessionClient
	deliveryID string
	binding    identity.MediaBinding
	png        []byte
}

func newTransportRig(t *testing.T) *transportRig {
	t.Helper()
	r := imgFixture(t)
	hub := r.e.hub
	keyID := AgentKeyID("zzc")
	hub.mu.Lock()
	client := hub.sessionClients[keyID]["opus50ts"]
	hub.mu.Unlock()
	if client == nil {
		t.Fatal("fixture session client missing")
	}
	client.stateMu.Lock()
	client.feishuImageInputV1 = true
	client.stateMu.Unlock()

	png := imgPNG(t, 64, 48)
	issuer := hub.fileIssuer.(*HTTPFileTicketIssuer)
	receipt, err := issuer.PutFeishuMedia(context.Background(), "tenant1", png)
	if err != nil {
		t.Fatal(err)
	}
	manifest := inboundimage.Manifest{
		V: inboundimage.ManifestVersion, BotChannelID: "devplatform", AppID: "cli_app",
		Tenant: "tenant1", SenderOpenID: "ou_alice", MessageID: "om_msg1",
		ContentSHA: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		ImageKey:  "img_key1", AssetSHA: receipt.SHA, Media: receipt.Media,
		Width: receipt.Width, Height: receipt.Height, Size: receipt.Size,
	}
	now := r.now
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_msg1",
		ImageKey: "img_key1", Tenant: "tenant1", SenderOpenID: "ou_alice", AppID: "cli_app",
		ContentSHA: manifest.ContentSHA, Expires: now.Add(7 * 24 * time.Hour),
	}
	if _, err := r.s.AcceptMediaBinding(context.Background(), b, now); err != nil {
		t.Fatal(err)
	}
	asset := identity.MediaAsset{
		ManifestSHA: manifest.SHA(), AssetSHA: receipt.SHA, FileID: receipt.FileID,
		Media: receipt.Media, Width: receipt.Width, Height: receipt.Height, Size: receipt.Size,
		ManifestJSON: string(manifest.CanonicalJSON()),
	}
	if err := r.s.CompleteMediaBinding(context.Background(), b.ID, asset, now); err != nil {
		t.Fatal(err)
	}
	deliveryID := deliveryIDPrefix + "feedface00112233feedface00112233"
	if err := r.s.MarkMediaDispatched(context.Background(), b.ID, deliveryID, now); err != nil {
		t.Fatal(err)
	}
	if err := r.repo.EnqueueSessionDelivery(context.Background(), model.SessionDelivery{
		ID: deliveryID, KeyID: keyID, SessionName: "opus50ts", State: "queued", SourceMessageID: "om_msg1",
	}); err != nil {
		t.Fatal(err)
	}
	b.ManifestSHA, b.AssetSHA, b.FileID = asset.ManifestSHA, asset.AssetSHA, asset.FileID
	b.ManifestJSON, b.State, b.DeliveryID = asset.ManifestJSON, "dispatched", deliveryID
	b.Media, b.Width, b.Height, b.Size = asset.Media, asset.Width, asset.Height, asset.Size
	return &transportRig{rig: r, client: client, deliveryID: deliveryID, binding: b, png: png}
}

func chunkRequest(deliveryID, manifestSHA, assetID string, offset int64) model.Envelope {
	return model.Envelope{From: "opus50ts#u_zzc", Meta: map[string]any{
		"type": model.MetaTypeFeishuMediaChunkRequest, "request_id": "req1",
		"delivery_id": deliveryID, "manifest_sha": manifestSHA, "asset_id": assetID,
		"offset": offset, "no_mirror": true,
	}}
}

func TestFeishuMediaChunkHappyPath(t *testing.T) {
	tr := newTransportRig(t)
	resp := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tr.binding.AssetSHA, 0))
	if !metaBool(resp.Meta, "ok") {
		t.Fatalf("MEDIA_CHUNK_NOT_OK error=%v", resp.Meta["error"])
	}
	data, err := base64.StdEncoding.DecodeString(metaString(resp.Meta, "data"))
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(data)) != tr.binding.Size || assetSHAHex(data) != tr.binding.AssetSHA {
		t.Fatalf("MEDIA_CHUNK_BYTES_MISMATCH got=%d want=%d", len(data), tr.binding.Size)
	}
	if metaString(resp.Meta, "delivery_id") != tr.deliveryID {
		t.Fatal("MEDIA_CHUNK_DELIVERY_NOT_BOUND")
	}
}

// K4 business assertion: a chunk request whose manifest/delivery binding does
// not match the durable binding must be refused (no cross-message assembly).
func TestFeishuMediaChunkForeignBindingRefused(t *testing.T) {
	tr := newTransportRig(t)
	foreignManifest := "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
	resp := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
		chunkRequest(tr.deliveryID, foreignManifest, tr.binding.AssetSHA, 0))
	if metaBool(resp.Meta, "ok") || metaString(resp.Meta, "error") != "not_authorized" {
		t.Fatalf("MEDIA_CHUNK_FOREIGN_MANIFEST_NOT_REFUSED ok=%v error=%v", metaBool(resp.Meta, "ok"), resp.Meta["error"])
	}
	// A delivery unknown to the binding store is refused too.
	resp2 := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
		chunkRequest(deliveryIDPrefix+"00000000000000000000000000000000", tr.binding.ManifestSHA, tr.binding.AssetSHA, 0))
	if metaBool(resp2.Meta, "ok") {
		t.Fatal("MEDIA_CHUNK_UNKNOWN_DELIVERY_NOT_REFUSED")
	}
}

// K5 business assertion: once the live delivery target no longer matches this
// connection (revoked / re-targeted), the chunk must be refused even though the
// durable binding still says dispatched.
func TestFeishuMediaChunkRevokedTargetRefused(t *testing.T) {
	tr := newTransportRig(t)
	// A second binding dispatched to a delivery targeting a DIFFERENT seat: the
	// live target no longer matches this connection, so chunks must be refused
	// even though the durable binding says dispatched.
	foreignDelivery := deliveryIDPrefix + "00ff00ff00ff00ff00ff00ff00ff00ff"
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_msg2",
		ImageKey: "img_key2", Tenant: "tenant1", SenderOpenID: "ou_alice", AppID: "cli_app",
		ContentSHA: tr.binding.ContentSHA, Expires: tr.rig.now.Add(7 * 24 * time.Hour),
	}
	if _, err := tr.rig.s.AcceptMediaBinding(context.Background(), b, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	asset := identity.MediaAsset{
		ManifestSHA: tr.binding.ManifestSHA, AssetSHA: tr.binding.AssetSHA, FileID: tr.binding.FileID,
		Media: tr.binding.Media, Width: tr.binding.Width, Height: tr.binding.Height, Size: tr.binding.Size,
		ManifestJSON: tr.binding.ManifestJSON,
	}
	if err := tr.rig.s.CompleteMediaBinding(context.Background(), b.ID, asset, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	if err := tr.rig.s.MarkMediaDispatched(context.Background(), b.ID, foreignDelivery, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	if err := tr.rig.repo.EnqueueSessionDelivery(context.Background(), model.SessionDelivery{
		ID: foreignDelivery, KeyID: AgentKeyID("zzc"), SessionName: "anotherseat", State: "queued", SourceMessageID: "om_msg2",
	}); err != nil {
		t.Fatal(err)
	}
	resp := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
		chunkRequest(foreignDelivery, tr.binding.ManifestSHA, tr.binding.AssetSHA, 0))
	if metaBool(resp.Meta, "ok") || metaString(resp.Meta, "error") != "not_authorized" {
		t.Fatalf("MEDIA_CHUNK_REVOKED_TARGET_NOT_REFUSED ok=%v error=%v", metaBool(resp.Meta, "ok"), resp.Meta["error"])
	}
}

func TestFeishuMediaChunkCapabilityRequired(t *testing.T) {
	tr := newTransportRig(t)
	tr.client.stateMu.Lock()
	tr.client.feishuImageInputV1 = false
	tr.client.stateMu.Unlock()
	resp := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tr.binding.AssetSHA, 0))
	if metaBool(resp.Meta, "ok") || metaString(resp.Meta, "error") != "capability_required" {
		t.Fatalf("MEDIA_CHUNK_CAPABILITY_NOT_ENFORCED error=%v", resp.Meta["error"])
	}
}

func assetSHAHex(b []byte) string {
	return inboundimage.AssetSHA(b)
}

func failedReport(deliveryID, manifestSHA, reason string) model.Envelope {
	return model.Envelope{From: "opus50ts#u_zzc", Meta: map[string]any{
		"type": model.MetaTypeFeishuMediaFailed, "delivery_id": deliveryID,
		"manifest_sha": manifestSHA, "reason": reason, "no_mirror": true, "system": true,
	}}
}

func (tr *transportRig) failedNotices() []imgNotice {
	var got []imgNotice
	for _, n := range tr.rig.notices {
		if n.text == feishuImageFailedNotice {
			got = append(got, n)
		}
	}
	return got
}

// B3 business assertion: an honest helper failure report on a dispatched
// binding reaches the sender as the standard notice; the notice identity is
// binding-derived so a repeat report can never duplicate the platform notice.
func TestFeishuMediaFailedNoticeDeterministic(t *testing.T) {
	tr := newTransportRig(t)
	hub := tr.rig.e.hub
	ctx := context.Background()
	if !hub.handleFeishuMediaFailed(ctx, tr.client, failedReport(tr.deliveryID, tr.binding.ManifestSHA, "fetch_failed")) {
		t.Fatal("MEDIA_FAILED_NOT_CONSUMED")
	}
	got := tr.failedNotices()
	if len(got) != 1 {
		t.Fatalf("MEDIA_FAILED_NOTICE_COUNT got=%d want=1", len(got))
	}
	if got[0].subject != "ou_alice" || got[0].issuer != "devplatform" {
		t.Fatalf("MEDIA_FAILED_NOTICE_TARGET issuer=%s subject=%s", got[0].issuer, got[0].subject)
	}
	hub.handleFeishuMediaFailed(ctx, tr.client, failedReport(tr.deliveryID, tr.binding.ManifestSHA, "fetch_failed"))
	again := tr.failedNotices()
	if len(again) != 2 || again[0].id != again[1].id {
		t.Fatalf("MEDIA_FAILED_NOTICE_ID_NOT_DETERMINISTIC n=%d", len(again))
	}
}

// B3 business assertion: a report whose live delivery target is a different
// seat must not notify (connection-derived reauthorization, same as chunks).
func TestFeishuMediaFailedForeignTargetRefused(t *testing.T) {
	tr := newTransportRig(t)
	foreignDelivery := deliveryIDPrefix + "00ff00ff00ff00ff00ff00ff00ff00ff"
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_msg2",
		ImageKey: "img_key2", Tenant: "tenant1", SenderOpenID: "ou_alice", AppID: "cli_app",
		ContentSHA: tr.binding.ContentSHA, Expires: tr.rig.now.Add(7 * 24 * time.Hour),
	}
	if _, err := tr.rig.s.AcceptMediaBinding(context.Background(), b, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	asset := identity.MediaAsset{
		ManifestSHA: tr.binding.ManifestSHA, AssetSHA: tr.binding.AssetSHA, FileID: tr.binding.FileID,
		Media: tr.binding.Media, Width: tr.binding.Width, Height: tr.binding.Height, Size: tr.binding.Size,
		ManifestJSON: tr.binding.ManifestJSON,
	}
	if err := tr.rig.s.CompleteMediaBinding(context.Background(), b.ID, asset, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	if err := tr.rig.s.MarkMediaDispatched(context.Background(), b.ID, foreignDelivery, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	if err := tr.rig.repo.EnqueueSessionDelivery(context.Background(), model.SessionDelivery{
		ID: foreignDelivery, KeyID: AgentKeyID("zzc"), SessionName: "anotherseat", State: "queued", SourceMessageID: "om_msg2",
	}); err != nil {
		t.Fatal(err)
	}
	tr.rig.e.hub.handleFeishuMediaFailed(context.Background(), tr.client,
		failedReport(foreignDelivery, tr.binding.ManifestSHA, "fetch_failed"))
	if got := tr.failedNotices(); len(got) != 0 {
		t.Fatalf("MEDIA_FAILED_FOREIGN_TARGET_NOTIFIED n=%d", len(got))
	}
}

// B3 business assertion: unknown delivery, wrong manifest, out-of-set reason
// and a non-negotiated connection are all dropped without a sender notice.
func TestFeishuMediaFailedInvalidReportsDropped(t *testing.T) {
	tr := newTransportRig(t)
	hub := tr.rig.e.hub
	ctx := context.Background()
	hub.handleFeishuMediaFailed(ctx, tr.client, failedReport(deliveryIDPrefix+"00000000000000000000000000000000", tr.binding.ManifestSHA, "fetch_failed"))
	hub.handleFeishuMediaFailed(ctx, tr.client, failedReport(tr.deliveryID, "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", "fetch_failed"))
	hub.handleFeishuMediaFailed(ctx, tr.client, failedReport(tr.deliveryID, tr.binding.ManifestSHA, "whatever"))
	tr.client.stateMu.Lock()
	tr.client.feishuImageInputV1 = false
	tr.client.stateMu.Unlock()
	hub.handleFeishuMediaFailed(ctx, tr.client, failedReport(tr.deliveryID, tr.binding.ManifestSHA, "expired"))
	if got := tr.failedNotices(); len(got) != 0 {
		t.Fatalf("MEDIA_FAILED_INVALID_REPORT_NOTIFIED n=%d", len(got))
	}
}

// postTransportRig is a dispatched post binding with two stored parts and one
// failed part, bound to the fixture's authenticated v2 session.
type postTransportRig struct {
	rig        *imgRig
	client     *sessionClient
	deliveryID string
	binding    identity.MediaBinding
	png1, png2 []byte
	sha1, sha2 string
}

func newPostTransportRig(t *testing.T) *postTransportRig {
	t.Helper()
	r := imgFixture(t)
	hub := r.e.hub
	keyID := AgentKeyID("zzc")
	hub.mu.Lock()
	client := hub.sessionClients[keyID]["opus50ts"]
	hub.mu.Unlock()
	if client == nil {
		t.Fatal("fixture session client missing")
	}
	client.stateMu.Lock()
	client.feishuImageInputV2 = true
	client.stateMu.Unlock()
	ctx := context.Background()
	png1, png2 := imgPNG(t, 64, 48), imgPNG(t, 32, 32)
	issuer := hub.fileIssuer.(*HTTPFileTicketIssuer)
	r1, err := issuer.PutFeishuMedia(ctx, "tenant1", png1)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := issuer.PutFeishuMedia(ctx, "tenant1", png2)
	if err != nil {
		t.Fatal(err)
	}
	parts := []inboundimage.ManifestPart{
		{Position: 1, ImageKey: "img_k1", Status: inboundimage.PartStored, AssetSHA: r1.SHA, FileID: r1.FileID, Media: r1.Media, Width: r1.Width, Height: r1.Height, Size: r1.Size},
		{Position: 2, ImageKey: "img_k2", Status: inboundimage.PartStored, AssetSHA: r2.SHA, FileID: r2.FileID, Media: r2.Media, Width: r2.Width, Height: r2.Height, Size: r2.Size},
		{Position: 3, ImageKey: "img_k3", Status: inboundimage.PartFailed, Reason: inboundimage.ReasonForbidden},
	}
	manifest := inboundimage.ManifestV2{
		V: inboundimage.ManifestVersionV2, BotChannelID: "devplatform", AppID: "cli_app",
		Tenant: "tenant1", SenderOpenID: "ou_alice", MessageID: "om_post1", EventID: "",
		ContentSHA: strings.Repeat("0", 64), TextSHA: inboundimage.TextSHA("look"),
		Source: "content_v2", Locale: "zh_cn", Parts: parts,
	}
	now := r.now
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_post1",
		ImageKey: "", Kind: "post", TextContent: "look 〔img:1〕 〔img:2〕 〔img:3〕",
		PartsJSON: `{"source":"content_v2","locale":"zh_cn","parts":[{"position":1,"image_key":"img_k1","status":"pending"},{"position":2,"image_key":"img_k2","status":"pending"},{"position":3,"image_key":"img_k3","status":"pending"}]}`,
		Tenant: "tenant1", SenderOpenID: "ou_alice", AppID: "cli_app",
		ContentSHA: manifest.ContentSHA, Expires: now.Add(7 * 24 * time.Hour),
	}
	if _, err := r.s.AcceptMediaBinding(ctx, b, now); err != nil {
		t.Fatal(err)
	}
	asset := identity.MediaAsset{
		Kind: "post", ManifestSHA: manifest.SHA(), Size: r1.Size + r2.Size,
		ManifestJSON: string(manifest.CanonicalJSON()),
		PartsJSON:    inboundimage.PartsJSON(inboundimage.PostParts{Source: "content_v2", Locale: "zh_cn", Parts: parts}),
	}
	if err := r.s.CompleteMediaBinding(ctx, b.ID, asset, now); err != nil {
		t.Fatal(err)
	}
	deliveryID := deliveryIDPrefix + "feedface00112233feedface00112234"
	if err := r.s.MarkMediaDispatched(ctx, b.ID, deliveryID, now); err != nil {
		t.Fatal(err)
	}
	if err := r.repo.EnqueueSessionDelivery(ctx, model.SessionDelivery{
		ID: deliveryID, KeyID: keyID, SessionName: "opus50ts", State: "queued", SourceMessageID: "om_post1",
	}); err != nil {
		t.Fatal(err)
	}
	b.ManifestSHA, b.PartsJSON, b.ManifestJSON = asset.ManifestSHA, asset.PartsJSON, asset.ManifestJSON
	b.State, b.DeliveryID, b.Size = "dispatched", deliveryID, asset.Size
	return &postTransportRig{rig: r, client: client, deliveryID: deliveryID, binding: b, png1: png1, png2: png2, sha1: r1.SHA, sha2: r2.SHA}
}

// T-03: each stored part serves exactly its own bytes via its own file_id.
func TestFeishuPostChunkPerPartServesOwnBytes(t *testing.T) {
	tr := newPostTransportRig(t)
	for _, tc := range []struct {
		sha  string
		want []byte
	}{{tr.sha1, tr.png1}, {tr.sha2, tr.png2}} {
		resp := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
			chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tc.sha, 0))
		if !metaBool(resp.Meta, "ok") {
			t.Fatalf("POST_CHUNK_PART_NOT_OK error=%v", resp.Meta["error"])
		}
		data, err := base64.StdEncoding.DecodeString(metaString(resp.Meta, "data"))
		if err != nil {
			t.Fatal(err)
		}
		if assetSHAHex(data) != assetSHAHex(tc.want) || int64(len(data)) != int64(len(tc.want)) {
			t.Fatal("POST_CHUNK_PART_BYTES_MISMATCH")
		}
	}
}

// K7 business assertion: an asset_id outside this binding's stored parts is
// refused — cross-part, cross-message and cross-tenant reads never assemble.
func TestFeishuPostChunkCrossBindingAssetRefused(t *testing.T) {
	tr := newPostTransportRig(t)
	ctx := context.Background()
	png3 := imgPNG(t, 24, 24)
	issuer := tr.rig.e.hub.fileIssuer.(*HTTPFileTicketIssuer)
	r3, err := issuer.PutFeishuMedia(ctx, "tenant2", png3)
	if err != nil {
		t.Fatal(err)
	}
	foreignParts := []inboundimage.ManifestPart{{Position: 1, ImageKey: "img_k9", Status: inboundimage.PartStored,
		AssetSHA: r3.SHA, FileID: r3.FileID, Media: r3.Media, Width: r3.Width, Height: r3.Height, Size: r3.Size}}
	foreignManifest := inboundimage.ManifestV2{
		V: inboundimage.ManifestVersionV2, BotChannelID: "devplatform", AppID: "cli_app",
		Tenant: "tenant2", SenderOpenID: "ou_alice", MessageID: "om_post2",
		ContentSHA: strings.Repeat("1", 64), TextSHA: inboundimage.TextSHA("other"),
		Source: "content_v2", Parts: foreignParts,
	}
	b2 := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_post2",
		ImageKey: "", Kind: "post", TextContent: "other 〔img:1〕",
		PartsJSON: `{"source":"content_v2","locale":"","parts":[{"position":1,"image_key":"img_k9","status":"pending"}]}`,
		Tenant: "tenant2", SenderOpenID: "ou_alice", AppID: "cli_app",
		ContentSHA: foreignManifest.ContentSHA, Expires: tr.rig.now.Add(7 * 24 * time.Hour),
	}
	if _, err := tr.rig.s.AcceptMediaBinding(ctx, b2, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	asset2 := identity.MediaAsset{Kind: "post", ManifestSHA: foreignManifest.SHA(), Size: r3.Size,
		ManifestJSON: string(foreignManifest.CanonicalJSON()),
		PartsJSON:    inboundimage.PartsJSON(inboundimage.PostParts{Source: "content_v2", Parts: foreignParts})}
	if err := tr.rig.s.CompleteMediaBinding(ctx, b2.ID, asset2, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	delivery2 := deliveryIDPrefix + "feedface00112233feedface00112235"
	if err := tr.rig.s.MarkMediaDispatched(ctx, b2.ID, delivery2, tr.rig.now); err != nil {
		t.Fatal(err)
	}
	if err := tr.rig.repo.EnqueueSessionDelivery(ctx, model.SessionDelivery{
		ID: delivery2, KeyID: AgentKeyID("zzc"), SessionName: "opus50ts", State: "queued", SourceMessageID: "om_post2",
	}); err != nil {
		t.Fatal(err)
	}
	// The foreign (cross-tenant) asset requested under this binding: refused.
	resp := tr.rig.e.hub.feishuMediaChunkResponse(ctx, tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, r3.SHA, 0))
	if metaBool(resp.Meta, "ok") || metaString(resp.Meta, "error") != "not_authorized" {
		t.Fatalf("POST_CHUNK_CROSS_PART_NOT_REFUSED ok=%v error=%v", metaBool(resp.Meta, "ok"), resp.Meta["error"])
	}
	// An opaque asset that matches no stored part (failed position 3): refused.
	resp2 := tr.rig.e.hub.feishuMediaChunkResponse(ctx, tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, strings.Repeat("9", 64), 0))
	if metaBool(resp2.Meta, "ok") || metaString(resp2.Meta, "error") != "not_authorized" {
		t.Fatal("POST_CHUNK_UNSTORED_ASSET_NOT_REFUSED")
	}
	// The foreign manifest under this delivery: refused (no cross-message mix).
	resp3 := tr.rig.e.hub.feishuMediaChunkResponse(ctx, tr.client,
		chunkRequest(tr.deliveryID, foreignManifest.SHA(), tr.sha1, 0))
	if metaBool(resp3.Meta, "ok") || metaString(resp3.Meta, "error") != "not_authorized" {
		t.Fatal("POST_CHUNK_FOREIGN_MANIFEST_NOT_REFUSED")
	}
}

// D-5: a v2-only seat (no v1) still passes the chunk capability gate.
func TestFeishuPostChunkV2CapabilityAlone(t *testing.T) {
	tr := newPostTransportRig(t)
	tr.client.stateMu.Lock()
	tr.client.feishuImageInputV1 = false
	tr.client.stateMu.Unlock()
	resp := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tr.sha1, 0))
	if !metaBool(resp.Meta, "ok") {
		t.Fatalf("POST_CHUNK_V2_CAPABILITY_REFUSED error=%v", resp.Meta["error"])
	}
	tr.client.stateMu.Lock()
	tr.client.feishuImageInputV2 = false
	tr.client.stateMu.Unlock()
	resp2 := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tr.sha1, 0))
	if metaBool(resp2.Meta, "ok") || metaString(resp2.Meta, "error") != "capability_required" {
		t.Fatal("POST_CHUNK_NO_CAPABILITY_NOT_ENFORCED")
	}
}

func failedReportParts(deliveryID, manifestSHA, reason string, parts []map[string]any) model.Envelope {
	env := failedReport(deliveryID, manifestSHA, reason)
	items := make([]any, len(parts))
	for i, part := range parts {
		items[i] = part
	}
	env.Meta["parts"] = items
	return env
}

func TestFeishuPostChunkReadRequiresV2(t *testing.T) {
	tr := newPostTransportRig(t)
	ctx := context.Background()
	hub := tr.rig.e.hub
	resp := hub.feishuMediaChunkResponse(ctx, tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tr.sha1, 0))
	if !metaBool(resp.Meta, "ok") {
		t.Fatalf("POST_CHUNK_V2_READ_REFUSED error=%v", resp.Meta["error"])
	}
	tr.client.stateMu.Lock()
	tr.client.feishuImageInputV2 = false
	tr.client.feishuImageInputV1 = true
	tr.client.stateMu.Unlock()
	resp2 := hub.feishuMediaChunkResponse(ctx, tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tr.sha1, 0))
	if metaBool(resp2.Meta, "ok") || metaString(resp2.Meta, "error") != "capability_required" {
		t.Fatalf("POST_CHUNK_V1_READ_NOT_REFUSED ok=%v error=%v", metaBool(resp2.Meta, "ok"), resp2.Meta["error"])
	}
	tr.client.stateMu.Lock()
	tr.client.feishuImageInputV1 = false
	tr.client.stateMu.Unlock()
	resp3 := hub.feishuMediaChunkResponse(ctx, tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tr.sha1, 0))
	if metaBool(resp3.Meta, "ok") || metaString(resp3.Meta, "error") != "capability_required" {
		t.Fatalf("POST_CHUNK_NO_CAP_READ_NOT_REFUSED ok=%v error=%v", metaBool(resp3.Meta, "ok"), resp3.Meta["error"])
	}
}

func TestFeishuSingleImageChunkV1ReadPreserved(t *testing.T) {
	tr := newTransportRig(t)
	tr.client.stateMu.Lock()
	v2 := tr.client.feishuImageInputV2
	tr.client.stateMu.Unlock()
	if v2 {
		t.Fatal("SINGLE_IMAGE_RIG_UNEXPECTED_V2")
	}
	resp := tr.rig.e.hub.feishuMediaChunkResponse(context.Background(), tr.client,
		chunkRequest(tr.deliveryID, tr.binding.ManifestSHA, tr.binding.AssetSHA, 0))
	if !metaBool(resp.Meta, "ok") {
		t.Fatalf("SINGLE_IMAGE_V1_READ_REFUSED error=%v", resp.Meta["error"])
	}
}

// B4 business assertion: a consolidated per-position report on a post binding
// produces one sender notice naming the failed positions; invalid detail falls
// back to the generic notice; repeats keep the deterministic notice identity.
func TestFeishuPostFailedConsolidatedNotice(t *testing.T) {
	tr := newPostTransportRig(t)
	hub := tr.rig.e.hub
	ctx := context.Background()
	report := failedReportParts(tr.deliveryID, tr.binding.ManifestSHA, "expired",
		[]map[string]any{{"position": 1, "reason": "expired"}})
	if !hub.handleFeishuMediaFailed(ctx, tr.client, report) {
		t.Fatal("POST_FAILED_NOT_CONSUMED")
	}
	if len(tr.rig.notices) != 1 {
		t.Fatalf("POST_FAILED_NOTICE_COUNT got=%d want=1", len(tr.rig.notices))
	}
	want := feishuPostConsolidatedNotice([]inboundimage.ManifestPart{{Position: 1, Status: inboundimage.PartFailed, Reason: "expired"}})
	if tr.rig.notices[0].text != want || !strings.Contains(want, "第1张") {
		t.Fatalf("POST_FAILED_NOT_CONSOLIDATED text=%q", tr.rig.notices[0].text)
	}
	hub.handleFeishuMediaFailed(ctx, tr.client, report)
	if len(tr.rig.notices) != 2 || tr.rig.notices[0].id != tr.rig.notices[1].id {
		t.Fatal("POST_FAILED_NOTICE_ID_NOT_DETERMINISTIC")
	}
	// Foreign position and out-of-set reason in the detail: generic fallback.
	for _, bad := range [][]map[string]any{
		{{"position": 99, "reason": "expired"}},
		{{"position": 1, "reason": "bogus"}},
		{{"position": 3, "reason": "expired"}},
	} {
		before := len(tr.rig.notices)
		hub.handleFeishuMediaFailed(ctx, tr.client, failedReportParts(tr.deliveryID, tr.binding.ManifestSHA, "expired", bad))
		if len(tr.rig.notices) != before+1 || tr.rig.notices[before].text != feishuImageFailedNotice {
			t.Fatalf("POST_FAILED_INVALID_DETAIL_NOT_GENERIC n=%d", len(tr.rig.notices))
		}
	}
}
