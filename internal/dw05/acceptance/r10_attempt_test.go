package acceptance_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/acceptance"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// renamingGate 在对账跑到一半（闸门那一步）时把流水表改名，
// 于是这一次的**开始**已经落账、**结局**写不进去。
type renamingGate struct {
	exec func(string) error
	err  error
	done bool
}

func (g *renamingGate) MayHandoff(context.Context, string, string, string) (string, bool, string, error) {
	if !g.done {
		g.err = g.exec(`ALTER TABLE dw05_ledger_events RENAME TO dw05_ledger_events_hidden`)
		g.done = true
	}
	return dwtest.AgentID, true, "", nil
}

// TestR10_P01_OutcomeIsPairedWithItsOwnAttempt 核要害：
// 先成功一次、再让第二次的**结局**写不进去，库里是两次开始、一次结局时，
// 导出 MUST NOT 还只显示旧的那一次成功。
//
// 🔴 结局必须与**它自己那一次尝试**配对。不配对的话，「这一次到底怎么了」
// 就只能看最后一条结局，而那条结局属于上一次。
func TestR10_P01_OutcomeIsPairedWithItsOwnAttempt(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-r10pair", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-r10pair",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-r10pair", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 第一次：闸门不放行，留下一对「开始 + 结局」而**不留凭据**——
	// 留了凭据的话，后面两次会走「查到凭据」那一支，压根到不了闸门。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-r10pair", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{}, noRouteGate{}); err != nil {
		t.Fatal(err)
	}

	// 第二次：开始已落账，闸门那一步把流水表改名，于是结局写不进去。
	gate := &renamingGate{exec: func(q string) error {
		_, e := f.Node.Hub.Exec(ctx, q)
		return e
	}}
	_, _ = l.Reconcile(ctx, dwtest.Recipient, "m-r10pair", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{}, gate)
	if gate.err != nil {
		t.Fatalf("前提不成立: 闸门那一步没能把流水表改名: %v", gate.err)
	}
	if _, err := f.Node.Hub.Exec(ctx,
		`ALTER TABLE dw05_ledger_events_hidden RENAME TO dw05_ledger_events`); err != nil {
		t.Fatal(err)
	}

	// 第三次：再跑一次，于是第二次那一个「只有开始」的尝试被越过了。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-r10pair", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{}, noRouteGate{}); err != nil {
		t.Fatal(err)
	}

	rows, err := acceptance.NewExporter(l).ReconcileEvents(ctx, dwtest.Recipient,
		[]string{"m-r10pair"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("目标断言失败: 三次尝试应逐次导出三行，实为 %d 行: %+v", len(rows), rows)
	}
	ids := map[string]bool{}
	for _, r := range rows {
		if r.AttemptID == "" {
			t.Fatalf("目标断言失败: 行上没有尝试标识，无从配对: %+v", r)
		}
		if ids[r.AttemptID] {
			t.Fatalf("目标断言失败: 两行用了同一个尝试标识: %+v", rows)
		}
		ids[r.AttemptID] = true
	}
	// 中间那一次：开始已落、结局没落，而且后面又开始了新的一次 → 中断。
	if rows[1].Kind != acceptance.ReconcileInterrupted {
		t.Fatalf("目标断言失败: 只有开始没有结局、又被新的一次越过，应报「中断」，"+
			"实为 %q（outcome=%q）", rows[1].Kind, rows[1].Outcome)
	}
	if rows[1].Outcome != "" {
		t.Fatalf("目标断言失败: 中断那一次不该带着别人的结局: %+v", rows[1])
	}
	// 头尾两次各自成对。
	for _, i := range []int{0, 2} {
		if rows[i].Kind != "executed" {
			t.Fatalf("第 %d 次应是成对的执行记录，实为 %q", i+1, rows[i].Kind)
		}
	}
}

// TestR10_P01_UnsettledIsDistinctFromInterrupted 核「未结」与「中断」分得开：
// 最新那一次只有开始时报「未结」（它可能还在跑），被越过之后才是「中断」。
func TestR10_P01_UnsettledIsDistinctFromInterrupted(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-r10uns", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-r10uns",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-r10uns", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	gate := &renamingGate{exec: func(q string) error {
		_, e := f.Node.Hub.Exec(ctx, q)
		return e
	}}
	_, _ = l.Reconcile(ctx, dwtest.Recipient, "m-r10uns", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{}, gate)
	if gate.err != nil {
		t.Fatalf("前提不成立: 闸门那一步没能把流水表改名: %v", gate.err)
	}
	if _, err := f.Node.Hub.Exec(ctx,
		`ALTER TABLE dw05_ledger_events_hidden RENAME TO dw05_ledger_events`); err != nil {
		t.Fatal(err)
	}

	rows, err := acceptance.NewExporter(l).ReconcileEvents(ctx, dwtest.Recipient,
		[]string{"m-r10uns"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("应只有一次尝试，实为 %d 行: %+v", len(rows), rows)
	}
	if rows[0].Kind != acceptance.ReconcileUnsettled {
		t.Fatalf("目标断言失败: 最新那一次只有开始，应报「未结」，实为 %q", rows[0].Kind)
	}
}

// TestR10_P01_LatestAttemptWithoutFourValueClearsTheProjection 核四值投影那一条：
// 最新一次尝试没有有效四值时，outcome、action 与 resupply 要一并清掉，
// 不许沿用上一次。
func TestR10_P01_LatestAttemptWithoutFourValueClearsTheProjection(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-r10proj", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-r10proj",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-r10proj", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	probe := ledger.LostQueues{Devices: map[string]bool{dwtest.DeviceA: true}}
	// 第一次：补队列那一支，会投影成 invalidated_and_resupplied。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-r10proj", dwtest.AgentID,
		ledger.NewLocalAuthority(l), probe, dwtest.ProofSink{}, dwtest.OpenGate{}); err != nil {
		t.Fatal(err)
	}
	exp := acceptance.NewExporter(l)
	first, err := exp.ReconcileLedger(ctx, dwtest.Recipient, []string{"m-r10proj"})
	if err != nil {
		t.Fatal(err)
	}
	if first[0].Outcome == "" {
		t.Fatalf("前提不成立: 第一次应当投影出一个四值结果: %+v", first[0])
	}

	// 第二次：闸门不放行，结果不属于 harness 那四种。
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-r10proj", dwtest.AgentID,
		ledger.NewLocalAuthority(l), nil, dwtest.ProofSink{},
		noRouteGate{}); err != nil {
		t.Fatal(err)
	}
	second, err := exp.ReconcileLedger(ctx, dwtest.Recipient, []string{"m-r10proj"})
	if err != nil {
		t.Fatal(err)
	}
	if second[0].Outcome != "" {
		t.Fatalf("目标断言失败: 最新一次没有有效四值，outcome 却沿用了上一次的 %q",
			second[0].Outcome)
	}
}
