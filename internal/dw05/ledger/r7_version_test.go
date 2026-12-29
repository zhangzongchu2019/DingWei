package ledger_test

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// —— 状态版本在状态事务里递增 ——

// TestR7_P15_FailChangesTheStateVersion 核要害：
// stored → failed 是一次真实的状态变化，版本**必须**跟着变。
func TestR7_P15_FailChangesTheStateVersion(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-ver", "d-ver", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-ver", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	before, verBefore, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-ver")
	if err != nil {
		t.Fatal(err)
	}
	if before != ledger.Stored {
		t.Fatalf("前提不成立: %s", before)
	}

	if err := f.Node.Ledger.Fail(ctx, "m-ver", "收件主体不在册"); err != nil {
		t.Fatal(err)
	}
	after, verAfter, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-ver")
	if err != nil {
		t.Fatal(err)
	}
	if after != ledger.Failed {
		t.Fatalf("应为 failed，实为 %s", after)
	}
	if verAfter <= verBefore {
		t.Fatalf("目标断言失败: stored→failed 没有改变版本（%d → %d），"+
			"展示面会把这条 failed 当迟到丢掉", verBefore, verAfter)
	}
}

// TestR7_P15_EveryStateChangeBumpsTheVersion 把每一种状态变化逐个走一遍，
// 核版本严格单调递增。
func TestR7_P15_EveryStateChangeBumpsTheVersion(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)

	var last int64
	step := func(name string, fn func()) {
		t.Helper()
		fn()
		_, ver, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-steps")
		if err != nil {
			t.Fatalf("%s 之后取快照: %v", name, err)
		}
		if ver <= last {
			t.Fatalf("目标断言失败: %s 之后版本没有前进（%d → %d）", name, last, ver)
		}
		last = ver
	}

	step("受理", func() { accept(t, f, "m-steps", "d-steps", "") })
	step("入队", func() {
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-steps",
			dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
	})
	step("失效", func() {
		if _, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-steps",
			dwtest.DeviceA, ledger.ReasonQueueLost); err != nil {
			t.Fatal(err)
		}
	})
	step("补队列", func() {
		if _, _, err := f.Node.Ledger.Requeue(ctx, dwtest.Recipient, "m-steps",
			dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
	})
	step("交接", func() {
		if _, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-steps",
			dwtest.DeviceA, dwtest.AgentID, newIdempotentSink()); err != nil {
			t.Fatal(err)
		}
	})
}
