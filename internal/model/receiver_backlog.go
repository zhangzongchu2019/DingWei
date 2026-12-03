package model

import "time"

// ReceiverBacklog is the additive, aggregate-only P2a receipt contract. Null is
// unknown, never an implicit fresh zero. No identities, epochs or message IDs.
type ReceiverBacklog struct {
	HubQueued               *int64  `json:"hub_queued"`
	ReceiverLocalPending    *int64  `json:"receiver_local_pending"`
	ReceiverBusy            *bool   `json:"receiver_busy"`
	ReceiverLongTurn        *bool   `json:"receiver_long_turn"`
	OldestPendingAgeSeconds *int64  `json:"oldest_pending_age_seconds"`
	AsOf                    *string `json:"as_of"`
	Stale                   bool    `json:"stale"`
}

// DeliveryBacklogCounts is an internal read projection, not a state transition.
type DeliveryBacklogCounts struct {
	Queued       int64
	Oldest       *time.Time
	UnknownScope bool
}
