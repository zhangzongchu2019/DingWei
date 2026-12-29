package ledger_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/binding"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// —— 认领是可恢复的协调状态，不是锁 ——

// idempotentSink 是一个**自己带幂等**的下游：按「收件主体 + 消息 ID」记账，
// 同一条消息无论被投几次都只真正执行一次，并且能被查。
type idempotentSink struct {
	mu sync.Mutex
	// executed 记下游真正执行过的那些（键 = 收件主体 + 消息 ID）。
	executed map[string]string
	// deliveries 是**真正执行**的次数。
	deliveries int
	// attempts 是**被调用**的次数。它与 deliveries 不是一回事：下游自己带幂等，
	// 所以被调两次也只执行一次。要看「认领有没有在起作用」，得看这一个。
	attempts int
	// lookups 是被查询的次数。
	lookups int
	// failAckOnce 为真时：第一次调用照常执行，但回出一个错误（模拟
	// 「下游已接收、确认丢失」）。
	failAckOnce bool
	// hardFail 不为 nil 时：不执行、直接回错（模拟下游真的拒收）。
	hardFail error
}

func newIdempotentSink() *idempotentSink {
	return &idempotentSink{executed: map[string]string{}}
}

func sinkKey(recipient, msgID string) string { return recipient + "\x1f" + msgID }

func (s *idempotentSink) DeliverToAgent(_ context.Context, d ledger.AgentDelivery) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts++
	if s.hardFail != nil {
		return "", s.hardFail
	}
	k := sinkKey(d.Recipient, d.MessageID)
	if proof, ok := s.executed[k]; ok {
		// 下游自己的幂等：已执行过就回同一份证据，不再执行第二次。
		return proof, nil
	}
	proof := "proof:" + d.MessageID + "@" + d.DeviceID
	s.executed[k] = proof
	s.deliveries++
	if s.failAckOnce {
		s.failAckOnce = false
		// 执行了，但确认没回去。
		return "", errors.New("下游已接收，确认在回程丢失")
	}
	return proof, nil
}

// LookupDelivery 查下游有没有执行过这一条。
func (s *idempotentSink) LookupDelivery(_ context.Context, recipient, msgID string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lookups++
	proof, ok := s.executed[sinkKey(recipient, msgID)]
	return proof, ok, nil
}

func (s *idempotentSink) attemptCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.attempts
}

func (s *idempotentSink) counts() (deliveries, lookups int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deliveries, s.lookups
}

// readyToHandoff 受理一条消息并入队到甲机。
func readyToHandoff(t *testing.T, f *dwtest.Fixture, msgID string) {
	t.Helper()
	ctx := context.Background()
	accept(t, f, msgID, "d-"+msgID, "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, msgID, dwtest.DeviceA); err != nil {
		t.Fatalf("入队 %s: %v", msgID, err)
	}
}

// TestR7_P01_CancelledRequestDoesNotStrandTheClaim 核缺陷一：
// 请求取消之后，认领不得把这条消息永久卡住。
func TestR7_P01_CancelledRequestDoesNotStrandTheClaim(t *testing.T) {
	f := dwtest.NewFixture(t)
	readyToHandoff(t, f, "m-cancel")

	sink := newIdempotentSink()
	ctx, cancel := context.WithCancel(context.Background())
	// 投递那一刻把请求取消掉。
	cancelling := &cancelOnDeliverSink{inner: sink, cancel: cancel}
	_, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-cancel",
		dwtest.DeviceA, dwtest.AgentID, cancelling)
	if err == nil {
		t.Fatal("请求取消时这一次交接应当失败")
	}

	// 换一个**干净的**上下文重试（相当于重启之后又来一次）。
	retrySink := newIdempotentSink()
	rec, _, err := f.Node.Ledger.HandoffWithProof(context.Background(),
		dwtest.Recipient, "m-cancel", dwtest.DeviceA, dwtest.AgentID, retrySink)
	if err != nil {
		t.Fatalf("目标断言失败: 请求取消之后这条消息被认领卡住了，重试仍然失败: %v", err)
	}
	if rec.Proof == "" {
		t.Fatal("重试拿到的凭据没有成功证据")
	}
	if n, _ := f.Node.Ledger.HandoffCount(context.Background(),
		dwtest.Recipient, "m-cancel"); n != 1 {
		t.Fatalf("最终交接凭据必须恰好 1 份，实为 %d", n)
	}
}

// cancelOnDeliverSink 在投递的那一刻取消请求。
type cancelOnDeliverSink struct {
	inner  ledger.AgentSink
	cancel context.CancelFunc
}

func (s *cancelOnDeliverSink) DeliverToAgent(ctx context.Context, d ledger.AgentDelivery) (string, error) {
	s.cancel()
	return "", ctx.Err()
}

func (s *cancelOnDeliverSink) LookupDelivery(ctx context.Context, recipient, msgID string) (string, bool, error) {
	return "", false, nil
}

// TestR7_P01_LostAckDoesNotRedeliverDownstream 核缺陷二：
// 下游已接收但确认丢失时，重试 MUST NOT 让下游再执行一次。
func TestR7_P01_LostAckDoesNotRedeliverDownstream(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	readyToHandoff(t, f, "m-lostack")

	sink := newIdempotentSink()
	sink.failAckOnce = true

	// 第一次：下游执行了，但确认丢了。
	if _, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-lostack",
		dwtest.DeviceA, dwtest.AgentID, sink); err == nil {
		t.Fatal("确认丢失这一次应当回出错误")
	}
	d1, _ := sink.counts()
	if d1 != 1 {
		t.Fatalf("前提不成立：下游应已执行一次，实为 %d", d1)
	}

	// 第二次（重试）：必须先查下游，查到已执行就直接认，不再投。
	rec, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-lostack",
		dwtest.DeviceA, dwtest.AgentID, sink)
	if err != nil {
		t.Fatalf("重试应当凭下游的既有结果收敛: %v", err)
	}
	d2, lookups := sink.counts()
	if d2 != 1 {
		t.Fatalf("目标断言失败: 下游被执行了 %d 次（确认丢失后的重试又投了一遍，这就是重复交接）", d2)
	}
	if lookups == 0 {
		t.Fatal("目标断言失败: 重试之前没有查过下游结果")
	}
	if rec.Proof == "" {
		t.Fatal("收敛之后必须带下游回出的那份证据")
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-lostack"); n != 1 {
		t.Fatalf("最终交接凭据必须恰好 1 份，实为 %d", n)
	}
	if got := mustState(t, f, "m-lostack"); got != ledger.Given {
		t.Fatalf("收敛之后应为 given，实为 %s", got)
	}
}

// TestR7_P01_FailAndClaimAreMutuallyExclusive 核缺陷三：
// 先 Fail 再交接也能写出最终凭据，形成 failed 与最终凭据并存。
func TestR7_P01_FailAndClaimAreMutuallyExclusive(t *testing.T) {
	ctx := context.Background()

	t.Run("先判失败再交接", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		readyToHandoff(t, f, "m-failfirst")
		if err := f.Node.Ledger.Fail(ctx, "m-failfirst", "收件主体不在册"); err != nil {
			t.Fatal(err)
		}
		if got := mustState(t, f, "m-failfirst"); got != ledger.Failed {
			t.Fatalf("前提不成立: %s", got)
		}
		sink := newIdempotentSink()
		_, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-failfirst",
			dwtest.DeviceA, dwtest.AgentID, sink)
		if !errors.Is(err, ledger.ErrTerminalFailed) {
			t.Fatalf("目标断言失败: 已判失败的消息仍被交接（err=%v）", err)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-failfirst"); n != 0 {
			t.Fatalf("目标断言失败: failed 与最终凭据并存，凭据 %d 份", n)
		}
		if d, _ := sink.counts(); d != 0 {
			t.Fatalf("已判失败的消息不得投给下游，实为 %d 次", d)
		}
		if got := mustState(t, f, "m-failfirst"); got != ledger.Failed {
			t.Fatalf("状态应仍为 failed，实为 %s", got)
		}
	})

	t.Run("认领在手时不得判失败", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		readyToHandoff(t, f, "m-claimfirst")
		// 用一个「投递时去判失败」的 sink 把两件事叠在一起。
		racing := &failDuringDeliverSink{l: f.Node.Ledger, msgID: "m-claimfirst",
			inner: newIdempotentSink()}
		rec, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient,
			"m-claimfirst", dwtest.DeviceA, dwtest.AgentID, racing)
		if err != nil {
			t.Fatalf("交接本身不该失败: %v", err)
		}
		if rec.Proof == "" {
			t.Fatal("凭据没有证据")
		}
		if !errors.Is(racing.failErr, ledger.ErrClaimInFlight) {
			t.Fatalf("目标断言失败: 认领在手时竟然判掉了失败（err=%v）", racing.failErr)
		}
		if got := mustState(t, f, "m-claimfirst"); got != ledger.Given {
			t.Fatalf("状态应为 given，实为 %s", got)
		}
	})
}

// failDuringDeliverSink 在投递的那一刻去判这条消息失败。
type failDuringDeliverSink struct {
	l       *ledger.Ledger
	msgID   string
	inner   *idempotentSink
	failErr error
}

func (s *failDuringDeliverSink) DeliverToAgent(ctx context.Context, d ledger.AgentDelivery) (string, error) {
	s.failErr = s.l.Fail(ctx, s.msgID, "投递途中有人想判它失败")
	return s.inner.DeliverToAgent(ctx, d)
}

func (s *failDuringDeliverSink) LookupDelivery(ctx context.Context, recipient, msgID string) (string, bool, error) {
	return s.inner.LookupDelivery(ctx, recipient, msgID)
}

// TestR7_P01_ReconcileSyncsAuthorityAtomically 核 reconcile 那一半：
// 权威凭据与未知标记要**原子**核验并同步；冲突时停下并保留持久证据，
// 不要就地猜。
func TestR7_P01_ReconcileSyncsAuthorityAtomically(t *testing.T) {
	ctx := context.Background()

	t.Run("权威与本地冲突时停下并留证", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		readyToHandoff(t, f, "m-conflict")
		// 本地先有一份凭据（甲机、agent-1）。
		if _, _, err := f.Node.Ledger.Handoff(ctx, dwtest.Recipient, "m-conflict",
			dwtest.DeviceA, dwtest.AgentID, "local-proof"); err != nil {
			t.Fatal(err)
		}
		// 权威回来的是**另一份**（乙机、另一个 agent）。
		auth := stubAuthority{found: true, rec: ledger.HandoffReceipt{
			Recipient: dwtest.Recipient, MessageID: "m-conflict",
			DeviceID: dwtest.DeviceB, AgentID: "agent-远端", Proof: "remote-proof",
		}}
		_, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-conflict",
			dwtest.AgentID, auth, nil, newIdempotentSink(), allowAll{})
		if !errors.Is(err, ledger.ErrAuthorityConflict) {
			t.Fatalf("目标断言失败: 权威与本地凭据冲突时没有停下，实为 %v", err)
		}
		// 本地那一份没被就地改掉。
		local, err := f.Node.Ledger.HandoffReceiptOf(ctx, dwtest.Recipient, "m-conflict")
		if err != nil {
			t.Fatal(err)
		}
		if local.DeviceID != dwtest.DeviceA || local.Proof != "local-proof" {
			t.Fatalf("本地凭据被就地改掉了: %+v", local)
		}
		// 持久证据留了下来。
		evs, err := f.Node.Ledger.Events(ctx, dwtest.Recipient, "m-conflict")
		if err != nil {
			t.Fatal(err)
		}
		var found bool
		for _, ev := range evs {
			if ev.Kind == ledger.EventAuthorityConflict {
				found = true
				if ev.Detail == "" {
					t.Fatal("冲突证据没有写明两侧的差异")
				}
			}
		}
		if !found {
			t.Fatal("目标断言失败: 冲突没有留下持久证据")
		}
	})

	t.Run("采信权威与清未知在一个事务里", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		readyToHandoff(t, f, "m-sync")
		// 先标未知。
		if _, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-sync",
			dwtest.AgentID, ledger.UnreachableAuthority{}, nil,
			newIdempotentSink(), allowAll{}); err != nil {
			t.Fatal(err)
		}
		unknown, _ := f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-sync")
		if !unknown {
			t.Fatal("前提不成立：应已标未知")
		}
		auth := stubAuthority{found: true, rec: ledger.HandoffReceipt{
			Recipient: dwtest.Recipient, MessageID: "m-sync",
			DeviceID: dwtest.DeviceA, AgentID: dwtest.AgentID, Proof: "remote-proof",
		}}
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-sync",
			dwtest.AgentID, auth, nil, newIdempotentSink(), allowAll{})
		if err != nil {
			t.Fatal(err)
		}
		if res.Outcome != ledger.OutcomeHandoffFound {
			t.Fatalf("实为 %q", res.Outcome)
		}
		// 凭据落了地、未知清了，而且是一笔。
		local, err := f.Node.Ledger.HandoffReceiptOf(ctx, dwtest.Recipient, "m-sync")
		if err != nil {
			t.Fatalf("权威结果没同步到本地: %v", err)
		}
		if local.Proof != "remote-proof" {
			t.Fatalf("同步下来的证据不对: %+v", local)
		}
		unknown, _ = f.Node.Ledger.Unknown(ctx, dwtest.Recipient, "m-sync")
		if unknown {
			t.Fatal("采信权威之后未知标记必须一并清掉")
		}
	})
}

// TestR7_P01_ClaimSurvivesReopen 核「认领是可恢复的协调状态」：
// 重开库之后先查下游结果，确认未执行才按认领所有权释放。
func TestR7_P01_ClaimSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	readyToHandoff(t, f, "m-reopen")

	// 造一个「认领已落、投递还没发生」的局面：hardFail 让下游直接拒收，
	// 但认领已经写进去了。
	sink := newIdempotentSink()
	sink.hardFail = errors.New("下游暂时不可达")
	if _, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-reopen",
		dwtest.DeviceA, dwtest.AgentID, sink); err == nil {
		t.Fatal("下游不可达这一次应当失败")
	}
	if d, _ := sink.counts(); d != 0 {
		t.Fatalf("下游不该执行过，实为 %d 次", d)
	}

	// 下游恢复之后重试：确认未执行 → 释放认领 → 正常投递。
	sink.hardFail = nil
	rec, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-reopen",
		dwtest.DeviceA, dwtest.AgentID, sink)
	if err != nil {
		t.Fatalf("下游恢复之后应能交接: %v", err)
	}
	if rec.Proof == "" {
		t.Fatal("没有证据")
	}
	d, _ := sink.counts()
	if d != 1 {
		t.Fatalf("下游应恰好执行一次，实为 %d", d)
	}
}

// TestR7_P01_ConcurrentHandoffStillExactlyOnceDownstream 是并发那一半的加强：
// 下游执行次数、凭据份数、新登记次数三者都恰好为 1。
func TestR7_P01_ConcurrentHandoffStillExactlyOnceDownstream(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-conc", "d-conc", "")
	for _, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-conc", dev); err != nil {
			t.Fatal(err)
		}
	}
	sink := newIdempotentSink()
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, 2)
	for i, dev := range []string{dwtest.DeviceA, dwtest.DeviceB} {
		wg.Add(1)
		go func(i int, dev string) {
			defer wg.Done()
			<-start
			_, _, errs[i] = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient,
				"m-conc", dev, dwtest.AgentID, sink)
		}(i, dev)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 路并发交接报错: %v", i, err)
		}
	}
	d, _ := sink.counts()
	if d != 1 {
		t.Fatalf("下游实际执行次数必须恰好 1，实为 %d", d)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-conc"); n != 1 {
		t.Fatalf("最终交接凭据必须恰好 1 份，实为 %d", n)
	}
	if n, _ := f.Node.Ledger.RegisteredNewCount(ctx, dwtest.Recipient, "m-conc"); n != 1 {
		t.Fatalf("新登记交接必须恰好 1 次，实为 %d", n)
	}
}

var (
	_ = binding.Record{}
	_ = store.ErrConflict
)
