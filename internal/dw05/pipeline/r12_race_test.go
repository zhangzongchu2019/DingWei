package pipeline_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

func TestR12_TransientCheckFailureLeavesNoReceipt(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	var buf bytes.Buffer
	f.Node.LogSink = &buf
	const foreign = "dev-on-another-machine"
	if err := f.Node.Bindings.Upsert(ctx, deviceBindingLike(t, f, foreign)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Bridge.Exec(ctx,
		`DROP TABLE dw05_local_devices`); err != nil {
		t.Fatal(err)
	}

	_, err := f.Node.Admit(ctx, foreign,
		f.SignedMessage(t, "m-r12race", []byte("正文"), nil))
	if err == nil {
		t.Fatal("前提不成立: 这一次应当失败")
	}
	// 把表建回来，才查得了 receipt。
	if _, err := f.Node.Bridge.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS dw05_local_devices (
            machine_id TEXT NOT NULL, principal TEXT NOT NULL,
            device_id TEXT NOT NULL,
            PRIMARY KEY (machine_id, principal, device_id))`); err != nil {
		t.Fatal(err)
	}
	row, qerr := f.Node.Bridge.QueryRow(ctx, `
        SELECT count(*) FROM dw05_inbox_receipts WHERE device_id = ?`, foreign)
	if qerr != nil {
		t.Fatal(qerr)
	}
	var n int
	if serr := row.Scan(&n); serr != nil {
		t.Fatal(serr)
	}
	if n != 0 {
		t.Fatalf("目标断言失败: 校验瞬断时仍替别机的设备写了 %d 条 receipt——"+
			"那条凭据从下一条消息起就是合法的历史证据", n)
	}
	// 🔴 校验被跳过要留痕。
	if !strings.Contains(buf.String(), "归属校验被跳过") {
		t.Fatalf("目标断言失败: 校验被跳过却没有留痕: %s", buf.String())
	}
}

func TestR12_NextMessageIsNotSelfHealedByADirtyReceipt(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	sink := newCountingLookupSink()
	f.Node.AgentSink = sink
	const foreign = "dev-on-another-machine"
	if err := f.Node.Bindings.Upsert(ctx, deviceBindingLike(t, f, foreign)); err != nil {
		t.Fatal(err)
	}

	// 第一条：校验读不到（表没了），受理之后写收件箱那一笔整个回滚。
	if _, err := f.Node.Bridge.Exec(ctx, `DROP TABLE dw05_local_devices`); err != nil {
		t.Fatal(err)
	}
	_, _ = f.Node.Admit(ctx, foreign,
		f.SignedMessage(t, "m-r12dirty1", []byte("第一条"), nil))
	if _, err := f.Node.Bridge.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS dw05_local_devices (
            machine_id TEXT NOT NULL, principal TEXT NOT NULL,
            device_id TEXT NOT NULL,
            PRIMARY KEY (machine_id, principal, device_id))`); err != nil {
		t.Fatal(err)
	}

	f.Clock.Advance(1)
	_, err := f.Node.Admit(ctx, foreign,
		f.SignedMessage(t, "m-r12dirty2", []byte("第二条"), nil))
	if err == nil {
		t.Fatal("目标断言失败: 下一条消息把别机的设备自愈成了本机的")
	}
	ok, serr := f.Node.ServesDevice(ctx, dwtest.Recipient, foreign)
	if serr != nil {
		t.Fatal(serr)
	}
	if ok {
		t.Fatal("目标断言失败: 别机的设备被登记进了本机设备册")
	}
	if sink.calls() != 0 {
		t.Fatalf("目标断言失败: 投了 %d 次", sink.calls())
	}
}

// TestR12_PendingBacklogIsObservable 核第三条：
// 长期不可用会积累 accepted 加待投，这个积压必须**看得见**。
//
// 🔴 与 StuckClaims 同一个理由：末态是「堆着并且看得见」，不是「堆着且没人知道」。
func TestR12_PendingBacklogIsObservable(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if err := f.Node.Bridge.Close(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"m-r12b1", "m-r12b2", "m-r12b3"} {
		_, _ = f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, id, []byte("正文"), nil))
		f.Clock.Advance(1)
	}
	backlog, err := f.Node.Ledger.PendingBacklog(ctx, dwtest.Recipient)
	if err != nil {
		t.Fatal(err)
	}
	if len(backlog) != 3 {
		t.Fatalf("目标断言失败: 积压的待投意图应当看得见，实为 %d 条", len(backlog))
	}
	for _, b := range backlog {
		if b.Confirmed {
			t.Fatalf("积压里不该有已确认的: %+v", b)
		}
		if b.MessageID == "" || b.DeviceID == "" || b.CreatedAt.IsZero() {
			t.Fatalf("积压那一行要报清楚是哪条消息、哪台设备、堆了多久: %+v", b)
		}
	}
	// 最老的那一条排在最前，运维按它判「堆了多久」。
	if backlog[0].MessageID != "m-r12b1" {
		t.Fatalf("要按时间排序，最老的在最前，实为 %q", backlog[0].MessageID)
	}
	_ = ledger.PendingDelivery{}
}

// TestR12_DirtyDatabaseHasACleanupPath 核那条旧污染库的处置路径：
// 库里本来就带着错的册行与别机 receipt 时，运维有一条清得掉的路。
func TestR12_DirtyDatabaseHasACleanupPath(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	sink := newCountingLookupSink()
	f.Node.AgentSink = sink
	const foreign = "dev-on-another-machine"
	if err := f.Node.Bindings.Upsert(ctx, deviceBindingLike(t, f, foreign)); err != nil {
		t.Fatal(err)
	}

	// 造一个「旧污染库」：册里有一条错行，收件箱里有一条别机的 receipt。
	if _, err := f.Node.RegisterLocalDevice(ctx, dwtest.Recipient, foreign); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Bridge.Exec(ctx, `
        INSERT INTO dw05_inbox_receipts(recipient_principal, msg_id, device_id,
            idem_key, content_digest, written_ms)
        VALUES (?, 'm-dirty-old', ?, 'k', 'd', 1)`,
		dwtest.Recipient, foreign); err != nil {
		t.Fatal(err)
	}
	if ok, err := f.Node.ServesDevice(ctx, dwtest.Recipient, foreign); err != nil ||
		!ok {
		t.Fatalf("前提不成立: 脏册行应当让它看起来像本机的（ok=%v err=%v）", ok, err)
	}

	mine := map[string]bool{dwtest.DeviceA: true, dwtest.DeviceB: true}
	purged, err := f.Node.PurgeForeignLocalDevices(ctx,
		func(_, device string) bool { return mine[device] })
	if err != nil {
		t.Fatal(err)
	}
	if len(purged) != 1 || purged[0][1] != foreign {
		t.Fatalf("目标断言失败: 清理没报出清掉了哪一条: %+v", purged)
	}

	// 清完之后：册行没了、历史 receipt 也没了，于是自愈也救不回它。
	if ok, err := f.Node.ServesDevice(ctx, dwtest.Recipient, foreign); err != nil || ok {
		t.Fatalf("目标断言失败: 清理之后册里仍有那一条（ok=%v err=%v）", ok, err)
	}
	accept8(t, f, "m-r12clean")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r12clean",
		foreign); err != nil {
		t.Fatal(err)
	}
	res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-r12clean")
	if err != nil {
		t.Fatal(err)
	}
	if res.Segment.State == ledger.Given {
		t.Fatal("目标断言失败: 清理之后那台别机设备还是被投出去了")
	}
	if sink.calls() != 0 {
		t.Fatalf("目标断言失败: 投了 %d 次", sink.calls())
	}
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		ok, err := f.Node.ServesDevice(ctx, dwtest.Recipient, dev)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("目标断言失败: 清理把本机自己的设备 %s 也清掉了", dev)
		}
	}
}

// TestR12_DefensiveBranchesHaveDirectTests 核那两条防御支：
// ensureLocalTx 的两条放行依据各走一次。
func TestR12_DefensiveBranchesHaveDirectTests(t *testing.T) {
	ctx := context.Background()

	t.Run("凭册行放行", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		// 册里有、历史没有。
		if _, err := f.Node.Bridge.Exec(ctx,
			`DELETE FROM dw05_inbox_receipts`); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r12br1", []byte("正文"), nil)); err != nil {
			t.Fatalf("目标断言失败: 册里有这台设备却没放行: %v", err)
		}
	})

	t.Run("凭历史凭据放行", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		// 先留下历史凭据，再把册行删掉。
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r12br2a", []byte("更早的一条"), nil)); err != nil {
			t.Fatal(err)
		}
		f.Clock.Advance(time.Millisecond)
		if _, err := f.Node.Bridge.Exec(ctx,
			`DELETE FROM dw05_local_devices`); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-r12br2b", []byte("后来的一条"), nil)); err != nil {
			t.Fatalf("目标断言失败: 有历史凭据却没放行: %v", err)
		}
	})
}
