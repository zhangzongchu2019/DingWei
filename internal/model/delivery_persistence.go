package model

import "time"

// SessionDeliveryPressureBackoff bounds queue-full polling without terminating
// the original accepted delivery or changing its ACK generation.
const SessionDeliveryPressureBackoff = 15 * time.Second

// SessionDeliveryTransientReason identifies retired automatic transport
// terminal causes. Historical stored dead rows are still readable and inert.
func SessionDeliveryTransientReason(reason string) bool {
	switch reason {
	case "queue_full", "delivery_expired", "delivery_capability_unconfirmed_expired", "retry_exhausted":
		return true
	}
	return false
}
