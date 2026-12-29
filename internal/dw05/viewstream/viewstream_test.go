package viewstream_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/viewstream"
)

const session = "sess-1"

func seed(t *testing.T, f *dwtest.Fixture, n int) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < n; i++ {
		if _, err := f.Node.Stream.Append(ctx, session, "delivery.state", "payload"); err != nil {
			t.Fatalf("追加第 %d 条: %v", i, err)
		}
	}
}

// TestVP001_S01_ThreeClientsReadOneStream 核 S01：三端读同一条流，
// 事件集合与顺序一致，不各自另起一套轮询接口。
func TestVP001_S01_ThreeClientsReadOneStream(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	seed(t, f, 5)

	var first []viewstream.Event
	for _, client := range []string{viewstream.ClientWeb, viewstream.ClientCLI,
		viewstream.ClientMobile} {
		evs, resume, err := f.Node.Stream.ReadFrom(ctx, session, client, 0)
		if err != nil {
			t.Fatalf("%s 读流: %v", client, err)
		}
		if resume != 0 {
			t.Fatalf("%s 首次读 resume 位置应为 0，实为 %d", client, resume)
		}
		if first == nil {
			first = evs
			continue
		}
		if len(evs) != len(first) {
			t.Fatalf("%s 读到 %d 条，第一端读到 %d 条", client, len(evs), len(first))
		}
		for i := range evs {
			if evs[i].Seq != first[i].Seq || evs[i].Kind != first[i].Kind {
				t.Fatalf("%s 第 %d 条与第一端不一致: %+v vs %+v",
					client, i, evs[i], first[i])
			}
		}
	}
	n, err := f.Node.Stream.Count(ctx, session)
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("一个会话只该有一条流共 5 条事件，实为 %d", n)
	}
}

// TestVP001_S02_ResumeNoReplayNoGap 核 S02：从确认位置之后继续推，
// 不重放已确认的部分、不留空档。
func TestVP001_S02_ResumeNoReplayNoGap(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	seed(t, f, 5)

	evs, _, err := f.Node.Stream.ReadFrom(ctx, session, viewstream.ClientWeb, 0)
	if err != nil {
		t.Fatal(err)
	}
	// 确认到第 3 条。
	if err := f.Node.Stream.Ack(ctx, session, viewstream.ClientWeb, evs[2].Seq); err != nil {
		t.Fatal(err)
	}
	seed(t, f, 2) // 断线期间又来了两条

	again, resume, err := f.Node.Stream.ReadFrom(ctx, session, viewstream.ClientWeb, 0)
	if err != nil {
		t.Fatal(err)
	}
	if resume != evs[2].Seq {
		t.Fatalf("resume 位置应为 %d，实为 %d", evs[2].Seq, resume)
	}
	if len(again) != 4 {
		t.Fatalf("[DW05-MUT-T-35] 应续读 4 条（原剩 2 条 + 新来 2 条），实为 %d", len(again))
	}
	// 不重放：读回来的第一条必须严格大于已确认位置。
	if again[0].Seq <= resume {
		t.Fatalf("重放了已确认的部分: 第一条 seq=%d，已确认 %d", again[0].Seq, resume)
	}
	// 不留空档：序号连续。
	for i := 1; i < len(again); i++ {
		if again[i].Seq != again[i-1].Seq+1 {
			t.Fatalf("留下了空档: %d 之后是 %d", again[i-1].Seq, again[i].Seq)
		}
	}
}

// TestVP001_S03_BackgroundThenForeground 核 S03：切后台回前台按自己最后
// 确认的位置补齐，不全量重拉、不丢事件。
func TestVP001_S03_BackgroundThenForeground(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	seed(t, f, 3)
	evs, _, err := f.Node.Stream.ReadFrom(ctx, session, viewstream.ClientMobile, 0)
	if err != nil {
		t.Fatal(err)
	}
	last := evs[len(evs)-1].Seq
	if err := f.Node.Stream.Ack(ctx, session, viewstream.ClientMobile, last); err != nil {
		t.Fatal(err)
	}

	seed(t, f, 4) // 在后台期间来了四条
	back, resume, err := f.Node.Stream.ReadFrom(ctx, session, viewstream.ClientMobile, 0)
	if err != nil {
		t.Fatal(err)
	}
	if resume != last {
		t.Fatalf("resume 位置被改了: %d", resume)
	}
	if len(back) != 4 {
		t.Fatalf("应只补齐期间的 4 条（不全量重拉），实为 %d", len(back))
	}
}

// TestVP001_S08_ResumeAuthorityIsServerSide 核 S08：bridge 重启后从**流带来的**
// 位置继续，不以本地另存的位置为准。
func TestVP001_S08_ResumeAuthorityIsServerSide(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	seed(t, f, 4)
	evs, _, err := f.Node.Stream.ReadFrom(ctx, session, viewstream.ClientBridge, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Node.Stream.Ack(ctx, session, viewstream.ClientBridge, evs[1].Seq); err != nil {
		t.Fatal(err)
	}

	// 「重启」＝换一个指向同一个库的新 Stream。位置在服务端，所以它还在。
	restarted := viewstream.New(f.Node.Hub, f.Clock)
	after, resume, err := restarted.ReadFrom(ctx, session, viewstream.ClientBridge, 0)
	if err != nil {
		t.Fatal(err)
	}
	if resume != evs[1].Seq {
		t.Fatalf("重启后 resume 位置应仍为 %d，实为 %d", evs[1].Seq, resume)
	}
	if len(after) != 2 {
		t.Fatalf("重启后应续读 2 条，实为 %d（既不重放也无空档）", len(after))
	}

	// 🔴 本包没有任何接受客户端自报位置的入口：ReadFrom 的签名里就没有那个参数。
	// 迟到的、更小的 ack 也不会把位置往回拨。
	if err := restarted.Ack(ctx, session, viewstream.ClientBridge, 0); err != nil {
		t.Fatal(err)
	}
	seq, err := restarted.Resume(ctx, session, viewstream.ClientBridge)
	if err != nil {
		t.Fatal(err)
	}
	if seq != evs[1].Seq {
		t.Fatalf("迟到的小 ack 把位置拨回去了: %d", seq)
	}
}

// TestResumeWithoutCursor 核「还没确认过任何位置」与「确认到 0」可区分。
func TestResumeWithoutCursor(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	if _, err := f.Node.Stream.Resume(ctx, session, viewstream.ClientWeb); !errors.Is(err, viewstream.ErrNoCursor) {
		t.Fatalf("没有游标时应给出可区分的 ErrNoCursor，实为 %v", err)
	}
	if err := f.Node.Stream.Ack(ctx, session, viewstream.ClientWeb, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Node.Stream.Resume(ctx, session, viewstream.ClientWeb); err != nil {
		t.Fatalf("确认到 0 之后应查得到: %v", err)
	}
}

// TestSeqIsPerSessionNotGlobal 核「序号是会话内的，不是全局序号」。
//
// 🔴 主干 MUST NOT 引入全局序号（DW05-DL-003 正文）。
func TestSeqIsPerSessionNotGlobal(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	a, err := f.Node.Stream.Append(ctx, "sess-a", "k", "p")
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.Node.Stream.Append(ctx, "sess-b", "k", "p")
	if err != nil {
		t.Fatal(err)
	}
	if a != 1 || b != 1 {
		t.Fatalf("两个会话各自从 1 起，实为 %d 与 %d（像是全局序号）", a, b)
	}
}
