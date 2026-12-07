package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/m8"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

type externalNativeGateway struct {
	feishu.Stub
	Calls int
	Fail  bool
}

func (g *externalNativeGateway) Send(context.Context, feishu.OutMessage) (string, error) {
	g.Calls++
	if g.Fail {
		return "", errors.New("canary-error-body ou_FAKE00004")
	}
	return "om_FAKE00_000", nil
}

type externalCancelOnEmpty struct {
	bus.Queue
	Cancel context.CancelFunc
}

func (q externalCancelOnEmpty) Dequeue(ctx context.Context) (*model.Message, error) {
	m, e := q.Queue.Dequeue(ctx)
	if m == nil && e == nil {
		q.Cancel()
	}
	return m, e
}

type externalFailResultRepo struct {
	m8.ExternalSendRepository
	Fail bool
}

func (r *externalFailResultRepo) CompleteExternalSend(ctx context.Context, job, attempt, id string, ms int64) error {
	if r.Fail {
		return externalsend.ErrState
	}
	return r.ExternalSendRepository.CompleteExternalSend(ctx, job, attempt, id, ms)
}
func nativeExternalFixture(t *testing.T) (*store.SQLite, *m8.ExternalSendService, *model.Message, bus.Queue, *feishureply.Controller) {
	return nativeExternalFixtureAt(t, filepath.Join(t.TempDir(), "app.db"))
}
func nativeExternalFixtureAt(t *testing.T, path string) (*store.SQLite, *m8.ExternalSendService, *model.Message, bus.Queue, *feishureply.Controller) {
	t.Helper()
	st, e := store.OpenSQLite(path)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	if e = st.Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	key := []byte(strings.Repeat("k", 32))
	r, _, e := st.ReserveExternalSend(ctx, externalsend.Record{Key: externalsend.Key{Sender: "stable", Owner: "owner", Source: strings.Repeat("1", 32)}, RequestDigest: strings.Repeat("a", 64), SemanticDigest: strings.Repeat("b", 64), CredentialHash: "credential", KeyVersion: externalsend.KeyVersion}, externalsend.DefaultLimits())
	if e != nil {
		t.Fatal(e)
	}
	r.Bot = "bot"
	r.App = "app"
	r.Tenant = "tenant"
	r.Epoch = "epoch"
	r.Recipient = "ou_FAKE05"
	r.ChatType = "personal"
	r.PayloadHMAC = externalsend.PayloadSignature(key, *r, "canary-body")
	msg := model.Message{ID: r.JobID, Direction: model.DirectionOut, ChatEntityID: "bot:personal:ou_FAKE05", BotChannelID: "bot", ChatType: model.ChatPersonal, Content: `{"text":"canary-body"}`}
	if e = st.CommitExternalSendMessage(ctx, *r, msg); e != nil {
		t.Fatal(e)
	}
	cfg := externalsend.DefaultConfig()
	cfg.Enabled = true
	svc := &m8.ExternalSendService{Config: cfg, Key: key, Repo: st, Validate: func(context.Context, *externalsend.Record) error { return nil }}
	return st, svc, &msg, bus.NewDBQueue(st, model.DirectionOut), &feishureply.Controller{Latch: st}
}

type externalAckAfterFact struct {
	bus.Queue
	Repo m8.ExternalSendRepository
	Test *testing.T
}

func (q externalAckAfterFact) Ack(ctx context.Context, id string) error {
	r, e := q.Repo.GetExternalSendJob(ctx, id)
	if e != nil || r == nil || r.State != externalsend.Sent || r.MessageID == "" {
		q.Test.Errorf("Ack preceded durable native API result: state=%v err=%v", r, e)
	}
	return q.Queue.Ack(ctx, id)
}
func TestExternalWorkerPersistsActualAPIIDBeforeAckAndNeverResends(t *testing.T) {
	st, svc, msg, q, fr1 := nativeExternalFixture(t)
	q = externalAckAfterFact{Queue: q, Repo: st, Test: t}
	g := &externalNativeGateway{}
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, nil))
	if !runExternalSendJob(context.Background(), logger, q, g, fr1, svc, msg) {
		t.Fatal("B intent fell through ordinary retry")
	}
	r, e := st.GetExternalSendJob(context.Background(), msg.ID)
	if e != nil || r.State != externalsend.Sent || r.MessageID != "om_FAKE00_000" {
		t.Fatalf("API fact not durable %+v %v", r, e)
	}
	// Simulate an ACK loss/old queue retry; it only ACKs the same persisted fact.
	if e = st.FailMessage(context.Background(), msg.ID, "fixture"); e != nil {
		t.Fatal(e)
	}
	if !runExternalSendJob(context.Background(), logger, q, g, fr1, svc, msg) || g.Calls != 1 {
		t.Fatalf("API replay calls=%d", g.Calls)
	}
	if strings.Contains(log.String(), "canary-body") || strings.Contains(log.String(), "om_FAKE00_000") {
		t.Fatal("worker log leaked content/full ID")
	}
}
func TestExternalWorkerRealLoopUnknownCannotUseLegacyFailRetries(t *testing.T) {
	st, svc, _, q, fr1 := nativeExternalFixture(t)
	g := &externalNativeGateway{Fail: true}
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, nil))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	runOutboundLoopGuarded(ctx, logger, externalCancelOnEmpty{q, cancel}, g, time.Millisecond, nil, fr1, svc)
	if g.Calls != 1 {
		t.Fatalf("B unknown reached ordinary Fail retry: API calls=%d want1", g.Calls)
	}
	if _, e := st.RecoverProcessing(context.Background()); e != nil {
		t.Fatal(e)
	}
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	runOutboundLoopGuarded(ctx2, logger, externalCancelOnEmpty{q, cancel2}, g, time.Millisecond, nil, fr1, svc)
	if g.Calls != 1 {
		t.Fatalf("restart/queue lease licensed replay: %d", g.Calls)
	}
	if strings.Contains(log.String(), "canary-error-body") || strings.Contains(log.String(), "ou_FAKE00004") {
		t.Fatal("raw API error leaked")
	}
}
func TestExternalWorkerResultFailureUnknownAndScopeTamperingZeroAPI(t *testing.T) {
	t.Run("API accepted but durable result fails", func(t *testing.T) {
		st, svc, msg, q, fr1 := nativeExternalFixture(t)
		svc.Repo = &externalFailResultRepo{ExternalSendRepository: st, Fail: true}
		g := &externalNativeGateway{}
		logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
		runExternalSendJob(context.Background(), logger, q, g, fr1, svc, msg)
		r, e := st.GetExternalSendJob(context.Background(), msg.ID)
		if e != nil || r.State != externalsend.Unknown || g.Calls != 1 {
			t.Fatalf("unpersisted API success misclassified/replayed %+v calls=%d err=%v", r, g.Calls, e)
		}
		runExternalSendJob(context.Background(), logger, q, g, fr1, svc, msg)
		if g.Calls != 1 {
			t.Fatal("unknown replayed")
		}
	})
	t.Run("rendered payload changed", func(t *testing.T) {
		_, svc, msg, q, fr1 := nativeExternalFixture(t)
		g := &externalNativeGateway{}
		msg.Content = `{"text":"tampered"}`
		runExternalSendJob(context.Background(), slog.Default(), q, g, fr1, svc, msg)
		if g.Calls != 0 {
			t.Fatal("unsigned body submitted")
		}
	})
	t.Run("ability disabled preserves fence", func(t *testing.T) {
		_, svc, msg, q, fr1 := nativeExternalFixture(t)
		svc.Config.Enabled = false
		g := &externalNativeGateway{}
		if !runExternalSendJob(context.Background(), slog.Default(), q, g, fr1, svc, msg) || g.Calls != 0 {
			t.Fatal("disabled B fell through legacy retry")
		}
	})
}

type externalAmbiguousBeginRepo struct{ m8.ExternalSendRepository }

func (r externalAmbiguousBeginRepo) BeginExternalSend(ctx context.Context, job, attempt string) (*externalsend.Record, bool, error) {
	row, fresh, e := r.ExternalSendRepository.BeginExternalSend(ctx, job, attempt)
	if e == nil && fresh {
		return nil, false, externalsend.ErrUnavailable
	}
	return row, fresh, e
}

type externalTransientFactRepo struct {
	m8.ExternalSendRepository
	Failures, Calls int
}

func (r *externalTransientFactRepo) CompleteExternalSend(ctx context.Context, job, attempt, id string, ms int64) error {
	r.Calls++
	if r.Calls <= r.Failures {
		return externalsend.ErrUnavailable
	}
	return r.ExternalSendRepository.CompleteExternalSend(ctx, job, attempt, id, ms)
}
func TestExternalWorkerAmbiguousCASNeverCallsAPIAndTransientFactRetriesOnlyStorage(t *testing.T) {
	t.Run("sending commit response lost", func(t *testing.T) {
		st, svc, msg, q, fr1 := nativeExternalFixture(t)
		svc.Repo = externalAmbiguousBeginRepo{st}
		g := &externalNativeGateway{}
		runExternalSendJob(context.Background(), slog.Default(), q, g, fr1, svc, msg)
		r, e := st.GetExternalSendJob(context.Background(), msg.ID)
		if e != nil || g.Calls != 0 || r.State != externalsend.Unknown {
			t.Fatalf("ambiguous sending CAS licensed API or remained pending: calls=%d state=%v err=%v", g.Calls, r, e)
		}
		if m, e := q.Dequeue(context.Background()); e != nil || m != nil {
			t.Fatalf("ambiguous CAS left replayable queue: %+v %v", m, e)
		}
	})
	t.Run("two FULL writes fail before success", func(t *testing.T) {
		st, svc, msg, q, fr1 := nativeExternalFixture(t)
		repo := &externalTransientFactRepo{ExternalSendRepository: st, Failures: 2}
		svc.Repo = repo
		g := &externalNativeGateway{}
		runExternalSendJob(context.Background(), slog.Default(), q, g, fr1, svc, msg)
		r, e := st.GetExternalSendJob(context.Background(), msg.ID)
		if e != nil || g.Calls != 1 || repo.Calls != 3 || r.State != externalsend.Sent {
			t.Fatalf("fact retry repeated API or lost confirmed fact: calls=%d writes=%d state=%v err=%v", g.Calls, repo.Calls, r, e)
		}
	})
}
