package m8

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// 可重试失败超过旧上限后仍以原 ID 重投，恢复后原件与新信均可收件。
func TestRetryableFailedDeliverySurvivesFormerCap(t *testing.T) {
	hub, db, ctx := newTestHub(t)
	hub.deliveryFailedBackoffBase, hub.deliveryFailedBackoffCap, hub.deliveryFailedMax = 20*time.Millisecond, 40*time.Millisecond, 3
	if err := hub.UpsertService(ctx, model.RegisteredService{ID: "svc1", Name: "svc1", DeliveryType: "ws", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	secret, key, err := hub.IssueAPIKey(ctx, "svc1", "person")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws/session/{sessionName}", hub.HandleSessionWS)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	home := dialSessionWithHeaderRaw(t, ctx, srv.URL, "home", key.ID, secret, nil)
	defer home.Close(websocket.StatusNormalClosure, "done")
	src := dialSessionWithHeaderRaw(t, ctx, srv.URL, "src", key.ID, secret, nil)
	defer src.Close(websocket.StatusNormalClosure, "done")
	if err := writeEnvelope(ctx, home, model.Envelope{ID: "caps", To: "workpulse#" + key.ID,
		Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true}}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, time.Second, "会话 home 在线且支持 delivery_ack", func() bool {
		hub.mu.Lock()
		c := hub.sessionClients[key.ID]["home"]
		hub.mu.Unlock()
		return c != nil && hub.sessionSupportsDeliveryACK(c)
	})
	if err := hub.RouteEnvelope(ctx, model.Envelope{ID: "fc-1", To: "home#" + key.ID, From: "src#" + key.ID,
		Body: "task", TS: time.Now().Unix()}); err != nil {
		t.Fatal(err)
	}
	var deliveryID string
	for i := 1; i <= 5; i++ {
		var got model.Envelope
		for {
			got = readEnvelope(t, ctx, home)
			if metaString(got.Meta, "type") == "delivery" {
				break
			}
		}
		if deliveryID == "" {
			deliveryID = metaString(got.Meta, "delivery_id")
		} else if metaString(got.Meta, "delivery_id") != deliveryID {
			t.Fatalf("redelivery %d carries another delivery id: %+v", i, got.Meta)
		}
		if err := writeEnvelope(ctx, home, model.Envelope{ID: "ack-fail", To: "workpulse#" + key.ID,
			Meta: map[string]any{"type": "delivery_ack", "delivery_id": deliveryID, "state": "failed", "reason": "cli_FAKE0000000", "retryable": true}}); err != nil {
			t.Fatal(err)
		}
		if i < 5 {
			waitFor(t, time.Second, "可重试 failed 后回到 queued", func() bool {
				d, _ := db.GetSessionDelivery(ctx, deliveryID)
				return d != nil && (d.State == "queued" || d.State == "sent")
			})
		}
	}
	waitFor(t, time.Second, "超过旧上限仍保留", func() bool {
		d, _ := db.GetSessionDelivery(ctx, deliveryID)
		return d != nil && (d.State == "queued" || d.State == "sent")
	})
	if n, err := db.GetSessionDelivery(ctx, model.FailureNoticeDeliveryID(deliveryID)); err != nil || n != nil {
		t.Fatalf("retry count manufactured notice: %+v %v", n, err)
	}
	var recovered model.Envelope
	for {
		recovered = readEnvelope(t, ctx, home)
		if metaString(recovered.Meta, "type") == "delivery" {
			break
		}
	}
	if metaString(recovered.Meta, "delivery_id") != deliveryID {
		t.Fatal("recovery replaced original ID")
	}
	if err := writeEnvelope(ctx, home, model.Envelope{ID: "original-recovered", To: "workpulse#" + key.ID, Meta: map[string]any{"type": "delivery_ack", "delivery_id": deliveryID, "state": "processed"}}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, time.Second, "原件恢复收件", func() bool {
		d, _ := db.GetSessionDelivery(ctx, deliveryID)
		return d != nil && d.State == "legacy_received"
	})
	// CLI 恢复后，新信照常投递（到限只作用于那一条）
	if err := hub.RouteEnvelope(ctx, model.Envelope{ID: "fc-2", To: "home#" + key.ID, From: "src#" + key.ID,
		Body: "task after recovery", TS: time.Now().Unix()}); err != nil {
		t.Fatal(err)
	}
	var fresh model.Envelope
	for {
		fresh = readEnvelope(t, ctx, home)
		if metaString(fresh.Meta, "type") == "delivery" && metaString(fresh.Meta, "delivery_id") != deliveryID {
			break
		}
	}
	newID := metaString(fresh.Meta, "delivery_id")
	if err := writeEnvelope(ctx, home, model.Envelope{ID: "ack-ok", To: "workpulse#" + key.ID,
		Meta: map[string]any{"type": "delivery_ack", "delivery_id": newID, "state": "processed"}}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, time.Second, "恢复后的新投递仅确认 legacy receipt", func() bool {
		d, _ := db.GetSessionDelivery(ctx, newID)
		return d != nil && d.State == "legacy_received" && d.InjectedAt == nil && d.ProcessedAt == nil
	})
}

// 默认值钉住（零值 Hub 即生产值）：2 秒起、封顶 300 秒、保留旧参数 30，但该参数不再终止投递。期望值写字面量。
func TestDeliveryFailedRetryDefaults(t *testing.T) {
	var h Hub
	base, maxDelay, maxFailed := h.deliveryFailedRetryParams()
	if base != 2*time.Second || maxDelay != 300*time.Second || maxFailed != 30 {
		t.Fatalf("defaults = %s/%s/%d, want 2s/300s/30", base, maxDelay, maxFailed)
	}
}
