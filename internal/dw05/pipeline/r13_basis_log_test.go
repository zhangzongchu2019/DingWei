package pipeline_test

import (
	"bytes"
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

func dropLocalRow(t *testing.T, f *dwtest.Fixture) {
	t.Helper()
	if _, err := f.Node.Bridge.Exec(context.Background(),
		`DELETE FROM dw05_local_devices`); err != nil {
		t.Fatal(err)
	}
}

func localRows(t *testing.T, f *dwtest.Fixture) int {
	t.Helper()
	ctx := context.Background()
	row, err := f.Node.Bridge.QueryRow(ctx,
		`SELECT count(*) FROM dw05_local_devices`)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := row.Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func receiptRows(t *testing.T, f *dwtest.Fixture, msgID string) int {
	t.Helper()
	ctx := context.Background()
	row, err := f.Node.Bridge.QueryRow(ctx,
		`SELECT count(*) FROM dw05_inbox_receipts WHERE msg_id = ?`, msgID)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := row.Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// abortInsertsOn 给某张表装一个 BEFORE INSERT 触发器，让写入必失败而读取照常。
//
// 🔴 这是「登记失败」与「收件箱回滚」两条对照的注入法：只掐写、不掐读，
// 这样走到的正是事务里那一支，而不是在校验那一步就先散了。
func abortInsertsOn(t *testing.T, f *dwtest.Fixture, table string) {
	t.Helper()
	if _, err := f.Node.Bridge.Exec(context.Background(),
		`CREATE TRIGGER dw05_probe_block_`+table+
			` BEFORE INSERT ON `+table+
			` BEGIN SELECT RAISE(ABORT, 'dw05 probe: insert blocked'); END`); err != nil {
		t.Fatal(err)
	}
}

func receiptWrittenMS(t *testing.T, f *dwtest.Fixture, msgID, device string) int64 {
	t.Helper()
	row, err := f.Node.Bridge.QueryRow(context.Background(), `
        SELECT written_ms FROM dw05_inbox_receipts
         WHERE msg_id = ? AND device_id = ?`, msgID, device)
	if err != nil {
		t.Fatal(err)
	}
	var ms int64
	if err := row.Scan(&ms); err != nil {
		t.Fatal(err)
	}
	return ms
}

// TestR13_LocalBasisIsLogged 核要害：ensureLocalTx 放行之后，**凭什么放行**
// 必须进日志，而且自愈与放行依据是**两条**记录。
func TestR13_LocalBasisIsLogged(t *testing.T) {
	ctx := context.Background()

	t.Run("凭册行放行要写 basis=registry", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		if _, err := f.Node.Bridge.Exec(ctx, `DELETE FROM dw05_inbox_receipts`); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r13b1", []byte("正文"), nil)); err != nil {
			t.Fatal(err)
		}
		// 事件的类型、顺序与次数：依据一条、受理一条，没有自愈。
		recs, err := checkEvents(buf.String(), pipeline.EventLocalBasis, eventAdmit)
		if err != nil {
			t.Fatalf("[DW05-MUT-T-R13L] 目标断言失败: 放行依据没有按「依据一条、"+
				"受理一条」写出来: %v\n全文:\n%s", err, buf.String())
		}
		basis, err := pickRecord(recs, pipeline.EventLocalBasis)
		if err != nil {
			t.Fatalf("目标断言失败: %v", err)
		}
		if basis.fields["basis"] != pipeline.LocalBasisRegistry {
			t.Fatalf("目标断言失败: 册里有这台设备，依据却是 %q:\n%s",
				basis.fields["basis"], basis.raw)
		}
		if basis.fields["phase"] != pipeline.PhaseWriteInbox {
			t.Fatalf("目标断言失败: 阶段应为 %s，实为 %q",
				pipeline.PhaseWriteInbox, basis.fields["phase"])
		}
		if basis.fields["msg_id"] != "m-r13b1" {
			t.Fatalf("目标断言失败: 痕迹没有关联到消息，msg_id=%q", basis.fields["msg_id"])
		}
		if _, has := basis.fields["evidence_ms"]; has {
			t.Fatalf("registry 那一支没有历史证据可言，不该写 evidence_ms:\n%s", basis.raw)
		}
		if basis.fields["device"] != dwtest.DeviceA {
			t.Fatalf("设备要写进那一条: %s", basis.raw)
		}
	})

	t.Run("事务里按历史凭据自愈：自愈与依据各一条", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		// 先留下一条历史凭据，再把册行删掉。
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r13b2a", []byte("更早的一条"), nil)); err != nil {
			t.Fatal(err)
		}
		f.Clock.Advance(time.Millisecond)
		dropLocalRow(t, f)
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r13b2b", []byte("后来的一条"), nil)); err != nil {
			t.Fatal(err)
		}
		// 自愈在前、依据在后，各一条，外加受理那一条。
		recs, err := checkEvents(buf.String(),
			pipeline.EventLocalSelfHeal, pipeline.EventLocalBasis, eventAdmit)
		if err != nil {
			t.Fatalf("[DW05-MUT-T-R13L2] 目标断言失败: 事务里按历史凭据自愈那一路"+
				"没有按「自愈一条、依据一条、受理一条」写出来: %v\n全文:\n%s",
				err, buf.String())
		}
		heal, err := pickRecord(recs, pipeline.EventLocalSelfHeal)
		if err != nil {
			t.Fatalf("目标断言失败: %v", err)
		}
		if heal.fields["phase"] != pipeline.PhaseWriteInbox {
			t.Fatalf("目标断言失败: 自愈发生在写收件箱那一笔里，阶段却是 %q:\n%s",
				heal.fields["phase"], heal.raw)
		}
		if heal.fields["msg_id"] != "m-r13b2b" {
			t.Fatalf("目标断言失败: 自愈痕迹没有关联到消息，msg_id=%q", heal.fields["msg_id"])
		}
		if heal.fields["evidence_ms"] == "0" {
			t.Fatalf("目标断言失败: 没写出被采信的那条证据的时刻:\n%s", heal.raw)
		}
		// 主体一律脱敏：完整 open_id 不进日志。
		if heal.fields["principal"] == dwtest.Recipient {
			t.Fatalf("目标断言失败: 完整主体 ID 进了日志:\n%s", heal.raw)
		}
		basis, err := pickRecord(recs, pipeline.EventLocalBasis)
		if err != nil {
			t.Fatalf("目标断言失败: %v", err)
		}
		if basis.fields["basis"] != pipeline.LocalBasisHistory {
			t.Fatalf("目标断言失败: 册行已删，依据却是 %q:\n%s",
				basis.fields["basis"], basis.raw)
		}
		wantEv := receiptWrittenMS(t, f, "m-r13b2a", dwtest.DeviceA)
		for _, r := range []logRecord{heal, basis} {
			if r.fields["msg_id"] != "m-r13b2b" {
				t.Fatalf("[DW05-MUT-T-R16Em] 目标断言失败: %s 关联的消息是 %q，不是本条",
					r.event, r.fields["msg_id"])
			}
			if r.fields["phase"] != pipeline.PhaseWriteInbox {
				t.Fatalf("[DW05-MUT-T-R16Ep] 目标断言失败: %s 的阶段是 %q，不是 %s",
					r.event, r.fields["phase"], pipeline.PhaseWriteInbox)
			}
			if r.fields["evidence_ms"] != strconv.FormatInt(wantEv, 10) {
				t.Fatalf("[DW05-MUT-T-R16E] 目标断言失败: %s 记的证据时刻是 %q，"+
					"而被采信的那条凭据写于 %d——两条 history 记录都必须指向**同一条**"+
					"确切的证据", r.event, r.fields["evidence_ms"], wantEv)
			}
		}
		// 册行确实被补回去了——痕迹对应的那件事真的发生了。
		if n := localRows(t, f); n != 1 {
			t.Fatalf("目标断言失败: 自愈报了成功，册上却有 %d 行", n)
		}
	})

	t.Run("登记失败：整笔回滚、一条痕迹都不留", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r13b3a", []byte("更早的一条"), nil)); err != nil {
			t.Fatal(err)
		}
		f.Clock.Advance(time.Millisecond)
		dropLocalRow(t, f)
		// 读得到、写不进：自愈那一步必失败。
		abortInsertsOn(t, f, "dw05_local_devices")
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		out, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r13b3b", []byte("后来的一条"), nil))
		if err == nil {
			t.Fatal("前提不成立: 登记写不进去，这一笔应当失败")
		}
		// 受理本身是**更早的一个提交**（AdmitAtomic），它已经成立——
		// 这一条核的是写收件箱那一笔：自愈写不进去，这一笔整个回滚。
		if out.Enqueued {
			t.Fatal("目标断言失败: 自愈写不进去，Enqueued 却是 true")
		}
		if n := localRows(t, f); n != 0 {
			t.Fatalf("目标断言失败: 登记失败，册上却多出了 %d 行", n)
		}
		// 🔴 一条自愈痕迹都不许留：先报后登记时这里会留下一条。
		if terr := noLocalTrace(buf.String()); terr != nil {
			t.Fatalf("[DW05-MUT-T-R14H] 目标断言失败: 登记失败却留下了放行痕迹: %v",
				terr)
		}
		if n := receiptRows(t, f, "m-r13b3b"); n != 0 {
			t.Fatalf("目标断言失败: 整笔回滚了，却留下 %d 条收件箱凭据", n)
		}
	})

	t.Run("收件箱回滚：一条痕迹都不留", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		// 册行在、历史也在，归属这一关过得去；让写收件箱那一步失败。
		abortInsertsOn(t, f, "dw05_inbox")
		var buf bytes.Buffer
		f.Node.LogSink = &buf
		out, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r13b4", []byte("正文"), nil))
		if err == nil {
			t.Fatal("前提不成立: 收件箱写不进去，这一笔应当失败")
		}
		if out.Enqueued {
			t.Fatal("目标断言失败: 收件箱回滚了，Enqueued 却是 true")
		}
		if terr := noLocalTrace(buf.String()); terr != nil {
			t.Fatalf("[DW05-MUT-T-R14B] 目标断言失败: 收件箱回滚却留下了放行痕迹: %v",
				terr)
		}
		if n := receiptRows(t, f, "m-r13b4"); n != 0 {
			t.Fatalf("目标断言失败: 回滚了却留下 %d 条收件箱凭据", n)
		}
	})
}
