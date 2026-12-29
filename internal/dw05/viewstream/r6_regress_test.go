package viewstream_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/viewstream"
)

func TestR6RegressP15AckBeyondStream(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	const sess = "sess-prefix"

	// 流上一条事件都还没有，客户端却确认到了 5：必须被拒。
	err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientWeb, 5)
	if !errors.Is(err, viewstream.ErrAckBeyondStream) {
		t.Fatalf("[DW05-MUT-T-39] 目标断言失败: 空流上确认到 5 竟被接受（err=%v）", err)
	}
	// 被拒之后游标不该被动过。
	if _, err := f.Node.Stream.Resume(ctx, sess, viewstream.ClientWeb); !errors.Is(
		err, viewstream.ErrNoCursor) {
		t.Fatalf("被拒的 ACK 不得写游标，实为 %v", err)
	}
	// 随后真的发出 3 条。
	for i := 0; i < 3; i++ {
		if _, err := f.Node.Stream.Append(ctx, sess, "delivery.state", "p"); err != nil {
			t.Fatal(err)
		}
	}
	evs, resume, err2 := f.Node.Stream.ReadFrom(ctx, sess, viewstream.ClientWeb, 0)
	if err2 != nil {
		t.Fatal(err2)
	}
	if len(evs) != 3 {
		t.Fatalf("目标断言失败: 超前 ACK 让续读漏掉事件，resume=%d 只读到 %d 条（应为 3 条）",
			resume, len(evs))
	}
}

// TestR6P15AckWithinStreamIsAccepted 是上一条的正例：确认到**已发出**的位置
// 照常被接受，续读从那之后继续。
func TestR6P15AckWithinStreamIsAccepted(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	const sess = "sess-within"
	for i := 0; i < 3; i++ {
		if _, err := f.Node.Stream.Append(ctx, sess, "delivery.state", "p"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := f.Node.Stream.ReadFrom(ctx, sess, viewstream.ClientWeb, 0); err != nil {
		t.Fatal(err)
	}
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientWeb, 2); err != nil {
		t.Fatalf("确认到已收到的位置不该被拒: %v", err)
	}
	evs, resume, err := f.Node.Stream.ReadFrom(ctx, sess, viewstream.ClientWeb, 0)
	if err != nil {
		t.Fatal(err)
	}
	if resume != 2 || len(evs) != 1 || evs[0].Seq != 3 {
		t.Fatalf("应从 2 之后续读到第 3 条，实为 resume=%d 共 %d 条", resume, len(evs))
	}
	// 刚好确认到最后一条也允许。
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientWeb, 3); err != nil {
		t.Fatalf("确认到最后一条不该被拒: %v", err)
	}
	// 再往前一格就不行了。
	if err := f.Node.Stream.Ack(ctx, sess, viewstream.ClientWeb, 4); !errors.Is(
		err, viewstream.ErrAckBeyondStream) {
		t.Fatalf("超出一格必须被拒，实为 %v", err)
	}
}
