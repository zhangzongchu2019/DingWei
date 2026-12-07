package m8

import (
	"context"
	"encoding/base64"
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
	client := hub.sessionClients[keyID]["agentalpha167"]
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
		V: inboundimage.ManifestVersion, BotChannelID: "devplatform", AppID: "cli_FFK",
		Tenant: "tenant1", SenderOpenID: "ou_FAKE4", MessageID: "om_FFFG",
		ContentSHA: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		ImageKey:   "img_key1", AssetSHA: receipt.SHA, Media: receipt.Media,
		Width: receipt.Width, Height: receipt.Height, Size: receipt.Size,
	}
	now := r.now
	b := identity.MediaBinding{
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_FFFG",
		ImageKey: "img_key1", Tenant: "tenant1", SenderOpenID: "ou_FAKE4", AppID: "cli_FFK",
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
		ID: deliveryID, KeyID: keyID, SessionName: "agentalpha167", State: "queued", SourceMessageID: "om_FFFG",
	}); err != nil {
		t.Fatal(err)
	}
	b.ManifestSHA, b.AssetSHA, b.FileID = asset.ManifestSHA, asset.AssetSHA, asset.FileID
	b.ManifestJSON, b.State, b.DeliveryID = asset.ManifestJSON, "dispatched", deliveryID
	b.Media, b.Width, b.Height, b.Size = asset.Media, asset.Width, asset.Height, asset.Size
	return &transportRig{rig: r, client: client, deliveryID: deliveryID, binding: b, png: png}
}

func chunkRequest(deliveryID, manifestSHA, assetID string, offset int64) model.Envelope {
	return model.Envelope{From: "agentalpha167#u_zzc", Meta: map[string]any{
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
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_FFFA",
		ImageKey: "img_key2", Tenant: "tenant1", SenderOpenID: "ou_FAKE4", AppID: "cli_FFK",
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
		ID: foreignDelivery, KeyID: AgentKeyID("zzc"), SessionName: "anotherseat", State: "queued", SourceMessageID: "om_FFFA",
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
	return model.Envelope{From: "agentalpha167#u_zzc", Meta: map[string]any{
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
	if got[0].subject != "ou_FAKE4" || got[0].issuer != "devplatform" {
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
		ID: identity.ContactRandom(), BotChannelID: "devplatform", MessageID: "om_FFFA",
		ImageKey: "img_key2", Tenant: "tenant1", SenderOpenID: "ou_FAKE4", AppID: "cli_FFK",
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
		ID: foreignDelivery, KeyID: AgentKeyID("zzc"), SessionName: "anotherseat", State: "queued", SourceMessageID: "om_FFFA",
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
