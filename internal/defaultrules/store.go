package defaultrules

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

var scopeRE = regexp.MustCompile(`^(platform|group:[A-Za-z0-9_-]{1,128}|project:[A-Za-z0-9._-]{1,128})$`)

type Store struct{ Pool *repo.Pool }
type Pin struct {
	Release       Release `json:"release"`
	ActivationSeq string  `json:"activation_seq"`
}

func checkAccess(a repo.AccessCtx) error {
	if a.IsSystem() || a.IsPending() || a.Org() == "" || a.Principal() == "" {
		return ErrForbidden
	}
	return nil
}
func validApproval(s string) bool {
	if len(s) == 0 || len(s) > 256 || !utf8.ValidString(s) {
		return false
	}
	for _, c := range s {
		if unicode.IsControl(c) {
			return false
		}
	}
	return true
}

// Publisher identity is the authenticated management AccessCtx, never a body field.
// The current role/grant is locked in the same transaction as activation.
func publisher(ctx context.Context, tx repo.Tx, a repo.AccessCtx, scope string) error {
	var state, role string
	err := tx.QueryRow(ctx, `SELECT state,type FROM np_user WHERE user_id_lc=$1 FOR SHARE`, strings.ToLower(a.Principal())).Scan(&state, &role)
	if errors.Is(err, sql.ErrNoRows) || err == nil && state != "active" {
		return ErrForbidden
	}
	if err != nil {
		return err
	}
	if role == "platform_admin" {
		return nil
	}
	var found string
	err = tx.QueryRow(ctx, `SELECT user_id_lc FROM np_rules_publisher WHERE tenant_key=$1 AND scope=$2 AND user_id_lc=$3 FOR SHARE`, a.Org(), scope, strings.ToLower(a.Principal())).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrForbidden
	}
	return err
}

func (s *Store) Publish(ctx context.Context, a repo.AccessCtx, scope string, r Release, expectedSeq int64, approval string, now time.Time) (Pin, error) {
	if err := checkAccess(a); err != nil {
		return Pin{}, err
	}
	if s == nil || s.Pool == nil {
		return Pin{}, ErrUnavailable
	}
	if !scopeRE.MatchString(scope) || expectedSeq < 0 || expectedSeq == math.MaxInt64 || !validApproval(approval) || now.IsZero() {
		return Pin{}, ErrIntegrity
	}
	if err := r.Validate(); err != nil {
		return Pin{}, err
	}
	raw, err := json.Marshal(r)
	if err != nil || len(raw) > ResponseMax {
		return Pin{}, ErrIntegrity
	}
	err = s.Pool.InTx(ctx, a, nil, func(tx repo.Tx) error {
		if err := publisher(ctx, tx, a, scope); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO np_rules_current(tenant_key,scope,seq) VALUES($1,$2,0) ON CONFLICT DO NOTHING`, a.Org(), scope); err != nil {
			return err
		}
		var current int64
		if err := tx.QueryRow(ctx, `SELECT seq FROM np_rules_current WHERE tenant_key=$1 AND scope=$2 FOR UPDATE`, a.Org(), scope).Scan(&current); err != nil {
			return err
		}
		if current != expectedSeq {
			return ErrConflict
		}
		var revoked bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM np_rules_revocation WHERE tenant_key=$1 AND scope=$2 AND version=$3)`, a.Org(), scope, r.Manifest.Version).Scan(&revoked); err != nil {
			return err
		}
		if revoked {
			return ErrRevoked
		}
		var old []byte
		err := tx.QueryRow(ctx, `SELECT snapshot FROM np_rules_release WHERE tenant_key=$1 AND scope=$2 AND version=$3`, a.Org(), scope, r.Manifest.Version).Scan(&old)
		if err == nil {
			var saved Release
			if Decode(old, &saved, ResponseMax) != nil || saved.Validate() != nil {
				return ErrIntegrity
			}
			if saved.Manifest.SHA256 != r.Manifest.SHA256 {
				return ErrConflict
			}
		} else if errors.Is(err, sql.ErrNoRows) {
			if _, err = tx.Exec(ctx, `INSERT INTO np_rules_release(tenant_key,scope,version,manifest_sha256,source_commit,snapshot,approved_by,approval_ref,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, a.Org(), scope, r.Manifest.Version, r.Manifest.SHA256, r.Manifest.SourceCommit, raw, strings.ToLower(a.Principal()), approval, now.UTC()); err != nil {
				return err
			}
		} else {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO np_rules_activation(tenant_key,scope,seq,version,actor_id,approval_ref,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, a.Org(), scope, current+1, r.Manifest.Version, strings.ToLower(a.Principal()), approval, now.UTC()); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE np_rules_current SET seq=$3 WHERE tenant_key=$1 AND scope=$2`, a.Org(), scope, current+1)
		return err
	})
	if err != nil {
		return Pin{}, err
	}
	return Pin{Release: r, ActivationSeq: strconv.FormatInt(expectedSeq+1, 10)}, nil
}

// Read fixes pointer, release, and revocation in one database snapshot. Scope
// authorization is performed by the shared resolver before calling this store.
func readArgs(scope, version, manifestHash string) error {
	if !scopeRE.MatchString(scope) || version != "" && !versionRE.MatchString(version) || manifestHash != "" && !hashRE.MatchString(manifestHash) || (version == "") != (manifestHash == "") {
		return ErrIntegrity
	}
	return nil
}
func (s *Store) Read(ctx context.Context, a repo.AccessCtx, scope, version, manifestHash string) (Pin, error) {
	if err := checkAccess(a); err != nil {
		return Pin{}, err
	}
	if s == nil || s.Pool == nil {
		return Pin{}, ErrUnavailable
	}
	if err := readArgs(scope, version, manifestHash); err != nil {
		return Pin{}, err
	}
	var pin Pin
	err := s.Pool.InTx(ctx, a, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}, func(tx repo.Tx) error {
		var err error
		pin, err = readPinTx(ctx, tx, a, scope, version, manifestHash)
		return err
	})
	if err != nil {
		return Pin{}, err
	}
	return pin, nil
}
func readPinTx(ctx context.Context, tx repo.Tx, a repo.AccessCtx, scope, version, manifestHash string) (Pin, error) {
	var pin Pin
	var seq int64
	var selected string
	err := tx.QueryRow(ctx, `SELECT c.seq,a.version FROM np_rules_current c JOIN np_rules_activation a ON a.tenant_key=c.tenant_key AND a.scope=c.scope AND a.seq=c.seq WHERE c.tenant_key=$1 AND c.scope=$2`, a.Org(), scope).Scan(&seq, &selected)
	if errors.Is(err, sql.ErrNoRows) {
		return Pin{}, ErrUnavailable
	}
	if err != nil {
		return Pin{}, err
	}
	if version != "" {
		selected = version
		var activated sql.NullInt64
		if err = tx.QueryRow(ctx, `SELECT MAX(seq) FROM np_rules_activation WHERE tenant_key=$1 AND scope=$2 AND version=$3`, a.Org(), scope, selected).Scan(&activated); err != nil {
			return Pin{}, err
		}
		if !activated.Valid {
			return Pin{}, ErrUnknown
		}
		seq = activated.Int64
	}
	var raw []byte
	err = tx.QueryRow(ctx, `SELECT snapshot FROM np_rules_release WHERE tenant_key=$1 AND scope=$2 AND version=$3`, a.Org(), scope, selected).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return Pin{}, ErrUnknown
	}
	if err != nil {
		return Pin{}, err
	}
	if Decode(raw, &pin.Release, ResponseMax) != nil || pin.Release.Validate() != nil {
		return Pin{}, ErrIntegrity
	}
	if manifestHash != "" && pin.Release.Manifest.SHA256 != manifestHash {
		return Pin{}, ErrUnknown
	}
	var revoked bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM np_rules_revocation WHERE tenant_key=$1 AND scope=$2 AND version=$3)`, a.Org(), scope, selected).Scan(&revoked); err != nil {
		return Pin{}, err
	}
	if revoked {
		return Pin{}, ErrRevoked
	}
	pin.ActivationSeq = strconv.FormatInt(seq, 10)
	return pin, nil
}
func (s *Store) Revoke(ctx context.Context, a repo.AccessCtx, scope, version, approval string, now time.Time) error {
	if err := checkAccess(a); err != nil {
		return err
	}
	if s == nil || s.Pool == nil {
		return ErrUnavailable
	}
	if !scopeRE.MatchString(scope) || !versionRE.MatchString(version) || !validApproval(approval) || now.IsZero() {
		return ErrIntegrity
	}
	return s.Pool.InTx(ctx, a, nil, func(tx repo.Tx) error {
		if err := publisher(ctx, tx, a, scope); err != nil {
			return err
		}
		// Same pointer lock as Publish serializes revocation with new activation.
		var seq int64
		if err := tx.QueryRow(ctx, `SELECT seq FROM np_rules_current WHERE tenant_key=$1 AND scope=$2 FOR UPDATE`, a.Org(), scope).Scan(&seq); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUnknown
			}
			return err
		}
		var found string
		if err := tx.QueryRow(ctx, `SELECT version FROM np_rules_release WHERE tenant_key=$1 AND scope=$2 AND version=$3`, a.Org(), scope, version).Scan(&found); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUnknown
			}
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO np_rules_revocation(tenant_key,scope,version,actor_id,approval_ref,created_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING`, a.Org(), scope, version, strings.ToLower(a.Principal()), approval, now.UTC())
		return err
	})
}
