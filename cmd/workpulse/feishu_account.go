package main

import (
	"context"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/feishuaccount"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
	"os"
)

func configureFeishuAccounts(h *m8.Hub, c *feishureply.Controller) error {
	raw := os.Getenv("DW_FEISHU_ACCOUNT_OBSERVATION_ENABLED")
	if raw != "" && raw != "0" && raw != "1" {
		return errors.New("account_observation_config_invalid")
	}
	if h.FeishuAccounts == nil {
		if raw == "1" {
			return errors.New("account_observation_newplat_required")
		}
		return nil
	}
	h.FeishuAccounts.Enabled = raw == "1"
	h.FeishuAccounts.CheckBot = func(ctx context.Context, p feishuaccount.Proof) error {
		s, ok := c.Scope(p.Issuer)
		if !ok || s.App != p.App || s.Tenant != p.Tenant || s.Epoch != p.Epoch || c.CheckDomain == nil {
			return feishuaccount.ErrDenied
		}
		return c.CheckDomain(ctx, s)
	}
	return nil
}
