package pipeline_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// TestR11_ForeignDeviceCannotBeDeliveredOnAnyPath 核那条要害：
// 别机的设备在**任何路径上**都投不出去。
func TestR11_ForeignDeviceCannotBeDeliveredOnAnyPath(t *testing.T) {
	ctx := context.Background()
	const foreign = "dev-on-another-machine"

	t.Run("受理这一路就挡住", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		botRoute(t, f)
		sink := newCountingLookupSink()
		f.Node.AgentSink = sink
		if err := f.Node.Bindings.Upsert(ctx,
			deviceBindingLike(t, f, foreign)); err != nil {
			t.Fatal(err)
		}
		_, err := f.Node.Admit(ctx, foreign,
			f.SignedMessage(t, "m-r11fgn1", []byte("正文"), nil))
		if err == nil {
			t.Fatal("目标断言失败: 别机的设备被受理了")
		}
		if !errors.Is(err, pipeline.ErrLocalRegistryLost) {
			t.Fatalf("拒绝原因要可排查，实为 %v", err)
		}
		// 🔴 要害：**一条 receipt 都不许写**。写了它就会变成自愈的伪证据。
		if _, ierr := f.Node.InboxBody(ctx, dwtest.Recipient, "m-r11fgn1"); ierr == nil {
			t.Fatal("目标断言失败: 替别机的设备写了收件箱——那条凭据会变成自愈的伪证据")
		}
		if sink.calls() != 0 {
			t.Fatalf("目标断言失败: 投了 %d 次", sink.calls())
		}
	})

	t.Run("闸门这一路也挡住", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		botRoute(t, f)
		sink := newCountingLookupSink()
		f.Node.AgentSink = sink
		if err := f.Node.Bindings.Upsert(ctx,
			deviceBindingLike(t, f, foreign)); err != nil {
			t.Fatal(err)
		}
		// 绕过受理，直接把它摆成「有可用入队记录」的样子。
		accept8(t, f, "m-r11fgn2")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r11fgn2",
			foreign); err != nil {
			t.Fatal(err)
		}
		res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-r11fgn2")
		if err != nil {
			t.Fatal(err)
		}
		if res.Segment.State == ledger.Given {
			t.Fatal("目标断言失败: 对账把别机设备上那一条投出去了")
		}
		if sink.calls() != 0 {
			t.Fatalf("目标断言失败: 投了 %d 次", sink.calls())
		}
	})

	t.Run("把本机设备册删掉也不行", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		botRoute(t, f)
		sink := newCountingLookupSink()
		f.Node.AgentSink = sink
		if err := f.Node.Bindings.Upsert(ctx,
			deviceBindingLike(t, f, foreign)); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Node.Bridge.Exec(ctx, `DELETE FROM dw05_local_devices`); err != nil {
			t.Fatal(err)
		}
		accept8(t, f, "m-r11fgn3")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r11fgn3",
			foreign); err != nil {
			t.Fatal(err)
		}
		res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-r11fgn3")
		if err != nil {
			t.Fatal(err)
		}
		if res.Segment.State == ledger.Given {
			t.Fatal("目标断言失败: 册删掉之后别机的设备反而投得出去了")
		}
		if sink.calls() != 0 {
			t.Fatalf("目标断言失败: 投了 %d 次", sink.calls())
		}
	})
}

// TestR11_RegistryLostIsActionableAndDistinct 核反方向那一半：
// 册丢了、历史凭据也被清理掉时，要给一条**明确可排查**的拒绝原因与补登记路径，
// 不要与跨机挡掉混成同一个结果。
func TestR11_RegistryLostIsActionableAndDistinct(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	f.Node.AgentSink = newCountingLookupSink()

	// 册丢了，而且历史凭据也被清理掉了。
	if _, err := f.Node.Bridge.Exec(ctx, `DELETE FROM dw05_local_devices`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Bridge.Exec(ctx, `DELETE FROM dw05_inbox_receipts`); err != nil {
		t.Fatal(err)
	}
	_, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r11lost", []byte("正文"), nil))
	if err == nil {
		t.Fatal("前提不成立: 册与历史都没有时这一次应当被拒")
	}
	if !errors.Is(err, pipeline.ErrLocalRegistryLost) {
		t.Fatalf("目标断言失败: 这一路应当与跨机挡掉分开，实为 %v", err)
	}
	// 🔴 原因要写明可走的那条路，不是只说「不许」。
	if !strings.Contains(err.Error(), "补登记") {
		t.Fatalf("目标断言失败: 拒绝原因里没有可走的补登记路径: %v", err)
	}

	if err := f.Node.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r11lost", []byte("正文"), nil)); err != nil {
		t.Fatalf("目标断言失败: 按原因里给的那条路补登记之后仍然受理不了: %v", err)
	}
}
