package main

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
)

type imgSwitchGateway struct {
	feishu.Stub
	sent []feishu.OutMessage
}

func (g *imgSwitchGateway) Send(_ context.Context, m feishu.OutMessage) (string, error) {
	g.sent = append(g.sent, m)
	return "provider-img-notice", nil
}

func (g *imgSwitchGateway) ResourceToken(_ context.Context, bot string) (string, error) {
	return "SYNTHETIC_TOKEN_" + bot, nil
}

func TestFeishuInboundImageStartupSwitch(t *testing.T) {
	for _, value := range []string{"", "0", "false", "true", "garbage", "1", " 1 "} {
		t.Run("value="+value, func(t *testing.T) {
			t.Setenv("DW_FEISHU_INBOUND_IMAGE_ENABLED", value)
			// Unrelated outbound/inbound opt-ins never enable the image path.
			t.Setenv("DW_PILOT_QUESTION_FEISHU_ENABLED", "1")
			t.Setenv("DW_SPEC_CLARIFICATION_FEISHU_REPLY_ENABLED", "1")
			g := &imgSwitchGateway{}
			h := &m8.Hub{}
			configureFeishuInboundImage(h, g)
			enabled := value == "1" || value == " 1 "
			if h.FeishuInboundImageEnabled != enabled {
				t.Fatal("IMAGE_SWITCH_FLAG", value, h.FeishuInboundImageEnabled)
			}
			if (h.FeishuImageNoticeSender != nil) != enabled || (h.FeishuImageTokens != nil) != enabled {
				t.Fatal("IMAGE_SWITCH_WIRING", value, h.FeishuImageNoticeSender != nil, h.FeishuImageTokens != nil)
			}
			if enabled {
				tok, err := h.FeishuImageTokens.ResourceToken(context.Background(), "bot")
				if err != nil || tok != "SYNTHETIC_TOKEN_bot" {
					t.Fatal("IMAGE_SWITCH_TOKEN_SOURCE", tok, err)
				}
				id, err := h.FeishuImageNoticeSender(context.Background(), "bot", "ou_FAKE9", "notice-one", "图片已受理")
				if err != nil || id != "provider-img-notice" || len(g.sent) != 1 {
					t.Fatal("IMAGE_SWITCH_SEND", id, err, len(g.sent))
				}
				m := g.sent[0]
				if m.BotChannelID != "bot" || m.ToID != "ou_FAKE9" || m.ToType != "personal" || m.RequestID != feishu.DeriveRequestID("reply", "notice-one", "feishu-image-notice") {
					t.Fatal("IMAGE_SWITCH_SEND_IDENTITY", m)
				}
			} else if len(g.sent) != 0 {
				t.Fatal("IMAGE_SWITCH_DISABLED_SENT", len(g.sent))
			}
		})
	}
}

func TestFeishuInboundImageFakeStubRemainUnwired(t *testing.T) {
	for _, g := range []feishu.Gateway{&feishu.Fake{}, feishu.Stub{}, &feishu.Stub{}, nil} {
		for _, value := range []string{"0", "1"} {
			h := &m8.Hub{}
			t.Setenv("DW_FEISHU_INBOUND_IMAGE_ENABLED", value)
			configureFeishuInboundImage(h, g)
			if h.FeishuImageNoticeSender != nil || h.FeishuImageTokens != nil {
				t.Fatalf("IMAGE_FAKE_STUB_WIRED: %T value=%s", g, value)
			}
		}
	}
}

func TestFeishuInboundImageNativeMultiGatewayTokenSource(t *testing.T) {
	gw, err := feishu.NewLarkGateway("bot1", "SYNTHETIC_APP", "SYNTHETIC_SECRET", nil)
	if err != nil {
		t.Fatal(err)
	}
	multi := feishu.NewMultiGateway(gw)
	h := &m8.Hub{}
	t.Setenv("DW_FEISHU_INBOUND_IMAGE_ENABLED", "1")
	configureFeishuInboundImage(h, multi)
	if !h.FeishuInboundImageEnabled || h.FeishuImageTokens == nil || h.FeishuImageNoticeSender == nil {
		t.Fatal("IMAGE_NATIVE_GATEWAY_NOT_WIRED")
	}
	// A gateway without the token surface keeps acceptance fail-closed.
	h2 := &m8.Hub{}
	configureFeishuInboundImage(h2, &questionSwitchGateway{})
	if !h2.FeishuInboundImageEnabled || h2.FeishuImageTokens != nil || h2.FeishuImageNoticeSender != nil {
		t.Fatal("IMAGE_NO_TOKEN_SOURCE_MUST_FAIL_CLOSED")
	}
}
