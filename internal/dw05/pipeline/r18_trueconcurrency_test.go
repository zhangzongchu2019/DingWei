package pipeline_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// 做法：**同进程内独立开库的两条连接**（两台各自开库的 Node）各开一笔
// 事务，用屏障对齐到同一刻再**各自首写同一行**，而且**不预置册行**
// （预置了就不是首写）。
func TestR18_InProcessCallWindowsOverlapAndFirstInserterWins(t *testing.T) {
	ctx := context.Background()
	const rounds = 25
	// 这台设备从未登记过：两边都是首写。
	const device = "dev-first-write"

	overlapped := 0
	for i := 0; i < rounds; i++ {
		dir := t.TempDir()
		f := dwtest.NewFixtureAt(t, dir)
		// 第二条连接：在同一对库文件上再开一台 Node（**同进程内独立开库**，
		// 不是另一个进程——跨进程写锁未验）。
		other, err := pipeline.Open(ctx, dir, dwtest.Machine,
			dwtime.NewFixed(dwtest.BaseTime()))
		if err != nil {
			t.Fatalf("第 %d 轮开第二条连接: %v", i, err)
		}

		var (
			wg    sync.WaitGroup
			start = make(chan struct{})
			okA   bool
			okB   bool
			errA  error
			errB  error
			aFrom time.Time
			aTo   time.Time
			bFrom time.Time
			bTo   time.Time
		)
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			aFrom = time.Now()
			okA, errA = f.Node.RegisterLocalDevice(ctx, dwtest.Recipient, device)
			aTo = time.Now()
		}()
		go func() {
			defer wg.Done()
			<-start
			bFrom = time.Now()
			okB, errB = other.RegisterLocalDeviceForTest(ctx, dwtest.Recipient,
				device, pipeline.LocalBasisHistory, 7)
			bTo = time.Now()
		}()
		close(start) // 屏障：两边对齐到同一刻再各自首写
		wg.Wait()
		// 两笔写入的时间窗相交 ⇒ 这一轮确实是并发，不是顺序。
		if aFrom.Before(bTo) && bFrom.Before(aTo) {
			overlapped++
		}
		_ = other.Close()

		if errA != nil || errB != nil {
			t.Fatalf("第 %d 轮并发首写出错: A=%v B=%v", i, errA, errB)
		}
		// 🔴 恰好一个插进去：这是**先插入者语义**那一半的读数。
		if okA == okB {
			t.Fatalf("[DW05-MUT-T-R18C] 目标断言失败: 第 %d 轮两条独立连接并发首写，"+
				"报「插进去了」的有 %v／%v——必须恰好一个为真", i, okA, okB)
		}
		list, lerr := f.Node.ListLocalDevices(ctx)
		if lerr != nil {
			t.Fatal(lerr)
		}
		var row *pipeline.LocalDeviceRecord
		for j := range list {
			if list[j].DeviceID == device {
				row = &list[j]
			}
		}
		if row == nil {
			t.Fatalf("[DW05-MUT-T-R18Cr] 目标断言失败: 第 %d 轮并发首写之后册上没有这一行", i)
		}
		var dup int
		for _, r := range list {
			if r.DeviceID == device {
				dup++
			}
		}
		if dup != 1 {
			t.Fatalf("目标断言失败: 第 %d 轮册上这台设备有 %d 行", i, dup)
		}
		// 来历取**先到者**：谁报了 inserted=true，册上就该是谁写的那一份。
		if okA {
			if row.Basis != pipeline.LocalBasisRegistry || row.EvidenceMS != 0 {
				t.Fatalf("[DW05-MUT-T-R18Ca] 目标断言失败: 第 %d 轮先到的是登记那一路"+
					"（registry／0），册上却是 %q／%d", i, row.Basis, row.EvidenceMS)
			}
		} else {
			if row.Basis != pipeline.LocalBasisHistory || row.EvidenceMS != 7 {
				t.Fatalf("[DW05-MUT-T-R18Cb] 目标断言失败: 第 %d 轮先到的是自愈那一路"+
					"（history／7），册上却是 %q／%d", i, row.Basis, row.EvidenceMS)
			}
		}
	}

	// 🔴 调用窗口重叠那一半：顺序执行时两个窗口不可能相交。
	// 它**只**证明两个进程内调用同时在途，不证明 SQL 临界区同时执行。
	if overlapped == 0 {
		t.Fatalf("[DW05-MUT-T-R18O] 目标断言失败: %d 轮里没有任何一轮两笔调用的时间窗"+
			"相交——这条读数退化成了顺序执行", rounds)
	}
	t.Logf("%d 轮里有 %d 轮两笔调用的时间窗相交（只证明调用同时在途，不证明 SQL "+
		"临界区同时执行、更不证明跨进程锁竞争）", rounds, overlapped)
}
