package m8

import (
	"context"
	"encoding/json"
	"github.com/coder/websocket/wsjson"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/migrate"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
	"github.com/zhangzongchu2019/dingwei/internal/tempgroup"
	"os"
	"strings"
	"testing"
	"time"
)

// This entire file also compiles/runs unchanged at edb83a83. No references to
// newly added resolve functions or client fields are allowed in this fixture.
func TestTargetResolveUnnegotiatedMatchesEDB(t *testing.T) {
	for _, mode := range []string{"default_off", "legacy47", "explicit_false", "withdrawn", "reconnected47"} {
		t.Run(mode, func(t *testing.T) {
			v := newViewEnv(t)
			ctx := v.ctx
			pool := pgtest.Pool(t)
			access, err := repo.NewAccessCtx("external-target-fix", "isolated helper to MCP inbox fixture")
			if err != nil {
				t.Fatal(err)
			}
			extseatDDL, err := os.ReadFile("../store/migrate/migrations/0105_extseat.sql")
			if err != nil {
				t.Fatal(err)
			}
			groupDDL, err := os.ReadFile("../store/migrate/migrations/0106_tempgroup.sql")
			if err != nil {
				t.Fatal(err)
			}
			policyDDL, err := os.ReadFile("../store/migrate/migrations/0110_extseat_expect_reply.sql")
			if err != nil {
				t.Fatal(err)
			}
			copyDDL, err := os.ReadFile("../store/migrate/migrations/0111_extseat_feishu_copy.sql")
			if err != nil {
				t.Fatal(err)
			}
			routeDDL, err := os.ReadFile("../store/migrate/migrations/0113_extseat_groups.sql")
			if err != nil {
				t.Fatal(err)
			}
			copyUpgradeDDL, err := os.ReadFile("../store/migrate/migrations/0114_agent_feishu_summary_copy.sql")
			if err != nil {
				t.Fatal(err)
			}
			_ = extseatDDL
			_ = policyDDL
			_ = copyDDL
			_ = groupDDL
			_ = routeDDL
			_ = copyUpgradeDDL
			if _, err = migrate.Migrate(ctx, pool, migrate.HubDomains()); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			target, err := v.svc.Store.GetAgent(ctx, v.agID)
			if err != nil {
				t.Fatal(err)
			}

			if _, err = pool.Exec(ctx, access, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,display_name,type,state,created_at) VALUES('zzc','zzc','zzc','zzc','业主显示名','member','active',$1)`, now); err != nil {
				t.Fatal(err)
			}

			if _, err = pool.Exec(ctx, access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at) VALUES($1,'zzc',$2,$3,'selfhost','active',$4,$5)`, target.ID, target.Name, strings.ToLower(target.Name), target.CredentialHash, now); err != nil {
				t.Fatal(err)
			}
			pgIdentity := identity.NewService(identity.NewPGStore(pool), func() time.Time { return now }, nil)
			groups := &tempgroup.Service{Pool: pool, Access: access, Now: func() time.Time { return now }}
			pgIdentity.CommunicationTenantKey = "tenant-e2e"
			pgIdentity.ExternalGroups = true
			seats := &extseat.Service{Pool: pool, Access: access, Identity: pgIdentity, Groups: groups, TenantKey: "tenant-e2e", Resource: "https://dw123.ai/mcp", Now: func() time.Time { return now }}
			seats.ExternalGroups = true
			principal := extshared.Principal{Provider: "feishu", TenantKey: "tenant-e2e", Issuer: "fixture-app", Subject: "mcp-agentassist", DisplayName: "李炳隆"}
			targetFullName := v.svc.FullName(ctx, target)
			rawToken, seat, seatGroup, err := seats.IssueToken(ctx, principal, "lbla", targetFullName)
			if err != nil {
				t.Fatalf("issue external seat: %v", err)
			}
			v.hub.Identity = pgIdentity
			v.hub.ExternalSeats = seats

			_ = rawToken
			dial := func(version string) *subAgentWire {
				conn, status, body := v.dial(v.cred, "tool=codex&version="+version)
				if conn == nil {
					t.Fatalf("wire fixture %d %s", status, body)
				}
				wire := &subAgentWire{t, conn, make(chan model.Envelope, 128)}
				go func() {
					defer close(wire.events)
					for {
						var env model.Envelope
						if wsjson.Read(context.Background(), conn, &env) != nil {
							return
						}
						wire.events <- env
					}
				}()
				t.Cleanup(func() { conn.CloseNow() })
				waitSessionOnline(t, v.hub, "u_zzc", "agentalpha167")
				return wire
			}
			version := "0.2.3.51"
			if mode == "legacy47" {
				version = "0.2.3.47"
			}
			w := dial(version)
			cap := func(w *subAgentWire, enabled *bool) bool {
				meta := map[string]any{"type": "session_capabilities", outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": strings.Repeat("d", 32)}
				if enabled != nil {
					meta["target_resolve_v1"] = *enabled
				}
				w.send(model.Envelope{ID: "optin-cap", Meta: meta})
				reply := w.typ("outbound_capabilities")
				return reply.Meta["target_resolve_v1"] == true
			}
			yes, no := true, false
			if mode == "withdrawn" || mode == "reconnected47" {
				cap(w, &yes)
			}
			if mode == "reconnected47" {
				w.conn.CloseNow()
				deadline := time.Now().Add(3 * time.Second)
				for {
					v.hub.mu.Lock()
					gone := v.hub.sessionClients["u_zzc"]["agentalpha167"] == nil
					v.hub.mu.Unlock()
					if gone {
						break
					}
					if time.Now().After(deadline) {
						t.Fatal("fixture old connection did not exit")
					}
					time.Sleep(time.Millisecond * 5)
				}
				w = dial("0.2.3.47")
			}
			if mode == "withdrawn" || mode == "explicit_false" {
				cap(w, &no)
			} else {
				cap(w, nil)
			}
			v.hub.mu.Lock()
			client := v.hub.sessionClients["u_zzc"]["agentalpha167"]
			v.hub.mu.Unlock()
			routeCtx := context.WithValue(ctx, subAgentClientKey{}, client)
			cases := []struct{ form, input string }{{"short", seat.Name}, {"ag", string(seatGroup)}, {"display", "李炳隆"}}
			for _, c := range cases {
				env := model.Envelope{ID: "optin-direct-" + mode + "-" + c.form, From: sessionAddress("agentalpha167", "u_zzc"), To: sessionAddress(c.input, "u_zzc"), Body: "synthetic opt-in regression"}
				routeErr := v.hub.RouteEnvelope(routeCtx, env)
				reason := ""
				if routeErr != nil {
					reason = routeErr.Error()
				}
				unread, e := seats.Check(ctx, seat)
				if e != nil {
					t.Fatal(e)
				}
				if reason != groupAgentNotFoundText || len(unread) != 0 {
					t.Fatalf("SAR_OPTIN_ISOLATION mode=%s form=%s reason=%q queued=%d", mode, c.form, reason, len(unread))
				}
				env.ID = "optin-wire-" + mode + "-" + c.form
				w.send(env)
				failure := w.until(func(got model.Envelope) bool {
					return metaString(got.Meta, "type") == model.MetaTypeDeliveryFailure && strings.Contains(got.Body, env.ID)
				})
				expected := deliveryFailureEnvelopeWithOriginal(client, env.ID, env.To, deliveryFailureNoticeReason(errGroupAgentNotFound), env.Body, time.Now())
				if failure.Body != expected.Body {
					t.Fatalf("SAR_OPTIN_LEGACY_BYTES mode=%s form=%s got=%q want=%q", mode, c.form, failure.Body, expected.Body)
				}
				unread, e = seats.Check(ctx, seat)
				if e != nil || len(unread) != 0 {
					t.Fatalf("SAR_OPTIN_WIRE_NO_QUEUE %s %s queued=%d err=%v", mode, c.form, len(unread), e)
				}
				reading := map[string]any{"mode": mode, "form": c.form, "route_error": reason, "external_queued": len(unread), "wire_failure_body": failure.Body}
				raw, _ := json.Marshal(reading)
				t.Log("SAR_OPTIN_EDB_ROW " + string(raw))
			}
			// The old exact full-name route must keep working without negotiation.
			full := model.Envelope{ID: "optin-full-" + mode, From: sessionAddress("agentalpha167", "u_zzc"), To: sessionAddress(seat.FullName, "u_zzc"), Body: "synthetic exact full compatibility"}
			if e := v.hub.RouteEnvelope(routeCtx, full); e != nil {
				t.Fatalf("SAR_OPTIN_OLD_FULL %s %v", mode, e)
			}
			unread, e := seats.Check(ctx, seat)
			if e != nil || len(unread) != 1 {
				t.Fatalf("SAR_OPTIN_OLD_FULL %s queued=%d err=%v", mode, len(unread), e)
			}
			t.Logf("SAR_OPTIN_EDB_FULL mode=%s queued=1", mode)
			if mode == "default_off" && cap(w, &yes) {
				// No WS context must not borrow another connection's opt-in.
				noContext := model.Envelope{ID: "optin-no-context", From: sessionAddress("agentalpha167", "u_zzc"), To: sessionAddress(seat.Name, "u_zzc"), Body: "synthetic no context"}
				if e := v.hub.RouteEnvelope(ctx, noContext); e == nil || e.Error() != groupAgentNotFoundText {
					t.Fatalf("SAR_OPTIN_NO_BORROW %v", e)
				}
				for i, c := range cases {
					env := model.Envelope{ID: "optin-enabled-" + c.form, From: sessionAddress("agentalpha167", "u_zzc"), To: sessionAddress(c.input, "u_zzc"), Body: "synthetic enabled ordinary route"}
					if e := v.hub.RouteEnvelope(routeCtx, env); e != nil {
						t.Fatalf("SAR_OPTIN_ENABLED form=%s err=%v", c.form, e)
					}
					queued, e := seats.Check(ctx, seat)
					if e != nil || len(queued) != i+2 {
						t.Fatalf("SAR_OPTIN_ENABLED_QUEUE form=%s queued=%d err=%v", c.form, len(queued), e)
					}
					t.Logf("SAR_OPTIN_ENABLED form=%s queued=%d", c.form, len(queued))
				}
				// The actual authenticated WS ingress must use the same guard.
				w.send(model.Envelope{ID: "optin-enabled-wire", To: sessionAddress(seat.Name, "u_zzc"), Body: "synthetic enabled WS route"})
				deadline := time.Now().Add(3 * time.Second)
				for {
					queued, e := seats.Check(ctx, seat)
					if e != nil {
						t.Fatal(e)
					}
					if len(queued) == 5 {
						break
					}
					if time.Now().After(deadline) {
						t.Fatalf("SAR_OPTIN_ENABLED_WIRE queued=%d", len(queued))
					}
					time.Sleep(5 * time.Millisecond)
				}
				t.Log("SAR_OPTIN_ENABLED_WIRE queued=5")
			}

		})
	}
}
