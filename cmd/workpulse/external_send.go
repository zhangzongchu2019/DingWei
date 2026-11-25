package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func configureExternalSend(ctx context.Context, h *m8.Hub, newplat bool) error {
	cfg, e := externalsend.ParseConfig(os.Getenv)
	if e != nil {
		return e
	}
	if !cfg.Enabled {
		return h.ConfigureExternalSend(ctx, cfg, nil)
	}
	if !newplat || os.Getenv("FCS_RPC_URL") != "" {
		return errors.New("external_send_native_credentials_required")
	}
	key, e := externalsend.DeriveKey(os.Getenv("WP_SECRET_KEY"))
	if e != nil {
		return e
	}
	return h.ConfigureExternalSend(ctx, cfg, key)
}

// completeExternalFact retries storage of this already observed API result,
// never the API. The original WS/task cancellation cannot discard the fact.
func completeExternalFact(s *m8.ExternalSendService, r *externalsend.Record, id string, apiMS int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	delay := 10 * time.Millisecond
	for {
		e := s.Repo.CompleteExternalSend(ctx, r.JobID, r.Attempt, id, apiMS)
		if e == nil {
			return nil
		}
		if errors.Is(e, externalsend.ErrConflict) || errors.Is(e, externalsend.ErrState) {
			return e
		}
		select {
		case <-ctx.Done():
			return externalsend.ErrUnavailable
		case <-time.After(delay):
		}
		if delay < 160*time.Millisecond {
			delay *= 2
		}
	}
}

// managed=true means the legacy automatic Fail path MUST NOT be executed.
// This wrapper also checks journal state after a queue lease/ACK failure.
func runExternalSendJob(ctx context.Context, logger *slog.Logger, q bus.Queue, gateway feishu.Gateway, fr1 *feishureply.Controller, s *m8.ExternalSendService, msg *model.Message) (managed bool) {
	if s == nil {
		return false
	}
	r, e := s.Repo.GetExternalSendJob(ctx, msg.ID)
	if e != nil {
		logger.Warn("external result lookup unavailable")
		return true
	}
	if r == nil {
		return false
	}
	ack := func() {
		finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_ = q.Ack(finish, msg.ID)
	}
	quarantine := func(attempt string) {
		finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if attempt != "" {
			_ = s.Repo.MarkExternalSendUnknown(finish, msg.ID, attempt)
		}
		_ = s.Repo.QuarantineExternalSendJob(finish, msg.ID)
	}
	if r.State == externalsend.Sent {
		ack()
		return true
	}
	if r.State != externalsend.Queued {
		quarantine("")
		return true
	}
	if !s.Config.Enabled {
		logger.Warn("external sending paused")
		return true
	}
	attempt := feishureply.ID()
	r, fresh, e := s.Repo.BeginExternalSend(ctx, msg.ID, attempt)
	if e != nil || !fresh || r == nil {
		if e != nil {
			// A CAS commit response can be lost after SQLite persisted our
			// token. Resolve only this attempt to unknown; never retry Send
			// and never quarantine a different writer's successful token.
			finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			if s.Repo.MarkExternalSendUnknown(finish, msg.ID, attempt) == nil {
				current, readErr := s.Repo.GetExternalSendJob(finish, msg.ID)
				if readErr == nil && current != nil && current.State == externalsend.Unknown && current.Attempt == attempt {
					_ = s.Repo.QuarantineExternalSendJob(finish, msg.ID)
				}
			}
			cancel()
		}
		logger.Warn("external sending fence unavailable")
		return true
	}
	out := feishu.OutMessage{BotChannelID: msg.BotChannelID, ToID: feishuIDFromEntity(*msg), ToType: string(chatTypeFromMessage(*msg)), Text: messageText(msg.Content)}
	validateCtx, validateCancel := context.WithTimeout(ctx, 2*time.Second)
	var authErr error
	if s.Validate == nil {
		authErr = errors.New("permission_denied")
	} else {
		authErr = s.Validate(validateCtx, r)
	}
	validateCancel()
	if authErr != nil || r.Bot != out.BotChannelID || r.Recipient != out.ToID || r.ChatType != out.ToType || r.FR1IntentID != msg.FR1IntentID || !externalsend.VerifyPayload(s.Key, *r, out.Text) {
		quarantine(r.Attempt)
		logger.Warn("external dispatch guard denied")
		return true
	}
	// No logs, WS writes or PG operations occur between a successful native API
	// return and the first FULL result commit. Even if storage remains unavailable,
	// return this exact msg_id to FR1 for independent, guarded result persistence.
	stored := false
	send := func(sendCtx context.Context) (string, error) {
		checkCtx, stopCheck := context.WithTimeout(sendCtx, 2*time.Second)
		authErr := s.Validate(checkCtx, r)
		stopCheck()
		if authErr != nil {
			return "", externalsend.ErrUnavailable
		}
		id, apiErr := gateway.Send(sendCtx, out)
		apiMS := time.Now().UTC().UnixMilli()
		if apiErr != nil || id == "" {
			return "", externalsend.ErrUnavailable
		}
		stored = completeExternalFact(s, r, id, apiMS) == nil
		return id, nil
	}
	var id string
	if fr1 == nil {
		e = errors.New("external_send_fr1_guard_required")
	} else {
		var guarded bool
		guarded, id, e = fr1.Send(ctx, msg.ID, msg.FR1IntentID, feishureply.Payload{Channel: out.BotChannelID, ToID: out.ToID, ToType: out.ToType, Text: out.Text}, func(callCtx context.Context, _ feishureply.Payload) (string, error) { return send(callCtx) })
		if !guarded && e == nil {
			sendCtx, stop := context.WithTimeout(ctx, 10*time.Second)
			id, e = send(sendCtx)
			stop()
		}
	}
	if id != "" && !stored {
		_ = completeExternalFact(s, r, id, time.Now().UTC().UnixMilli())
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	current, readErr := s.Repo.GetExternalSendJob(finish, r.JobID)
	if readErr == nil && current != nil && current.State == externalsend.Sent {
		ack()
		if e != nil {
			logger.Warn("external API accepted; reply mapping settlement pending")
		} else {
			logger.Info("external API acceptance persisted")
		}
		return true
	}
	_ = s.Repo.MarkExternalSendUnknown(finish, r.JobID, r.Attempt)
	_ = s.Repo.QuarantineExternalSendJob(finish, r.JobID)
	logger.Warn("external API result unknown") // fixed text, no body/ID/error details
	return true
}
