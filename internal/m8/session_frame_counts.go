package m8

import "math"

// Fixed server-side buckets; no body, caller From, message IDs or unbounded map.
type sessionFrameKind uint8

const (
	frameOther sessionFrameKind = iota
	frameSessionEvent
	frameTerminalOutput
	frameDeliveryACK
	frameDeliveryACKV2
	frameOutbound
	frameStatus
	frameHeartbeat
	frameCapabilities
	frameInvalid
	frameReceipt
	sessionFrameKindCount
)

var sessionFrameNames = [sessionFrameKindCount]string{"other", "session_event", "terminal_output", "delivery_ack", "delivery_ack_v2", "outbound", "status_query", "session_heartbeat", "capabilities", "invalid", "receipt"}

func sessionFrameClass(kind string) sessionFrameKind {
	switch kind {
	case "session_event":
		return frameSessionEvent
	case "terminal_output":
		return frameTerminalOutput
	case "delivery_ack":
		return frameDeliveryACK
	case "delivery_ack_v2":
		return frameDeliveryACKV2
	case "":
		return frameOutbound
	case "outbound_status_v1", "delivery_status_query_v1", "delivery_status_result_v1",
		"delivery_withdraw_request_v1", "delivery_withdraw_result_v1", "delivery_withdraw_v1", "delivery_withdraw_ack_v1":
		return frameStatus
	case "session_heartbeat_v1", "session_heartbeat_result_v1":
		return frameHeartbeat
	case "session_capabilities":
		return frameCapabilities
	case "invalid":
		return frameInvalid
	case "delivery_ack_confirm", "outbound_receipt":
		return frameReceipt
	default:
		return frameOther
	}
}

type sessionFrameCounts struct{ Accepted, Handled, Abandoned, Rejected, Bytes uint64 }

func saturatingAdd(n *uint64, v uint64) {
	if math.MaxUint64-*n < v {
		*n = math.MaxUint64
	} else {
		*n += v
	}
}
func (q *sessionIngress) ingressSnapshotLocked() map[string]any {
	byType := make(map[string][5]uint64, sessionFrameKindCount)
	for i, c := range q.counts {
		if c.Accepted != 0 || c.Handled != 0 || c.Abandoned != 0 {
			byType[sessionFrameNames[i]] = [5]uint64{c.Accepted, c.Handled, c.Abandoned, c.Rejected, c.Bytes}
		}
	}
	saturated := false
	for _, c := range q.counts {
		if c.Accepted == math.MaxUint64 || c.Handled == math.MaxUint64 || c.Abandoned == math.MaxUint64 || c.Rejected == math.MaxUint64 || c.Bytes == math.MaxUint64 {
			saturated = true
		}
	}
	var totals [5]uint64
	for _, c := range q.counts {
		for i, v := range [5]uint64{c.Accepted, c.Handled, c.Abandoned, c.Rejected, c.Bytes} {
			saturatingAdd(&totals[i], v)
		}
	}
	active := q.eventActive
	if q.hasActive {
		active++
	}
	reading := 0
	if q.reading {
		reading = 1
	}
	return map[string]any{"items": q.items, "bytes": q.bytes, "queued": q.items - active - reading, "active": active, "reading": reading, "types": byType, "totals": totals, "saturated": saturated}
}
