package m8

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
)

func TestL05BReadOnlyPageCSPAndEscaping(t *testing.T) {
	r := httptest.NewRequest("GET", "/console/ext/seat-a", nil)
	r = r.WithContext(context.WithValue(r.Context(), externalConsoleContextKey{}, extconsole.Snapshot{SeatID: "seat-a", Name: `<img src=x onerror=alert(1)>`}))
	w := httptest.NewRecorder()
	(&Hub{}).HandleExternalConsolePage(w, r)
	page := w.Body.String()
	if strings.Contains(page, `<img src=x`) || !strings.Contains(page, `&lt;img`) {
		t.Fatal("L05B_SEAT_NAME_MUST_BE_TEXT")
	}
	digest := sha256.Sum256([]byte(externalConsoleReadOnlyScript))
	want := "default-src 'none'; script-src 'sha256-" + base64.StdEncoding.EncodeToString(digest[:]) + "'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
	if w.Header().Get("Content-Security-Policy") != want {
		t.Fatal("L05B_ONLY_COMPILED_SCRIPT_HASH_ALLOWED")
	}
	if strings.Count(page, "<script>") != 1 || !strings.Contains(page, "<script>"+externalConsoleReadOnlyScript+"</script>") {
		t.Fatal("L05B_SCRIPT_BYTES_MUST_MATCH_CSP")
	}
	for _, forbidden := range []string{"<textarea", "contenteditable", `type="text"`, "/terminal/input", "/terminal/frames"} {
		if strings.Contains(page, forbidden) {
			t.Fatal("L05B_READONLY_PAGE_MUST_NOT_ENABLE_INPUT", forbidden)
		}
	}
}

func TestL05BReadOnlyPageRequiresServerPrincipal(t *testing.T) {
	w := httptest.NewRecorder()
	(&Hub{}).HandleExternalConsolePage(w, httptest.NewRequest("GET", "/console/ext/seat-a", nil))
	if w.Code != 401 || strings.Contains(w.Body.String(), "data-lite-readonly") {
		t.Fatal("L05B_UNAUTHENTICATED_PAGE_CONTENT_ZERO")
	}
}
