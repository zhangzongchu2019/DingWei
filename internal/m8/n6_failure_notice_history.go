package m8

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/store"
	"github.com/zhangzongchu2019/dingwei/internal/subagent"
)

type n6FailureNoticeHistoryRepository interface {
	ClaimHubFailureNoticeViews(context.Context, time.Time, time.Duration, int) ([]store.HubFailureNoticeView, error)
	CompleteHubFailureNoticeView(context.Context, string, time.Time) error
	RetryHubFailureNoticeView(context.Context, string, string, time.Time, time.Duration) error
}

const n6HistoryProjectPoll = time.Second

var (
	errN6HistoryDisabled = errors.New("n6 history disabled")
	errN6HistoryIdentity = errors.New("n6 history identity unavailable")
)

func n6HistoryRetryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := time.Second * time.Duration(1<<min(attempt-1, 9))
	if d > 10*time.Minute {
		return 10 * time.Minute
	}
	return d
}

// StartFailureNoticeHistoryProjector starts the durable SQLite-outbox to
// owner-scoped History DB projection. It is deliberately independent of the
// helper system-notice consumer and never writes to session_delivery.
func (h *Hub) StartFailureNoticeHistoryProjector(ctx context.Context) bool {
	if h == nil || h.Repo == nil || h.SessionHistory == nil {
		return false
	}
	repo, ok := h.Repo.(n6FailureNoticeHistoryRepository)
	if !ok {
		return false
	}
	return h.backgroundWork("n6_failure_notice_history", func() {
		h.runFailureNoticeHistoryProjector(ctx, repo)
	})
}

func (h *Hub) runFailureNoticeHistoryProjector(ctx context.Context, repo n6FailureNoticeHistoryRepository) {
	ticker := time.NewTicker(n6HistoryProjectPoll)
	defer ticker.Stop()
	for {
		if err := h.projectFailureNoticeHistoryBatch(ctx, repo); err != nil && ctx.Err() == nil {
			log.Printf("n6_history_projection_worker_error error_class=store")
		}
		select {
		case <-ctx.Done():
			return
		case <-h.backgroundContext().Done():
			return
		case <-ticker.C:
		}
	}
}

func (h *Hub) projectFailureNoticeHistoryBatch(ctx context.Context, repo n6FailureNoticeHistoryRepository) error {
	return h.projectFailureNoticeHistoryBatchAt(ctx, repo, h.now().UTC())
}

func (h *Hub) projectFailureNoticeHistoryBatchAt(ctx context.Context, repo n6FailureNoticeHistoryRepository, now time.Time) error {
	now = now.UTC()
	items, err := repo.ClaimHubFailureNoticeViews(ctx, now, 30*time.Second, 20)
	if err != nil {
		return err
	}
	for _, item := range items {
		itemCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		projectErr := h.projectFailureNoticeHistoryOne(itemCtx, item)
		cancel()
		if projectErr != nil {
			class := n6HistoryProjectionErrorClass(projectErr)
			delay := n6HistoryRetryDelay(item.Attempts)
			if retryErr := repo.RetryHubFailureNoticeView(ctx, item.NoticeID, class, now, delay); retryErr != nil {
				log.Printf("n6_history_projection_gap error_class=retry_state_write_failed")
			} else {
				log.Printf("n6_history_projection_gap error_class=%s retry_after=%s", class, delay)
			}
			continue
		}
		if err := repo.CompleteHubFailureNoticeView(ctx, item.NoticeID, now); err != nil {
			// Keep the lease; after expiry, AppendIdempotent recovers the committed
			// History row and the live event can be published again by stable ID.
			log.Printf("n6_history_projection_gap error_class=completion_write_failed")
			continue
		}
	}
	return nil
}

func (h *Hub) projectFailureNoticeHistoryOne(ctx context.Context, item store.HubFailureNoticeView) error {
	if !h.SessionHistoryEnabled || h.SessionHistory == nil {
		return errN6HistoryDisabled
	}
	owner, agent, err := h.resolveN6HistoryIdentity(ctx, item)
	if err != nil {
		return errN6HistoryIdentity
	}
	event, err := item.EventJSON()
	if err != nil {
		return err
	}
	if _, err := h.SessionHistory.AppendIdempotent(ctx, owner, agent, item.SenderSession, item.NoticeID, "error", event, item.CreatedAt); err != nil {
		return err
	}
	// Publish only after durable History commit. A crash before outbox completion
	// may publish the same ID again; the renderer's message-ID dedup handles it.
	h.publishSessionEvent(item.SenderKeyID, item.SenderSession, string(event))
	return nil
}

func (h *Hub) resolveN6HistoryIdentity(ctx context.Context, item store.HubFailureNoticeView) (string, string, error) {
	if h.Onboarding != nil {
		if h.Identity == nil {
			return "", "", errN6HistoryIdentity
		}
		// New-platform notices are attached to the immutable identity captured
		// when the source delivery was enqueued. Never resolve a pending root
		// notice through today's session endpoint: a same-name re-enrollment is
		// a different principal and must not inherit the old notice.
		if item.SenderAgentID != "" {
			ag, err := h.Identity.Store.GetAgent(ctx, item.SenderAgentID)
			if err != nil || ag == nil || !strings.EqualFold(ag.OwnerLC, strings.TrimPrefix(item.SenderKeyID, "u_")) {
				return "", "", errN6HistoryIdentity
			}
			if strings.TrimSpace(item.SenderRouteJSON) != "" {
				var route subagent.DeliveryRoute
				if err := json.Unmarshal([]byte(item.SenderRouteJSON), &route); err != nil || route.From == nil || route.From.RootID != ag.ID {
					return "", "", errN6HistoryIdentity
				}
			}
			return AgentKeyID(ag.OwnerLC), ag.ID, nil
		}
		fullName := ""
		rootAgentID := ""
		if strings.TrimSpace(item.SenderRouteJSON) != "" {
			var route subagent.DeliveryRoute
			if err := json.Unmarshal([]byte(item.SenderRouteJSON), &route); err != nil || route.From == nil {
				return "", "", errN6HistoryIdentity
			}
			scope := route.From
			parsed, err := subagent.Parse(scope.FullName, "")
			if err != nil || len(parsed.Path) == 0 || scope.RootID == "" || scope.NodeID == "" || scope.Generation < 1 ||
				subagent.FullName(parsed.Root+"."+parsed.Owner, parsed.Path) != scope.FullName ||
				item.SenderSession != parsed.Root {
				return "", "", errN6HistoryIdentity
			}
			fullName = parsed.Root + "." + parsed.Owner
			rootAgentID = scope.RootID
		} else {
			// Root notices created before stable sender IDs were persisted cannot
			// be safely rebound by endpoint name. Leave them pending for explicit
			// operator handling rather than risk attribution to a replacement.
			return "", "", errN6HistoryIdentity
		}
		if fullName == "" {
			return "", "", errN6HistoryIdentity
		}
		ag, user, err := h.Identity.ResolveFullName(ctx, fullName)
		if err != nil || ag == nil || user == nil || !strings.EqualFold(user.UserIDLC(), strings.TrimPrefix(item.SenderKeyID, "u_")) {
			return "", "", errN6HistoryIdentity
		}
		if rootAgentID != "" && ag.ID != rootAgentID {
			return "", "", errN6HistoryIdentity
		}
		return AgentKeyID(ag.OwnerLC), ag.ID, nil
	}
	endpoints, err := h.Repo.ListSessionEndpoints(ctx)
	if err != nil {
		return "", "", err
	}
	for _, endpoint := range endpoints {
		if endpoint.KeyID == item.SenderKeyID && endpoint.SessionName == item.SenderSession && endpoint.OwnerKey != "" {
			return endpoint.OwnerKey, item.SenderKeyID, nil
		}
	}
	return "", "", errN6HistoryIdentity
}

func n6HistoryProjectionErrorClass(err error) string {
	switch {
	case errors.Is(err, errN6HistoryDisabled):
		return "history_disabled"
	case errors.Is(err, store.ErrSessionHistoryDisabled):
		return "history_disabled"
	case errors.Is(err, errN6HistoryIdentity):
		return "identity_unavailable"
	default:
		return "append_failed"
	}
}
