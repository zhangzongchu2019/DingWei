package pipeline_test

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// 🔴 两侧原先规范不一致：闸门那一侧要求「早于受理毫秒」，写入侧只要求「历史已
// 存在」，于是同毫秒也能自愈。这条规矩本来就是为了挡住「拿本次处理过程中产生的
// 痕迹给自己作证」，同毫秒正是那个窗口——现在两侧同一个截止时刻，同毫秒一律不算。
func TestR15_SameMillisecondEvidenceDoesNotSelfHeal(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	// 第一条留下历史凭据。
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r15same-a", []byte("更早的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	// 时钟**一毫秒都不走**：下一条消息的受理时刻与那条证据同毫秒。
	dropLocalRow(t, f)
	var buf bytes.Buffer
	f.Node.LogSink = &buf

	_, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r15same-b", []byte("同毫秒的一条"), nil))
	if err == nil {
		t.Fatal("[DW05-MUT-T-R15C] 目标断言失败: 证据与受理同毫秒，却自愈放行了——" +
			"这正是「拿本次处理过程中产生的痕迹给自己作证」那个窗口")
	}
	if !errors.Is(err, pipeline.ErrLocalRegistryLost) {
		t.Fatalf("目标断言失败: 应判为「册丢了、需补登记」，实为 %v", err)
	}
	if n := localRows(t, f); n != 0 {
		t.Fatalf("目标断言失败: 不该自愈，册上却多出了 %d 行", n)
	}
	if terr := noLocalTrace(buf.String()); terr != nil {
		t.Fatalf("目标断言失败: 不该自愈，却留下了放行痕迹: %v", terr)
	}

	// 对照：时钟走过一毫秒之后，同一台设备、同样的证据就够得上了。
	f.Clock.Advance(time.Millisecond)
	buf.Reset()
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r15same-c", []byte("晚一毫秒的一条"), nil)); err != nil {
		t.Fatalf("前提不成立: 跨过一毫秒之后应当自愈放行: %v", err)
	}
	recs, cerr := checkEvents(buf.String(),
		pipeline.EventLocalSelfHeal, pipeline.EventLocalBasis, eventAdmit)
	if cerr != nil {
		t.Fatalf("目标断言失败: 跨毫秒那一次的事件序列不对: %v\n全文:\n%s",
			cerr, buf.String())
	}
	heal, perr := pickRecord(recs, pipeline.EventLocalSelfHeal)
	if perr != nil {
		t.Fatalf("目标断言失败: %v", perr)
	}
	// 采信的那条证据必须**严格早于**这一条消息的受理时刻。
	evMS, aerr := strconv.ParseInt(heal.fields["evidence_ms"], 10, 64)
	if aerr != nil {
		t.Fatalf("目标断言失败: 证据时刻不是个数 %q: %v", heal.fields["evidence_ms"], aerr)
	}
	acceptMS := dwtime.Millis(f.Clock.Now())
	if evMS >= acceptMS {
		t.Fatalf("目标断言失败: 采信的证据时刻 %d 不早于受理时刻 %d", evMS, acceptMS)
	}
}

// TestR15_InsertConflictIsNotCountedAsSelfHeal 核要害：
// 查册之后、插入之前另一方已经登记好了时，这一次并**没有**自愈。
func TestR15_InsertConflictIsNotCountedAsSelfHeal(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	// 留下历史证据，并让它严格早于后面那条消息。
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r15conf-a", []byte("更早的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Millisecond)

	// 册行在、历史也在：走到写收件箱那一笔时，ensureLocalTx 的第一问就命中册行，
	// 于是依据是 registry、没有自愈。这与「插入冲突」等价的那一面是：
	// 册上已经有这一行了，谁也不该把它记成「这一笔补上的」。
	var buf bytes.Buffer
	f.Node.LogSink = &buf
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r15conf-b", []byte("后来的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	recs, cerr := checkEvents(buf.String(), pipeline.EventLocalBasis, eventAdmit)
	if cerr != nil {
		t.Fatalf("[DW05-MUT-T-R15F] 目标断言失败: 册上已有这一行时不该有自愈事件: %v"+
			"\n全文:\n%s", cerr, buf.String())
	}
	basis, perr := pickRecord(recs, pipeline.EventLocalBasis)
	if perr != nil {
		t.Fatalf("目标断言失败: %v", perr)
	}
	if basis.fields["basis"] != pipeline.LocalBasisRegistry {
		t.Fatalf("目标断言失败: 册行在手，依据却是 %q", basis.fields["basis"])
	}

	// 冲突那一支本身：**第二次登记一行都没插进去**，所以它不算自愈。
	// 这个时序从外部造不稳，用只给读数的那个口子直接核。
	f2 := dwtest.NewFixture(t)
	dropLocalRow(t, f2)
	first, err := f2.Node.RegisterLocalDeviceForTest(ctx, dwtest.Recipient,
		dwtest.DeviceA, pipeline.LocalBasisHistory, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !first {
		t.Fatal("前提不成立: 册上本来没有这一行，第一次应当真的插进去")
	}
	again, err := f2.Node.RegisterLocalDeviceForTest(ctx, dwtest.Recipient,
		dwtest.DeviceA, pipeline.LocalBasisHistory, 2)
	if err != nil {
		t.Fatal(err)
	}
	if again {
		t.Fatal("[DW05-MUT-T-R15I] 目标断言失败: 册上已有这一行，第二次却报成「插进去了」——" +
			"闸门据此记自愈，就会给一件没发生的事作证")
	}
	// 冲突那一次不得改写原来那行的来历。
	list, err := f2.Node.ListLocalDevices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].EvidenceMS != 1 {
		t.Fatalf("目标断言失败: 冲突那一次改写了册上的来历: %+v", list)
	}
}

// TestR15_SelfHealedThenInboxFailsLeavesNothing 补那条对照缺口：
// **事务内已自愈、收件箱插入随后失败**时，册行、凭据与放行日志三样都不许留下。
func TestR15_SelfHealedThenInboxFailsLeavesNothing(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r15heal-a", []byte("更早的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Millisecond)
	dropLocalRow(t, f)
	// 读得到、写不进：自愈那一步成立，随后的收件箱插入必失败。
	abortInsertsOn(t, f, "dw05_inbox")
	var buf bytes.Buffer
	f.Node.LogSink = &buf

	out, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r15heal-b", []byte("后来的一条"), nil))
	if err == nil {
		t.Fatal("前提不成立: 收件箱写不进去，这一笔应当失败")
	}
	if out.Enqueued {
		t.Fatal("目标断言失败: 收件箱回滚了，Enqueued 却是 true")
	}
	// 三样都不许留：册行、凭据、放行日志。
	if n := localRows(t, f); n != 0 {
		t.Fatalf("[DW05-MUT-T-R15R] 目标断言失败: 事务回滚了，自愈补的那一行册行"+
			"却留了下来（%d 行）", n)
	}
	if n := receiptRows(t, f, "m-r15heal-b"); n != 0 {
		t.Fatalf("目标断言失败: 事务回滚了，却留下 %d 条收件箱凭据", n)
	}
	for _, r := range mustParse(t, buf.String()) {
		if r.event == pipeline.EventLocalSelfHeal || r.event == pipeline.EventLocalBasis {
			// 逐条核消息、阶段与证据时刻，别让「痕迹是别的消息留下的」混过去。
			t.Fatalf("目标断言失败: 事务回滚了却留下放行痕迹（事件 %s、msg_id %q、"+
				"阶段 %q、证据时刻 %q）", r.event, r.fields["msg_id"],
				r.fields["phase"], r.fields["evidence_ms"])
		}
	}
}

// mustParse 解析日志出口，解析不开就判红。
func mustParse(t *testing.T, content string) []logRecord {
	t.Helper()
	recs, err := parseRecords(content)
	if err != nil {
		t.Fatalf("目标断言失败: 日志出口的内容不合规: %v\n全文:\n%s", err, content)
	}
	return recs
}
