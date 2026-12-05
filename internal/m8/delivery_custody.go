package m8

import (
	"context"
	"errors"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/subagent"
)

type deliveryCustodyRepository interface {
	ListUnreceivedSessionDeliveries(context.Context, string, int) ([]model.SessionDelivery, error)
	TerminateUnreceivedSessionDelivery(context.Context, model.SessionDelivery, string, time.Time) (*model.SessionDelivery, bool, error)
}

// checkDeliveryCustody only strengthens delivery-time checks for immutable
// identities already stored at acceptance. No name re-resolution or new grants.
// Storage faults remain errors, never evidence of deletion or revocation.
func (h *Hub) checkDeliveryCustody(ctx context.Context, d *model.SessionDelivery, c *sessionClient) error {
	if d == nil || d.SourceType == "failure_notice" || d.TargetAgentID == "" {
		return nil
	}
	if h.Identity == nil || h.Identity.Store == nil {
		return errors.New("delivery identity registry unavailable")
	}
	target, err := h.Identity.Store.GetAgent(ctx, d.TargetAgentID)
	if errors.Is(err, identity.ErrNotFound) {
		return subagent.Fail("not_found", "immutable target absent")
	}
	if err != nil {
		return err
	}
	if target == nil {
		return errors.New("delivery target lookup incomplete")
	}
	if target.ID != d.TargetAgentID || AgentKeyID(target.OwnerLC) != d.KeyID || target.NameLC() != d.SessionName || (c != nil && c.metricsAgentID != "" && c.metricsAgentID != d.TargetAgentID) {
		return subagent.Fail("generation_mismatch", "immutable target binding changed")
	}
	if target.State != identity.AgentActive || target.Origin == identity.OriginExternal {
		return errOutboundDenied
	}
	owner, err := h.Identity.Store.GetUser(ctx, target.OwnerLC)
	if errors.Is(err, identity.ErrNotFound) {
		return errOutboundDenied
	}
	if err != nil {
		return err
	}
	if owner == nil {
		return errors.New("delivery owner lookup incomplete")
	}
	if owner.State != identity.UserActive {
		return errOutboundDenied
	}
	if d.SourceAgentID == "" {
		return nil
	}
	source, err := h.Identity.Store.GetAgent(ctx, d.SourceAgentID)
	if errors.Is(err, identity.ErrNotFound) {
		return errOutboundDenied
	}
	if err != nil {
		return err
	}
	if source == nil {
		return errors.New("delivery source lookup incomplete")
	}
	if source.ID != d.SourceAgentID || source.State != identity.AgentActive {
		return errOutboundDenied
	}
	user, err := h.Identity.Store.GetUser(ctx, source.OwnerLC)
	if errors.Is(err, identity.ErrNotFound) {
		return errOutboundDenied
	}
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("delivery source owner lookup incomplete")
	}
	if user.State != identity.UserActive {
		return errOutboundDenied
	}
	allowed, err := h.Identity.AgentsCanCommunicate(ctx, source, target)
	if err != nil {
		return err
	}
	if !allowed {
		return errOutboundDenied
	}
	return nil
}

// Called only by the Hub lifecycle maintenance worker, never ACK/status/lease
// callers. A bounded page and overall budget prevent an offline identity store
// or very large backlog from monopolizing maintenance or a business connection.
func (h *Hub) revalidateDeliveryCustody(ctx context.Context) {
	repo, ok := h.Repo.(deliveryCustodyRepository)
	if !ok || h.Identity == nil || !h.deliveryCustodyMu.TryLock() {
		return
	}
	defer h.deliveryCustodyMu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := repo.ListUnreceivedSessionDeliveries(ctx, h.deliveryCustodyCursor, 100)
	if err != nil {
		return
	}
	for _, d := range rows {
		if ctx.Err() != nil {
			return
		}
		decision := h.checkDeliveryCustody(ctx, &d, nil)
		if subAgentPermanent(decision) {
			ended, changed, err := repo.TerminateUnreceivedSessionDelivery(ctx, d, subAgentErrorCode(decision), h.now())
			if err != nil {
				return
			}
			if changed {
				h.publishDeliveryUpdateForDelivery(*ended, "dead", "hub_received", "failed", ended.LastError)
				h.drainDurableFailureNotice(ctx, *ended)
			}
		}
		h.deliveryCustodyCursor = d.ID
	}
	if len(rows) < 100 {
		h.deliveryCustodyCursor = ""
	}
}
