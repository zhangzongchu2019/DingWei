package acceptance_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/acceptance"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// harnessDir 返回验收 harness 所在目录。
func harnessDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("DW05_ACCEPTANCE_DIR")
	if dir == "" {
		t.Skip("跳过：未设 DW05_ACCEPTANCE_DIR（用例名 TestExported*；" +
			"跳过条件：验收 harness 目录未提供）")
	}
	if _, err := os.Stat(filepath.Join(dir, "harness", "dw05_reconcile.py")); err != nil {
		t.Fatalf("DW05_ACCEPTANCE_DIR=%s 下没有 harness/dw05_reconcile.py: %v", dir, err)
	}
	return dir
}

func runHarness(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("python3", append([]string{filepath.Join(dir, "harness", args[0])}, args[1:]...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// scenario 在一台机器上造出一组覆盖面足够宽的消息，并返回它们的 ID。
//
// 覆盖：首投只入队（stored）、正常交接（given）、两机入队单次交接、
// 注销后仍 stored、队列丢失后失效加补队列、权威不可达的未知态、
// 同键异内容被拒、ACK 丢失后凭据重取。
func scenario(t *testing.T, f *dwtest.Fixture) []string {
	t.Helper()
	ctx := context.Background()
	l := f.Node.Ledger
	var ids []string

	accept := func(id string) {
		t.Helper()
		if _, err := l.Accept(ctx, ledger.Message{
			MessageID: id, Sender: dwtest.Sender, Recipient: dwtest.Recipient,
			ContentDigest: "sha256:" + id,
		}); err != nil {
			t.Fatalf("受理 %s: %v", id, err)
		}
		ids = append(ids, id)
	}

	// 一、首投只进收件箱：有入队凭据、无交接凭据 → stored。
	accept("m-stored")
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-stored", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 二、正常交接 → given。
	f.Clock.Advance(time.Second)
	accept("m-given")
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-given", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	if _, _, err := l.Handoff(ctx, dwtest.Recipient, "m-given",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}

	// 三、两机各自入队、只交接一次。
	f.Clock.Advance(time.Second)
	accept("m-two-devices")
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		f.Clock.Advance(time.Second)
		if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-two-devices", dev); err != nil {
			t.Fatal(err)
		}
	}
	f.Clock.Advance(time.Second)
	if _, _, err := l.Handoff(ctx, dwtest.Recipient, "m-two-devices",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	// 第二台再试一次：必须拿到已存在的那一份。
	if _, existed, err := l.Handoff(ctx, dwtest.Recipient, "m-two-devices",
		dwtest.DeviceB, "agent-2", "proof-ok"); err != nil || !existed {
		t.Fatalf("第二次交接应返回已存在的那一份: err=%v existed=%v", err, existed)
	}

	// 四、注销后仍 stored（注销不使完好的入队记录失效）。
	f.Clock.Advance(time.Second)
	accept("m-logged-out")
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-logged-out", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if err := l.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 注销过的甲机要先登回来，后面才谈得上往它上面新入队
	// （注销的设备没有资格接收新入队件；它不使已有记录失效，两件事分开）。
	if err := l.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 五、队列丢失 → 先失效、再按原键补队列。
	f.Clock.Advance(time.Second)
	accept("m-requeued")
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-requeued", dwtest.DeviceB); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-requeued", dwtest.AgentID,
		ledger.NewLocalAuthority(l),
		ledger.LostQueues{Devices: map[string]bool{dwtest.DeviceB: true}}, dwtest.ProofSink{}, dwtest.OpenGate{}); err != nil {
		t.Fatal(err)
	}

	// 六、权威查询不可达 → 未知态，保段。
	f.Clock.Advance(time.Second)
	accept("m-unknown")
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-unknown", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	if _, err := l.Reconcile(ctx, dwtest.Recipient, "m-unknown", dwtest.AgentID,
		ledger.UnreachableAuthority{}, nil, dwtest.ProofSink{}, dwtest.OpenGate{}); err != nil {
		t.Fatal(err)
	}

	// 七、同键异内容被拒（同键同摘要的重试是正例）。
	f.Clock.Advance(time.Second)
	accept("m-conflict")
	if _, err := l.EnqueueWithDigest(ctx, dwtest.Recipient, "m-conflict",
		dwtest.DeviceA, "sha256:m-conflict"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.EnqueueWithDigest(ctx, dwtest.Recipient, "m-conflict",
		dwtest.DeviceA, "sha256:m-conflict"); err != nil {
		t.Fatalf("同键同摘要的重试不该被拒: %v", err)
	}
	if _, err := l.EnqueueWithDigest(ctx, dwtest.Recipient, "m-conflict",
		dwtest.DeviceA, "sha256:tampered"); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("同键异内容必须被拒: %v", err)
	}

	// 八、ACK 丢失后按同键重取凭据。
	f.Clock.Advance(time.Second)
	accept("m-ack-refetch")
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-ack-refetch", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	if _, _, err := l.Handoff(ctx, dwtest.Recipient, "m-ack-refetch",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	if _, err := l.RefetchAck(ctx, dwtest.Recipient, "m-ack-refetch"); err != nil {
		t.Fatal(err)
	}
	return ids
}

// TestExportedLedgersPassUpstreamReconcile 把账本导成 harness 认的形状，
// 再交给上游的 dw05_reconcile.py 判。
//
// 🔴 判定口径在 harness 那一侧，本仓不复制它的判据——复制一份就等于自验收。
func TestExportedLedgersPassUpstreamReconcile(t *testing.T) {
	dir := harnessDir(t)
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	ids := scenario(t, f)

	exp := acceptance.NewExporter(f.Node.Ledger)
	sender, err := exp.SenderLedger(ctx, dwtest.Recipient, ids)
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := exp.ReceiverLedger(ctx, dwtest.Recipient, ids)
	if err != nil {
		t.Fatal(err)
	}

	out := t.TempDir()
	senderPath := filepath.Join(out, "sender.jsonl")
	receiverPath := filepath.Join(out, "receiver.jsonl")
	if err := acceptance.WriteJSONL(senderPath, sender); err != nil {
		t.Fatal(err)
	}
	if err := acceptance.WriteJSONL(receiverPath, receiver); err != nil {
		t.Fatal(err)
	}

	report, err := runHarness(t, dir, "dw05_reconcile.py",
		"--sender-ledger", senderPath, "--receiver-ledger", receiverPath, "--json")
	if err != nil {
		t.Fatalf("上游对账判为 FAIL:\n%s", report)
	}
	t.Logf("上游对账读数:\n%s", report)
}

// TestExportedLogoutSnapshotsPassUpstreamInvariants 把注销语义的三份快照交给
// 上游的 dw05_logout_invariants.py 判。
func TestExportedLogoutSnapshotsPassUpstreamInvariants(t *testing.T) {
	dir := harnessDir(t)
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	l := f.Node.Ledger

	// 注销完成、发送方发消息 m。
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if err := l.OnLogout(ctx, dwtest.Recipient, dev); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "sha256:m-1",
	}); err != nil {
		t.Fatal(err)
	}

	// 受理满 60 秒：回告。
	f.Clock.Advance(ledger.UndeliverableNoticeBudget)
	notice, ok, err := l.UndeliverableNotice(ctx, dwtest.Recipient, "m-1")
	if err != nil || !ok {
		t.Fatalf("应触发回告: ok=%v err=%v", ok, err)
	}

	// 重新登录、续投原消息、交接完成。
	f.Clock.Advance(5 * time.Second)
	if err := l.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, _, err := l.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}

	exp := acceptance.NewExporter(l)
	before, notify, after, err := exp.LogoutSnapshots(ctx, dwtest.Recipient,
		dwtest.DeviceA, "m-1", notice)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	paths := map[string]any{
		"before.json": before, "notify.json": notify, "after.json": after,
	}
	for name, v := range paths {
		if err := acceptance.WriteJSON(filepath.Join(out, name), v); err != nil {
			t.Fatal(err)
		}
	}
	report, err := runHarness(t, dir, "dw05_logout_invariants.py",
		"--before", filepath.Join(out, "before.json"),
		"--notify", filepath.Join(out, "notify.json"),
		"--after", filepath.Join(out, "after.json"))
	if err != nil {
		t.Fatalf("上游注销不变量判为 FAIL:\n%s", report)
	}
	t.Logf("上游注销不变量读数:\n%s", report)
}

// TestExportedShapesAreStableWithoutHarness 在没有 harness 目录时也能核
// 导出形状的几条硬约束，免得「跳过」被当成「通过」。
func TestExportedShapesAreStableWithoutHarness(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	ids := scenario(t, f)
	exp := acceptance.NewExporter(f.Node.Ledger)

	sender, err := exp.SenderLedger(ctx, dwtest.Recipient, ids)
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := exp.ReceiverLedger(ctx, dwtest.Recipient, ids)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]acceptance.ReceiverRow{}
	for _, r := range receiver {
		byID[r.MsgID] = r
	}
	senderByID := map[string]acceptance.SenderRow{}
	for _, r := range sender {
		senderByID[r.MsgID] = r
	}

	for id, r := range byID {
		s := senderByID[id]
		// 两端的 recipient 与 idem_key 必须逐字相等（harness 的 key_field_set）。
		if r.Recipient != s.Recipient || r.IdemKey != s.IdemKey {
			t.Fatalf("msg %s 两端的 recipient/idem_key 不一致: %+v vs %+v", id, r, s)
		}
		// 每份入队凭据都必须标明只表示已入队，并载明设备与入队时刻。
		for _, rec := range r.EnqueueReceipts {
			if rec.Proves != acceptance.ProvesEnqueueOnly {
				t.Fatalf("msg %s 的入队凭据没标 %q: %+v",
					id, acceptance.ProvesEnqueueOnly, rec)
			}
			if rec.Device == "" || rec.TEnqueue == 0 {
				t.Fatalf("msg %s 的入队凭据缺设备或入队时刻: %+v", id, rec)
			}
		}
		// 入队时刻不得倒序。
		for i := 1; i < len(r.EnqueueReceipts); i++ {
			if r.EnqueueReceipts[i].TEnqueue < r.EnqueueReceipts[i-1].TEnqueue {
				t.Fatalf("msg %s 的入队凭据时刻倒序了", id)
			}
		}
		// 「新登记交接」至多一次。
		registered := 0
		for _, a := range r.HandoffAttempts {
			if a.Outcome == ledger.OutcomeRegisteredNew {
				registered++
			}
		}
		if registered > 1 {
			t.Fatalf("msg %s 新登记交接 %d 次", id, registered)
		}
		if r.HandoffReceipt == nil && registered > 0 {
			t.Fatalf("msg %s 登记过交接却没有凭据", id)
		}
		// 补队列不得生成新消息 ID、不得换幂等键。
		if r.Resupply != nil {
			if r.Resupply.NewMessageID != "" {
				t.Fatalf("msg %s 补队列生成了新消息 ID", id)
			}
			if r.Resupply.MsgID != id || r.Resupply.IdemKey != r.IdemKey {
				t.Fatalf("msg %s 补队列换了原消息 ID 或原幂等键: %+v", id, r.Resupply)
			}
		}
		// 入队键的字段集恰为三项（序列化出来只有这三个键）。
		for _, sub := range r.Submissions {
			if sub.EnqueueKey.Recipient == "" || sub.EnqueueKey.MsgID == "" ||
				sub.EnqueueKey.Device == "" {
				t.Fatalf("msg %s 的入队键缺项: %+v", id, sub.EnqueueKey)
			}
			if sub.ContentHash == sub.EnqueueKey.MsgID {
				t.Fatalf("msg %s 的内容摘要混进了键: %+v", id, sub)
			}
		}
	}

	// 逐条核几个具体读数。
	if got := senderByID["m-stored"].State; got != string(ledger.Stored) {
		t.Fatalf("m-stored 应为 stored，实为 %s", got)
	}
	if got := senderByID["m-given"].State; got != string(ledger.Given) {
		t.Fatalf("m-given 应为 given，实为 %s", got)
	}
	if got := senderByID["m-logged-out"].State; got != string(ledger.Stored) {
		t.Fatalf("注销后仍应为 stored，实为 %s", got)
	}
	if !byID["m-unknown"].DisplayUnknown {
		t.Fatal("m-unknown 应显示未知")
	}
	if byID["m-requeued"].Resupply == nil {
		t.Fatal("m-requeued 应带补队列读数")
	}
	if byID["m-ack-refetch"].HandoffReceipt == nil {
		t.Fatal("m-ack-refetch 应有交接凭据")
	}
}

// TestLatencyRecordsFeedUpstreamAnalyze 产出 5 轮 ×100 条的时延读数，
// 交给上游 dw05_latency.py analyze 判分位。
//
// 跳过条件：未设 DW05_LATENCY_PROBE=1。
func TestLatencyRecordsFeedUpstreamAnalyze(t *testing.T) {
	if os.Getenv("DW05_LATENCY_PROBE") != "1" {
		t.Skip("跳过：未设 DW05_LATENCY_PROBE=1（用例名 TestLatencyRecordsFeedUpstreamAnalyze）")
	}
	dir := harnessDir(t)
	ctx := context.Background()
	out := t.TempDir()
	var files []string

	for run := 0; run < 5; run++ {
		f := dwtest.NewFixture(t)
		l := f.Node.Ledger
		records := make([]acceptance.LatencyRecord, 0, 100)
		for seq := 0; seq < 100; seq++ {
			id := fmt.Sprintf("m%02d-%04d", run, seq)
			t0 := time.Now()
			if _, err := l.Accept(ctx, ledger.Message{
				MessageID: id, Sender: dwtest.Sender, Recipient: dwtest.Recipient,
				ContentDigest: "sha256:" + id,
			}); err != nil {
				t.Fatal(err)
			}
			// T1 ＝ 写入对端 bridge 持久队列并落盘那一刻。
			if _, err := l.Enqueue(ctx, dwtest.Recipient, id, dwtest.DeviceA); err != nil {
				t.Fatal(err)
			}
			t1 := time.Now()
			records = append(records, acceptance.LatencyRecord{
				Run: run, Seq: seq, MsgID: id,
				T0: float64(t0.UnixNano()) / 1e9, T1: float64(t1.UnixNano()) / 1e9,
				Payload: strings.Repeat("x", 200),
			})
		}
		path := filepath.Join(out, fmt.Sprintf("run-%d.jsonl", run))
		if err := acceptance.WriteJSONL(path, records); err != nil {
			t.Fatal(err)
		}
		files = append(files, path)
	}

	args := append([]string{"dw05_latency.py", "analyze", "--records"}, files...)
	report, err := runHarness(t, dir, args...)
	if err != nil {
		t.Fatalf("上游时延判定为 FAIL:\n%s", report)
	}
	t.Logf("上游时延判定读数（同进程下界，非 stage 1 读数）:\n%s", report)
}

// TestR6_ExportFourthCaseHasAnExplicitReading 核第四种事实情形在**导出侧**
// 也有固定读数。
//
// 🔴 不伪造接收行：这条消息从未到过对端，receiver 账本里本来就不该有它。
// 明确结果走独立的对账流水，按「收件主体 + 消息 ID」导出。
func TestR6_ExportFourthCaseHasAnExplicitReading(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-never", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "sha256:m-never",
	}); err != nil {
		t.Fatal(err)
	}
	// 权威查得通、确认未交接、从未入队到任何设备。
	if _, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-never",
		dwtest.AgentID, ledger.NewLocalAuthority(f.Node.Ledger), nil,
		dwtest.ProofSink{}, dwtest.OpenGate{}); err != nil {
		t.Fatal(err)
	}

	exp := acceptance.NewExporter(f.Node.Ledger)
	ids := []string{"m-never"}

	// 一、接收侧**没有**这一行。
	receiver, err := exp.ReceiverLedger(ctx, dwtest.Recipient, ids)
	if err != nil {
		t.Fatal(err)
	}
	if len(receiver) != 0 {
		t.Fatalf("从未到过对端的消息不得出现在 receiver 账本里，实为 %d 行", len(receiver))
	}

	// 二、对账流水上有一条明确结果。
	rows, err := exp.ReconcileLedger(ctx, dwtest.Recipient, ids)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("对账流水应恰好一行，实为 %d", len(rows))
	}
	r := rows[0]
	if r.Outcome != acceptance.ReconcileUndeliveredNeverEnqueued {
		t.Fatalf("结果应为 %q，实为 %q", acceptance.ReconcileUndeliveredNeverEnqueued, r.Outcome)
	}
	if r.State != string(ledger.Accepted) {
		t.Fatalf("必须断言停在 accepted，实为 %q", r.State)
	}
	if r.DisplayUnknown {
		t.Fatal("必须断言未知已清")
	}
	if r.HandoffReceipts != 0 {
		t.Fatalf("必须断言零交接，实为 %d", r.HandoffReceipts)
	}
	if r.Requeues != 0 {
		t.Fatalf("必须断言零补队列，实为 %d", r.Requeues)
	}
	if r.EnqueueReceipts != 0 || r.UsableEnqueueReceipts != 0 {
		t.Fatalf("不得凭空造出入队记录: %+v", r)
	}
	if r.Recipient != dwtest.Recipient || r.MsgID != "m-never" {
		t.Fatalf("要按主体与消息 ID 导出: %+v", r)
	}

	// 三、落盘成独立的一份 JSONL。
	out := filepath.Join(t.TempDir(), "reconcile.jsonl")
	if err := acceptance.WriteJSONL(out, rows); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), acceptance.ReconcileUndeliveredNeverEnqueued) {
		t.Fatalf("落盘的那一行里应带明确结果: %s", raw)
	}
	t.Logf("第四种情形的导出读数: %s", strings.TrimSpace(string(raw)))
}
