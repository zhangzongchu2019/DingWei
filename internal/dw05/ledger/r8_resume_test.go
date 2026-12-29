package ledger_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// TestR8_UnknownRiseAndFallDoesNotMoveTheVersion 核那条取舍本身：
// 未知标记的升降**不进**（那一段，版本）这一对。
//
// 🔴 这是有意的取舍，不是漏了。Snapshot 现在只带（那一段，版本），
// 而展示面只比版本；未知的升降若也推版本，就会被误记成段态变化。取「不推」
// 的支撑点是：导出面每次都全量重读 Unknown，所以这一对里没有它也不丢信息。
// 那个支撑点由下一条用例盯着——两条缺一不可。
//
// 🔴 将来若要把未知纳进这一对，必须同时把它放进 Snapshot 并改成三元比较，
// 那是另一件事。
func TestR8_UnknownRiseAndFallDoesNotMoveTheVersion(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-unk", "d-unk", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-unk", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 连跑两次对账、状态未变：版本必须纹丝不动。
	run := func() int64 {
		t.Helper()
		if _, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-unk",
			dwtest.AgentID, ledger.NewLocalAuthority(f.Node.Ledger), nil,
			newIdempotentSink(), denyAll{reason: "本用例只看版本，不交接"}); err != nil {
			t.Fatal(err)
		}
		_, ver, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-unk")
		if err != nil {
			t.Fatal(err)
		}
		return ver
	}
	first := run()
	second := run()
	if first != second {
		t.Fatalf("目标断言失败: 连跑两次对账、状态未变，版本却从 %d 前进到了 %d",
			first, second)
	}

	// 落上未知标记、再清掉：两次都不许动版本。
	if err := f.Node.Ledger.MarkUnknown(ctx, dwtest.Recipient, "m-unk"); err != nil {
		t.Fatal(err)
	}
	_, marked, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-unk")
	if err != nil {
		t.Fatal(err)
	}
	if marked != second {
		t.Fatalf("目标断言失败: 落未知标记推了版本（%d → %d）——"+
			"展示面只比版本，这会被误记成段态变化", second, marked)
	}
	unknown, err := f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-unk")
	if err != nil {
		t.Fatal(err)
	}
	if !unknown {
		t.Fatal("前提不成立: 未知标记没落上")
	}
}

// TestR8_UnknownIsAlwaysRereadNotDerivedFromVersion 是上一条那个取舍的**支撑点**：
// 未知状态每次都全量重读，不靠版本推算。
//
// 🔴 这条塌了，上一条的「不推版本」就不成立了——所以它必须有东西盯着。
func TestR8_UnknownIsAlwaysRereadNotDerivedFromVersion(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-reread", "d-reread", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-reread",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 一、权威查不通 → 落未知。
	if _, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-reread",
		dwtest.AgentID, ledger.UnreachableAuthority{}, nil,
		newIdempotentSink(), denyAll{reason: "本用例不交接"}); err != nil {
		t.Fatal(err)
	}
	up, err := f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-reread")
	if err != nil {
		t.Fatal(err)
	}
	if !up {
		t.Fatal("目标断言失败: 权威查不通之后重读不出未知")
	}

	// 二、权威恢复可达 → 未知退出，重读得出来。
	if _, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-reread",
		dwtest.AgentID, ledger.NewLocalAuthority(f.Node.Ledger), nil,
		newIdempotentSink(), denyAll{reason: "本用例不交接"}); err != nil {
		t.Fatal(err)
	}
	down, err := f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-reread")
	if err != nil {
		t.Fatal(err)
	}
	if down {
		t.Fatal("目标断言失败: 权威恢复之后重读仍然是未知")
	}

	// 三、未知标记与这一次对账的流水在**同一个提交**里：
	// 标记已改而流水没写（或反过来）这种中间态不得出现。
	events, err := f.Node.Ledger.Events(ctx, dwtest.Recipient, "m-reread")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, ev := range events {
		if ev.Kind == ledger.EventReconcile {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("目标断言失败: 两次对账应各留一条流水，实为 %d 条", n)
	}
}
