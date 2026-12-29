package ledger_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// unreachableSink 的下游查询面一直不可达（holder 死了、下游也问不着）。
type unreachableSink struct{ delivered int }

func (s *unreachableSink) DeliverToAgent(context.Context, ledger.AgentDelivery) (string, error) {
	s.delivered++
	return "proof-should-not-happen", nil
}

func (s *unreachableSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, errors.New("下游查询面不可达")
}

// TestR8_StuckClaimIsVisibleAndNeverAutoReleased 核两件一起：
// 认领超期之后**不自动释放**，但它必须**看得见**。
func TestR8_StuckClaimIsVisibleAndNeverAutoReleased(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-stuck", "d-stuck", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-stuck",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	// 造出「认领在手、holder 死了、凭据没写出来」这个局面。
	holder, err := f.Node.Ledger.ClaimForTest(ctx, dwtest.Recipient, "m-stuck",
		dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if holder == "" {
		t.Fatal("前提不成立: 没抢到认领")
	}

	// 还没超期时：看不见「卡住」，因为它本来就可能只是在投递途中。
	stuck, err := f.Node.Ledger.StuckClaims(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stuck) != 0 {
		t.Fatalf("没超期的认领不该被报成卡住: %+v", stuck)
	}

	// 把时钟推过认领的过期时刻。
	f.Clock.Advance(f.Node.Ledger.ClaimExpiry() + time.Second)

	sink := &unreachableSink{}
	_, _, err = f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-stuck",
		dwtest.DeviceA, dwtest.AgentID, sink)
	if err == nil {
		t.Fatal("目标断言失败: 下游问不着时这一次交接不该报成功")
	}
	if sink.delivered != 0 {
		t.Fatalf("目标断言失败: 下游问不着却投了 %d 次（到点就放＝重复交接）",
			sink.delivered)
	}
	if n, _ := f.Node.Ledger.HandoffCount(ctx, dwtest.Recipient, "m-stuck"); n != 0 {
		t.Fatalf("目标断言失败: 留下了 %d 份凭据", n)
	}

	// 但它必须看得见：哪条消息、holder 是谁、什么时候认领的、上次问下游是什么时候。
	stuck, err = f.Node.Ledger.StuckClaims(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stuck) != 1 {
		t.Fatalf("目标断言失败: 超期的认领必须看得见，实为 %d 条", len(stuck))
	}
	c := stuck[0]
	if c.MessageID != "m-stuck" || c.Recipient != dwtest.Recipient {
		t.Fatalf("卡住的认领要报出是哪条消息: %+v", c)
	}
	if c.DeviceID == "" || c.HolderFingerprint == "" {
		t.Fatalf("要报出 holder 是谁: %+v", c)
	}
	// 🔴 令牌本身不得出现在这个只读口子里：露出去等于把「谁持有」变成
	// 「谁都能冒充持有」。
	for name, field := range map[string]string{
		"Recipient": c.Recipient, "MessageID": c.MessageID,
		"DeviceID": c.DeviceID, "HolderFingerprint": c.HolderFingerprint,
	} {
		if strings.Contains(field, holder) {
			t.Fatalf("目标断言失败: 只读展示口子的 %s 里含有认领令牌: %q", name, field)
		}
	}
	if c.ClaimedAt.IsZero() || c.ExpiresAt.IsZero() {
		t.Fatalf("要报出认领与过期时刻: %+v", c)
	}
	if c.LastLookupAt.IsZero() {
		t.Fatalf("目标断言失败: 上次问下游的时刻没记下来: %+v", c)
	}
}

// TestR8_ExpiredClaimConvergesWhenDownstreamAnswers 核超期之后那一路的正例：
// 下游问得着且答「已执行」时，补出凭据收敛，不再投第二次。
func TestR8_ExpiredClaimConvergesWhenDownstreamAnswers(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-conv", "d-conv", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-conv",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Ledger.ClaimForTest(ctx, dwtest.Recipient, "m-conv",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(f.Node.Ledger.ClaimExpiry() + time.Second)

	// 下游其实已经执行过了（holder 投出去之后才死的）。
	sink := newIdempotentSink()
	if _, err := sink.DeliverToAgent(ctx, ledger.AgentDelivery{
		Recipient: dwtest.Recipient, MessageID: "m-conv", DeviceID: dwtest.DeviceA,
	}); err != nil {
		t.Fatal(err)
	}
	before, _ := sink.counts()

	rec, _, err := f.Node.Ledger.HandoffWithProof(ctx, dwtest.Recipient, "m-conv",
		dwtest.DeviceA, dwtest.AgentID, sink)
	if err != nil {
		t.Fatalf("下游答「已执行」时应当收敛: %v", err)
	}
	if rec.Proof == "" {
		t.Fatal("收敛必须带下游那份证据")
	}
	after, _ := sink.counts()
	if after != before {
		t.Fatalf("目标断言失败: 收敛那一路又投了一次（%d → %d）", before, after)
	}
	if got := mustState(t, f, "m-conv"); got != ledger.Given {
		t.Fatalf("收敛之后应为 given，实为 %s", got)
	}
	// 凭据在手，认领随之结清，也就不再是「卡住」。
	stuck, err := f.Node.Ledger.StuckClaims(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stuck) != 0 {
		t.Fatalf("收敛之后不该还有卡住的认领: %+v", stuck)
	}
}

// TestR8_ClaimTokenHasNoFallback 核令牌生成：取不到随机数就失败，不给回退。
func TestR8_ClaimTokenHasNoFallback(t *testing.T) {
	l := dwtest.NewFixture(t).Node.Ledger

	// 一、正常那一路：两枚令牌不同、长度是 16 字节的十六进制（32 个字符）。
	first, err := l.NewClaimTokenForTest()
	if err != nil {
		t.Fatalf("前提不成立: 正常情况下应当取得到令牌: %v", err)
	}
	second, err := l.NewClaimTokenForTest()
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatalf("[DW05-MUT-T-R21Td] 目标断言失败: 两枚令牌一模一样（%q）——"+
			"确定性的令牌跨机会撞，一撞两台都以为自己持有", first)
	}
	if len(first) != 32 {
		t.Fatalf("目标断言失败: 令牌应是 16 字节的十六进制（32 字符），实为 %d 字符: %q",
			len(first), first)
	}

	// 二、取不到随机数那一路：**必须失败，不许给回退值**。
	boom := errors.New("随机数源坏了")
	restore := ledger.SwapRandReadForTest(func([]byte) (int, error) { return 0, boom })
	defer restore()

	tok, err := l.NewClaimTokenForTest()
	if err == nil {
		t.Fatalf("[DW05-MUT-T-R21T] 目标断言失败: 随机数源坏了，却仍回出了令牌 %q——"+
			"回退到确定值理论上会跨机撞令牌，比「这一次拿不到令牌」严重得多", tok)
	}
	if tok != "" {
		t.Fatalf("[DW05-MUT-T-R21Tv] 目标断言失败: 回错的同时还带回了一个令牌 %q", tok)
	}
	if !errors.Is(err, boom) {
		t.Fatalf("目标断言失败: 回出来的不是随机数源那个原错误: %v", err)
	}

	// 三、抢认领那一路跟着失败——不许因为取不到令牌就走别的路子把认领拿下。
	if _, cerr := l.ClaimForTest(context.Background(), dwtest.Recipient,
		"m-r21token", dwtest.DeviceA); cerr == nil {
		t.Fatal("[DW05-MUT-T-R21Tc] 目标断言失败: 取不到令牌时，抢认领仍然成功了")
	}
}
