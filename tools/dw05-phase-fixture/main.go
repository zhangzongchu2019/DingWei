// Command dw05-phase-fixture 把 0.5 的四段在途／终态呈现导成 JSON。
//
// 🔴 它存在的理由是让浏览器回归套件与 Go 侧**共用同一个来源**：
// 文案、图标、颜色三项都从 internal/dw05/render 现算出来，而不是在 JS 里
// 另抄一份。抄一份就会漂——漂了之后截图比对比的是那份抄件，不是产品。
//
// 用法：go run ./tools/dw05-phase-fixture
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/render"
)

type phase struct {
	State         string `json:"state"`
	Label         string `json:"label"`
	Detail        string `json:"detail"`
	Icon          string `json:"icon"`
	Color         string `json:"color"`
	RelativeSince string `json:"relative_since"`
	Unknown       bool   `json:"unknown"`
}

func main() {
	since := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	now := since.Add(7 * time.Minute)

	out := struct {
		Phases    []phase  `json:"phases"`
		Forbidden []string `json:"forbidden_wordings"`
		Notice    string   `json:"self_stated_notice"`
	}{Forbidden: render.ForbiddenWordings(), Notice: render.SelfStatedNotice}

	for _, s := range ledger.AllStates() {
		p := render.Present(s, false, since, now)
		out.Phases = append(out.Phases, phase{
			State: string(p.State), Label: p.Label, Detail: p.Detail,
			Icon: p.Icon, Color: p.Color, RelativeSince: p.RelativeSince,
			Unknown: p.Unknown,
		})
	}
	// 再加一条带「结果未知」标注的在途态：它是附加标注，不是第五段。
	u := render.Present(ledger.Stored, true, since, now)
	out.Phases = append(out.Phases, phase{
		State: string(u.State) + "+unknown", Label: u.Label, Detail: u.Detail,
		Icon: u.Icon, Color: u.Color, RelativeSince: u.RelativeSince,
		Unknown: u.Unknown,
	})

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
