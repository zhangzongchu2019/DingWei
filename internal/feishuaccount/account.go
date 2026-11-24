// Package feishuaccount holds optional observations, never authentication or contact permission.
package feishuaccount

import (
	"context"
	"errors"
	"log"
	"strings"
	"sync"
	"time"
)

const Retention = 30 * 24 * time.Hour

var ErrDenied = errors.New("account_observation_denied")
var ErrConflict = errors.New("account_observation_conflict")

type Proof struct{ Kind, Issuer, AuthorityRef, Owner, App, Tenant, Subject, UnionID, Epoch string }

func (Proof) String() string   { return "[verified-account-proof]" }
func (Proof) GoString() string { return "[verified-account-proof]" }

type Record struct {
	Proof
	VerifiedAt, LastSeen time.Time
}
type View struct {
	Source       string     `json:"source"`
	SourceIssuer string     `json:"source_issuer"`
	App          string     `json:"app_id,omitempty"`
	Status       string     `json:"status"`
	OpenID       string     `json:"open_id_masked"`
	UnionID      string     `json:"union_id_masked"`
	VerifiedAt   *time.Time `json:"verified_at,omitempty"`
	LastSeen     *time.Time `json:"last_seen_at,omitempty"`
}
type Repository interface {
	Observe(context.Context, Proof, time.Time) error
	List(context.Context, string, time.Time) ([]Record, error)
	Cleanup(context.Context, time.Time, int) error
}
type Service struct {
	Store     Repository
	Enabled   bool
	CheckBot  func(context.Context, Proof) error
	Now       func() time.Time
	LogResult func(string)
	mu        sync.Mutex
	lastLog   time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// ObserveVerifiedAccount accepts server proofs only. It never returns an error to login.
// No token, message body or raw profile is accepted or queued by this interface.
func (s *Service) ObserveVerifiedAccount(ctx context.Context, p Proof) {
	if s == nil || !s.Enabled || s.Store == nil {
		return
	}
	work, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	var err error
	if !valid(p) {
		err = ErrDenied
	} else if p.Kind == "bot" {
		if s.CheckBot == nil {
			err = ErrDenied
		} else {
			err = s.CheckBot(work, p)
		}
	}
	if err == nil {
		err = s.Store.Observe(work, p, s.now())
	}
	if err != nil {
		result := "unavailable"
		if errors.Is(err, ErrDenied) {
			result = "denied"
		}
		if errors.Is(err, ErrConflict) {
			result = "conflict"
		}
		s.report(result)
	}
}

func (s *Service) report(result string) {
	s.mu.Lock()
	now := s.now()
	emit := s.lastLog.IsZero() || now.Sub(s.lastLog) >= time.Minute
	if emit {
		s.lastLog = now
	}
	s.mu.Unlock()
	if emit {
		if s.LogResult != nil {
			s.LogResult(result)
		} else {
			log.Printf("feishu-account observation result=%s", result)
		}
	}
}
func valid(p Proof) bool {
	if p.Kind != "bot" && p.Kind != "oauth" {
		return false
	}
	for _, v := range []string{p.Issuer, p.AuthorityRef, p.Owner, p.App, p.Tenant, p.Subject} {
		if v == "" || len(v) > 512 || strings.ContainsAny(v, "\x00\r\n") {
			return false
		}
	}
	if len(p.UnionID) > 512 || strings.ContainsAny(p.UnionID, "\x00\r\n") {
		return false
	}
	return (p.Kind == "oauth" && p.Issuer == p.App) || (p.Kind == "bot" && p.Epoch != "")
}
func Mask(v string) string {
	if v == "" {
		return "未获取"
	}
	r := []rune(v)
	if len(r) < 12 {
		return "****"
	}
	prefix := 3
	if strings.HasPrefix(v, "ou_") || strings.HasPrefix(v, "on_") {
		prefix = 3
	}
	return string(r[:prefix]) + "****" + string(r[len(r)-4:])
}
func (s *Service) List(ctx context.Context, owner string) ([]View, error) {
	if s == nil || s.Store == nil {
		return []View{}, nil
	}
	rows, err := s.Store.List(ctx, owner, s.now())
	if err != nil {
		return nil, err
	}
	views := make([]View, 0, len(rows))
	for _, r := range rows {
		if r.Owner != owner {
			continue
		}
		status := "OAuth 已验证；机器人收件地址未验证"
		if r.Kind == "bot" {
			if s.CheckBot == nil || s.CheckBot(ctx, r.Proof) != nil {
				continue
			}
			status = "机器人域已验证"
		}
		if r.Kind == "bound" {
			status = "已绑定身份；域资料待下次成功认证补齐"
		}
		v := View{Source: r.Kind, SourceIssuer: r.Issuer, App: r.App, Status: status, OpenID: Mask(r.Subject), UnionID: Mask(r.UnionID)}
		if !r.VerifiedAt.IsZero() {
			t := r.VerifiedAt
			v.VerifiedAt = &t
		}
		if !r.LastSeen.IsZero() {
			t := r.LastSeen
			v.LastSeen = &t
		}
		views = append(views, v)
	}
	return views, nil
}
func (s *Service) Maintain(ctx context.Context) {
	if s == nil || s.Store == nil {
		return
	}
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	s.maintainTicks(ctx, tick.C)
}
func (s *Service) maintainTicks(ctx context.Context, ticks <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ticks:
			if !ok {
				return
			}
			work, cancel := context.WithTimeout(ctx, 2*time.Second)
			if err := s.Store.Cleanup(work, s.now(), 200); err != nil {
				s.report("cleanup_unavailable")
			}
			cancel()
		}
	}
}
