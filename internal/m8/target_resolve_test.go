package m8

import (
	"fmt"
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

func TestSendTargetMatrixPG(t *testing.T) {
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
	// Same trusted display name in a different tenant must not enter the set.
	otherSeats := *seats
	otherSeats.TenantKey = "FEISHU_ID_FAKE_TEST_6a978d4b40"
	otherPrincipal := principal
	otherPrincipal.TenantKey = "FEISHU_ID_FAKE_TEST_6a978d4b40"
	otherPrincipal.Subject = "other-subject"
	_, hidden, _, e := otherSeats.IssueToken(ctx, otherPrincipal, "lbla", targetFullName)
	if e != nil {
		t.Fatal(e)
	}
	scoped, e := pgIdentity.ResolveSendTarget(ctx, target.ID, "李炳隆", extshared.Routing{Mode: "direct"})
	if e != nil || scoped.Status != "unique" || scoped.Target.AgentID != seat.AgentID {
		t.Fatal("SAR_TENANT_SAME_NAME", scoped, e)
	}
	hiddenResult, e := pgIdentity.ResolveSendTarget(ctx, target.ID, hidden.FullName, extshared.Routing{Mode: "direct"})
	if e != nil || hiddenResult.Status != "target_not_found" || len(hiddenResult.Candidates) != 0 {
		t.Fatal("SAR_TENANT_NO_DISCLOSURE", hiddenResult, e)
	}
	w := subWire(t, v.agentEnv)
	capNonce := strings.Repeat("c", 32)
	w.send(model.Envelope{ID: "sar-cap", Meta: map[string]any{"type": "session_capabilities", outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": capNonce, "target_resolve_v1": true}})
	capReply := w.typ("outbound_capabilities")
	if capReply.Meta["target_resolve_v1"] != true {
		t.Fatal("SAR_NEGOTIATE", capReply.Meta)
	}
	resolve := func(input, nonce string) map[string]any {
		t.Helper()
		w.send(model.Envelope{ID: "resolve-" + nonce, To: "workpulse#u_zzc", Meta: map[string]any{"type": "target_resolve_request_v1", "cap_nonce": capNonce, "nonce": nonce, "sender_agent_id": target.ID, "input": input}})
		reply := w.typ("target_resolve_result_v1")
		result, ok := reply.Meta["result"].(map[string]any)
		if !ok {
			t.Fatal("SAR_RESULT", reply.Meta)
		}
		return result
	}
	for _, online := range []bool{false, true} {
		label := "offline"
		if online {
			label = "online"
			if _, err = seats.Authenticate(ctx, rawToken); err != nil {
				t.Fatal(err)
			}
			if _, err = seats.Wait(ctx, seat, 0); err != nil {
				t.Fatal(err)
			}
		} else {
			if _, err = pool.Exec(ctx, access, `UPDATE np_extseat SET last_seen_at=NULL WHERE agent_id=$1`, seat.AgentID); err != nil {
				t.Fatal(err)
			}
		}
		row, e := pool.QueryRow(ctx, access, `SELECT last_seen_at IS NOT NULL FROM np_extseat WHERE agent_id=$1`, seat.AgentID)
		if e != nil {
			t.Fatal(e)
		}
		var seen bool
		if e = row.Scan(&seen); e != nil || seen != online {
			t.Fatalf("SAR_PRESENCE_FIXTURE %t %t %v", seen, online, e)
		}
		for i, input := range []string{seat.FullName, seat.Name, string(seatGroup), "李炳隆"} {
			nonce := strings.Repeat(string(rune('a'+i)), 32)
			result := resolve(input, nonce)
			if result["status"] != "unique" {
				t.Fatalf("SAR_MATRIX external %s input=%s result=%v", label, input, result)
			}
			binding := result["target"].(map[string]any)
			if binding["agent_id"] != seat.AgentID || binding["full_name"] != seat.FullName {
				t.Fatal("SAR_STABLE_BINDING", binding)
			}
			id := randomHex(16)
			w.send(model.Envelope{ID: id, To: seat.FullName + "#u_zzc", Body: "synthetic matrix body", Meta: map[string]any{"type": "agent_route", outboundRecoveryKey: true, outboundReceiptRequestKey: true, outboundReceiptNonceKey: nonce, "outbound_sender_id": target.ID, "outbound_target_id": seat.AgentID}})
			receipt := w.typ("outbound_receipt")
			if metaString(receipt.Meta, "state") != "queued" {
				t.Fatal("SAR_MATRIX_ENQUEUE", receipt.Meta)
			}
			unread, e := seats.Check(ctx, seat)
			if e != nil || len(unread) != 1 {
				t.Fatalf("SAR_MATRIX_INBOX %v %v", unread, e)
			}
			deliveries, e := seats.Wait(ctx, seat, 0)
			if e != nil || len(deliveries) != 1 || deliveries[0].Body != "synthetic matrix body" {
				t.Fatalf("SAR_MATRIX_PULL %v %v", deliveries, e)
			}
			if e = seats.Ack(ctx, seat, deliveries[0].ID, int(deliveries[0].Generation)); e != nil {
				t.Fatal(e)
			}
			t.Logf("SAR_MATRIX external %s form=%d durable=1 pull=1 ack=1", label, i)
			// Wait() changes external presence. Restore the intended offline fixture.
			if !online {
				if _, e = pool.Exec(ctx, access, `UPDATE np_extseat SET last_seen_at=NULL WHERE agent_id=$1`, seat.AgentID); e != nil {
					t.Fatal(e)
				}
			}
		}
	}

	// A real internal credential and WS, with offline durable admission followed
	// by reconnect delivery. Its actual Agent name is AG13, so the code-shaped
	// input obeys the same combined-ID rule instead of a privileged AG parser.
	if _, err = pool.Exec(ctx, access, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,display_name,type,state,created_at) VALUES('inside','inside','inside','inside','内部收件人','member','active',$1)`, now); err != nil {
		t.Fatal(err)
	}
	v.svc = pgIdentity
	internalCred := v.enrollForOwner("inside", "sar-device", "AG13")
	internal, e := pgIdentity.Store.FindAgentByName(ctx, "inside", "ag13")
	if e != nil {
		t.Fatal(e)
	}
	group, e := pgIdentity.CreateGroup(ctx, "zzc", target.ID, "SAR_shared")
	if e != nil {
		t.Fatal(e)
	}
	if e = pgIdentity.Store.JoinGroup(ctx, group.Code, internal.ID, "inside", now); e != nil {
		t.Fatal(e)
	}
	connect := func() *subAgentWire {
		t.Helper()
		conn, status, b := v.dial(internalCred, "tool=codex&version=0.2.3.47")
		if conn == nil {
			t.Fatal(status, b)
		}
		v.sendEnv(conn, model.Envelope{ID: randomHex(16), To: "workpulse#enrolled", Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, "delivery_ack_v2": true, "processing_mode": "driver"}})
		waitFor(t, time.Second, "internal queue capability", func() bool {
			supported, found, e := v.hub.Repo.SessionEndpointDeliveryACK(ctx, "u_inside", "ag13")
			return e == nil && found && supported
		})
		return &subAgentWire{t: t, conn: conn}
	}
	iw := connect()
	iw.conn.CloseNow()
	waitFor(t, time.Second, "internal offline", func() bool { return !v.hub.AgentOnline(internal.ID) })
	queued := []string{}
	consume := func(id string) {
		t.Helper()
		delivered := v.readEnvUntil(iw.conn, 3*time.Second, func(env model.Envelope) bool { return env.ID == id && metaString(env.Meta, "type") == "delivery" })
		if delivered == nil || delivered.Body != "synthetic internal matrix" {
			t.Fatal("SAR_INTERNAL_DELIVERY", id, delivered)
		}
		v.sendEnv(iw.conn, model.Envelope{ID: randomHex(16), To: "workpulse#enrolled", Meta: map[string]any{"type": "delivery_ack", "delivery_id": metaString(delivered.Meta, "delivery_id"), "state": "queued", "ack_protocol": metaInt(delivered.Meta, "delivery_ack_protocol"), "ack_generation": metaInt(delivered.Meta, "ack_generation"), "processing_mode": metaString(delivered.Meta, "processing_mode"), "occurred_at": time.Now().UTC().Format(time.RFC3339Nano)}})
		deliveryID := metaString(delivered.Meta, "delivery_id")
		waitFor(t, time.Second, "SAR_INTERNAL_ACK_COMMITTED", func() bool {
			row, e := v.hub.Repo.GetSessionDelivery(ctx, deliveryID)
			return e == nil && row != nil && row.AckProtocol == 2 && row.State == "delivered" && row.DeliveredAt != nil
		})
		t.Log("SAR_INTERNAL_ACK_COMMITTED", id)
	}
	for _, online := range []bool{false, true} {
		if online {
			iw = connect()
			defer iw.conn.CloseNow()
			for _, id := range queued {
				consume(id)
			}
		}
		for i, input := range []string{"AG13.inside", "ag13", "AG13", "内部收件人"} {
			result := resolve(input, fmt.Sprintf("%032x", 100+i))
			if result["status"] != "unique" || result["target"].(map[string]any)["agent_id"] != internal.ID {
				t.Fatal("SAR_INTERNAL_RESOLVE", input, result)
			}
			id := randomHex(16)
			w.send(model.Envelope{ID: id, To: "AG13.inside#u_zzc", Body: "synthetic internal matrix", Meta: map[string]any{"type": "agent_route", outboundRecoveryKey: true, outboundReceiptRequestKey: true, outboundReceiptNonceKey: strings.Repeat("e", 32), "outbound_sender_id": target.ID, "outbound_target_id": internal.ID}})
			receipt := w.typ("outbound_receipt")
			if metaString(receipt.Meta, "state") != "queued" {
				t.Fatal("SAR_INTERNAL_DURABLE", receipt.Meta)
			}
			if online {
				consume(id)
			} else {
				queued = append(queued, id)
			}
			t.Logf("SAR_MATRIX internal online=%t form=%d durable=1", online, i)
		}
	}

	// Independent transaction reauthorization proof: a non-paired internal
	// sender shares an ordinary group with the external seat, resolves, then
	// loses that membership. There is no alternate paired AG for this sender.
	ordinary, e := pgIdentity.CreateGroup(ctx, "inside", internal.ID, "SAR_extordinary")
	if e != nil {
		t.Fatal(e)
	}
	if e = pgIdentity.JoinGroup(ctx, seat.OwnerLC, ordinary.Code, seat.AgentID); e != nil {
		t.Fatal(e)
	}
	bound, e := pgIdentity.ResolveSendTarget(ctx, internal.ID, seat.FullName, extshared.Routing{Mode: "direct"})
	if e != nil || bound.Status != "unique" {
		t.Fatal("SAR_TRANSACTION_PRE_RESOLVE", bound, e)
	}
	if e = pgIdentity.Store.LeaveGroup(ctx, ordinary.Code, seat.AgentID, seat.OwnerLC); e != nil {
		t.Fatal(e)
	}
	txID := randomHex(16)
	if _, e = seats.EnqueueFromHelper(ctx, internal.ID, bound.Target.AgentID, txID, "must not admit revoked ordinary target"); e == nil {
		t.Fatal("SAR_TRANSACTION_REAUTHORIZE revoked target admitted")
	}
	txRow, e := pool.QueryRow(ctx, access, `SELECT count(*) FROM np_extseat_inbox WHERE source_message_id=$1`, txID)
	if e != nil {
		t.Fatal(e)
	}
	var txCount int
	if e = txRow.Scan(&txCount); e != nil || txCount != 0 {
		t.Fatalf("SAR_TRANSACTION_NO_ROW count=%d err=%v", txCount, e)
	}
	// Hold a valid resolution, dissolve the authorizing AG, then attempt submit.
	expiryRow, e := pool.QueryRow(ctx, access, `SELECT expires_at FROM np_temp_group WHERE code=$1`, seatGroup)
	if e != nil {
		t.Fatal(e)
	}
	var expiry time.Time
	if e = expiryRow.Scan(&expiry); e != nil {
		t.Fatal(e)
	}
	if err = groups.Dissolve(ctx, target.OwnerLC, extshared.AGCode(seatGroup), expiry); err != nil {
		t.Fatal(err)
	}
	id := randomHex(16)
	w.send(model.Envelope{ID: id, To: seat.FullName + "#u_zzc", Body: "must never enqueue", Meta: map[string]any{"type": "agent_route", outboundRecoveryKey: true, outboundReceiptRequestKey: true, outboundReceiptNonceKey: strings.Repeat("d", 32), "outbound_sender_id": target.ID, "outbound_target_id": seat.AgentID}})
	denied := w.typ("outbound_receipt")
	if metaString(denied.Meta, "state") != "rejected" {
		t.Fatal("SAR_REAUTHORIZE", denied.Meta)
	}
	row, e := pool.QueryRow(ctx, access, `SELECT count(*) FROM np_extseat_inbox WHERE source_message_id=$1`, id)
	if e != nil {
		t.Fatal(e)
	}
	var n int
	if e = row.Scan(&n); e != nil || n != 0 {
		t.Fatalf("SAR_REVOKED_INBOX count=%d err=%v", n, e)
	}
}

func TestSendTargetControlConnectionAndLimits(t *testing.T) {
	e := newAgentEnv(t)
	w := subWire(t, e)
	capNonce := strings.Repeat("a", 32)
	w.send(model.Envelope{ID: "resolve-cap", Meta: map[string]any{"type": "session_capabilities", outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": capNonce, "target_resolve_v1": true}})
	reply := w.typ("outbound_capabilities")
	if reply.Meta["target_resolve_v1"] != true {
		t.Fatal("SAR_OPT_IN")
	}
	request := func(nonce, cap, sender, body string) model.Envelope {
		return model.Envelope{ID: randomHex(16), To: "workpulse#u_zzc", Body: body, Meta: map[string]any{"type": "target_resolve_request_v1", "nonce": nonce, "cap_nonce": cap, "sender_agent_id": sender, "input": "agentalpha167.zzc"}}
	}
	w.send(request(strings.Repeat("b", 32), strings.Repeat("f", 32), e.agID, ""))
	w.send(request(strings.Repeat("c", 32), capNonce, e.agID, ""))
	result := w.typ("target_resolve_result_v1")
	if metaString(result.Meta, "nonce") != strings.Repeat("c", 32) || result.Meta["result"].(map[string]any)["status"] != "unique" {
		t.Fatal("SAR_CAP_NONCE_SOURCE", result.Meta)
	}
	for _, req := range []model.Envelope{request(strings.Repeat("d", 32), capNonce, "forged", ""), request(strings.Repeat("e", 32), capNonce, e.agID, "must not become history")} {
		w.send(req)
		r := w.typ("target_resolve_result_v1")
		if r.Meta["result"].(map[string]any)["status"] != "invalid_target" {
			t.Fatal("SAR_CONTROL_NOT_BUSINESS", r.Meta)
		}
	}
	// Exact-zero internal prefixes retain their existing same-owner online scope.
	prefix := request(strings.Repeat("1", 32), capNonce, e.agID, "")
	prefix.Meta["input"] = "agentalpha"
	w.send(prefix)
	r := w.typ("target_resolve_result_v1")
	if r.Meta["result"].(map[string]any)["status"] != "unique" {
		t.Fatal("SAR_INTERNAL_PREFIX_COMPAT", r.Meta)
	}
	e.hub.mu.Lock()
	limitedClient := e.hub.sessionClients["u_zzc"]["agentalpha167"]
	e.hub.mu.Unlock()
	limitedClient.stateMu.Lock()
	limitedClient.targetResolveCount = 16
	limitedClient.targetResolveWindow = time.Now().Add(time.Minute)
	limitedClient.stateMu.Unlock()
	w.send(request(strings.Repeat("2", 32), capNonce, e.agID, ""))
	r = w.typ("target_resolve_result_v1")
	if r.Meta["result"].(map[string]any)["status"] != "target_rate_limited" {
		t.Fatal("SAR_RATE_BOUND", r.Meta)
	}
	// A new handshake explicitly withdrawing the feature invalidates its nonce.
	w.send(model.Envelope{ID: "resolve-cap-off", Meta: map[string]any{"type": "session_capabilities", outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": strings.Repeat("f", 32)}})
	w.typ("outbound_capabilities")
	e.hub.mu.Lock()
	client := e.hub.sessionClients["u_zzc"]["agentalpha167"]
	e.hub.mu.Unlock()
	client.stateMu.Lock()
	remaining := client.targetResolveNonce
	client.stateMu.Unlock()
	if remaining != "" {
		t.Fatal("SAR_WITHDRAW_CAPABILITY")
	}
}
