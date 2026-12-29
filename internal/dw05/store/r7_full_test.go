package store_test

import (
	"context"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// TestR7_P02_FullDurabilityHoldsUnderConcurrency 核「外发结果事务升 FULL」
// 这条承诺在**并发**下还成不成立。
//
// 本用例在事务内读回 PRAGMA synchronous 并逐次统计。
func TestR7_P02_FullDurabilityHoldsUnderConcurrency(t *testing.T) {
	ctx := context.Background()
	db, err := store.OpenRole(ctx, filepath.Join(t.TempDir(), "hub.db"), store.RoleHub)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const requests = 320
	var (
		full   atomic.Int64
		normal atomic.Int64
		other  atomic.Int64
		errs   atomic.Int64
		wg     sync.WaitGroup
		start  = make(chan struct{})
	)
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := db.InTx(ctx, store.Full, func(tx store.Tx) error {
				var got string
				if err := tx.QueryRow(ctx, "PRAGMA synchronous").Scan(&got); err != nil {
					return err
				}
				switch got {
				case "2": // FULL
					full.Add(1)
				case "1": // NORMAL
					normal.Add(1)
				default:
					other.Add(1)
				}
				return nil
			}); err != nil {
				errs.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	t.Logf("并发 %d 次外发结果事务：事务内实测 FULL %d 次、NORMAL %d 次、其他 %d 次、报错 %d 次",
		requests, full.Load(), normal.Load(), other.Load(), errs.Load())
	if errs.Load() != 0 {
		t.Fatalf("有 %d 次事务直接报错", errs.Load())
	}
	if normal.Load() != 0 || other.Load() != 0 {
		t.Fatalf("目标断言失败: %d/%d 次外发结果事务实际跑在 NORMAL（或其他档位 %d 次）上，"+
			"FULL 承诺没兑现", normal.Load()+other.Load(), requests, other.Load())
	}
	if full.Load() != requests {
		t.Fatalf("目标断言失败: 只有 %d/%d 次事务内确实是 FULL", full.Load(), requests)
	}

	// 常态档不受影响：外发事务跑完之后，普通查询面仍是 NORMAL。
	sync, err := db.Synchronous(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sync != "1" {
		t.Fatalf("常态档应回到 NORMAL(1)，实为 %q", sync)
	}
}
