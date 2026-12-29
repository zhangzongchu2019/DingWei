package acceptance_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/acceptance"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// seedAttempt 直接往流水里塞一次「开始」或「结局」，用来摆出交错顺序。
func seedAttempt(t *testing.T, f *dwtest.Fixture, msgID, attemptID, kind, outcome string, seq int64) {
	t.Helper()
	ctx := context.Background()
	err := f.Node.Hub.InTx(ctx, store.Normal, func(tx store.Tx) error {
		_, e := tx.Exec(ctx, `
            INSERT INTO dw05_ledger_events(recipient_principal, msg_id, seq, kind,
                device_id, agent_id, outcome, detail, reason, attempt_id, at_ms)
            VALUES (?, ?, ?, ?, '', '', ?, 'stored', '', ?, ?)`,
			dwtest.Recipient, msgID, seq, kind, outcome, attemptID, seq)
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestR11_P02_LateOutcomeDoesNotOverwriteAnotherAttempt 核要害：
// 用**交错顺序**摆出 A 成功、B 未结、C 未结，再让 B 的结局迟到——
// 两份投影都不得因此显示 A 的成功，也不得让 B 的结局落到 C 头上。
func TestR11_P02_LateOutcomeDoesNotOverwriteAnotherAttempt(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-r11il", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-r11il",
	}); err != nil {
		t.Fatal(err)
	}

	// 接收侧那一份明细要有行，前提是这条消息到过设备。
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-r11il", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 交错顺序：A 开始、A 结局（成功）、B 开始、C 开始、**B 的结局迟到**。
	seedAttempt(t, f, "m-r11il", "rc-A", ledger.EventReconcileStart, "", 10)
	seedAttempt(t, f, "m-r11il", "rc-A", ledger.EventReconcile,
		string(ledger.OutcomeHandedOnExistingQueue), 11)
	seedAttempt(t, f, "m-r11il", "rc-B", ledger.EventReconcileStart, "", 12)
	seedAttempt(t, f, "m-r11il", "rc-C", ledger.EventReconcileStart, "", 13)
	seedAttempt(t, f, "m-r11il", "rc-B", ledger.EventReconcile,
		string(ledger.OutcomeRequeuedAfterInvalidation), 14)

	exp := acceptance.NewExporter(l)

	// 投影一：对账流水那一份。最新一次是 C，而 C 没有结局 → 一律清空。
	proj, err := exp.ReconcileLedger(ctx, dwtest.Recipient, []string{"m-r11il"})
	if err != nil {
		t.Fatal(err)
	}
	if proj[0].Outcome != "" {
		t.Fatalf("目标断言失败: 最新一次（C）没有结局，投影却显示 %q——"+
			"那是别人那一次的结果", proj[0].Outcome)
	}

	// 投影二：接收侧明细那一份（对账结果就挂在它上面）。
	receiver, err := exp.ReceiverLedger(ctx, dwtest.Recipient, []string{"m-r11il"})
	if err != nil {
		t.Fatal(err)
	}
	if len(receiver) != 1 {
		t.Fatalf("应有一行，实为 %d 行", len(receiver))
	}
	if receiver[0].ReconcileOutcome != "" || receiver[0].ReconcileAction != "" {
		t.Fatalf("目标断言失败: 明细那一份投影沿用了别人那一次的结果（%q／%q）",
			receiver[0].ReconcileOutcome, receiver[0].ReconcileAction)
	}
	if receiver[0].Resupply != nil {
		t.Fatalf("目标断言失败: resupply 没被清掉: %+v", receiver[0].Resupply)
	}

	// 明细逐次：A 执行、B 中断、C 未结——B 的结局只能归 B。
	rows, err := exp.ReconcileEvents(ctx, dwtest.Recipient, []string{"m-r11il"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("三次尝试应三行，实为 %d 行: %+v", len(rows), rows)
	}
	byID := map[string]acceptance.ReconcileEventRow{}
	for _, r := range rows {
		byID[r.AttemptID] = r
	}
	if byID["rc-A"].Outcome != string(ledger.OutcomeHandedOnExistingQueue) {
		t.Fatalf("A 那一行应是它自己的成功结局: %+v", byID["rc-A"])
	}
	if byID["rc-B"].Outcome != string(ledger.OutcomeRequeuedAfterInvalidation) {
		t.Fatalf("目标断言失败: B 的迟到结局没归到 B 头上: %+v", byID["rc-B"])
	}
	if byID["rc-C"].Outcome != "" {
		t.Fatalf("目标断言失败: C 没有结局，却被安上了 %q——"+
			"那是 B 的迟到结局覆盖过来的", byID["rc-C"].Outcome)
	}
	if byID["rc-C"].Kind != acceptance.ReconcileUnsettled {
		t.Fatalf("C 是最新那一次、只有开始，应报「未结」，实为 %q", byID["rc-C"].Kind)
	}
}

// TestR11_P02_HistoricalRowsAreNotPairedAsOne 核旧记录那一条：
// 加 attempt_id 之前的流水配不了对，要明写成「历史不可配对」，不按空 ID 凑成一次。
func TestR11_P02_HistoricalRowsAreNotPairedAsOne(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-r11hist", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-r11hist",
	}); err != nil {
		t.Fatal(err)
	}
	// 三条旧流水：attempt_id 都是空的。
	seedAttempt(t, f, "m-r11hist", "", ledger.EventReconcileStart, "", 20)
	seedAttempt(t, f, "m-r11hist", "", ledger.EventReconcile,
		string(ledger.OutcomeHandedOnExistingQueue), 21)
	seedAttempt(t, f, "m-r11hist", "", ledger.EventReconcileStart, "", 22)

	rows, err := acceptance.NewExporter(l).ReconcileEvents(ctx, dwtest.Recipient,
		[]string{"m-r11hist"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("目标断言失败: 三条旧流水被凑成了 %d 行: %+v", len(rows), rows)
	}
	for _, r := range rows {
		if r.Kind != acceptance.ReconcileHistoricalUnpaired {
			t.Fatalf("目标断言失败: 旧流水应明写成「历史不可配对」，实为 %q: %+v",
				r.Kind, r)
		}
	}
	// 旧流水不得参与四值投影——它们配不了对，就没有「最新一次」可言。
	proj, err := acceptance.NewExporter(l).ReconcileLedger(ctx, dwtest.Recipient,
		[]string{"m-r11hist"})
	if err != nil {
		t.Fatal(err)
	}
	if proj[0].Outcome != "" {
		t.Fatalf("目标断言失败: 旧流水被当成了最新一次，投影出 %q", proj[0].Outcome)
	}
}

// TestR11_BothSidesClearTheProjectionSymmetrically 核补单四那两件：
// 接收侧与发送侧对「最新一次尝试没有有效四值」的处置必须**对称**，
// 而且清投影这件事要有有效覆盖（不是只在接收侧试一次）。
func TestR11_BothSidesClearTheProjectionSymmetrically(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-r11sym", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-r11sym",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-r11sym", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 先来一次**有效四值**的尝试（补队列那一支），再来一次只有开始的尝试。
	seedAttempt(t, f, "m-r11sym", "rc-ok", ledger.EventReconcileStart, "", 30)
	seedAttempt(t, f, "m-r11sym", "rc-ok", ledger.EventReconcile,
		string(ledger.OutcomeRequeuedAfterInvalidation), 31)
	exp := acceptance.NewExporter(l)

	before, err := exp.ReceiverLedger(ctx, dwtest.Recipient, []string{"m-r11sym"})
	if err != nil {
		t.Fatal(err)
	}
	if before[0].ReconcileOutcome == "" {
		t.Fatalf("前提不成立: 第一次应当投影出一个四值结果: %+v", before[0])
	}
	if before[0].Resupply == nil {
		t.Fatalf("前提不成立: 补队列那一支应当带 resupply: %+v", before[0])
	}

	// 新的一次尝试只有开始：两侧都必须把 outcome、action 与 resupply 清空。
	seedAttempt(t, f, "m-r11sym", "rc-new", ledger.EventReconcileStart, "", 32)
	after, err := exp.ReceiverLedger(ctx, dwtest.Recipient, []string{"m-r11sym"})
	if err != nil {
		t.Fatal(err)
	}
	if after[0].ReconcileOutcome != "" || after[0].ReconcileAction != "" {
		t.Fatalf("目标断言失败: 接收侧没清掉上一次的投影（%q／%q）",
			after[0].ReconcileOutcome, after[0].ReconcileAction)
	}
	if after[0].Resupply != nil {
		t.Fatalf("目标断言失败: 接收侧没清掉 resupply: %+v", after[0].Resupply)
	}
	// 四值投影那一份同样要清。
	proj, err := exp.ReconcileLedger(ctx, dwtest.Recipient, []string{"m-r11sym"})
	if err != nil {
		t.Fatal(err)
	}
	if proj[0].Outcome != "" {
		t.Fatalf("目标断言失败: 四值投影没清掉上一次的结果 %q", proj[0].Outcome)
	}
	// 明细逐次那一份要能同时看见「上一次成功」与「这一次未结」——
	// 清投影不等于把历史抹掉。
	rows, err := exp.ReconcileEvents(ctx, dwtest.Recipient, []string{"m-r11sym"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("两次尝试应两行，实为 %d 行", len(rows))
	}
	if rows[0].Outcome != string(ledger.OutcomeRequeuedAfterInvalidation) {
		t.Fatalf("上一次那一行应保留它自己的结局: %+v", rows[0])
	}
	if rows[1].Kind != acceptance.ReconcileUnsettled {
		t.Fatalf("这一次应报「未结」，实为 %q", rows[1].Kind)
	}
}
