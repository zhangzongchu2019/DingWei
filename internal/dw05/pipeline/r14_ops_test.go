package pipeline_test

import (
	"context"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

func TestR14_OpsCanListLocalDevicesWithProvenance(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)

	// 甲：常规登录登记进来的那台（册行在先）。
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r14ops-a", []byte("正文"), nil)); err != nil {
		t.Fatal(err)
	}
	// 乙：册丢了、靠历史证据在事务里自愈补回来的那台。
	f.Clock.Advance(time.Second)
	dropLocalRow(t, f)
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r14ops-b", []byte("后来的一条"), nil)); err != nil {
		t.Fatal(err)
	}

	list, err := f.Node.ListLocalDevices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("目标断言失败: ops 口子应列出本机那 1 台设备，实为 %d 条: %+v",
			len(list), list)
	}
	rec := list[0]
	if rec.DeviceID != dwtest.DeviceA || rec.Principal == "" {
		t.Fatalf("目标断言失败: 列出来的那一行对不上: %+v", rec)
	}
	if rec.Basis != pipeline.LocalBasisHistory {
		t.Fatalf("[DW05-MUT-T-R14O] 目标断言失败: 这一行是靠历史证据自愈补回来的，"+
			"册上记的依据却是 %q——ops 据此判断该清谁，记不下来就无从判断", rec.Basis)
	}
	if rec.EvidenceMS <= 0 {
		t.Fatalf("目标断言失败: 没记下当初那条证据的时刻: %+v", rec)
	}
	if rec.RegisteredMS <= 0 {
		t.Fatalf("目标断言失败: 没记下登记时刻: %+v", rec)
	}

	// 已知边界的读数：历史证据**全清**之后，下一条仍仅凭册行放行——
	// 注册不再回看证据。这一条照实固定下来，省得以后把它当缺陷重新「发现」一次。
	if _, err := f.Node.Bridge.Exec(ctx, `DELETE FROM dw05_inbox_receipts`); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r14ops-c", []byte("再后来的一条"), nil)); err != nil {
		t.Fatalf("已知边界: 册行在手时不再回看历史证据，这一条应当照常受理: %v", err)
	}

	// 清理那条路仍然在：keep 回 false 的那些会被清掉（这里把它判成别机的）。
	removed, err := f.Node.PurgeForeignLocalDevices(ctx,
		func(_, device string) bool { return device != dwtest.DeviceA })
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 1 {
		t.Fatalf("目标断言失败: 清理口子应当清掉 1 行，实为 %d（%v）", len(removed), removed)
	}
	after, err := f.Node.ListLocalDevices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 0 {
		t.Fatalf("目标断言失败: 清理之后册上还剩 %d 行: %+v", len(after), after)
	}
}
