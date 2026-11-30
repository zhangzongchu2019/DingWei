package store

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func BenchmarkHistoryBatchIngress(b *testing.B) {
	h, err := OpenSessionHistory(filepath.Join(b.TempDir(), "history.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer h.Close()
	ctx := context.Background()
	if err = h.SetEnabled(ctx, true, time.Now()); err != nil {
		b.Fatal(err)
	}
	payload := []byte(`{"kind":"assistant_text","text":"` + strings.Repeat("x", 256) + `"}`)
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		rows := make([]SessionHistoryAppend, 32)
		for i := range rows {
			rows[i] = SessionHistoryAppend{Owner: "owner", Agent: "agent", Session: "seat", EventID: fmt.Sprintf("%d-%d", n, i), EventType: "session_event", Payload: payload, Now: time.Now()}
		}
		for _, r := range h.AppendBatch(ctx, rows) {
			if r.Err != nil {
				b.Fatal(r.Err)
			}
		}
	}
}

func TestSessionHistoryExplicitBatchCommitsTogetherInOrder(t *testing.T) {
	h := newHistoryTest(t)
	ctx := context.Background()
	rows := make([]SessionHistoryAppend, historyAppendGroupMax)
	for i := range rows {
		rows[i] = SessionHistoryAppend{Owner: "owner", Agent: "agent", Session: "seat", EventID: fmt.Sprintf("group-%d", i), EventType: "session_event", Payload: []byte(`{"kind":"assistant_text","text":"original"}`), Now: time.Now()}
	}
	before := h.appendBatches.Load()
	results := h.AppendBatch(ctx, rows)
	for i, r := range results {
		if r.Err != nil || r.Cursor.Seq != int64(i+1) {
			t.Fatalf("batch cursor/order %d: %+v", i, r)
		}
	}
	if got := h.appendBatches.Load() - before; got != 1 {
		t.Fatalf("HIO explicit group fragmented into %d committed batches, want1", got)
	}
	rows[0].Payload[0] = 'x'
	page, err := h.Page(ctx, "owner", "agent", "seat", "", nil)
	if err != nil || page.HighWater != int64(historyAppendGroupMax) || len(page.Gaps) != 0 {
		t.Fatal("batch lost durable prefix", err, page.HighWater)
	}
	assertHistoryAccounting(t, h)
}

func TestSessionHistoryExplicitBatchIsolatesDuplicateAndRetainsGap(t *testing.T) {
	h := newHistoryTest(t)
	rows := make([]SessionHistoryAppend, 3)
	for i := range rows {
		rows[i] = SessionHistoryAppend{Owner: "owner", Agent: "agent", Session: "seat", EventID: []string{"duplicate", "duplicate", "good-after"}[i], EventType: "session_event", Payload: []byte(`{"kind":"assistant_text"}`), Now: time.Now()}
	}
	r := h.AppendBatch(context.Background(), rows)
	if r[0].Err != nil || r[1].Err == nil || r[2].Err != nil || r[0].Cursor.Seq != 1 || r[2].Cursor.Seq != 2 {
		t.Fatalf("bad row poisoned unrelated event or forged cursor: %+v", r)
	}
	page, err := h.Page(context.Background(), "owner", "agent", "seat", "", nil)
	if err != nil || page.HighWater != 2 || len(page.Gaps) != 1 || page.Gaps[0].LostEvents != 1 {
		t.Fatal("batch failure lost existing history gap semantics", err, page.Gaps)
	}
	assertHistoryAccounting(t, h)
}

func TestSessionHistoryExplicitBatchCancellationDoesNotCommit(t *testing.T) {
	h := newHistoryTest(t)
	hold, err := h.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan []SessionHistoryAppendResult, 1)
	go func() {
		done <- h.AppendBatch(ctx, []SessionHistoryAppend{{Owner: "owner", Agent: "agent", Session: "seat", EventID: "canceled", Payload: []byte(`{"kind":"assistant_text"}`), Now: time.Now()}})
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case r := <-done:
		if r[0].Err == nil || r[0].Cursor.Seq != 0 {
			t.Fatal("canceled group claimed committed history")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("batch ignored connection cancellation")
	}
	hold.Close()
	page, err := h.Page(context.Background(), "owner", "agent", "seat", "", nil)
	if err != nil || page.HighWater != 0 {
		t.Fatal("canceled batch persisted after connection ended")
	}
}
