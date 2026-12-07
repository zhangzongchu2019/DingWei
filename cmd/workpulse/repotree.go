package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/m8"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/repotree"
)

func wireRepoTree(ctx context.Context, pool *repo.Pool, hub *m8.Hub) error {
	flag := os.Getenv("DW_REPOTREE_ENABLED")
	if flag == "" || flag == "0" {
		return nil
	}
	if flag != "1" {
		return errors.New("DW_REPOTREE_ENABLED must be 0 or 1")
	}
	if pool == nil || hub.Identity == nil {
		return errors.New("repotree requires new-platform PG identity")
	}
	registryPath := os.Getenv("DW_REPOTREE_REGISTRY_FILE")
	cursorPath := os.Getenv("DW_REPOTREE_CURSOR_KEY_FILE")
	tenant := strings.TrimSpace(os.Getenv("DW_FEISHU_TEAM_TENANT_KEY"))
	if registryPath == "" || !filepath.IsAbs(registryPath) || cursorPath == "" || tenant == "" {
		return errors.New("repotree requires registry, cursor key and tenant configuration")
	}
	raw, err := os.ReadFile(registryPath)
	if err != nil {
		return fmt.Errorf("repotree registry unavailable: %w", err)
	}
	if len(raw) == 0 || len(raw) > 64<<10 {
		return errors.New("repotree registry empty or exceeds 64KiB")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var roots map[string]string
	if err := dec.Decode(&roots); err != nil {
		return fmt.Errorf("repotree registry invalid: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("repotree registry has trailing JSON")
	}
	registry, err := repotree.NewRegistry(roots)
	if err != nil {
		return fmt.Errorf("repotree registry invalid: %w", err)
	}
	cursor, err := repotree.LoadCursorKey(cursorPath)
	if err != nil {
		return fmt.Errorf("repotree cursor key unavailable: %w", err)
	}
	grants := &repotree.GrantStore{Pool: pool}
	service, err := repotree.NewService(repotree.ServiceConfig{Registry: registry, Auth: grants, Cursor: cursor})
	if err != nil {
		return err
	}
	row, err := pool.QueryRow(ctx, repo.SystemCtx(), `SELECT to_regclass('repo_grants') IS NOT NULL AND to_regclass('repo_grant_audit') IS NOT NULL`)
	if err != nil {
		return err
	}
	var ready bool
	if err := row.Scan(&ready); err != nil || !ready {
		return errors.New("repotree schema unavailable")
	}
	hub.RepoTree = service
	hub.RepoTreeGrants = grants
	hub.RepoTreeTenant = tenant
	return nil
}
