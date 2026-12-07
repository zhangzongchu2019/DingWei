package m8

import (
	"context"
	"encoding/base64"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// B2 byte transport for the first-slice Feishu inbound image (S-FEISHU-IMAGE-SLICE1).
//
// The durable binding (B1) is the authority. A negotiated helper
// (feishu_image_input_v1) requests 16 KiB chunks over the authenticated WS; the
// Hub derives identity from the connection, re-authorizes every request against
// the binding and the live delivery target, and serves bytes from the private
// file service. Binary never enters canonical history or the AMR queue: only
// the metadata descriptor rides the delivery envelope, and chunk responses are
// no_mirror control frames consumed before the helper's generic mirror filter.

const (
	feishuMediaChunkBytes   = 16 * 1024
	feishuMediaMaxInflight  = 4
	feishuMediaDescriptorKey = "feishu_media"
)

type feishuMediaDescriptorContextKey struct{}

// feishuMediaDescriptor is carried through the synchronous dispatch chain so
// routeToSession can attach the asset descriptor to the durable delivery
// envelope. The canonical manifest bytes stay in the private binding; the
// wire carries only the opaque manifest digest, never identity or resource
// keys. outcome records whether the target negotiated the capability.
type feishuMediaDescriptor struct {
	ManifestSHA  string
	AssetID      string
	AssetSHA     string
	Media        string
	Width        int
	Height       int
	Size         int64
	ExpiresAt    time.Time
	outcome      feishuMediaRouteOutcome
}

type feishuMediaRouteOutcome struct {
	attached    bool
	unsupported bool
	keyID       string
	sessionName string
}

// feishuMediaTransfer is the single in-progress image per authenticated
// connection (one image at a time). It is keyed by keyID/session/connSeq so a
// reconnect never inherits another connection's bytes.
type feishuMediaTransfer struct {
	deliveryID  string
	manifestSHA string
	assetID     string
	bytes       []byte
	assetSHA    string
	media       string
	width       int
	height      int
	expires     time.Time
}

func feishuMediaConnKey(c *sessionClient) string {
	return c.keyID + "\x00" + c.sessionName + "\x00" + itoa(c.connSeq)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// attachFeishuMediaDescriptor runs inside routeToSession's reliable branch. A
// negotiated seat gets the descriptor meta; an old helper gets the unsupported
// placeholder instead, never image bytes or a misleading "provided" claim.
func (h *Hub) attachFeishuMediaDescriptor(ctx context.Context, c *sessionClient, env *model.Envelope) {
	desc, _ := ctx.Value(feishuMediaDescriptorContextKey{}).(*feishuMediaDescriptor)
	if desc == nil || c == nil {
		return
	}
	desc.outcome.keyID = c.keyID
	desc.outcome.sessionName = c.sessionName
	c.stateMu.Lock()
	negotiated := c.feishuImageInputV1
	c.stateMu.Unlock()
	if !negotiated {
		desc.outcome.unsupported = true
		env.Body = feishuImageUnsupportedPlaceholder
		return
	}
	if env.Meta == nil {
		env.Meta = map[string]any{}
	}
	env.Meta[feishuMediaDescriptorKey] = map[string]any{
		"manifest_sha":  desc.ManifestSHA,
		"asset_id":      desc.AssetID,
		"asset_sha":     desc.AssetSHA,
		"media_type":    desc.Media,
		"width":         desc.Width,
		"height":        desc.Height,
		"size":          desc.Size,
		"expires_at":    desc.ExpiresAt.UTC().Format(time.RFC3339Nano),
	}
	desc.outcome.attached = true
}

const feishuImageUnsupportedPlaceholder = "该席位尚不支持图片，请升级或发送文字说明"

func (h *Hub) handleFeishuMediaChunkRequest(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	if metaString(env.Meta, "type") != model.MetaTypeFeishuMediaChunkRequest {
		return false
	}
	response := h.feishuMediaChunkResponse(ctx, c, env)
	if c != nil && c.conn != nil {
		_ = c.write(ctx, response)
	}
	return true
}

func (h *Hub) feishuMediaChunkResponse(ctx context.Context, c *sessionClient, env model.Envelope) model.Envelope {
	requestID := metaString(env.Meta, "request_id")
	meta := map[string]any{
		"type":       model.MetaTypeFeishuMediaChunkResponse,
		"request_id": requestID,
		"ok":         false,
		"system":     true,
		"no_mirror":  true,
	}
	response := model.Envelope{ID: randomHex(16), From: sessionAddress(systemAddressName, firstNonEmpty(cKeyID(c), "unknown")), To: env.From, TS: time.Now().Unix(), Meta: meta}
	if c == nil || requestID == "" || len(requestID) > 128 {
		meta["error"] = "invalid_request"
		return response
	}
	c.stateMu.Lock()
	negotiated := c.feishuImageInputV1
	c.stateMu.Unlock()
	if !negotiated {
		meta["error"] = "capability_required"
		return response
	}
	deliveryID := metaString(env.Meta, "delivery_id")
	manifestSHA := metaString(env.Meta, "manifest_sha")
	assetID := metaString(env.Meta, "asset_id")
	offset := metaInt64(env.Meta, "offset")
	if !feishuMediaOpaqueID.MatchString(manifestSHA) || !feishuMediaOpaqueID.MatchString(assetID) ||
		deliveryID == "" || len(deliveryID) > 128 || offset < 0 {
		meta["error"] = "invalid_request"
		return response
	}
	bs := h.feishuMediaBindings()
	fc := h.feishuMediaFiles()
	if bs == nil || fc == nil {
		meta["error"] = "media_unavailable"
		return response
	}
	now := h.now().UTC()
	binding, err := bs.MediaBindingByDelivery(ctx, deliveryID)
	if err != nil || binding == nil {
		meta["error"] = "not_authorized"
		return response
	}
	// Re-authorize every chunk against the durable binding and the live target.
	if binding.State != "dispatched" || binding.DeliveryID != deliveryID ||
		binding.ManifestSHA != manifestSHA || binding.AssetSHA != assetID || !binding.Expires.After(now) {
		meta["error"] = "not_authorized"
		return response
	}
	if h.Repo != nil {
		d, e := h.Repo.GetSessionDelivery(ctx, deliveryID)
		if e != nil || d == nil || d.KeyID != c.keyID || d.SessionName != c.sessionName {
			meta["error"] = "not_authorized"
			return response
		}
	}
	if h.Identity != nil {
		if agent, active := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName); !active || agent.State != identity.AgentActive {
			meta["error"] = "not_authorized"
			return response
		}
	}
	connKey := feishuMediaConnKey(c)
	h.feishuMediaMu.Lock()
	transfer := h.feishuMediaTransfers[connKey]
	if transfer == nil || transfer.deliveryID != deliveryID || transfer.manifestSHA != manifestSHA || transfer.assetID != assetID {
		transfer = nil
	}
	h.feishuMediaMu.Unlock()
	if transfer == nil {
		b, media, e := fc.ReadFeishuMedia(ctx, binding.Tenant, binding.FileID)
		if e != nil || int64(len(b)) != binding.Size || inboundimage.AssetSHA(b) != binding.AssetSHA {
			meta["error"] = "media_integrity"
			return response
		}
		transfer = &feishuMediaTransfer{
			deliveryID: deliveryID, manifestSHA: manifestSHA, assetID: assetID,
			bytes: b, assetSHA: binding.AssetSHA, media: media,
			width: binding.Width, height: binding.Height, expires: binding.Expires,
		}
		h.feishuMediaMu.Lock()
		h.feishuMediaTransfers[connKey] = transfer
		h.feishuMediaMu.Unlock()
	}
	if !transfer.expires.After(now) {
		meta["error"] = "expired"
		return response
	}
	if offset >= int64(len(transfer.bytes)) {
		meta["error"] = "offset_out_of_range"
		return response
	}
	end := offset + feishuMediaChunkBytes
	if end > int64(len(transfer.bytes)) {
		end = int64(len(transfer.bytes))
	}
	chunk := transfer.bytes[offset:end]
	meta["ok"] = true
	meta["delivery_id"] = deliveryID
	meta["manifest_sha"] = manifestSHA
	meta["asset_id"] = assetID
	meta["offset"] = offset
	meta["data"] = base64.StdEncoding.EncodeToString(chunk)
	meta["size"] = int64(len(transfer.bytes))
	meta["asset_sha"] = transfer.assetSHA
	meta["media_type"] = transfer.media
	meta["width"] = transfer.width
	meta["height"] = transfer.height
	// The final chunk releases the single per-connection transfer slot.
	if end == int64(len(transfer.bytes)) {
		h.feishuMediaMu.Lock()
		if cur := h.feishuMediaTransfers[connKey]; cur == transfer {
			delete(h.feishuMediaTransfers, connKey)
		}
		h.feishuMediaMu.Unlock()
	}
	return response
}

// handleFeishuMediaFailed consumes the helper's closed-set report that a
// negotiated delivery could not carry the image into the model input (B3).
// The durable binding and the live delivery target are re-authorized from the
// authenticated connection; the sender then gets the standard failure notice.
// The notice identity is derived from the binding, so repeats never duplicate.
// No bytes, image_key, credentials or reusable URLs enter this path or logs.
func (h *Hub) handleFeishuMediaFailed(ctx context.Context, c *sessionClient, env model.Envelope) bool {
	if metaString(env.Meta, "type") != model.MetaTypeFeishuMediaFailed {
		return false
	}
	if c == nil {
		return true
	}
	switch metaString(env.Meta, "reason") {
	case "fetch_failed", "expired", "unsupported", "integrity":
	default:
		return true
	}
	deliveryID := metaString(env.Meta, "delivery_id")
	manifestSHA := metaString(env.Meta, "manifest_sha")
	if deliveryID == "" || len(deliveryID) > 128 || !feishuMediaOpaqueID.MatchString(manifestSHA) {
		return true
	}
	c.stateMu.Lock()
	negotiated := c.feishuImageInputV1
	c.stateMu.Unlock()
	if !negotiated {
		return true
	}
	bs := h.feishuMediaBindings()
	if bs == nil {
		return true
	}
	binding, err := bs.MediaBindingByDelivery(ctx, deliveryID)
	if err != nil || binding == nil || binding.State != "dispatched" ||
		binding.DeliveryID != deliveryID || binding.ManifestSHA != manifestSHA {
		return true
	}
	if h.Repo != nil {
		d, e := h.Repo.GetSessionDelivery(ctx, deliveryID)
		if e != nil || d == nil || d.KeyID != c.keyID || d.SessionName != c.sessionName {
			return true
		}
	}
	if h.Identity != nil {
		if agent, active := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName); !active || agent.State != identity.AgentActive {
			return true
		}
	}
	h.feishuImageNotice(ctx, *binding, feishuImageFailedNotice)
	return true
}
