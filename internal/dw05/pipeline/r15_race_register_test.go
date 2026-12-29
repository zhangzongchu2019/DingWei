package pipeline_test

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// 这条留着是因为「后到的不许改写来历」值得单独钉住；但它**不许被当成**并发读数。
func TestR15_ConcurrentLoginAndSelfHealKeepFirstBasis(t *testing.T) {
	ctx := context.Background()

	// 两种到达次序各跑一遍：谁先到，册上就该是谁的来历。
	for _, c := range []struct {
		name      string
		loginGoes bool // true：登录那一路先占上
		wantBasis string
	}{
		{"登录先到", true, pipeline.LocalBasisRegistry},
		{"自愈先到", false, pipeline.LocalBasisHistory},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := dwtest.NewFixture(t)
			// 留下一条严格早于后面那条消息的历史证据。
			if _, err := f.Node.Admit(ctx, dwtest.DeviceA,
				f.SignedMessage(t, "m-r15race-a", []byte("更早的一条"), nil)); err != nil {
				t.Fatal(err)
			}
			f.Clock.Advance(time.Millisecond)
			dropLocalRow(t, f)

			if c.loginGoes {
				// 登录那一路先占上。
				if err := f.Node.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
					t.Fatal(err)
				}
			} else {
				// 自愈那一路先占上（只登记、不写日志，正是册上那一行的来历）。
				inserted, err := f.Node.RegisterLocalDeviceForTest(ctx, dwtest.Recipient,
					dwtest.DeviceA, pipeline.LocalBasisHistory, 1)
				if err != nil {
					t.Fatal(err)
				}
				if !inserted {
					t.Fatal("前提不成立: 册上本来没有这一行")
				}
			}

			// 另一路随后也来一次：两条路同时压上去。
			var buf bytes.Buffer
			f.Node.LogSink = &buf
			var wg sync.WaitGroup
			errs := make([]error, 2)
			wg.Add(2)
			go func() {
				defer wg.Done()
				errs[0] = f.Node.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA)
			}()
			go func() {
				defer wg.Done()
				_, errs[1] = f.Node.RegisterLocalDeviceForTest(ctx, dwtest.Recipient,
					dwtest.DeviceA, pipeline.LocalBasisHistory, 2)
			}()
			wg.Wait()
			for i, err := range errs {
				if err != nil {
					t.Fatalf("并发那一路 %d 出错: %v", i, err)
				}
			}

			// 🔴 并发之后再**按次序**补一次后到的那一路：并发那一段谁最后写完是
			// 不定的，而「后到的不许改写来历」这件事必须是确定的读数。
			if c.loginGoes {
				if _, err := f.Node.RegisterLocalDeviceForTest(ctx, dwtest.Recipient,
					dwtest.DeviceA, pipeline.LocalBasisHistory, 3); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := f.Node.OnLogin(ctx, dwtest.Recipient, dwtest.DeviceA); err != nil {
					t.Fatal(err)
				}
			}

			// 册上只许一行，而且是**先到的那一条**的来历。
			list, err := f.Node.ListLocalDevices(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(list) != 1 {
				t.Fatalf("[DW05-MUT-T-R15Nb] 目标断言失败: 两条路径并发登记，册上却有 %d 行: %+v",
					len(list), list)
			}
			if list[0].Basis != c.wantBasis {
				t.Fatalf("[DW05-MUT-T-R15N] 目标断言失败: 册上该是先到那一条的来历 %q，实为 %q",
					c.wantBasis, list[0].Basis)
			}
			if c.wantBasis == pipeline.LocalBasisHistory && list[0].EvidenceMS != 1 {
				t.Fatalf("目标断言失败: 证据时刻该是先到那一条的 1，实为 %d",
					list[0].EvidenceMS)
			}
			if c.wantBasis == pipeline.LocalBasisRegistry && list[0].EvidenceMS != 0 {
				t.Fatalf("目标断言失败: 登录那一路没有历史证据，证据时刻却是 %d",
					list[0].EvidenceMS)
			}
			// 后到的那一次不算自愈：一条自愈痕迹都不许有。
			if terr := noLocalTrace(buf.String()); terr != nil {
				t.Fatalf("目标断言失败: 后到的那一次是冲突、并没有自愈，却留下痕迹: %v", terr)
			}
		})
	}
}
