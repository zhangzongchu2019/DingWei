package pipeline_test

import (
	"bytes"
	"context"
	"sync"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/wire"
)

func dedupSignatureKey(m wire.Message) string {
	return dedup.SignatureKey(m.Verified.Signature)
}

// countingSink 记下 agent 侧实收条数与最后一次收到的正文。
type countingSink struct {
	mu   sync.Mutex
	n    int
	body []byte
}

func (s *countingSink) DeliverToAgent(_ context.Context, d ledger.AgentDelivery) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	s.body = bytes.Clone(d.Body)
	return "proof-" + d.MessageID, nil
}

// LookupDelivery 实现 ledger.AgentSink：只记次数、不记账，永远回「没执行过」。
func (s *countingSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}

func (s *countingSink) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

func (s *countingSink) lastBody() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.body
}

type failingSink struct{ err error }

func (s failingSink) DeliverToAgent(context.Context, ledger.AgentDelivery) (string, error) {
	return "", s.err
}

func (s failingSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}
