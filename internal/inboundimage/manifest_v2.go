package inboundimage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// ManifestVersionV2 is the post (multi-part) media-manifest format
// (S-FEISHU-IMAGE-SLICE2 design §4.2). v1 single-image manifests are unchanged.
const ManifestVersionV2 = 2

// Part statuses and closed-set failure reasons for post parts. Reasons map to
// stable sender notices; they never carry image_key, file_id or content.
const (
	PartStored = "stored"
	PartFailed = "failed"

	ReasonOverCap       = "over_cap"
	ReasonOverBudget    = "over_budget"
	ReasonBudgetExceeded = "budget_exceeded"
	ReasonForbidden     = "forbidden"
	ReasonNotFound      = "not_found"
	ReasonBadRequest    = "bad_request"
	ReasonTooLarge      = "too_large"
	ReasonFormat        = "format"
	ReasonDimensions    = "dimensions"
	ReasonTruncated     = "truncated"
	ReasonDecode        = "decode"
	ReasonFetchFailed   = "fetch_failed"
	ReasonMismatch      = "mismatch"
	ReasonUnavailable   = "unavailable"
)

// ManifestPart is one ordered image position's terminal record. Failed parts
// carry a closed-set reason and empty asset fields; stored parts carry the
// validated asset metadata. Field order is the canonical wire order; all fields
// are always present (no omitempty) so serialization is fully deterministic.
type ManifestPart struct {
	Position int    `json:"position"`
	ImageKey string `json:"image_key"`
	Status   string `json:"status"`
	Reason   string `json:"reason"`
	AssetSHA string `json:"asset_sha"`
	FileID   string `json:"file_id"`
	Media    string `json:"media_type"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Size     int64  `json:"size"`
}

// ManifestV2 binds the original native identity, the extracted-text digest and
// the ordered terminal parts. text_sha is over the pure extracted text (image
// placeholders omitted); content_sha remains over the full original content.
type ManifestV2 struct {
	V            int            `json:"v"`
	BotChannelID string         `json:"bot_channel_id"`
	AppID        string         `json:"app_id"`
	Tenant       string         `json:"tenant"`
	SenderOpenID string         `json:"sender_open_id"`
	MessageID    string         `json:"message_id"`
	EventID      string         `json:"event_id"`
	ContentSHA   string         `json:"content_sha"`
	TextSHA      string         `json:"text_sha"`
	Source       string         `json:"source"`
	Locale       string         `json:"locale"`
	Parts        []ManifestPart `json:"parts"`
}

// CanonicalJSON serializes exactly once (declaration order, decimal integers,
// HTML escaping disabled, trailing newline trimmed), matching v1 rules.
func (m ManifestV2) CanonicalJSON() []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(m)
	return bytes.TrimRight(buf.Bytes(), "\n")
}

// SHA is the versioned MediaManifestSHA over the exact canonical bytes.
func (m ManifestV2) SHA() string {
	sum := sha256.Sum256(m.CanonicalJSON())
	return hex.EncodeToString(sum[:])
}

// TextSHA computes the hex SHA-256 of the pure extracted text.
func TextSHA(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// PostParts is the binding parts_json payload: the parse source/locale (needed
// to rebuild an identical manifest on crash recovery) plus the ordered parts.
type PostParts struct {
	Source string         `json:"source"`
	Locale string         `json:"locale"`
	Parts  []ManifestPart `json:"parts"`
}

// PartsJSON serializes the post parts payload for the binding parts_json column
// (the chunk-authorization lookup surface). Same canonical rules.
func PartsJSON(pp PostParts) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(pp)
	return string(bytes.TrimRight(buf.Bytes(), "\n"))
}

// ParseParts decodes a binding parts_json column back into the payload.
func ParseParts(raw string) (PostParts, error) {
	var pp PostParts
	if err := json.Unmarshal([]byte(raw), &pp); err != nil {
		return PostParts{}, err
	}
	return pp, nil
}
