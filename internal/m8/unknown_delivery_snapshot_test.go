package m8

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/store"
)

func TestUnknownDeliverySnapshotCursorScopeFilterAndBudget(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	manager := newUnknownDeliverySnapshotManager()
	if manager == nil {
		t.Fatal("snapshot signer unavailable")
	}
	data := &store.SessionDeliveryUnknownRead{Total: 3, ByState: map[string]int{"admission_unknown": 2, "delivered": 1}, Rows: []store.SessionDeliveryUnknownReadRow{
		{ID: "a", State: "admission_unknown", TimeValid: true, CreatedTime: now},
		{ID: "b", State: "delivered", TimeValid: true, CreatedTime: now.Add(time.Second)},
		{ID: "c", State: "admission_unknown", TimeValid: true, CreatedTime: now.Add(2 * time.Second)},
	}}
	id, err := manager.create("owner-a", "agent-a", "key-a", "seat-a", data, now)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := manager.snapshots[id]
	first := manager.cursor(id, "owner-a", "agent-a", 0)
	parsedID, offset, parsed, err := manager.parseCursor(first, "owner-a", "agent-a")
	if err != nil || parsedID != id || offset != 0 || parsed != snapshot {
		t.Fatalf("valid cursor: id=%q offset=%d snap=%p want=%p err=%v", parsedID, offset, parsed, snapshot, err)
	}
	if _, _, _, err := manager.parseCursor(first, "owner-b", "agent-a"); err == nil || err.Error() != "snapshot_expired" {
		t.Fatalf("cross-owner cursor accepted: %v", err)
	}
	page, next, _, err := manager.page(id, "owner-a", "agent-a", "admission_unknown", 0, 1, snapshot)
	if err != nil || len(page) != 1 || page[0].ID != "a" || next == "" {
		t.Fatalf("first filtered page=%+v next=%q err=%v", page, next, err)
	}
	_, nextOffset, _, err := manager.parseCursor(next, "owner-a", "agent-a")
	if err != nil || nextOffset != 1 {
		t.Fatalf("cursor did not advance across excluded rows: offset=%d err=%v", nextOffset, err)
	}
	page, next, _, err = manager.page(id, "owner-a", "agent-a", "admission_unknown", nextOffset, 1, snapshot)
	if err != nil || len(page) != 1 || page[0].ID != "c" || next != "" {
		t.Fatalf("second filtered page=%+v next=%q err=%v", page, next, err)
	}
	if _, err := manager.create("owner-a", "agent-b", "key-b", "seat-b", data, now); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.create("owner-a", "agent-c", "key-c", "seat-c", data, now); err == nil || !strings.Contains(err.Error(), "snapshot_principal_limit") {
		t.Fatalf("per-principal snapshot cap not enforced: %v", err)
	}
	manager.prune(now.Add(unknownDeliverySnapshotTTL))
	if len(manager.snapshots) != 0 {
		t.Fatalf("expired snapshots retained: %d", len(manager.snapshots))
	}
}

func TestUnknownDeliverySnapshotPagesDoNotSkipOrDuplicate(t *testing.T) {
	now := time.Now().UTC()
	manager := newUnknownDeliverySnapshotManager()
	data := &store.SessionDeliveryUnknownRead{Total: 23, ByState: map[string]int{"admission_unknown": 8, "injected": 8, "delivered": 7}, Rows: make([]store.SessionDeliveryUnknownReadRow, 0, 23)}
	for i := 0; i < 23; i++ {
		state := []string{"admission_unknown", "injected", "delivered"}[i%3]
		id := fmt.Sprintf("row-%02d", i)
		data.Rows = append(data.Rows, store.SessionDeliveryUnknownReadRow{ID: id, State: state, TimeValid: true, CreatedTime: now.Add(time.Duration(i) * time.Second)})
	}
	id, err := manager.create("owner", "agent", "key", "seat", data, now)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := manager.snapshots[id]
	seen := make(map[string]bool, 23)
	offset := 0
	for {
		page, next, _, err := manager.page(id, "owner", "agent", "", offset, 5, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range page {
			if seen[row.ID] {
				t.Fatalf("duplicate row %s", row.ID)
			}
			seen[row.ID] = true
		}
		if next == "" {
			break
		}
		_, offset, _, err = manager.parseCursor(next, "owner", "agent")
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(seen) != 23 || len(seen) != data.Total {
		t.Fatalf("read %d unique items, total=%d", len(seen), data.Total)
	}
}
