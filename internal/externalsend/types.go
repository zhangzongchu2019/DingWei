// Package externalsend defines the durable external API result boundary.
// It neither authenticates a caller nor authorizes a second physical send.
package externalsend

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"regexp"
	"time"
)

var (
	ErrConflict    = errors.New("idempotency_conflict")
	ErrCapacity    = errors.New("external_result_capacity")
	ErrUnavailable = errors.New("external_result_unavailable")
	ErrExpired     = errors.New("external_result_expired")
	ErrState       = errors.New("external_result_state")
)

const (
	Preparing = "preparing"
	Queued    = "queued"
	Sending   = "sending"
	Sent      = "external_sent"
	Rejected  = "rejected"
	Unknown   = "unknown"
	Retention = 30 * 24 * time.Hour
)

var hex32 = regexp.MustCompile(`^[0-9a-f]{32}$`)
var hex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Key contains authenticated stable identities, never names claimed in JSON.
type Key struct{ Sender, Owner, Source string }

func (k Key) Valid() bool {
	return len(k.Sender) > 0 && len(k.Sender) <= 256 && len(k.Owner) > 0 && len(k.Owner) <= 256 && hex32.MatchString(k.Source)
}

// Hash is also the permanent, body-free and identity-free tombstone key.
func (k Key) Hash() []byte {
	h := sha256.New()
	h.Write([]byte("external-send-key-v1"))
	for _, s := range []string{k.Sender, k.Owner, k.Source} {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(s)))
		h.Write(n[:])
		h.Write([]byte(s))
	}
	return h.Sum(nil)
}
func (k Key) HashString() string { return hex.EncodeToString(k.Hash()) }
func ValidDigest(s string) bool  { return hex64.MatchString(s) }

type Limits struct{ Total, PerSender, Pending int }

func DefaultLimits() Limits { return Limits{65536, 4096, 256} }
func (l Limits) Valid() bool {
	return l.Total > 0 && l.Total <= 1000000 && l.PerSender > 0 && l.PerSender <= l.Total && l.Pending > 0 && l.Pending <= l.PerSender
}

type Record struct {
	Key                                                                    Key
	JobID, RequestDigest, SemanticDigest, CredentialHash                   string
	PayloadHMAC, Bot, App, Tenant, Epoch, Recipient, ChatType, FR1IntentID string
	KeyVersion                                                             int
	State, Attempt, MessageID, Reason                                      string
	CreatedMS, UpdatedMS, SendStartedMS, APIReturnedMS, CommittedMS        int64
}
