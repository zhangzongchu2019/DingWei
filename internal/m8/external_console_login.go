package m8

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

const externalLegacyCookie = "dw_extconsole_legacy_login"

type externalLegacyLogin struct {
	seat    string
	expires time.Time
}

type externalLoginWriter struct{ target io.Writer }

func (w externalLoginWriter) Write(raw []byte) (int, error) {
	old := []byte("location.replace('/console');return}if(r.status===202)")
	newValue := []byte("const d=await r.json();location.replace(d.external&&typeof d.redirect==='string'&&d.redirect.startsWith('/console/ext/')?d.redirect:'/console');return}if(r.status===202)")
	_, err := w.target.Write(bytes.Replace(raw, old, newValue, 1))
	if err != nil {
		return 0, err
	}
	return len(raw), nil
}
func (h *Hub) legacyLoginWriter(w http.ResponseWriter) io.Writer {
	if h.ExternalConsole != nil && h.ExternalConsoleLogin != nil {
		return externalLoginWriter{target: w}
	}
	return w
}

func (h *Hub) consoleLoginNow() time.Time {
	if h.ExternalConsole != nil {
		return h.now()
	}
	return time.Now()
}

func (h *Hub) bindExternalLegacyBrowser(w http.ResponseWriter, code string) {
	if h.ExternalConsole == nil || h.ExternalConsoleLogin == nil {
		return
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return
	}
	nonce := hex.EncodeToString(b)
	s := h.consoleLogins()
	s.mu.Lock()
	if t := s.tickets[code]; t != nil {
		t.browserHash = extconsole.Hash(nonce)
	}
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: externalLegacyCookie, Value: nonce, Path: "/console/login", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(consoleLoginTTL.Seconds())})
}

func (s *consoleLoginStore) claimHTTP(now time.Time, code string, r *http.Request) (consoleLoginTicket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepLocked(now)
	ticket, ok := s.tickets[code]
	if !ok || ticket.confirmedAt.IsZero() {
		return consoleLoginTicket{}, false
	}
	if ticket.external != nil {
		var value string
		count := 0
		for _, c := range r.Cookies() {
			if c.Name == externalLegacyCookie {
				value = c.Value
				count++
			}
		}
		if count != 1 || len(value) != 64 || ticket.browserHash == "" || ticket.browserHash != extconsole.Hash(value) || now.Before(ticket.createdAt) || !now.Before(ticket.createdAt.Add(consoleLoginTTL)) {
			return consoleLoginTicket{}, false
		}
	}
	delete(s.tickets, code)
	return *ticket, true
}

func (h *Hub) dispatchExternalLegacyLogin(ctx context.Context, msg model.Message, code string) (model.PrefixDispatchResult, bool, error) {
	denied := model.PrefixDispatchResult{Matched: true, Reply: "外部席位登录未确认，请使用页面的外部席位入口。"}
	meta := msg.FeishuReply
	if h.ExternalConsole == nil || h.ExternalConsoleLogin == nil || model.NormalizeIngressProvenance(msg.IngressProvenance) == model.IngressUntrusted || meta == nil || !meta.Authenticated || meta.AppID != h.ExternalConsole.Issuer || meta.Tenant != h.ExternalConsole.TenantKey || meta.SenderTenant != h.ExternalConsole.TenantKey || strings.TrimSpace(msg.SenderOpenID) == "" {
		return denied, true, nil
	}
	proof := extshared.Principal{Provider: "feishu", Issuer: meta.AppID, TenantKey: meta.SenderTenant, Subject: msg.SenderOpenID}
	s := h.consoleLogins()
	s.mu.Lock()
	defer s.mu.Unlock()
	now := h.consoleLoginNow()
	s.sweepLocked(now)
	ticket, ok := s.tickets[code]
	if !ok || ticket.browserHash == "" || !ticket.confirmedAt.IsZero() || now.Before(ticket.createdAt) || !now.Before(ticket.createdAt.Add(consoleLoginTTL)) {
		return denied, true, nil
	}
	seats, err := h.ExternalConsole.Seats(ctx, proof)
	if err != nil || len(seats) != 1 {
		return denied, true, nil
	}
	if !h.consoleLoginNow().Before(ticket.createdAt.Add(consoleLoginTTL)) {
		return denied, true, nil
	}
	snapshot, raw, err := h.ExternalConsole.Issue(ctx, proof, seats[0].SeatID)
	if err != nil {
		return denied, true, nil
	}
	ticket.sessionToken = raw
	ticket.principalID = snapshot.PrincipalID
	ticket.confirmedAt = h.consoleLoginNow()
	ticket.external = &externalLegacyLogin{seat: snapshot.SeatID, expires: snapshot.ExpiresAt}
	return model.PrefixDispatchResult{Matched: true, Reply: "外部席位登录已确认，请返回原页面。"}, true, nil
}

func (h *Hub) completeExternalLegacyLogin(w http.ResponseWriter, ticket consoleLoginTicket) {
	cookie, err := extconsole.SessionCookie(ticket.sessionToken, ticket.external.expires, h.consoleLoginNow())
	if err != nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, cookie)
	http.SetCookie(w, &http.Cookie{Name: externalLegacyCookie, Value: "", Path: "/console/login", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"confirmed": true, "external": true, "redirect": "/console/ext/" + url.PathEscape(ticket.external.seat)})
}
