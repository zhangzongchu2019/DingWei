package kbpoc

import (
	"context"
	"encoding/json"
	"github.com/zhangzongchu2019/dingwei/internal/datad"
)

// DatadAudit只复用能返回可靠AppendAudit错误的存储面，不调用旧Server.audit。
// 调用者仅提供隔离沙箱的MemStore或专用临时PG；本包不获取生产DSN。
type DatadAudit struct {
	Store interface {
		AppendAudit(context.Context, datad.AuditEntry) error
	}
}

func (a DatadAudit) AppendKnowledgeAudit(ctx context.Context, record QueryAudit) error {
	if a.Store == nil {
		return ErrHidden
	}
	raw, e := json.Marshal(record)
	if e != nil {
		return ErrHidden
	}
	if a.Store.AppendAudit(ctx, datad.AuditEntry{Actor: record.Principal, Op: "kb." + record.Operation, Target: record.Generation, Detail: raw, At: record.At}) != nil {
		return ErrHidden
	}
	return nil
}
