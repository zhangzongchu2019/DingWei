package m8

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

type custodyFaultIdentity struct {
	identity.Store
	failID  string
	failure error
	rename  bool
}

func (s *custodyFaultIdentity) GetAgent(ctx context.Context, id string) (*identity.Agent, error) {
	if id == s.failID && s.failure != nil {
		return nil, s.failure
	}
	a, err := s.Store.GetAgent(ctx, id)
	if err == nil && a != nil && id == s.failID && s.rename {
		copy := *a
		copy.Name = "Replacement"
		return &copy, nil
	}
	return a, err
}

func TestDeliveryCustodyOfflineTemporaryReadIsNotRevocation(t *testing.T) {
	e := newAgentEnv(t)
	d := model.SessionDelivery{ID: "custody-offline", KeyID: AgentKeyID("zzc"), SessionName: "agentalpha167", TargetAgentID: e.agID, Envelope: `{}`, State: "queued", CreatedAt: time.Now().Add(-48 * time.Hour)}
	if err := e.hub.Repo.EnqueueSessionDelivery(e.ctx, d); err != nil {
		t.Fatal(err)
	}
	original := e.svc.Store
	e.svc.Store = &custodyFaultIdentity{Store: original, failID: e.agID, failure: errors.New("synthetic identity read unavailable")}
	e.hub.revalidateDeliveryCustody(e.ctx)
	if row, _ := e.hub.Repo.GetSessionDelivery(e.ctx, d.ID); row.State != "queued" {
		t.Fatalf("DBP_TRANSIENT_LOOKUP_NOT_TERMINAL: %+v", row)
	}
	e.svc.Store = original
	e.hub.revalidateDeliveryCustody(e.ctx)
	if row, _ := e.hub.Repo.GetSessionDelivery(e.ctx, d.ID); row.State != "queued" {
		t.Fatalf("DBP_OFFLINE_NOT_UNREACHABLE: %+v", row)
	}
	if _, err := original.RetireAgent(e.ctx, e.agID, "zzc", time.Now()); err != nil {
		t.Fatal(err)
	}
	e.hub.revalidateDeliveryCustody(e.ctx)
	if row, _ := e.hub.Repo.GetSessionDelivery(e.ctx, d.ID); row.State != "dead" || row.LastError != "outbound_permission_denied" {
		t.Fatalf("DBP_CURRENT_REVOCATION_TERMINAL: %+v", row)
	}
}

func TestDeliveryCustodyNeverRetargetsImmutableName(t *testing.T) {
	e := newAgentEnv(t)
	d := model.SessionDelivery{ID: "custody-binding", KeyID: AgentKeyID("zzc"), SessionName: "agentalpha167", TargetAgentID: e.agID, Envelope: `{}`, State: "queued"}
	if err := e.hub.Repo.EnqueueSessionDelivery(e.ctx, d); err != nil {
		t.Fatal(err)
	}
	e.svc.Store = &custodyFaultIdentity{Store: e.svc.Store, failID: e.agID, rename: true}
	e.hub.revalidateDeliveryCustody(e.ctx)
	if row, _ := e.hub.Repo.GetSessionDelivery(e.ctx, d.ID); row.State != "dead" || row.LastError != "sub_agent_generation_mismatch" || row.TargetAgentID != e.agID {
		t.Fatalf("DBP_CUSTODY_NO_NAME_RETARGET: %+v", row)
	}
}

func TestDeliveryCustodyStickyStorageFailureDefersWithoutRelaxingAuthorization(t *testing.T) {
	t.Setenv("DW_FEISHU_STICKY_ENABLED", "1")
	t.Setenv("FCS_RPC_URL", "")
	e := newAgentEnv(t)
	original := e.svc.Store
	env := model.Envelope{Meta: map[string]any{"r14_target_agent_id": e.agID, "r14_principal_lc": "zzc"}}
	c := &sessionClient{keyID: AgentKeyID("zzc"), sessionName: "agentalpha167", metricsAgentID: e.agID}
	e.svc.Store = &custodyFaultIdentity{Store: original, failID: e.agID, failure: errors.New("synthetic lookup interruption")}
	if err := e.hub.stickyDeliveryCheck(e.ctx, c, env); err == nil || errors.Is(err, errOutboundDenied) {
		t.Fatalf("DBP_STICKY_TEMPORARY_NOT_REVOKED: %v", err)
	}
	if e.hub.stickyDeliveryAllowed(e.ctx, c, env) {
		t.Fatal("unknown authorization accepted at initial admission")
	}
	e.svc.Store = original
	if err := e.hub.stickyDeliveryCheck(e.ctx, c, env); err != nil {
		t.Fatalf("valid original binding: %v", err)
	}
	if _, err := original.RetireAgent(e.ctx, e.agID, "zzc", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := e.hub.stickyDeliveryCheck(e.ctx, c, env); !errors.Is(err, errOutboundDenied) {
		t.Fatalf("DBP_STICKY_REVOCATION_NOT_PERMANENT: %v", err)
	}
}
