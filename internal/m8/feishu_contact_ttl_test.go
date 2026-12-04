package m8

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestContactInviteConsoleOneHourAndRobotPG(t *testing.T) {
	r := fpmFixture(t)
	req := httptest.NewRequest("POST", "http://fixture/api/console/feishu-contacts", strings.NewReader(`{"action":"generate","agent_id":"`+r.ag.ID+`","bot":"devplatform"}`))
	req = req.WithContext(context.WithValue(req.Context(), consolePrincipalContextKey{}, "zzc"))
	req.Header.Set("Origin", npOrigin)
	w := httptest.NewRecorder()
	r.e.hub.HandleConsoleFeishuContacts(w, req)
	if w.Code != 200 {
		t.Fatalf("CCTTL_CONSOLE_GENERATE: status=%d", w.Code)
	}
	var reply struct {
		Code    string    `json:"code"`
		Expires time.Time `json:"expires_at"`
		Notice  string    `json:"notice"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if !reply.Expires.Equal(r.now.UTC().Add(60 * time.Minute)) {
		t.Fatalf("CCTTL_CONSOLE_EXACT_60: delta=%s", reply.Expires.Sub(r.now))
	}
	if !strings.Contains(reply.Notice, "60分钟有效、一次性") || strings.Contains(reply.Notice, "15分钟") {
		t.Fatal("CCTTL_CONSOLE_NOTICE")
	}
	if !strings.Contains(reply.Notice, "指定联系人") || strings.Contains(reply.Notice, "PM") {
		t.Fatal("FCR_CONSOLE_CONTACT_NOTICE")
	}
	r.e.hub.NowFunc = func() time.Time { return r.now.Add(59 * time.Minute) }
	got, err := r.e.hub.Dispatch(r.e.ctx, r.msg("ttl-late-bind", "#联系绑定 "+reply.Code), "#联系绑定 "+reply.Code)
	if err != nil || !strings.Contains(got.Reply, "已绑定") {
		t.Fatal("CCTTL_CONSOLE_LATE_BIND", err)
	}
	got, err = r.e.hub.Dispatch(r.e.ctx, r.msg("ttl-replay", "#联系绑定 "+reply.Code), "#联系绑定 "+reply.Code)
	if err != nil || !strings.Contains(got.Reply, "无效") {
		t.Fatal("CCTTL_CONSOLE_SINGLE_USE", err)
	}
	got, err = r.e.hub.Dispatch(r.e.ctx, r.msg("ttl-help", "#联系绑定 invalid"), "#联系绑定 invalid")
	if err != nil || !strings.Contains(got.Reply, "确认码（60分钟内有效）") {
		t.Fatal("CCTTL_ROBOT_NOTICE", err)
	}
}

// A shared source constant is an explicit release contract, in addition to the
// behavioral tests of generation, the storage ceiling, expiry and single use.
func TestContactInviteTTLSharedConstant(t *testing.T) {
	for _, tc := range []struct{ file, function, qualifier string }{
		{"console_feishu_contacts.go", "HandleConsoleFeishuContacts", "identity"},
		{filepath.Join("..", "identity", "feishu_contacts.go"), "CreateContactInvite", ""},
	} {
		f, err := parser.ParseFile(token.NewFileSet(), tc.file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		uses := 0
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != tc.function {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Add" {
					return true
				}
				if tc.qualifier == "" {
					id, ok := call.Args[0].(*ast.Ident)
					if ok && id.Name == "ContactInviteTTL" {
						uses++
					}
				} else {
					ref, ok := call.Args[0].(*ast.SelectorExpr)
					if ok && ref.Sel.Name == "ContactInviteTTL" {
						id, ok := ref.X.(*ast.Ident)
						if ok && id.Name == tc.qualifier {
							uses++
						}
					}
				}
				return true
			})
		}
		if uses != 1 {
			t.Fatalf("CCTTL_SHARED_CONSTANT: %s.%s must use shared ContactInviteTTL once, got %d", tc.file, tc.function, uses)
		}
	}
}
