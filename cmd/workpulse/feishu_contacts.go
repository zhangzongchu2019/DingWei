package main

import (
	"context"
	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/lifecycle"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
	"time"
)

func runFeishuContactLoop(ctx context.Context, h *m8.Hub, g feishu.Gateway, claims *lifecycle.Group) {
	if g == nil {
		return
	}
	for {
		finish, ok := claims.Enter("feishu_contact_job")
		if !ok {
			return
		}
		work, stop := context.WithTimeout(ctx, 15*time.Second)
		did, e := h.RunFeishuContactOnce(work, g.Send)
		stop()
		finish()
		if ctx.Err() != nil {
			return
		}
		if did && e == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(250 * time.Millisecond):
		}
	}
}
