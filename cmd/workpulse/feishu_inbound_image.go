package main

import (
	"context"
	"os"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
)

// Called once at startup. The first-slice inbound image flag is default-off;
// only an explicit 1 enables it. Only a native multi-gateway can supply the
// per-bot resource token; Fake/Stub/FCS never enable the binary path, and a
// missing token source keeps acceptance fail-closed. This never enables FR1,
// default rules or any outbound path.
func configureFeishuInboundImage(h *m8.Hub, gateway feishu.Gateway) {
	h.FeishuInboundImageEnabled = strings.TrimSpace(os.Getenv("DW_FEISHU_INBOUND_IMAGE_ENABLED")) == "1"
	// Second-slice post path (S-FEISHU-IMAGE-SLICE2 D-7): default-off and only
	// meaningful when the first-slice flag is on too.
	h.FeishuInboundPostEnabled = h.FeishuInboundImageEnabled && strings.TrimSpace(os.Getenv("DW_FEISHU_INBOUND_POST_ENABLED")) == "1"
	h.FeishuImageNoticeSender = nil
	h.FeishuImageTokens = nil
	if !h.FeishuInboundImageEnabled {
		return
	}
	switch gateway.(type) {
	case *feishu.Fake, feishu.Stub, *feishu.Stub, nil:
		return
	}
	tokens, ok := gateway.(m8.FeishuResourceTokenSource)
	if !ok {
		return
	}
	h.FeishuImageTokens = tokens
	h.FeishuImageNoticeSender = func(ctx context.Context, issuer, subject, id, text string) (string, error) {
		return feishu.SendPilotQuestion(ctx, gateway, feishu.OutMessage{BotChannelID: issuer, ToID: subject, ToType: "personal", Text: text, RequestID: feishu.DeriveRequestID("reply", id, "feishu-image-notice")})
	}
}
