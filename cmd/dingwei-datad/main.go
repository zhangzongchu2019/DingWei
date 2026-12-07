// dingwei-datad — T18 VS 统一 API 服务(设计冻结版 t18-design-frozen)。
// 唯一 PG 入口;env 配置;token 注册表=配置文件(600,PG 不存明文)。
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/datad"
	"github.com/zhangzongchu2019/dingwei/internal/kbpoc"
	"github.com/zhangzongchu2019/dingwei/internal/kbwire"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// legacyKBEnv kb-phase1 设计 §14:旧 fsgrep 无授权旁路已关闭,DATAD_KB_DIR 不再接线任何
// provider;受权 provider(kbpoc,先过滤后检索)的正式接线随 B2/B3 交付。
func legacyKBEnv(dir string, logger *slog.Logger) datad.KBProvider {
	if dir != "" {
		logger.Warn("DATAD_KB_DIR 已忽略:旧 fsgrep KB 面按 kb-phase1 设计 §14 关闭,受权 provider 接线随 B2/B3 交付")
	}
	return nil
}

// configureKBRead KB-011/落点甲：DW_KB_READ_ENABLED=1 时装配受权只读检索面。
// 独立命名空间 DW_KB_*（不与 DW_OPENSPEC_* 混用），默认关。Console 不装配 Provider，
// 只经 loopback 调本面；本面只听 127.0.0.1，非 KB 面不注册不暴露（KBScoped）。
// 凭据/路径不进日志。生产镜像制备/采集/凭据 provisioning 归 B6/prodops。
func configureKBRead(cfg *datad.Config, logger *slog.Logger) (bool, error) {
	if os.Getenv("DW_KB_READ_ENABLED") != "1" {
		return false, nil
	}
	mirrorRoot := os.Getenv("DW_KB_MIRROR_ROOT")
	enterprise := os.Getenv("DW_KB_ENTERPRISE")
	ownersFile := os.Getenv("DW_KB_OWNER_GRANTS_FILE")
	repository := os.Getenv("DW_KB_REPOSITORY")
	if mirrorRoot == "" || enterprise == "" || ownersFile == "" || repository == "" {
		return false, fmt.Errorf("DW_KB_READ_ENABLED=1 requires DW_KB_MIRROR_ROOT, DW_KB_ENTERPRISE, DW_KB_OWNER_GRANTS_FILE, DW_KB_REPOSITORY")
	}
	// 受信根＝镜像根父目录（sandbox 须为受信根严格子目录、0700、无 symlink；KB-010）。
	if err := kbpoc.SetTrustedRoots([]string{filepath.Dir(mirrorRoot)}); err != nil {
		return false, fmt.Errorf("kb trusted root rejected")
	}
	adapter, err := kbwire.NewReadAdapter(kbwire.ReadConfig{
		Sandbox:    mirrorRoot,
		IndexRoot:  filepath.Join(mirrorRoot, "index"),
		Enterprise: enterprise,
		Repository: repository,
		OwnersFile: ownersFile,
		Audit:      kbpoc.DatadAudit{Store: cfg.Store}, // fail-closed（KB-008）
		Now:        time.Now,
		Budget:     kbpoc.DefaultBudget(),
	})
	if err != nil {
		return false, fmt.Errorf("kb read assembly failed (fail-closed)")
	}
	cfg.KBRead = adapter
	cfg.KBScoped = true
	logger.Info("KB-scoped authorized read surface enabled (landing 甲)")
	return true, nil
}

// kbLoopbackAddr 强制 KB-scoped 读者面只听 127.0.0.1（KB-011），保留配置端口。
func kbLoopbackAddr(addr string) string {
	port := "8796"
	if _, p, err := net.SplitHostPort(addr); err == nil && p != "" {
		port = p
	}
	return net.JoinHostPort("127.0.0.1", port)
}

func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := datad.Config{Logger: logger}

	// token 注册表:DATAD_TOKENS_FILE(600 JSON {"<token>":{"session":"zzc-x-2642","role":"member"}})
	tokensFile := os.Getenv("DATAD_TOKENS_FILE")
	if tokensFile == "" {
		return fmt.Errorf("DATAD_TOKENS_FILE is required")
	}
	raw, err := os.ReadFile(tokensFile)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &cfg.Tokens); err != nil {
		return fmt.Errorf("tokens file bad json: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	switch dsn := os.Getenv("DATAD_PG_DSN"); {
	case dsn != "":
		pg, err := datad.OpenPGPools(ctx, dsn,
			os.Getenv("DATAD_PG_ASSIGN_DSN"), os.Getenv("DATAD_PG_GC_DSN"))
		if err != nil {
			return fmt.Errorf("pg: %w", err) // fail-closed:PG 不可达=不起(P9)
		}
		defer pg.Close()
		cfg.Store = pg
		if os.Getenv("DATAD_PG_ASSIGN_DSN") == "" {
			logger.Warn("DATAD_PG_ASSIGN_DSN 未设:assign 走主池(dev 回落;生产须 N-A3 三池分权)")
		}
		logger.Info("store=pg")
	case os.Getenv("DATAD_STORE_MEM") == "1": // 联调 dev 模式(易失,勿生产)
		cfg.Store = datad.NewMemStore()
		logger.Warn("store=mem (dev only, volatile)")
	default:
		return fmt.Errorf("DATAD_PG_DSN required (or DATAD_STORE_MEM=1 for dev)")
	}

	cfg.KB = legacyKBEnv(os.Getenv("DATAD_KB_DIR"), logger)

	kbScoped, err := configureKBRead(&cfg, logger)
	if err != nil {
		return err
	}

	addr := os.Getenv("DATAD_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8796"
	}
	if kbScoped {
		addr = kbLoopbackAddr(addr)
	}
	h := datad.New(cfg)
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	logger.Info("dingwei-datad started", "addr", addr, "tokens", len(cfg.Tokens))

	// P8 token 轮换:SIGHUP 重读 tokens 文件原子换表(双活窗=文件同含新旧)
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			raw, err := os.ReadFile(tokensFile)
			if err != nil {
				logger.Error("tokens 重读失败,保旧表(告警)", "error", err)
				continue
			}
			var next map[string]datad.Identity
			if err := json.Unmarshal(raw, &next); err != nil {
				logger.Error("tokens 解析失败,保旧表(告警)", "error", err)
				continue
			}
			h.ReloadTokens(next)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	select {
	case err := <-errCh:
		return err
	case <-stop:
	}
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutCancel()
	return srv.Shutdown(shutCtx)
}
