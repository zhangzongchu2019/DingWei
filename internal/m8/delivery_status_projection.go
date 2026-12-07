package m8

import "github.com/zhangzongchu2019/dingwei/internal/model"

// publicDeliveryState prevents an unrecognised stored value from becoming a
// new wire enum by accident. Unknown is explicit and never a fresh queue fact.
func publicDeliveryState(state string) string {
	switch state {
	case "queued", "capability_pending", "leased", "sent", "delivered", "injected", "processed", "admission_unknown", "legacy_admission_unknown", "legacy_received", "failed", "dead", "cancelled", "archived", "withdrawing", "withdrawn":
		return state
	default:
		return "unknown"
	}
}

// publicDeliveryTerminalReason deliberately maps a small public vocabulary.
// Raw last_error may contain storage, routing or target details and is never a
// sender-facing status field.
func publicDeliveryTerminalReason(state, lastError string) any {
	switch state {
	case "cancelled":
		return "cancelled_by_authorized_view"
	case "withdrawn":
		return "withdrawn_by_sender"
	case "dead":
		if model.DeliveryFailureReasonAllowed(lastError) || lastError == "session_unavailable" {
			return lastError
		}
	}
	return nil
}
