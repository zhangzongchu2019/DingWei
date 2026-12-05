package feishu

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
)

// DefaultFeishuOpenBase is the fixed official API host. The downloader never
// accepts an arbitrary caller URL and never forwards credentials across a
// redirect or to another host.
const DefaultFeishuOpenBase = "https://open.feishu.cn"

var (
	ErrResourceIDInvalid = errors.New("feishu: message/resource id invalid")
	ErrResourceToken     = errors.New("feishu: missing resource token")
	ErrResourceRedirect  = errors.New("feishu: resource redirect refused")
	ErrResourceStatus    = errors.New("feishu: resource download status")
	ErrResourceTooLarge  = errors.New("feishu: resource exceeds bound")
)

// ResourceStatusError carries the HTTP status and a bounded Retry-After hint so
// the caller's bounded backoff can respect 429 without parsing headers itself.
// It unwraps to ErrResourceStatus for existing errors.Is checks.
type ResourceStatusError struct {
	Code       int
	RetryAfter time.Duration
}

func (e *ResourceStatusError) Error() string {
	return fmt.Sprintf("%s: %d", ErrResourceStatus, e.Code)
}

func (e *ResourceStatusError) Unwrap() error { return ErrResourceStatus }

// retryAfter parses delta-seconds or an HTTP-date, clamped to [0, 30s]. An
// absent or unparseable header yields zero (caller uses its own backoff).
func retryAfter(header string, now time.Time) time.Duration {
	header = strings.TrimSpace(header)
	if header == "" {
		return 0
	}
	if secs, err := strconv.Atoi(header); err == nil {
		if secs < 0 {
			return 0
		}
		if secs > 30 {
			return 30 * time.Second
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(header); err == nil {
		d := t.Sub(now)
		if d < 0 {
			return 0
		}
		if d > 30*time.Second {
			return 30 * time.Second
		}
		return d
	}
	return 0
}

// ResourceDownloader fetches a single inbound image resource with a hard
// streaming bound. It deliberately does not use the SDK MessageResource.Get,
// which buffers the whole RawBody before returning a File (v3.9.7
// resource.go:1744); instead it reads through io.LimitReader so an oversized or
// lying Content-Length response is truncated before buffering. The caller
// supplies the bot tenant_access_token; credentials never leave this request.
type ResourceDownloader struct {
	BaseURL    string
	HTTPClient *http.Client
	MaxBytes   int64
}

func (d ResourceDownloader) base() string {
	if d.BaseURL != "" {
		return strings.TrimRight(d.BaseURL, "/")
	}
	return DefaultFeishuOpenBase
}

func (d ResourceDownloader) maxBytes() int64 {
	if d.MaxBytes > 0 {
		return d.MaxBytes
	}
	return inboundimage.MaxBytes
}

func (d ResourceDownloader) client() *http.Client {
	if d.HTTPClient != nil {
		return d.HTTPClient
	}
	return &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return ErrResourceRedirect
		},
	}
}

// safePathSegment rejects ids that could escape the path segment or inject
// query/fragment characters. Feishu message ids (om_...) and image keys
// (img_...) are opaque tokens of letters/digits/_/-/. only.
func safePathSegment(s string) bool {
	if s == "" || len(s) > 256 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.') {
			return false
		}
	}
	return true
}

// DownloadImage fetches and validates one image resource bound to the original
// message. It returns the validated bytes, media type and dimensions.
func (d ResourceDownloader) DownloadImage(ctx context.Context, messageID, fileKey, token string) ([]byte, string, int, int, error) {
	if !safePathSegment(messageID) || !safePathSegment(fileKey) {
		return nil, "", 0, 0, ErrResourceIDInvalid
	}
	if token == "" {
		return nil, "", 0, 0, ErrResourceToken
	}
	endpoint := fmt.Sprintf("%s/open-apis/im/v1/messages/%s/resources/%s?type=image",
		d.base(), url.PathEscape(messageID), url.PathEscape(fileKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", 0, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := d.client().Do(req)
	if err != nil {
		return nil, "", 0, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", 0, 0, &ResourceStatusError{Code: resp.StatusCode, RetryAfter: retryAfter(resp.Header.Get("Retry-After"), time.Now())}
	}
	limit := d.maxBytes()
	if resp.ContentLength > limit {
		return nil, "", 0, 0, ErrResourceTooLarge
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", 0, 0, err
	}
	if int64(len(b)) > limit {
		return nil, "", 0, 0, ErrResourceTooLarge
	}
	media, w, h, err := inboundimage.Validate(b)
	if err != nil {
		return nil, "", 0, 0, err
	}
	return b, media, w, h, nil
}
