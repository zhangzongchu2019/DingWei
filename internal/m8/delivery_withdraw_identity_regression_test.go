package m8

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestReviewP2dWithdrawRequiresImmutableOriginalIdentities(t *testing.T) {
	for _, name := range []string{"valid", "previous-source", "previous-target", "missing-provenance"} {
		t.Run(name, func(t *testing.T) {
			e := newWithdrawEnv(t)
			id := "dw-dlv_" + strings.Repeat("a", 32)
			from, to := e.sourceID, e.targetID
			if name == "previous-source" {
				from = "retired-source-agent"
			}
			if name == "previous-target" {
				to = "retired-target-agent"
			}
			if name == "missing-provenance" {
				from, to = "", ""
			}
			raw, _ := json.Marshal(model.Envelope{From: sessionAddress(e.source.sessionName, e.source.keyID), Body: "synthetic old identity body"})
			if err := e.h.Repo.EnqueueSessionDelivery(e.ctx, model.SessionDelivery{ID: id, KeyID: e.target.keyID, SessionName: e.target.sessionName, Envelope: string(raw), SourceMessageID: "review-old-identity", SourceType: "agent_route", SourceAgentID: from, TargetAgentID: to}); err != nil {
				t.Fatal(err)
			}
			e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, strings.Repeat("b", 32)))
			resp := e.sourceWS.read(t)
			d, err := e.h.Repo.GetSessionDelivery(e.ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if name == "valid" {
				if d.State != "withdrawn" {
					t.Fatalf("P2D_WITHDRAW_LEGITIMATE_CONTROL state=%s result=%+v", d.State, resp.Meta)
				}
				return
			}
			if d.State != "queued" {
				t.Fatalf("P2D_WITHDRAW_ORIGINAL_IDENTITIES_MUST_MATCH case=%s state=%s result=%+v", name, d.State, resp.Meta)
			}
			result := resp.Meta["result"].(map[string]any)
			if result["status"] != "denied" {
				t.Fatalf("P2D_WITHDRAW_ORIGINAL_IDENTITIES_DENIAL case=%s result=%+v", name, resp.Meta)
			}
		})
	}
}
func TestReviewP2dOtherSenderCannotWithdraw(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("e", 32)
	e.enqueue(t, id, "queued")
	e.h.handleDeliveryWithdrawControl(e.ctx, e.target, withdrawRequest(id, strings.Repeat("f", 32)))
	resp := e.targetWS.read(t)
	d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "queued" || resp.Meta["result"].(map[string]any)["status"] != "denied" {
		t.Fatalf("P2D_OTHER_SESSION_WITHDRAW_MUST_BE_DENIED state=%s result=%+v", d.State, resp.Meta)
	}
}

func persistReviewWithdrawal(t *testing.T, e *withdrawEnv, id, sourceID, targetID, nonce string) {
	t.Helper()
	raw, _ := json.Marshal(model.Envelope{From: sessionAddress(e.source.sessionName, e.source.keyID), Body: "synthetic withdraw ack identity"})
	if err := e.h.Repo.EnqueueSessionDelivery(e.ctx, model.SessionDelivery{ID: id, KeyID: e.target.keyID, SessionName: e.target.sessionName, Envelope: string(raw), SourceMessageID: "review-ack-identity", SourceType: "agent_route", SourceAgentID: sourceID, TargetAgentID: targetID, State: "sent"}); err != nil {
		t.Fatal(err)
	}
	intent, result, err := e.h.Repo.(deliveryWithdrawalRepository).RequestSessionDeliveryWithdraw(e.ctx, id, e.target.keyID, e.target.sessionName, targetID, nonce, e.target.connSeq, e.h.now().UTC())
	if err != nil || result != "withdrawing" || intent == nil {
		t.Fatalf("P2D_ACK_IDENTITY_SETUP intent=%+v result=%s err=%v", intent, result, err)
	}
}

func TestReviewP2dRebuiltTargetCannotSettleOrResumeWithdrawal(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("1", 32)
	nonce := strings.Repeat("2", 32)
	persistReviewWithdrawal(t, e, id, e.sourceID, "retired-target-agent", nonce)
	e.h.handleSessionDeliveryWithdrawAck(e.ctx, e.target, model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "withdrawn"}})
	d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "withdrawing" {
		t.Fatalf("P2D_REBUILT_TARGET_ACK_SETTLED state=%s", d.State)
	}
	e.h.resumeSessionDeliveryWithdrawals(e.ctx, e.target)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	_, raw, readErr := e.targetWS.client.Read(ctx)
	if readErr == nil {
		t.Fatalf("P2D_REBUILT_TARGET_RESUME_SENT frame=%s", raw)
	}
	intents, err := e.h.Repo.(deliveryWithdrawalRepository).ListSessionDeliveryWithdrawing(e.ctx, e.target.keyID, e.target.sessionName, "", 2)
	if err != nil || len(intents) != 1 || intents[0].ConnectionSeq != e.target.connSeq {
		t.Fatalf("P2D_REBUILT_TARGET_RESUME_ADVANCED_FENCE intents=%+v err=%v", intents, err)
	}
}

func TestReviewP2dRebuiltSourceCannotReceiveWithdrawResult(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("3", 32)
	nonce := strings.Repeat("4", 32)
	persistReviewWithdrawal(t, e, id, "retired-source-agent", e.targetID, nonce)
	e.h.handleSessionDeliveryWithdrawAck(e.ctx, e.target, model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "withdrawn"}})
	d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "withdrawn" {
		t.Fatalf("P2D_VALID_TARGET_ACK_CONTROL state=%s", d.State)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	_, raw, readErr := e.sourceWS.client.Read(ctx)
	if readErr == nil {
		t.Fatalf("P2D_REBUILT_SOURCE_WITHDRAW_RESULT_LEAK frame=%s", raw)
	}
}
