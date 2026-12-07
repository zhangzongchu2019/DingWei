package defaultrules

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

type Selection struct {
	Version        string `json:"version,omitempty"`
	ManifestHash   string `json:"manifest_hash,omitempty"`
	ProjectRef     string `json:"project_ref,omitempty"`
	OverlayVersion string `json:"overlay_version,omitempty"`
	OverlayHash    string `json:"overlay_hash,omitempty"`
}
type Overlay struct {
	Scope         string            `json:"scope"`
	Manifest      Manifest          `json:"manifest"`
	Files         map[string][]byte `json:"files"`
	ActivationSeq string            `json:"activation_seq"`
}
type Offer struct {
	Manifest      Manifest          `json:"manifest"`
	Files         map[string][]byte `json:"files"`
	ActivationSeq string            `json:"activation_seq"`
	CacheScope    string            `json:"cache_scope"`
	ValidUntil    string            `json:"valid_until"`
	Overlay       *Overlay          `json:"overlay,omitempty"`
}
type Resolver struct {
	Store  *Store
	Origin string
	Tenant string
	Now    func() time.Time
}

func NewResolver(store *Store, origin, tenant string, now func() time.Time) (*Resolver, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" || u.Opaque != "" || store == nil || store.Pool == nil || tenant == "" || len(tenant) > 256 {
		return nil, ErrIntegrity
	}
	if now == nil {
		now = time.Now
	}
	return &Resolver{Store: store, Origin: origin, Tenant: tenant, Now: now}, nil
}

type peerPolicy struct {
	Origin          string            `json:"origin"`
	Tenant          string            `json:"tenant"`
	Principal       string            `json:"principal"`
	Owner           string            `json:"owner"`
	Groups          map[string]string `json:"groups"`
	Project         string            `json:"project"`
	ProjectRevision int64             `json:"project_revision"`
}

// Agent/owner activity, membership, temporary-group lifetime and rules are
// read in the same repeatable snapshot. These fields come from PG, not From.
func peerPolicyTx(ctx context.Context, tx repo.Tx, a repo.AccessCtx, origin, project string, now time.Time) (peerPolicy, error) {
	p := peerPolicy{Origin: origin, Tenant: a.Org(), Principal: a.Principal(), Groups: map[string]string{}, Project: project}
	var state, owner string
	err := tx.QueryRow(ctx, `SELECT a.state,u.state,a.owner_lc FROM np_agent a JOIN np_user u ON u.user_id_lc=a.owner_lc WHERE a.id=$1`, a.Principal()).Scan(&state, &owner, &p.Owner)
	if errors.Is(err, sql.ErrNoRows) || err == nil && (state != "active" || owner != "active") {
		return p, ErrForbidden
	}
	if err != nil {
		return p, err
	}
	rows, err := tx.Query(ctx, `SELECT g.code,g.updated_at,m.created_at FROM np_group_member m JOIN np_group g ON g.code=m.code LEFT JOIN np_temp_group t ON t.code=g.code WHERE m.agent_id=$1 AND (t.code IS NULL OR (t.dissolved_at IS NULL AND t.expires_at>$2)) ORDER BY g.code LIMIT 129`, a.Principal(), now.UTC())
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var code string
		var updated, joined time.Time
		if err = rows.Scan(&code, &updated, &joined); err != nil {
			rows.Close()
			return p, err
		}
		p.Groups["group:"+code] = updated.UTC().Format(time.RFC3339Nano) + "/" + joined.UTC().Format(time.RFC3339Nano)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return p, err
	}
	rows.Close()
	if len(p.Groups) > 128 {
		return p, ErrScope
	}
	if project != "" {
		if !scopeRE.MatchString(project) || project == "platform" {
			return p, ErrScope
		}
		if strings.HasPrefix(project, "group:") {
			if _, ok := p.Groups[project]; !ok {
				return p, ErrScope
			}
		} else {
			var group string
			err = tx.QueryRow(ctx, `SELECT group_code,revision FROM np_rules_project_binding WHERE tenant_key=$1 AND project_scope=$2`, a.Org(), project).Scan(&group, &p.ProjectRevision)
			if errors.Is(err, sql.ErrNoRows) {
				return p, ErrScope
			}
			if err != nil {
				return p, err
			}
			if _, ok := p.Groups["group:"+group]; !ok {
				return p, ErrScope
			}
		}
	}
	return p, nil
}

func (r *Resolver) Get(ctx context.Context, a repo.AccessCtx, q Selection) (Offer, error) {
	if err := checkAccess(a); err != nil {
		return Offer{}, err
	}
	if r == nil || r.Store == nil || r.Store.Pool == nil || r.Now == nil {
		return Offer{}, ErrUnavailable
	}
	if a.Org() != r.Tenant {
		return Offer{}, ErrForbidden
	}
	if readArgs("platform", q.Version, q.ManifestHash) != nil || (q.OverlayVersion == "") != (q.OverlayHash == "") || q.OverlayVersion != "" && (!versionRE.MatchString(q.OverlayVersion) || !hashRE.MatchString(q.OverlayHash) || q.Version == "") {
		return Offer{}, ErrIntegrity
	}
	var offer Offer
	now := r.Now()
	err := r.Store.Pool.InTx(ctx, a, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}, func(tx repo.Tx) error {
		p, err := peerPolicyTx(ctx, tx, a, r.Origin, q.ProjectRef, now)
		if err != nil {
			return err
		}
		pin, err := readPinTx(ctx, tx, a, "platform", q.Version, q.ManifestHash)
		if err != nil {
			return err
		}
		policy, _ := json.Marshal(p)
		offer = Offer{Manifest: pin.Release.Manifest, Files: pin.Release.Documents, ActivationSeq: pin.ActivationSeq, CacheScope: Digest(policy), ValidUntil: now.UTC().Add(24 * time.Hour).Format(time.RFC3339Nano)}
		chosen := q.ProjectRef
		if chosen == "" {
			scopes := make([]string, 0, len(p.Groups))
			for scope := range p.Groups {
				scopes = append(scopes, scope)
			}
			sort.Strings(scopes)
			for _, scope := range scopes {
				var active bool
				if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM np_rules_current WHERE tenant_key=$1 AND scope=$2 AND seq>0)`, a.Org(), scope).Scan(&active); err != nil {
					return err
				}
				if active {
					if chosen != "" {
						return ErrScope
					}
					chosen = scope
				}
			}
		}
		if chosen != "" {
			// Exact composite pins must include the overlay too; never mix an A
			// introduction with a newer project/group document after publication.
			if q.Version != "" && q.OverlayVersion == "" {
				return ErrScope
			}
			overlay, err := readPinTx(ctx, tx, a, chosen, q.OverlayVersion, q.OverlayHash)
			if err != nil {
				return err
			}
			offer.Overlay = &Overlay{Scope: chosen, Manifest: overlay.Release.Manifest, Files: overlay.Release.Documents, ActivationSeq: overlay.ActivationSeq}
		} else if q.OverlayVersion != "" {
			return ErrScope
		}
		total := 0
		for _, raw := range offer.Files {
			total += len(raw)
		}
		if offer.Overlay != nil {
			for _, raw := range offer.Overlay.Files {
				total += len(raw)
			}
		}
		raw, err := json.Marshal(offer)
		if err != nil || len(raw) > ResponseMax || total > 2*FileMax {
			return ErrIntegrity
		}
		return nil
	})
	if err != nil {
		return Offer{}, err
	}
	return offer, nil
}

// FixedCode never returns database text, paths, credentials or publication body.
func FixedCode(err error) string {
	for _, item := range []error{ErrIntegrity, ErrForbidden, ErrUnavailable, ErrConflict, ErrUnknown, ErrRevoked, ErrScope} {
		if errors.Is(err, item) {
			return item.Error()
		}
	}
	return ErrUnavailable.Error()
}
