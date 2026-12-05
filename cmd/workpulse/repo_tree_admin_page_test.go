package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/identity/httpapi"
)

func TestRepoTreeAdminPageProductionRouteRequiresPlatformAdmin(t *testing.T) {
	h := newplatHub(t)
	t.Cleanup(h.Close)
	st := identity.NewMemStore()
	ctx := context.Background()
	for _, user := range []identity.User{
		{UserID: "repotreeadmin", ShortName: "ra", Type: identity.UserPlatformAdmin, State: identity.UserActive},
		{UserID: "repotreemanager", ShortName: "rm", Type: identity.UserManager, State: identity.UserActive},
		{UserID: "repotreemember", ShortName: "ru", Type: identity.UserMember, State: identity.UserActive},
	} {
		if err := st.CreateUser(ctx, user); err != nil {
			t.Fatal(err)
		}
		if err := st.CreateSession(ctx, identity.Session{UserIDLC: user.UserID, TokenHash: identity.HashSecret("fixture-" + user.UserID), ExpiresAt: time.Now().UTC().Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	if err := wireNewPlatform(ctx, mux, h, newPlatformConfig{publicOrigin: "https://repotree.example"}, st, nil); err != nil {
		t.Fatal(err)
	}
	registerConsoleRoutes(mux, h, true)
	for _, tc := range []struct {
		name, user string
		want       int
	}{
		{"platform_admin", "repotreeadmin", http.StatusOK},
		{"manager_direct_url", "repotreemanager", http.StatusForbidden},
		{"member_direct_url", "repotreemember", http.StatusForbidden},
		{"unauthenticated", "", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "https://repotree.example/console/repo-grants", nil)
			if tc.user != "" {
				r.AddCookie(&http.Cookie{Name: httpapi.SessionCookie, Value: "fixture-" + tc.user})
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("P3_ADMIN_PAGE_DOUBLE_GATE: status=%d want=%d", w.Code, tc.want)
			}
			if got := strings.Contains(w.Body.String(), `id="grantForm"`); got != (tc.want == http.StatusOK) {
				t.Fatal("P3_ADMIN_PAGE_CONTENT_EXPOSURE")
			}
		})
	}
}
