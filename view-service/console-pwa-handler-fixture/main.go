// console-pwa-handler-fixture emits production handler responses as JSON for
// isolated browser regression tests. It creates no Hub, DB, or network service.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/zhangzongchu2019/dingwei/internal/m8"
)

func main() {
	h := &m8.Hub{}
	responses := map[string]func(http.ResponseWriter, *http.Request){
		"console":  h.HandleConsolePage,
		"login":    h.HandleNewPlatformLoginPage,
		"manifest": h.HandleConsolePWAManifest,
		"worker":   h.HandleConsolePWAServiceWorker,
		"retire":   h.HandleConsolePWARetireServiceWorker,
		"client":   h.HandleConsolePWAClient,
	}
	out := make(map[string]any, len(responses))
	for name, handler := range responses {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/console/", nil)
		handler(w, r)
		out[name] = map[string]any{"body": w.Body.String(), "headers": w.Header(), "status": w.Code}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		panic(err)
	}
}
