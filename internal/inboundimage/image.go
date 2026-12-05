// Package inboundimage implements the first-slice Feishu inbound image policy:
// strict typed content parsing, PNG/JPEG validation with a hard 10-pixel floor,
// and an immutable media manifest bound to the original message identity.
//
// It deliberately does not relax the permanent clarification-image contract
// (internal/clarificationimage, 1-pixel floor): new model-bound images go
// through this stricter wrapper. Only PNG/JPEG are accepted in the first slice;
// WebP and every other format are an explicit refusal, never a silent drop.
package inboundimage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
)

const (
	// MaxBytes is the per-image hard binary bound (5 MiB, ruling ㊿-补255 A).
	MaxBytes = 5 << 20
	// MinSide is the hard dimension floor; 9x9 / 9x10 / 10x9 are refused and
	// never upscaled to bypass the model-input policy. 10x10 is legal.
	MinSide = 10
	// MaxSide and MaxPixels bound decode memory before full decode.
	MaxSide   = 8192
	MaxPixels = 16 << 20
	// MaxImageKeyLen bounds the opaque resource key carried by an image message.
	MaxImageKeyLen = 256
	// ManifestVersion is the versioned media-manifest format (design §4.1 v1).
	ManifestVersion = 1
)

// Refusal reasons are a closed set so callers can map them to stable sender
// notices without leaking internal detail.
var (
	ErrNotImageObject  = errors.New("inbound: content is not a single image object")
	ErrImageKeyInvalid = errors.New("inbound: image_key missing or invalid")
	ErrExtraFields     = errors.New("inbound: image content has unexpected fields")
	ErrSize            = errors.New("inbound: image size invalid")
	ErrFormat          = errors.New("inbound: only PNG JPEG allowed")
	ErrTruncated       = errors.New("inbound: image trailing or missing data")
	ErrDimensions      = errors.New("inbound: image dimensions invalid")
	ErrDecode          = errors.New("inbound: image content invalid")
)

// ParseImageContent accepts only the native single-image message shape:
// a JSON object whose sole field is a non-empty image_key string. post,
// multi-image, captions, URLs and any extra metadata are refused here so they
// can never be mistaken for a native single image downstream.
func ParseImageContent(content string) (string, error) {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" || trimmed[0] != '{' {
		return "", ErrNotImageObject
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return "", ErrNotImageObject
	}
	if len(obj) != 1 {
		return "", ErrExtraFields
	}
	raw, ok := obj["image_key"]
	if !ok {
		return "", ErrImageKeyInvalid
	}
	var key string
	if err := json.Unmarshal(raw, &key); err != nil {
		return "", ErrImageKeyInvalid
	}
	if !validImageKey(key) {
		return "", ErrImageKeyInvalid
	}
	return key, nil
}

func validImageKey(key string) bool {
	if key == "" || len(key) > MaxImageKeyLen {
		return false
	}
	for _, r := range key {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// Validate fully decodes a PNG/JPEG under the size/dimension/pixel budget and
// returns the detected media type and dimensions. It checks magic via
// http.DetectContentType (never the caller extension), container end markers,
// DecodeConfig and a full Decode. The 10-pixel floor is enforced here.
func Validate(b []byte) (media string, width, height int, err error) {
	if len(b) == 0 || len(b) > MaxBytes {
		return "", 0, 0, ErrSize
	}
	kind := http.DetectContentType(b)
	switch kind {
	case "image/png", "image/jpeg":
	default:
		return "", 0, 0, ErrFormat
	}
	if kind == "image/png" && (len(b) < 12 || !bytes.Equal(b[len(b)-8:len(b)-4], []byte("IEND"))) {
		return "", 0, 0, ErrTruncated
	}
	if kind == "image/jpeg" && (len(b) < 2 || b[len(b)-2] != 0xff || b[len(b)-1] != 0xd9) {
		return "", 0, 0, ErrTruncated
	}
	cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil {
		return "", 0, 0, ErrDecode
	}
	if cfg.Width < MinSide || cfg.Height < MinSide || cfg.Width > MaxSide || cfg.Height > MaxSide ||
		int64(cfg.Width)*int64(cfg.Height) > MaxPixels {
		return "", 0, 0, ErrDimensions
	}
	if _, _, e = image.Decode(bytes.NewReader(b)); e != nil {
		return "", 0, 0, ErrDecode
	}
	return kind, cfg.Width, cfg.Height, nil
}

// Manifest binds the validated bytes to the original native message identity.
// It carries only opaque IDs and bounded metadata, never a public URL, the
// image bytes, base64, credentials or a reusable download link. Field order is
// the canonical wire order (design §4.1 v1): fixed ASCII field names, decimal
// integers, UTF-8 without Unicode normalization.
type Manifest struct {
	V            int    `json:"v"`
	BotChannelID string `json:"bot_channel_id"`
	AppID        string `json:"app_id"`
	Tenant       string `json:"tenant"`
	SenderOpenID string `json:"sender_open_id"`
	MessageID    string `json:"message_id"`
	EventID      string `json:"event_id"`
	ContentSHA   string `json:"content_sha"`
	ImageKey     string `json:"image_key"`
	AssetSHA     string `json:"asset_sha"`
	Media        string `json:"media"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Size         int64  `json:"size"`
}

// CanonicalJSON serializes the manifest exactly once. The Hub persists these
// exact bytes; the helper recomputes SHA-256 over the shipped bytes without
// re-formatting. encoding/json emits struct fields in declaration order and
// decimal integers; HTML escaping is disabled so UTF-8 passes through unchanged.
func (m Manifest) CanonicalJSON() []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(m)
	return bytes.TrimRight(buf.Bytes(), "\n")
}

// SHA is the versioned MediaManifestSHA: SHA-256 over the exact canonical JSON
// bytes. The original ContentSHA (over normalized event content) is preserved
// unchanged as a separate field; this digest additionally binds the validated
// asset bytes and ordered identity so a replayed event yields the same manifest
// and a swapped image/key is detectable.
func (m Manifest) SHA() string {
	sum := sha256.Sum256(m.CanonicalJSON())
	return hex.EncodeToString(sum[:])
}

// AssetSHA computes the hex SHA-256 of the validated bytes.
func AssetSHA(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
