package m8

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"net/http"
	"path"
	"strings"
)

//go:embed pwa-assets/*
var consolePWAAssets embed.FS

type pwaAsset struct {
	file   string
	mime   string
	sha256 string
}

var consolePWAAssetFiles = map[string]pwaAsset{
	"icon-192-bb34012aa73c5a11.png":          {"pwa-assets/icon-192-bb34012aa73c5a11.png", "image/png", "bb34012aa73c5a11bade600f33939d9d3d2186fad6033d15d867e9750555a3c6"},
	"icon-512-any-52facc9d108f6d34.png":      {"pwa-assets/icon-512-any-52facc9d108f6d34.png", "image/png", "52facc9d108f6d34099b439dd0e655da725800468a120e3ae74b9664b2d9678d"},
	"icon-512-maskable-0c237876150528a4.png": {"pwa-assets/icon-512-maskable-0c237876150528a4.png", "image/png", "0c237876150528a43a6d62b2ae5ab5c1989c260cfd6093de5e508bc9da4b0d0d"},
	"apple-touch-icon-832a6359cc127e8e.png":  {"pwa-assets/apple-touch-icon-832a6359cc127e8e.png", "image/png", "832a6359cc127e8eceb2db7c34b8901ba81abdc6d71bd84319834b1a860489a5"},
	"offline-60daa357a4ae65c6.html":          {"pwa-assets/offline-60daa357a4ae65c6.html", "text/html; charset=utf-8", "60daa357a4ae65c633fb3c0b9ca41a408b55b0194afc5b27e20699de547ee7e5"},
}

const consolePWAManifest = `{"id":"/console/","name":"DingWei","short_name":"DingWei","start_url":"/console/","scope":"/console/","display":"standalone","lang":"zh-CN","theme_color":"#1d4e79","background_color":"#1d4e79","icons":[{"src":"/console/pwa/assets/icon-192-bb34012aa73c5a11.png","sizes":"192x192","type":"image/png","purpose":"any"},{"src":"/console/pwa/assets/icon-512-any-52facc9d108f6d34.png","sizes":"512x512","type":"image/png","purpose":"any"},{"src":"/console/pwa/assets/icon-512-maskable-0c237876150528a4.png","sizes":"512x512","type":"image/png","purpose":"maskable"}]}`

func (h *Hub) HandleConsolePWAManifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	_, _ = w.Write([]byte(consolePWAManifest))
}

func (h *Hub) HandleConsolePWAServiceWorker(w http.ResponseWriter, r *http.Request) {
	h.serveConsolePWAWorker(w, "pwa-assets/sw.js")
}

func (h *Hub) HandleConsolePWARetireServiceWorker(w http.ResponseWriter, r *http.Request) {
	h.serveConsolePWAWorker(w, "pwa-assets/retire-sw.js")
}

func (h *Hub) serveConsolePWAWorker(w http.ResponseWriter, asset string) {
	body, err := consolePWAAssets.ReadFile(asset)
	if err != nil {
		http.Error(w, "PWA service worker unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Service-Worker-Allowed", "/console/")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'")
	_, _ = w.Write(body)
}

func (h *Hub) HandleConsolePWAClient(w http.ResponseWriter, r *http.Request) {
	body, err := consolePWAAssets.ReadFile("pwa-assets/client.js")
	if err != nil {
		http.Error(w, "PWA client unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	_, _ = w.Write(body)
}

func (h *Hub) HandleConsolePWAAsset(w http.ResponseWriter, r *http.Request) {
	name := path.Base(r.PathValue("asset"))
	asset, ok := consolePWAAssetFiles[name]
	if !ok || name != r.PathValue("asset") {
		http.NotFound(w, r)
		return
	}
	body, err := consolePWAAssets.ReadFile(asset.file)
	if err != nil {
		http.Error(w, "PWA asset unavailable", http.StatusInternalServerError)
		return
	}
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != asset.sha256 {
		http.Error(w, "PWA asset integrity failure", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", asset.mime)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if name == "offline-60daa357a4ae65c6.html" {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Frame-Options", "DENY")
	}
	_, _ = w.Write(body)
}

func addConsolePWAMetadata(page string) string {
	const head = `<link rel="manifest" href="/console/pwa/manifest.webmanifest"><link rel="apple-touch-icon" sizes="180x180" href="/console/pwa/assets/apple-touch-icon-832a6359cc127e8e.png"><meta name="theme-color" content="#1d4e79">`
	controls := `<aside id="pwaControls" aria-label="应用安装与更新"><div id="pwaInstallHelp" hidden><span>iOS Safari：分享 → 添加到主屏幕</span><button id="pwaInstallHelpClose" type="button" aria-label="关闭安装提示">关闭</button></div><button id="pwaInstall" type="button" hidden>安装应用</button><button id="pwaUpdate" type="button" hidden>更新应用</button></aside>`
	// Only the tabs belong to this insertion point; adjacent panels may vary.
	const toolbarMarker = `<div id=tabs></div>`
	if strings.Contains(page, toolbarMarker) {
		page = strings.Replace(page, toolbarMarker, toolbarMarker+strings.Replace(controls, `id="pwaControls"`, `id="pwaControls" class="pwa-toolbar-controls"`, 1), 1)
	} else {
		page += controls
	}
	if i := indexAfterHeadStart(page); i >= 0 {
		page = page[:i] + head + page[i:]
	}
	return page + `<style>#pwaControls{position:static;z-index:auto;display:flex;align-items:center;gap:6px;flex:0 1 auto;min-width:0;max-width:min(48vw,480px);font:14px/1.4 system-ui,sans-serif}#pwaControls[hidden],#pwaControls [hidden]{display:none!important}#pwaControls button,#pwaControls #pwaInstallHelp{flex:0 0 auto;padding:6px 9px;border:1px solid #8aa2b8;border-radius:8px;background:#fff;color:#17324d;box-shadow:0 2px 10px #0002}#pwaControls #pwaInstallHelp{display:flex;align-items:center;gap:4px;max-width:220px;min-width:0}#pwaInstallHelp span{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}#pwaControls #pwaInstallHelpClose{flex:none;min-width:40px;min-height:40px;padding:2px 5px}#pwaControls:not(.pwa-toolbar-controls){position:fixed;right:max(12px,env(safe-area-inset-right));bottom:max(12px,env(safe-area-inset-bottom));z-index:2147483000}@media(max-width:768px){.console-toprow #pwaControls{gap:2px;max-width:46vw;flex-wrap:wrap;justify-content:flex-end}.console-toprow #pwaControls button{padding:5px 6px;font-size:12px}.console-toprow #pwaControls #pwaInstallHelp{flex:0 1 auto;min-width:56px;max-width:36vw;font-size:11px}}#pwaUpdateStatus{position:fixed;top:64px;right:12px;z-index:2147483000;width:380px;max-width:calc(100vw - 24px);padding:10px;border:1px solid #8aa2b8;border-radius:8px;background:#fff;color:#17324d;white-space:normal}@media(display-mode:standalone){#pwaInstall,#pwaInstallHelp{display:none!important}}</style><script src="/console/pwa/client.js" defer></script>`
}

func indexAfterHeadStart(page string) int {
	for i := 0; i+6 <= len(page); i++ {
		if page[i:i+6] == "<head>" || page[i:i+6] == "<HEAD>" {
			return i + 6
		}
	}
	// Existing Console documents omit an explicit head element; place metadata
	// immediately after the first viewport meta so it remains in the head.
	needle := `<meta name=viewport`
	for i := 0; i+len(needle) <= len(page); i++ {
		if page[i:i+len(needle)] == needle {
			if end := indexByte(page, '>', i); end >= 0 {
				return end + 1
			}
		}
	}
	return -1
}

func indexByte(s string, b byte, start int) int {
	for i := start; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func setConsolePWAHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "manifest-src 'self'; worker-src 'self'")
}
