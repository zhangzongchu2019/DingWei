package m8

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

const sessionEventBatchItems = 256
const sessionEventBatchBytes = 256 << 10
const sessionEventBatchWindow = 2 * time.Millisecond

type sessionEventJob struct {
	valid  bool
	frame  sessionFrame
	env    model.Envelope
	number uint64
}

// Canonical frames have a separate authenticated dispatcher, so a slow
// ordinary business route cannot stop this lane from reaching group commit.
func (q *sessionIngress) dispatchEvents(ctx context.Context) {
	defer close(q.dispatchDone)
	select {
	case <-q.ready:
	case <-ctx.Done():
		return
	}
	for {
		var f sessionFrame
		select {
		case <-ctx.Done():
			return
		case f = <-q.events:
		}
		if !q.waitBusiness(ctx, f.businessFence) {
			q.finishFrame(f, true)
			return
		}
		env := *f.envelope
		if env.TS == 0 {
			env.TS = f.receivedAt.Unix()
		}
		q.c.diag.worker(terminalSessionEventType)
		valid := q.h.prepareCanonicalSessionEnvelope(ctx, q.c, &env)
		f.rejected = !valid && ctx.Err() == nil
		job := sessionEventJob{frame: f, env: env, number: f.eventPrefix, valid: valid}
		q.mu.Lock()
		q.submitted = job.number
		q.mu.Unlock()
		select {
		case q.eventJobs <- job:
		case <-ctx.Done():
			q.finishFrame(f, true)
			q.eventFinished(job.number)
			return
		}
	}
}

// This is the same From/admission/provenance boundary as the ordinary worker.
// The Reader only schedules a closed set of pure canonical metadata here;
// unusual/control metadata keeps the full existing business dispatch path.
func (h *Hub) prepareCanonicalSessionEnvelope(ctx context.Context, c *sessionClient, env *model.Envelope) bool {
	if ctx.Err() != nil {
		return false
	}
	if err := h.rejectSubAgentIngress(c, *env); err != nil {
		_ = c.write(ctx, errorEnvelope(c.keyID, c.sessionName, env.ID, err.Error()))
		return false
	}
	if env.From == "" {
		env.From = sessionAddress(c.sessionName, c.keyID)
	}
	if env.ID == "" {
		env.ID = randomHex(16)
	}
	if env.TS == 0 {
		env.TS = h.now().Unix()
	}
	if env.From == sessionAddress(c.localName, c.keyID) && c.localName != c.sessionName {
		env.From = sessionAddress(c.sessionName, c.keyID)
	}
	if c.credentialIdentity && env.From != sessionAddress(c.sessionName, c.keyID) {
		if i := strings.LastIndex(env.From, "#"); i > 0 && strings.EqualFold(env.From[:i], c.sessionName) {
			env.From = sessionAddress(c.sessionName, c.keyID)
		}
	}
	if env.From != sessionAddress(c.sessionName, c.keyID) {
		_ = c.write(ctx, errorEnvelope(c.keyID, c.sessionName, env.ID, "from 地址必须等于当前会话地址"))
		return false
	}
	if agentHandshakeEnforced() && sessionEnvelopeRequiresHelperReady(*env) && !sessionHelperReady(c) {
		_ = c.write(ctx, errorEnvelope(c.keyID, c.sessionName, env.ID, "当前连接尚未完成 sessionHelper capabilities 握手"))
		return false
	}
	if env.Meta == nil {
		env.Meta = map[string]any{}
	}
	for _, key := range []string{hubFailureNoticeMetaKey, "provenance", metaKeyViewMention, metaKeyReplyOriginReturn, "source_key_id", "source_session_name", hubIngressMetaKey} {
		delete(env.Meta, key)
	}
	env.Meta[hubIngressMetaKey] = hubIngressAgent
	return true
}

func (q *sessionIngress) eventFinished(number uint64) {
	q.mu.Lock()
	if number > q.finished {
		q.finished = number
	}
	if q.eventNotify != nil {
		close(q.eventNotify)
	}
	q.eventNotify = make(chan struct{})
	q.mu.Unlock()
}
func (q *sessionIngress) waitUntil(ctx context.Context, target uint64) error {
	for {
		q.mu.Lock()
		done := q.finished >= target
		notify := q.eventNotify
		q.mu.Unlock()
		if ctx.Err() != nil {
			return q.readError(ctx.Err())
		}
		if done {
			return nil
		}
		select {
		case <-ctx.Done():
			return q.readError(ctx.Err())
		case <-notify:
		}
	}
}

func (q *sessionIngress) runEvents(ctx context.Context) {
	defer close(q.eventDone)
	callbacks := make(chan preparedCanonicalBatch, 1)
	callbacksDone := make(chan struct{})
	if !q.h.backgroundWork("session_event_callbacks", func() {
		defer close(callbacksDone)
		for prepared := range callbacks {
			current := ctx.Err() == nil && q.current()
			if current {
				q.h.finishPreparedCanonicalBatch(ctx, q.c, prepared)
			}
			for _, job := range prepared.jobs {
				q.eventStopped()
				q.finishFrame(job.frame, !current || ctx.Err() != nil)
			}
			if len(prepared.jobs) > 0 {
				q.eventFinished(prepared.jobs[len(prepared.jobs)-1].number)
			}
		}
	}) {
		q.cancel()
		return
	}
	defer func() { close(callbacks); <-callbacksDone }()
	var pending *sessionEventJob
	for {
		var first sessionEventJob
		if pending != nil {
			first = *pending
			pending = nil
		} else {
			select {
			case <-ctx.Done():
				return
			case job, ok := <-q.eventJobs:
				if !ok {
					return
				}
				first = job
				q.eventStarted()
			}
		}
		batch := []sessionEventJob{first}
		size := len(first.env.Body)
		timer := time.NewTimer(sessionEventBatchWindow)
	collect:
		for len(batch) < sessionEventBatchItems && size < sessionEventBatchBytes {
			// An ACK/control fence needs this prefix now. Its last partial
			// group must not wait for future events that depend on the fence.
			if batch[len(batch)-1].number == q.flushThrough.Load() {
				break collect
			}
			select {
			case <-ctx.Done():
				break collect
			case job, ok := <-q.eventJobs:
				if !ok {
					break collect
				}
				q.eventStarted()
				if size+len(job.env.Body) > sessionEventBatchBytes {
					pending = &job
					break collect
				}
				batch = append(batch, job)
				size += len(job.env.Body)
			case <-q.flushNotify:
				continue collect
			case <-timer.C:
				break collect
			}
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		pipeline := true
		for _, job := range batch {
			env := job.env
			if !job.valid || metaString(env.Meta, "from_node_id") != "" || env.Meta["from_generation"] != nil || env.Meta["from_full_name"] != nil || len(env.Body) > sessionEventBatchBytes {
				pipeline = false
				break
			}
		}
		handed := false
		if ctx.Err() == nil && q.current() {
			if pipeline {
				prepared := q.h.prepareCanonicalEventBatch(ctx, q.c, batch)
				select {
				case callbacks <- prepared:
					handed = true
				case <-ctx.Done():
				}
			} else if q.waitUntil(ctx, batch[0].number-1) == nil {
				for _, job := range batch {
					if ctx.Err() != nil {
						break
					}
					if job.valid {
						q.h.handleSessionEventEnvelopeContext(ctx, q.c, job.env)
					}
				}
			}
		}
		if !handed {
			for _, job := range batch {
				q.eventStopped()
				q.finishFrame(job.frame, ctx.Err() != nil)
				q.eventFinished(job.number)
			}
		}
		if ctx.Err() != nil {
			if pending != nil {
				q.eventStopped()
				q.finishFrame(pending.frame, true)
				q.eventFinished(pending.number)
				pending = nil
			}
			return
		}
	}
}
func (q *sessionIngress) eventStarted() { q.mu.Lock(); q.eventActive++; q.mu.Unlock() }
func (q *sessionIngress) eventStopped() { q.mu.Lock(); q.eventActive--; q.mu.Unlock() }
func (q *sessionIngress) current() bool {
	q.h.mu.Lock()
	defer q.h.mu.Unlock()
	return q.h.sessionClients[q.c.keyID][q.c.sessionName] == q.c
}

type preparedCanonicalBatch struct {
	jobs    []sessionEventJob
	rows    []store.SessionHistoryAppend
	bodies  []string
	results []store.SessionHistoryAppendResult
}

// Storage and callbacks are two fixed bounded stages. The next group can commit
// while the prior group publishes; ACK completion still waits for both stages.
func (h *Hub) prepareCanonicalEventBatch(ctx context.Context, c *sessionClient, jobs []sessionEventJob) preparedCanonicalBatch {
	if h.sessionEventBeforeStore != nil {
		h.sessionEventBeforeStore(ctx)
	}
	p := preparedCanonicalBatch{jobs: jobs, rows: make([]store.SessionHistoryAppend, len(jobs)), bodies: make([]string, len(jobs))}
	agent := c.metricsAgentID
	if agent == "" {
		agent = c.keyID
	}
	total := 0
	for i, job := range jobs {
		body, _ := stripClientProvenance(job.env.Body)
		p.bodies[i] = body
		total += len(body)
		id := job.env.ID
		if id == "" {
			id = randomHex(16)
		}
		p.rows[i] = store.SessionHistoryAppend{Owner: c.ownerKey, Agent: agent, Session: c.sessionName, EventID: id, EventType: terminalSessionEventType, Payload: []byte(body), Now: h.now()}
	}
	if h.SessionHistoryEnabled && h.SessionHistory != nil {
		if total <= sessionEventBatchBytes {
			p.results = h.SessionHistory.AppendBatch(ctx, p.rows)
		} else {
			// Sanitizing escapes can enlarge JSON. Keep valid large rows lossless on the
			// original single-record path instead of rejecting them as a batch overflow.
			p.results = make([]store.SessionHistoryAppendResult, len(p.rows))
			for i, row := range p.rows {
				cursor, err := h.SessionHistory.Append(ctx, row.Owner, row.Agent, row.Session, row.EventID, row.EventType, row.Payload, row.Now)
				p.results[i] = store.SessionHistoryAppendResult{Cursor: cursor, Err: err}
			}
		}
	}
	return p
}
func (h *Hub) finishPreparedCanonicalBatch(ctx context.Context, c *sessionClient, p preparedCanonicalBatch) {
	for i, body := range p.bodies {
		if ctx.Err() != nil {
			return
		}
		h.mu.Lock()
		current := h.sessionClients[c.keyID][c.sessionName] == c
		h.mu.Unlock()
		if !current {
			return
		}
		if p.results != nil {
			if p.results[i].Err != nil {
				reason := "persist_error"
				if errors.Is(p.results[i].Err, store.ErrSessionHistoryOversize) {
					reason = "oversize"
				}
				body = addHistoryGap(body, reason)
			} else {
				body = addHistoryCursor(body, p.results[i].Cursor, p.rows[i].EventID)
			}
		}
		h.finishCanonicalSessionEvent(c, body)
	}
}
