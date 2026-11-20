package m8

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// S-C5-ARCHIVE 投影面（C5A-003/004/005）。归档行本体在应用库 dead＋标记列；
// 本文件只做三件显示投影：inbox_lag 计数扣减、逐件状态 archived 阶段、
// 回放出口把归档件的旧 delivery_update 改写为终态 archived。实时 claim／send
// 热路径零改动；归档件不被 claim／重投／续租由 dead 终态在既有查询内保证。
const deliveryArchiveReason = "archived_pre_upgrade"

// sessionDeliveryArchiveReader 是可选存储能力（*SQLite 实现）；测试替身未实现
// 时保持现状投影，与旧二进制回退行为一致。
type sessionDeliveryArchiveReader interface {
	ArchivedSessionDeliveryTimesAmong(ctx context.Context, keyID, sessionName string, ids []string) (map[string]time.Time, error)
	GetSessionDeliveryArchive(ctx context.Context, id string) (*store.SessionDeliveryArchiveInfo, error)
}

// archivedDeliveryTimes 查询失败时返回 nil＝保持 helper 自报现状（仅显示面，
// 无授权语义；不因查询故障放大或缩小投递状态）。
func (h *Hub) archivedDeliveryTimes(ctx context.Context, keyID, sessionName string, ids []string) map[string]time.Time {
	if h.Repo == nil || len(ids) == 0 {
		return nil
	}
	repo, ok := h.Repo.(sessionDeliveryArchiveReader)
	if !ok {
		return nil
	}
	times, err := repo.ArchivedSessionDeliveryTimesAmong(ctx, keyID, sessionName, ids)
	if err != nil {
		return nil
	}
	return times
}

func (h *Hub) sessionDeliveryArchiveInfo(ctx context.Context, id string) *store.SessionDeliveryArchiveInfo {
	if h.Repo == nil {
		return nil
	}
	repo, ok := h.Repo.(sessionDeliveryArchiveReader)
	if !ok {
		return nil
	}
	info, err := repo.GetSessionDeliveryArchive(ctx, id)
	if err != nil {
		return nil
	}
	return info
}

// rewriteArchivedDeliveryReplay 在回放出口（晚订阅整份／断线 from-seq 补缺）
// 把归档件的 delivery_update 改写为终态 archived 投影：清除 unknown／可重发
// reason 与重试授权元数据，渲染器据此移出 unknown 跟踪并显示归档标签。
// 只解析回放窗内疑似 delivery_update 的条目（字符串预筛＋有界 ID 集一次索引
// 查询）；实时事件不改写（归档后 ACK 路径对 dead＋非法 reason 一律拒收）。
func (h *Hub) rewriteArchivedDeliveryReplay(ctx context.Context, keyID, sessionName string, replay []sessionSeqEvent) []sessionSeqEvent {
	type candidate struct {
		index int
		id    string
	}
	var candidates []candidate
	var ids []string
	seen := map[string]bool{}
	for index, ev := range replay {
		if !strings.Contains(ev.Data, `"kind":"delivery_update"`) {
			continue
		}
		var event map[string]any
		if json.Unmarshal([]byte(ev.Data), &event) != nil || event["kind"] != "delivery_update" {
			continue
		}
		id, _ := event["observed_delivery_id"].(string)
		if !inboxDeliveryID.MatchString(id) {
			continue
		}
		candidates = append(candidates, candidate{index: index, id: id})
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return replay
	}
	times := h.archivedDeliveryTimes(ctx, keyID, sessionName, ids)
	if len(times) == 0 {
		return replay
	}
	out := append([]sessionSeqEvent(nil), replay...)
	for _, item := range candidates {
		archivedAt, ok := times[item.id]
		if !ok {
			continue
		}
		var event map[string]any
		if json.Unmarshal([]byte(replay[item.index].Data), &event) != nil {
			continue
		}
		messageID, _ := event["message_id"].(string)
		rewritten := map[string]any{
			"schema_version": "delivery.v2", "kind": "delivery_update",
			"message_id": messageID, "observed_delivery_id": item.id,
			"delivery_stage": "archived", "delivery_status": "archived",
			"reason": deliveryArchiveReason, "cancellable": false, "interruptible": false,
			"updated_at": archivedAt.UTC().Format(time.RFC3339Nano),
		}
		raw, err := json.Marshal(rewritten)
		if err != nil {
			continue
		}
		out[item.index].Data = string(raw)
	}
	return out
}
