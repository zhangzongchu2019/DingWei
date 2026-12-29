package ledger_test

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// TestR8_SnapshotIsConsistentUnderConcurrency 是那条「承诺一致快照」的读数。
//
// 构造：每条消息先受理（accepted，版本 v0），然后一边入队（转 stored 并推版本）、
// 一边取快照，数有多少次读到 state 已是 stored 而版本还停在 v0。
func TestR8_SnapshotIsConsistentUnderConcurrency(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	const rounds = 100

	var (
		mu        sync.Mutex
		mismatch  int
		observed  int
		stateSeen = map[ledger.State]int{}
	)
	for i := 0; i < rounds; i++ {
		msgID := fmt.Sprintf("m-snap-%03d", i)
		accept(t, f, msgID, "d-"+msgID, "")
		_, v0, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, msgID)
		if err != nil {
			t.Fatal(err)
		}

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, msgID,
				dwtest.DeviceA); err != nil {
				t.Errorf("入队 %s: %v", msgID, err)
			}
		}()
		go func() {
			defer wg.Done()
			st, ver, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, msgID)
			if err != nil {
				t.Errorf("取快照 %s: %v", msgID, err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			observed++
			stateSeen[st]++
			// 🔴 错配的定义：那一段已经是 stored，版本却还是入队之前那个。
			if st == ledger.Stored && ver == v0 {
				mismatch++
			}
		}()
		wg.Wait()
	}

	t.Logf("并发 %d 次取快照：实际观测 %d 次，各段分布 %v，旧版本配新状态 %d 次",
		rounds, observed, stateSeen, mismatch)
	if mismatch != 0 {
		t.Fatalf("目标断言失败: 并发 %d 次里有 %d 次读到「旧版本配新状态」，"+
			"展示面按（那一段，版本）判迟到时会把随后真正的新读数丢掉", rounds, mismatch)
	}
}

// TestR8_NoTestHookInProductionLedger 核钩子真的从产品面上拿掉了。
//
// 🔴 产品代码里留一个「产品路径上恒为 nil」的测试钩子，代价是以后每个人读这段
// 都要先判断它是不是活的。次序这件事改成由测试去装饰**真实的事务查询**来观测，
// 不让测试另写一份次序。
func TestR8_NoTestHookInProductionLedger(t *testing.T) {
	if _, ok := any(&ledger.Ledger{}).(interface{ SetSnapshotHookForTest(func()) }); ok {
		t.Fatal("目标断言失败: 产品面上仍然留着 SetSnapshotHookForTest")
	}
}

// pausingQueryer 装饰**真实的**事务查询面：在第 n 次读之前先让别人提交一次。
//
// 🔴 它不是另写一份次序，而是在产品那一份实现的读与读之间插一个观察点——
// 观察到的仍然是 SnapshotWith 自己的次序与自己的查询。
type pausingQueryer struct {
	inner  store.Queryer
	n      int
	before int
	pause  func()
}

func (p *pausingQueryer) maybePause() {
	p.n++
	if p.n == p.before && p.pause != nil {
		p.pause()
	}
}

func (p *pausingQueryer) Query(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	p.maybePause()
	return p.inner.Query(ctx, q, args...)
}

func (p *pausingQueryer) QueryRow(ctx context.Context, q string, args ...any) *sql.Row {
	p.maybePause()
	return p.inner.QueryRow(ctx, q, args...)
}

// TestR8_SnapshotStaysConsistentWhenSomeoneCommitsMidway 是「承诺一致快照」的
// 确定性读数：取快照读到一半时，另一条连接提交了一次真实的状态变化，
// 这一次快照读出来的那一对必须仍然自洽。
func TestR8_SnapshotStaysConsistentWhenSomeoneCommitsMidway(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-midway", "d-midway", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-midway",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}
	stBefore, verBefore, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-midway")
	if err != nil {
		t.Fatal(err)
	}
	if stBefore != ledger.Stored {
		t.Fatalf("前提不成立: %s", stBefore)
	}

	var (
		st       ledger.State
		ver      int64
		paused   bool
		commitTo error
	)
	err = f.Node.Hub.InReadTx(ctx, func(q store.Queryer) error {
		deco := &pausingQueryer{inner: q, before: 2, pause: func() {
			paused = true
			// 🔴 这一笔只走外发结果那条 FULL 连接，与本次只读事务不是同一条。
			//
			// 🔴 这里**不能**调 Ledger.Handoff：常态连接上限是 1 条，本次只读
			// 事务正占着它，而 Handoff 在写完 FULL 那一笔之后还要回常态连接上
			// 重算三段、记流水——那一步会一直等这条只读事务放手，双方僵住。
			// 这是 MaxOpenConns(1) 加只读事务带来的性质：只读事务里**不得**
			// 再调任何会走常态连接的公开读写面。中途那一次提交因此直接写
			// FULL 连接，只做「落凭据 + 推版本」这两件，这正是交接那一笔在
			// 同一个事务里做的事。
			commitTo = f.Node.Hub.InTx(ctx, store.Full, func(tx store.Tx) error {
				if _, e := tx.Exec(ctx, `
                    INSERT INTO dw05_handoff_receipts(recipient_principal, msg_id,
                        device_id, agent_id, handed_at_ms, proof)
                    VALUES (?, ?, ?, ?, ?, ?)`,
					dwtest.Recipient, "m-midway", dwtest.DeviceA, dwtest.AgentID,
					1, "proof-midway"); e != nil {
					return e
				}
				_, e := tx.Exec(ctx, `
                    UPDATE dw05_state_versions SET version = version + 1
                     WHERE recipient_principal = ? AND msg_id = ?`,
					dwtest.Recipient, "m-midway")
				return e
			})
		}}
		var e error
		st, ver, e = f.Node.Ledger.SnapshotWith(ctx, deco, dwtest.Recipient, "m-midway")
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	if !paused {
		t.Fatal("前提不成立: 观察点没有被触发")
	}
	if commitTo != nil {
		t.Fatalf("前提不成立: 中途那一次提交没成功: %v", commitTo)
	}

	// 🔴 自洽的意思：这一对要么全是提交前的，要么全是提交后的，不许一半一半。
	stAfter, verAfter, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-midway")
	if err != nil {
		t.Fatal(err)
	}
	if stAfter != ledger.Given || verAfter <= verBefore {
		t.Fatalf("前提不成立: 提交之后应为 given 且版本前进，实为 %s／%d", stAfter, verAfter)
	}
	beforePair := st == stBefore && ver == verBefore
	afterPair := st == stAfter && ver == verAfter
	if !beforePair && !afterPair {
		t.Fatalf("目标断言失败: 读出了半新半旧的一对（%s／%d）；"+
			"提交前是 %s／%d，提交后是 %s／%d",
			st, ver, stBefore, verBefore, stAfter, verAfter)
	}
	t.Logf("中途提交之后这一次快照读到 %s／%d（提交前 %s／%d、提交后 %s／%d），"+
		"属于%s那一侧，自洽", st, ver, stBefore, verBefore, stAfter, verAfter,
		map[bool]string{true: "提交前", false: "提交后"}[beforePair])
}
