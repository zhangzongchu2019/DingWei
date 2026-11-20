package mcpgw

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
)

type policyCallbackFailure struct{ Login }

func (p policyCallbackFailure) Callback(context.Context, feishulogin.CallbackRequest) (feishulogin.CallbackResult, error) {
	return feishulogin.CallbackResult{}, feishulogin.ErrConsentPolicyUnavailable
}

func TestLiveTargetsCallbackPolicyFaultRemainsTemporary(t *testing.T) {
	g, seats, mux := oauthFixture(t)
	g.cfg.Login = policyCallbackFailure{Login: g.cfg.Login}
	attempt, cookies := browserStart(t, mux)
	_, w := finishFeishu(t, mux, attempt, cookies)
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "temporarily_unavailable") || strings.Contains(w.Body.String(), "access_denied") {
		t.Fatalf("policy storage fault became authentication rejection: status=%d", w.Code)
	}
	if len(seats.issued) != 0 {
		t.Fatal("temporary policy fault issued a seat")
	}
	if !errors.Is(feishulogin.ErrConsentPolicyUnavailable, feishulogin.ErrStateUnavailable) {
		t.Fatal("policy fault lost existing temporary storage classification")
	}
}
