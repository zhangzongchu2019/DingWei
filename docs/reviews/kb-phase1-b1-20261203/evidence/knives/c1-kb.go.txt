package datad

// 知识库可插拔面(设计冻结版 §6):KBProvider 接口冻结,保留可测边界。
// kb-phase1 设计 §14:旧 fsgrep 无授权全目录检索旁路已移除(FSGrepProvider 不复存在);
// 旧 POST /v1/kb/ingest 在 KB-002/§22.5 改造完成前 MUST 关闭(一律 501);
// query 仅在配置了受权 provider(先过滤后检索,见 internal/kbpoc)时服务,未配置=501。

import (
	"context"
	"encoding/json"
	"net/http"
)

type KBHit struct {
	Source string  `json:"source"`
	Chunk  string  `json:"chunk"`
	Score  float64 `json:"score"`
}

type KBDoc struct {
	Source  string          `json:"source"`
	Content string          `json:"content"`
	Meta    json.RawMessage `json:"meta,omitempty"`
}

type KBProvider interface {
	Query(ctx context.Context, q string, topK int) ([]KBHit, error)
	Ingest(ctx context.Context, doc KBDoc) error
}

// ---- 端点 ----

func (s *Server) handleKBQuery(w http.ResponseWriter, r *http.Request, id Identity) {
	if s.kb == nil {
		http.Error(w, "kb provider not configured: legacy fsgrep surface closed (kb-phase1 design §14); authorized provider wiring lands with B2/B3", http.StatusNotImplemented)
		return
	}
	var req struct {
		Q    string `json:"q"`
		TopK int    `json:"top_k"`
	}
	if err := decodeBody(r, &req); err != nil || req.Q == "" {
		http.Error(w, "q 必填", http.StatusBadRequest)
		return
	}
	hits, err := s.kb.Query(r.Context(), req.Q, req.TopK)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, 200, map[string]any{"hits": hits})
}

func (s *Server) handleKBIngest(w http.ResponseWriter, r *http.Request, id Identity) {
	if id.Role != "coordinator" {
		s.deny(w, r, id, "kb.ingest")
		return
	}
	if s.kb == nil {
		http.Error(w, "kb provider not configured", http.StatusNotImplemented)
		return
	}
	var doc KBDoc
	if err := decodeBody(r, &doc); err != nil || doc.Source == "" || doc.Content == "" {
		http.Error(w, "source/content required", http.StatusUnprocessableEntity)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
