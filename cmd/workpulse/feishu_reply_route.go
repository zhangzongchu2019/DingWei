package main

import (
	"context"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"os"
	"strings"
)

func configureFeishuReplyRoute(ctx context.Context, c *feishureply.Controller, channels interface {
	ListBotChannels(context.Context) ([]model.BotChannel, error)
}, gateway any, newplat bool) error {
	value := os.Getenv("DW_FEISHU_REPLY_ROUTE_ENABLED")
	if value != "" && value != "0" && value != "1" {
		return errors.New("fr1_enabled_invalid")
	}
	c.Enabled = value == "1"
	raw := strings.TrimSpace(os.Getenv("DW_FEISHU_REPLY_CHANNEL_DOMAINS_JSON"))
	if raw != "" {
		var e error
		c.Domains, e = feishureply.ParseDomains(raw)
		if e != nil {
			return errors.New("fr1_channel_domains_invalid")
		}
	}
	// Guards survive switch-off; retained marked rows still require the original key/domain.
	key, e := feishureply.DeriveKey(os.Getenv("WP_SECRET_KEY"))
	if e == nil {
		c.Key = key
	}
	if c.Enabled {
		if !newplat || os.Getenv("FCS_RPC_URL") != "" || len(c.Key) == 0 || len(c.Domains) == 0 {
			return errors.New("fr1_enable_prerequisites")
		}
		apps, ok := gateway.(interface{ ReplyApplication(string) (string, bool) })
		if !ok {
			return errors.New("fr1_native_gateway_required")
		}
		rows, e := channels.ListBotChannels(ctx)
		if e != nil {
			return e
		}
		found := map[string]bool{}
		for _, ch := range rows {
			d, ok := c.Domains[ch.ID]
			if !ok {
				continue
			}
			app, ok := apps.ReplyApplication(ch.ID)
			if !ok || !ch.Active || !ch.CanSend || !ch.CanReceive || ch.AppID != d.AppID || app != d.AppID {
				return errors.New("fr1_native_app_mismatch")
			}
			found[ch.ID] = true
		}
		if len(found) != len(c.Domains) {
			return errors.New("fr1_channel_missing")
		}
		if policy := os.Getenv("DW_FEISHU_REPLY_MISS_POLICY"); policy != "" && policy != "reject" {
			return errors.New("fr1_miss_policy_invalid")
		}
	}
	c.CheckDomain = func(work context.Context, s feishureply.Scope) error {
		// Old marked rows remain guarded with capture off; they must never move to
		// an unverified FCS/proxy transport during a configuration change.
		apps, ok := gateway.(interface{ ReplyApplication(string) (string, bool) })
		if !ok || strings.TrimSpace(os.Getenv("FCS_RPC_URL")) != "" {
			return feishureply.ErrDenied
		}
		app, ok := apps.ReplyApplication(s.Bot)
		if !ok || app != s.App {
			return feishureply.ErrDenied
		}
		rows, e := channels.ListBotChannels(work)
		if e != nil {
			return e
		}
		for _, ch := range rows {
			if ch.ID == s.Bot {
				if !ch.Active || !ch.CanSend || !ch.CanReceive || ch.AppID != s.App {
					return feishureply.ErrDenied
				}
				return nil
			}
		}
		return feishureply.ErrDenied
	}
	return c.Sync(ctx)
}
