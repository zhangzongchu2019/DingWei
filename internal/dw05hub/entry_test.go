package dw05hub

import (
	"context"
	"errors"
	"fmt"
	"go/build"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwcheck"
	"github.com/zhangzongchu2019/dingwei/internal/version"
)

// 本文件是 cmd/dw05hub/README.md 那六条接口要求的读数落点。
//
// 🔴 六条各有一条「只红它」的变异，取法写在每条用例的注释里；
// 哪一条拿不到专属变异就写明理由，不拿「论证成立」顶替读数。

// 六条要求各自的断言码。写成常量只为让失败信息里带得上编号。
const (
	codeR1 = "DW05-ENTRY-R1" // 入口包 ./cmd/dw05hub、产物名 dw05hub、package main
	codeR2 = "DW05-ENTRY-R2" // -version 含注入的 40 位 commit，且不依赖任何外部依赖
	codeR3 = "DW05-ENTRY-R3" // 版本常量取 internal/version.Commit
	codeR4 = "DW05-ENTRY-R4" // 三个环境变量名与镜像默认值
	codeR5 = "DW05-ENTRY-R5" // 不读任何 TLS 证书文件
	codeR6 = "DW05-ENTRY-R6" // 路由按完整的 /dw05/ 前缀注册
	codeR7 = "DW05-ENTRY-R7" // 首次建库时 hub.db 与 -wal、-shm 必须是 0600
)

// cmdDir 是入口包在本包里的相对位置。
const cmdDir = "../../cmd/dw05hub"

var hex40 = regexp.MustCompile(`[0-9a-f]{40}`)

// ---------- 测试桩 ----------

// recordingDeps 记账三处外部依赖各被调了几次，并一律回错。
//
// 「一调就错」是故意的：R2 要核的是**一处都没碰**，所以哪怕被碰一下，
// 除了计数变化之外还会让 Main 的返回码变成 1 —— 两个读数同时转。
type recordingDeps struct {
	stateDirCalls int
	openDBCalls   int
	listenCalls   int
}

func (d *recordingDeps) deps() Deps {
	return Deps{
		PrepareStateDir: func(string) error {
			d.stateDirCalls++
			return errors.New("桩：状态目录不可用")
		},
		OpenDB: func(context.Context, string) (DB, error) {
			d.openDBCalls++
			return nil, errors.New("桩：开不了库")
		},
		Listen: func(context.Context, string) (net.Listener, error) {
			d.listenCalls++
			return nil, errors.New("桩：绑不了端口")
		},
	}
}

func (d *recordingDeps) total() int { return d.stateDirCalls + d.openDBCalls + d.listenCalls }

type stubDB struct {
	mu     sync.Mutex
	closed bool
}

func (s *stubDB) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func (s *stubDB) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

type syncBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// okDeps 是三处都成功的桩：状态目录直接过，库是内存桩，监听绑回环随机口。
func okDeps() (Deps, *stubDB) {
	db := &stubDB{}
	return Deps{
		PrepareStateDir: func(string) error { return nil },
		OpenDB:          func(context.Context, string) (DB, error) { return db, nil },
		Listen: func(ctx context.Context, addr string) (net.Listener, error) {
			var lc net.ListenConfig
			return lc.Listen(ctx, "tcp", "127.0.0.1:0")
		},
	}, db
}

// emptyEnv 是「三个变量都没置」的环境。
func emptyEnv(string) string { return "" }

// setCommit 把 internal/version.Commit 临时换成 want，跑完还原。
//
// 🔴 还原用 t.Cleanup 而不是 defer：本文件里几条用例都要换它，
// 漏还原会让后一条用例读到前一条的值，读数就不是自己那条的了。
func setCommit(t *testing.T, want string) {
	t.Helper()
	old := version.Commit
	version.Commit = want
	t.Cleanup(func() { version.Commit = old })
}

// ---------- R1 ----------

// TestR1_EntryPackageIsExecutableMain 核第一条：入口包在 ./cmd/dw05hub 下、
// 是一个**可执行的 main 包**，而不是只有目录、只有测试文件、或者一个库包。
//
// 判法与 deploy/dw05/build-hub.sh 那一道同形：它用
// `go list -e -f '{{.Name}}'` 判包名必须等于 main、非测试 GoFiles 必须非零；
// 这里用 go/build.ImportDir 取同样两项，不起子进程。
//
// 🔴 专属变异（只红本条）：把 cmd/dw05hub/main.go 的 `package main` 改成
// `package dw05hubmain`。那样改之后 cmd/dw05hub 仍然编得过（它成了一个库包，
// 目录里没有测试文件），所以本包其余用例全绿，只有本条转红。
// 这正是把断言写在 internal/dw05hub 而不是写在 package main 自己身上的理由：
// 写在那边的话，改掉那一行会让整个包编不过、六条一起红，拿不到专属读数。
func TestR1_EntryPackageIsExecutableMain(t *testing.T) {
	abs, err := filepath.Abs(cmdDir)
	if err != nil {
		t.Fatalf("[%s] 解析入口包路径: %v", codeR1, err)
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		t.Fatalf("[%s] 入口包目录不存在：%s（stat err=%v）", codeR1, abs, err)
	}
	pkg, err := build.ImportDir(abs, 0)
	if err != nil {
		t.Fatalf("[%s] %s 解析不成一个 Go 包：%v", codeR1, cmdDir, err)
	}
	if pkg.Name != "main" {
		t.Fatalf("[%s] %s 的包名是 %q，不是 main —— "+
			"非 main 包 go build 会产出一个 ar archive（库），"+
			"镜像里要等跑 -version 才爆", codeR1, cmdDir, pkg.Name)
	}
	if len(pkg.GoFiles) == 0 {
		t.Fatalf("[%s] %s 下没有非测试 Go 文件（只有 main_test.go 时 go build 抛 "+
			"no non-test Go files）", codeR1, cmdDir)
	}
	if !pkg.IsCommand() {
		t.Fatalf("[%s] go/build 不认为 %s 是一个命令", codeR1, cmdDir)
	}
	t.Logf("[%s] 读数：pkg_name=%s non_test_go_files=%d 文件=%v",
		codeR1, pkg.Name, len(pkg.GoFiles), pkg.GoFiles)
}

// TestEntryMainIsThin 核「入口只做入口」：cmd/dw05hub 只 import os 与本装配包。
func TestEntryMainIsThin(t *testing.T) {
	imports, err := dwcheck.Imports(cmdDir, false)
	if err != nil {
		t.Fatalf("读 %s 的 import: %v", cmdDir, err)
	}
	want := []string{"os", "github.com/zhangzongchu2019/dingwei/internal/dw05hub"}
	sort.Strings(want)
	got := append([]string(nil), imports...)
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("cmd/dw05hub 的 import 是 %v，期望恰好 %v —— "+
			"入口多 import 一个包就是开始在 main 里长实现", got, want)
	}
	t.Logf("读数：cmd/dw05hub import 数=%d 清单=%v", len(got), got)
}

// ---------- R2 ----------

// TestR2_VersionFlagPrintsCommitAndTouchesNoDependency 核第二条：
// `-version` 输出里含那 40 位 commit，且**不依赖任何外部依赖**就能跑完退出。
//
// 后半句是 Dockerfile 那一步的前提：构建层里跑
// `/out/dw05hub -version | grep -qF "$SOURCE_COMMIT"`，那一层没有库文件、
// 没有状态目录、没有网络可用保证。
//
// 🔴 专属变异（只红本条）：在 Main 里把 `-version` 那一段挪到
// `deps.PrepareStateDir(...)` 之后（例如在打印前插一行
// `if err := deps.PrepareStateDir(LoadConfig(getenv).StateDir); err != nil { return 1 }`）。
// 本条的桩「一调就错」⇒ 返回码变 1、计数非零，两处同时转红；
// 而 R3 用的是三处都成功的桩，-version 照样打印 ⇒ R3 仍绿。
func TestR2_VersionFlagPrintsCommitAndTouchesNoDependency(t *testing.T) {
	setCommit(t, "abcdef0123456789abcdef0123456789abcdef01")
	rec := &recordingDeps{}
	var out, errOut strings.Builder

	code := Main(context.Background(), []string{"-version"}, &out, &errOut, emptyEnv, rec.deps())

	if code != 0 {
		t.Fatalf("[%s] -version 的退出码是 %d，期望 0；stderr=%q", codeR2, code, errOut.String())
	}
	if m := hex40.FindString(out.String()); m == "" {
		t.Fatalf("[%s] -version 的输出里没有 40 位十六进制 commit：%q", codeR2, out.String())
	}
	if rec.total() != 0 {
		t.Fatalf("[%s] -version 碰了外部依赖：状态目录 %d 次、开库 %d 次、监听 %d 次 —— "+
			"构建层里这三样都没有，碰一下就跑不完", codeR2,
			rec.stateDirCalls, rec.openDBCalls, rec.listenCalls)
	}
	t.Logf("[%s] 读数：rc=%d stdout=%q 外部依赖调用次数 state=%d db=%d listen=%d",
		codeR2, code, strings.TrimSpace(out.String()),
		rec.stateDirCalls, rec.openDBCalls, rec.listenCalls)
}

// ---------- R3 ----------

// TestR3_VersionStringTracksInternalVersionCommit 核第三条：
// 版本常量取的是 internal/version.Commit 这一个注入点，不是自己另立的一份。
//
// 判法是换两次值各读一次：只有真的读那个变量，输出才会跟着变。
// 「输出里有个 40 位十六进制」这件事 R2 已经核过，本条核的是**值跟着谁走**。
//
// 🔴 专属变异（只红本条）：在 internal/dw05hub 里另立一个
// `const commit = "<40 位十六进制>"` 并让 VersionLine 打印它。
// 那样改之后 R2 仍绿（输出里照样有 40 位十六进制、照样不碰依赖），只有本条转红。
func TestR3_VersionStringTracksInternalVersionCommit(t *testing.T) {
	deps, _ := okDeps()
	const a = "1111111111111111111111111111111111111111"
	const b = "0123456789abcdef0123456789abcdef01234567"

	read := func(want string) string {
		setCommit(t, want)
		var out, errOut strings.Builder
		if code := Main(context.Background(), []string{"-version"}, &out, &errOut, emptyEnv, deps); code != 0 {
			t.Fatalf("[%s] -version 退出码 %d，stderr=%q", codeR3, code, errOut.String())
		}
		return strings.TrimSpace(out.String())
	}

	lineA := read(a)
	if !strings.Contains(lineA, a) {
		t.Fatalf("[%s] 把 version.Commit 置成 %s 之后，输出里没有它：%q —— "+
			"说明版本取的不是 internal/version.Commit", codeR3, a, lineA)
	}
	lineB := read(b)
	if !strings.Contains(lineB, b) || strings.Contains(lineB, a) {
		t.Fatalf("[%s] 把 version.Commit 换成 %s 之后输出是 %q —— "+
			"它没跟着那个变量走（含旧值=%v、含新值=%v）", codeR3, b, lineB,
			strings.Contains(lineB, a), strings.Contains(lineB, b))
	}
	if !strings.Contains(lineB, version.Version) {
		t.Fatalf("[%s] 输出里没有 internal/version.Version（%s）：%q",
			codeR3, version.Version, lineB)
	}
	t.Logf("[%s] 读数：置 %s 得 %q；置 %s 得 %q", codeR3, a, lineA, b, lineB)
}

// ---------- R4 ----------

// TestR4_ConfigReadsThreeEnvNamesWithImageDefaults 核第四条：
// 监听取 DW05_HUB_ADDR、库取 DW05_DB_PATH、状态目录取 DW05_STATE_DIR，
// 默认值与 deploy/dw05/Dockerfile 的 ENV 一行一字不差。
//
// 三个名字与三个默认值在本用例里都**写成字面量**，不引用包里的常量 ——
// 引用常量的话，改常量时两边一起变，这条判据就空了。
//
// 🔴 专属变异（只红本条）：把 DefaultAddr 从 "0.0.0.0:8905" 改成 "127.0.0.1:8905"
// （或把 EnvAddr 改成 "DW05_ADDR"）。R2／R3 不读环境、R5／R6 不碰配置 ⇒ 只有本条转红。
func TestR4_ConfigReadsThreeEnvNamesWithImageDefaults(t *testing.T) {
	// 一、三个都没置时回落到镜像默认值。
	var asked []string
	cfg := LoadConfig(func(name string) string {
		asked = append(asked, name)
		return ""
	})
	if cfg.Addr != "0.0.0.0:8905" {
		t.Fatalf("[%s] 监听默认值是 %q，期望 0.0.0.0:8905 —— "+
			"容器内监听 0.0.0.0 是要求的形状：宿主侧由 --publish 127.0.0.1:8905:8905 "+
			"只在回环上发布，容器内改成 127.0.0.1 会让 docker 的转发连不上它",
			codeR4, cfg.Addr)
	}
	if cfg.DBPath != "/data/db/hub.db" {
		t.Fatalf("[%s] 库默认值是 %q，期望 /data/db/hub.db", codeR4, cfg.DBPath)
	}
	if cfg.StateDir != "/data/state" {
		t.Fatalf("[%s] 状态目录默认值是 %q，期望 /data/state", codeR4, cfg.StateDir)
	}

	// 二、读的恰好是那三个名字，一个不多一个不少。
	sort.Strings(asked)
	wantNames := []string{"DW05_DB_PATH", "DW05_HUB_ADDR", "DW05_STATE_DIR"}
	if strings.Join(asked, ",") != strings.Join(wantNames, ",") {
		t.Fatalf("[%s] 入口问了环境变量 %v，期望恰好 %v", codeR4, asked, wantNames)
	}

	// 三、三个都置上时取环境里的值。
	env := map[string]string{
		"DW05_HUB_ADDR":  "0.0.0.0:19905",
		"DW05_DB_PATH":   "/tmp/dw05-test/hub.db",
		"DW05_STATE_DIR": "/tmp/dw05-test/state",
	}
	got := LoadConfig(func(name string) string { return env[name] })
	if got.Addr != env["DW05_HUB_ADDR"] || got.DBPath != env["DW05_DB_PATH"] ||
		got.StateDir != env["DW05_STATE_DIR"] {
		t.Fatalf("[%s] 置上三个变量后读到 %+v，期望 %v", codeR4, got, env)
	}
	t.Logf("[%s] 读数：默认 addr=%s db=%s state=%s；问过的变量名=%v；置值后 %+v",
		codeR4, cfg.Addr, cfg.DBPath, cfg.StateDir, asked, got)
}

// ---------- R5 ----------

// tlsTokens 是「读证书」在代码里的词形。按**子串**不分大小写匹配：
// ListenAndServeTLS 与 tls.Config 都落在 "tls" 上，LoadX509KeyPair 落在 "x509" 上。
func tlsTokens() []string {
	return []string{"tls", "x509", "pkcs", "cert", ".pem", ".crt"}
}

// TestR5_EntryReadsNoTLSCertificate 核第五条：入口不读任何 TLS 证书文件。
//
// 判两半：① 两个目录的**代码**里不出现那几个词形（注释不算，用 AST 扫）；
// ② 两个包都不 import crypto/tls 与 crypto/x509。
//
// ⚠️ 能力边界，写明不假装：这是**字面**扫描 ＋ 直接 import 扫描。
// 拦得住「顺手写了一行 ListenAndServeTLS」「顺手加了个 certFile 配置项」，
// **拦不住**把名字在运行期拼出来、或者经某个中间包间接读证书。
//
// 🔴 专属变异（只红本条）：往 internal/dw05hub/entry.go 里加一行
// `_ = srv.ListenAndServeTLS("/etc/ssl/dw05.crt", "/etc/ssl/dw05.key")`。
// 那样改之后包仍编得过，R2／R3／R4／R6 全绿，只有本条转红。
func TestR5_EntryReadsNoTLSCertificate(t *testing.T) {
	forbidden := tlsTokens()
	for _, dir := range []string{".", cmdDir} {
		hits, err := dwcheck.ScanIdentifiers(dir, forbidden, false)
		if err != nil {
			t.Fatalf("[%s] 扫 %s: %v", codeR5, dir, err)
		}
		if len(hits) > 0 {
			t.Fatalf("[%s] %s 的代码里出现了读证书的词形：%v", codeR5, dir, hits)
		}
		bad, err := dwcheck.ForbiddenImports(dir,
			[]string{"crypto/tls", "crypto/x509"}, false)
		if err != nil {
			t.Fatalf("[%s] 读 %s 的 import: %v", codeR5, dir, err)
		}
		if len(bad) > 0 {
			t.Fatalf("[%s] %s import 了 %v", codeR5, dir, bad)
		}
		t.Logf("[%s] 读数：%s 命中 %d 条（词形 %d 个：%v），禁用 import 命中 %d 条",
			codeR5, dir, len(hits), len(forbidden), forbidden, len(bad))
	}

	// 变异读数（核这把刀本身拦得住）：真写一行加载证书的代码进去，扫描必须转红。
	inj := t.TempDir()
	src := "package bad\n\nimport \"crypto/tls\"\n\n" +
		"func load() { _, _ = tls.LoadX509KeyPair(\"/etc/ssl/dw05.crt\", \"/etc/ssl/dw05.key\") }\n"
	if err := os.WriteFile(filepath.Join(inj, "bad.go"), []byte(src), 0o600); err != nil {
		t.Fatalf("[%s] 写变异样本: %v", codeR5, err)
	}
	hits, err := dwcheck.ScanIdentifiers(inj, forbidden, false)
	if err != nil {
		t.Fatalf("[%s] 扫变异样本: %v", codeR5, err)
	}
	if len(hits) == 0 {
		t.Fatalf("[%s] 写了一行 tls.LoadX509KeyPair，扫描却没转红 —— 它现在拦不住", codeR5)
	}
	t.Logf("[%s] 变异读数：注入一行 tls.LoadX509KeyPair ⇒ 命中 %d 条（首条 %s）",
		codeR5, len(hits), hits[0])
}

// secretTokens 是机密在代码里的词形。
func secretTokens() []string {
	return []string{
		"secret", "appsecret", "app_secret", "passwd", "password",
		"privatekey", "private_key", "apikey", "api_key",
		"loadcredential", "credentials_directory", "bearer",
	}
}

// 入口既不带任何机密的**值**，也没有任何读凭据的**路径**：
// 结构体里没有密钥位、代码里不出现凭据词形、不读 systemd 的凭据目录。
//
// ⚠️ 照实写明：这同样只是字面扫描；它拦得住「顺手加了个 appSecret 字段」，
// 拦不住把名字拼出来。另有一条边界：部署制件里的
// dingwei-dw05-hub.service **没有** LoadCredential=，它给机密的那条路是
// `--env-file /etc/dingwei-dw05/hub.env`；本入口两条都不读，
// 读哪一条要等业务侧真有消费方时再定。
func TestEntryHoldsNoSecretAndReadsNoCredential(t *testing.T) {
	forbidden := secretTokens()
	for _, dir := range []string{".", cmdDir} {
		hits, err := dwcheck.ScanIdentifiers(dir, forbidden, false)
		if err != nil {
			t.Fatalf("扫 %s: %v", dir, err)
		}
		if len(hits) > 0 {
			t.Fatalf("%s 的代码里出现了机密词形：%v", dir, hits)
		}
		t.Logf("读数：%s 机密词形命中 %d 条（词形 %d 个）", dir, len(hits), len(forbidden))
	}

	// 变异读数：注入一个读 systemd 凭据目录的分支，扫描必须转红。
	inj := t.TempDir()
	src := "package bad\n\nimport \"os\"\n\n" +
		"func read() string { return os.Getenv(\"CREDENTIALS_DIRECTORY\") }\n"
	if err := os.WriteFile(filepath.Join(inj, "bad.go"), []byte(src), 0o600); err != nil {
		t.Fatalf("写变异样本: %v", err)
	}
	hits, err := dwcheck.ScanIdentifiers(inj, forbidden, false)
	if err != nil {
		t.Fatalf("扫变异样本: %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("注入了一处读凭据目录的代码，扫描却没转红 —— 它现在拦不住")
	}
	t.Logf("变异读数：注入一处读凭据目录 ⇒ 命中 %d 条（首条 %s）", len(hits), hits[0])
}

// TestHubOpensNoLocalIPC 核一条连带约定：入口只用 bridgeipc 的 PrepareStateDir，
// 不开本地 IPC —— 那是 bridge 的事，Hub 这边一个 socket 都不许起。
func TestHubOpensNoLocalIPC(t *testing.T) {
	forbidden := []string{"SocketPath", "bridge.sock"}
	for _, dir := range []string{".", cmdDir} {
		hits, err := dwcheck.ScanIdentifiers(dir, forbidden, false)
		if err != nil {
			t.Fatalf("扫 %s: %v", dir, err)
		}
		if len(hits) > 0 {
			t.Fatalf("%s 的代码里碰了 bridge 的本地 IPC：%v", dir, hits)
		}
		t.Logf("读数：%s 本地 IPC 词形命中 %d 条", dir, len(hits))
	}
}

// ---------- R6 ----------

// TestR6_RoutesAreRegisteredUnderFullDW05Prefix 核第六条：
// 上游看到的是**完整的 /dw05/ 前缀**，路由按 /dw05/... 注册。
//
// nginx 那条 `proxy_pass http://127.0.0.1:8905;` 后面不带 URI
// （判据 DW05-CT-005-S02），所以 Hub 收到的是 /dw05/login/...、/dw05/device/...。
// 写成 http.HandleFunc("/login/", …) 会让整条入口 404 —— 而且没有任何静态判据
// 能提前发现：片段的形状是对的、Hub 自己也起得来，只有真的请求一次才看得见。
// 所以本条按**真实请求**判，路径全写成字面量，不引用包里的常量。
//
// 🔴 专属变异（只红本条）：把 PathLogin 从 "/dw05/login/" 改成 "/login/"。
// 那样改之后 R2／R3／R4／R5 全绿（它们不碰路由），只有本条转红。
func TestR6_RoutesAreRegisteredUnderFullDW05Prefix(t *testing.T) {
	h := NewHandler()
	cases := []struct {
		path string
		want int
		why  string
	}{
		{"/dw05/login/", http.StatusNotImplemented, "登录面必须挂在完整前缀下"},
		{"/dw05/login/callback", http.StatusNotImplemented, "登录面的子路径同样归它"},
		{"/dw05/device/", http.StatusNotImplemented, "设备码面必须挂在完整前缀下"},
		{"/dw05/device/poll", http.StatusNotImplemented, "设备码面的子路径同样归它"},
		{"/dw05/healthz", http.StatusOK, "存活面只在回环可达，nginx 不转发它"},
		{"/login/", http.StatusNotFound, "剥掉前缀的路径 MUST NOT 被注册"},
		{"/device/", http.StatusNotFound, "剥掉前缀的路径 MUST NOT 被注册"},
		{"/dw05/", http.StatusNotFound, "放行面只有两条，其余一律 404"},
		{"/dw05/admin", http.StatusNotFound, "放行面只有两条，其余一律 404"},
		{"/", http.StatusNotFound, "前缀之外一律 404"},
	}
	readings := make([]string, 0, len(cases))
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "http://hub.example.com"+c.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Fatalf("[%s] GET %s 得 %d，期望 %d —— %s",
				codeR6, c.path, rec.Code, c.want, c.why)
		}
		// 入口不下发任何 Cookie：会话 Cookie 的形状是判据（DW05-CT-006），
		// 业务实现落地之前 MUST NOT 在入口里先造一个出来。
		if got := rec.Header().Values("Set-Cookie"); len(got) != 0 {
			t.Fatalf("[%s] GET %s 下发了 Set-Cookie %v —— "+
				"Cookie 的形状是判据，入口不许先造一个", codeR6, c.path, got)
		}
		readings = append(readings, fmt.Sprintf("%s=%d", c.path, rec.Code))
	}
	t.Logf("[%s] 读数（%d 条）：%s", codeR6, len(readings), strings.Join(readings, " "))
}

// ---------- R7 ----------

// TestR7_FirstRunCreatesDatabaseFilesAt0600 核第七条：首次建库时
// `hub.db` 与它的 `-wal`、`-shm` 必须是 **0600**，哪怕继承来的 umask 是 0022。
//
// 判法：把本进程的 umask 先压成 **0022**（复现容器里那个继承值），再走真实装配路径
// （`ProductionDeps` 的 `PrepareStateDir` 与 `OpenDB` 原样用，只把 `Listen` 换成绑回环
// 随机口并把地址交出来的桩——判的是文件 mode，不是监听面），然后在**服务还在跑的时候**
// 读那三件的 mode。
//   - 为什么必须在跑的时候读：`-shm` 在连接关掉之后会被 SQLite 删掉，
//     等退出之后再 stat 就只剩「文件不存在」，那是个读不出 mode 的空读数。
//   - 期望值 `0o600` 在本用例里**写成字面量**，不引用 `CreateUmask`：引用常量的话，
//     把常量改回 0o022 时两边一起变，这条判据当场失效。
//
// 🔴 专属变异（只红本条）：把 `CreateUmask` 从 `0o077` 改回 `0o022`
// （或把 `run()` 里那一段 `setProcessUmask` 整个删掉）。其余用例都用桩库、不建真文件，
// 所以一条都不受影响 ⇒ 只有本条转红，读数是 `mode=0644`。
func TestR7_FirstRunCreatesDatabaseFilesAt0600(t *testing.T) {
	if !umaskSupported {
		t.Skipf("[%s] 本平台置不了 umask（产物只在 linux 容器里跑）", codeR7)
	}
	// 复现容器里继承来的那个值，并在跑完还原——umask 是进程级的，
	// 不还原会让后面的用例跑在本用例留下的值上。
	const inherited = 0o022
	before := setProcessUmask(inherited)
	t.Cleanup(func() { setProcessUmask(before) })

	root := t.TempDir()
	dbDir := filepath.Join(root, "db")
	// 库目录显式给 0700（清单第 21 行就是 0700），不靠 umask 现建。
	if err := os.MkdirAll(dbDir, 0o700); err != nil {
		t.Fatalf("[%s] 建库目录: %v", codeR7, err)
	}
	if err := os.Chmod(dbDir, 0o700); err != nil {
		t.Fatalf("[%s] 定库目录权限: %v", codeR7, err)
	}
	dbPath := filepath.Join(dbDir, "hub.db")
	stateDir := filepath.Join(root, "state")
	env := map[string]string{
		"DW05_HUB_ADDR":  "127.0.0.1:0",
		"DW05_DB_PATH":   dbPath,
		"DW05_STATE_DIR": stateDir,
	}

	// 真实依赖：状态目录与开库都走产品那一份，只把监听换成桩并把地址交出来。
	deps := ProductionDeps()
	addrCh := make(chan string, 1)
	deps.Listen = func(ctx context.Context, _ string) (net.Listener, error) {
		var lc net.ListenConfig
		l, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
		if err == nil {
			addrCh <- l.Addr().String()
		}
		return l, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	out, errOut := &syncBuffer{}, &syncBuffer{}
	go func() {
		done <- Main(ctx, nil, out, errOut, func(k string) string { return env[k] }, deps)
	}()
	select {
	case <-addrCh:
	case <-time.After(20 * time.Second):
		cancel()
		t.Fatalf("[%s] 20s 内没起起来；stderr=%q", codeR7, errOut.String())
	}

	// 🔴 在服务还在跑的时候读：-shm 关库之后会被删掉。
	readings := make([]string, 0, 3)
	var bad []string
	for _, suffix := range []string{"", "-wal", "-shm"} {
		p := dbPath + suffix
		info, err := os.Stat(p)
		if err != nil {
			bad = append(bad, fmt.Sprintf("%s：stat 不到（%v）", filepath.Base(p), err))
			continue
		}
		perm := info.Mode().Perm()
		readings = append(readings, fmt.Sprintf("%s=%#o", filepath.Base(p), perm))
		if perm != 0o600 {
			bad = append(bad, fmt.Sprintf("%s mode=%#o，清单要求 0600", filepath.Base(p), perm))
		}
	}
	nowMask := setProcessUmask(inherited)
	setProcessUmask(nowMask)

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("[%s] 退出码 %d；stderr=%q", codeR7, code, errOut.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("[%s] 30s 内没退出", codeR7)
	}

	if len(bad) > 0 {
		t.Fatalf("[%s] 首次建库的权限不对（继承 umask=%#o，入口置后=%#o）：%s —— "+
			"要求见 DW05-CT-002-S04：权限按绝对值判、不依赖 umask",
			codeR7, inherited, nowMask, strings.Join(bad, "；"))
	}
	t.Logf("[%s] 读数：继承 umask=%#o、入口置后=%#o、三件 mode %s；stdout=%q",
		codeR7, inherited, nowMask, strings.Join(readings, " "),
		strings.TrimSpace(out.String()))
}

// ---------- 起服务与优雅退出 ----------

// TestServeShutsDownGracefullyOnStop 核「起服务、优雅退出」：
// 服务起得来、能应答，收到停止信号后 Shutdown 走完、返回码 0、库被关掉。
//
// docker stop 发的是 SIGTERM（unit 里 KillSignal=SIGTERM、
// `docker stop --timeout 30`）。这里用取消父 context 触发同一条退出路径
// —— signal.NotifyContext 是从它派生的，不往自己进程上真发信号，
// 免得把 go test 的进程组也带下去。
func TestServeShutsDownGracefullyOnStop(t *testing.T) {
	addrCh := make(chan string, 1)
	deps, db := okDeps()
	inner := deps.Listen
	deps.Listen = func(ctx context.Context, addr string) (net.Listener, error) {
		l, err := inner(ctx, addr)
		if err == nil {
			addrCh <- l.Addr().String()
		}
		return l, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	out := &syncBuffer{}
	errOut := &syncBuffer{}
	go func() { done <- Main(ctx, nil, out, errOut, emptyEnv, deps) }()

	var listenAddr string
	select {
	case listenAddr = <-addrCh:
	case <-time.After(5 * time.Second):
		cancel()
		t.Fatalf("5s 内没起监听；stderr=%q", errOut.String())
	}
	resp, err := http.Get("http://" + listenAddr + "/dw05/healthz")
	if err != nil {
		cancel()
		t.Fatalf("请求存活面: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("存活面返回 %d，期望 200", resp.StatusCode)
	}

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("优雅退出的返回码是 %d，期望 0；stderr=%q", code, errOut.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("10s 内没退出 —— 优雅退出没走通")
	}
	if !db.isClosed() {
		t.Fatal("退出时没关库")
	}
	if !strings.Contains(out.String(), "优雅退出") {
		t.Fatalf("退出路径没留下读数：%q", out.String())
	}
	t.Logf("读数：存活面 %d、返回码 0、库已关；stdout=%q",
		resp.StatusCode, strings.TrimSpace(out.String()))
}

// TestRunRefusesExtraArguments 核参数面：入口只认 -version，多余参数照实回错。
func TestRunRefusesExtraArguments(t *testing.T) {
	rec := &recordingDeps{}
	var out, errOut strings.Builder
	if code := Main(context.Background(), []string{"serve"}, &out, &errOut, emptyEnv, rec.deps()); code != 1 {
		t.Fatalf("多余参数的返回码是 %d，期望 1", code)
	}
	if rec.total() != 0 {
		t.Fatalf("参数不对时碰了外部依赖 %d 次", rec.total())
	}
	t.Logf("读数：rc=1 stderr=%q 外部依赖调用 %d 次",
		strings.TrimSpace(errOut.String()), rec.total())
}

// TestRunReportsStartupFailures 核三处装配失败各自照实回错，不静默回落。
func TestRunReportsStartupFailures(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Deps)
		want string
	}{
		{"状态目录", func(d *Deps) {
			d.PrepareStateDir = func(string) error { return errors.New("权限位不是 0700") }
		}, "状态目录"},
		{"开库", func(d *Deps) {
			d.OpenDB = func(context.Context, string) (DB, error) { return nil, errors.New("只读文件系统") }
		}, "开库"},
		{"监听", func(d *Deps) {
			d.Listen = func(context.Context, string) (net.Listener, error) {
				return nil, errors.New("端口被占")
			}
		}, "监听"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			deps, _ := okDeps()
			c.mut(&deps)
			var out, errOut strings.Builder
			code := Main(context.Background(), nil, &out, &errOut, emptyEnv, deps)
			if code != 1 {
				t.Fatalf("%s 失败时返回码是 %d，期望 1", c.name, code)
			}
			if !strings.Contains(errOut.String(), c.want) {
				t.Fatalf("%s 失败时 stderr 里没说清是哪一步：%q", c.name, errOut.String())
			}
			t.Logf("读数：%s ⇒ rc=1 stderr=%q", c.name, strings.TrimSpace(errOut.String()))
		})
	}
}
