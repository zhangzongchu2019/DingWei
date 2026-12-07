package model

import (
	"crypto/sha256"
	"encoding/hex"
)

// FailureNoticeProvenance is set only by the Hub repository, never client metadata.
const FailureNoticeProvenance = "hub_delivery_failure_notice_v1"

func FailureNoticeDeliveryID(deliveryID string) string {
	sum := sha256.Sum256([]byte("delivery-failure-notice-v1\x00" + deliveryID))
	return "dw-dlv-failure-" + hex.EncodeToString(sum[:])
}

func DeliveryFailureReasonAllowed(reason string) bool {
	switch reason {
	case "outbound_permission_denied", "sub_agent_not_found", "sub_agent_ended", "sub_agent_generation_mismatch", "retry_exhausted", "delivery_ack_unsupported", "delivery_capability_unconfirmed_expired", "delivery_expired", "queue_full":
		return true
	}
	return false
}

// N6FailureNoticeReasonAllowed limits the new isolated system-notice queue to
// Hub-confirmed terminal failures. Historical archive markers are deliberately
// excluded: archiving old stuck rows is not a delivery failure notification.
func N6FailureNoticeReasonAllowed(reason string) bool {
	return reason == "session_unavailable"
}
