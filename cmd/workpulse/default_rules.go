package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/zhangzongchu2019/dingwei/internal/defaultrules"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// Hub support is staged independently from publishing an approved rules commit
// and from enabling each validated helper adapter. No shared ref auto-publishes.
func wireDefaultRules(ctx context.Context, pool *repo.Pool, hub *m8.Hub) error {
	flag := os.Getenv("DW_DEFAULT_RULES")
	if flag == "" || flag == "0" {
		return nil
	}
	if flag != "1" {
		return errors.New("DW_DEFAULT_RULES must be 0 or 1")
	}
	if pool == nil || hub.Identity == nil {
		return errors.New("default rules requires new-platform PG identity")
	}
	gitdir := os.Getenv("DW_DEFAULT_RULES_GIT_DIR")
	if !filepath.IsAbs(gitdir) {
		return errors.New("default rules requires a configured absolute Git object repository")
	}
	resolver, e := defaultrules.NewResolver(&defaultrules.Store{Pool: pool}, hub.PublicOrigin, os.Getenv("DW_FEISHU_TEAM_TENANT_KEY"), nil)
	if e != nil {
		return errors.New("default rules requires valid public origin and tenant")
	}
	var ready bool
	row, queryErr := pool.QueryRow(ctx, repo.SystemCtx(), `SELECT to_regclass('np_rules_release') IS NOT NULL AND to_regclass('np_rules_activation') IS NOT NULL AND to_regclass('np_rules_current') IS NOT NULL AND to_regclass('np_rules_revocation') IS NOT NULL AND to_regclass('np_rules_project_binding') IS NOT NULL AND to_regclass('np_rules_publisher') IS NOT NULL`)
	e = queryErr
	if e == nil {
		e = row.Scan(&ready)
	}
	if e != nil || !ready {
		return errors.New("default rules schema unavailable")
	}
	hub.DefaultRules = defaultrules.NewService(resolver)
	hub.DefaultRulesGitDir = gitdir
	return nil
}
