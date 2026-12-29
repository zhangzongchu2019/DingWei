package pipeline_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// competitorRegistersFirst 装一个 BEFORE INSERT 触发器：本次插入之前，
// 先替「竞争方」把同一行写进去。于是本次 INSERT 撞上 DO NOTHING、零行受影响，
// 而册上**确实有**那一行了。
func competitorRegistersFirst(t *testing.T, f *dwtest.Fixture) {
	t.Helper()
	if _, err := f.Node.Bridge.Exec(context.Background(), `
        CREATE TRIGGER dw05_probe_competitor
        BEFORE INSERT ON dw05_local_devices
        BEGIN
            INSERT INTO dw05_local_devices(machine_id, principal, device_id,
                basis, evidence_ms, registered_ms)
            VALUES (NEW.machine_id, NEW.principal, NEW.device_id,
                'registry', 0, 1);
        END`); err != nil {
		t.Fatal(err)
	}
}

// insertSilentlyIgnored 装一个 BEFORE INSERT 触发器，用 RAISE(IGNORE) 把这一行
// **悄悄吞掉**：零行受影响，而且册上仍然没有那一行。
func insertSilentlyIgnored(t *testing.T, f *dwtest.Fixture) {
	t.Helper()
	if _, err := f.Node.Bridge.Exec(context.Background(), `
        CREATE TRIGGER dw05_probe_swallow
        BEFORE INSERT ON dw05_local_devices
        BEGIN
            SELECT RAISE(IGNORE);
        END`); err != nil {
		t.Fatal(err)
	}
}

// historyEvidence 摆出「册丢了、但有严格早于下一条消息的历史证据」这个局面。
func historyEvidence(t *testing.T, f *dwtest.Fixture, firstID string) {
	t.Helper()
	ctx := context.Background()
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, firstID, []byte("更早的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Millisecond)
	dropLocalRow(t, f)
}

// TestR16_GateConsumesInsertConflict 核第一组：**闸门**那一侧的冲突消费。
// 竞争方先登记之后，这一次零插入——闸门不得记自愈。
func TestR16_GateConsumesInsertConflict(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	sink := newCountingLookupSink()
	f.Node.AgentSink = sink
	historyEvidence(t, f, "m-r16gate-a")
	// 第二条只入账本与队列，交接留给对账，闸门才会走到。
	accept8(t, f, "m-r16gate-b")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r16gate-b",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	competitorRegistersFirst(t, f)

	var buf bytes.Buffer
	f.Node.LogSink = &buf
	callsBefore := sink.calls() // 第一条消息自己也投过一次，这里只数这一次的增量
	res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-r16gate-b")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != ledger.OutcomeHandedOnExistingQueue {
		t.Fatalf("[DW05-MUT-T-R18G] 目标断言失败: 冲突之后重读到有效册行，应当照常"+
			"按原队列交接（%s），实为 %q", ledger.OutcomeHandedOnExistingQueue, res.Outcome)
	}
	if res.Segment.State != ledger.Given {
		t.Fatalf("[DW05-MUT-T-R18Gs] 目标断言失败: 交接之后三段应为 given，实为 %s",
			res.Segment.State)
	}
	// 回执要真的写出来，而且落在那台设备与那个 agent 上。
	rec, rerr := f.Node.Ledger.HandoffReceiptOf(ctx, dwtest.Recipient, "m-r16gate-b")
	if rerr != nil {
		t.Fatalf("[DW05-MUT-T-R18Gr] 目标断言失败: 没有最终交接回执: %v", rerr)
	}
	if rec.DeviceID != dwtest.DeviceA || rec.AgentID != dwtest.BotOne {
		t.Fatalf("目标断言失败: 回执落错了设备或 agent: %+v", rec)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-r16gate-b"); n != 1 {
		t.Fatalf("目标断言失败: 最终交接回执应当恰好一份，实为 %d", n)
	}
	// 投递面也要真的投过那一次，而且是那台设备。
	if got := sink.deviceOf("m-r16gate-b"); got != dwtest.DeviceA {
		t.Fatalf("目标断言失败: 实际投出去的设备是 %q", got)
	}
	if got := sink.calls() - callsBefore; got != 1 {
		t.Fatalf("目标断言失败: 这一次对账应当恰好投一次，实为 %d 次", got)
	}
	// 🔴 零条自愈：这一次并没有补上任何东西。
	if _, err := checkEvents(buf.String()); err != nil {
		t.Fatalf("[DW05-MUT-T-R16G] 目标断言失败: 竞争方先登记、本次零插入，"+
			"闸门却留下了痕迹: %v\n全文:\n%s", err, buf.String())
	}
	// 册上就那一行，而且是竞争方那一条的来历。
	list, err := f.Node.ListLocalDevices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Basis != pipeline.LocalBasisRegistry {
		t.Fatalf("目标断言失败: 册上应恰好是竞争方写的那一行: %+v", list)
	}
}

// TestR16_WriteSideConsumesInsertConflict 核第二组：**写入侧**的冲突消费。
// 竞争方先登记之后，写收件箱那一笔只记 registry 与 admit，没有自愈。
func TestR16_WriteSideConsumesInsertConflict(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	historyEvidence(t, f, "m-r16write-a")
	competitorRegistersFirst(t, f)

	var buf bytes.Buffer
	f.Node.LogSink = &buf
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r16write-b", []byte("后来的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	recs, err := checkEvents(buf.String(), pipeline.EventLocalBasis, eventAdmit)
	if err != nil {
		t.Fatalf("[DW05-MUT-T-R16W] 目标断言失败: 竞争方先登记、本次零插入，"+
			"写入侧应当只记「依据一条、受理一条」: %v\n全文:\n%s", err, buf.String())
	}
	basis, perr := pickRecord(recs, pipeline.EventLocalBasis)
	if perr != nil {
		t.Fatalf("目标断言失败: %v", perr)
	}
	if basis.fields["basis"] != pipeline.LocalBasisRegistry {
		t.Fatalf("[DW05-MUT-T-R16Wb] 目标断言失败: 冲突之后要重读归属、按册行放行，"+
			"依据却是 %q", basis.fields["basis"])
	}
}

// TestR16_ZeroInsertWithoutRowIsRefusedOnBothSides 核第三组：
// 零插入**而且册上仍然没有那一行**时，两侧都必须拒。
func TestR16_ZeroInsertWithoutRowIsRefusedOnBothSides(t *testing.T) {
	ctx := context.Background()

	t.Run("写入侧", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		historyEvidence(t, f, "m-r16zero-a")
		insertSilentlyIgnored(t, f)
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r16zero-b", []byte("后来的一条"), nil)); err == nil {
			t.Fatal("[DW05-MUT-T-R16Z] 目标断言失败: 零插入且册上没有那一行，" +
				"写入侧却放行了")
		}
		if n := localRows(t, f); n != 0 {
			t.Fatalf("前提不成立: 这一路册上不该有行，实为 %d", n)
		}
		if terr := noLocalTrace(buf.String()); terr != nil {
			t.Fatalf("目标断言失败: 拒了却留下放行痕迹: %v", terr)
		}
	})

	t.Run("闸门侧", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		botRoute(t, f)
		f.Node.AgentSink = newCountingLookupSink()
		historyEvidence(t, f, "m-r16zerog-a")
		accept8(t, f, "m-r16zerog-b")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r16zerog-b",
			dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		insertSilentlyIgnored(t, f)
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-r16zerog-b")
		if err != nil {
			t.Fatal(err)
		}
		if res.Outcome != "handoff_not_permitted" {
			t.Fatalf("[DW05-MUT-T-R16Zb] 目标断言失败: 零插入且册上没有那一行，"+
				"闸门却放行了（结果 %q）", res.Outcome)
		}
		if terr := noLocalTrace(buf.String()); terr != nil {
			t.Fatalf("目标断言失败: 拒了却留下放行痕迹: %v", terr)
		}
	})
}

// TestR16_GateRejectsSameMillisecondEvidence 核闸门那一侧的同毫秒比较。
func TestR16_GateRejectsSameMillisecondEvidence(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	f.Node.AgentSink = newCountingLookupSink()
	// 第一条留下凭据；时钟**一毫秒都不走**。
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r16same-a", []byte("更早的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	accept8(t, f, "m-r16same-b")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r16same-b",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	dropLocalRow(t, f)

	var buf bytes.Buffer
	f.Node.LogSink = &buf
	res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-r16same-b")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != "handoff_not_permitted" {
		t.Fatalf("[DW05-MUT-T-R16S] 目标断言失败: 证据与受理同毫秒，闸门却放行了"+
			"（结果 %q）——同毫秒正是「拿本次处理过程中产生的痕迹给自己作证」那个窗口",
			res.Outcome)
	}
	if n := localRows(t, f); n != 0 {
		t.Fatalf("目标断言失败: 不该自愈，册上却多出了 %d 行", n)
	}
	if terr := noLocalTrace(buf.String()); terr != nil {
		t.Fatalf("目标断言失败: 不该自愈，却留下了放行痕迹: %v", terr)
	}
}
