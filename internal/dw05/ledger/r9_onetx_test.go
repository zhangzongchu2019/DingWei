package ledger_test

import (
	"context"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
)

// TestR9_SnapshotThroughPublicEntryUsesExactlyOneTransaction 核要害：
// 穿过公开入口取一次快照，**恰好一个只读事务、零次事务外的读**。
//
// 🔴 原先的守卫测试是拿装饰过的查询面直接调 SnapshotWith——那只验了内部那一份
// 实现的次序，验不了「公开入口底下一共开了几个事务」。于是在入口里多加一次
// 事务外的 StateVersion，结构测试照样绿。这一条数的是事务与事务外的读本身。
func TestR9_SnapshotThroughPublicEntryUsesExactlyOneTransaction(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-r9onetx", "d-r9onetx", "")
	if _, err := f.Node.Ledger.Enqueue(ctx, dwtest.Recipient, "m-r9onetx",
		dwtest.DeviceA); err != nil {
		t.Fatal(err)
	}

	db := f.Node.Hub
	readsBefore := db.ReadTxCount()
	writesBefore := db.WriteTxCount()
	plainBefore := db.PlainQueryCount()

	st, ver, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-r9onetx")
	if err != nil {
		t.Fatal(err)
	}
	_ = st
	_ = ver

	reads := db.ReadTxCount() - readsBefore
	writes := db.WriteTxCount() - writesBefore
	plain := db.PlainQueryCount() - plainBefore

	if reads != 1 {
		t.Fatalf("[DW05-MUT-T-97] 目标断言失败: 一次取快照开了 %d 个只读事务"+
			"（必须恰好 1 个，否则那几处读落在不同的快照上）", reads)
	}
	if plain != 0 {
		t.Fatalf("目标断言失败: 一次取快照里有 %d 次**事务外**的读"+
			"（那一处读落在别的快照上）", plain)
	}
	if writes != 0 {
		t.Fatalf("[DW05-MUT-T-99] 目标断言失败: 一次取快照里开了 %d 个写事务"+
			"（取快照 MUST NOT 写库）", writes)
	}
	t.Logf("公开入口取一次快照：只读事务 %d 个、事务外的读 %d 次、写事务 %d 个",
		reads, plain, writes)
}

// TestR9_SegmentThroughPublicEntryUsesExactlyOneTransaction 同上，核三段重算那一支。
func TestR9_SegmentThroughPublicEntryUsesExactlyOneTransaction(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-r9seg", "d-r9seg", "")
	db := f.Node.Hub
	r0, p0, w0 := db.ReadTxCount(), db.PlainQueryCount(), db.WriteTxCount()
	if _, err := f.Node.Ledger.Segment(ctx, dwtest.Recipient, "m-r9seg"); err != nil {
		t.Fatal(err)
	}
	if r := db.ReadTxCount() - r0; r != 1 {
		t.Fatalf("目标断言失败: 一次三段重算开了 %d 个只读事务", r)
	}
	if p := db.PlainQueryCount() - p0; p != 0 {
		t.Fatalf("目标断言失败: 一次三段重算里有 %d 次事务外的读", p)
	}
	if w := db.WriteTxCount() - w0; w != 0 {
		t.Fatalf("目标断言失败: 一次三段重算里开了 %d 个写事务", w)
	}
}

// TestR10_DirectPoolReadIsCounted 核第一件：**直接走池**的诊断查询也要被计进去。
//
// 🔴 原先 PRAGMA 这类查询直接走池、绕过计数，于是在取快照中间插一次 JournalMode
// 仍然报 1／0／0——那条「所有读都在同一个事务里」的证明就有个洞。
func TestR10_DirectPoolReadIsCounted(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	db := f.Node.Hub
	before := db.PlainQueryCount()
	if _, err := db.JournalMode(ctx); err != nil {
		t.Fatal(err)
	}
	if got := db.PlainQueryCount() - before; got != 1 {
		t.Fatalf("目标断言失败: 直接走池的诊断查询没被计进事务外的读（差值 %d）", got)
	}
	before = db.PlainQueryCount()
	if _, err := db.FullSynchronous(ctx); err != nil {
		t.Fatal(err)
	}
	if got := db.PlainQueryCount() - before; got != 1 {
		t.Fatalf("目标断言失败: 外发连接上的诊断查询没被计进去（差值 %d）", got)
	}
}

// TestR10_IndirectPublicReadIsCaughtByTheCallGraph 核第二件：
// 经**包级助手**间接调公开读面，结构对照要查得到。
func TestR10_IndirectPublicReadIsCaughtByTheCallGraph(t *testing.T) {
	// 构造一条「闭包 → 包级助手 → 碰库句柄」的链路，核调用图报得出来。
	decls, entry, info := declsFromSource(t, `package p
type L struct{ db D }
type D struct{}

func (D) Query() {}
func (l *L) entry() { helper(l) }
func helper(l *L) { l.db.Query() }
`)
	bad := reachableViolations(decls, info, entry.Body, "l", "entry")
	if len(bad) == 0 {
		t.Fatal("目标断言失败: 经包级助手碰库句柄的链路没被查出来——" +
			"调用图对包级函数是盲的")
	}
	if !strings.Contains(bad[0], "helper") {
		t.Fatalf("报出来的链路要指到那个助手，实为 %v", bad)
	}
}

// TestR10_IndirectWriteIsCaughtThroughThePublicEntry 核第三件：
// 闭包里经助手**写**一次库，穿过公开入口也要看得见。
func TestR10_IndirectWriteIsCaughtThroughThePublicEntry(t *testing.T) {
	ctx := context.Background()
	f := dwtest.NewFixture(t)
	accept(t, f, "m-r10wr", "d-r10wr", "")
	db := f.Node.Hub
	w0, r0, p0 := db.WriteTxCount(), db.ReadTxCount(), db.PlainQueryCount()
	if _, _, err := f.Node.Ledger.SnapshotOf(ctx, dwtest.Recipient, "m-r10wr"); err != nil {
		t.Fatal(err)
	}
	if w := db.WriteTxCount() - w0; w != 0 {
		t.Fatalf("目标断言失败: 取快照期间开了 %d 个写事务", w)
	}
	if r := db.ReadTxCount() - r0; r != 1 {
		t.Fatalf("目标断言失败: 取快照开了 %d 个只读事务", r)
	}
	if p := db.PlainQueryCount() - p0; p != 0 {
		t.Fatalf("目标断言失败: 取快照期间有 %d 次事务外的读", p)
	}
}

// TestR11_HelperWithRenamedParameterIsCaught 核漏报一：
// 包级助手把接收者换个形参名收进去，照样要查得到。
func TestR11_HelperWithRenamedParameterIsCaught(t *testing.T) {
	decls, entry, info := declsFromSource(t, `package p
func (l *Ledger) entry() { helper(l) }
func helper(led *Ledger) { led.db.Query() }
`)
	bad := reachableViolations(decls, info, entry.Body, "l", "entry")
	if len(bad) == 0 {
		t.Fatal("目标断言失败: 助手把接收者换了形参名（led），调用图就跟丢了")
	}
	if !strings.Contains(bad[0], "helper") {
		t.Fatalf("链路要指到那个助手，实为 %v", bad)
	}
}

// TestR11_LocalFuncValueIsCaught 核漏报二：赋给局部变量的函数值也要走进去。
func TestR11_LocalFuncValueIsCaught(t *testing.T) {
	decls, entry, info := declsFromSource(t, `package p
func (l *Ledger) entry() {
	read := func() { l.db.Query() }
	read()
}
`)
	bad := reachableViolations(decls, info, entry.Body, "l", "entry")
	if len(bad) == 0 {
		t.Fatal("目标断言失败: 局部函数值里碰库句柄没被查出来")
	}
	if !strings.Contains(bad[0], "局部函数值") {
		t.Fatalf("链路要标出那是个局部函数值，实为 %v", bad)
	}
}

// TestR11_UnresolvedTargetIsListedNotSkipped 核漏报三：
// 跟不下去的调用要**列出来**，不许默默跳过。
//
// 🔴 「查不到」不等于「没有」。默默跳过等于把一个盲区说成干净。
func TestR11_UnresolvedTargetIsListedNotSkipped(t *testing.T) {
	decls, entry, info := declsFromSource(t, `package p
func (l *Ledger) entry() { external() }
func external()
`)
	bad := reachableViolations(decls, info, entry.Body, "l", "entry")
	if len(bad) == 0 {
		t.Fatal("目标断言失败: 跟不下去的目标被默默跳过了")
	}
	if !strings.Contains(bad[0], "跟不下去的目标") {
		t.Fatalf("要明写成跟不下去，实为 %v", bad)
	}
}

// 🔴 调用点上只看得到那个局部名字，而它不在声明表里——按名字查就跟丢了。
func TestR12_FuncValueAliasToPackageHelperIsCaught(t *testing.T) {
	decls, entry, info := declsFromSource(t, `package p
func (l *Ledger) entry() {
	f := helper
	f(l)
}
func helper(led *Ledger) { led.db.Query() }
`)
	bad := reachableViolations(decls, info, entry.Body, "l", "entry")
	if len(bad) == 0 {
		t.Fatal("目标断言失败: 别名指向包助手，调用图跟丢了")
	}
	if !strings.Contains(bad[0], "helper") {
		t.Fatalf("链路要指到那个包助手，实为 %v", bad)
	}
}

// TestR12_TargetOutsideTheDeclTableIsReported 核第二种漏报：
// 目标不在声明表里时要**报出来**，不许静默跳过。
//
// 🔴 「查不到」不等于「没有」。静默跳过等于把一个盲区说成干净。
func TestR12_TargetOutsideTheDeclTableIsReported(t *testing.T) {
	decls, entry, info := declsFromSource(t, `package p
func (l *Ledger) entry() { somethingElsewhere(l) }
`)
	bad := reachableViolations(decls, info, entry.Body, "l", "entry")
	if len(bad) == 0 {
		t.Fatal("目标断言失败: 表外目标被静默跳过了")
	}
	if !strings.Contains(bad[0], "表外目标") {
		t.Fatalf("要明写成表外目标，实为 %v", bad)
	}
}

// TestR12_DeclTableIsTheProductionOne 核那条纪律：
// 探针与判据用的是**同一个**声明表构建办法。
//
// 🔴 拿一份和产品不一样的表去测，等于没测——原先测试里人为保留了空声明，
// 而实际的表先过滤掉了空函数体，两者对不上。
func TestR12_DeclTableIsTheProductionOne(t *testing.T) {
	decls, _, _ := declsFromSource(t, `package p
func (l *Ledger) entry() { declaredOnly(l) }
func declaredOnly(led *Ledger)
`)
	d, ok := decls["declaredOnly"]
	if !ok {
		t.Fatal("目标断言失败: 没有函数体的声明没进表——那会让它与「表外目标」分不开")
	}
	if d.Body != nil {
		t.Fatal("这个探针里 declaredOnly 本就没有函数体")
	}
}

// TestR13_AliasNamedLikeABuiltinIsStillTracked 核那条要害：
// 把一个访问库的局部函数别名**改名成 len 或 string**，照样要查得到。
//
// 🔴 按拼写过滤的方向正好反了：它先按名字把 len／string 滤掉，于是改个名就漏报。
func TestR13_AliasNamedLikeABuiltinIsStillTracked(t *testing.T) {
	for _, name := range []string{"len", "string", "append", "copy"} {
		t.Run("改名成 "+name, func(t *testing.T) {
			decls, entry, info := declsFromSource(t, `package p
type L struct{ db D }
type D struct{}

func (D) Query() {}
func helper(l *L) { l.db.Query() }
func (l *L) entry() {
	`+name+` := helper
	`+name+`(l)
}
`)
			bad := reachableViolations(decls, info, entry.Body, "l", "entry")
			if len(bad) == 0 {
				t.Fatalf("目标断言失败: 别名改名成 %s 之后就漏报了", name)
			}
			if !strings.Contains(bad[0], "helper") {
				t.Fatalf("链路要指到那个助手，实为 %v", bad)
			}
		})
	}
}

// TestR13_UserDefinedConversionIsNotReported 核反方向那一半：
// 用户自己定义的**类型转换**不得被误报成查不到的调用目标。
func TestR13_UserDefinedConversionIsNotReported(t *testing.T) {
	decls, entry, info := declsFromSource(t, `package p
type L struct{ db D }
type D struct{}
type Celsius float64

func (l *L) entry() {
	var x float64 = 1
	_ = Celsius(x)
	_ = len("abc")
	_ = string(rune(65))
}
`)
	bad := reachableViolations(decls, info, entry.Body, "l", "entry")
	if len(bad) != 0 {
		t.Fatalf("目标断言失败: 类型转换与内建被误报成了调用目标: %v", bad)
	}
}

// TestR13_CallsInsideArgumentsAreStillTracked 核「继续递归所有实参」：
// 包在内建调用实参里的那一处库访问照样要查得到。
func TestR13_CallsInsideArgumentsAreStillTracked(t *testing.T) {
	decls, entry, info := declsFromSource(t, `package p
type L struct{ db D }
type D struct{}

func (D) Query() string { return "" }
func helper(l *L) string { return l.db.Query() }
func (l *L) entry() { _ = len(helper(l)) }
`)
	bad := reachableViolations(decls, info, entry.Body, "l", "entry")
	if len(bad) == 0 {
		t.Fatal("目标断言失败: 包在内建实参里的那一处库访问没被查出来")
	}
}
