package identity

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"golang.org/x/text/unicode/norm"
)

const SendTargetLimit = 4096
const SendTargetCandidateLimit = 32

var ErrSendTargetUnavailable = errors.New("target_directory_unavailable")
var ErrSendTargetTooLarge = errors.New("target_directory_too_large")

// SendTarget is a checked identity, never an authority token. Enqueue must
// recheck the current group/identity/route in its owning transaction.
type SendTarget struct {
	AgentID     string      `json:"agent_id"`
	FullName    string      `json:"full_name"`
	Name        string      `json:"name"`
	DisplayName string      `json:"display_name,omitempty"`
	AGCodes     []string    `json:"ag_codes,omitempty"`
	Origin      AgentOrigin `json:"origin"`
}
type SendTargetResult struct {
	Status     string       `json:"status"`
	Target     *SendTarget  `json:"target,omitempty"`
	Candidates []SendTarget `json:"candidates,omitempty"`
	Total      int          `json:"total,omitempty"`
}

type sendTargetRouteStore interface {
	SendTargetAllowed(context.Context, string, string, extshared.Routing, string, time.Time) (bool, error)
}
type sendTargetAGStore interface {
	SendTargetAGCodes(context.Context, string, time.Time) ([]string, error)
}

func validSendTargetInput(input string) bool {
	if input == "" || len(input) > 512 || !utf8.ValidString(input) {
		return false
	}
	for _, r := range input {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return !strings.HasPrefix(input, "#") && !strings.HasPrefix(input, "@")
}
func (s *Service) sendTargetAllowed(ctx context.Context, source, target *Agent, choice extshared.Routing) (bool, error) {
	if source == nil || target == nil || source.State != AgentActive || target.State != AgentActive {
		return false, nil
	}
	if source.ID == target.ID {
		return choice.Mode == "" || choice.Mode == "direct", nil
	}
	if choice.Mode == "" {
		choice.Mode = "direct"
	}
	if !choice.Valid() {
		return false, nil
	}
	if store, ok := s.Store.(sendTargetRouteStore); ok {
		return store.SendTargetAllowed(ctx, source.ID, target.ID, choice, s.CommunicationTenantKey, s.Now())
	}
	if choice.Mode != "direct" {
		return false, nil
	}
	return s.AgentsCanCommunicate(ctx, source, target)
}
func (s *Service) checkedSendTarget(ctx context.Context, source, target *Agent, choice extshared.Routing) (*SendTarget, error) {
	ok, err := s.sendTargetAllowed(ctx, source, target, choice)
	if err != nil {
		return nil, ErrSendTargetUnavailable
	}
	if !ok {
		return nil, nil
	}
	u, err := s.Store.GetUser(ctx, target.OwnerLC)
	if err != nil {
		return nil, ErrSendTargetUnavailable
	}
	if u.State != UserActive {
		return nil, nil
	}
	display := target.DisplayName
	if display == "" {
		display = u.DisplayName
	}
	out := &SendTarget{AgentID: target.ID, FullName: target.Name + "." + u.ShortName, Name: target.Name, DisplayName: display, Origin: target.Origin}
	if store, ok := s.Store.(sendTargetAGStore); ok {
		out.AGCodes, err = store.SendTargetAGCodes(ctx, target.ID, s.Now())
		if err != nil {
			return nil, ErrSendTargetUnavailable
		}
	}
	return out, nil
}

// SendTargets builds the permission-scoped set BEFORE matching aliases. It
// never enumerates all tenants/users and never truncates into false uniqueness.
func (s *Service) SendTargets(ctx context.Context, sourceID string, choice extshared.Routing) ([]SendTarget, error) {
	source, err := s.Store.GetAgent(ctx, sourceID)
	if err != nil || source.State != AgentActive {
		return nil, ErrSendTargetUnavailable
	}
	user, err := s.Store.GetUser(ctx, source.OwnerLC)
	if err != nil || user.State != UserActive {
		return nil, ErrSendTargetUnavailable
	}
	groups, err := s.Store.ListAgentGroups(ctx, sourceID)
	if err != nil {
		return nil, ErrSendTargetUnavailable
	}
	ids := map[string]bool{sourceID: true}
	for _, group := range groups {
		members, e := s.Store.ListGroupMembers(ctx, group)
		if e != nil {
			return nil, ErrSendTargetUnavailable
		}
		for _, m := range members {
			ids[m.AgentID] = true
			if len(ids) > SendTargetLimit {
				return nil, ErrSendTargetTooLarge
			}
		}
	}
	out := []SendTarget{}
	for id := range ids {
		target, e := s.Store.GetAgent(ctx, id)
		if errors.Is(e, ErrNotFound) {
			continue
		}
		if e != nil {
			return nil, ErrSendTargetUnavailable
		}
		c, e := s.checkedSendTarget(ctx, source, target, choice)
		if e != nil {
			return nil, e
		}
		if c != nil {
			out = append(out, *c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FullName < out[j].FullName })
	return out, nil
}

// ResolveSendTarget keeps dotted public names exact-only. A point lookup still
// undergoes current permission checks and discloses nothing on a denied match.
func (s *Service) ResolveSendTarget(ctx context.Context, sourceID, input string, choice extshared.Routing) (SendTargetResult, error) {
	input = strings.TrimSpace(norm.NFC.String(input))
	if !validSendTargetInput(input) {
		return SendTargetResult{Status: "invalid_target"}, nil
	}
	if strings.Contains(input, ".") && !strings.Contains(input, "#") {
		source, e := s.Store.GetAgent(ctx, sourceID)
		if e != nil || source.State != AgentActive {
			return SendTargetResult{}, ErrSendTargetUnavailable
		}
		su, e := s.Store.GetUser(ctx, source.OwnerLC)
		if e != nil || su.State != UserActive {
			return SendTargetResult{}, ErrSendTargetUnavailable
		}
		// ResolveFullName's legacy API masks storage failures as not-found. Parse
		// here so unavailable storage never masquerades as an absent target.
		parts := strings.Split(input, ".")
		if len(parts) != 2 || (!ValidAgentName(parts[0]) && !extshared.IsExternalAgentName(parts[0])) || !ValidShortName(parts[1]) {
			return SendTargetResult{Status: "target_not_found"}, nil
		}
		u, e := s.Store.GetUserByShortName(ctx, Lower(parts[1]))
		if errors.Is(e, ErrNotFound) {
			return SendTargetResult{Status: "target_not_found"}, nil
		}
		if e != nil {
			return SendTargetResult{}, ErrSendTargetUnavailable
		}
		ag, e := s.Store.FindAgentByName(ctx, u.UserIDLC(), Lower(parts[0]))
		if errors.Is(e, ErrNotFound) {
			return SendTargetResult{Status: "target_not_found"}, nil
		}
		if e != nil {
			return SendTargetResult{}, ErrSendTargetUnavailable
		}
		if u.State != UserActive || ag.State != AgentActive || (extshared.IsExternalAgentName(parts[0]) != (ag.Origin == OriginExternal)) {
			return SendTargetResult{Status: "target_not_found"}, nil
		}
		c, e := s.checkedSendTarget(ctx, source, ag, choice)
		if e != nil {
			return SendTargetResult{}, e
		}
		if c == nil {
			return SendTargetResult{Status: "target_not_found"}, nil
		}
		return SendTargetResult{Status: "unique", Target: c}, nil
	}
	candidates, e := s.SendTargets(ctx, sourceID, choice)
	if e != nil {
		return SendTargetResult{}, e
	}
	matched := map[string]SendTarget{}
	for _, c := range candidates {
		hit := strings.EqualFold(input, c.Name) || strings.EqualFold(input, c.FullName) || input == norm.NFC.String(c.DisplayName)
		for _, ag := range c.AGCodes {
			if strings.EqualFold(input, ag) {
				hit = true
			}
		}
		if hit {
			matched[c.AgentID] = c
		}
	}
	out := make([]SendTarget, 0, len(matched))
	for _, c := range matched {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FullName < out[j].FullName })
	if len(out) == 0 {
		return SendTargetResult{Status: "target_not_found"}, nil
	}
	if len(out) == 1 {
		return SendTargetResult{Status: "unique", Target: &out[0]}, nil
	}
	n := len(out)
	if n > SendTargetCandidateLimit {
		out = out[:SendTargetCandidateLimit]
	}
	return SendTargetResult{Status: "target_ambiguous", Candidates: out, Total: n}, nil
}
