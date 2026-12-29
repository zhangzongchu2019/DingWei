package viewstream_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/viewstream"
)

// —— 游标上界按「这个客户端实际收到了多少」算 ——

// TestR7_P15_AckBoundedByWhatThisClientReceived 核要害：
// ACK 的上界是**这个客户端实际被投到的那一条**，不是会话上已发出的最后一条。
func TestR7_P15_AckBoundedByWhatThisClientReceived(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	const sess = "sess-delivered"
	for i := 0; i < 5; i++ {
		if _, err := f.Node.Stream.Append(ctx, sess, "delivery.state", "p"); err != nil {
			t.Fatal(err)
		}
	}

	// 这个客户端只被投了前两条。
	evs, _, err := f.Node.Stream.ReadFrom(ctx, sess, viewstream.ClientWeb, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 2 || evs[1].Seq != 2 {
		t.Fatalf("前提不成立：应只收到前两条，实为 %+v", evs)
	}

	// 确认到第三条：它压根没收到过，必须被拒。
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientWeb, 3); !errors.Is(
		err, viewstream.ErrAckBeyondStream) {
		t.Fatalf("[DW05-MUT-T-P15b] 目标断言失败: 客户端确认到了它从未收到的第 3 条（err=%v）", err)
	}
	// 被拒之后游标不许动：这个客户端还没确认过任何位置。
	if cur, err := f.Node.Stream.Resume(ctx, sess, viewstream.ClientWeb); !errors.Is(
		err, viewstream.ErrNoCursor) || cur != 0 {
		t.Fatalf("被拒的 ACK 不得写游标，实为 cur=%d err=%v", cur, err)
	}
	// 确认到它真的收到的第二条：照常接受。
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientWeb, 2); err != nil {
		t.Fatalf("确认到实际收到的位置不该被拒: %v", err)
	}

	// 另一个客户端一条都没收到：连第一条都不能确认。
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientCLI, 1); !errors.Is(
		err, viewstream.ErrAckBeyondStream) {
		t.Fatalf("目标断言失败: 没收到任何事件的客户端确认到了第 1 条（err=%v）", err)
	}

	// 续读剩下三条之后，上界随之前进。
	rest, resume, err := f.Node.Stream.ReadFrom(ctx, sess, viewstream.ClientWeb, 0)
	if err != nil {
		t.Fatal(err)
	}
	if resume != 2 || len(rest) != 3 {
		t.Fatalf("应从 2 之后续读到三条，实为 resume=%d 共 %d 条", resume, len(rest))
	}
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientWeb, 5); err != nil {
		t.Fatalf("收到之后确认到第 5 条不该被拒: %v", err)
	}
	// 上界是**每个客户端各自**的：甲读过不代表乙读过。
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientCLI, 5); !errors.Is(
		err, viewstream.ErrAckBeyondStream) {
		t.Fatalf("目标断言失败: 上界被算成了全会话共用（err=%v）", err)
	}
}

// TestR7_P15_DeliveredBoundIsServerSide 核这个上界的权威也在服务端：
// 客户端没有任何入口可以自报「我收到了多少」。
func TestR7_P15_DeliveredBoundIsServerSide(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	const sess = "sess-bound"
	for i := 0; i < 3; i++ {
		if _, err := f.Node.Stream.Append(ctx, sess, "delivery.state", "p"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := f.Node.Stream.ReadFrom(ctx, sess, viewstream.ClientWeb, 0); err != nil {
		t.Fatal(err)
	}
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientMobile, 3); !errors.Is(
		err, viewstream.ErrAckBeyondStream) {
		t.Fatalf("目标断言失败: 别的客户端取过，这个客户端的上界也被推上去了（err=%v）", err)
	}
	got, err := f.Node.Stream.Delivered(ctx, sess, viewstream.ClientMobile)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("这个客户端还没被投过，上界应为 0，实为 %d", got)
	}
}
