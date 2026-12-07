package datad

// KB-011：受权只读检索面与 Hub→datad 主体传递。
// Console 经 loopback 调此面；datad 不 import kbpoc（避环），受权 Provider 由 cmd 经 internal/kbwire 适配注入。
// 主体断言只作「查谁」输入；授权一律由 NPPrincipalSource＋可信 owner 映射逐次现解析，不采信断言角色/授权。

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// KBReadProvider 受权只读检索面（kbpoc.Provider 经 kbwire.ReadAdapter 实现）。
type KBReadProvider interface {
	QueryPage(ctx context.Context, q string, topK int, cursor string) (any, error)
	Fetch(ctx context.Context, ref, reference string) (any, error)
}

// ErrKBHidden 统一拒绝哨兵；kbwire 把 kbpoc.ErrHidden 译为此，handler 统一映射 NOT_FOUND_OR_HIDDEN。
var ErrKBHidden = errors.New("NOT_FOUND_OR_HIDDEN")

// RoleHubKBReader Hub 专用最小权限只读服务凭据角色（KB-011；独立条目，不复用 coordinator）。
const RoleHubKBReader = "hub-kb-reader"

type conveyedIdentityKey struct{}

// ConveyedIdentity 是 Console 经 Hub 服务凭据传递的「查谁」输入。
// Role 仅为信息标签且 datad 显式置空（不采信断言角色）；授权由 NPPrincipalSource＋owner 映射现解析。
type ConveyedIdentity struct {
	Principal      string
	ServiceAccount bool
	Role           string
}

// WithConveyedIdentity 把受信主体注入请求上下文（仅 hub-kb-reader 凭据校验通过后调用）。
func WithConveyedIdentity(ctx context.Context, id ConveyedIdentity) context.Context {
	return context.WithValue(ctx, conveyedIdentityKey{}, id)
}

// ConveyedIdentityFrom 取受信主体（kbwire.ConveyedPrincipalSource 消费）。
func ConveyedIdentityFrom(ctx context.Context) (ConveyedIdentity, bool) {
	id, ok := ctx.Value(conveyedIdentityKey{}).(ConveyedIdentity)
	return id, ok
}

func kbReadError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if errors.Is(err, ErrKBHidden) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "NOT_FOUND_OR_HIDDEN"})
		return
	}
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "store unavailable"})
}

type kbReadQueryRequest struct {
	Q              string `json:"q"`
	TopK           int    `json:"top_k"`
	Cursor         string `json:"cursor"`
	Principal      string `json:"principal"`
	ServiceAccount bool   `json:"service_account"`
	Role           string `json:"role"`
}

type kbReadFetchRequest struct {
	Reference      string `json:"reference"`
	Ref            string `json:"ref"`
	Principal      string `json:"principal"`
	ServiceAccount bool   `json:"service_account"`
	Role           string `json:"role"`
}

// convey 校验 Hub 专用凭据＋主体断言，返回注入受信主体的 ctx；任何失败 fail-closed 统一拒绝。
func (s *Server) convey(w http.ResponseWriter, r *http.Request, id Identity, principal string, serviceAccount bool, assertedRole string) (context.Context, bool) {
	if id.Role != RoleHubKBReader {
		s.deny(w, r, id, "kb.read")
		return nil, false
	}
	if principal == "" || serviceAccount {
		kbReadError(w, ErrKBHidden)
		return nil, false
	}
	// KB-011：断言角色不被采信——显式置空，授权只取可信 owner 映射逐次现解析。
	return WithConveyedIdentity(r.Context(), ConveyedIdentity{Principal: principal, ServiceAccount: serviceAccount, Role: ""}), true
}

func (s *Server) handleKBReadQuery(w http.ResponseWriter, r *http.Request, id Identity) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if s.kbRead == nil {
		http.Error(w, "kb read provider not configured", http.StatusNotImplemented)
		return
	}
	var req kbReadQueryRequest
	if err := decodeBody(r, &req); err != nil || req.Q == "" {
		kbReadError(w, ErrKBHidden)
		return
	}
	ctx, ok := s.convey(w, r, id, req.Principal, req.ServiceAccount, req.Role)
	if !ok {
		return
	}
	page, err := s.kbRead.QueryPage(ctx, req.Q, req.TopK, req.Cursor)
	if err != nil {
		kbReadError(w, err)
		return
	}
	writeJSON(w, 200, page)
}

func (s *Server) handleKBReadFetch(w http.ResponseWriter, r *http.Request, id Identity) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if s.kbRead == nil {
		http.Error(w, "kb read provider not configured", http.StatusNotImplemented)
		return
	}
	var req kbReadFetchRequest
	if err := decodeBody(r, &req); err != nil || req.Reference == "" {
		kbReadError(w, ErrKBHidden)
		return
	}
	ctx, ok := s.convey(w, r, id, req.Principal, req.ServiceAccount, req.Role)
	if !ok {
		return
	}
	doc, err := s.kbRead.Fetch(ctx, req.Ref, req.Reference)
	if err != nil {
		kbReadError(w, err)
		return
	}
	writeJSON(w, 200, doc)
}
