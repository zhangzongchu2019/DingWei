package ledger_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/derived"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// accept 受理一条消息并返回它的 ID。
func accept(t *testing.T, f *dwtest.Fixture, msgID, digest, inReplyTo string) {
	t.Helper()
	if _, err := f.Node.Ledger.Accept(context.Background(), ledger.Message{
		MessageID: msgID, Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: digest, InReplyTo: inReplyTo,
	}); err != nil {
		t.Fatalf("受理 %s: %v", msgID, err)
	}
}

func mustState(t *testing.T, f *dwtest.Fixture, msgID string) ledger.State {
	t.Helper()
	s, err := f.Node.Ledger.State(context.Background(), dwtest.Recipient, msgID)
	if err != nil {
		t.Fatalf("取状态 %s: %v", msgID, err)
	}
	return s
}

// —— DW05-DL-001 责任止于 given，ACK 即 given ——

// TestDL001_S01_S02_AckIsGivenWriteIsOnlyStored 核 S01 与 S02：
// 写入目标机只到 stored；交给 agent 并登记交接凭据之后才是 given。
func TestDL001_S01_S02_AckIsGivenWriteIsOnlyStored(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")

	if got := mustState(t, f, "m-1"); got != ledger.Accepted {
		t.Fatalf("受理后应为 %s，实为 %s", ledger.Accepted, got)
	}

	rec, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatalf("入队: %v", err)
	}
	// S02：写入目标机不等于 given。
	if got := mustState(t, f, "m-1"); got != ledger.Stored {
		t.Fatalf("[DW05-MUT-T-25a] 入队后应为 %s，实为 %s（写入目标机被误判为 given）", ledger.Stored, got)
	}
	// DW05-DL-003-S01：入队凭据只表示已入队。
	if !rec.OnlyMeansEnqueued {
		t.Fatal("入队凭据必须明确标记它只表示已入队")
	}

	// S01：交接之后才是 given。
	if _, existed, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil || existed {
		t.Fatalf("首次交接: err=%v existed=%v", err, existed)
	}
	if got := mustState(t, f, "m-1"); got != ledger.Given {
		t.Fatalf("交接后应为 %s，实为 %s", ledger.Given, got)
	}
}

// TestDL001_S03_AnsweredIsDerivedOnly 核 S03：answered 只是派生视图，
// 原消息的可见状态仍停在 given，不新增状态值。
func TestDL001_S03_AnsweredIsDerivedOnly(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatalf("入队: %v", err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatalf("交接: %v", err)
	}

	view := derived.New(f.Node.Hub)
	answered, err := view.Answered(ctx, "m-1")
	if err != nil {
		t.Fatalf("查派生视图: %v", err)
	}
	if answered {
		t.Fatal("还没有回信，answered 不该成立")
	}

	// 一条带 in_reply_to 的普通消息。
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-2", Sender: dwtest.Recipient, Recipient: dwtest.Sender,
		ContentDigest: "d-2", InReplyTo: "m-1",
	}); err != nil {
		t.Fatalf("受理回信: %v", err)
	}
	answered, err = view.Answered(ctx, "m-1")
	if err != nil {
		t.Fatalf("查派生视图: %v", err)
	}
	if !answered {
		t.Fatal("有回信引用原消息 ID 时 answered 必须成立")
	}
	if got := mustState(t, f, "m-1"); got != ledger.Given {
		t.Fatalf("原消息应仍停在 %s，实为 %s", ledger.Given, got)
	}
	for _, s := range ledger.AllStates() {
		if string(s) == "answered" {
			t.Fatal("[DW05-MUT-T-26] 状态集合里不得出现 answered")
		}
	}
}

// TestDL001_S08_ThreeSegmentsOverAllDevices 核 S08：三段只看两件事实，
// 范围取该收件主体名下的全体设备。
func TestDL001_S08_ThreeSegmentsOverAllDevices(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")

	// 第一段：两者皆无。
	seg, err := f.Node.Ledger.Segment(ctx, dwtest.Recipient, "m-1")
	if err != nil {
		t.Fatalf("重算: %v", err)
	}
	if seg.State != ledger.Accepted || seg.HasHandoffReceipt ||
		len(seg.AvailableEnqueueDevices) != 0 {
		t.Fatalf("第一段读数不对: %+v", seg)
	}
	if seg.ScannedDevices < 2 {
		t.Fatalf("判定范围必须是全体设备，实际只扫了 %d 台", seg.ScannedDevices)
	}

	// 第二段：任一设备有可用入队记录。只入队到乙机，照样是 stored。
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceB); err != nil {
		t.Fatalf("入队乙机: %v", err)
	}
	seg, _ = f.Node.Ledger.Segment(ctx, dwtest.Recipient, "m-1")
	if seg.State != ledger.Stored || len(seg.AvailableEnqueueDevices) != 1 {
		t.Fatalf("第二段读数不对: %+v", seg)
	}

	// 第三段：有最终交接凭据。
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceB, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatalf("交接: %v", err)
	}
	seg, _ = f.Node.Ledger.Segment(ctx, dwtest.Recipient, "m-1")
	if seg.State != ledger.Given || !seg.HasHandoffReceipt {
		t.Fatalf("第三段读数不对: %+v", seg)
	}

	// failed 不是三段的兜底：三段的输入清单里只有两件事实。
	inputs := ledger.DecisionInputs()
	if len(inputs) != 2 {
		t.Fatalf("三段判定的输入清单应恰为两项，实为 %v", inputs)
	}
}

func TestDL001_S08_OnlineStateDoesNotChangeSegment(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatalf("入队: %v", err)
	}
	before := mustState(t, f, "m-1")

	// 🔴 **全体设备**都注销：只注销入队那一台的话，另一台还算在线，
	// 「让在线参与判定」这个变异就咬不到，变异读数会假性为绿。
	// 这一点是本用例被变异测出来的（变异：在重算里把离线设备的可用队列清空）。
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dev); err != nil {
			t.Fatalf("注销 %s: %v", dev, err)
		}
	}
	after := mustState(t, f, "m-1")
	if before != after || after != ledger.Stored {
		t.Fatalf("[DW05-MUT-T-25b] 注销改变了三段归属: %s → %s", before, after)
	}
	// 🔴 注销不使完好的入队记录失效。
	rec, err := f.Node.Ledger.EnqueueReceiptOf(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatalf("取入队凭据: %v", err)
	}
	if rec.Invalidated {
		t.Fatal("注销把完好的入队记录失效了，这与规格直接冲突")
	}
}

// TestDL001_S05_S06_NoBlockingWaitInProtocol 核 S05 与 S06：
// 发送立即返回带 ID 的 accepted；协议层不存在任何「等待对方回复」的调用，
// 看门狗归发送方。
func TestDL001_S05_S06_NoBlockingWaitInProtocol(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)

	// S05：调用立即返回，返回的那一刻状态就是 accepted。
	start := time.Now()
	acceptedAt, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-1", Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "d-1",
	})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if acceptedAt.IsZero() {
		t.Fatal("受理必须回出受理时刻")
	}
	if got := mustState(t, f, "m-1"); got != ledger.Accepted {
		t.Fatalf("发送调用返回时状态就该是 %s，实为 %s", ledger.Accepted, got)
	}
	// 「立即」不是口号：受理路径里一旦掺进等待，这个读数会以秒计。
	if elapsed > 2*time.Second {
		t.Fatalf("受理耗时 %s，疑似掺进了等待", elapsed)
	}

	// S05／S06：接口清单里不存在任何阻塞等待方法。
	// 🔴 这是可被机器检查的反面判据：用反射列出 *Ledger 的全部导出方法，
	// 命中等待类词面即红。靠「我没写」是约束不住后来人的。
	forbidden := []string{"Wait", "Await", "Block", "Poll", "Nudge", "Remind"}
	typ := reflect.TypeOf(f.Node.Ledger)
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		for _, bad := range forbidden {
			if strings.Contains(name, bad) {
				t.Fatalf("[DW05-MUT-T-27] 账本导出了等待／催办类方法 %q（协议层不得有阻塞等待）", name)
			}
		}
	}

	// 回信只是一条带 in_reply_to 的普通消息，没有任何特殊通道。
	if _, err := f.Node.Ledger.Accept(ctx, ledger.Message{
		MessageID: "m-2", Sender: dwtest.Recipient, Recipient: dwtest.Sender,
		ContentDigest: "d-2", InReplyTo: "m-1",
	}); err != nil {
		t.Fatalf("回信应当走普通消息那条路: %v", err)
	}
}

// —— DW05-DL-002 两条时限与回告 ——

// TestDL002_S02_S03_S05_UndeliverableNotice 核 S02 的回告与 S03 的三段判定。
func TestDL002_S02_S03_S05_UndeliverableNotice(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	// 目标人的全部设备都注销。
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dev); err != nil {
			t.Fatalf("注销 %s: %v", dev, err)
		}
	}

	// 不到 60 秒不回告。
	f.Clock.Advance(59 * time.Second)
	if _, ok, err := f.Node.Ledger.UndeliverableNotice(ctx, dwtest.Recipient, "m-1"); err != nil || ok {
		t.Fatalf("59 秒就回告了: ok=%v err=%v", ok, err)
	}
	// 满 60 秒回告。计时起点取 Hub 受理那一刻。
	f.Clock.Advance(1 * time.Second)
	notice, ok, err := f.Node.Ledger.UndeliverableNotice(ctx, dwtest.Recipient, "m-1")
	if err != nil || !ok {
		t.Fatalf("满 60 秒未回告: ok=%v err=%v", ok, err)
	}
	if notice.Text != ledger.UndeliverableNoticeText {
		t.Fatalf("回告文案必须逐字等于规范串\n实为: %q\n应为: %q",
			notice.Text, ledger.UndeliverableNoticeText)
	}
	if notice.State != ledger.Accepted {
		t.Fatalf("回告后消息仍应停在 %s，实为 %s", ledger.Accepted, notice.State)
	}
	if notice.ElapsedMS > ledger.UndeliverableNoticeBudget.Milliseconds()+1000 {
		t.Fatalf("回告耗时 %d ms 超出时限", notice.ElapsedMS)
	}

	// S03：已入队的消息改走 stored，而不是继续回告 accepted。
	// 🔴 入队之前设备得先回来：注销的设备**没有资格接收新入队件**。
	// 注销只是不收新件，它不使已有的完好入队记录失效——两件事分开。
	if err := f.Node.Ledger.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatalf("入队: %v", err)
	}
	if got := mustState(t, f, "m-1"); got != ledger.Stored {
		t.Fatalf("已有可用入队记录时应为 %s，实为 %s", ledger.Stored, got)
	}
	if _, ok, _ := f.Node.Ledger.UndeliverableNotice(ctx, dwtest.Recipient, "m-1"); ok {
		t.Fatal("已入队的消息不该再走「尚未入队」那条回告")
	}
}

// TestDL002_S03_LogoutKeepsGivenAndAllowsOtherDevice 核 S03 新增的两条 AND。
func TestDL002_S03_LogoutKeepsGivenAndAllowsOtherDevice(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)

	// 其一：已经是 given 的消息，注销不改变它。
	accept(t, f, "m-given", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-given", dwtest.DeviceA); err != nil {
		t.Fatalf("入队: %v", err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-given",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatalf("交接: %v", err)
	}
	if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatalf("注销: %v", err)
	}
	if got := mustState(t, f, "m-given"); got != ledger.Given {
		t.Fatalf("注销后已是 given 的消息回退成了 %s", got)
	}

	// 其二：甲机注销不阻止乙机完成那唯一一次交接。
	// 先把甲机登回来——这一段的前提是「甲机**先入队**、随后才注销」。
	if err := f.Node.Ledger.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	accept(t, f, "m-other", "d-2", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-other", dwtest.DeviceA); err != nil {
		t.Fatalf("甲机入队: %v", err)
	}
	if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatalf("甲机注销: %v", err)
	}
	if got := mustState(t, f, "m-other"); got != ledger.Stored {
		t.Fatalf("甲机注销后应仍为 %s（有可用入队记录），实为 %s", ledger.Stored, got)
	}
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-other", dwtest.DeviceB); err != nil {
		t.Fatalf("乙机入队: %v", err)
	}
	if _, existed, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-other",
		dwtest.DeviceB, dwtest.AgentID, "proof-ok"); err != nil || existed {
		t.Fatalf("乙机交接: err=%v existed=%v", err, existed)
	}
	if got := mustState(t, f, "m-other"); got != ledger.Given {
		t.Fatalf("乙机交接成功后应进入 %s，实为 %s", ledger.Given, got)
	}
}

// TestDL002_S04_UnknownOnlyFromUnreachableAuthority 核 S04 与 DL-003-S20：
// 未知态只由权威查询不可达构成，期间保留当前那一段状态、不自动重发。
func TestDL002_S04_UnknownOnlyFromUnreachableAuthority(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatalf("入队: %v", err)
	}

	res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
		ledger.UnreachableAuthority{}, nil, dwtest.ProofSink{}, allowAll{})
	if err != nil {
		t.Fatalf("对账: %v", err)
	}
	if res.Outcome != ledger.OutcomeAuthorityUnreachable || !res.Unknown {
		t.Fatalf("权威不可达时应走结果一并标未知，实为 %+v", res)
	}
	if res.Segment.State != ledger.Stored {
		t.Fatalf("未知态必须保留当前那一段（stored），实为 %s", res.Segment.State)
	}
	unknown, err := f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-1")
	if err != nil || !unknown {
		t.Fatalf("未知标记没落上: unknown=%v err=%v", unknown, err)
	}
	// 未知期间不自动重发：交接凭据条数仍为 0。
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
		t.Fatalf("未知态下不得自动交接，实为 %d 份凭据", n)
	}

	// 「查询可达而确认未交接」不算未知：它是结果三。
	res, err = f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
		ledger.NewLocalAuthority(f.Node.Ledger),
		nil, dwtest.ProofSink{}, allowAll{})
	if err != nil {
		t.Fatalf("恢复后对账: %v", err)
	}
	if res.Unknown {
		t.Fatal("查询可达而确认未交接被错算成了未知")
	}
	if res.Outcome != ledger.OutcomeHandedOnExistingQueue {
		t.Fatalf("原队列完好时应走幂等交接，实为 %s", res.Outcome)
	}
	if res.Segment.State != ledger.Given {
		t.Fatalf("幂等交接后应为 given，实为 %s", res.Segment.State)
	}
	unknown, _ = f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-1")
	if unknown {
		t.Fatal("[DW05-MUT-T-90] 权威恢复后未知标记必须退出（不得把「停在 stored」写成固定出口）")
	}
}

// —— DW05-DL-003 只交一次 ——

// TestDL003_S01_EnqueueReceiptProvesOnlyEnqueued 核 S01。
func TestDL003_S01_EnqueueReceiptProvesOnlyEnqueued(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	rec, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatalf("入队: %v", err)
	}
	if rec.IdemKey != dedup.EnqueueKey(dwtest.Recipient, "m-1", dwtest.DeviceA) {
		t.Fatalf("入队幂等键与按三项复算的不符: %q", rec.IdemKey)
	}
	if rec.EnqueuedAt.IsZero() || rec.DeviceID != dwtest.DeviceA {
		t.Fatalf("入队凭据必须载明入队时刻与设备: %+v", rec)
	}
	if !rec.OnlyMeansEnqueued {
		t.Fatal("入队凭据必须明确标记它只表示已入队")
	}
	if got := mustState(t, f, "m-1"); got != ledger.Stored {
		t.Fatalf("[DW05-MUT-T-79] 只有入队凭据时必须是 %s，实为 %s", ledger.Stored, got)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
		t.Fatalf("只有入队凭据时不得存在交接凭据，实为 %d 份", n)
	}
}

// TestDL003_S02_ReconcileThreeOutcomes 核 S02 的四个 AND 分支。
func TestDL003_S02_ReconcileThreeOutcomes(t *testing.T) {
	ctx := context.Background()

	t.Run("结果一_权威查询不可达", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
			ledger.UnreachableAuthority{}, nil, dwtest.ProofSink{}, allowAll{})
		if err != nil {
			t.Fatal(err)
		}
		if res.Outcome != ledger.OutcomeAuthorityUnreachable {
			t.Fatalf("实为 %s", res.Outcome)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
			t.Fatal("结果一下不得续投、不得补队列、不得改判")
		}
	})

	t.Run("结果二_查到最终交接凭据", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
			t.Fatal(err)
		}
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
			ledger.NewLocalAuthority(f.Node.Ledger),
			nil, dwtest.ProofSink{}, allowAll{})
		if err != nil {
			t.Fatal(err)
		}
		if res.Outcome != ledger.OutcomeHandoffFound || res.Segment.State != ledger.Given {
			t.Fatalf("实为 %+v", res)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
			t.Fatalf("结果二下不得再做任何投递动作，凭据应仍为 1 份，实为 %d", n)
		}
	})

	t.Run("结果三之一_确认未交接且原队列可用", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		// 🔴 对账**之前**的前提：只有入队凭据时这条消息还停在 stored、
		// 一份交接凭据都没有。少了这两句，「入队凭据即判已交」那条变异在本支
		// 咬不到任何东西——它改完之后这一支的结果与计数看起来仍然正常。
		if got := mustState(t, f, "m-1"); got != ledger.Stored {
			t.Fatalf("[DW05-MUT-T-79b] 目标断言失败: 对账之前只有入队凭据，"+
				"状态却已是 %s", got)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
			t.Fatalf("前提不成立: 对账之前就有 %d 份交接凭据", n)
		}
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
			ledger.NewLocalAuthority(f.Node.Ledger),
			nil, dwtest.ProofSink{}, allowAll{})
		if err != nil {
			t.Fatal(err)
		}
		if res.Outcome != ledger.OutcomeHandedOnExistingQueue {
			t.Fatalf("实为 %s", res.Outcome)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
			t.Fatalf("实际交接次数必须恰好为 1，实为 %d", n)
		}
	})

	t.Run("结果三之二_确认未交接且队列已丢", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		first, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
		if err != nil {
			t.Fatal(err)
		}
		probe := ledger.LostQueues{Devices: map[string]bool{dwtest.DeviceA: true}}
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
			ledger.NewLocalAuthority(f.Node.Ledger), probe, dwtest.ProofSink{}, allowAll{})
		invAt, reqAt := -1, -1
		evs, evErr := f.Node.Ledger.Events(ctx, dwtest.Recipient, "m-1")
		if evErr != nil {
			t.Fatal(evErr)
		}
		for i, ev := range evs {
			if ev.Kind == ledger.EventInvalidate && invAt < 0 {
				invAt = i
			}
			if ev.Kind == ledger.EventRequeue && reqAt < 0 {
				reqAt = i
			}
		}
		if reqAt >= 0 && (invAt < 0 || invAt > reqAt) {
			t.Fatalf("补队列之前必须先有一条显式失效（S11 的次序），"+
				"流水里失效在第 %d 位、补件在第 %d 位（本次调用 err=%v）",
				invAt, reqAt, err)
		}
		if invAt < 0 {
			t.Fatalf("[DW05-MUT-T-29] 补队列之前必须先有一条显式失效（S11 的次序），"+
				"流水里压根没有失效事件（本次调用 err=%v）", err)
		}
		if err != nil {
			t.Fatal(err)
		}
		if res.Outcome != ledger.OutcomeRequeuedAfterInvalidation {
			t.Fatalf("实为 %s", res.Outcome)
		}
		if len(res.InvalidatedDevices) != 1 || res.InvalidatedDevices[0] != dwtest.DeviceA {
			t.Fatalf("必须先显式失效旧入队记录，实为 %v", res.InvalidatedDevices)
		}
		if !res.IdemKeyUnchanged {
			t.Fatal("补队列必须按原消息 ID 与原幂等键，键不得变")
		}
		// 🔴 最终行数也要独立核：补完之后恰好一条可用记录，而且它的 attempt
		// 在那条失效记录之后。只核「有没有失效流水」是不够的——把补件实现成
		// 「把失效那条改回可用」时，流水照样有，末态却看不出失效过。
		all, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
		if err != nil {
			t.Fatal(err)
		}
		usable, maxInvalidated := 0, int64(-1)
		for _, r := range all {
			if r.Invalidated {
				if r.Attempt > maxInvalidated {
					maxInvalidated = r.Attempt
				}
				continue
			}
			usable++
		}
		if usable != 1 {
			t.Fatalf("[DW05-MUT-T-29b] 目标断言失败: 补件之后可用记录应恰好一条，"+
				"实为 %d 条: %+v", usable, all)
		}
		if maxInvalidated < 0 {
			t.Fatalf("[DW05-MUT-T-29c] 目标断言失败: 末态里看不出失效过: %+v", all)
		}
		after, err := f.Node.Ledger.EnqueueReceiptOf(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
		if err != nil {
			t.Fatal(err)
		}
		if after.IdemKey != first.IdemKey {
			t.Fatalf("补队列换了幂等键: %q → %q", first.IdemKey, after.IdemKey)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
			t.Fatal("补队列不等于交接")
		}
	})
}

// TestDL003_S03_AckLostThenOtherDeviceHandsOffOnce 核 S03。
func TestDL003_S03_AckLostThenOtherDeviceHandsOffOnce(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 甲机交接并登记凭据，ACK 在回程丢失（我们不去管它）。
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}
	// 换到乙机上线并拉取待办件：对账查到那份凭据，判 given。
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceB); err != nil {
		t.Fatal(err)
	}
	res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-1", dwtest.AgentID,
		ledger.NewLocalAuthority(f.Node.Ledger),
		nil, dwtest.ProofSink{}, allowAll{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != ledger.OutcomeHandoffFound {
		t.Fatalf("实为 %s", res.Outcome)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("实际交接次数必须恰好为 1，实为 %d", n)
	}
}

// TestDL003_S04_S17_S18_S21_IdempotentHandoff 核 S04、S17、S18、S21。
func TestDL003_S04_S17_S18_S21_IdempotentHandoff(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")

	// 两台各自入队、各持一份入队凭据：多机可见性成立，不判冲突（S21）。
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dev); err != nil {
			t.Fatalf("入队 %s: %v", dev, err)
		}
	}
	receipts, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(receipts) != 2 {
		t.Fatalf("两台应各持一份入队凭据，实为 %d 份", len(receipts))
	}
	if got := mustState(t, f, "m-1"); got != ledger.Stored {
		t.Fatalf("两台都该看到 %s，实为 %s", ledger.Stored, got)
	}

	// 两台先后发起交接：恰好一台登记成凭据，另一台拿到已存在的那一份（S04/S18）。
	first, existed1, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok")
	if err != nil || existed1 {
		t.Fatalf("第一次交接: err=%v existed=%v", err, existed1)
	}
	second, existed2, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceB, "agent-2", "proof-ok")
	if err != nil {
		t.Fatalf("[DW05-MUT-T-89] 第二次交接必须返回已存在的那一份，而不是再交一次（实为错误 %v）", err)
	}
	if !existed2 {
		t.Fatal("第二次交接必须返回已存在的那一份，而不是再交一次")
	}
	if second.DeviceID != first.DeviceID || second.AgentID != first.AgentID {
		t.Fatalf("第二次拿到的不是同一份凭据: %+v vs %+v", second, first)
	}
	// S17：全局至多一份，且载明交接时刻、设备与 agent。
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("最终交接凭据必须全局至多一份，实为 %d", n)
	}
	if first.HandedAt.IsZero() || first.DeviceID == "" || first.AgentID == "" {
		t.Fatalf("交接凭据缺项: %+v", first)
	}
}

// TestDL003_S05_SameKeyOtherContentRejected 核 S05，含「同键同摘要重试不被拒」
// 这条正例。
func TestDL003_S05_SameKeyOtherContentRejected(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "d-1"); err != nil {
		t.Fatal(err)
	}
	// 正例：同键同摘要的正常重试不被拒。
	again, err := f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "d-1")
	if err != nil {
		t.Fatalf("同键同摘要的正常重试被拒了: %v", err)
	}
	if again.IdemKey != dedup.EnqueueKey(dwtest.Recipient, "m-1", dwtest.DeviceA) {
		t.Fatalf("重试返回的键不对: %q", again.IdemKey)
	}
	// 负例：同键异内容被拒并回报冲突。
	_, err = f.Node.Ledger.EnqueueWithDigest(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "d-OTHER")
	if !errors.Is(err, store.ErrConflict) {
		t.Fatalf("同键异内容必须回报冲突，实为 %v", err)
	}
	// 不覆盖原件。
	rec, err := f.Node.Ledger.EnqueueReceiptOf(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if rec.ContentDigest != "d-1" {
		t.Fatalf("原件被覆盖了: %q", rec.ContentDigest)
	}
}

// TestDL003_S06_LateAckDoesNotRegress 核 S06：迟到的交接 ACK、迟到的入队上报、
// 迟到的凭据重取都不回退状态、不触发第二次交接。
func TestDL003_S06_LateAckDoesNotRegress(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}

	f.Clock.Advance(2 * time.Hour)
	// 迟到的交接 ACK（＝再发起一次交接）。
	if _, existed, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceB, "agent-2", "proof-ok"); err != nil || !existed {
		t.Fatalf("迟到的交接 ACK: err=%v existed=%v", err, existed)
	}
	// 迟到的入队上报。
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceB); err != nil {
		t.Fatal(err)
	}
	// 迟到的凭据重取。
	if _, err := f.Node.Ledger.HandoffReceiptOf(ctx, dwtest.Recipient, "m-1"); err != nil {
		t.Fatalf("[DW05-MUT-T-81] 迟到的凭据重取之后状态不得回退、凭据不得丢: %v", err)
	}
	if got := mustState(t, f, "m-1"); got != ledger.Given {
		t.Fatalf("状态回退到了 %s", got)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("触发了第二次交接，凭据 %d 份", n)
	}
}

// TestDL003_S07_RedeliverNotResend 核 S07：重新登录后续投原来那一条，
// 消息 ID 与幂等键不变。
func TestDL003_S07_RedeliverNotResend(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dev); err != nil {
			t.Fatal(err)
		}
	}
	if got := mustState(t, f, "m-1"); got != ledger.Accepted {
		t.Fatalf("注销期间尚未入队的消息应停在 %s，实为 %s", ledger.Accepted, got)
	}

	if err := f.Node.Ledger.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	rec, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if rec.MessageID != "m-1" {
		t.Fatalf("续投换了消息 ID: %q", rec.MessageID)
	}
	if rec.IdemKey != dedup.EnqueueKey(dwtest.Recipient, "m-1", dwtest.DeviceA) {
		t.Fatalf("续投换了幂等键: %q", rec.IdemKey)
	}
	receipts, _ := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
	if len(receipts) != 1 {
		t.Fatalf("对端不该收到两条，入队凭据实为 %d 份", len(receipts))
	}
}

// TestDL003_S08_RevokedBindingRecomputesOverAllDevices 核 S08 的三条用例。
//
// 🔴 「撤一台设备的绑定」MUST NOT 直接写成「退到 accepted」。
func TestDL003_S08_RevokedBindingRecomputesOverAllDevices(t *testing.T) {
	ctx := context.Background()

	t.Run("甲机绑定被撤而乙机队列完好_仍是stored", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
			if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dev); err != nil {
				t.Fatal(err)
			}
		}
		if err := f.Node.Bindings.Revoke(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		segs, err := f.Node.Ledger.OnDeviceBindingRevoked(ctx, dwtest.Recipient, dwtest.DeviceA)
		if err != nil {
			t.Fatal(err)
		}
		if segs["m-1"].State != ledger.Stored {
			t.Fatalf("[DW05-MUT-T-82] 乙机队列完好时必须仍是 stored，实为 %s", segs["m-1"].State)
		}
		// 🔴 不得去失效其他设备上完好的记录。
		recB, err := f.Node.Ledger.EnqueueReceiptOf(ctx, dwtest.Recipient, "m-1", dwtest.DeviceB)
		if err != nil {
			t.Fatal(err)
		}
		if recB.Invalidated {
			t.Fatal("撤甲机绑定时把乙机完好的入队记录也失效了")
		}
	})

	t.Run("全部设备队列都失效_才退到accepted", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
			if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dev); err != nil {
				t.Fatal(err)
			}
		}
		for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
			if err := f.Node.Bindings.Revoke(ctx, dwtest.Recipient, dev); err != nil {
				t.Fatal(err)
			}
			if _, err := f.Node.Ledger.OnDeviceBindingRevoked(ctx, dwtest.Recipient, dev); err != nil {
				t.Fatal(err)
			}
		}
		if got := mustState(t, f, "m-1"); got != ledger.Accepted {
			t.Fatalf("全体设备都没有可用队列时才退到 accepted，实为 %s", got)
		}
	})

	t.Run("已有最终交接凭据_保持given", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
			t.Fatal(err)
		}
		if err := f.Node.Bindings.Revoke(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Ledger.OnDeviceBindingRevoked(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		if got := mustState(t, f, "m-1"); got != ledger.Given {
			t.Fatalf("已有交接凭据时必须保持 given，实为 %s", got)
		}
	})
}

// TestDL003_S08_CrossIssuanceWindowRedelivery 核 S08 的前半条：
// token 轮换、续期或重新发证都不改变消息 ID 与幂等键。
func TestDL003_S08_CrossIssuanceWindowRedelivery(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	before, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	// 重新发证：同一设备换了代际与有效期（公钥照旧，模拟续期）。
	devices, err := f.Node.Bindings.Devices(ctx, dwtest.Recipient)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range devices {
		if d.DeviceID != dwtest.DeviceA {
			continue
		}
		d.AuthGeneration = 2
		d.ExpiresAtMS = dwtime(f, 30*24*time.Hour)
		if err := f.Node.Bindings.Upsert(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	after, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if after.MessageID != before.MessageID || after.IdemKey != before.IdemKey {
		t.Fatalf("跨发证窗口续投换了编号: %+v → %+v", before, after)
	}
}

func dwtime(f *dwtest.Fixture, d time.Duration) int64 {
	return f.Clock.Now().Add(d).UnixMilli()
}

// TestDL003_S10_ClockJumpDoesNotAffectExactlyOnce 核 S10。
func TestDL003_S10_ClockJumpDoesNotAffectExactlyOnce(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	first, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}

	for _, jump := range []time.Duration{-72 * time.Hour, 240 * time.Hour} {
		f.Clock.Advance(jump)
		again, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
		if err != nil {
			t.Fatalf("时钟跳 %s 后入队: %v", jump, err)
		}
		if again.IdemKey != first.IdemKey {
			t.Fatalf("时钟跳变改变了幂等键: %q → %q", first.IdemKey, again.IdemKey)
		}
		if _, existed, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil || !existed {
			t.Fatalf("时钟跳 %s 后交接不幂等: err=%v existed=%v", jump, err, existed)
		}
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("实际交接次数必须仍恰好为 1，实为 %d", n)
	}
}

// TestDL003_S11_InvalidateThenRequeue 核 S11 的两步次序。
func TestDL003_S11_InvalidateThenRequeue(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	first, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}

	// 第一步：显式失效。失效之后它不得再把状态撑在 stored。
	seg, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, "queue-lost")
	if err != nil {
		t.Fatal(err)
	}
	if seg.State != ledger.Accepted {
		t.Fatalf("失效之后应按全体设备重算为 accepted，实为 %s", seg.State)
	}
	if len(seg.AvailableEnqueueDevices) != 0 {
		t.Fatalf("失效的记录仍被算作可用: %v", seg.AvailableEnqueueDevices)
	}

	// 第二步：按原消息 ID 与原幂等键补一次队列。
	after, seg2, err := f.Node.Ledger.Requeue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if after.IdemKey != first.IdemKey {
		t.Fatalf("补队列换了幂等键: %q → %q", first.IdemKey, after.IdemKey)
	}
	if seg2.State != ledger.Stored {
		t.Fatalf("补完队列应回到 stored，实为 %s", seg2.State)
	}
	// 不得留下两份可用入队记录。
	receipts, _ := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
	avail := 0
	for _, r := range receipts {
		if !r.Invalidated {
			avail++
		}
	}
	if avail != 1 {
		t.Fatalf("补完队列后可用入队记录应恰为 1 份，实为 %d", avail)
	}

	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("补完之后实际交接次数必须仍恰好为 1，实为 %d", n)
	}
}

// TestDL003_S19_RecoverableAck 核 S19：凭据重取即视为该次交接的 ACK，
// 重取不触发第二次交接，也不要求重新投递。
func TestDL003_S19_RecoverableAck(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	orig, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok")
	if err != nil {
		t.Fatal(err)
	}

	// ACK 丢了，设备重连后按同键重取。
	got, err := f.Node.Ledger.HandoffReceiptOf(ctx, dwtest.Recipient, "m-1")
	if err != nil {
		t.Fatalf("凭据重取失败: %v", err)
	}
	if got.AgentID != orig.AgentID || got.DeviceID != orig.DeviceID {
		t.Fatalf("重取到的不是同一份凭据: %+v vs %+v", got, orig)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("重取触发了第二次交接，凭据 %d 份", n)
	}
	// 🔴 ACK 丢失本身不被标成未知。
	unknown, _ := f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-1")
	if unknown {
		t.Fatal("单纯的 ACK 丢失被标成了未知，那一路应归凭据重取")
	}
	if got := mustState(t, f, "m-1"); got != ledger.Given {
		t.Fatalf("重取之后应是 given，实为 %s", got)
	}
}

// TestDL003_S22_OneLoggedOutOneOnline 核 S22。
func TestDL003_S22_OneLoggedOutOneOnline(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 甲机入队凭据保留且不被当作已交接。
	rec, err := f.Node.Ledger.EnqueueReceiptOf(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Invalidated || !rec.OnlyMeansEnqueued {
		t.Fatalf("注销机的入队凭据被改动了: %+v", rec)
	}
	if got := mustState(t, f, "m-1"); got != ledger.Stored {
		t.Fatalf("交接之前对发送方应显示 %s，实为 %s", ledger.Stored, got)
	}

	// 乙机仍可完成那唯一一次交接。
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceB); err != nil {
		t.Fatal(err)
	}
	if _, existed, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceB, dwtest.AgentID, "proof-ok"); err != nil || existed {
		t.Fatalf("乙机交接: err=%v existed=%v", err, existed)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("实际交接次数必须恰好为 1，实为 %d", n)
	}
	if got := mustState(t, f, "m-1"); got != ledger.Given {
		t.Fatalf("交接之后应为 given，实为 %s", got)
	}
}

func TestDL003_S30_DedupOrderIndependent(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")

	// 乱序重复投递两次：先乙机、再甲机、再乙机。
	order := []string{dwtest.DeviceB, dwtest.DeviceA, dwtest.DeviceB}
	keys := map[string]string{}
	for _, dev := range order {
		rec, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dev)
		if err != nil {
			t.Fatalf("入队 %s: %v", dev, err)
		}
		if prev, ok := keys[dev]; ok && prev != rec.IdemKey {
			t.Fatalf("同一设备两次入队算出了不同的键: %q vs %q", prev, rec.IdemKey)
		}
		keys[dev] = rec.IdemKey
	}
	receipts, _ := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-1")
	if len(receipts) != 2 {
		t.Fatalf("两台设备应恰好各一份入队凭据，实为 %d 份", len(receipts))
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceB, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("乱序重复投递后只该交接一次，实为 %d", n)
	}
}

// TestFailedIsNotTheFallback 核 DW05-DL-001-S08 末句：failed 只给被明确判定
// 失败的消息，不是三段的兜底。
func TestFailedIsNotTheFallback(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if err := f.Node.Ledger.Fail(ctx, "m-1", ""); err == nil {
		t.Fatal("failed 必须带明确原因，空原因应被拒")
	}
	if err := f.Node.Ledger.Fail(ctx, "m-1", "recipient-unknown"); err != nil {
		t.Fatal(err)
	}
	if got := mustState(t, f, "m-1"); got != ledger.Failed {
		t.Fatalf("明确判定失败后应为 %s，实为 %s", ledger.Failed, got)
	}
}
