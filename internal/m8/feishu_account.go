package m8

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/feishuaccount"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"net/http"
	"time"
)

type accountProofKey struct{}

func (h *Hub) accountProofContext(ctx context.Context, msg model.Message) context.Context {
	p := msg.FeishuAccount
	if p == nil || !p.Verified || !trustedViewUnlockIngress(msg.IngressProvenance) || h.FeishuReplies == nil {
		return ctx
	}
	digest := sha256.Sum256([]byte(msg.Content))
	if p.Bot != msg.BotChannelID || p.Subject == "" || p.Subject != msg.SenderOpenID || p.MessageID != msg.ID || p.Tenant == "" || p.Tenant != p.SenderTenant || p.SenderType != "user" || !hmac.Equal([]byte(p.ContentSHA), []byte(hex.EncodeToString(digest[:]))) {
		return ctx
	}
	scope, ok := h.FeishuReplies.Scope(p.Bot)
	if !ok || scope.App != p.App || scope.Tenant != p.Tenant {
		return ctx
	}
	proof := feishuaccount.Proof{Kind: "bot", Issuer: p.Bot, AuthorityRef: p.Bot, App: p.App, Tenant: p.Tenant, Subject: p.Subject, UnionID: p.UnionID, Epoch: scope.Epoch}
	return context.WithValue(ctx, accountProofKey{}, proof)
}
func (h *Hub) ObserveFeishuAuthentication(ctx context.Context, owner string, ident identity.Identity) {
	p, ok := ctx.Value(accountProofKey{}).(feishuaccount.Proof)
	if !ok || ident.Provider != "feishu" || ident.Issuer != p.Issuer || ident.Subject != p.Subject {
		return
	}
	p.Owner = owner
	h.FeishuAccounts.ObserveVerifiedAccount(ctx, p)
}
func (h *Hub) ObserveFeishuOAuth(ctx context.Context, owner, seat string, p extshared.Principal) {
	if p.Provider != "feishu" {
		return
	}
	h.FeishuAccounts.ObserveVerifiedAccount(ctx, feishuaccount.Proof{Kind: "oauth", Issuer: p.Issuer, AuthorityRef: seat, Owner: owner, App: p.Issuer, Tenant: p.TenantKey, Subject: p.Subject, UnionID: p.UnionID})
}
func (h *Hub) StartFeishuAccountMaintenance() {
	if h.FeishuAccounts == nil {
		return
	}
	h.accountMaintenanceOnce.Do(func() { h.backgroundWork("owned", func() { h.FeishuAccounts.Maintain(h.lifetime().ctx) }) })
}
func accountHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, private")
	w.Header().Set("Vary", "Cookie")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
}
func (h *Hub) accountOwner(w http.ResponseWriter, r *http.Request) (string, bool) {
	accountHeaders(w)
	if h.Identity == nil || h.Onboarding == nil {
		writeAgentWSError(w, 403, "new_platform_required")
		return "", false
	}
	c, e := r.Cookie(httpapi.SessionCookie)
	if e != nil || c.Value == "" {
		writeAgentWSError(w, 401, "unauthenticated")
		return "", false
	}
	// Non-rendering N3 kernel; never fall back to legacy auth/capability/owner query.
	u, e := h.Onboarding.ResolveSession(r.Context(), c.Value)
	if e != nil {
		if errors.Is(e, identity.ErrMustChange) {
			writeAgentWSError(w, 403, "must_change_password")
		} else {
			writeAgentWSError(w, 401, "unauthenticated")
		}
		return "", false
	}
	if u == nil || u.State != identity.UserActive {
		writeAgentWSError(w, 403, "inactive")
		return "", false
	}
	return u.UserIDLC(), true
}
func (h *Hub) HandleFeishuAccounts(w http.ResponseWriter, r *http.Request) {
	accountHeaders(w)
	owner, ok := h.accountOwner(w, r)
	if !ok {
		return
	}
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
		writeAgentWSError(w, 405, "method_not_allowed")
		return
	}
	work, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	rows, e := h.FeishuAccounts.List(work, owner)
	if e != nil {
		writeAgentWSError(w, 503, "account_observation_unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"accounts": rows, "notice": "仅查看已验证账号资料，尚未开启提醒。认证后被动观察保留30天，最小审计保留7天；普通访问不续期。原认证身份保留遵循原账号规则。", "limit": 400, "observation_enabled": h.FeishuAccounts != nil && h.FeishuAccounts.Enabled})
}
func (h *Hub) HandleFeishuAccountPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.accountOwner(w, r); !ok {
		return
	}
	hash := sha256.Sum256([]byte(feishuAccountJS))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'sha256-"+base64.StdEncoding.EncodeToString(hash[:])+"'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(feishuAccountHTML + "<script>" + feishuAccountJS + "</script>"))
}

const feishuAccountHTML = `<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>本人飞书账号资料</title><style>body{font:16px system-ui;margin:16px;color:#17202a;background:#f8fafb}main{max-width:64rem;margin:auto}a,button{display:inline-block;min-height:44px;line-height:44px}article{background:white;border:1px solid #ddd;border-radius:8px;padding:16px;margin:16px 0;overflow-wrap:anywhere}dt{font-weight:600;margin-top:8px}dd{margin:4px 0;overflow-wrap:anywhere}button{padding:0 16px}p{line-height:1.6}</style><main><a href="/console">返回 Console</a><h1>本人飞书账号资料</h1><p>仅查看已验证账号资料，尚未开启提醒。认证后被动观察保留30天，最小审计保留7天；普通访问不续期。旧认证身份不随观察过期删除。仅同一来源域核对，不跨应用合并或换算。</p><p id="status" role="status">正在读取本人资料</p><button id="refresh" type="button">刷新</button><section id="accounts" aria-label="本人飞书账号"></section><p>最多显示最近200条观察及200条已有绑定。仅有 MCP 接入权限的账号不会因此获得 Console 登录权限。</p></main>`
const feishuAccountJS = `(()=>{const status=document.getElementById('status'),list=document.getElementById('accounts');async function load(){status.textContent='正在读取本人资料';try{const r=await fetch('/api/console/me/feishu-accounts',{cache:'no-store',credentials:'same-origin'});if(!r.ok){status.textContent=r.status===401?'当前会话已失效，请返回 Console 登录':r.status===403?'当前会话不可查看':'资料暂不可用，请稍后刷新';list.replaceChildren();return}const d=await r.json();list.replaceChildren();for(const row of d.accounts||[]){const card=document.createElement('article'),dl=document.createElement('dl');for(const [label,value] of [['来源',row.source==='oauth'?'OAuth':row.source==='bound'?'已有绑定':'机器人'],['来源域',row.source_issuer],['应用',row.app_id||'域资料待补齐'],['状态',row.status],['open_id',row.open_id_masked],['union_id',row.union_id_masked],['首次验证',row.verified_at||'待下次成功认证补齐'],['最近认证观察',row.last_seen_at||'无近期观察']]){const dt=document.createElement('dt'),dd=document.createElement('dd');dt.textContent=label;dd.textContent=value;dl.append(dt,dd)}card.append(dl);list.append(card)}status.textContent=list.childElementCount?'已显示本人资料（标识已脱敏）':(d.observation_enabled?'暂无本人近期观察；下次成功飞书认证后可补齐':'暂无近期观察；账号观察尚未启用')}catch(_){status.textContent='资料暂不可用，请稍后刷新';list.replaceChildren()}}document.getElementById('refresh').onclick=load;load()})();`
