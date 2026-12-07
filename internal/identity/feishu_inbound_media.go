package identity

import (
	"context"
	_ "embed"
	"errors"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// FeishuInboundMediaSchemaSQL is the binding-table DDL, registered in the G2
// migration ledger as 0125_feishu_inbound_media.sql (identical bytes).
//
//go:embed feishu_inbound_media.sql
var FeishuInboundMediaSchemaSQL string

var (
	// ErrMediaBindingConflict is returned when the same native message+image_key
	// is presented with a different manifest (swapped image/identity): never a
	// second binding, never a silent overwrite.
	ErrMediaBindingConflict = errors.New("feishu_media_binding_conflict")
	// ErrMediaState is returned for invalid input or an illegal state transition.
	ErrMediaState = errors.New("feishu_media_state_invalid")
)

// MediaBinding binds a validated private asset to its native message identity and
// (once dispatched) to one delivery. It carries only opaque IDs and bounded
// metadata, never image bytes, base64, credentials or a public URL.
type MediaBinding struct {
	ID           string
	BotChannelID string
	MessageID    string
	ImageKey     string
	ManifestSHA  string
	AssetSHA     string
	FileID       string
	Media        string
	Width        int
	Height       int
	Size         int64
	Tenant       string
	SenderOpenID string
	AppID        string
	ContentSHA   string
	ManifestJSON string
	State        string
	DeliveryID   string
	Created      time.Time
	Expires      time.Time
}

// MediaAsset is the validated private-asset metadata recorded when a pending
// binding completes. It carries only opaque IDs and bounded metadata, never bytes.
type MediaAsset struct {
	ManifestSHA string
	AssetSHA    string
	FileID      string
	Media       string
	Width       int
	Height      int
	Size        int64
	// ManifestJSON carries the exact canonical manifest bytes serialized once
	// by the Hub (design 4.1). The store persists them verbatim, never reformats.
	ManifestJSON string
}

// AcceptMediaBinding durably accepts an inbound image event before any download
// (state pending). The unique (bot_channel_id,message_id,image_key) index makes
// acceptance race-safe and idempotent: a replay returns created=false, nil. Asset
// metadata is filled later by CompleteMediaBinding. Acceptance is the durable
// record that lets a crash between ack and download be recovered without loss.
func (s *PGStore) AcceptMediaBinding(ctx context.Context, b MediaBinding, now time.Time) (bool, error) {
	if b.ID == "" || b.BotChannelID == "" || b.MessageID == "" || b.ImageKey == "" ||
		b.Tenant == "" || b.AppID == "" || len(b.ContentSHA) != 64 || !b.Expires.After(now) {
		return false, ErrMediaState
	}
	var created bool
	err := s.inTx(ctx, func(tx repo.Tx) error {
		tag, e := tx.Exec(ctx, `INSERT INTO np_feishu_media_binding(id,bot_channel_id,message_id,image_key,manifest_sha,asset_sha,file_id,media_type,width,height,size_bytes,tenant,sender_open_id,app_id,content_sha,manifest_json,state,delivery_id,created_at,expires_at) VALUES($1,$2,$3,$4,'','','','',0,0,0,$5,$6,$7,$8,'','pending','',$9,$10) ON CONFLICT (bot_channel_id,message_id,image_key) DO NOTHING`,
			b.ID, b.BotChannelID, b.MessageID, b.ImageKey, b.Tenant, b.SenderOpenID, b.AppID, b.ContentSHA, now.UTC(), b.Expires.UTC())
		if e != nil {
			return e
		}
		n, e := tag.RowsAffected()
		if e != nil {
			return e
		}
		created = n == 1
		return nil
	})
	return created, err
}

// CompleteMediaBinding records the validated asset on a pending binding
// (pending -> stored). An identical manifest on an already-stored row is
// idempotent; a different manifest is ErrMediaBindingConflict (swapped image);
// dispatched or terminal rows are ErrMediaState so a result is never overwritten.
func (s *PGStore) CompleteMediaBinding(ctx context.Context, id string, asset MediaAsset, now time.Time) error {
	if id == "" || len(asset.ManifestSHA) != 64 || len(asset.AssetSHA) != 64 ||
		asset.FileID == "" || asset.Media == "" || asset.Width <= 0 || asset.Height <= 0 || asset.Size <= 0 ||
		asset.ManifestJSON == "" || len(asset.ManifestJSON) > 8192 {
		return ErrMediaState
	}
	return s.inTx(ctx, func(tx repo.Tx) error {
		tag, e := tx.Exec(ctx, `UPDATE np_feishu_media_binding SET manifest_sha=$2,asset_sha=$3,file_id=$4,media_type=$5,width=$6,height=$7,size_bytes=$8,manifest_json=$9,state='stored' WHERE id=$1 AND state='pending'`,
			id, asset.ManifestSHA, asset.AssetSHA, asset.FileID, asset.Media, asset.Width, asset.Height, asset.Size, asset.ManifestJSON)
		if e != nil {
			return e
		}
		n, e := tag.RowsAffected()
		if e != nil {
			return e
		}
		if n == 1 {
			return nil
		}
		var state, manifest string
		if e := tx.QueryRow(ctx, `SELECT state,manifest_sha FROM np_feishu_media_binding WHERE id=$1`, id).Scan(&state, &manifest); e != nil {
			if noRows(e) {
				return ErrMediaState
			}
			return e
		}
		if state == "stored" {
			if manifest == asset.ManifestSHA {
				return nil
			}
			return ErrMediaBindingConflict
		}
		return ErrMediaState
	})
}

// MediaBindingByMessage reads the binding for a native message+image_key.
func (s *PGStore) MediaBindingByMessage(ctx context.Context, botChannelID, messageID, imageKey string) (*MediaBinding, error) {
	row, err := s.queryRow(ctx, `SELECT `+mediaBindingCols+` FROM np_feishu_media_binding WHERE bot_channel_id=$1 AND message_id=$2 AND image_key=$3`,
		botChannelID, messageID, imageKey)
	if err != nil {
		return nil, err
	}
	b, e := scanMediaBinding(row)
	if e != nil {
		if noRows(e) {
			return nil, nil
		}
		return nil, e
	}
	return b, nil
}

// MediaBindingByDelivery is the read-only lookup the byte-transport uses to
// re-authorize every chunk request against the durable binding. It never
// creates or mutates a row; a missing binding fails closed.
func (s *PGStore) MediaBindingByDelivery(ctx context.Context, deliveryID string) (*MediaBinding, error) {
	if deliveryID == "" {
		return nil, nil
	}
	row, err := s.queryRow(ctx, `SELECT `+mediaBindingCols+` FROM np_feishu_media_binding WHERE delivery_id=$1`, deliveryID)
	if err != nil {
		return nil, err
	}
	b, e := scanMediaBinding(row)
	if e != nil {
		if noRows(e) {
			return nil, nil
		}
		return nil, e
	}
	return b, nil
}

// MarkMediaDispatched records the single delivery a stored binding was sent to.
// Only a stored binding may transition; terminal (failed/expired) or already
// dispatched rows are refused so an unknown result is never re-dispatched.
func (s *PGStore) MarkMediaDispatched(ctx context.Context, id, deliveryID string, now time.Time) error {
	if id == "" || deliveryID == "" {
		return ErrMediaState
	}
	return s.inTx(ctx, func(tx repo.Tx) error {
		tag, e := tx.Exec(ctx, `UPDATE np_feishu_media_binding SET state='dispatched',delivery_id=$2 WHERE id=$1 AND state='stored'`, id, deliveryID)
		if e != nil {
			return e
		}
		n, e := tag.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return ErrMediaState
		}
		return nil
	})
}

// MarkMediaTerminal sets a pending or stored binding to failed or expired
// (tombstone). The row is retained through the dedup window; it is never
// physically deleted here, so a replayed event never re-downloads or re-dispatches.
func (s *PGStore) MarkMediaTerminal(ctx context.Context, id, state string, now time.Time) error {
	if id == "" || (state != "failed" && state != "expired") {
		return ErrMediaState
	}
	return s.inTx(ctx, func(tx repo.Tx) error {
		tag, e := tx.Exec(ctx, `UPDATE np_feishu_media_binding SET state=$2 WHERE id=$1 AND state IN ('pending','stored')`, id, state)
		if e != nil {
			return e
		}
		n, e := tag.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return ErrMediaState
		}
		return nil
	})
}

const mediaBindingCols = `id,bot_channel_id,message_id,image_key,manifest_sha,asset_sha,file_id,media_type,width,height,size_bytes,tenant,sender_open_id,app_id,content_sha,manifest_json,state,delivery_id,created_at,expires_at`

func scanMediaBinding(r rowScanner) (*MediaBinding, error) {
	var b MediaBinding
	if e := r.Scan(&b.ID, &b.BotChannelID, &b.MessageID, &b.ImageKey, &b.ManifestSHA, &b.AssetSHA, &b.FileID, &b.Media, &b.Width, &b.Height, &b.Size, &b.Tenant, &b.SenderOpenID, &b.AppID, &b.ContentSHA, &b.ManifestJSON, &b.State, &b.DeliveryID, &b.Created, &b.Expires); e != nil {
		return nil, e
	}
	b.Created, b.Expires = b.Created.UTC(), b.Expires.UTC()
	return &b, nil
}

// RecoverableMediaBindings lists accepted-but-not-dispatched bindings (pending or
// stored) that have not expired, oldest first, for startup recovery after a crash.
// A pending row resumes download; a stored row resumes dispatch. Terminal and
// dispatched rows are never returned, so recovery never re-sends a bound delivery.
func (s *PGStore) RecoverableMediaBindings(ctx context.Context, now time.Time, limit int) ([]MediaBinding, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, s.t, `SELECT `+mediaBindingCols+` FROM np_feishu_media_binding WHERE state IN ('pending','stored') AND expires_at>$1 ORDER BY created_at LIMIT $2`, now.UTC(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MediaBinding
	for rows.Next() {
		b, e := scanMediaBinding(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}
