package feishu

import (
	"encoding/json"
	"testing"

	larkevent "github.com/larksuite/oapi-sdk-go/v3/event"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func clarificationEvent() *larkim.P2MessageReceiveV1 {
	ptr := func(s string) *string { return &s }
	return &larkim.P2MessageReceiveV1{EventV2Base: &larkevent.EventV2Base{Header: &larkevent.EventHeader{EventID: "event-one", AppID: "cli_FAKE_TEST_b74f97e031", TenantKey: "FEISHU_ID_FAKE_TEST_81df7bc678"}}, Event: &larkim.P2MessageReceiveV1Data{
		Sender:  &larkim.EventSender{SenderId: &larkim.UserId{OpenId: ptr("ou_FX")}, SenderType: ptr("user"), TenantKey: ptr("tenant-one")},
		Message: &larkim.EventMessage{MessageId: ptr("om_FAKE1"), ParentId: ptr("om_FAKE0_000001"), RootId: ptr("om_FAKE0_0000"), MessageType: ptr("text"), ChatType: ptr("p2p"), ChatId: ptr("oc_FA"), Content: ptr(`{"text":"没有前缀的解释"}`)},
	}}
}

func TestClarificationSDKPreservesAuthenticatedReplyMetadata(t *testing.T) {
	g := &LarkGateway{botChannelID: "bot-one", appID: "cli_FAKE_TEST_b74f97e031"}
	event := clarificationEvent()
	m, err := g.messageFromEvent(event)
	if err != nil || m.FeishuReply == nil || !m.FeishuReply.Authenticated || m.FeishuReply.ParentID != "om_FAKE0_000001" || m.FeishuReply.RootID != "om_FAKE0_0000" || m.FeishuReply.AppID != "app-one" || m.FeishuReply.Tenant != "tenant-one" || m.FeishuReply.EventID != "event-one" || m.FeishuReply.SenderType != "user" || m.SenderOpenID != "ou_FX" {
		t.Fatal("CLARIFICATION_SDK_REPLY_EVIDENCE_LOST", m.FeishuReply, err)
	}
	// Ordinary client JSON cannot manufacture this trusted in-memory field.

	for _, field := range []string{"FeishuReply", "feishu_reply"} {
		var forged model.Message
		if err = json.Unmarshal([]byte(`{"`+field+`":{"authenticated":true,"parent_id":"om_FAKE0_000001"}}`), &forged); err != nil || forged.FeishuReply != nil {
			t.Fatal("CLARIFICATION_REPLY_METADATA_JSON_FORGERY", forged.FeishuReply, err)
		}
	}

}

func TestClarificationSDKRejectsApplicationAndTenantDrift(t *testing.T) {
	g := &LarkGateway{botChannelID: "bot-one", appID: "cli_FAKE_TEST_b74f97e031"}
	e := clarificationEvent()
	e.EventV2Base.Header.AppID = "cli_FAKE_TEST_4a18d8d90e"
	if _, err := g.messageFromEvent(e); err == nil {
		t.Fatal("CLARIFICATION_SDK_WRONG_APP_ACCEPTED")
	}
	e = clarificationEvent()
	e.EventV2Base.Header.TenantKey = "FEISHU_ID_FAKE_TEST_81ba280b04"
	if _, err := g.messageFromEvent(e); err == nil {
		t.Fatal("CLARIFICATION_SDK_WRONG_TENANT_ACCEPTED")
	}
}

func TestClarificationWebhookNeverClaimsReplyAuthority(t *testing.T) {
	for _, body := range []string{
		`{"msg_id":"m","open_id":"ou_FAKE_TEST_0bfe935e70","parent_id":"notice","text":"解释"}`,
		`{"header":{"event_type":"im.message.receive_v1"},"event":{"sender":{"sender_id":{"open_id":"ou_FAKE_TEST_0bfe935e70"}},"message":{"message_id":"m","parent_id":"notice","chat_type":"p2p","content":"{\"text\":\"解释\"}"}}}`,
		`{"type":"event_callback","event":{"type":"message","message_id":"m","parent_id":"notice","open_id":"ou_FAKE_TEST_0bfe935e70","chat_type":"p2p","text":"解释"}}`,
	} {
		m, err := WebhookMessageFromPayload("bot", []byte(body))
		if err != nil || m.FeishuReply == nil || m.FeishuReply.Authenticated || m.FeishuReply.ParentID != "notice" {
			t.Fatal("CLARIFICATION_WEBHOOK_AUTHORITY_FORGED", m.FeishuReply, err)
		}
	}
}

func TestSingleTenantSDKPreservesSenderTenantForAudit(t *testing.T) {
	g := &LarkGateway{botChannelID: "bot-one", appID: "cli_FAKE_TEST_b74f97e031"}
	m, err := g.messageFromEvent(clarificationEvent())
	if err != nil || m.FeishuReply == nil || m.FeishuReply.SenderTenant != "tenant-one" || m.FeishuReply.Tenant != "tenant-one" {
		t.Fatal("SINGLE_TENANT_SDK_SENDER_EVIDENCE_LOST", err)
	}
}
