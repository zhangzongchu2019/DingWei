package ledger_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

func TestR6RegressP01HandoffWithoutQueue(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	}); err != nil {
		t.Fatal(err)
	}
	// 没有任何入队记录就交接。
	_, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok")
	if err == nil {
		st, _ := f.Node.Ledger.State(ctx, dwtest.Recipient, "m-1")
		n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1")
		t.Fatalf("目标断言失败: 没有可用入队记录时竟然交接成功，状态=%s 凭据=%d 份", st, n)
	}
}

func TestR6RegressP01FailOverridesGiven(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}
	if err := f.Node.Ledger.Fail(ctx, "m-1", "翻掉终态"); err == nil {
		st, _ := f.Node.Ledger.State(ctx, dwtest.Recipient, "m-1")
		t.Fatalf("目标断言失败: 已 given 的消息被 Fail 改成了 %s", st)
	}
}

func TestR6RegressP14EnqueueAfterLogout(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err == nil {
		t.Fatal("目标断言失败: 设备已注销，仍然新入队成功")
	}
}

func TestR6RegressP14SameKeyOtherContentAfterInvalidation(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "d-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "queue-lost"); err != nil {
		t.Fatal(err)
	}
	rec, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "d-TAMPERED")
	if err == nil {
		t.Fatalf("目标断言失败: 失效之后同键异内容被受理，attempt=%d 摘要=%q",
			rec.Attempt, rec.ContentDigest)
	}
}

func TestR6RegressP14MixedQueuesLeaveLostRecordAlive(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	}); err != nil {
		t.Fatal(err)
	}
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dev); err != nil {
			t.Fatal(err)
		}
	}
	// 甲机队列已丢、乙机完好。
	probe := ledger.LostQueues{Devices: map[string]bool{dwtest.DeviceA: true}}
	if _, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
		ledger.NewLocalAuthority(f.Node.Ledger), probe, dwtest.ProofSink{}, allowAll{}); err != nil {
		t.Fatal(err)
	}
	rec, err := f.Node.Ledger.EnqueueReceiptOf(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if !rec.Invalidated {
		t.Fatal("目标断言失败: 甲机队列已丢，对账却没有失效它那条入队记录")
	}
}

func TestR6RegressP14InterruptedRequeueStalls(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 模拟「失效已落盘、补队列还没来得及跑」就断了。
	if _, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "queue-lost"); err != nil {
		t.Fatal(err)
	}
	// 再次对账：应当把那次补队列接着做完。
	res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
		ledger.NewLocalAuthority(f.Node.Ledger),
		ledger.LostQueues{Devices: map[string]bool{dwtest.DeviceA: true}}, dwtest.ProofSink{}, allowAll{})
	if err != nil {
		t.Fatal(err)
	}
	st, _ := f.Node.Ledger.State(ctx, dwtest.Recipient, "m-1")
	if res.Outcome != ledger.OutcomeRequeuedAfterInvalidation {
		t.Fatalf("目标断言失败: 中断在失效与重补之间，再次对账停在 %q（状态 %s），没有把补队列做完",
			res.Outcome, st)
	}
}
