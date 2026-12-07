package m8

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"net/http"
	"strings"
)

//go:embed console_kb_read.html
var kbReadHTML string

//go:embed console_kb_read.js
var kbReadJS string

// HandleKBReadPage 只读检索页（KB-006）。复用 R5 CSP script-hash／no-store／nosniff 范式；
// 不覆盖 PWA bootstrap、不退回旧 renderer；合成身份切换器不入生产。
func (h *Hub) HandleKBReadPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if h.KBReader == nil {
		kbReadError(w, kbErrUnavailable)
		return
	}
	sum := sha256.Sum256([]byte(kbReadJS))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'; style-src 'unsafe-inline'; connect-src 'self'; img-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(strings.Replace(kbReadHTML, "/*KB_SCRIPT*/", kbReadJS, 1)))
}
