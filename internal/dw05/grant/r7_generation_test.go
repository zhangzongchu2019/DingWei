package grant_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/grant"
)

// TestR7_P03_NextGenerationComesFromTheRecordAtThatOID 核：
// 下一代**必须从原 OID 所指的那条记录**推导，不能只比调用方自报的两个代际。
func TestR7_P03_NextGenerationComesFromTheRecordAtThatOID(t *testing.T) {
	ctx := context.Background()
	cas := grant.GitRefCAS{Dir: bareRepo(t)}
	b := grant.NewBroker(cas)

	// 推到代际 3。
	if _, err := b.Acquire(ctx, key(), "region-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Regrant(ctx, key(), "region-b"); err != nil {
		t.Fatal(err)
	}
	third, err := b.Regrant(ctx, key(), "region-c")
	if err != nil {
		t.Fatal(err)
	}
	if third.Generation != 3 {
		t.Fatalf("前提不成立：当前代际应为 3，实为 %d", third.Generation)
	}
	cur, ver, err := b.Read(ctx, key())
	if err != nil {
		t.Fatal(err)
	}
	if cur.Generation != 3 {
		t.Fatalf("前提不成立：读回来的代际应为 3，实为 %d", cur.Generation)
	}

	// 拿着**当前**版本，却自报一个过期的代际，想把代际写回 2。
	err = b.CompareAndSwapGeneration(ctx, key(), ver, 1,
		grant.Record{Holder: "region-a", Generation: 2})
	if err == nil {
		back, _, _ := b.Read(ctx, key())
		t.Fatalf("目标断言失败: 代际从 3 被写回了 %d（持有者 %s）",
			back.Generation, back.Holder)
	}
	if !errors.Is(err, grant.ErrGenerationMismatch) {
		t.Fatalf("自报代际与原 OID 所指记录不符，应判代际不符，实为 %v", err)
	}
	// 记录没被动过。
	after, _, err := b.Read(ctx, key())
	if err != nil {
		t.Fatal(err)
	}
	if after != cur {
		t.Fatalf("被拒之后记录变了: %+v → %+v", cur, after)
	}

	// 正路：按原 OID 所指那条记录推导出来的下一代（3+1=4）照常写得进去。
	if err := b.CompareAndSwapGeneration(ctx, key(), ver, cur.Generation,
		grant.Record{Holder: "region-a", Generation: 4}); err != nil {
		t.Fatalf("按原记录推导出的下一代应写得进去: %v", err)
	}
	final, _, err := b.Read(ctx, key())
	if err != nil {
		t.Fatal(err)
	}
	if final.Generation != 4 || final.Holder != "region-a" {
		t.Fatalf("置换结果不对: %+v", final)
	}
}

// TestR7_P03_UnknownReceiptStaysReadOnlyAndReturnsGeneration 核：
// 回执未知那一路继续只读、返回当前代际，后续操作绑定该代际。
func TestR7_P03_UnknownReceiptStaysReadOnlyAndReturnsGeneration(t *testing.T) {
	ctx := context.Background()
	dir := bareRepo(t)
	if _, err := grant.NewBroker(grant.GitRefCAS{Dir: dir}).
		Acquire(ctx, key(), "region-a"); err != nil {
		t.Fatal(err)
	}
	rec := newRecordingCAS(grant.GitRefCAS{Dir: dir})
	b := grant.NewBroker(rec)

	got, err := b.ResolveUnknownReceipt(withCaller(ctx, "region-a"), key(), "region-a")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Granted {
		t.Fatalf("读到自己应判已授予: %+v", got)
	}
	if got.Record.Generation != 1 {
		t.Fatalf("查证必须回出当前代际，实为 %d", got.Record.Generation)
	}
	if got.Version == grant.NoVersion {
		t.Fatal("查证必须回出当前版本，后续操作要绑定它")
	}
	calls := rec.callsOf("region-a")
	if calls.writes != 0 {
		t.Fatalf("查证路径上必须零写，实为 %d", calls.writes)
	}

	// 后续操作绑定查证回来的那个代际与版本。
	if err := b.CompareAndSwapGeneration(ctx, key(), got.Version,
		got.Record.Generation, grant.Record{Holder: "region-a", Generation: 2}); err != nil {
		t.Fatalf("绑定查证结果的后续操作应成功: %v", err)
	}
}
