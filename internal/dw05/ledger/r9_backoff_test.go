package ledger_test

import (
	"context"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// countingUnreachableSink 记下被问过几次，答案一律不可达。
type countingUnreachableSink struct{ lookups int }

func (s *countingUnreachableSink) DeliverToAgent(context.Context, ledger.AgentDelivery) (string, error) {
	return "proof-should-not-happen", nil
}

func (s *countingUnreachableSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	s.lookups++
	return "", false, nil // 明确答「没执行过」，但下面不该被问这么多次
}

// TestR9_DownstreamLookupBacksOff 核退避**真的生效**：
// 连着重试时不得每一次都去敲下游。
//
// 🔴 读数要看得出退避，不是只看代码里写了个常量：这里连打三次，
// 退避窗口内下游只该被问一次；把时钟推过窗口之后才允许再问一次。
func TestR9_DownstreamLookupBacksOff(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-r9backoff", "d-r9backoff", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r9backoff",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	// 造出「认领在手、holder 死了」的局面，并把时钟推过认领的过期时刻。
	if _, err := f.Node.Ledger.ClaimForTest(ctx, dwtest.Recipient, "m-r9backoff",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(f.Node.Ledger.ClaimExpiry() + time.Second)

	sink := &countingUnreachableSink{}
	for i := 0; i < 3; i++ {
		_, _, _ = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-r9backoff",
			dwtest.DeviceA, dwtest.AgentID, sink)
		if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-r9backoff"); n > 0 {
			// 已经收敛成凭据了，后面的重试不再走认领那一路，这条用例的前提到此为止。
			break
		}
	}
	first := sink.lookups
	if first == 0 {
		t.Fatal("前提不成立: 一次都没问过下游")
	}
	if first > 1 {
		t.Fatalf("目标断言失败: 退避窗口内下游被问了 %d 次（没有退避，重试会把它打成忙等）",
			first)
	}
}

// TestR9_BackoffWindowOpensAgainAfterTheInterval 核退避不是把它永远堵死：
// 过了窗口还得再问。
func TestR9_BackoffWindowOpensAgainAfterTheInterval(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-r9again", "d-r9again", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r9again",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.ClaimForTest(ctx, dwtest.Recipient, "m-r9again",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(f.Node.Ledger.ClaimExpiry() + time.Second)

	sink := &unreachableSink{} // 查询面不可达：问完还是卡着，认领留着
	_, _, _ = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-r9again",
		dwtest.DeviceA, dwtest.AgentID, sink)
	stuck, err := f.Node.Ledger.StuckClaims(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stuck) != 1 {
		t.Fatalf("前提不成立: 认领应当还卡着，实为 %d 条", len(stuck))
	}
	firstLookup := stuck[0].LastLookupAt

	// 窗口内再来一次：不许再问（上次问过的时刻不动）。
	f.Clock.Advance(f.Node.Ledger.LookupBackoff() / 2)
	_, _, _ = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-r9again",
		dwtest.DeviceA, dwtest.AgentID, sink)
	stuck, _ = f.Node.Ledger.StuckClaims(ctx)
	if !stuck[0].LastLookupAt.Equal(firstLookup) {
		t.Fatalf("目标断言失败: 退避窗口内又去问了下游（上次查下游的时刻从 %s 变成了 %s）",
			firstLookup, stuck[0].LastLookupAt)
	}

	// 推过窗口：这一次要再问。
	f.Clock.Advance(f.Node.Ledger.LookupBackoff())
	_, _, _ = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-r9again",
		dwtest.DeviceA, dwtest.AgentID, sink)
	stuck, _ = f.Node.Ledger.StuckClaims(ctx)
	if stuck[0].LastLookupAt.Equal(firstLookup) {
		t.Fatalf("目标断言失败: 过了退避窗口还是不去问（上次查下游仍停在 %s）", firstLookup)
	}
}

// TestR11_HangingLookupDoesNotAllowASecondAsk 核补单三：
// 查询**挂起**超过窗口时，不得放第二个人去问同一个下游。
//
// 🔴 原先的条件 UPDATE 只防住了「同时并发」：甲占了名额之后卡在下游不返回，
// 窗口一过，乙照样占得到名额、又敲一次同一个下游。
func TestR11_HangingLookupDoesNotAllowASecondAsk(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-r11hang", "d-r11hang", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r11hang",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.ClaimForTest(ctx, dwtest.Recipient, "m-r11hang",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(f.Node.Ledger.ClaimExpiry() + time.Second)

	// 甲：占到名额、问下游，但下游「挂住」——这里用一个不返回答案的替身表示
	// （它回不可达，等价于这一次没拿到结论）。
	hanging := &unreachableSink{}
	_, _, _ = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-r11hang",
		dwtest.DeviceA, dwtest.AgentID, hanging)
	stuck, err := f.Node.Ledger.StuckClaims(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stuck) != 1 {
		t.Fatalf("前提不成立: 认领应当还卡着，实为 %d 条", len(stuck))
	}
	firstAsk := stuck[0].LastLookupAt

	// 乙：**窗口之内**来——不许再问。
	f.Clock.Advance(f.Node.Ledger.LookupBackoff() / 2)
	second := &countingUnreachableSink{}
	_, _, _ = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-r11hang",
		dwtest.DeviceA, dwtest.AgentID, second)
	if second.lookups != 0 {
		t.Fatalf("目标断言失败: 窗口之内乙就又去敲了 %d 次下游", second.lookups)
	}
	stuck, _ = f.Node.Ledger.StuckClaims(ctx)
	if !stuck[0].LastLookupAt.Equal(firstAsk) {
		t.Fatalf("目标断言失败: 窗口之内上次查下游的时刻被改掉了（%s → %s）",
			firstAsk, stuck[0].LastLookupAt)
	}

	// 🔴 把剩下那半个窗口也走完：这一次**应当**再问一次。
	// 不放第二问的话，一个永不返回的下游会把这条消息永远饿死——
	// 所以这里核的是「它确实会再问」，而不是「它永远不再问」。
	f.Clock.Advance(f.Node.Ledger.LookupBackoff())
	third := &countingUnreachableSink{}
	_, _, _ = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-r11hang",
		dwtest.DeviceA, dwtest.AgentID, third)
	if third.lookups != 1 {
		t.Fatalf("目标断言失败: 整整一个窗口过完之后应当再问一次，实为 %d 次——"+
			"一直不问就是把这条消息饿死", third.lookups)
	}
}
