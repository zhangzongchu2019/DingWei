package pipeline_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// TestR14_SelfHealIsReportedOnlyAfterRegistration 核闸门那一支的次序。
func TestR14_SelfHealIsReportedOnlyAfterRegistration(t *testing.T) {
	ctx := context.Background()

	// prepare 把局面摆成「册丢了、但有早于本条消息的历史凭据」，并回出待对账的消息号。
	prepare := func(t *testing.T, f *dwtest.Fixture) string {
		t.Helper()
		botRoute(t, f)
		f.Node.AgentSink = newCountingLookupSink()
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r14heal-a", []byte("更早的一条"), nil)); err != nil {
			t.Fatal(err)
		}
		// 🔴 要真的跨过一毫秒：闸门只认**早于本条消息受理时刻**的证据，
		// 同一毫秒内的凭据不算数。
		f.Clock.Advance(time.Second)
		// 第二条只入账本与队列、不投：把交接留给对账，闸门才会走到。
		const msgID = "m-r14heal-b"
		accept8(t, f, msgID)
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, msgID,
			dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		// 册行删掉：闸门这一侧就得靠历史证据自愈。
		dropLocalRow(t, f)
		return msgID
	}

	t.Run("登记成功：恰好一条自愈、阶段是闸门", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		msgID := prepare(t, f)
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		if _, err := f.Node.Reconcile(ctx, dwtest.Recipient, msgID); err != nil {
			t.Fatal(err)
		}
		recs, err := checkEvents(buf.String(), pipeline.EventLocalSelfHeal)
		if err != nil {
			t.Fatalf("[DW05-MUT-T-R14G] 目标断言失败: 闸门自愈这一路的事件序列应当"+
				"恰好是「自愈一条」: %v\n全文:\n%s", err, buf.String())
		}
		heal, err := pickRecord(recs, pipeline.EventLocalSelfHeal)
		if err != nil {
			t.Fatalf("目标断言失败: %v", err)
		}
		if heal.fields["phase"] != pipeline.PhaseHandoffGate {
			t.Fatalf("目标断言失败: 阶段应为 %s，实为 %q",
				pipeline.PhaseHandoffGate, heal.fields["phase"])
		}
		if heal.fields["msg_id"] != msgID {
			t.Fatalf("目标断言失败: 自愈痕迹没有关联到消息，msg_id=%q", heal.fields["msg_id"])
		}
		if n := localRows(t, f); n != 1 {
			t.Fatalf("目标断言失败: 报了自愈，册上却有 %d 行", n)
		}
	})

	t.Run("登记失败：一条自愈都不许留", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		msgID := prepare(t, f)
		// 读得到、写不进：闸门那一步的登记必失败。
		abortInsertsOn(t, f, "dw05_local_devices")
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		if _, err := f.Node.Reconcile(ctx, dwtest.Recipient, msgID); err == nil {
			t.Fatal("前提不成立: 登记写不进去，这一次对账应当报错")
		}
		// 失败这一路：**一个放行事件都不许有**，整串事件序列必须是空的。
		if _, cerr := checkEvents(buf.String()); cerr != nil {
			t.Fatalf("[DW05-MUT-T-R13R] 目标断言失败: 登记失败这一路出口上不该有"+
				"任何事件: %v\n全文:\n%s", cerr, buf.String())
		}
		if terr := noLocalTrace(buf.String()); terr != nil {
			t.Fatalf("目标断言失败: 登记失败却留下了自愈痕迹: %v", terr)
		}
		if n := localRows(t, f); n != 0 {
			t.Fatalf("目标断言失败: 登记失败，册上却多出了 %d 行", n)
		}
	})
}
