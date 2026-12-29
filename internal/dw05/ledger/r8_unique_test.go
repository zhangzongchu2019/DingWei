package ledger_test

import (
	"context"
	"sync"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// TestR8_HandoffReceiptIsUniqueAtTheDatabaseLevel 核**库级**约束本身：
// 最终交接凭据的键里没有设备，所以同一条消息上第二条记录必须被库拒掉。
func TestR8_HandoffReceiptIsUniqueAtTheDatabaseLevel(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-uniq", "d-uniq", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-uniq", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-uniq",
		dwtest.DeviceA, dwtest.AgentID, "proof-1"); err != nil {
		t.Fatal(err)
	}

	// 绕过账本，直接往库里塞第二条——**换一台设备**。
	// 键里若混进了设备，这一条就会被接受，而「全局至多一份」随之失守。
	err := f.Node.Hub.InTx(ctx, store.Normal, func(tx store.Tx) error {
		_, e := tx.Exec(ctx, `
            INSERT INTO dw05_handoff_receipts(recipient_principal, msg_id,
                device_id, agent_id, handed_at_ms, proof)
            VALUES (?, ?, ?, ?, ?, ?)`,
			dwtest.Recipient, "m-uniq", dwtest.DeviceB, "agent-2", 1, "proof-2")
		return e
	})
	if err == nil {
		t.Fatal("[DW05-MUT-T-89b] 目标断言失败: 同一条消息上第二份交接凭据被库接受了——" +
			"键里混进了设备，「全局至多一份」已经失守")
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-uniq"); n != 1 {
		t.Fatalf("凭据条数必须恰好 1，实为 %d", n)
	}
}

// TestR8_ConcurrentHandoffCallsDownstreamOnce 核**下游调用次数**：
// 多台设备并发交接时，真正投给 agent 的次数恰好一次。
//
// 🔴 「只交一次」的证据是下游实收条数，不是「我们这边只写了一份凭据」。
// 主键与查询同时被改掉时，凭据那一侧看起来仍然正常，只有下游计数会露馅。
func TestR8_ConcurrentHandoffCallsDownstreamOnce(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-conc8", "d-conc8", "")
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-conc8", dev); err != nil {
			t.Fatal(err)
		}
	}
	sink := newIdempotentSink()

	var wg sync.WaitGroup
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		wg.Add(1)
		go func(dev string) {
			defer wg.Done()
			_, _, _ = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-conc8",
				dev, dwtest.AgentID, sink)
		}(dev)
	}
	wg.Wait()

	// 🔴 两个计数要分开看。下游自己带幂等，所以**被调两次也只执行一次**——
	// 只看执行次数，认领没在起作用这件事就看不出来。认领买到的正是
	// 「连问都不会问第二次」。
	if n := sink.attemptCount(); n != 1 {
		t.Fatalf("[DW05-MUT-T-89c] 目标断言失败: 下游被调了 %d 次"+
			"（认领没拦住，并发两台都去投了）", n)
	}
	delivered, _ := sink.counts()
	if delivered != 1 {
		t.Fatalf("下游实际执行了 %d 次（必须恰好 1 次）", delivered)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-conc8"); n != 1 {
		t.Fatalf("最终交接凭据必须恰好 1 份，实为 %d", n)
	}
	if n, err := f.Node.Ledger.RegisteredNewCount(ctx, dwtest.Recipient, "m-conc8"); err != nil ||
		n != 1 {
		t.Fatalf("新登记交接必须恰好 1 次，实为 %d（err=%v）", n, err)
	}
}

// TestR10_SameKeyAcrossAttemptsIsEnforcedByTheIndex 核那条**库级硬保**：
// 同一个幂等键在**不同 attempt** 之间也只许有一条可用记录，这件事由那个
// 部分唯一索引硬保，不是靠应用判。
//
//	· 四项主键只保**同一 attempt 内**不重复；
//	· 跨 attempt 的「同键至多一条可用」由 dw05_enqueue_idem_key_live 硬保；
//	· 而「必须有一条」「原键与三元组一致」「历史保留」这三件仍由应用负责。
func TestR10_SameKeyAcrossAttemptsIsEnforcedByTheIndex(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-r10idx", "d-r10idx", "")
	first, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r10idx", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}

	// 绕过账本，直接塞第二条**同键、另一个 attempt、仍可用**的记录。
	err = f.Node.Hub.InTx(ctx, store.Normal, func(tx store.Tx) error {
		_, e := tx.Exec(ctx, `
            INSERT INTO dw05_enqueue_receipts(recipient_principal, msg_id, device_id,
                attempt, idem_key, content_digest, enqueued_at_ms,
                invalidated, invalidated_reason)
            VALUES (?, ?, ?, ?, ?, ?, ?, 0, '')`,
			dwtest.Recipient, "m-r10idx", dwtest.DeviceA, first.Attempt+1,
			first.IdemKey, first.ContentDigest, 1)
		return e
	})
	if err == nil {
		t.Fatal("[DW05-MUT-T-29d] 目标断言失败: 同键、另一个 attempt、仍可用的第二条" +
			"被库接受了——跨 attempt 的「同键至多一条可用」不是库在硬保")
	}

	// 对照：把前一条失效掉之后，同键的新 attempt 就该进得去——
	// 索引保的是「至多一条**可用**」，不是「至多一条」。
	if _, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-r10idx",
		dwtest.DeviceA, ledger.ReasonQueueLost); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Node.Ledger.Requeue(ctx, dwtest.Recipient, "m-r10idx",
		dwtest.DeviceA); err != nil {
		t.Fatalf("失效之后同键补件应当进得去: %v", err)
	}
	all, err := f.Node.Ledger.EnqueueReceipts(ctx, dwtest.Recipient, "m-r10idx")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("历史要保留：失效那条加补出来那条共两条，实为 %d 条", len(all))
	}
}
