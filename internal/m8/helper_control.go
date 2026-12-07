package m8

import (
	"context"
	"errors"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

const helperControlMetaKey = "helper_control_v1"

func helperControlCommand(body string) string {
	switch c := strings.TrimSpace(body); c {
	case "/compact", "/clear", "/usage", "/cost":
		return c
	}
	return ""
}

// Caller-supplied claims are always replaced at the final routing boundary.
// Ingress evidence is Hub-only: client writes cannot mint the human channel.
func (h *Hub) attestHelperControl(ctx context.Context, keyID, session string, env *model.Envelope) error {
	if env.Meta == nil {
		env.Meta = map[string]any{}
	}
	delete(env.Meta, helperControlMetaKey)
	command := helperControlCommand(env.Body)
	if command == "" {
		return nil
	}
	channel := metaString(env.Meta, hubIngressMetaKey)
	if channel != hubIngressViewV2 && channel != hubIngressFeishu {
		return errors.New("helper_control_owner_required: only the owner's Console or Feishu channel may execute session control")
	}
	if h.Repo == nil && h.Identity == nil {
		return errors.New("helper_control_owner_unavailable")
	}
	owner := h.ownerKeyForKey(ctx, keyID)
	if owner == "" {
		return errors.New("helper_control_owner_unavailable")
	}
	principalOwner := ""
	if h.Identity != nil {
		var user *identity.User
		var err error
		if channel == hubIngressViewV2 {
			user, err = h.Identity.Store.GetUser(ctx, metaString(env.Meta, "console_principal_id"))
		} else {
			user, err = h.Identity.Store.ResolveIdentity(ctx, identity.Identity{Provider: "feishu", Issuer: metaString(env.Meta, "source_bot_channel_id"), Subject: firstNonEmpty(metaString(env.Meta, "source_sender_openid"), metaString(env.Meta, "source_open_id"))})
		}
		if err == nil && user != nil && user.State == identity.UserActive {
			principalOwner = user.UserIDLC()
		}
	} else if channel == hubIngressViewV2 {
		if repo, ok := h.Repo.(groupingConsoleOwnerRepository); ok {
			principalOwner, _ = repo.ResolveConsoleOwnerScope(ctx, metaString(env.Meta, "console_principal_id"))
		}
	} else if h.Repo != nil {
		members, err := h.Repo.ListMembers(ctx)
		if err == nil {
			openID := firstNonEmpty(metaString(env.Meta, "source_sender_openid"), metaString(env.Meta, "source_open_id"))
			for _, member := range members {
				if member.Active && openID != "" && member.FeishuOpenID == openID {
					principalOwner = member.OwnerKey
					break
				}
			}
		}
	}
	if principalOwner == "" || !strings.EqualFold(principalOwner, owner) {
		return errors.New("helper_control_owner_required: sender is not this seat's owner")
	}
	// Control execution has its own result, not model-admission ACK semantics.
	env.Meta["type"] = "helper_control"
	proof := map[string]any{"command": command, "channel": channel, "owner": owner, "key_id": keyID, "session": session}
	if h.Identity != nil {
		if agent, ok := h.newPlatformAgentAt(ctx, keyID, session); ok {
			proof["agent_id"] = agent.ID
		} else {
			return errors.New("helper_control_target_unavailable")
		}
	}
	env.Meta[helperControlMetaKey] = proof
	return nil
}
