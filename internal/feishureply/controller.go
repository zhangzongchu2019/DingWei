package feishureply

import (
	"context"
	"crypto/hmac"
	"errors"
	"time"
)

type Latch interface {
	RequireFR1Guard(context.Context) error
	FR1GuardRequired(context.Context) (bool, error)
}
type Controller struct {
	Reconcile   func(context.Context) error
	CheckDomain func(context.Context, Scope) error
	Journal     Journal
	Latch       Latch
	Domains     map[string]Domain
	Enabled     bool
	Key         []byte
}

func (c *Controller) Scope(bot string) (Scope, bool) {
	d, ok := c.Domains[bot]
	s := Scope{bot, d.AppID, d.Tenant, d.Epoch}
	return s, ok && s.Valid()
}
func (c *Controller) Sync(ctx context.Context) error {
	required, e := c.Latch.FR1GuardRequired(ctx)
	if e != nil {
		return e
	}
	if c.Journal == nil {
		if required || c.Enabled {
			return ErrDenied
		}
		return nil
	}
	if e = c.Journal.CheckSchema(ctx); e != nil {
		return e
	}
	ever, e := c.Journal.EverEnabled(ctx)
	if e != nil {
		return e
	}
	if required || ever || c.Enabled {
		if e = c.Latch.RequireFR1Guard(ctx); e != nil {
			return e
		}
		return c.Journal.Enable(ctx)
	}
	return nil
}
func (c *Controller) Prepare(ctx context.Context, i Intent, p Payload) (Intent, error) {
	if c.CheckDomain != nil {
		if e := c.CheckDomain(ctx, i.Scope); e != nil {
			return i, e
		}
	}
	if !c.Enabled || c.Journal == nil || len(c.Key) < 16 {
		return i, ErrDenied
	}
	s, ok := c.Scope(p.Channel)
	if !ok || s != i.Scope || p.ToID != i.Recipient || p.ToType != "personal" {
		return i, ErrDenied
	}
	// SQLite latch commits first; a PG prepare failure cannot erase this evidence.
	if e := c.Latch.RequireFR1Guard(ctx); e != nil {
		return i, e
	}
	if e := c.Journal.Enable(ctx); e != nil {
		return i, e
	}
	i.HMAC = Signature(c.Key, s, i.SenderAgentID, i.OwnerLC, p)
	i.KeyVersion = KeyVersion
	return c.Journal.Prepare(ctx, i)
}

// Send executes a guarded row. Managed means ordinary retry MUST NOT be used,
// even on a journal/transport error. Return values never promise external receipt.
func (c *Controller) Send(ctx context.Context, source, marker string, p Payload, send func(context.Context, Payload) (string, error)) (managed bool, messageID string, err error) {
	required, e := c.Latch.FR1GuardRequired(ctx)
	if e != nil {
		return true, "", e
	}
	if c.Journal == nil {
		if required || marker != "" {
			return true, "", ErrDenied
		}
		return false, "", nil
	}
	ever, e := c.Journal.EverEnabled(ctx)
	if e != nil {
		return true, "", e
	}
	if marker == "" {
		if required || ever {
			f, e := c.Journal.Fence(ctx, source)
			if e != nil {
				return true, "", e
			}
			if f {
				return true, "", ErrDenied
			}
		}
		return false, "", nil
	}
	i, e := c.Journal.Get(ctx, marker)
	if e != nil {
		return true, "", e
	}
	if i.SourceID != source || i.KeyVersion != KeyVersion || len(c.Key) < 16 || !hmac.Equal([]byte(i.HMAC), []byte(Signature(c.Key, i.Scope, i.SenderAgentID, i.OwnerLC, p))) {
		return true, "", ErrConflict
	}
	if s, ok := c.Scope(p.Channel); !ok || s != i.Scope {
		return true, "", ErrDenied
	}
	if c.CheckDomain != nil {
		if e := c.CheckDomain(ctx, i.Scope); e != nil {
			return true, "", e
		}
	}
	if i.State == "sent" {
		return true, i.MessageID, nil
	}
	if i.State != "prepared" {
		return true, "", ErrUnknown
	}
	attempt := ID()
	i, e = c.Journal.Begin(ctx, marker, attempt)
	if e != nil {
		return true, "", e
	} // commit ambiguity => NO Send
	sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	messageID, e = send(sendCtx, p)
	cancel()
	settleCtx, settleCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer settleCancel()
	if e != nil || messageID == "" {
		_ = c.Journal.Unknown(settleCtx, marker, attempt)
		return true, "", ErrUnknown
	}
	// Only receipt persistence retries. Physical Send is never retried.
	for {
		e = c.Journal.Complete(settleCtx, marker, attempt, messageID)
		if e == nil {
			return true, messageID, nil
		}
		if errors.Is(e, ErrDenied) || errors.Is(e, ErrConflict) || errors.Is(e, ErrMissing) {
			break
		}
		select {
		case <-settleCtx.Done():
			return true, "", ErrUnknown
		case <-time.After(50 * time.Millisecond):
		}
	}
	_ = c.Journal.Unknown(settleCtx, marker, attempt)
	return true, "", ErrUnknown
}
func (c *Controller) Maintain(ctx context.Context) {
	if c.Journal == nil {
		return
	}
	timer := time.NewTicker(time.Minute)
	defer timer.Stop()
	c.maintainTicks(ctx, timer.C)
}
func (c *Controller) maintainTicks(ctx context.Context, ticks <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticks:
			if c.Reconcile != nil {
				work, cancel := context.WithTimeout(ctx, 2*time.Second)
				_ = c.Reconcile(work)
				cancel()
			}
			for n := 0; n < 10; n++ {
				work, cancel := context.WithTimeout(ctx, 2*time.Second)
				e := c.Journal.Cleanup(work, now.UTC(), 200)
				cancel()
				if e != nil {
					break
				}
			}
		}
	}
}
