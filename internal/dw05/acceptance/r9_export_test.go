package acceptance_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/acceptance"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// failingSink 的投递与查询都失败。
type failingSink struct{}

func (failingSink) DeliverToAgent(context.Context, ledger.AgentDelivery) (string, error) {
	return "", errors.New("下游投递失败")
}

func (failingSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, errors.New("下游查询失败")
}

// TestR9_P02_DownstreamFailureIsNotExportedAsNotExecuted 核要害：
// 对账跑了、下游失败，导出面必须报「执行出错」，不是「压根没跑过」。
func TestR9_P02_DownstreamFailureIsNotExportedAsNotExecuted(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-r9fail", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-r9fail",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-r9fail", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 这一次对账会因为下游失败而回错。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-r9fail", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, failingSink{}, dwtest.OpenGate{}); err == nil {
		t.Fatal("前提不成立: 下游失败时这一次对账应当回错")
	}

	rows, err := acceptance.NewExporter(l).ReconcileEvents(ctx, dwtest.Recipient,
		[]string{"m-r9fail"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("目标断言失败: 跑过对账却一行都没有")
	}
	last := rows[len(rows)-1]
	if last.Kind == acceptance.ReconcileNotExecuted {
		t.Fatalf("目标断言失败: 跑了而且失败了，却被导成「压根没跑过」: %+v", last)
	}
	if last.Kind != acceptance.ReconcileExecutionError {
		t.Fatalf("目标断言失败: 应报执行出错，实为 %q: %+v", last.Kind, last)
	}
	if last.Reason == "" {
		t.Fatalf("目标断言失败: 执行出错那一行没带原因: %+v", last)
	}
}

// TestR9_P02_NeverRunStaysNotExecuted 是上一条的对照：真的没跑过才报没跑过。
func TestR9_P02_NeverRunStaysNotExecuted(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	rows, err := acceptance.NewExporter(f.Node.Ledger).ReconcileEvents(ctx,
		dwtest.Recipient, []string{"m-r9none"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Kind != acceptance.ReconcileNotExecuted {
		t.Fatalf("没跑过就该报 %q，实为 %+v", acceptance.ReconcileNotExecuted, rows)
	}
}

// TestR9_P02_StaleResultIsNotCarriedOver 核那条「有旧记录时还可能呈旧结果」：
// 失败那一次不得沿用上一次的结果。
func TestR9_P02_StaleResultIsNotCarriedOver(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-r9stale", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-r9stale",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-r9stale", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 第一次：正常收敛成幂等交接。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-r9stale", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{}, dwtest.OpenGate{}); err != nil {
		t.Fatal(err)
	}
	// 第二次：换一个必失败的权威，这一次要以错误收场。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-r9stale", dwtest.AgentID,
		brokenAuthority{}, nil, dwtest.ProofSink{}, dwtest.OpenGate{}); err == nil {
		t.Fatal("前提不成立: 这一次应当回错")
	}

	rows, err := acceptance.NewExporter(l).ReconcileEvents(ctx, dwtest.Recipient,
		[]string{"m-r9stale"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatalf("两次对账就该有两行，实为 %d 行", len(rows))
	}
	last := rows[len(rows)-1]
	if last.Kind != acceptance.ReconcileExecutionError {
		t.Fatalf("目标断言失败: 失败那一次沿用了上一次的结果（%q／%q）",
			last.Kind, last.Outcome)
	}
}

// brokenAuthority 查得通，但回出的凭据不合法——用来构造「跑了但出错」。
type brokenAuthority struct{}

func (brokenAuthority) LookupHandoff(_ context.Context, recipient, msgID string) (ledger.HandoffReceipt, bool, error) {
	return ledger.HandoffReceipt{Recipient: recipient, MessageID: msgID}, true, nil
}
