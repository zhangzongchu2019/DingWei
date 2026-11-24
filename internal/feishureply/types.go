// Package feishureply owns the Phase 1 A journal. It never sends network traffic.
package feishureply

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
)

var (
	ErrDenied   = errors.New("fr1_denied")
	ErrMissing  = errors.New("fr1_missing")
	ErrUnknown  = errors.New("fr1_unknown")
	ErrConflict = errors.New("fr1_conflict")
	ErrCapacity = errors.New("fr1_fence_capacity")
)

const FenceCapacity int64 = 1000000
const KeyVersion = "fr1-hmac-v1"
const Retention = 7 * 24 * time.Hour

type Domain struct {
	AppID  string `json:"app_id"`
	Tenant string `json:"tenant_key"`
	Epoch  string `json:"epoch"`
}
type Scope struct{ Bot, App, Tenant, Epoch string }

func (s Scope) Valid() bool { return token(s.Bot) && token(s.App) && token(s.Tenant) && token(s.Epoch) }
func token(s string) bool {
	if s == "" || len(s) > 256 || strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if r < 33 || r == 127 {
			return false
		}
	}
	return true
}

// ParseDomains rejects duplicate keys at both levels; encoding/json alone does not.
func ParseDomains(raw string) (map[string]Domain, error) {
	if len(raw) > 65536 {
		return nil, ErrDenied
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	t, e := dec.Token()
	if e != nil || t != json.Delim('{') {
		return nil, ErrDenied
	}
	out := map[string]Domain{}
	for dec.More() {
		k, e := dec.Token()
		if e != nil {
			return nil, ErrDenied
		}
		key, ok := k.(string)
		if !ok || !token(key) {
			return nil, ErrDenied
		}
		if _, ok = out[key]; ok {
			return nil, ErrConflict
		}
		t, e = dec.Token()
		if e != nil || t != json.Delim('{') {
			return nil, ErrDenied
		}
		fields := map[string]string{}
		for dec.More() {
			n, e := dec.Token()
			if e != nil {
				return nil, ErrDenied
			}
			name, ok := n.(string)
			if !ok {
				return nil, ErrDenied
			}
			if _, ok = fields[name]; ok {
				return nil, ErrConflict
			}
			if name != "app_id" && name != "tenant_key" && name != "epoch" {
				return nil, ErrDenied
			}
			var v string
			if dec.Decode(&v) != nil || !token(v) {
				return nil, ErrDenied
			}
			fields[name] = v
		}
		if _, e = dec.Token(); e != nil {
			return nil, ErrDenied
		}
		d := Domain{fields["app_id"], fields["tenant_key"], fields["epoch"]}
		if !(Scope{key, d.AppID, d.Tenant, d.Epoch}).Valid() {
			return nil, ErrDenied
		}
		out[key] = d
	}
	if _, e = dec.Token(); e != nil {
		return nil, ErrDenied
	}
	if _, e = dec.Token(); e != io.EOF {
		return nil, ErrDenied
	}
	if len(out) == 0 {
		return nil, ErrDenied
	}
	return out, nil
}

// Payload is exactly the final redacted/rendered transport request, not input JSON.
type Payload struct{ Channel, ToID, ToType, Text string }
type Intent struct {
	SenderCredential                                     string
	ID, SourceID, SenderAgentID, OwnerLC                 string
	Scope                                                Scope
	Recipient, RecipientUserLC, ChatID, HMAC, KeyVersion string
	State, AttemptID, MessageID                          string
	CreatedAt, ExpiresAt                                 time.Time
}
type Operation struct {
	ID                                                                                 string
	Scope                                                                              Scope
	InboundID, IntentID, PrincipalLC, TargetAgentID, HMAC, Decision, State, DeliveryID string
	CreatedAt, ExpiresAt                                                               time.Time
}

func ID() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func Digest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

// OperationID keeps lookup and Decide on the same immutable domain key.
func OperationID(scope Scope, inboundID string) string {
	return Digest(scope.Bot + "\x00" + scope.App + "\x00" + scope.Tenant + "\x00" + inboundID)
}
func Signature(key []byte, scope Scope, sender, owner string, p Payload) string {
	// Fixed struct field order and JSON escaping produce a single canonical wire.
	raw, _ := json.Marshal(struct {
		Purpose       string
		Scope         Scope
		Sender, Owner string
		Payload       Payload
	}{KeyVersion, scope, sender, owner, p})
	m := hmac.New(sha256.New, key)
	m.Write(raw)
	return hex.EncodeToString(m.Sum(nil))
}
func DeriveKey(serverKey string) ([]byte, error) {
	if len(serverKey) < 16 {
		return nil, ErrDenied
	}
	m := hmac.New(sha256.New, []byte(serverKey))
	m.Write([]byte("dingwei/feishu-reply-route/" + KeyVersion))
	return m.Sum(nil), nil
}
func (o Operation) ValidTime(now time.Time) bool {
	return !o.CreatedAt.IsZero() && !o.CreatedAt.After(now.Add(120*time.Second)) && now.Sub(o.CreatedAt) <= Retention
}
func (o Operation) EqualRequest(other Operation) bool {
	return o.Scope == other.Scope && o.InboundID == other.InboundID && o.PrincipalLC == other.PrincipalLC && hmac.Equal([]byte(o.HMAC), []byte(other.HMAC))
}

// Journal is PG-backed in production; fault injection substitutes it in tests.
type Journal interface {
	CheckSchema(context.Context) error
	Enable(context.Context) error
	EverEnabled(context.Context) (bool, error)
	Prepare(context.Context, Intent) (Intent, error)
	Fence(context.Context, string) (bool, error)
	Begin(context.Context, string, string) (Intent, error)
	Get(context.Context, string) (Intent, error)
	Complete(context.Context, string, string, string) error
	Unknown(context.Context, string, string) error
	Lookup(context.Context, Scope, string) (Intent, error)
	Decide(context.Context, Operation) (Operation, error)
	GetOperation(context.Context, string) (Operation, error)
	Accept(context.Context, string, string) error
	Authorize(context.Context, string, string, string) error
	Cleanup(context.Context, time.Time, int) error
}
