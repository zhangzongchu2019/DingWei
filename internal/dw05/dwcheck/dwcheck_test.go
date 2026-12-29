package dwcheck_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwcheck"
)

// deliveryPathDirs 是「投递路径」的那几个包。
func deliveryPathDirs() []string {
	return []string{"../ledger", "../routing", "../dedup", "../authz", "../envelope"}
}

// TestDL001_S04_DeliveryPathDoesNotReadAnswered 核 S04：投递路径上不存在任何
// 读取 answered 视图、等待回信或据回信推进投递的分支。
func TestDL001_S04_DeliveryPathDoesNotReadAnswered(t *testing.T) {
	forbidden := []string{"answered", "waitforreply", "awaitreply"}
	for _, dir := range deliveryPathDirs() {
		hits, err := dwcheck.ScanIdentifiers(dir, forbidden, false)
		if err != nil {
			t.Fatalf("扫 %s: %v", dir, err)
		}
		if len(hits) > 0 {
			t.Fatalf("[DW05-MUT-T-77a] 投递路径 %s 里出现了读取 answered 或等待回信的代码:\n%v", dir, hits)
		}
	}

	// 结构形态：投递路径的包都不 import 派生视图包。
	const derivedPkg = "github.com/zhangzongchu2019/dingwei/internal/dw05/derived"
	for _, dir := range deliveryPathDirs() {
		found, err := dwcheck.ForbiddenImports(dir, []string{derivedPkg}, false)
		if err != nil {
			t.Fatalf("扫 %s 的 import: %v", dir, err)
		}
		if len(found) > 0 {
			t.Fatalf("投递路径 %s import 了派生视图包: %v", dir, found)
		}
	}
}

// TestScanIdentifiersTurnsRedOnInjectedBranch 是上一条的变异读数：
// 故意加一个「等回信再标完成」的分支，检查必须转红。
func TestScanIdentifiersTurnsRedOnInjectedBranch(t *testing.T) {
	dir := t.TempDir()
	src := `package injected

type ledgerLike struct{ answered bool }

// 故意加的一个「等回信再标完成」的分支。
func advance(l ledgerLike) string {
	if l.answered {
		return "given"
	}
	return "stored"
}
`
	if err := os.WriteFile(filepath.Join(dir, "injected.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	hits, err := dwcheck.ScanIdentifiers(dir, []string{"answered"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("故意加了一个读 answered 的分支，检查却没转红——它现在拦不住")
	}
	if hits[0].Word != "answered" {
		t.Fatalf("命中读数不对: %+v", hits[0])
	}
}

// TestScanIdentifiersIgnoresComments 核「注释不进 AST」这一点本身。
//
// 不核它的话，上面那条判据的「不看注释」就只是一句说法。
func TestScanIdentifiersIgnoresComments(t *testing.T) {
	dir := t.TempDir()
	src := `package commented

// 本包 MUST NOT 读 answered —— 这句注释含那个词，但它不是代码。
func noop() {}
`
	if err := os.WriteFile(filepath.Join(dir, "commented.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	hits, err := dwcheck.ScanIdentifiers(dir, []string{"answered"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("注释被当成了代码: %v", hits)
	}
	// 同一份文件用词面扫描**会**命中——两者的作用域不同，不可互相替代。
	wordHits, err := dwcheck.ScanWords([]string{dir}, []string{"answered"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(wordHits) == 0 {
		t.Fatal("词面扫描应当命中注释里的那个词（这正是它与 AST 扫描的区别）")
	}
}

// TestNoTCPListenInDW05 核那条硬约束的静态形态：
// 0.5 的代码里不出现任何监听 TCP 的调用。
func TestNoTCPListenInDW05(t *testing.T) {
	// 🔴 用 AST 扫而不是词面扫：bridgeipc 的包注释里写着「没有任何
	// net.Listen("tcp")」，词面扫描会把这条判据的说明本身判成违例。
	// 被禁的是**代码里**出现的 "tcp" 一类网络名与 TCP 专用监听 API；
	// ipc_unix.go 里读 /proc/net/tcp 取监听面读数不在此列
	// （那个字面量是 "/proc/net/tcp"，不含带引号的 "tcp"）。
	forbidden := []string{`"tcp"`, `"tcp4"`, `"tcp6"`, "ListenTCP", "ListenAndServe"}
	for _, dir := range []string{
		"../bridgeipc", "../pipeline", "../ledger", "../viewstream",
		"../routing", "../envelope", "../authz", "../dedup", "../store",
	} {
		hits, err := dwcheck.ScanIdentifiers(dir, forbidden, false)
		if err != nil {
			t.Fatalf("扫 %s: %v", dir, err)
		}
		if len(hits) > 0 {
			t.Fatalf("0.5 的代码里出现了 TCP 监听: %v", hits)
		}
	}

	// 变异读数：真写一行 net.Listen("tcp", ...) 进去，检查必须转红。
	inj := t.TempDir()
	if err := os.WriteFile(filepath.Join(inj, "bad.go"), []byte(
		"package bad\n\nimport \"net\"\n\nfunc listen() { _, _ = net.Listen(\"tcp\", \"127.0.0.1:0\") }\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}
	hits, err := dwcheck.ScanIdentifiers(inj, forbidden, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("写了一行回环 TCP 监听，检查却没转红——它现在拦不住")
	}
}

// TestMissingDetectsForbiddenFields 核清单核对这个小工具本身。
func TestMissingDetectsForbiddenFields(t *testing.T) {
	list := []string{"verified.sender", "binding.revoked", "server_now_ms"}
	if hits := dwcheck.Missing(list, dwcheck.SelfStatedFieldTokens()); len(hits) != 0 {
		t.Fatalf("干净的清单不该命中: %v", hits)
	}
	tainted := append(append([]string{}, list...), "declared.intent")
	hits := dwcheck.Missing(tainted, dwcheck.SelfStatedFieldTokens())
	if len(hits) == 0 {
		t.Fatal("清单里混进自述字段之后必须命中")
	}
}

// TestImportsReadsRealPackage 核 import 扫描能读真包。
func TestImportsReadsRealPackage(t *testing.T) {
	imports, err := dwcheck.Imports("../ledger", false)
	if err != nil {
		t.Fatal(err)
	}
	var sawStore bool
	for _, p := range imports {
		if p == "github.com/zhangzongchu2019/dingwei/internal/dw05/store" {
			sawStore = true
		}
	}
	if !sawStore {
		t.Fatalf("ledger 应当 import store，实际 import 清单: %v", imports)
	}
}
