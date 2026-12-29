package pipeline_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/routing"
)

func botRoute(t *testing.T, f *dwtest.Fixture) {
	t.Helper()
	ctx := context.Background()
	if err := f.Node.Routes.RegisterBot(ctx, dwtest.Machine, dwtest.BotOne, true); err != nil {
		t.Fatal(err)
	}
	if err := f.Node.Routes.Choose(ctx, routing.Key{
		MachineID: dwtest.Machine, Recipient: dwtest.Recipient, Sender: dwtest.Sender,
	}, dwtest.BotOne, routing.OriginHumanExplicit, dwtest.HumanActor()); err != nil {
		t.Fatal(err)
	}
}

// TestR8_P01_ReconcileTriesEveryEligibleDevice 核要害：
// 排首的设备没资格时，对账 MUST 接着试下一台，而不是就此停住。
func TestR8_P01_ReconcileTriesEveryEligibleDevice(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	sink := newCountingLookupSink()
	f.Node.AgentSink = sink

	// 两台设备都入队，然后把排首那台注销掉。
	accept8(t, f, "m-twodev")
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-twodev", dev); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-twodev")
	if err != nil {
		t.Fatal(err)
	}
	if res.Segment.State != ledger.Given {
		t.Fatalf("目标断言失败: 甲机无资格、乙机合格，对账却停在 %s（只试了排首那一台）",
			res.Segment.State)
	}
	rec, err := f.Node.Ledger.HandoffReceiptOf(ctx, dwtest.Recipient, "m-twodev")
	if err != nil {
		t.Fatal(err)
	}
	if rec.DeviceID != dwtest.DeviceB {
		t.Fatalf("目标断言失败: 应交在合格的乙机上，实为 %q", rec.DeviceID)
	}
	if rec.AgentID != dwtest.BotOne {
		t.Fatalf("agent 要取自本机可信路由，实为 %q", rec.AgentID)
	}
	// 🔴 闸门与投递面要绑在**同一台设备**上：投出去的那一次，设备必须是乙机。
	if got := sink.deviceOf("m-twodev"); got != dwtest.DeviceB {
		t.Fatalf("目标断言失败: 闸门放行的是 %q，真正投出去的却是 %q",
			dwtest.DeviceB, got)
	}
}

// TestR8_P01_ReconcileRefusesEmptyAgent 核：闸门放行却没给出 agent 时不得交接。
//
// 🔴 空 agent 等于「不知道交给谁」。凭据上的 agent 是对外说法的一部分，
// 不能写一个空串进去充数。
func TestR8_P01_ReconcileRefusesEmptyAgent(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	sink := newCountingLookupSink()
	f.Node.AgentSink = sink
	accept8(t, f, "m-noagent")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-noagent",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-noagent", "",
		ledger.NewLocalAuthority(f.Node.Ledger), nil, sink, emptyAgentGate{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Segment.State == ledger.Given {
		t.Fatal("目标断言失败: 闸门没给出 agent，对账却还是交接了")
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-noagent"); n != 0 {
		t.Fatalf("目标断言失败: 留下了 %d 份凭据", n)
	}
	if sink.calls() != 0 {
		t.Fatalf("目标断言失败: 没有 agent 却投了 %d 次", sink.calls())
	}
}

// emptyAgentGate 放行，但不给出 agent。
type emptyAgentGate struct{}

func (emptyAgentGate) MayHandoff(context.Context, string, string, string) (string, bool, string, error) {
	return "", true, "", nil
}

func TestR8_P01_NodeReconcileWiresTheRealGate(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	sink := newCountingLookupSink()
	f.Node.AgentSink = sink
	// 故意不建任何到 bot 的规则：解析结果是回收件箱。
	accept8(t, f, "m-inboxonly")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-inboxonly",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-inboxonly")
	if err != nil {
		t.Fatal(err)
	}
	if res.Segment.State == ledger.Given {
		t.Fatal("目标断言失败: 没有可信路由，真实入口上的对账却交接了")
	}
	if res.Outcome != ledger.OutcomeHandoffNotPermitted {
		t.Fatalf("应判为不许交接，实为 %q", res.Outcome)
	}
	if sink.calls() != 0 {
		t.Fatalf("目标断言失败: 没有可信路由却投了 %d 次", sink.calls())
	}
}
