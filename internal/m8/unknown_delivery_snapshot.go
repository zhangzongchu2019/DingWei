package m8

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/store"
)

const (
	unknownDeliverySnapshotTTL             = 5 * time.Minute
	unknownDeliverySnapshotMaxRows         = 10000
	unknownDeliverySnapshotMaxBytes        = 32 << 20
	unknownDeliverySnapshotMaxPerPrincipal = 2
)

type unknownDeliverySnapshot struct {
	id, principal, agentID, keyID, sessionName string
	createdAt                                  time.Time
	data                                       *store.SessionDeliveryUnknownRead
	bytes                                      int
}

type unknownDeliverySnapshotManager struct {
	mu        sync.Mutex
	key       [32]byte
	snapshots map[string]*unknownDeliverySnapshot
}

func newUnknownDeliverySnapshotManager() *unknownDeliverySnapshotManager {
	m := &unknownDeliverySnapshotManager{snapshots: map[string]*unknownDeliverySnapshot{}}
	if _, err := rand.Read(m.key[:]); err != nil {
		return nil
	}
	return m
}

func (m *unknownDeliverySnapshotManager) prune(now time.Time) {
	for id, snapshot := range m.snapshots {
		if now.Sub(snapshot.createdAt) >= unknownDeliverySnapshotTTL {
			delete(m.snapshots, id)
		}
	}
}

func (m *unknownDeliverySnapshotManager) create(principal, agentID, keyID, sessionName string, data *store.SessionDeliveryUnknownRead, now time.Time) (string, error) {
	if m == nil {
		return "", fmt.Errorf("snapshot signer unavailable")
	}
	if data == nil || data.Total > unknownDeliverySnapshotMaxRows {
		return "", store.ErrSessionDeliveryUnknownSnapshotTooLarge
	}
	encoded, err := jsonMarshalUnknownRows(data)
	if err != nil {
		return "", err
	}
	if len(encoded) > unknownDeliverySnapshotMaxBytes {
		return "", store.ErrSessionDeliveryUnknownSnapshotTooLarge
	}
	var idBytes [24]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return "", err
	}
	id := base64.RawURLEncoding.EncodeToString(idBytes[:])
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prune(now)
	count, used := 0, 0
	for _, snap := range m.snapshots {
		used += snap.bytes
		if snap.principal == principal {
			count++
		}
	}
	if count >= unknownDeliverySnapshotMaxPerPrincipal {
		return "", fmt.Errorf("snapshot_principal_limit")
	}
	if used+len(encoded) > unknownDeliverySnapshotMaxBytes {
		return "", fmt.Errorf("snapshot_global_budget")
	}
	m.snapshots[id] = &unknownDeliverySnapshot{id: id, principal: principal, agentID: agentID, keyID: keyID, sessionName: sessionName, createdAt: now, data: data, bytes: len(encoded)}
	return id, nil
}

func jsonMarshalUnknownRows(data *store.SessionDeliveryUnknownRead) ([]byte, error) {
	// Use the wire-shaped fields, excluding any future internal store columns.
	rows := make([]map[string]any, 0, len(data.Rows))
	for _, row := range data.Rows {
		rows = append(rows, map[string]any{"id": row.ID, "source_message_id": row.SourceMessageID, "state": row.State, "created_at": row.CreatedAt, "updated_at": row.UpdatedAt, "ack_protocol": row.AckProtocol, "processing_mode": row.ProcessingMode, "ack_generation": row.AckGeneration, "injected_at": row.InjectedAt, "turn_id": row.TurnID, "turn_outcome": row.TurnOutcome, "source_agent_id": row.SourceAgentID, "target_agent_id": row.TargetAgentID, "last_error": row.LastError, "lease_until": row.LeaseUntil, "processed_at": row.ProcessedAt})
	}
	return json.Marshal(rows)
}

func (m *unknownDeliverySnapshotManager) cursor(id, principal, agentID string, offset int) string {
	message := fmt.Sprintf("%s\x00%s\x00%s\x00%d", id, principal, agentID, offset)
	mac := hmac.New(sha256.New, m.key[:])
	_, _ = mac.Write([]byte(message))
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))))
}

func (m *unknownDeliverySnapshotManager) parseCursor(cursor, principal, agentID string) (string, int, *unknownDeliverySnapshot, error) {
	if m == nil {
		return "", 0, nil, fmt.Errorf("snapshot signer unavailable")
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return "", 0, nil, fmt.Errorf("invalid_cursor")
	}
	parts := strings.SplitN(string(raw), ".", 2)
	if len(parts) != 2 {
		return "", 0, nil, fmt.Errorf("invalid_cursor")
	}
	offset, err := strconv.Atoi(parts[0])
	if err != nil || offset < 0 {
		return "", 0, nil, fmt.Errorf("invalid_cursor")
	}
	proof, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", 0, nil, fmt.Errorf("invalid_cursor")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m == nil {
		return "", 0, nil, fmt.Errorf("snapshot signer unavailable")
	}
	m.prune(time.Now().UTC())
	for id, snap := range m.snapshots {
		if snap.principal != principal || snap.agentID != agentID {
			continue
		}
		message := fmt.Sprintf("%s\x00%s\x00%s\x00%d", id, principal, agentID, offset)
		mac := hmac.New(sha256.New, m.key[:])
		_, _ = mac.Write([]byte(message))
		if hmac.Equal(proof, mac.Sum(nil)) {
			return id, offset, snap, nil
		}
	}
	return "", 0, nil, fmt.Errorf("snapshot_expired")
}

func (m *unknownDeliverySnapshotManager) page(id, principal, agentID, state string, offset, limit int, snap *unknownDeliverySnapshot) ([]store.SessionDeliveryUnknownReadRow, string, int, error) {
	if limit < 1 || limit > 100 {
		return nil, "", 0, fmt.Errorf("invalid_limit")
	}
	if state != "" && state != "admission_unknown" && state != "injected" && state != "delivered" {
		return nil, "", 0, fmt.Errorf("invalid_state")
	}
	if snap == nil || snap.id != id || snap.principal != principal || snap.agentID != agentID {
		return nil, "", 0, fmt.Errorf("snapshot_expired")
	}
	rows := snap.data.Rows
	if offset > len(rows) {
		return nil, "", 0, fmt.Errorf("invalid_cursor")
	}
	selected := make([]store.SessionDeliveryUnknownReadRow, 0, limit)
	index := offset
	for index < len(rows) && len(selected) < limit {
		row := rows[index]
		index++
		if state == "" || row.State == state {
			selected = append(selected, row)
		}
	}
	next := ""
	if index < len(rows) {
		next = m.cursor(id, principal, agentID, index)
	}
	return selected, next, index, nil
}

func sortUnknownDeliveryRows(rows []store.SessionDeliveryUnknownReadRow) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].TimeValid != rows[j].TimeValid {
			return rows[i].TimeValid
		}
		if rows[i].TimeValid && !rows[i].CreatedTime.Equal(rows[j].CreatedTime) {
			return rows[i].CreatedTime.Before(rows[j].CreatedTime)
		}
		return rows[i].ID < rows[j].ID
	})
}

func unknownSnapshotCursorOffset(cursor string) (int, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, fmt.Errorf("invalid_cursor")
	}
	parts := strings.SplitN(string(raw), ".", 2)
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid_cursor")
	}
	offset, err := strconv.Atoi(parts[0])
	if err != nil || offset < 0 {
		return 0, fmt.Errorf("invalid_cursor")
	}
	return offset, nil
}
