package m8

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
)

func (h *Hub) HandleConsoleFeishuContacts(w http.ResponseWriter, r *http.Request) {
	accountHeaders(w)
	owner, ok := h.helperConsoleActor(w, r)
	if !ok {
		return
	}
	s := h.contactStore()
	if s == nil || !feishuContactsEnabled() {
		helperConsoleError(w, 503, "contacts_paused")
		return
	}
	if r.Method == "GET" {
		agents, e := h.Identity.Store.ListAgents(r.Context(), owner)
		if e != nil {
			helperConsoleError(w, 503, "unavailable")
			return
		}
		type agentView struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			State string `json:"state"`
		}
		type grantView struct {
			ID      string `json:"id"`
			AgentID string `json:"agent_id"`
			Contact string `json:"contact"`
			Address string `json:"address"`
			Revoked bool   `json:"revoked"`
		}
		av := []agentView{}
		gv := []grantView{}
		bots := []string{}
		for _, a := range agents {
			av = append(av, agentView{a.ID, h.Identity.FullName(r.Context(), &a), string(a.State)})
			gs, e := s.ContactOwnerGrants(r.Context(), owner, a.ID)
			if e != nil {
				helperConsoleError(w, 503, "unavailable")
				return
			}
			for _, g := range gs {
				v := g.Principal.OpenID
				if len(v) > 4 {
					v = "…" + v[len(v)-4:]
				}
				gv = append(gv, grantView{g.ID, g.AgentID, g.Principal.Bot + " / " + v, g.Principal.OpenID + "#" + AgentKeyID(owner) + "#" + h.botName(g.Principal.Bot), g.Revoked})
			}
		}
		if h.FeishuReplies != nil {
			for bot := range h.FeishuReplies.Domains {
				bots = append(bots, bot)
			}
		}
		sort.Strings(bots)
		helperConsoleJSON(w, 200, map[string]any{"agents": av, "contacts": gv, "bots": bots})
		return
	}
	if r.Method != "POST" {
		helperConsoleError(w, 405, "method_not_allowed")
		return
	}
	var in struct {
		Action string `json:"action"`
		Agent  string `json:"agent_id"`
		Bot    string `json:"bot"`
		Grant  string `json:"grant_id"`
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 4097))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil {
		helperConsoleError(w, 400, "invalid_request")
		return
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		helperConsoleError(w, 400, "invalid_request")
		return
	}
	if in.Action == "revoke" {
		if e := s.RevokeContact(r.Context(), owner, in.Grant, h.now()); e != nil {
			helperConsoleError(w, 403, "contact_unavailable")
			return
		}
		helperConsoleJSON(w, 200, map[string]bool{"revoked": true})
		return
	}
	if in.Action != "generate" || h.FeishuReplies == nil {
		helperConsoleError(w, 400, "invalid_request")
		return
	}
	scope, ok := h.FeishuReplies.Scope(in.Bot)
	if !ok || h.FeishuReplies.CheckDomain == nil || h.FeishuReplies.CheckDomain(r.Context(), scope) != nil {
		helperConsoleError(w, 403, "bot_unavailable")
		return
	}
	code := identity.ContactRandom()
	now := h.now().UTC()
	inv := identity.ContactInvite{ID: identity.ContactRandom(), Owner: owner, AgentID: in.Agent, Digest: identity.ContactDigest(code), Scope: identity.ContactScope{Bot: scope.Bot, App: scope.App, Tenant: scope.Tenant, Epoch: scope.Epoch}, Expires: now.Add(identity.ContactInviteTTL)}
	if e := s.CreateContactInvite(r.Context(), inv, now); e != nil {
		helperConsoleError(w, 403, "agent_unavailable")
		return
	}
	helperConsoleJSON(w, 200, map[string]any{"code": code, "command": "#联系绑定 " + code, "expires_at": inv.Expires, "notice": fmt.Sprintf("请将确认码私下交给指定联系人，让其在所选机器人私聊发送该命令；%d分钟有效、一次性，绑定即允许双方私聊。请勿公开此码。", identity.ContactInviteTTL/time.Minute)})
}
func (h *Hub) HandleConsoleFeishuContactPage(w http.ResponseWriter, r *http.Request) {
	accountHeaders(w)
	if _, ok := h.accountOwner(w, r); !ok {
		return
	}
	hash := sha256.Sum256([]byte(feishuContactsJS))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'sha256-"+base64.StdEncoding.EncodeToString(hash[:])+"'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(feishuContactsHTML + "<script>" + feishuContactsJS + "</script>"))
}

const feishuContactsHTML = `<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Agent 飞书联系人</title><style>body{font:16px system-ui;max-width:70rem;margin:24px auto;padding:12px}button,select{min-height:40px;margin:6px}article,pre{padding:12px;border:1px solid #ccd;overflow-wrap:anywhere;white-space:pre-wrap}</style><a href="/console">返回 Console</a>` + feishuContactsFormHTML
const feishuContactsFormHTML = `<h2>Agent 飞书联系人</h2><p>仅管理自己的指定 Agent。确认码绑定即允许该联系人与此 Agent 双向私聊，不授予平台账号或 Console 权限。</p><label>Agent <select id="contactAgent"></select></label><label>机器人 <select id="contactBot"></select></label><button id="generateContact" type="button">生成飞书联系人确认码</button><p id="contactStatus" role="status"></p><pre id="contactCode" hidden></pre><h2>已授权联系人</h2><section id="contactList"></section>`
const feishuContactsJS = `function mountFeishuContacts(root){const $=id=>root.querySelector('#'+id),status=$('contactStatus');async function request(body){const r=await fetch('/api/console/feishu-contacts',{cache:'no-store',credentials:'same-origin',...(body?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}:{})});if(!r.ok)throw Error('请求未完成（'+r.status+'），请刷新确认状态');return r.json()}async function load(){try{const d=await request();$('contactAgent').replaceChildren();$('contactBot').replaceChildren();$('contactList').replaceChildren();for(const a of d.agents||[]){if(a.state&&a.state!=="active")continue;const o=document.createElement('option');o.value=a.id;o.textContent=a.name;$('contactAgent').append(o)}for(const b of d.bots||[]){const o=document.createElement('option');o.value=b;o.textContent=b;$('contactBot').append(o)}for(const c of d.contacts||[]){const card=document.createElement('article'),label=document.createElement('span'),b=document.createElement('button');label.textContent=c.contact+' · '+c.address+' · '+((d.agents||[]).find(a=>a.id===c.agent_id)||{}).name+' · '+(c.revoked?'已撤销':'双向授权');card.append(label);if(!c.revoked){b.textContent='撤销';b.onclick=async()=>{b.disabled=true;try{await request({action:'revoke',grant_id:c.id});status.textContent='授权已撤销';await load()}catch(e){status.textContent=e.message;b.disabled=false}};card.append(b)}$('contactList').append(card)}}catch(e){status.textContent=e.message}}$('generateContact').onclick=async()=>{const b=$('generateContact');b.disabled=true;$('contactCode').hidden=true;$('contactCode').textContent='';try{const d=await request({action:'generate',agent_id:$('contactAgent').value,bot:$('contactBot').value});$('contactCode').textContent=d.command+'\n到期：'+d.expires_at+'\n'+d.notice;$('contactCode').hidden=false;status.textContent='确认码已生成，请私下交给指定联系人'}catch(e){status.textContent=e.message}finally{b.disabled=false}};load()}
if(document.getElementById('generateContact'))mountFeishuContacts(document);`
