package bus

import (
	"context"
	"sync"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// DBQueue 用 SQLite message 表实现 M0 持久化队列。
type DBQueue struct {
	Repo      store.Repository
	Direction model.Direction
	mu        sync.Mutex
	sensitive map[string]string
	accounts  map[string]accountProofEntry
}

func NewDBQueue(repo store.Repository, direction model.Direction) *DBQueue {
	return &DBQueue{Repo: repo, Direction: direction, sensitive: map[string]string{}}
}

func (q *DBQueue) Enqueue(ctx context.Context, m model.Message) error {
	m.Direction = q.Direction
	if m.Status == "" {
		m.Status = "queued"
	}
	m = protectContactCode(m)
	q.rememberSensitive(m)
	q.rememberAccount(m)
	return q.Repo.EnqueueMessage(ctx, m)
}

func (q *DBQueue) Dequeue(ctx context.Context) (*model.Message, error) {
	q.expireAccounts()
	msg, err := q.Repo.ClaimNextMessage(ctx, q.Direction)
	if err != nil || msg == nil {
		return msg, err
	}
	q.applySensitive(msg)
	q.takeAccount(msg)
	return msg, nil
}

func (q *DBQueue) Ack(ctx context.Context, id string) error {
	if err := q.Repo.AckMessage(ctx, id); err != nil {
		return err
	}
	q.forgetSensitive(id)
	return nil
}

func (q *DBQueue) Fail(ctx context.Context, id string, reason string) error {
	return q.Repo.FailMessage(ctx, id, reason)
}

func (q *DBQueue) rememberSensitive(m model.Message) {
	if m.ID == "" || m.SensitiveContent == "" {
		return
	}
	q.RememberSensitiveContent(m.ID, m.SensitiveContent)
}

func (q *DBQueue) RememberSensitiveContent(id, content string) {
	if id == "" || content == "" {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.sensitive == nil {
		q.sensitive = map[string]string{}
	}
	q.sensitive[id] = content
}

func (q *DBQueue) applySensitive(m *model.Message) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.sensitive == nil {
		return
	}
	if content := q.sensitive[m.ID]; content != "" {
		m.Content = content
		m.SensitiveContent = content
	}
}

func (q *DBQueue) forgetSensitive(id string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.sensitive, id)
}

var _ Queue = (*DBQueue)(nil)

// Observation is optional: expire/overflow/crash may lose proof, never promote
// stored untrusted metadata to authenticated proof or persist union_id in message.
type accountProofEntry struct {
	proof model.FeishuAccountProof
	until time.Time
}

const accountProofCapacity = 256
const accountProofTTL = 2 * time.Minute

func (q *DBQueue) rememberAccount(m model.Message) {
	if m.FeishuAccount == nil || !m.FeishuAccount.Verified || m.ID == "" {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	if q.accounts == nil {
		q.accounts = make(map[string]accountProofEntry)
	}
	for id, v := range q.accounts {
		if !now.Before(v.until) {
			delete(q.accounts, id)
		}
	}
	if len(q.accounts) >= accountProofCapacity {
		return
	}
	if _, exists := q.accounts[m.ID]; exists {
		return
	} // duplicate enqueue never replaces the original proof
	q.accounts[m.ID] = accountProofEntry{*m.FeishuAccount, now.Add(accountProofTTL)}
}
func (q *DBQueue) takeAccount(m *model.Message) {
	q.mu.Lock()
	defer q.mu.Unlock()
	v, ok := q.accounts[m.ID]
	delete(q.accounts, m.ID)
	if ok && time.Now().Before(v.until) {
		proof := v.proof
		m.FeishuAccount = &proof
	}
}

func (q *DBQueue) expireAccounts() {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	for id, v := range q.accounts {
		if !now.Before(v.until) {
			delete(q.accounts, id)
		}
	}
}
