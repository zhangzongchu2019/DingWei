package render_test

import (
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/render"
)

// 合法场景：全体设备的入队记录都被显式失效（队列丢失／绑定撤销），
// 权威按全体设备重算出 accepted。这是一次**更新**，不是迟到上报。
func TestR6RegressP15AdvanceBlocksAuthoritativeDowngrade(t *testing.T) {
	cur := render.Snapshot{State: ledger.Stored, Version: 3}
	// 权威按全体设备重算出 accepted，版本比当前更新。
	got := render.Advance(cur, render.Snapshot{State: ledger.Accepted, Version: 4})
	if got.State != ledger.Accepted {
		t.Fatalf("[DW05-MUT-T-P15] 目标断言失败: 权威重算出的 accepted 被方向比较挡掉了，界面仍停在 %s", got.State)
	}
	if got.Version != 4 {
		t.Fatalf("采纳新读数时版本也要跟上，实为 %d", got.Version)
	}
}
