package pipeline_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// TestR8_P02_NotDeliverableReturnsHubAcceptance 核要害：
// 这台设备不可投时，受理照样成立，而且**不去碰路由库、不向调用方回错**。
func TestR8_P02_NotDeliverableReturnsHubAcceptance(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if err := f.Node.Ledger.OnLogout(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// bridge 关掉：路由库此刻一碰就错。
	if err := f.Node.Bridge.Close(); err != nil {
		t.Fatal(err)
	}

	adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-nodeliver", []byte("正文"), nil))
	if err != nil {
		t.Fatalf("目标断言失败: 不可投时受理被当成错误回出来了（八成是又去碰了路由库）: %v", err)
	}
	if !adm.Accepted {
		t.Fatal("目标断言失败: 受理已提交，却没报成已受理")
	}
	if adm.MayEnqueue {
		t.Fatal("目标断言失败: 已注销的设备被报成可新入队")
	}
	if adm.Enqueued {
		t.Fatal("目标断言失败: 没有 bridge 回执却报成已入队")
	}
	if adm.MayHandoff {
		t.Fatal("目标断言失败: 不可投却报成可交接")
	}
	if adm.Reason == "" {
		t.Fatal("不可投要给出原因")
	}
	// Hub 侧的事实要对得上。
	st, err := f.Node.Ledger.State(ctx, dwtest.Recipient, "m-nodeliver")
	if err != nil {
		t.Fatal(err)
	}
	if st != ledger.Accepted {
		t.Fatalf("应停在 accepted，实为 %s", st)
	}
	pending, err := f.Node.Ledger.PendingDeliveries(ctx, dwtest.Recipient, "m-nodeliver")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) == 0 {
		t.Fatal("待投意图必须留下")
	}
}

// TestR8_P02_FourFactsAreReportedSeparately 核四件事分开报：
// 已受理、可新入队、已入队、可交接各是各的，不挤在一个布尔里。
func TestR8_P02_FourFactsAreReportedSeparately(t *testing.T) {
	ctx := context.Background()

	t.Run("入箱入队了但路由回收件箱", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		f.Node.AgentSink = newCountingLookupSink()
		adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-inbox", []byte("正文"), nil))
		if err != nil {
			t.Fatal(err)
		}
		if !adm.Accepted || !adm.MayEnqueue || !adm.Enqueued {
			t.Fatalf("目标断言失败: 已入箱已入队的那一路，前三件都该为真: %+v", adm)
		}
		if adm.MayHandoff || adm.HandedOff {
			t.Fatalf("目标断言失败: 路由回收件箱不该报成可交接: %+v", adm)
		}
		if adm.Segment.State != ledger.Stored {
			t.Fatalf("应为 stored，实为 %s", adm.Segment.State)
		}
	})

	t.Run("命中 bot 四件全真", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		f.Node.AgentSink = newCountingLookupSink()
		botRoute(t, f)
		adm, err := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-bot", []byte("正文"), nil))
		if err != nil {
			t.Fatal(err)
		}
		if !adm.Accepted || !adm.MayEnqueue || !adm.Enqueued || !adm.MayHandoff {
			t.Fatalf("目标断言失败: 命中 bot 的那一路四件都该为真: %+v", adm)
		}
		if !adm.HandedOff || adm.Handoff.Proof == "" {
			t.Fatalf("命中 bot 必须带证据地交接: %+v", adm.Handoff)
		}
	})

	t.Run("bridge 写不成时只有已受理为真", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		if err := f.Node.Bridge.Close(); err != nil {
			t.Fatal(err)
		}
		adm, _ := f.Node.Admit(ctx, dwtest.DeviceA,
			f.SignedMessage(t, "m-nobridge2", []byte("正文"), nil))
		if !adm.Accepted {
			t.Fatalf("目标断言失败: 受理已提交却没报成已受理: %+v", adm)
		}
		if !adm.MayEnqueue {
			t.Fatalf("目标断言失败: 设备本身有资格，可新入队该为真: %+v", adm)
		}
		if adm.Enqueued {
			t.Fatalf("目标断言失败: 收件箱没写成却报成已入队: %+v", adm)
		}
	})
}
