package defaultrules

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// Reports are bounded observations, never business admission or identity proof.
const ReportMax = 4096
const ReportTTL = 180 * time.Second

var instanceRE = regexp.MustCompile(`^[A-Za-z0-9_-]{16,96}$`)

type ReportOverlay struct {
	Scope         string `json:"scope"`
	Version       string `json:"version"`
	ManifestHash  string `json:"manifest_hash"`
	ActivationSeq string `json:"activation_seq"`
}
type Report struct {
	ClientInstance string         `json:"client_instance"`
	HelperBoot     string         `json:"helper_boot"`
	CLIGeneration  string         `json:"cli_FAKE000000"`
	ProjectRef     string         `json:"project_ref,omitempty"`
	Version        string         `json:"version,omitempty"`
	ManifestHash   string         `json:"manifest_hash,omitempty"`
	ActivationSeq  string         `json:"activation_seq,omitempty"`
	CacheScope     string         `json:"cache_scope,omitempty"`
	Overlay        *ReportOverlay `json:"overlay,omitempty"`
	State          string         `json:"state"`
	Confidence     string         `json:"confidence"`
	PendingSeq     string         `json:"pending_seq,omitempty"`
	UsingCache     bool           `json:"using_cache"`
	CacheAgeSec    int64          `json:"cache_age_sec"`
	Reason         string         `json:"reason,omitempty"`
}
type Observation struct {
	Report     Report    `json:"report"`
	Source     string    `json:"source"`
	ReceivedAt time.Time `json:"received_at"`
	Status     string    `json:"status"`
}
type reportKey struct{ tenant, agent, instance, binding string }
type Service struct {
	Resolver   *Resolver
	mu         sync.Mutex
	reports    map[reportKey]Observation
	attempts   map[reportKey]time.Time
	validators map[reportKey]func(context.Context) error
}

func NewService(r *Resolver) *Service {
	return &Service{Resolver: r, reports: make(map[reportKey]Observation), attempts: make(map[reportKey]time.Time), validators: make(map[reportKey]func(context.Context) error)}
}
func (s *Service) Get(ctx context.Context, a repo.AccessCtx, q Selection) (Offer, error) {
	if s == nil || s.Resolver == nil {
		return Offer{}, ErrUnavailable
	}
	return s.Resolver.Get(ctx, a, q)
}
func decimal(s string, zero bool) bool {
	n, e := strconv.ParseInt(s, 10, 64)
	return e == nil && n >= 0 && (zero || n > 0) && strconv.FormatInt(n, 10) == s
}
func (r Report) validate() error {
	if !instanceRE.MatchString(r.ClientInstance) || !instanceRE.MatchString(r.HelperBoot) || !decimal(r.CLIGeneration, false) || r.CacheAgeSec < 0 || r.CacheAgeSec > 86400 || (!r.UsingCache && r.CacheAgeSec != 0) {
		return ErrIntegrity
	}
	switch r.State {
	case "fetching", "verified", "configured", "loader_confirmed", "degraded_cache", "blocked", "update_pending":
	default:
		return ErrIntegrity
	}
	switch r.Confidence {
	case "none", "adapter_configured", "loader_confirmed", "client_reported":
	default:
		return ErrIntegrity
	}
	if r.Confidence == "loader_confirmed" && r.State != "loader_confirmed" && r.State != "update_pending" {
		return ErrIntegrity
	}
	if (r.State == "fetching" || r.State == "verified" || r.State == "degraded_cache" || r.State == "blocked") && r.Confidence != "none" {
		return ErrIntegrity
	}
	if r.State == "configured" && r.Confidence != "adapter_configured" && r.Confidence != "client_reported" {
		return ErrIntegrity
	}
	if r.State == "loader_confirmed" && r.Confidence != "loader_confirmed" && r.Confidence != "client_reported" {
		return ErrIntegrity
	}
	if r.State == "degraded_cache" && !r.UsingCache {
		return ErrIntegrity
	}
	if r.ProjectRef != "" && (!scopeRE.MatchString(r.ProjectRef) || r.ProjectRef == "platform") {
		return ErrIntegrity
	}
	if r.PendingSeq != "" && !decimal(r.PendingSeq, false) {
		return ErrIntegrity
	}
	switch r.Reason {
	case "", "unavailable", "rate_limited", "integrity_failed", "auth_failed", "scope_changed", "version_unknown", "revoked", "local_write_failed", "cache_expired", "clock_uncertain", "adapter_unsupported", "awaiting_rules", "loader_unconfirmed", "no_cache":
	default:
		return ErrIntegrity
	}
	if r.Version == "" {
		if r.State != "fetching" && r.State != "blocked" {
			return ErrIntegrity
		}
		if r.ManifestHash != "" || r.ActivationSeq != "" || r.CacheScope != "" || r.Overlay != nil || r.UsingCache {
			return ErrIntegrity
		}
		return nil
	}
	if !versionRE.MatchString(r.Version) || !hashRE.MatchString(r.ManifestHash) || !hashRE.MatchString(r.CacheScope) || !decimal(r.ActivationSeq, false) {
		return ErrIntegrity
	}
	if r.Overlay != nil && (!scopeRE.MatchString(r.Overlay.Scope) || r.Overlay.Scope == "platform" || !versionRE.MatchString(r.Overlay.Version) || !hashRE.MatchString(r.Overlay.ManifestHash) || !decimal(r.Overlay.ActivationSeq, false)) {
		return ErrIntegrity
	}
	return nil
}

// validateReportPin validates the reported immutable pin, not the latest policy
// selection. Publishing a new overlay must not retroactively relabel a live CLI.
func (r *Resolver) validateReportPin(ctx context.Context, a repo.AccessCtx, v Report) error {
	if checkAccess(a) != nil || a.Org() != r.Tenant {
		return ErrForbidden
	}
	return r.Store.Pool.InTx(ctx, a, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}, func(tx repo.Tx) error {
		p, e := peerPolicyTx(ctx, tx, a, r.Origin, v.ProjectRef, r.Now())
		if e != nil {
			return e
		}
		if v.Version == "" {
			return nil
		}
		policy, _ := json.Marshal(p)
		if Digest(policy) != v.CacheScope {
			return ErrScope
		}
		check := func(scope, version, hash, seq string) error {
			if _, e := readPinTx(ctx, tx, a, scope, version, hash); e != nil {
				return e
			}
			var actual string
			e := tx.QueryRow(ctx, `SELECT version FROM np_rules_activation WHERE tenant_key=$1 AND scope=$2 AND seq=$3`, a.Org(), scope, seq).Scan(&actual)
			if errors.Is(e, sql.ErrNoRows) || e == nil && actual != version {
				return ErrUnknown
			}
			return e
		}
		if e = check("platform", v.Version, v.ManifestHash, v.ActivationSeq); e != nil {
			return e
		}
		if v.Overlay != nil {
			o := v.Overlay
			if o.Scope != v.ProjectRef {
				if v.ProjectRef != "" {
					return ErrScope
				}
				if _, ok := p.Groups[o.Scope]; !ok {
					return ErrScope
				}
			}
			return check(o.Scope, o.Version, o.ManifestHash, o.ActivationSeq)
		}
		return nil
	})
}

// binding is derived by the authenticated transport from its current connection
// or token generation. Client data can never choose another binding.
func (s *Service) Accept(ctx context.Context, a repo.AccessCtx, binding, source string, raw []byte) (Observation, error) {
	if s == nil || s.Resolver == nil || s.Resolver.Store == nil {
		return Observation{}, ErrUnavailable
	}
	if binding == "" || len(binding) > 256 || (source != "helper" && source != "mcp") {
		return Observation{}, ErrForbidden
	}
	var v Report
	if Decode(raw, &v, ReportMax) != nil || v.validate() != nil {
		return Observation{}, ErrIntegrity
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return Observation{}, ErrIntegrity
	}
	for _, key := range []string{"client_instance", "helper_boot", "cli_FAKE000000", "state", "confidence", "using_cache", "cache_age_sec"} {
		if field, ok := fields[key]; !ok || string(field) == "null" {
			return Observation{}, ErrIntegrity
		}
	}
	now := s.Resolver.Now()
	key := reportKey{a.Org(), a.Principal(), v.ClientInstance, binding}
	attemptKey := key
	attemptKey.instance = ""
	s.mu.Lock()
	for k, at := range s.attempts {
		if now.Sub(at) > 2*ReportTTL {
			delete(s.attempts, k)
		}
	}
	for k, obs := range s.reports {
		if now.Sub(obs.ReceivedAt) > 2*ReportTTL {
			delete(s.reports, k)
			delete(s.validators, k)
		}
	}
	if last, ok := s.attempts[attemptKey]; ok && now.Sub(last) < time.Second {
		s.mu.Unlock()
		return Observation{}, ErrConflict
	}
	_, existingAttempt := s.attempts[attemptKey]
	_, existingReport := s.reports[key]
	if !existingAttempt && len(s.attempts) >= 4096 || !existingReport && len(s.reports) >= 4096 {
		s.mu.Unlock()
		return Observation{}, ErrUnavailable
	}
	if old, ok := s.reports[key]; ok {
		og, _ := strconv.ParseInt(old.Report.CLIGeneration, 10, 64)
		ng, _ := strconv.ParseInt(v.CLIGeneration, 10, 64)
		if old.Report.HelperBoot != v.HelperBoot || ng < og {
			s.mu.Unlock()
			return Observation{}, ErrConflict
		}
	}
	s.attempts[attemptKey] = now
	s.mu.Unlock()
	if err := s.Resolver.validateReportPin(ctx, a, v); err != nil {
		return Observation{}, err
	}
	if source == "mcp" && v.Confidence != "none" {
		v.Confidence = "client_reported"
	}
	obs := Observation{Report: v, Source: source, ReceivedAt: now.UTC(), Status: "current"}
	s.mu.Lock()
	if _, exists := s.reports[key]; !exists && len(s.reports) >= 4096 {
		s.mu.Unlock()
		return Observation{}, ErrUnavailable
	}
	if old, ok := s.reports[key]; ok {
		og, _ := strconv.ParseInt(old.Report.CLIGeneration, 10, 64)
		ng, _ := strconv.ParseInt(v.CLIGeneration, 10, 64)
		if old.Report.HelperBoot != v.HelperBoot || ng < og || old.ReceivedAt.After(now) {
			s.mu.Unlock()
			return Observation{}, ErrConflict
		}
	}
	s.reports[key] = obs
	s.mu.Unlock()
	return obs, nil
}

func (s *Service) Forget(a repo.AccessCtx, binding string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.reports {
		if k.tenant == a.Org() && k.agent == a.Principal() && k.binding == binding {
			delete(s.reports, k)
			delete(s.validators, k)
		}
	}
	for k := range s.attempts {
		if k.tenant == a.Org() && k.agent == a.Principal() && k.binding == binding {
			delete(s.attempts, k)
		}
	}
}

// The transport registers a server-side current-authorization check, never a
// credential/body hash. An MCP observation without a rechecker is not projected.
func (s *Service) BindObservation(a repo.AccessCtx, binding, instance string, check func(context.Context) error) {
	if s == nil || check == nil {
		return
	}
	key := reportKey{a.Org(), a.Principal(), instance, binding}
	s.mu.Lock()
	defer s.mu.Unlock()
	if obs, ok := s.reports[key]; ok && obs.Source == "mcp" {
		s.validators[key] = check
	}
}
func (s *Service) Visible(ctx context.Context, a repo.AccessCtx, currentHelperBinding string) []Observation {
	if s == nil || s.Resolver == nil {
		return nil
	}
	type item struct {
		obs   Observation
		check func(context.Context) error
	}
	s.mu.Lock()
	items := []item{}
	for k, v := range s.reports {
		if k.tenant != a.Org() || k.agent != a.Principal() {
			continue
		}
		if v.Source == "helper" && (currentHelperBinding == "" || k.binding != currentHelperBinding) {
			continue
		}
		items = append(items, item{v, s.validators[k]})
	}
	s.mu.Unlock()
	now := s.Resolver.Now()
	out := []Observation{}
	for _, it := range items {
		v := it.obs
		if v.Source == "mcp" {
			if it.check == nil || it.check(ctx) != nil {
				continue
			}
			v.Status = "last_report"
		}
		if s.Resolver.validateReportPin(ctx, a, v.Report) != nil {
			continue
		}
		if now.Sub(v.ReceivedAt) > ReportTTL || now.Before(v.ReceivedAt) {
			v.Status = "stale"
		}
		out = append(out, v)
	}
	return out
}

// Snapshot is used only after the caller's existing Console seat-visibility check.
// It rechecks current identity, policy and revocation, so stored self reports do
// not survive permission loss. The transport supplies its current binding.
func (s *Service) Snapshot(ctx context.Context, a repo.AccessCtx, binding string) []Observation {
	if s == nil || s.Resolver == nil {
		return nil
	}
	s.mu.Lock()
	out := []Observation{}
	for k, v := range s.reports {
		if k.tenant == a.Org() && k.agent == a.Principal() && k.binding == binding {
			out = append(out, v)
		}
	}
	s.mu.Unlock()
	valid := out[:0]
	now := s.Resolver.Now()
	for _, v := range out {
		if s.Resolver.validateReportPin(ctx, a, v.Report) != nil {
			continue
		}
		if now.Sub(v.ReceivedAt) > ReportTTL || now.Before(v.ReceivedAt) {
			v.Status = "stale"
		}
		valid = append(valid, v)
	}
	return valid
}
