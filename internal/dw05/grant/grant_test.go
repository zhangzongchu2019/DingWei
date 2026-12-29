package grant_test

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/grant"
)

// 用例里的地域名是占位。
func key() grant.Key {
	return grant.Key{
		RepoID:   "github:example/repo",
		ChangeID: "dingwei-05-trunk-first-batch",
		TaskID:   "T-31",
	}
}

// bareRepo 起一个本地裸仓当「主 Git 托管」的替身。
func bareRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("跳过：本机没有 git（用例名 TestDL003_* / 跳过条件：git 不在 PATH）")
	}
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "--bare", "--initial-branch=main", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("起裸仓: %v: %s", err, out)
	}
	return dir
}

// TestDL003_S13_AtomicGrantExactlyOneWinner 核 S13：两个区域同时去领同一个任务，
// 恰好一方成功，失败方得到明确的「已被授予」而不是重试到两边都成功。
func TestDL003_S13_AtomicGrantExactlyOneWinner(t *testing.T) {
	ctx := context.Background()
	cas := grant.GitRefCAS{Dir: bareRepo(t)}
	b := grant.NewBroker(cas)

	rec, err := b.Acquire(ctx, key(), "region-a")
	if err != nil {
		t.Fatalf("第一个区域应抢到: %v", err)
	}
	if rec.Holder != "region-a" || rec.Generation != 1 {
		t.Fatalf("授予记录不对: %+v", rec)
	}

	_, err = b.Acquire(ctx, key(), "region-b")
	if !errors.Is(err, grant.ErrAlreadyGranted) {
		t.Fatalf("第二个区域必须得到明确的「已被授予」，实为 %v", err)
	}
	// 失败方不得把持有者改掉。
	cur, _, err := cas.Read(ctx, key().Ref())
	if err != nil {
		t.Fatal(err)
	}
	if cur.Holder != "region-a" {
		t.Fatalf("持有者被失败方覆盖了: %+v", cur)
	}
}

// TestDL003_S14_GenerationIsolatesOldHolder 核 S14。
func TestDL003_S14_GenerationIsolatesOldHolder(t *testing.T) {
	ctx := context.Background()
	b := grant.NewBroker(grant.GitRefCAS{Dir: bareRepo(t)})

	first, err := b.Acquire(ctx, key(), "region-a")
	if err != nil {
		t.Fatal(err)
	}
	// 旧持有者按自己的代际提交：此刻合法。
	if err := b.CheckGeneration(ctx, key(), "region-a", first.Generation); err != nil {
		t.Fatalf("当前持有者应通过: %v", err)
	}

	second, err := b.Regrant(ctx, key(), "region-b")
	if err != nil {
		t.Fatal(err)
	}
	if second.Generation != first.Generation+1 {
		t.Fatalf("重新授予必须递增代际: %d → %d", first.Generation, second.Generation)
	}
	// 旧持有者后续的提交或续约因代际不符被拒。
	if err := b.CheckGeneration(ctx, key(), "region-a", first.Generation); !errors.Is(err, grant.ErrGenerationMismatch) {
		t.Fatalf("旧持有者必须被拒，实为 %v", err)
	}
	if err := b.CheckGeneration(ctx, key(), "region-b", second.Generation); err != nil {
		t.Fatalf("新持有者应通过: %v", err)
	}
}

// TestDL003_S15_MirrorReadOnlyAndNoFallbackGrant 核 S15。
//
// 镜像只读这一条用**隔离替身**验「拒写」：对替身仓发起一次写并取回拒绝读数，
// 🔴 MUST NOT 向真实只读镜像实推。
func TestDL003_S15_MirrorReadOnlyAndNoFallbackGrant(t *testing.T) {
	ctx := context.Background()

	// 一、主托管不可达时明确回「暂不可授予」，不在 Hub 侧代授。
	down := grant.NewBroker(grant.UnreachableCAS{})
	_, err := down.Acquire(ctx, key(), "region-a")
	if !errors.Is(err, grant.ErrNotGrantable) {
		t.Fatalf("[DW05-MUT-T-31] 主端不可达必须回「暂不可授予」，实为 %v", err)
	}

	// 二、隔离替身仓的拒写读数。
	replica := grant.GitRefCAS{Dir: bareRepo(t), ReadOnly: true}
	err = replica.CompareAndSwap(ctx, key().Ref(), grant.NoVersion,
		grant.Record{Holder: "region-b", Generation: 1})
	if !errors.Is(err, grant.ErrReadOnlyRemote) {
		t.Fatalf("向只读替身写入必须被拒，实为 %v", err)
	}
	// 替身上确实什么都没写进去。
	if _, _, err := replica.Read(ctx, key().Ref()); !errors.Is(err, grant.ErrNoGrant) {
		t.Fatalf("拒写之后替身上不该有授予记录，实为 %v", err)
	}
}

// TestDL003_S16_DifferentTasksDoNotBlockEachOther 核 S16：
// 不同任务的两次授予都成功且互不阻塞，主干不引入全局锁。
func TestDL003_S16_DifferentTasksDoNotBlockEachOther(t *testing.T) {
	ctx := context.Background()
	b := grant.NewBroker(grant.GitRefCAS{Dir: bareRepo(t)})

	k1 := key()
	k2 := key()
	k2.TaskID = "T-92"
	if k1.Ref() == k2.Ref() {
		t.Fatal("不同任务必须落在不同的 ref 上")
	}

	if _, err := b.Acquire(ctx, k1, "region-a"); err != nil {
		t.Fatalf("任务一: %v", err)
	}
	if _, err := b.Acquire(ctx, k2, "region-b"); err != nil {
		t.Fatalf("任务二被任务一阻塞了: %v", err)
	}
	for _, k := range []grant.Key{k1, k2} {
		if _, _, err := (grant.GitRefCAS{Dir: ""}).Read(ctx, k.Ref()); err == nil {
			t.Fatal("空目录不该读得出东西")
		}
	}
}

// TestDL003_S23_UnknownReceiptReadsAuthorityByOriginalKey 核 S23。
func TestDL003_S23_UnknownReceiptReadsAuthorityByOriginalKey(t *testing.T) {
	ctx := context.Background()
	dir := bareRepo(t)
	cas := grant.GitRefCAS{Dir: dir}
	b := grant.NewBroker(cas)

	// 情形一：其实自己抢到了，只是回执丢了。
	if _, err := b.Acquire(ctx, key(), "region-a"); err != nil {
		t.Fatal(err)
	}
	got, err := b.ResolveUnknownReceipt(ctx, key(), "region-a")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Granted || got.Record.Holder != "region-a" {
		t.Fatalf("读到自己即判已授予，实为 %+v", got)
	}
	// 🔴 查证不得制造第二次原子写：代际必须仍是 1。
	if got.Record.Generation != 1 {
		t.Fatalf("查证动作改了代际: %d", got.Record.Generation)
	}

	// 情形二：读到别人即判未授予。
	other, err := b.ResolveUnknownReceipt(ctx, key(), "region-b")
	if err != nil {
		t.Fatal(err)
	}
	if other.Granted {
		t.Fatalf("读到别人时不该判自己持有: %+v", other)
	}

	// 情形三：读不到则停在「暂不可授予」。
	empty := grant.NewBroker(grant.GitRefCAS{Dir: bareRepo(t)})
	none, err := empty.ResolveUnknownReceipt(ctx, key(), "region-a")
	if err != nil {
		t.Fatal(err)
	}
	if none.Granted || !none.NotGrantable {
		t.Fatalf("读不到应停在「暂不可授予」，实为 %+v", none)
	}

	// 情形四：连权威都够不着，仍是「暂不可授予」，且**不重试原子写**。
	downRes, err := grant.NewBroker(grant.UnreachableCAS{}).
		ResolveUnknownReceipt(ctx, key(), "region-a")
	if !errors.Is(err, grant.ErrNotGrantable) {
		t.Fatalf("权威够不着应回「暂不可授予」，实为 %v", err)
	}
	if downRes.Granted {
		t.Fatal("够不着的时候不得据本地推测判定自己持有")
	}
}

// TestKeyIsStableAndComplete 核键的三项与 ref 形状。
func TestKeyIsStableAndComplete(t *testing.T) {
	ctx := context.Background()
	b := grant.NewBroker(grant.GitRefCAS{Dir: bareRepo(t)})
	for _, k := range []grant.Key{
		{ChangeID: "c", TaskID: "t"},
		{RepoID: "r", TaskID: "t"},
		{RepoID: "r", ChangeID: "c"},
	} {
		if k.Valid() {
			t.Fatalf("缺项的键不该判为合法: %+v", k)
		}
		if _, err := b.Acquire(ctx, k, "region-a"); err == nil {
			t.Fatalf("缺项的键不该被授予: %+v", k)
		}
	}
	// ref 名里不得出现会被 Git 拒绝的字符。
	weird := grant.Key{RepoID: "a/b", ChangeID: "c d", TaskID: "e:f"}
	ref := weird.Ref()
	for _, bad := range []string{" ", ":", "~", "^", "?", "*", "["} {
		if containsAfterPrefix(ref, bad) {
			t.Fatalf("ref 名里仍有非法字符 %q: %q", bad, ref)
		}
	}
}

func containsAfterPrefix(ref, sub string) bool {
	const prefix = "refs/dingwei/grants/"
	if len(ref) <= len(prefix) {
		return false
	}
	tail := ref[len(prefix):]
	for i := 0; i+len(sub) <= len(tail); i++ {
		if tail[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// TestRecordRoundTrip 核授予记录的编解码。
func TestRecordRoundTrip(t *testing.T) {
	rec := grant.Record{Holder: "region-a", Generation: 7}
	back, err := grant.Decode(rec.Encode())
	if err != nil {
		t.Fatal(err)
	}
	if back != rec {
		t.Fatalf("往返不一致: %+v vs %+v", back, rec)
	}
	if _, err := grant.Decode("garbage"); err == nil {
		t.Fatal("不完整的记录应被拒")
	}
}
