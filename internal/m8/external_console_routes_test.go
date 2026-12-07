package m8

import (
	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"net/http"
	"testing"
)

type externalRouteCounter struct{ patterns []string }

func (r *externalRouteCounter) HandleFunc(p string, _ func(http.ResponseWriter, *http.Request)) {
	r.patterns = append(r.patterns, p)
}
func TestL03ExternalRoutesRequireBothComponents(t *testing.T) {
	for _, tc := range []struct {
		name    string
		service bool
		login   bool
	}{{"neither", false, false}, {"service-only", true, false}, {"login-only", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			h := &Hub{}
			if tc.service {
				h.ExternalConsole = &extconsole.Service{}
			}
			if tc.login {
				h.ExternalConsoleLogin = &extconsole.Login{}
			}
			rec := &externalRouteCounter{}
			h.RegisterExternalConsoleRoutes(rec)
			if len(rec.patterns) != 0 {
				t.Fatalf("LITE_EXT_PARTIAL_ASSEMBLY_ROUTES_ZERO case=%s routes=%v", tc.name, rec.patterns)
			}
		})
	}
}
