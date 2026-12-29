package ledger_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// —— 交接缺少真实成功证据 ——

// TestR6_P01_HandoffRequiresUsableQueue 核：没有可用入队记录时不得交接。
func TestR6_P01_HandoffRequiresUsableQueue(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")

	_, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok")
	if !errors.Is(err, ledger.ErrNoUsableQueue) {
		t.Fatalf("[DW05-MUT-T-91a] 没有可用入队记录时必须拒绝交接，实为 %v", err)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
		t.Fatalf("被拒的交接不得留下凭据，实为 %d 份", n)
	}
	if got := mustState(t, f, "m-1"); got != ledger.Accepted {
		t.Fatalf("被拒的交接不得改变状态，实为 %s", got)
	}

	// 入队记录被显式失效之后也一样不得交接。
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.InvalidateEnqueue(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, ledger.ReasonQueueLost); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); !errors.Is(err, ledger.ErrNoUsableQueue) {
		t.Fatalf("入队记录已失效时必须拒绝交接，实为 %v", err)
	}
}

// TestR6_P01_FailCannotOverrideGiven 核：终态条件更新。
func TestR6_P01_FailCannotOverrideGiven(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-1",
		dwtest.DeviceA, dwtest.AgentID, "proof-ok"); err != nil {
		t.Fatal(err)
	}
	if got := mustState(t, f, "m-1"); got != ledger.Given {
		t.Fatalf("前提不成立: %s", got)
	}

	err := f.Node.Ledger.Fail(ctx, "m-1", "想把已交接的消息改成失败")
	if got := mustState(t, f, "m-1"); got != ledger.Given {
		t.Fatalf("[DW05-MUT-T-91c] 已 given 的消息被改成了 %s（err=%v）", got, err)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("已 given 的消息被判失败之后凭据也该在，实为 %d 份", n)
	}
	if !errors.Is(err, ledger.ErrTerminalGiven) {
		t.Fatalf("[DW05-MUT-T-91b] 已 given 的消息必须拒绝被判失败，实为 %v", err)
	}
}

// TestR6_P01_ConcurrentHandoffExactlyOnce 核两机**并发**下的实际交接次数。
//
// 原先只有「先后两次」的用例；先后两次撞不到竞态。这条让两台设备在同一时刻
// 发起交接，核三个计数：最终交接凭据条数、新登记次数、agent 侧实收条数。
func TestR6_P01_ConcurrentHandoffExactlyOnce(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-1", "d-1", "")
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dev); err != nil {
			t.Fatal(err)
		}
	}

	sink := &countingSink{}
	var (
		wg      sync.WaitGroup
		start   = make(chan struct{})
		mu      sync.Mutex
		newOnes int
		errs    []error
	)
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		wg.Add(1)
		go func(dev string) {
			defer wg.Done()
			<-start
			_, existed, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient,
				"m-1", dev, dwtest.AgentID, sink)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			if !existed {
				newOnes++
			}
		}(dev)
	}
	close(start)
	wg.Wait()

	for _, e := range errs {
		t.Fatalf("并发交接不该报错: %v", e)
	}
	if newOnes != 1 {
		t.Fatalf("并发下「新登记交接」必须恰好 1 次，实为 %d", newOnes)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("最终交接凭据必须恰好 1 份，实为 %d", n)
	}
	if n, _ := f.Node.Ledger.RegisteredNewCount(ctx, dwtest.Recipient, "m-1"); n != 1 {
		t.Fatalf("流水里的 registered_new 必须恰好 1 条，实为 %d", n)
	}
	if got := sink.count(); got != 1 {
		t.Fatalf("agent 侧实收条数必须恰好 1，实为 %d", got)
	}
}

// TestR6_P01_HandoffNeedsRealSuccessProof 核：拿不到真实成功证据就不提交凭据。
func TestR6_P01_HandoffNeedsRealSuccessProof(t *testing.T) {
	ctx := context.Background()

	t.Run("agent 侧失败", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-1", "d-1", "")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-1", dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		boom := errors.New("agent 拒收")
		_, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-1",
			dwtest.DeviceA, dwtest.AgentID, failingSink{err: boom})
		if !errors.Is(err, boom) {
			t.Fatalf("agent 侧失败应原样传出，实为 %v", err)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-1"); n != 0 {
			t.Fatalf("agent 侧失败不得留下交接凭据，实为 %d 份", n)
		}
		if got := mustState(t, f, "m-1"); got != ledger.Stored {
			t.Fatalf("agent 侧失败后应仍停在 stored，实为 %s", got)
		}
	})

	t.Run("agent 回了空证据", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-2", "d-2", "")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-2", dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		_, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-2",
			dwtest.DeviceA, dwtest.AgentID, emptyProofSink{})
		if !errors.Is(err, ledger.ErrNoDeliveryProof) {
			t.Fatalf("空证据必须被拒，实为 %v", err)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-2"); n != 0 {
			t.Fatalf("空证据不得留下交接凭据，实为 %d 份", n)
		}
	})
}

// —— 测试替身 ——

type countingSink struct {
	mu sync.Mutex
	n  int
}

func (s *countingSink) DeliverToAgent(_ context.Context, d ledger.AgentDelivery) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	return "proof-" + d.MessageID, nil
}

// LookupDelivery 实现 ledger.AgentSink：这个替身只记次数、不记账，
// 所以它永远回「没执行过」。
func (s *countingSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}

func (s *countingSink) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

type failingSink struct{ err error }

func (s failingSink) DeliverToAgent(context.Context, ledger.AgentDelivery) (string, error) {
	return "", s.err
}

func (s failingSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}

type emptyProofSink struct{}

func (emptyProofSink) DeliverToAgent(context.Context, ledger.AgentDelivery) (string, error) {
	return "", nil
}

func (emptyProofSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}
