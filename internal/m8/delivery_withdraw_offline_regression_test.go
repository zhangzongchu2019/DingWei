package m8

import (
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestReviewP2dOfflineWithdrawalIntentMustPersist(t *testing.T) {
	for _, prior := range []string{"sent", "delivered"} {
		t.Run(prior, func(t *testing.T) {
			e := newWithdrawEnv(t)
			id := "dw-dlv_" + strings.Repeat("c", 32)
			nonce := strings.Repeat("d", 32)
			e.enqueue(t, id, prior)
			e.h.mu.Lock()
			delete(e.h.sessionClients[e.target.keyID], e.target.sessionName)
			e.h.mu.Unlock()

			e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, nonce))
			resp := e.sourceWS.read(t)
			result := resp.Meta["result"].(map[string]any)
			intents, err := e.h.Repo.(deliveryWithdrawalRepository).ListSessionDeliveryWithdrawing(e.ctx, e.target.keyID, e.target.sessionName, "", 10)
			d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
			if err != nil || len(intents) != 1 || d.State != "withdrawing" {
				t.Fatalf("P2D_OFFLINE_WITHDRAWAL_INTENT_MUST_PERSIST prior=%s state=%s intents=%+v err=%v result=%+v", prior, d.State, intents, err, resp.Meta)
			}
			intent := intents[0]
			if result["status"] != "withdrawing" || intent.Nonce != nonce || intent.TargetAgentID != e.targetID || intent.ConnectionSeq < 1 {
				t.Fatalf("P2D_OFFLINE_WITHDRAWAL_BINDING result=%+v intent=%+v", result, intent)
			}

			// Capability negotiation on a later connection invokes this same resume
			// path. The original nonce and target survive; only the ACK fence moves.
			previousSeq := e.target.connSeq
			e.h.mu.Lock()
			e.target.connSeq = previousSeq + 1
			e.h.sessionClients[e.target.keyID][e.target.sessionName] = e.target
			e.h.mu.Unlock()
			e.h.resumeSessionDeliveryWithdrawals(e.ctx, e.target)
			request := e.targetWS.read(t)
			if metaString(request.Meta, "type") != "delivery_withdraw_v1" || metaString(request.Meta, "delivery_id") != id || metaString(request.Meta, "nonce") != nonce || request.Body != "" {
				t.Fatalf("P2D_OFFLINE_WITHDRAWAL_RESUME prior=%s request=%+v", prior, request.Meta)
			}
			intents, err = e.h.Repo.(deliveryWithdrawalRepository).ListSessionDeliveryWithdrawing(e.ctx, e.target.keyID, e.target.sessionName, "", 2)
			if err != nil || len(intents) != 1 || intents[0].ConnectionSeq != previousSeq+1 || intents[0].ConnectionSeq <= previousSeq || intents[0].Nonce != nonce || intents[0].TargetAgentID != e.targetID {
				t.Fatalf("P2D_OFFLINE_WITHDRAWAL_RESUME_FENCE prior=%s intents=%+v err=%v", prior, intents, err)
			}

			e.h.handleSessionDeliveryWithdrawAck(e.ctx, e.target, model.Envelope{Meta: map[string]any{
				"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "withdrawn",
			}})
			final := e.sourceWS.read(t)
			outcome := final.Meta["result"].(map[string]any)
			d, _ = e.h.Repo.GetSessionDelivery(e.ctx, id)
			if metaString(final.Meta, "type") != "delivery_withdraw_result_v1" || metaString(final.Meta, "nonce") != nonce || outcome["status"] != "withdrawn" || d.State != "withdrawn" {
				t.Fatalf("P2D_OFFLINE_WITHDRAWAL_RESULT prior=%s state=%s result=%+v", prior, d.State, final.Meta)
			}
		})
	}
}

func TestReviewP2dOfflineIntentOldHelperStillRequiresUpgrade(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("e", 32)
	nonce := strings.Repeat("f", 32)
	e.enqueue(t, id, "sent")
	e.h.mu.Lock()
	delete(e.h.sessionClients[e.target.keyID], e.target.sessionName)
	e.h.mu.Unlock()
	e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, nonce))
	if got := e.sourceWS.read(t).Meta["result"].(map[string]any)["status"]; got != "withdrawing" {
		t.Fatalf("P2D_OFFLINE_INTENT_SETUP result=%v", got)
	}

	e.target.deliveryWithdrawV1 = false
	e.h.mu.Lock()
	e.h.sessionClients[e.target.keyID][e.target.sessionName] = e.target
	e.source.lastDeliveryWithdrawAttempt = e.h.now().Add(-time.Second)
	e.h.mu.Unlock()
	e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, nonce))
	resp := e.sourceWS.read(t)
	d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if got := resp.Meta["result"].(map[string]any)["status"]; got != "upgrade_required" || d.State != "withdrawing" {
		t.Fatalf("P2D_OFFLINE_OLD_HELPER_MUST_NOT_SETTLE state=%s result=%v", d.State, got)
	}
}
