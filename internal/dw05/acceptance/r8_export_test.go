package acceptance_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/acceptance"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// TestR8_ReconcileEventsKeepsEveryOccurrence 核三件：
// 逐次保留（不是只记最后一次）、每行都带原结果与原因与当时状态、
// 「没跑过」也有明确取值。
func TestR8_ReconcileEventsKeepsEveryOccurrence(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger

	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-twice", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-twice",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-twice", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 第一次：闸门不放行，留下 handoff_not_permitted 与一句原因。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-twice", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{},
		noRouteGate{}); err != nil {
		t.Fatal(err)
	}
	// 第二次：放行，交接成功。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-twice", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{},
		dwtest.OpenGate{}); err != nil {
		t.Fatal(err)
	}

	exp := acceptance.NewExporter(l)
	rows, err := exp.ReconcileEvents(ctx, dwtest.Recipient, []string{"m-twice", "m-never"})
	if err != nil {
		t.Fatal(err)
	}

	var twice []acceptance.ReconcileEventRow
	var never []acceptance.ReconcileEventRow
	for _, r := range rows {
		switch r.MsgID {
		case "m-twice":
			twice = append(twice, r)
		case "m-never":
			never = append(never, r)
		}
	}
	if len(twice) != 2 {
		t.Fatalf("目标断言失败: 对过两次账就该有两行，实为 %d 行: %+v", len(twice), twice)
	}
	if twice[0].Outcome != string(ledger.OutcomeHandoffNotPermitted) {
		t.Fatalf("第一行应是不许交接的原结果，实为 %q", twice[0].Outcome)
	}
	if twice[0].Reason == "" {
		t.Fatalf("目标断言失败: 不许交接那一行没带原因: %+v", twice[0])
	}
	if twice[0].StateAtTime != string(ledger.Stored) {
		t.Fatalf("目标断言失败: 第一行没带当时那一段状态，实为 %q", twice[0].StateAtTime)
	}
	if twice[0].Projected != "" {
		t.Fatalf("不属于 harness 四种的结果不得投影，实为 %q", twice[0].Projected)
	}
	if twice[1].Outcome != string(ledger.OutcomeHandedOnExistingQueue) {
		t.Fatalf("第二行应是幂等交接，实为 %q", twice[1].Outcome)
	}
	if twice[1].Projected == "" {
		t.Fatal("属于 harness 四种的结果必须投影出来")
	}
	if twice[0].Seq >= twice[1].Seq {
		t.Fatalf("两行要按发生次序排，实为 %d 与 %d", twice[0].Seq, twice[1].Seq)
	}

	// 「没跑过」也要有明确取值，不是零行、不是空值。
	if len(never) != 1 || never[0].Kind != acceptance.ReconcileNotExecuted {
		t.Fatalf("目标断言失败: 没跑过对账的那条应给出一行 %q，实为 %+v",
			acceptance.ReconcileNotExecuted, never)
	}
}

// TestR8_NotPermittedIsRecordedOnce 核那条重复记账：
// 同一次对账只许留下**一条**流水。
func TestR8_NotPermittedIsRecordedOnce(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-once", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-once",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-once", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-once", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{}, noRouteGate{}); err != nil {
		t.Fatal(err)
	}
	exp := acceptance.NewExporter(l)
	rows, err := exp.ReconcileEvents(ctx, dwtest.Recipient, []string{"m-once"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("目标断言失败: 一次对账记了 %d 条流水: %+v", len(rows), rows)
	}
}

// noRouteGate 一律不放行，并给出原因。
type noRouteGate struct{}

func (noRouteGate) MayHandoff(context.Context, string, string, string) (string, bool, string, error) {
	return "", false, "本机没有这条键上的可信路由", nil
}
