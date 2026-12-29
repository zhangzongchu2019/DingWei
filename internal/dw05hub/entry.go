// Package dw05hub 是 0.5 Hub 二进制的装配层：读配置、挂路由、起服务、优雅退出。
//
// 🔴 本包**不含业务逻辑**。0.5 的业务一律在 internal/dw05 一侧，本包只把它接起来。
// 拆成一个包而不是全写在 cmd/dw05hub/main.go 里，只为一件事：让
// cmd/dw05hub/main.go 那条 `package main` 成为**可以单独被变异的一项**——
// 判据 R1（入口必须是可执行的 main 包）需要一条「只红它」的变异读数，
// 而把断言写在 package main 自己身上时，改掉那一行会让整个包编不过、
// 六条断言一起红（共用一把刀），拿不到专属读数。
//
//	R1 入口包 ./cmd/dw05hub、产物名 dw05hub、package main
//	R2 支持 -version 且输出含注入的 40 位 commit，且不依赖任何外部依赖
//	R3 版本常量取 internal/version.Commit
//	R4 监听取 DW05_HUB_ADDR、库取 DW05_DB_PATH、状态目录取 DW05_STATE_DIR
//	R5 不读任何 TLS 证书文件（TLS 在 nginx 终止）
//	R6 上游看到的是完整的 /dw05/ 前缀，路由按 /dw05/... 注册
package dw05hub

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/bridgeipc"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
	"github.com/zhangzongchu2019/dingwei/internal/version"
)

// 三个环境变量的名字（R4）。名字写成常量，改名时只有一处可改。
const (
	// EnvAddr 是监听地址。
	EnvAddr = "DW05_HUB_ADDR"
	// EnvDBPath 是 SQLite 主库的**文件**路径（WAL 与 shm 与它同目录同卷）。
	EnvDBPath = "DW05_DB_PATH"
	// EnvStateDir 是运行期状态目录（非库）。
	EnvStateDir = "DW05_STATE_DIR"
)

// 三个默认值，与 deploy/dw05/Dockerfile 的 ENV 一行一字不差（R4）。
//
// 🔴 DefaultAddr 是 0.0.0.0:8905 而**不是** 127.0.0.1:8905，这是要求的形状不是疏忽：
// 容器跑在自己的 network namespace 里，宿主侧由 `--publish 127.0.0.1:8905:8905`
// 只在回环上发布；容器内改成 127.0.0.1 会让 docker 的端口转发连不上它，
// 等于把服务关死。「不得有 0.0.0.0 监听」那条判据的作用域是**宿主 netns**。
const (
	// DefaultAddr 是镜像里 DW05_HUB_ADDR 的默认值。
	DefaultAddr = "0.0.0.0:8905"
	// DefaultDBPath 是镜像里 DW05_DB_PATH 的默认值。
	DefaultDBPath = "/data/db/hub.db"
	// DefaultStateDir 是镜像里 DW05_STATE_DIR 的默认值。
	DefaultStateDir = "/data/state"
)

// 两条放行面的前缀（R6）。
//
// 🔴 nginx 那条 `proxy_pass http://127.0.0.1:8905;` **后面不带 URI**
// （判据 DW05-CT-005-S02），所以上游收到的是**原始 URI**：
// `/dw05/login/...` 与 `/dw05/device/...`，不是 `/login/`、`/device/`。
// 写成 http.HandleFunc("/login/", …) 会让整条入口 404，而且没有任何静态判据
// 能提前发现——所以这里把前缀写成常量，并由 R6 的用例按真实请求核一遍。
const (
	// PathPrefix 是 0.5 在上游的整个前缀。
	PathPrefix = "/dw05/"
	// PathLogin 是登录回跳与扫码面。
	PathLogin = PathPrefix + "login/"
	// PathDevice 是设备码轮询面。
	PathDevice = PathPrefix + "device/"
	// PathHealth 是存活面。nginx 片段只转发 login 与 device 两条，
	// 其余 /dw05/... 在边缘就是 404 ⇒ 本条只在回环上可达，供宿主侧核「容器起没起来」。
	PathHealth = PathPrefix + "healthz"
)

// CreateUmask 是入口在建任何文件之前置下的进程 umask（R7）。
//
// **为什么取置 umask，而不是建完库再显式 chmod 0600**（取舍照实写）：
//   - 那三个文件**不是入口建的**：`hub.db`／`-wal`／`-shm` 由 modernc/sqlite 在包里创建，
//     入口手里压根没有那几个 fd，给不了 mode。显式路线只能是**事后 chmod**，于是
//     ① 文件先以 0644 存在一小段时间，窗口虽小但真实存在；
//     ② 要把 `-wal`／`-shm` 这两个后缀**写死在入口里**，等于把 SQLite 的实现细节抄一份出来；
//     ③ 每次启动都得重做，而且 store 将来多建一个文件就漏一个。
//     置 umask 在**创建那一刻**就生效，上面三条一条都不沾。
//   - 代价也照实写：umask 是**进程级**的，此后这个进程建的任何文件、任何目录都受它约束。
//     对本二进制这是想要的（它写的全是 0700 目录下的属主私有数据），但作用面确实比
//     一次定点 chmod 宽；它还会被子进程继承（本入口今天不起任何子进程）。
//   - 🔴 **不两样都做**：两条重叠的修法会让 R7 那把刀失去排他性 —— 把 umask 改回 0022 时
//     chmod 仍把 mode 兜成 0600，判据照样绿，于是「只红它」那条读数取不到。
//     判据要能判得动，修法就只能有一处。
//
// 与 `DW05-CT-002`「MUST NOT 依赖 umask」不冲突：那一句禁的是**把结果交给环境里那个值**。
// 这里是入口在建任何东西之前把它**钉成自己的固定值**，正是把环境依赖去掉。
// 校验侧仍按绝对值判（`check-host-layout.sh`），两边各判各的。
const CreateUmask = 0o077

// 读写超时。0.5 的设备码是轮询面，nginx 侧给的是 65s，这里留出余量。
const (
	readHeaderTimeout = 15 * time.Second
	writeTimeout      = 90 * time.Second
	idleTimeout       = 120 * time.Second
	shutdownTimeout   = 25 * time.Second
)

// Config 是入口从环境里读到的三项，别无其它（R4、R5）。
type Config struct {
	Addr     string
	DBPath   string
	StateDir string
}

// LoadConfig 按 R4 读三个环境变量，空值回落到镜像默认值。
func LoadConfig(getenv func(string) string) Config {
	pick := func(name, def string) string {
		if v := getenv(name); v != "" {
			return v
		}
		return def
	}
	return Config{
		Addr:     pick(EnvAddr, DefaultAddr),
		DBPath:   pick(EnvDBPath, DefaultDBPath),
		StateDir: pick(EnvStateDir, DefaultStateDir),
	}
}

// VersionLine 是 -version 的那一行（R2、R3）。
func VersionLine() string {
	return fmt.Sprintf("dw05hub %s %s", version.Version, version.Commit)
}

// DB 是入口要用到的那一小片库接口。抽成接口只为让装配步骤可被单测，
// 产品实现是 *store.DB。
type DB interface {
	Close() error
}

// Deps 是装配时的三处外部依赖。产品路径用 ProductionDeps()。
//
// 🔴 它存在的理由是 R2：`-version` 必须在**不依赖任何外部依赖**的情况下跑完就退出
// ——构建层里没有库文件、没有可写目录、没有网络可用保证。把这三处收成可注入的
// 字段，R2 的用例才能用「一调就失败并记账」的桩去核「它一处都没碰」。
type Deps struct {
	// PrepareStateDir 建好（或校验）状态目录。
	PrepareStateDir func(dir string) error
	// OpenDB 打开（必要时创建）Hub 主库。
	OpenDB func(ctx context.Context, path string) (DB, error)
	// Listen 绑监听地址。
	Listen func(ctx context.Context, addr string) (net.Listener, error)
}

// ProductionDeps 是产品路径上的三处实现，全部来自 internal/dw05。
func ProductionDeps() Deps {
	return Deps{
		PrepareStateDir: bridgeipc.PrepareStateDir,
		OpenDB: func(ctx context.Context, path string) (DB, error) {
			return store.Open(ctx, path)
		},
		Listen: func(ctx context.Context, addr string) (net.Listener, error) {
			var lc net.ListenConfig
			return lc.Listen(ctx, "tcp", addr)
		},
	}
}

// notImplemented 是两条放行面在**业务实现落地之前**的应答。
//
// 🔴 这里 MUST NOT 长出第二套登录／设备码实现：internal/dw05 一侧现在没有
// 任何 HTTP 面（见 internal/dw05/dwcheck/testdata/exported-api.txt 的已审导出面），
// 入口要做的只是把这两条前缀按**完整的 /dw05/ 前缀**挂上去。
// 回 501 而不是 404，是因为这两条路由**在**、只是下游还没实现——
// 回 404 会把「前缀挂错了」和「实现还没来」两件事混成同一个读数。
func notImplemented(route string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = io.WriteString(w, "dw05hub: "+route+" 尚未实现（入口已挂载，业务实现在 internal/dw05 一侧）\n")
	}
}

// NewHandler 挂好 0.5 的路由面（R6）。
//
// 放行面只有 login 与 device 两条；其余 /dw05/... 与前缀之外的一律 404，
// 与 deploy/dw05/nginx-dw05-include.conf 的四条 location 同形。
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(PathLogin, notImplemented(PathLogin))
	mux.HandleFunc(PathDevice, notImplemented(PathDevice))
	mux.HandleFunc(PathHealth, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok\n")
	})
	mux.HandleFunc(PathPrefix, func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	return mux
}

// Main 是入口的全部控制流。args 不含程序名。
//
// 返回退出码：0 正常退出，1 任何一步失败。
func Main(ctx context.Context, args []string, stdout, stderr io.Writer, getenv func(string) string, deps Deps) int {
	// 🔴 R2：-version 走在**一切外部依赖之前**。构建层里跑
	// `/out/dw05hub -version | grep -qF "$SOURCE_COMMIT"` 时，那一层没有库文件、
	// 没有状态目录、没有网络——这一段 MUST NOT 读环境、开库、绑端口。
	fs := flag.NewFlagSet("dw05hub", flag.ContinueOnError)
	fs.SetOutput(stderr)
	showVersion := fs.Bool("version", false, "打印版本与注入的 40 位 commit 后退出")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *showVersion {
		if _, err := fmt.Fprintln(stdout, VersionLine()); err != nil {
			fmt.Fprintf(stderr, "dw05hub: 写版本行失败: %v\n", err)
			return 1
		}
		return 0
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "dw05hub: 多余的参数 %v；用法：dw05hub [-version]\n", fs.Args())
		return 1
	}

	if err := run(ctx, stdout, stderr, getenv, deps); err != nil {
		fmt.Fprintf(stderr, "dw05hub: %v\n", err)
		return 1
	}
	return 0
}

func run(ctx context.Context, stdout, stderr io.Writer, getenv func(string) string, deps Deps) error {
	cfg := LoadConfig(getenv)

	// 🔴 R7：置 umask 必须排在**建任何文件之前**（状态目录、库、WAL、shm 都在它之后），
	// 理由与取舍见 CreateUmask 的注释。这一行挪到 OpenDB 之后就等于没修。
	if umaskSupported {
		inherited := setProcessUmask(CreateUmask)
		fmt.Fprintf(stdout, "dw05hub umask 继承=%#o 置为=%#o\n", inherited, CreateUmask)
	} else {
		fmt.Fprintln(stdout, "dw05hub 本平台置不了 umask；产物只在 linux 容器里跑")
	}

	if err := deps.PrepareStateDir(cfg.StateDir); err != nil {
		return fmt.Errorf("状态目录 %s 不可用: %w", cfg.StateDir, err)
	}
	db, err := deps.OpenDB(ctx, cfg.DBPath)
	if err != nil {
		return fmt.Errorf("开库 %s: %w", cfg.DBPath, err)
	}
	defer func() {
		if cErr := db.Close(); cErr != nil {
			fmt.Fprintf(stderr, "dw05hub: 关库: %v\n", cErr)
		}
	}()

	ln, err := deps.Listen(ctx, cfg.Addr)
	if err != nil {
		return fmt.Errorf("监听 %s: %w", cfg.Addr, err)
	}

	srv := &http.Server{
		Handler:           NewHandler(),
		ReadHeaderTimeout: readHeaderTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	fmt.Fprintf(stdout, "dw05hub 起服务 addr=%s db=%s state=%s commit=%s\n",
		cfg.Addr, cfg.DBPath, cfg.StateDir, version.Commit)

	return serve(ctx, srv, ln, stdout)
}

// serve 跑 HTTP 面并在收到 SIGTERM／SIGINT 时优雅退出。
//
// 🔴 docker stop 发的是 SIGTERM（unit 里 KillSignal=SIGTERM、
// `docker stop --timeout 30`），不接住它就是被 SIGKILL 砍掉：
// 在途请求当场断、SQLite 的 WAL 只能靠下次打开时回放。
func serve(ctx context.Context, srv *http.Server, ln net.Listener, stdout io.Writer) error {
	sigCtx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-sigCtx.Done():
	}

	fmt.Fprintln(stdout, "dw05hub 收到停止信号，开始优雅退出")
	// 🔴 用 context.Background() 派生而不是用 sigCtx：sigCtx 这时已经 Done，
	// 拿它派生出来的 ctx 一生出来就过期，Shutdown 会立刻放弃在途请求。
	shutCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	shutErr := srv.Shutdown(shutCtx)
	srvErr := <-errCh
	if shutErr != nil {
		return fmt.Errorf("优雅退出: %w", shutErr)
	}
	if srvErr != nil && !errors.Is(srvErr, http.ErrServerClosed) {
		return srvErr
	}
	return nil
}

// Run 是 cmd/dw05hub/main.go 的唯一调用点：产品依赖 ＋ 真实环境。
func Run(args []string) int {
	return Main(context.Background(), args, os.Stdout, os.Stderr, os.Getenv, ProductionDeps())
}
