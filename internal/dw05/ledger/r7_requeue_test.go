package ledger_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// —— 补队列与注销 ——

// TestR7_P14_IntentWithLiveRecordIsNotIgnored 核第一条：
// 意图已落盘、记录还没失效时，默认探针把旧记录当可用，于是**忽略了意图**。
//
// 🔴 那条消息于是卡住：意图说「还欠一次补件」，对账却因为「还有可用队列」
// 走了幂等交接那一路，意图永远不被结清，而那条队列其实已经没了。
func TestR7_P14_IntentWithLiveRecordIsNotIgnored(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-intent", "d-intent", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-intent", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 造出「意图已落、记录还没失效」的中间态（崩在两步之间）。
	if err := f.Node.Ledger.OpenRequeueIntent(ctx, dwtest.Recipient, "m-intent",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 默认探针会把那条记录报成可用。对账必须先看真实队列与未结意图，
	// 不能把意图当不存在。
	sink := newIdempotentSink()
	res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-intent",
		dwtest.AgentID, ledger.NewLocalAuthority(f.Node.Ledger), nil,
		sink, allowAll{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome == ledger.OutcomeHandedOnExistingQueue {
		t.Fatalf("目标断言失败: 未结意图被忽略了，对账直接走了幂等交接（outcome=%s）",
			res.Outcome)
	}
	// 意图要么被做完、要么被结清，不能一直挂着。
	open, err := f.Node.Ledger.OpenRequeueIntents(ctx, dwtest.Recipient, "m-intent")
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 0 {
		t.Fatalf("目标断言失败: 对账跑完之后还留着 %d 条未结意图: %+v", len(open), open)
	}
}

// TestR7_P14_IntentIsSettledAfterRequeue 核第二条：补件之后不得遗留意图。
func TestR7_P14_IntentIsSettledAfterRequeue(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-settle", "d-settle", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-settle", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	probe := ledger.LostQueues{Devices: map[string]bool{dwtest.DeviceA: true}}
	res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-settle",
		dwtest.AgentID, ledger.NewLocalAuthority(f.Node.Ledger), probe,
		newIdempotentSink(), allowAll{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != ledger.OutcomeRequeuedAfterInvalidation {
		t.Fatalf("实为 %s", res.Outcome)
	}
	open, err := f.Node.Ledger.OpenRequeueIntents(ctx, dwtest.Recipient, "m-settle")
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 0 {
		t.Fatalf("目标断言失败: 补件之后仍留着 %d 条未结意图", len(open))
	}
	// 意图要按**最新 attempt** 关联：补完之后那条意图对应的是补出来的那一次。
	rec, err := f.Node.Ledger.EnqueueReceiptOf(ctx, dwtest.Recipient, "m-settle", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Attempt < 2 {
		t.Fatalf("补件应另起一次 attempt，实为 %d", rec.Attempt)
	}
}

// TestR7_P14_RequeueCannotRevokeRevivedQueue 核第三条：
// 直调补件不得复活因**撤销**而失效的队列。
//
// 🔴 队列丢失与绑定撤销本该分开处置；直调 Requeue 这条路把那个区分绕开了。
func TestR7_P14_RequeueCannotRevokeRevivedQueue(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-revoked", "d-revoked", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-revoked", dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 撤销甲机绑定，按撤销原因失效它的入队记录。
	if err := f.Node.Bindings.Revoke(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.OnDeviceBindingRevoked(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	_, _, err := f.Node.Ledger.Requeue(ctx, dwtest.Recipient, "m-revoked", dwtest.DeviceA)
	if !errors.Is(err, ledger.ErrNotRequeueable) {
		t.Fatalf("目标断言失败: 因撤销而失效的队列被直调补件复活了（err=%v）", err)
	}
	rec, err := f.Node.Ledger.EnqueueReceiptOf(ctx, dwtest.Recipient, "m-revoked", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if !rec.Invalidated {
		t.Fatal("目标断言失败: 那条记录被改回可用了")
	}
	if got := mustState(t, f, "m-revoked"); got != ledger.Accepted {
		t.Fatalf("撤销之后该主体无可用队列，应为 accepted，实为 %s", got)
	}
}

// TestR7_P14_ReconcileCannotBypassEligibilityOrRoute 核第四条：
// 对账不得绕过在线资格与可信路由直接进 given。
func TestR7_P14_ReconcileCannotBypassEligibilityOrRoute(t *testing.T) {
	ctx := context.Background()

	t.Run("没有可信路由就不交接", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-noroute", "d-noroute", "")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-noroute",
			dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		sink := newIdempotentSink()
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-noroute",
			dwtest.AgentID, ledger.NewLocalAuthority(f.Node.Ledger), nil,
			sink, denyAll{reason: "本机没有这条键上的路由规则"})
		if err != nil {
			t.Fatal(err)
		}
		if res.Segment.State == ledger.Given {
			t.Fatal("目标断言失败: 没有可信路由，对账却直接进了 given")
		}
		if d, _ := sink.counts(); d != 0 {
			t.Fatalf("目标断言失败: 没有可信路由却投给了下游 %d 次", d)
		}
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-noroute"); n != 0 {
			t.Fatalf("目标断言失败: 留下了 %d 份交接凭据", n)
		}
	})

	t.Run("没有投递面就不交接", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		accept(t, f, "m-nogate", "d-nogate", "")
		if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-nogate",
			dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		// 🔴 不传闸门＝拒绝交接，不是「默认放行」。
		res, err := f.Node.Ledger.Reconcile(ctx, dwtest.Recipient, "m-nogate",
			dwtest.AgentID, ledger.NewLocalAuthority(f.Node.Ledger), nil,
			newIdempotentSink(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if res.Segment.State == ledger.Given {
			t.Fatal("目标断言失败: 没有闸门，对账却直接进了 given")
		}
	})
}

// allowAll 是一个放行一切的交接闸门（只给「闸门不是本用例被测对象」的场景用）。
type allowAll struct{}

func (allowAll) MayHandoff(_ context.Context, _, _, _ string) (string, bool, string, error) {
	return dwtest.AgentID, true, "", nil
}

// denyAll 是一个拒绝一切的交接闸门。
type denyAll struct{ reason string }

func (d denyAll) MayHandoff(_ context.Context, _, _, _ string) (string, bool, string, error) {
	return "", false, d.reason, nil
}
