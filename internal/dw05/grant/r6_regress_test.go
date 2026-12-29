package grant_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/grant"
)

func TestR6RegressP03StaleWriteOverwrites(t *testing.T) {
	ctx := context.Background()
	cas := grant.GitRefCAS{Dir: bareRepo(t)}
	b := grant.NewBroker(cas)

	if _, err := b.Acquire(ctx, key(), "region-a"); err != nil {
		t.Fatal(err)
	}
	// 甲读到了代际 1 的那一版，记下**它读到的那个版本**。
	first, firstVer, err := cas.Read(ctx, key().Ref())
	if err != nil {
		t.Fatal(err)
	}
	// 甲读到了代际 1 的那一版（first 就是它读到的旧值）。
	// 乙在甲动手之前把它改掉了。
	if _, err := b.Regrant(ctx, key(), "region-b"); err != nil {
		t.Fatal(err)
	}
	// 甲现在拿着**陈旧**的版本去做比较并置换：必须失败。
	err = cas.CompareAndSwap(ctx, key().Ref(), firstVer,
		grant.Record{Holder: "region-a", Generation: first.Generation + 1})
	if err == nil {
		cur, _, _ := cas.Read(ctx, key().Ref())
		t.Fatalf("[DW05-MUT-T-P03] 目标断言失败: 陈旧写成功了，当前持有者被覆盖成 %+v", cur)
	}
	if !errors.Is(err, grant.ErrStaleVersion) {
		t.Fatalf("陈旧写应判为版本条件过期，实为 %v", err)
	}
	// 当前持有者没被动过。
	cur, _, err := cas.Read(ctx, key().Ref())
	if err != nil {
		t.Fatal(err)
	}
	if cur.Holder != "region-b" || cur.Generation != 2 {
		t.Fatalf("陈旧写被拒之后当前持有者不该变，实为 %+v", cur)
	}
}

// TestR6P03MirrorRejectionMustComeFromTheRemote 核：
// 「镜像只读」的读数必须来自**真正会拒绝写入的那一侧**。
//
// 🔴 本地的 ReadOnly 开关不算证据——它只是我们自己决定不发那次写，
// 托管端有没有拒绝它一个字都没说。这条用一个**真的不可写**的裸仓取读数：
// 写入在 git 那一层被拒，错误里不会出现我们自己的 ErrReadOnlyRemote。
func TestR6P03MirrorRejectionMustComeFromTheRemote(t *testing.T) {
	ctx := context.Background()
	dir := bareRepo(t)
	// 先在可写状态下放一条记录，证明这个仓本来是能读的。
	writable := grant.GitRefCAS{Dir: dir}
	if err := writable.CompareAndSwap(ctx, key().Ref(), grant.NoVersion,
		grant.Record{Holder: "mirror-source", Generation: 1}); err != nil {
		t.Fatal(err)
	}
	before, beforeVer, err := writable.Read(ctx, key().Ref())
	if err != nil {
		t.Fatal(err)
	}

	// 把整个仓真的改成不可写：这一步之后 git 自己会拒绝 update-ref
	// （它要在 ref 所在目录里建 .lock 文件）。
	t.Cleanup(func() {
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				_ = os.Chmod(p, 0o700)
			} else {
				_ = os.Chmod(p, 0o600)
			}
			return nil
		})
	})
	if err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.Chmod(p, 0o500)
		}
		return os.Chmod(p, 0o400)
	}); err != nil {
		t.Fatalf("把替身仓改成不可写: %v", err)
	}

	// 🔴 注意：这里用的是**不带 ReadOnly 开关**的同一个 CAS。
	mirror := grant.GitRefCAS{Dir: dir}
	err = mirror.CompareAndSwap(ctx, key().Ref(), beforeVer,
		grant.Record{Holder: "region-b", Generation: 2})
	if err == nil {
		t.Fatal("目标断言失败: 对不可写的仓写入竟然成功了")
	}
	if errors.Is(err, grant.ErrReadOnlyRemote) {
		t.Fatalf("这条读数不算数：拒绝来自本地开关而不是托管端，错误为 %v", err)
	}
	t.Logf("托管端拒写读数: %v", err)

	// 内容没被改动。
	after, _, err := mirror.Read(ctx, key().Ref())
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("拒写之后内容变了: %+v → %+v", before, after)
	}
}

// recordingCAS 记下每一次读与写。
type recordingCAS struct {
	inner grant.RefCAS
	mu    sync.Mutex
	// byCaller 按调用方分别记：零写这条判据要**逐请求**核，
	// 只看总数的话「一路读两次、另一路写一次」也能凑出同一个总数。
	byCaller map[string]*casCalls
}

type casCalls struct {
	reads    int
	readAts  int
	writes   int
	readRefs []string
}

func newRecordingCAS(inner grant.RefCAS) *recordingCAS {
	return &recordingCAS{inner: inner, byCaller: map[string]*casCalls{}}
}

// callerKey 从 ctx 取调用方标识；没有就归到 "-"。
type callerKeyType struct{}

func withCaller(ctx context.Context, who string) context.Context {
	return context.WithValue(ctx, callerKeyType{}, who)
}

func callerOf(ctx context.Context) string {
	if v, ok := ctx.Value(callerKeyType{}).(string); ok {
		return v
	}
	return "-"
}

func (c *recordingCAS) note(ctx context.Context) *casCalls {
	who := callerOf(ctx)
	cur, ok := c.byCaller[who]
	if !ok {
		cur = &casCalls{}
		c.byCaller[who] = cur
	}
	return cur
}

func (c *recordingCAS) Read(ctx context.Context, ref string) (grant.Record, grant.Version, error) {
	c.mu.Lock()
	cur := c.note(ctx)
	cur.reads++
	cur.readRefs = append(cur.readRefs, ref)
	c.mu.Unlock()
	return c.inner.Read(ctx, ref)
}

// ReadAt 按版本读原记录。它与 Read 分开计数：Read 读的是「当前是谁」，
// ReadAt 读的是「那个版本上写着什么」，两者在判据里的分量不一样。
func (c *recordingCAS) ReadAt(ctx context.Context, version grant.Version) (grant.Record, error) {
	c.mu.Lock()
	c.note(ctx).readAts++
	c.mu.Unlock()
	return c.inner.ReadAt(ctx, version)
}

func (c *recordingCAS) CompareAndSwap(ctx context.Context, ref string, expected grant.Version, next grant.Record) error {
	c.mu.Lock()
	c.note(ctx).writes++
	c.mu.Unlock()
	return c.inner.CompareAndSwap(ctx, ref, expected, next)
}

// callsOf 取某一路的计数快照。
func (c *recordingCAS) callsOf(who string) casCalls {
	c.mu.Lock()
	defer c.mu.Unlock()
	cur, ok := c.byCaller[who]
	if !ok {
		return casCalls{}
	}
	return casCalls{reads: cur.reads, readAts: cur.readAts, writes: cur.writes,
		readRefs: append([]string(nil), cur.readRefs...)}
}

// TestR6P92UnknownReceiptPerformsZeroWrites 核 S23：回执未知时只查、不写。
//
// 两机并发下各自查证一次，替身断言**写调用次数为零**：
// 回执未知时重试原子写本身就是第二次竞争，可能把别人刚拿到的授予覆盖掉。
func TestR6P92UnknownReceiptPerformsZeroWrites(t *testing.T) {
	ctx := context.Background()
	dir := bareRepo(t)
	// 先让甲区抢到。
	if _, err := grant.NewBroker(grant.GitRefCAS{Dir: dir}).
		Acquire(ctx, key(), "region-a"); err != nil {
		t.Fatal(err)
	}

	rec := newRecordingCAS(grant.GitRefCAS{Dir: dir})
	b := grant.NewBroker(rec)

	// 两区并发查证（各自都不知道自己抢没抢到）。
	regions := []string{"region-a", "region-b"}
	var wg sync.WaitGroup
	results := make([]grant.UnknownReceipt, len(regions))
	errs := make([]error, len(regions))
	for i, self := range regions {
		wg.Add(1)
		go func(i int, self string) {
			defer wg.Done()
			results[i], errs[i] = b.ResolveUnknownReceipt(
				withCaller(ctx, self), key(), self)
		}(i, self)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 路查证报错: %v", i, err)
		}
	}
	// 🔴 **逐请求**核：每一路都恰好读一次原键、零次写。
	// 只核总数的话，「一路读两次、另一路写一次」能凑出同样的总数。
	wantRef := key().Ref()
	for _, self := range regions {
		calls := rec.callsOf(self)
		if calls.writes != 0 {
			t.Fatalf("[DW05-MUT-T-92] 目标断言失败: %s 这一路的查证发生了 %d 次原子写（必须为零）",
				self, calls.writes)
		}
		if calls.reads != 1 {
			t.Fatalf("目标断言失败: %s 这一路应恰好读一次权威，实为 %d 次（读到 %v）",
				self, calls.reads, calls.readRefs)
		}
		if calls.readRefs[0] != wantRef {
			t.Fatalf("目标断言失败: %s 这一路读的不是原键: %q（原键 %q）",
				self, calls.readRefs[0], wantRef)
		}
	}
	if other := rec.callsOf("-"); other.reads != 0 || other.writes != 0 {
		t.Fatalf("出现了不归任何一路的调用: %+v", other)
	}
	// 结论：甲区读到自己、乙区读到别人；持有者与代际都没被动过。
	if !results[0].Granted || results[1].Granted {
		t.Fatalf("查证结论不对: %+v / %+v", results[0], results[1])
	}
	cur, _, err := (grant.GitRefCAS{Dir: dir}).Read(ctx, key().Ref())
	if err != nil {
		t.Fatal(err)
	}
	if cur.Holder != "region-a" || cur.Generation != 1 {
		t.Fatalf("查证动作改动了授予记录: %+v", cur)
	}
}
