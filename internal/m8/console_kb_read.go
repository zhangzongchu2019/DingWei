package m8

// KB-006/KB-011 Console 只读检索面（落点甲）。Console 不装配 Provider、不读镜像/索引目录；
// 只经 loopback 调 datad 受权读者面，携带 Hub 专用 hub-kb-reader 服务凭据＋已认证 principal。
// 主体唯一来源＝RequireConsolePrincipal 注入的 consolePrincipalContextKey（platformPrincipal）；
// 绝不从查询参数/头部/浏览器自报取主体。无权统一 NOT_FOUND_OR_HIDDEN；no-store；凭据不进日志/页面/SW。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	kbErrHidden      = errors.New("NOT_FOUND_OR_HIDDEN")
	kbErrUnavailable = errors.New("知识检索服务不可用")
	kbErrTimeout     = errors.New("知识检索超时")
	kbErrInvalid     = errors.New("检索请求无效")
)

// kbReadService 是 Console→datad 的 loopback 只读 client。token 为 hub-kb-reader 专用凭据，
// 只存在于本进程内存与 0600 凭据文件，绝不进日志、页面正文或 SW/CacheStorage。
type kbReadService struct {
	base   string
	token  string
	client *http.Client
}

// configureKBRead 只在 DW_KB_READ_ENABLED=1 且凭据齐备时启用；默认关。独立 DW_KB_* 命名空间。
// 任何缺失/松权限/非 loopback 一律 fail-closed 不启用（KBReader 保持 nil ⇒ 503）。
func (h *Hub) configureKBRead() {
	if os.Getenv("DW_KB_READ_ENABLED") != "1" {
		return
	}
	addr := os.Getenv("DW_KB_DATAD_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8796"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return
	}
	if host != "127.0.0.1" { // KB-011：只经 loopback 调 datad
		return
	}
	tokenFile := os.Getenv("DW_KB_DATAD_TOKEN_FILE")
	if tokenFile == "" {
		return
	}
	info, err := os.Stat(tokenFile)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return
	}
	raw, err := os.ReadFile(tokenFile)
	if err != nil {
		return
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return
	}
	h.KBReader = &kbReadService{
		base:  "http://" + net.JoinHostPort("127.0.0.1", port),
		token: token,
		client: &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse // 不跟随重定向（loopback 面不应重定向）
			},
		},
	}
}

// KBReadConfigured 报告 KB 读 client 是否装配成功（开关开且配置有效）。
// 路由侧据此条件注册：默认关 ⇒ 零 KB 路由（F-KB-B4-01），请求走既有 404 兜底。
func (h *Hub) KBReadConfigured() bool { return h.KBReader != nil }

func (s *kbReadService) call(ctx context.Context, path string, payload any) (json.RawMessage, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, kbErrUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, kbErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) {
			return nil, kbErrTimeout
		}
		return nil, kbErrUnavailable
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, kbErrUnavailable
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return json.RawMessage(data), nil
	case http.StatusNotFound:
		return nil, kbErrHidden
	default:
		// 401/403/501/503 等＝凭据/服务问题，fail-closed 统一不可用，不泄露内部差异。
		return nil, kbErrUnavailable
	}
}

func (s *kbReadService) query(ctx context.Context, principal, q string, topK int) (json.RawMessage, error) {
	return s.call(ctx, "/v1/kb/read/query", map[string]any{"q": q, "top_k": topK, "principal": principal})
}

func (s *kbReadService) fetch(ctx context.Context, principal, ref, reference string) (json.RawMessage, error) {
	return s.call(ctx, "/v1/kb/read/fetch", map[string]any{"ref": ref, "reference": reference, "principal": principal})
}

// kbReadError 复用 specReadError 的状态映射范式，但用 KB 闭集消息；无权统一 NOT_FOUND_OR_HIDDEN。
func kbReadError(w http.ResponseWriter, err error) {
	status := http.StatusServiceUnavailable
	message := kbErrUnavailable.Error()
	switch {
	case errors.Is(err, kbErrHidden):
		status, message = http.StatusNotFound, kbErrHidden.Error()
	case errors.Is(err, kbErrTimeout):
		status, message = http.StatusGatewayTimeout, kbErrTimeout.Error()
	case errors.Is(err, kbErrInvalid):
		status, message = http.StatusBadRequest, kbErrInvalid.Error()
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": message})
}

func kbWriteJSON(w http.ResponseWriter, raw json.RawMessage) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// HandleKBRead 只读检索 API（GET）。主体取自已认证上下文； strict 查询白名单；无权统一拒绝。
func (h *Hub) HandleKBRead(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if h.KBReader == nil {
		kbReadError(w, kbErrUnavailable)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	principal := platformPrincipal(r)
	if principal == "" {
		kbReadError(w, kbErrHidden)
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		kbReadError(w, kbErrInvalid)
		return
	}
	for k, v := range q {
		if len(v) != 1 || !(k == "q" || k == "top_k") {
			kbReadError(w, kbErrInvalid)
			return
		}
	}
	query := q.Get("q")
	if query == "" || len(query) > 256 {
		kbReadError(w, kbErrInvalid)
		return
	}
	topK := 5
	if raw := q.Get("top_k"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 20 {
			kbReadError(w, kbErrInvalid)
			return
		}
		topK = n
	}
	raw, err := h.KBReader.query(r.Context(), principal, query, topK)
	if err != nil {
		kbReadError(w, err)
		return
	}
	kbWriteJSON(w, raw)
}

// HandleKBFetch 只读详情 API（GET）。ref＋reference 来自命中锚；主体取自已认证上下文。
func (h *Hub) HandleKBFetch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if h.KBReader == nil {
		kbReadError(w, kbErrUnavailable)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	principal := platformPrincipal(r)
	if principal == "" {
		kbReadError(w, kbErrHidden)
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		kbReadError(w, kbErrInvalid)
		return
	}
	for k, v := range q {
		if len(v) != 1 || !(k == "ref" || k == "reference") {
			kbReadError(w, kbErrInvalid)
			return
		}
	}
	ref, reference := q.Get("ref"), q.Get("reference")
	if ref == "" || reference == "" || len(reference) > 4096 {
		kbReadError(w, kbErrInvalid)
		return
	}
	raw, err := h.KBReader.fetch(r.Context(), principal, ref, reference)
	if err != nil {
		kbReadError(w, err)
		return
	}
	kbWriteJSON(w, raw)
}
