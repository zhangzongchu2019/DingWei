package pipeline_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/binding"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/routing"
)

func TestR9_SameMachineInvariantIsEnforcedNotJustDocumented(t *testing.T) {
	ctx := context.Background()

	// 甲机：有一条指向 bot 的可信路由，管着夹具里那两台设备。
	a := dwtest.NewFixture(t)
	botRoute(t, a)
	sinkA := newCountingLookupSink()
	a.Node.AgentSink = sinkA

	// 乙机：另一台机器，没有任何指向 bot 的规则，管着一台甲机不认识的设备。
	b := dwtest.NewFixture(t)
	const otherMachineDevice = "dev-on-machine-b"
	if err := b.Node.Bindings.Upsert(ctx, deviceBindingLike(t, b, otherMachineDevice)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Node.RegisterLocalDevice(ctx, dwtest.Recipient, otherMachineDevice); err != nil {
		t.Fatal(err)
	}

	// 甲机确实认得自己那两台。
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		ok, err := a.Node.ServesDevice(ctx, dwtest.Recipient, dev)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("前提不成立: 甲机不认得自己的设备 %s", dev)
		}
	}

	agent, permitted, reason, err := a.Node.Gate().MayHandoff(ctx, dwtest.Recipient,
		"m-crossmachine", otherMachineDevice)
	if err != nil {
		t.Fatal(err)
	}
	if permitted {
		t.Fatalf("目标断言失败: 甲机按**自己的**路由放行了乙机的设备 %s（agent=%q）——"+
			"这就是「悄悄按本机路由去投别机的设备」", otherMachineDevice, agent)
	}
	if reason == "" {
		t.Fatal("拒绝必须给出原因")
	}
	if sinkA.calls() != 0 {
		t.Fatalf("目标断言失败: 甲机替别机的设备投了 %d 次", sinkA.calls())
	}

	// 乙机那边也不该因为「路由不同」就乱投：它管着这台设备，但压根没有指向 bot
	// 的规则，而且这条消息也不在它的账本里。两者任一都该让它停下——
	// 「回错」与「不放行」都算停下，不算放行。
	_, permittedB, _, errB := b.Node.Gate().MayHandoff(ctx, dwtest.Recipient,
		"m-crossmachine", otherMachineDevice)
	if permittedB {
		t.Fatalf("目标断言失败: 乙机没有指向 bot 的规则却放行了（err=%v）", errB)
	}
}

func TestR9_ReconcileStopsAtTheMachineBoundary(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	sink := newCountingLookupSink()
	f.Node.AgentSink = sink

	const foreign = "dev-elsewhere"
	if err := f.Node.Bindings.Upsert(ctx, deviceBindingLike(t, f, foreign)); err != nil {
		t.Fatal(err)
	}
	accept8(t, f, "m-foreign")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-foreign", foreign); err != nil {
		t.Fatal(err)
	}

	res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-foreign")
	if err != nil {
		t.Fatal(err)
	}
	if res.Segment.State == ledger.Given {
		t.Fatal("目标断言失败: 对账按本机路由把别机设备上那一条投出去了")
	}
	if res.Outcome != ledger.OutcomeHandoffNotPermitted {
		t.Fatalf("应明确停在「不许交接」，实为 %q", res.Outcome)
	}
	if sink.calls() != 0 {
		t.Fatalf("目标断言失败: 投了 %d 次", sink.calls())
	}
	if res.NotPermittedReason == "" {
		t.Fatal("停下必须给出原因")
	}
}

// deviceBindingLike 照夹具里那两台的样子造一条设备绑定。
func deviceBindingLike(t *testing.T, f *dwtest.Fixture, device string) binding.Record {
	t.Helper()
	rec, err := f.Node.Bindings.Get(context.Background(), dwtest.Recipient, dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	rec.DeviceID = device
	return rec
}

var _ = routing.Key{}
