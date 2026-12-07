// Package extconsole separates browser sessions from external-seat bearers and internal Console identities.
package extconsole

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extshared"
)

const SessionTTL = 12 * time.Hour

var (
	ErrDenied      = errors.New("external console denied")
	ErrUnavailable = errors.New("external console unavailable")
	ErrSelection   = errors.New("external console selection required")
)

// Snapshot is server-owned authorization metadata, never a browser-supplied proof.
type Snapshot struct {
	validUntil     time.Time
	checkedAt      time.Time
	SessionHash    string    `json:"-"`
	PrincipalID    string    `json:"-"`
	SeatID         string    `json:"seat_id"`
	Name           string    `json:"name"`
	AuthGeneration int64     `json:"auth_generation"`
	AGGeneration   int64     `json:"ag_generation"`
	CreatedAt      time.Time `json:"created_at"`
	ExpiresAt      time.Time `json:"expires_at"`
}

// Backend operations must check current identity/token/optional AG in a single
// transaction and re-sample the supplied clock after lock waits. They never renew
// seat tokens or create identities. Implementations must not accept a cached
// Snapshot as permission to read/write business content.
type Backend interface {
	Seats(context.Context, extshared.Principal, func() time.Time) ([]Snapshot, error)
	Create(context.Context, extshared.Principal, string, string, time.Duration, func() time.Time) (Snapshot, error)
	Resolve(context.Context, string, string, string, string, func() time.Time) (Snapshot, error)
	Revoke(context.Context, string, string, string, string, func() time.Time) error
}

type Service struct {
	Backend   Backend
	TenantKey string
	Issuer    string
	Now       func() time.Time
	Rand      io.Reader
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) configured() bool {
	return s != nil && s.Backend != nil && s.TenantKey != "" && s.Issuer != ""
}

func (s *Service) proof(p extshared.Principal) bool {
	return s.configured() && p.Provider == "feishu" && p.Issuer == s.Issuer &&
		p.TenantKey == s.TenantKey && p.Subject != "" && !strings.ContainsAny(p.Subject+p.Issuer+p.TenantKey, "|\x00")
}

func (s *Service) Seats(ctx context.Context, p extshared.Principal) ([]Snapshot, error) {
	if !s.proof(p) {
		return nil, ErrDenied
	}
	return s.Backend.Seats(ctx, p, s.now)
}

// Issue accepts only a trusted server proof. It does not mint or return a seat bearer.
func (s *Service) Issue(ctx context.Context, p extshared.Principal, seatID string) (Snapshot, string, error) {
	if !s.proof(p) || seatID == "" {
		return Snapshot{}, "", ErrDenied
	}
	b := make([]byte, 32)
	r := s.Rand
	if r == nil {
		r = rand.Reader
	}
	if _, err := io.ReadFull(r, b); err != nil {
		return Snapshot{}, "", ErrUnavailable
	}
	raw := hex.EncodeToString(b)
	snapshot, err := s.Backend.Create(ctx, p, seatID, Hash(raw), SessionTTL, s.now)
	if err != nil {
		return Snapshot{}, "", err
	}
	return snapshot, raw, nil
}

func Hash(raw string) string {
	value := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(value[:])
}

func validToken(raw string) bool {
	if len(raw) != 64 {
		return false
	}
	_, err := hex.DecodeString(raw)
	return err == nil
}

func (s *Service) Resolve(ctx context.Context, raw, target string) (Snapshot, error) {
	if !s.configured() || !validToken(raw) || target == "" {
		return Snapshot{}, ErrDenied
	}
	return s.Backend.Resolve(ctx, Hash(raw), target, s.TenantKey, s.Issuer, s.now)
}

func (s *Service) Revoke(ctx context.Context, raw, target string) error {
	if !s.configured() || !validToken(raw) || target == "" {
		return ErrDenied
	}
	return s.Backend.Revoke(ctx, Hash(raw), target, s.TenantKey, s.Issuer, s.now)
}
