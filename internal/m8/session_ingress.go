package m8

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

const (
	sessionIngressItems       = 2048
	sessionIngressGlobalItems = 65536
	sessionIngressBytes       = 32 << 20
	sessionIngressGlobalBytes = 256 << 20
	sessionWriteLimit         = 2 * time.Second
)

var errSessionQueueOverflow = errors.New("business_queue_overflow")

type sessionFrame struct {
	typ           websocket.MessageType
	data          []byte
	receivedAt    time.Time
	ordinal       uint64
	eventPrefix   uint64
	businessFence uint64
	kind          sessionFrameKind
	event         bool
	barrier       bool
	rejected      bool
	envelope      *model.Envelope
}
type sessionIngress struct {
	h                   *Hub
	c                   *sessionClient
	frames              chan sessionFrame
	events              chan sessionFrame
	eventJobs           chan sessionEventJob
	eventDone           chan struct{}
	eventNotify         chan struct{}
	submitted, finished uint64
	flushThrough        atomic.Uint64
	flushNotify         chan struct{}
	pendingBusiness     *sessionFrame
	activeFrame         sessionFrame
	eventActive         int
	reading             bool
	counts              [sessionFrameKindCount]sessionFrameCounts
	overflowSnapshot    map[string]any
	ready               chan struct{}
	dispatchDone        chan struct{}
	businessNotify      chan struct{}
	businessFinished    uint64
	done                chan struct{}
	cancel              context.CancelFunc
	eventCancel         context.CancelFunc
	mu                  sync.Mutex
	err                 error
	bytes               int
	items               int
	hasActive           bool
	activeAt            time.Time
	active              int
	readAt              time.Time
	workAt              time.Time
	peakItems           int
	peakBytes           int
	limitReason         string
}

// This is the connection's only protocol Reader. It never waits for business,
// a database, viewer, outbound write, or a logging sink. Limits include the
// current business item, not just buffered channel entries.
func (h *Hub) startSessionIngress(ctx context.Context, cancel context.CancelFunc, c *sessionClient) *sessionIngress {
	q := &sessionIngress{h: h, c: c, frames: make(chan sessionFrame, sessionIngressItems), done: make(chan struct{}), cancel: cancel, events: make(chan sessionFrame, sessionIngressItems), eventJobs: make(chan sessionEventJob, sessionIngressItems), eventDone: make(chan struct{}), eventNotify: make(chan struct{}, 1), flushNotify: make(chan struct{}, 1), ready: make(chan struct{}), dispatchDone: make(chan struct{}), businessNotify: make(chan struct{}, 1)}
	eventCtx, eventCancel := context.WithCancel(ctx)
	q.eventCancel = eventCancel
	c.ingress = q // Publish once before the Reader can emit diagnostics.
	if !h.backgroundWork("session_events", func() { q.runEvents(context.WithValue(eventCtx, subAgentClientKey{}, c)) }) {
		close(q.eventDone)
		cancel()
	}
	if !h.backgroundWork("session_event_dispatch", func() { q.dispatchEvents(context.WithValue(eventCtx, subAgentClientKey{}, c)) }) {
		close(q.dispatchDone)
		cancel()
	}
	if !h.backgroundWork("session_reader", func() {
		defer close(q.done)
		defer cancel()
		var scratch [8192]byte
		var ordinal, eventPrefix, businessFence uint64
		for {
			typ, reader, err := c.conn.Reader(ctx)
			if err != nil {
				q.fail(err)
				return
			}
			if !q.reserve(0) {
				q.overflow()
				return
			}
			q.mu.Lock()
			q.reading = true
			q.mu.Unlock()
			var data []byte
			for {
				n, readErr := reader.Read(scratch[:])
				if n > 0 {
					if !q.addBytes(n) {
						q.releaseReading(len(data))
						q.overflow()
						return
					}
					data = append(data, scratch[:n]...)
				}
				if readErr == io.EOF {
					break
				}
				if readErr != nil {
					q.releaseReading(len(data))
					q.fail(readErr)
					return
				}
			}
			c.diag.readFrame(typ, len(data))
			now := h.now().UTC()
			c.recordActivity(now)
			c.stateMu.Lock()
			c.lastReadAt = now
			c.stateMu.Unlock()
			c.scheduleTouch()
			ordinal++
			f := sessionFrame{typ: typ, data: data, receivedAt: now, ordinal: ordinal}
			var envelope model.Envelope
			kind := "invalid"
			pure := true
			if json.Unmarshal(data, &envelope) == nil {
				f.envelope = &envelope
				kind = metaString(envelope.Meta, "type")
				for key := range envelope.Meta {
					switch key {
					case "type", "session", "key_id", "no_mirror", "from_node_id", "from_generation", "from_full_name":
					default:
						pure = false
					}
				}
			}
			f.kind = sessionFrameClass(kind)
			f.event = kind == terminalSessionEventType && pure
			f.barrier = !f.event
			if kind == "" {
				plain := true
				for key, value := range envelope.Meta {
					if key != "kind" || (value != "content" && value != "reply") {
						plain = false
					}
				}
				f.barrier = !plain
			}
			if f.event {
				eventPrefix++
				f.eventPrefix = eventPrefix
				f.businessFence = businessFence
			} else {
				f.eventPrefix = eventPrefix
				if f.barrier {
					businessFence = f.ordinal
				}
			}

			q.mu.Lock()
			q.reading = false
			saturatingAdd(&q.counts[f.kind].Accepted, 1)
			saturatingAdd(&q.counts[f.kind].Bytes, uint64(len(data)))
			q.mu.Unlock()
			lane := q.frames
			if f.event {
				lane = q.events
			}
			select {
			case lane <- f:
				// A bounded protocol-read quantum gives runnable commit and
				// callback workers a scheduling opportunity. No DB/business
				// wait, sleep, extra queue allowance or payload loss.
				if ordinal%32 == 0 {
					runtime.Gosched()
				}
			default:
				q.finishFrame(f, true)
				q.overflow()
				return
			}
		}
	}) {
		q.fail(context.Canceled)
		close(q.done)
		cancel()
	}
	return q
}
func (q *sessionIngress) reserve(n int) bool {
	q.h.ingressBudgetMu.Lock()
	defer q.h.ingressBudgetMu.Unlock()
	q.mu.Lock()
	defer q.mu.Unlock()
	switch {
	case q.items >= sessionIngressItems:
		q.limitReason = "connection_items"
	case q.h.ingressBudgetItems >= sessionIngressGlobalItems:
		q.limitReason = "global_items"
	case q.bytes+n > sessionIngressBytes:
		q.limitReason = "connection_bytes"
	case q.h.ingressBudgetBytes+n > sessionIngressGlobalBytes:
		q.limitReason = "global_bytes"
	default:
		q.limitReason = ""
	}
	if q.limitReason != "" {
		return false
	}
	q.bytes += n
	q.items++
	q.h.ingressBudgetItems++
	if q.items > q.peakItems {
		q.peakItems = q.items
	}
	q.h.ingressBudgetBytes += n
	if q.bytes > q.peakBytes {
		q.peakBytes = q.bytes
	}
	return true
}
func (q *sessionIngress) release(n int) {
	q.h.ingressBudgetMu.Lock()
	defer q.h.ingressBudgetMu.Unlock()
	q.mu.Lock()
	q.bytes -= n
	q.items--
	q.h.ingressBudgetItems--
	q.h.ingressBudgetBytes -= n
	q.mu.Unlock()
}
func (q *sessionIngress) fail(err error) { q.mu.Lock(); q.err = err; q.mu.Unlock() }
func (q *sessionIngress) releaseReading(n int) {
	q.mu.Lock()
	q.reading = false
	q.mu.Unlock()
	q.release(n)
}
func (q *sessionIngress) finishFrame(f sessionFrame, abandoned bool) {
	q.h.ingressBudgetMu.Lock()
	defer q.h.ingressBudgetMu.Unlock()
	q.mu.Lock()
	defer q.mu.Unlock()
	q.bytes -= len(f.data)
	q.items--
	q.h.ingressBudgetItems--
	q.h.ingressBudgetBytes -= len(f.data)
	if f.rejected {
		saturatingAdd(&q.counts[f.kind].Rejected, 1)
	}
	if abandoned {
		saturatingAdd(&q.counts[f.kind].Abandoned, 1)
	} else {
		saturatingAdd(&q.counts[f.kind].Handled, 1)
	}
}
func (q *sessionIngress) chooseFrame(ctx context.Context) (sessionFrame, error) {
	if q.pendingBusiness == nil {
		select {
		case <-ctx.Done():
			return sessionFrame{}, q.readError(ctx.Err())
		case f := <-q.frames:
			q.pendingBusiness = &f
		}
	}
	f := *q.pendingBusiness
	if f.barrier {
		q.flushThrough.Store(f.eventPrefix)
		select {
		case q.flushNotify <- struct{}{}:
		default:
		}
		if err := q.waitUntil(ctx, f.eventPrefix); err != nil {
			return sessionFrame{}, err
		}
	}
	q.pendingBusiness = nil
	return f, nil
}
func (q *sessionIngress) finishBusiness(f sessionFrame) {
	q.finishFrame(f, false)
	q.mu.Lock()
	if f.ordinal > q.businessFinished {
		q.businessFinished = f.ordinal
	}
	q.mu.Unlock()
	select {
	case q.businessNotify <- struct{}{}:
	default:
	}
}
func (q *sessionIngress) waitBusiness(ctx context.Context, fence uint64) bool {
	for {
		q.mu.Lock()
		done := q.businessFinished >= fence
		q.mu.Unlock()
		if ctx.Err() != nil {
			return false
		}
		if done {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-q.businessNotify:
		}
	}
}
func (q *sessionIngress) next(ctx context.Context) (websocket.MessageType, []byte, error) {
	q.mu.Lock()
	had := q.hasActive
	active := q.activeFrame
	q.hasActive = false
	q.active = 0
	q.workAt = time.Time{}
	q.mu.Unlock()
	if had {
		q.finishBusiness(active)
	}
	f, err := q.chooseFrame(ctx)
	if err != nil {
		return 0, nil, err
	}
	if ctx.Err() != nil {
		q.finishFrame(f, true)
		return 0, nil, q.readError(ctx.Err())
	}
	q.mu.Lock()
	q.activeFrame = f
	q.active = len(f.data)
	q.hasActive = true
	q.activeAt = f.receivedAt
	q.workAt = q.h.now()
	q.mu.Unlock()
	return f.typ, f.data, nil
}
func (q *sessionIngress) joinAndRelease() {
	<-q.done
	if q.eventCancel != nil {
		q.eventCancel()
	}
	if q.dispatchDone != nil {
		<-q.dispatchDone
	}
	if q.eventJobs != nil {
		close(q.eventJobs)
		<-q.eventDone
	}
	q.mu.Lock()
	had := q.hasActive
	active := q.activeFrame
	// Literal unit fixtures predate activeFrame; preserve their owned raw bytes.
	if had && active.data == nil && q.active != 0 {
		active.data = make([]byte, q.active)
	}
	q.hasActive = false
	q.active = 0
	q.activeFrame = sessionFrame{}
	q.mu.Unlock()
	if had {
		q.finishFrame(active, true)
	}
	if q.pendingBusiness != nil {
		q.finishFrame(*q.pendingBusiness, true)
		q.pendingBusiness = nil
	}
	drain := func(ch chan sessionFrame) {
		for {
			select {
			case f := <-ch:
				q.finishFrame(f, true)
			default:
				return
			}
		}
	}
	drain(q.frames)
	drain(q.events)
	if q.eventJobs != nil {
		for job := range q.eventJobs {
			q.finishFrame(job.frame, true)
			q.eventFinished(job.number)
		}
	}
}
func (c *sessionClient) scheduleTouch() {
	if c.touchNotify != nil {
		select {
		case c.touchNotify <- struct{}{}:
		default:
		}
	}
}
func (c *sessionClient) recordPong(now time.Time) {
	c.stateMu.Lock()
	c.lastPongAt = now
	c.stateMu.Unlock()
}
func (h *Hub) runSessionTouch(ctx context.Context, c *sessionClient) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.touchNotify:
			call, cancel := context.WithTimeout(ctx, time.Second)
			h.touchSessionEndpoint(call, c)
			cancel()
		}
	}
}

func (q *sessionIngress) addBytes(n int) bool {
	q.h.ingressBudgetMu.Lock()
	defer q.h.ingressBudgetMu.Unlock()
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.bytes+n > sessionIngressBytes {
		q.limitReason = "connection_bytes"
		return false
	}
	if q.h.ingressBudgetBytes+n > sessionIngressGlobalBytes {
		q.limitReason = "global_bytes"
		return false
	}
	q.bytes += n
	q.h.ingressBudgetBytes += n
	if q.bytes > q.peakBytes {
		q.peakBytes = q.bytes
	}
	return true
}
func (q *sessionIngress) overflow() {
	q.mu.Lock()
	if q.overflowSnapshot == nil {
		q.overflowSnapshot = q.ingressSnapshotLocked()
	}
	q.mu.Unlock()
	q.fail(errSessionQueueOverflow)
	q.c.diag.overflow()
	q.c.obsConn.SetLocalReason("business_queue_overflow")
	_ = q.c.conn.CloseNow()
}

func (q *sessionIngress) readError(fallback error) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.err != nil {
		return q.err
	}
	return fallback
}

func (q *sessionIngress) rejectActive() {
	q.mu.Lock()
	if q.hasActive {
		q.activeFrame.rejected = true
	}
	q.mu.Unlock()
}
