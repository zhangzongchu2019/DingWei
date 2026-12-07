package mcpgw

import (
	"github.com/zhangzongchu2019/dingwei/internal/feishulogin"
	"html/template"
	"net/http"
)

var selectionPage = template.Must(template.New("selection").Parse(`<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>选择协作目标</title><h1>选择协作目标</h1><p>如启用账号观察，成功飞书认证后会被动记录已验证来源与账号标识，用于本人核对；观察保留30天，最小审计保留7天，展示脱敏。不视为同意提醒，不改变原绑定关系。</p><p><small>再次授权将复用原席位（保留编组与配对期限）。授权成功后，该席位其他客户端的令牌将立即失效——另一个 IDE 会掉线，需要重新授权。同一席位的多个客户端共享一个收件箱、谁先取谁处理：消息由先响应的客户端租得，处理期间（最长约 5 秒）其他客户端暂看不到该条。</small></p>{{if .RefreshRequired}}<p role="status">名单已更新，请重新选择协作目标。</p>{{end}}<form method="post" action="/mcp/oauth/feishu/callback"><input type="hidden" name="selection" value="{{.Selection}}">{{range .ExistingSeats}}<label><input type="radio" name="target_agent" required value="__seat__{{.ID}}">恢复原席位 {{.FullName}}（保留编组与配对期限）</label><br>{{end}}{{range .Targets}}<label><input type="radio" name="target_agent" required value="{{.}}" {{if eq . $.Preferred}}checked{{end}}>{{.}}</label><br>{{end}}{{if .AllowUnpaired}}<label><input type="radio" name="target_agent" required value="__no_pair__">不创建临时配对（加入普通编组前不可通信）</label>{{end}}<button type="submit">同意并接入</button></form></html>`))

func (g *Gateway) renderSelection(w http.ResponseWriter, r *http.Request, issued feishulogin.CallbackResult, attempt string, a authorization) {
	if issued.AttemptID != attempt || (len(issued.Targets) == 0 && !issued.AllowUnpaired && len(issued.ExistingSeats) == 0) {
		oauthError(w, 400, "access_denied")
		return
	}
	if err := g.cfg.Store.Put(r.Context(), "login", hash("selection:"+issued.Selection), []byte(attempt), a.Expires, g.cfg.Now()); err != nil {
		oauthError(w, 503, "temporarily_unavailable")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", feishulogin.FormRedirectPolicy("default-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'", a.Redirect))
	w.Header().Set("X-Frame-Options", "DENY")
	_ = selectionPage.Execute(w, issued)
}
