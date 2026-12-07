package m8

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConsolePWAPublicArtifactsAndHeaders(t *testing.T) {
	hub := &Hub{}
	manifest := httptest.NewRecorder()
	hub.HandleConsolePWAManifest(manifest, httptest.NewRequest("GET", "/console/pwa/manifest.webmanifest", nil))
	if manifest.Code != 200 || manifest.Header().Get("Content-Type") != "application/manifest+json; charset=utf-8" || manifest.Header().Get("Cache-Control") != "no-store" || manifest.Header().Get("Set-Cookie") != "" {
		t.Fatalf("manifest public response headers/status: %d %#v", manifest.Code, manifest.Header())
	}
	var m map[string]any
	if err := json.Unmarshal(manifest.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m["id"] != "/console/" || m["start_url"] != "/console/" || m["scope"] != "/console/" || m["display"] != "standalone" {
		t.Fatalf("manifest identity mismatch: %#v", m)
	}
	icons, ok := m["icons"].([]any)
	if !ok || len(icons) != 3 {
		t.Fatalf("manifest icon set: %#v", m["icons"])
	}

	sw := httptest.NewRecorder()
	hub.HandleConsolePWAServiceWorker(sw, httptest.NewRequest("GET", "/console/pwa/sw.js", nil))
	if sw.Code != 200 || sw.Header().Get("Cache-Control") != "no-cache" || sw.Header().Get("Service-Worker-Allowed") != "/console/" || sw.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(sw.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("SW headers/status: %d %#v", sw.Code, sw.Header())
	}
	if strings.Count(string(sw.Body.Bytes()), "cache.put(") != 1 || strings.Contains(string(sw.Body.Bytes()), "cache.add(") || strings.Contains(string(sw.Body.Bytes()), "cache.addAll(") {
		t.Fatal("worker cache writes must be limited to the verified install allowlist")
	}
	for _, marker := range []string{"credentials: 'omit'", "redirect: 'error'", "cache: 'no-store'", "PWA_PURGE_PRIVATE", "PWA_UPDATE_SAFETY_CHECK", "skipWaiting()", "request.mode === 'navigate'"} {
		if !strings.Contains(string(sw.Body.Bytes()), marker) {
			t.Errorf("SW missing safety behavior %q", marker)
		}
	}
	workerText := string(sw.Body.Bytes())
	for _, marker := range []string{"sourceURL.origin !== self.location.origin", "sourceURL.pathname === '/console'", "client.frameType !== 'nested'"} {
		if !strings.Contains(workerText, marker) {
			t.Errorf("SW source/client boundary missing %q", marker)
		}
	}
	clientText, err := consolePWAAssets.ReadFile("pwa-assets/client.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"allFramesSafe(document)", "child.location.origin !== location.origin", "state.pendingWrites !== 0", "document.readyState !== 'loading'", "accepted beacons pending until this document is replaced/closed"} {
		if !strings.Contains(string(clientText), marker) {
			t.Errorf("PWA client safety/layout behavior missing %q", marker)
		}
	}
	retire, err := consolePWAAssets.ReadFile("pwa-assets/retire-sw.js")
	if err != nil {
		t.Fatal(err)
	}
	retireText := string(retire)
	if !strings.Contains(retireText, "self.skipWaiting()") || !strings.Contains(retireText, "self.registration.unregister()") || !strings.Contains(retireText, "name.startsWith(OWN_CACHE_PREFIX)") || strings.Contains(retireText, "addEventListener('fetch'") || strings.Contains(retireText, "clients.claim") {
		t.Fatal("rollback worker must immediately retire only its own cache and transparently pass requests")
	}
	retireResponse := httptest.NewRecorder()
	hub.HandleConsolePWARetireServiceWorker(retireResponse, httptest.NewRequest("GET", "/console/pwa/retire-sw.js", nil))
	if retireResponse.Code != 200 || retireResponse.Body.String() != retireText || retireResponse.Header().Get("Service-Worker-Allowed") != "/console/" || retireResponse.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("rollback worker public response: status=%d headers=%#v", retireResponse.Code, retireResponse.Header())
	}

	for name, asset := range consolePWAAssetFiles {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/console/pwa/assets/"+name, nil)
		req.SetPathValue("asset", name)
		hub.HandleConsolePWAAsset(rec, req)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != asset.mime || rec.Header().Get("Set-Cookie") != "" {
			t.Errorf("asset %s response: status=%d headers=%#v", name, rec.Code, rec.Header())
			continue
		}
		sum := sha256.Sum256(rec.Body.Bytes())
		if hex.EncodeToString(sum[:]) != asset.sha256 {
			t.Errorf("asset %s digest mismatch", name)
		}
	}
	bad := httptest.NewRecorder()
	badReq := httptest.NewRequest("GET", "/console/pwa/assets/../private", nil)
	badReq.SetPathValue("asset", "../private")
	hub.HandleConsolePWAAsset(bad, badReq)
	if bad.Code != 404 {
		t.Errorf("asset traversal status=%d", bad.Code)
	}
}

func TestConsolePWAMetadataDoesNotChangeLegacyPath(t *testing.T) {
	page := `<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>x</title>`
	got := addConsolePWAMetadata(page)
	if !strings.HasPrefix(got, `<!doctype html>`) || !strings.Contains(got, `<link rel="manifest"`) || !strings.Contains(got, `apple-touch-icon`) || !strings.Contains(got, `/console/pwa/client.js`) || !strings.Contains(got, `iOS Safari：分享 → 添加到主屏幕`) || !strings.Contains(got, `#pwaControls:not(.pwa-toolbar-controls){position:fixed`) {
		t.Fatalf("PWA metadata/install help missing: %s", got)
	}
	toolbarPage := `<main><div class=console-toprow><button>menu</button><div id=tabs></div></div><div id=panes></div></main>`
	toolbar := addConsolePWAMetadata(toolbarPage)
	controlsAt, panesAt, controlsEnd := strings.Index(toolbar, `id="pwaControls" class="pwa-toolbar-controls"`), strings.Index(toolbar, `<div id=panes>`), strings.Index(toolbar, `</div><div id=panes>`)
	if controlsAt < 0 || panesAt < 0 || controlsEnd < controlsAt || strings.Index(toolbar, `id=tabs`) > controlsAt {
		t.Fatalf("PWA controls must be a toolbar child before the work pane: %s", toolbar)
	}
	if strings.Contains(addConsolePWAMetadata(`<html><title>x</title></html>`), `rel="manifest"`) {
		t.Fatal("metadata injected without a safe head insertion point")
	}
}

func TestConsolePWARealConsoleControlsStayInToolbar(t *testing.T) {
	// Exercise the production template, including the backlog panel between the
	// toolbar and panes. A synthetic adjacent toolbar/panes fixture misses this.
	got := addConsolePWAMetadata(consolePageHTML)
	toolbarAt := strings.Index(got, `<div class=console-toprow>`)
	toolbarEnd := strings.Index(got, `</div><div id=receiverBacklogPanel`)
	controlsAt := strings.Index(got, `id="pwaControls" class="pwa-toolbar-controls"`)
	backlogAt := strings.Index(got, `<div id=receiverBacklogPanel`)
	panesAt := strings.Index(got, `<div id=panes>`)
	if toolbarAt < 0 || toolbarEnd < toolbarAt || controlsAt < toolbarAt || controlsAt >= toolbarEnd {
		t.Fatalf("PWA_REAL_CONSOLE_CONTROLS_IN_TOOLBAR: toolbar=%d end=%d controls=%d; production template must not take the fixed-position fallback", toolbarAt, toolbarEnd, controlsAt)
	}
	if strings.Count(got, `id="pwaControls"`) != 1 || backlogAt <= toolbarEnd || panesAt <= backlogAt {
		t.Fatalf("PWA_REAL_CONSOLE_SIBLINGS_PRESERVED: controls=%d backlog=%d panes=%d", strings.Count(got, `id="pwaControls"`), backlogAt, panesAt)
	}
}

func TestConsolePWAHTMLAndLoginRemainNoStore(t *testing.T) {
	for name, handler := range map[string]func(*Hub, http.ResponseWriter, *http.Request){
		"console":       (*Hub).HandleConsolePage,
		"newplat-login": (*Hub).HandleNewPlatformLoginPage,
	} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/console/", nil)
			handler(&Hub{}, w, r)
			body := w.Body.String()
			if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("HTML status/cache: %d %#v", w.Code, w.Header())
			}
			if w.Header().Get("Content-Security-Policy") != "manifest-src 'self'; worker-src 'self'" || !strings.Contains(body, `rel="manifest"`) || !strings.Contains(body, `/console/pwa/client.js`) {
				t.Fatalf("PWA metadata/CSP missing: headers=%#v", w.Header())
			}
			if name == "console" && !strings.Contains(body, "dwPwaPurgePrivateCache") {
				t.Fatal("logout path does not clear this PWA's private CacheStorage entries")
			}
		})
	}
}
