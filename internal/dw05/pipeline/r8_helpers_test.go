package pipeline_test

import (
	"context"
	"sync"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtest"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/ledger"
)

// accept8 直接在账本上受理一条消息（不经验签，用来把夹具搭到对账那一步）。
func accept8(t *testing.T, f *dwtest.Fixture, msgID string) {
	t.Helper()
	if _, err := f.Node.Ledger.Accept(context.Background(), ledger.Message{
		MessageID: msgID, Sender: dwtest.Sender, Recipient: dwtest.Recipient,
		ContentDigest: "sha256:" + msgID,
	}); err != nil {
		t.Fatalf("受理 %s: %v", msgID, err)
	}
}

// countingLookupSink 记下每一次真实投递的设备与次数。
//
// 它与 r6 的 countingSink 的差别是记了**设备**：闸门与投递面是不是绑在同一台
// 设备上，只有记了设备才看得出来。
type countingLookupSink struct {
	mu      sync.Mutex
	n       int
	devices map[string]string
}

func newCountingLookupSink() *countingLookupSink {
	return &countingLookupSink{devices: map[string]string{}}
}

func (s *countingLookupSink) DeliverToAgent(_ context.Context, d ledger.AgentDelivery) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	s.devices[d.MessageID] = d.DeviceID
	return "proof:" + d.MessageID + "@" + d.DeviceID, nil
}

func (s *countingLookupSink) LookupDelivery(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}

func (s *countingLookupSink) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

func (s *countingLookupSink) deviceOf(msgID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.devices[msgID]
}
