package pipeline_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// TestR10_LocalDeviceHasAProductRegistrationPath 核要害：
// 登记这件事必须有**产品路径**，不能只有夹具和测试在调。
func TestR10_LocalDeviceHasAProductRegistrationPath(t *testing.T) {
	ctx := context.Background()

	t.Run("登录时登记", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		// 先把册清空，模拟「升上来的老库里压根没有这张表的内容」。
		if _, err := f.Node.Bridge.Exec(ctx, `DELETE FROM dw05_local_devices`); err != nil {
			t.Fatal(err)
		}
		if err := f.Node.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
			t.Fatal(err)
		}
		ok, err := f.Node.ServesDevice(ctx, dwtest.Recipient, dwtest.DeviceA)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatal("目标断言失败: 登录之后册里仍然没有这台设备——" +
				"产品路径上没人登记，守卫就会把合法交接全锁死")
		}
	})

	t.Run("绑定时登记", func(t *testing.T) {
		f := dwtest.NewFixture(t)
		if _, err := f.Node.Bridge.Exec(ctx, `DELETE FROM dw05_local_devices`); err != nil {
			t.Fatal(err)
		}
		rec, err := f.Node.Bindings.Get(ctx, dwtest.Recipient, dwtest.DeviceA)
		if err != nil {
			t.Fatal(err)
		}
		rec.DeviceID = "dev-newly-bound"
		if err := f.Node.BindDevice(ctx, rec); err != nil {
			t.Fatal(err)
		}
		ok, err := f.Node.ServesDevice(ctx, dwtest.Recipient, "dev-newly-bound")
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatal("目标断言失败: 绑定之后册里仍然没有这台设备")
		}
	})
}

// TestR10_MissingRegistryEntryIsDistinctFromForeignDevice 核那两种情形分得开：
// 「册里没有这台设备」与「这台设备属于别的机器」不是一回事。
func TestR10_MissingRegistryEntryIsDistinctFromForeignDevice(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	f.Node.AgentSink = newCountingLookupSink()

	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r10earlier", []byte("更早的一条"), nil)); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	accept8(t, f, "m-r10missing")
	accept8(t, f, "m-r10foreign")
	if _, err := f.Node.Bridge.Exec(ctx,
		`DELETE FROM dw05_local_devices WHERE device_id = ?`, dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	agent, permitted, reason, err := f.Node.Gate().MayHandoff(ctx, dwtest.Recipient,
		"m-r10missing", dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if !permitted {
		t.Fatalf("目标断言失败: 册里缺一条就把一台**在册、在线、归本机**的设备"+
			"挡死了（原因 %q）——那是把正常投递锁死，不是守住跨机边界", reason)
	}
	if agent == "" {
		t.Fatal("放行就要给出 agent")
	}
	// 自愈之后册里应当补上了。
	ok, err := f.Node.ServesDevice(ctx, dwtest.Recipient, dwtest.DeviceA)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("目标断言失败: 自愈那一路没有把册补上，下一次又要再判一遍")
	}

	_, permitted2, reason2, err := f.Node.Gate().MayHandoff(ctx, dwtest.Recipient,
		"m-r10foreign", "dev-on-another-machine")
	if err != nil {
		t.Fatal(err)
	}
	if permitted2 {
		t.Fatal("目标断言失败: 别机的设备被放行了")
	}
	if reason2 == "" {
		t.Fatal("拒绝要给出原因")
	}
	if !strings.Contains(reason2, "不归本机") {
		t.Fatalf("目标断言失败: 两种情形的原因要分得开，实为 %q", reason2)
	}
}

func TestR10_UpgradedDatabaseDoesNotBlockLegitimateHandoff(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	botRoute(t, f)
	sink := newCountingLookupSink()
	f.Node.AgentSink = sink
	if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
		f.SignedMessage(t, "m-r10before", []byte("以前那一条"), nil)); err != nil {
		t.Fatal(err)
	}
	f.Clock.Advance(time.Second)
	if _, err := f.Node.Bridge.Exec(ctx, `DELETE FROM dw05_local_devices`); err != nil {
		t.Fatal(err)
	}
	accept8(t, f, "m-r10upgrade")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r10upgrade",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	res, err := f.Node.Reconcile(ctx, dwtest.Recipient, "m-r10upgrade")
	if err != nil {
		t.Fatal(err)
	}
	if res.Segment.State != ledger.Given {
		t.Fatalf("目标断言失败: 升上来的老库册里没有记录，合法的本机交接被挡在了 %s"+
			"（outcome=%q reason=%q）", res.Segment.State, res.Outcome,
			res.NotPermittedReason)
	}
	// 🔴 数的是**这一条消息**投了几次：那条更早的消息自己也命中了 bot，
	// 所以按总次数数会多算一笔。
	if got := sink.deviceOf("m-r10upgrade"); got != dwtest.DeviceA {
		t.Fatalf("应当投在本机那台设备上，实为 %q", got)
	}
}
