package feishu

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	lark "github.com/larksuite/oapi-sdk-go/v3"
)

// The actual pinned SDK runs against this closed HTTP client. No hostname is
// resolved and no real credentials or real Feishu traffic are used.
type externalSDKHTTP struct {
	mu                        sync.Mutex
	Mode                      string
	Creates, Accepted, Tokens int
	Last                      map[string]any
}

func (c *externalSDKHTTP) Do(r *http.Request) (*http.Response, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	reply := func(body string) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	}
	if !strings.Contains(r.URL.Path, "/im/v1/messages") {
		c.Tokens++
		return reply(`{"code":0,"tenant_access_token":"synthetic-token","app_access_token":"synthetic-token","expire":3600}`)
	}
	c.Creates++
	if c.Mode == "dial" {
		return nil, &url.Error{Op: "POST", URL: "https://synthetic.invalid", Err: &net.OpError{Op: "dial", Err: errors.New("synthetic dial failure")}}
	}
	if err := json.NewDecoder(r.Body).Decode(&c.Last); err != nil {
		return nil, err
	}
	if c.Mode == "token_invalid" && c.Creates == 1 {
		return reply(`{"code":99991663,"msg":"synthetic invalid token"}`)
	}
	c.Accepted++
	if c.Mode == "empty_id" {
		return reply(`{"code":0,"data":{}}`)
	}
	if c.Mode == "response_lost" {
		return nil, io.ErrUnexpectedEOF
	}
	return reply(`{"code":0,"data":{"message_id":"om_sdk_native"}}`)
}
func TestExternalPinnedSDKRetriesOnlyKnownPreAcceptancePaths(t *testing.T) {
	for _, tc := range []struct {
		Mode              string
		Creates, Accepted int
		Success           bool
	}{{"normal", 1, 1, true}, {"token_invalid", 2, 1, true}, {"dial", 2, 0, false}, {"response_lost", 1, 1, false}, {"empty_id", 1, 1, false}} {
		t.Run(tc.Mode, func(t *testing.T) {
			fake := &externalSDKHTTP{Mode: tc.Mode}
			g, e := NewLarkGateway("synthetic-bot", "synthetic-"+t.Name(), "synthetic-secret", nil)
			if e != nil {
				t.Fatal(e)
			}
			g.api = lark.NewClient(g.appID, g.appSecret, lark.WithHttpClient(fake))
			id, e := g.Send(context.Background(), OutMessage{BotChannelID: "synthetic-bot", ToID: "ou_synthetic", ToType: "personal", Text: "synthetic body", RequestID: "custody-marker-not-provider-idempotency"})
			if (e == nil) != tc.Success || (tc.Success && id != "om_sdk_native") || (!tc.Success && id != "") {
				t.Fatalf("native SDK result id=%q err=%v", id, e)
			}
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.Creates != tc.Creates || fake.Accepted != tc.Accepted {
				t.Fatalf("SDK HTTP creates=%d API accepted=%d want=%d/%d", fake.Creates, fake.Accepted, tc.Creates, tc.Accepted)
			}
			if _, ok := fake.Last["uuid"]; ok {
				t.Fatal("ordinary native send silently claimed provider idempotency")
			}
			t.Logf("pinned SDK mode=%s HTTP attempts=%d independent accepted=%d", tc.Mode, fake.Creates, fake.Accepted)
		})
	}
}
