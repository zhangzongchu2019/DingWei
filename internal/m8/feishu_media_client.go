package m8

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
)

// FeishuMediaReceipt is the private-asset metadata returned by the file
// service. It carries only opaque IDs and bounded metadata, never a public
// URL, image bytes or credentials.
type FeishuMediaReceipt struct {
	FileID    string `json:"file_id"`
	Media     string `json:"media_type"`
	SHA       string `json:"sha256"`
	Size      int64  `json:"size"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	ExpiresAt string `json:"expires_at"`
}

// feishuMediaFileClient is the narrow Hub-side client for the private chat
// media resource class. It is deliberately separate from the frozen generic
// file capability and from permanent clarification evidence.
type feishuMediaFileClient interface {
	PutFeishuMedia(ctx context.Context, tenant string, b []byte) (FeishuMediaReceipt, error)
	ReadFeishuMedia(ctx context.Context, tenant, id string) ([]byte, string, error)
}

var feishuMediaOpaqueID = regexp.MustCompile(`^[a-f0-9]{64}$`)
var feishuMediaTenantID = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

func (i *HTTPFileTicketIssuer) feishuMediaRequest(ctx context.Context, method, tenant, id string, body []byte) (*http.Response, error) {
	if i == nil || i.Client == nil || i.Credential == "" {
		return nil, errors.New("private media service unavailable")
	}
	if !feishuMediaTenantID.MatchString(tenant) {
		return nil, errors.New("invalid private media tenant")
	}
	path := i.InternalBaseURL + "/internal/files/feishu-media?tenant=" + url.QueryEscape(tenant)
	if method == http.MethodGet {
		if !feishuMediaOpaqueID.MatchString(id) {
			return nil, errors.New("invalid private media identity")
		}
		path += "&file_id=" + url.QueryEscape(id)
	}
	req, e := http.NewRequestWithContext(ctx, method, path, bytes.NewReader(body))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+i.Credential)
	req.Header.Set("Content-Type", "application/octet-stream")
	client := *i.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client.Do(req)
}

// PutFeishuMedia stores validated bytes in the private media class. The receipt
// is verified against the locally validated bytes before it is trusted.
func (i *HTTPFileTicketIssuer) PutFeishuMedia(ctx context.Context, tenant string, b []byte) (FeishuMediaReceipt, error) {
	var r FeishuMediaReceipt
	media, width, height, e := inboundimage.Validate(b)
	if e != nil {
		return r, e
	}
	resp, e := i.feishuMediaRequest(ctx, http.MethodPost, tenant, "", b)
	if e != nil {
		return r, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return r, errors.New("private media upload failed")
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&r); e != nil ||
		!feishuMediaOpaqueID.MatchString(r.FileID) || !feishuMediaOpaqueID.MatchString(r.SHA) ||
		r.Size != int64(len(b)) || r.Media != media || r.Width != width || r.Height != height {
		return FeishuMediaReceipt{}, errors.New("invalid private media receipt")
	}
	expires, e := time.Parse(time.RFC3339Nano, r.ExpiresAt)
	if e != nil || !expires.After(time.Now()) {
		return FeishuMediaReceipt{}, errors.New("invalid private media receipt expiry")
	}
	return r, nil
}

// ReadFeishuMedia proxies an authorized private read and re-validates the bytes.
func (i *HTTPFileTicketIssuer) ReadFeishuMedia(ctx context.Context, tenant, id string) ([]byte, string, error) {
	resp, e := i.feishuMediaRequest(ctx, http.MethodGet, tenant, id, nil)
	if e != nil {
		return nil, "", e
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", errors.New("private media retrieval failed")
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, inboundimage.MaxBytes+1))
	if e != nil {
		return nil, "", e
	}
	media, _, _, e := inboundimage.Validate(b)
	if e != nil || resp.Header.Get("Content-Type") != media {
		return nil, "", errors.New("private media integrity failed")
	}
	return b, media, nil
}
