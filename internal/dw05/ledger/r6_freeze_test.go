package ledger_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/derived"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// TestR6_P14_DigestFreezeBothReadings 核摘要冻结的**两条**读数。
//
// 🔴 原先只对**活跃行**校验摘要，于是记录一旦被失效，异内容就能借补队列那条路
// 生成一个新 attempt——「同键异内容必拒」这条判据在失效之后整条失守。
func TestR6_P14_DigestFreezeBothReadings(t *testing.T) {
	ctx := context.Background()

	t.Run("失效后同键同内容_照常补得进去", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		first, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, "d-1")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, ledger.ReasonQueueLost); err != nil {
			t.Fatal(err)
		}
		again, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, "d-1")
		if err != nil {
			t.Fatalf("失效之后同键同内容必须补得进去（这是补队列那条正路）: %v", err)
		}
		if again.Attempt != first.Attempt+1 {
			t.Fatalf("补队列应另起一次 attempt: %d → %d", first.Attempt, again.Attempt)
		}
		if again.IdemKey != first.IdemKey {
			t.Fatalf("补队列不得换幂等键: %q → %q", first.IdemKey, again.IdemKey)
		}
		if got := mustState(t, f, "m-1"); got != ledger.Stored {
			t.Fatalf("补完队列应回到 stored，实为 %s", got)
		}
	})

	t.Run("失效后同键异内容_必须被拒", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		if _, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, "d-1"); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, ledger.ReasonQueueLost); err != nil {
			t.Fatal(err)
		}
		_, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, "d-TAMPERED")
		if !errors.Is(err, store.ErrConflict) {
			t.Fatalf("[DW05-MUT-T-P14] 失效之后同键异内容仍必须被拒，实为 %v", err)
		}
		// 不得多出一个 attempt。
		receipts, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(receipts) != 1 {
			t.Fatalf("被拒的异内容不得生成新 attempt，实为 %d 份记录", len(receipts))
		}
		// 冻结摘要没被改动。
		frozen, err := f.Node.Ledger.FrozenDigest(ctx, "m-1")
		if err != nil {
			t.Fatal(err)
		}
		if frozen != "d-1" {
			t.Fatalf("冻结摘要被改成了 %q", frozen)
		}
	})

	t.Run("活跃状态下同键异内容_照旧被拒", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		if _, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, "d-1"); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, "d-OTHER"); !errors.Is(err, store.ErrConflict) {
			t.Fatalf("活跃状态下同键异内容必须被拒，实为 %v", err)
		}
	})
}

// TestR6_P14_ReconcileFourthCaseStaysAccepted 是第四种事实情形的**固定读数**。
func TestR6_P14_ReconcileFourthCaseStaysAccepted(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")

	sink := &countingSink{}
	res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
		ledger.NewLocalAuthority(f.Node.Ledger), nil, sink, allowAll{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != ledger.OutcomeNothingToDo {
		t.Fatalf("从未入队时对账应判「无需动作」，实为 %q", res.Outcome)
	}
	if res.Segment.State != ledger.Accepted {
		t.Fatalf("必须停在 accepted，实为 %s", res.Segment.State)
	}
	if res.Unknown {
		t.Fatal("不得判为未知——权威查得通，只是确认未交接")
	}
	unknown, err := f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-1")
	if err != nil {
		t.Fatal(err)
	}
	if unknown {
		t.Fatal("未知标记不得被落上")
	}
	// 零交接、零投递、零补队列。
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
		t.Fatalf("交接凭据必须为 0 份，实为 %d", n)
	}
	if got := sink.count(); got != 0 {
		t.Fatalf("agent 侧投递次数必须为 0，实为 %d", got)
	}
	if res.RequeuedDevice != "" || len(res.InvalidatedDevices) != 0 {
		t.Fatalf("不得补队列、不得失效任何记录: %+v", res)
	}
	receipts, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(receipts) != 0 {
		t.Fatalf("不得凭空造出入队记录，实为 %d 份", len(receipts))
	}
}

// TestR6_P14_AuthoritySaysHandedButLocalMissing 核：
// 权威查询恢复后返回「已交」而本地凭据缺失时，先校验并同步权威结果再退出未知。
func TestR6_P14_AuthoritySaysHandedButLocalMissing(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 先把它标成未知（权威不可达）。
	if _, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
		ledger.UnreachableAuthority{}, nil, dwtest.ProofSink{}, allowAll{}); err != nil {
		t.Fatal(err)
	}

	t.Run("权威给出合法凭据_同步后退出未知", func(t *testing.T) {
		auth := stubAuthority{rec: ledger.HandoffReceipt{
			Recipient: dwtest.Recipient, MessageID: "m-1",
			DeviceID: dwtest.DeviceB, AgentID: "agent-远端",
			HandedAt: f.Clock.Now(), Proof: "remote-proof-1",
		}, found: true}
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1",
			dwtest.AgentID, auth, nil, dwtest.ProofSink{}, allowAll{})
		if err != nil {
			t.Fatal(err)
		}
		if res.Outcome != ledger.OutcomeHandoffFound {
			t.Fatalf("应判为「查到交接凭据」，实为 %q", res.Outcome)
		}
		// 🔴 本地必须真的落了一份，而不是只在返回值里说 given。
		local, err := f.Node.Ledger.HandoffReceiptOf(ctx, dwtest.Recipient, "m-1")
		if err != nil {
			t.Fatalf("权威结果没有同步到本地: %v", err)
		}
		if local.Proof != "remote-proof-1" || local.DeviceID != dwtest.DeviceB {
			t.Fatalf("同步下来的凭据不对: %+v", local)
		}
		if got := mustState(t, f, "m-1"); got != ledger.Given {
			t.Fatalf("同步之后三段应为 given，实为 %s", got)
		}
		unknown, _ := f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-1")
		if unknown {
			t.Fatal("权威给出结果之后必须退出未知")
		}
	})

	t.Run("权威给出的凭据不合法_拒绝采信", func(t *testing.T) {
		g := dwtest.NewFixture(t)
		accept(t, g, "m-2", "d-2", "")
		if _, err := g.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-2", dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		for name, rec := range map[string]ledger.HandoffReceipt{
			"键对不上": {Recipient: dwtest.Recipient, MessageID: "m-OTHER",
				DeviceID: dwtest.DeviceA, AgentID: "a", Proof: "p"},
			"没有成功证据": {Recipient: dwtest.Recipient, MessageID: "m-2",
				DeviceID: dwtest.DeviceA, AgentID: "a", Proof: ""},
			"缺设备": {Recipient: dwtest.Recipient, MessageID: "m-2",
				DeviceID: "", AgentID: "a", Proof: "p"},
		} {
			if _, err := g.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-2",
				dwtest.AgentID, stubAuthority{rec: rec, found: true}, nil,
				dwtest.ProofSink{}, allowAll{}); err == nil {
				t.Fatalf("%s：不合法的权威凭据必须拒绝采信", name)
			}
			if n, _ := g.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-2"); n != 0 {
				t.Fatalf("%s：拒绝采信之后不得留下凭据", name)
			}
		}
	})
}

// stubAuthority 是一个可以任意摆布的权威查询面。
type stubAuthority struct {
	rec   ledger.HandoffReceipt
	found bool
	err   error
}

func (a stubAuthority) LookupHandoff(context.Context, string, string) (ledger.HandoffReceipt, bool, error) {
	return a.rec, a.found, a.err
}

// 🔴 原先那条只有静态扫描：扫词面拦得住「有人顺手写了 answered」，拦不住
// 「换个名字做同一件事」。这里从行为上钉：有没有回信，不改变投递路径上的
// 任何一个判定结果。
func TestR6_DL001_S04_AnsweredDoesNotAffectDelivery(t *testing.T) {
	ctx := context.Background()

	snapshot := func(t *testing.T, f *dwtest.Fixture, msgID string) (ledger.State, ledger.ReconcileResult, int) {
		t.Helper()
		st, err := f.Node.Ledger.State(ctx, dwtest.Recipient, msgID)
		if err != nil {
			t.Fatal(err)
		}
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, msgID,
			dwtest.AgentID, ledger.NewLocalAuthority(f.Node.Ledger), nil,
			dwtest.ProofSink{}, allowAll{})
		if err != nil {
			t.Fatal(err)
		}
		n, err := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, msgID)
		if err != nil {
			t.Fatal(err)
		}
		return st, res, n
	}

	// 甲：没有回信。乙：有一条回信引用原消息 ID。其余一模一样。
	a := dwtest.NewFixture(t)
	accept(t, a, "m-1", "d-1", "")
	if _, err := a.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	b := dwtest.NewFixture(t)
	accept(t, b, "m-1", "d-1", "")
	if _, err := b.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-reply", Sender: dwtest.Recipient, Recipient: dwtest.Sender,
		ContentDigest: "d-reply", InReplyTo: "m-1",
	}); err != nil {
		t.Fatal(err)
	}
	// 回信确实在册（否则这条对照本身不成立）。
	view := derived.New(b.Node.Hub)
	answered, err := view.Answered(ctx, "m-1")
	if err != nil {
		t.Fatal(err)
	}
	if !answered {
		t.Fatal("对照前提不成立：乙组并没有回信")
	}
	noReply, err := derived.New(a.Node.Hub).Answered(ctx, "m-1")
	if err != nil {
		t.Fatal(err)
	}
	if noReply {
		t.Fatal("对照前提不成立：甲组不该有回信")
	}

	stA, resA, nA := snapshot(t, a, "m-1")
	stB, resB, nB := snapshot(t, b, "m-1")

	if stA != stB {
		t.Fatalf("[DW05-MUT-T-77b] 目标断言失败: 有没有回信改变了三段状态: %s vs %s", stA, stB)
	}
	if resA.Outcome != resB.Outcome {
		t.Fatalf("目标断言失败: 有没有回信改变了对账结果: %q vs %q",
			resA.Outcome, resB.Outcome)
	}
	if resA.Segment.State != resB.Segment.State {
		t.Fatalf("目标断言失败: 有没有回信改变了对账后的状态: %s vs %s",
			resA.Segment.State, resB.Segment.State)
	}
	if nA != nB {
		t.Fatalf("目标断言失败: 有没有回信改变了实际交接次数: %d vs %d", nA, nB)
	}
}
