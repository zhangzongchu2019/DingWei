package fileservice

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/inboundimage"
)

// Feishu chat media is a private resource class distinct from the permanent
// clarification evidence. Bytes live only in the file-service metadata database,
// never in objects/files/spec_permanent_object and never reachable via /f/.
// The Hub proxies each read after current ownership/grant revalidation; there is
// no public Bearer <REDACTED> URL. Resources expire after Retention (7 days) and
// are refused once expired, then reclaimed by DeleteExpired.
const (
	FeishuMediaRetention   = 7 * 24 * time.Hour
	FeishuMediaTenantQuota = 256 << 20
	FeishuMediaTotalQuota  = 1 << 30
)

type FeishuMediaHandler struct {
	Repo        *Repository
	Token       string
	Retention   time.Duration
	TenantQuota int64
	TotalQuota  int64
	Now         func() time.Time
	OnDeny      func(MediaDenyAudit)
}

var feishuMediaID = regexp.MustCompile(`^[a-f0-9]{64}$`)
var feishuMediaTenant = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

func (h FeishuMediaHandler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now().UTC()
}

func (h FeishuMediaHandler) retention() time.Duration {
	if h.Retention > 0 {
		return h.Retention
	}
	return FeishuMediaRetention
}

func (h FeishuMediaHandler) tenantQuota() int64 {
	if h.TenantQuota > 0 {
		return h.TenantQuota
	}
	return FeishuMediaTenantQuota
}

func (h FeishuMediaHandler) totalQuota() int64 {
	if h.TotalQuota > 0 {
		return h.TotalQuota
	}
	return FeishuMediaTotalQuota
}

// MediaDenyAudit is the minimal isolation deny record: timestamp, domain and a
// closed-set reason code. It never carries image_key, file_id, tenant or body.
type MediaDenyAudit struct {
	At     time.Time
	Domain string
	Reason string
}

func (h FeishuMediaHandler) denyAudit(reason string) {
	rec := MediaDenyAudit{At: h.now(), Domain: "fileservice", Reason: reason}
	if h.OnDeny != nil {
		h.OnDeny(rec)
		return
	}
	log.Printf("tenant_deny domain=%s reason=%s at=%s", rec.Domain, rec.Reason, rec.At.Format(time.RFC3339Nano))
}

func (h FeishuMediaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.Repo == nil || h.Token == "" || !sameSecret(bearer(r), h.Token) {
		h.denyAudit("service_auth")
		hide(w)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	switch r.Method {
	case http.MethodPost:
		h.store(w, r)
	case http.MethodGet:
		h.read(w, r)
	default:
		hide(w)
	}
}

func (h FeishuMediaHandler) store(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if len(q) != 1 || len(q["tenant"]) != 1 || !feishuMediaTenant.MatchString(q.Get("tenant")) {
		h.denyAudit("bad_request")
		hide(w)
		return
	}
	tenant := q.Get("tenant")
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, inboundimage.MaxBytes+1))
	if e != nil || len(b) > inboundimage.MaxBytes {
		http.Error(w, "image too large", http.StatusRequestEntityTooLarge)
		return
	}
	media, width, height, e := inboundimage.Validate(b)
	if e != nil {
		http.Error(w, "unsupported image", http.StatusUnsupportedMediaType)
		return
	}
	now := h.now()
	expires := now.Add(h.retention())
	tx, e := h.Repo.db.BeginTx(r.Context(), nil)
	if e != nil {
		http.Error(w, "private storage unavailable", http.StatusServiceUnavailable)
		return
	}
	defer tx.Rollback()
	var tenantSize, totalSize int64
	if e = tx.QueryRowContext(r.Context(), `SELECT COALESCE(sum(size_bytes),0) FROM feishu_private_media WHERE tenant=?`, tenant).Scan(&tenantSize); e != nil ||
		tenantSize+int64(len(b)) > h.tenantQuota() {
		http.Error(w, "private storage quota", http.StatusInsufficientStorage)
		return
	}
	if e = tx.QueryRowContext(r.Context(), `SELECT COALESCE(sum(size_bytes),0) FROM feishu_private_media`).Scan(&totalSize); e != nil ||
		totalSize+int64(len(b)) > h.totalQuota() {
		http.Error(w, "private storage quota", http.StatusInsufficientStorage)
		return
	}
	var nonce [32]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		http.Error(w, "private storage unavailable", http.StatusServiceUnavailable)
		return
	}
	id := hex.EncodeToString(nonce[:])
	sha := inboundimage.AssetSHA(b)
	if _, e = tx.ExecContext(r.Context(),
		`INSERT INTO feishu_private_media(id,tenant,media_type,sha256,body,size_bytes,created_at,expires_at) VALUES(?,?,?,?,?,?,?,?)`,
		id, tenant, media, sha, b, int64(len(b)), now.Format(time.RFC3339Nano), expires.UnixNano()); e != nil {
		http.Error(w, "private storage unavailable", http.StatusServiceUnavailable)
		return
	}
	if e = tx.Commit(); e != nil {
		http.Error(w, "private storage unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"file_id": id, "media_type": media, "sha256": sha, "size": len(b),
		"width": width, "height": height, "expires_at": expires.Format(time.RFC3339Nano),
	})
}

func (h FeishuMediaHandler) read(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if len(q) != 2 || len(q["file_id"]) != 1 || len(q["tenant"]) != 1 ||
		!feishuMediaID.MatchString(q.Get("file_id")) || !feishuMediaTenant.MatchString(q.Get("tenant")) {
		h.denyAudit("bad_request")
		hide(w)
		return
	}
	var b []byte
	var media string
	var expiresNano int64
	e := h.Repo.db.QueryRowContext(r.Context(),
		`SELECT media_type,body,expires_at FROM feishu_private_media WHERE id=? AND tenant=?`,
		q.Get("file_id"), q.Get("tenant")).Scan(&media, &b, &expiresNano)
	if e != nil {
		h.denyAudit("tenant_or_missing")
		hide(w)
		return
	}
	if h.now().UnixNano() >= expiresNano {
		// Expired resources are refused, never served; reclaim follows.
		h.denyAudit("expired")
		hide(w)
		return
	}
	w.Header().Set("Content-Type", media)
	w.Header().Set("Content-Disposition", "inline; filename=feishu-image")
	w.Write(b)
}

// DeleteExpired reclaims resources whose retention has elapsed. It is invoked
// periodically and at startup; it never touches permanent clarification evidence
// or generic files.
func (r *Repository) DeleteExpiredFeishuMedia(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM feishu_private_media WHERE expires_at<=?`, now.UTC().UnixNano())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
