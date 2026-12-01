package m8

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// All fields belong to one authenticated sessionClient and use stateMu.
type injectionSafetyState struct {
	writers  map[string]time.Time
	activity map[string]bool
	epoch    string
	version  uint64
	active   *injectionSafetyOperation
}
type injectionSafetyOperation struct {
	transaction, epoch, source string
	waiting                    map[string]bool
	granted                    bool
	started                    time.Time
}
type viewInjectionSafetyRequest struct {
	Action      string `json:"action"`
	Active      *bool  `json:"active,omitempty"`
	Transaction string `json:"transaction,omitempty"`
	Epoch       string `json:"epoch,omitempty"`
}

func (c *sessionClient) safetyStateLocked() *injectionSafetyState {
	if c.inputSafety == nil {
		c.inputSafety = &injectionSafetyState{writers: map[string]time.Time{}, activity: map[string]bool{}}
	}
	return c.inputSafety
}

// The hint is scoped to this authenticated helper connection and epoch. Only
// writer-authorized pages can set activity; no draft body or cursor leaves View.
func (h *Hub) sendInjectionViewState(ctx context.Context, c *sessionClient) {
	c.stateMu.Lock()
	st := c.safetyStateLocked()
	epoch := st.epoch
	st.version++
	version := st.version
	active := false
	for page, until := range st.writers {
		if time.Now().Before(until) && st.activity[page] {
			active = true
		}
	}
	c.stateMu.Unlock()
	if epoch == "" {
		return
	}
	_ = c.write(ctx, model.Envelope{ID: randomHex(16), To: sessionAddress(c.sessionName, c.keyID), From: sessionAddress("workpulse", c.keyID), TS: time.Now().Unix(), Meta: map[string]any{"type": "injection_safety_control", "stage": "view_state", "epoch": epoch, "active": active, "version": version, "no_mirror": true}})
}
func (h *Hub) publishInjectionSafety(c *sessionClient, data map[string]any) {
	// Ephemeral control: deliberately bypass history, AMR and business admission.
	raw, _ := json.Marshal(map[string]any{"kind": "injection_safety", "data": data})
	h.publishSessionEvent(c.keyID, c.sessionName, string(raw))
}
func (h *Hub) sendInjectionGrant(ctx context.Context, c *sessionClient, op *injectionSafetyOperation, stage string) error {
	return c.write(ctx, model.Envelope{ID: randomHex(16), To: sessionAddress(c.sessionName, c.keyID), From: sessionAddress("workpulse", c.keyID), TS: time.Now().Unix(), Meta: map[string]any{"type": "injection_safety_control", "transaction": op.transaction, "epoch": op.epoch, "stage": stage, "no_mirror": true}})
}
func (h *Hub) handleInjectionSafetyEvent(ctx context.Context, c *sessionClient, body string) bool {
	var wire struct {
		Kind string `json:"kind"`
		Data struct {
			Stage       string `json:"stage"`
			Transaction string `json:"transaction"`
			Epoch       string `json:"epoch"`
			Source      string `json:"source"`
		} `json:"data"`
	}
	if json.Unmarshal([]byte(body), &wire) != nil || wire.Kind != "injection_safety" {
		return false
	}
	c.stateMu.Lock()
	if !c.inputSafetyV1 {
		c.stateMu.Unlock()
		return true
	}
	st := c.safetyStateLocked()
	d := wire.Data
	if label := []rune(d.Source); len(label) > 96 {
		d.Source = string(label[:96])
	}
	if d.Stage == "available" && viewV2NoncePattern.MatchString(d.Epoch) {
		st.epoch = d.Epoch
		c.stateMu.Unlock()
		h.sendInjectionViewState(ctx, c)
		h.publishInjectionSafety(c, map[string]any{"stage": "available", "epoch": d.Epoch})
		return true
	}
	if !viewV2NoncePattern.MatchString(d.Transaction) || !viewV2NoncePattern.MatchString(d.Epoch) {
		c.stateMu.Unlock()
		return true
	}
	if d.Stage == "prepare" {
		if st.active != nil {
			c.stateMu.Unlock()
			return true
		}
		op := &injectionSafetyOperation{transaction: d.Transaction, epoch: d.Epoch, source: d.Source, waiting: map[string]bool{}, started: time.Now()}
		for page, until := range st.writers {
			if time.Now().Before(until) {
				op.waiting[page] = true
			} else {
				delete(st.writers, page)
				delete(st.activity, page)
			}
		}
		op.granted = len(op.waiting) == 0
		st.active = op
		c.stateMu.Unlock()
		h.publishInjectionSafety(c, map[string]any{"stage": "prepare", "transaction": op.transaction, "epoch": op.epoch, "source": op.source})
		if op.granted {
			_ = h.sendInjectionGrant(ctx, c, op, "grant")
		}
		return true
	}
	op := st.active
	if op == nil || op.transaction != d.Transaction || op.epoch != d.Epoch {
		c.stateMu.Unlock()
		return true
	}
	if d.Stage != "abort" && (d.Stage != "commit" || !op.granted) {
		c.stateMu.Unlock()
		return true
	}
	st.active = nil
	c.stateMu.Unlock()
	h.publishInjectionSafety(c, map[string]any{"stage": d.Stage, "transaction": op.transaction, "epoch": op.epoch, "source": op.source})
	return true
}

// Called ONLY after the existing legacy writer grant or signed VS V2 page check.
func (h *Hub) routeInjectionSafetyControl(ctx context.Context, session, page string, req *viewInjectionSafetyRequest) (map[string]any, error) {
	if req == nil || page == "" || len(page) > 256 {
		return nil, fmt.Errorf("invalid input safety request")
	}
	if req.Action != "register" && req.Action != "prepared" && req.Action != "nack" && req.Action != "release" {
		return nil, fmt.Errorf("invalid input safety action")
	}
	key, name, ok := h.viewInternalSession(ctx, session)
	if !ok {
		return nil, fmt.Errorf("session unavailable")
	}
	h.mu.Lock()
	c := h.sessionClients[key][name]
	h.mu.Unlock()
	if c == nil {
		return nil, fmt.Errorf("session unavailable")
	}
	c.stateMu.Lock()
	if !c.inputSafetyV1 {
		c.stateMu.Unlock()
		return map[string]any{"supported": false}, nil
	}
	st := c.safetyStateLocked()
	if req.Action == "register" {
		for id, until := range st.writers {
			if !time.Now().Before(until) {
				delete(st.writers, id)
				delete(st.activity, id)
			}
		}
		// A new writer may not become ready halfway through an injection.
		if st.active != nil && !st.active.granted && !time.Now().Before(st.active.started.Add(8*time.Second)) {
			old := st.active
			st.active = nil
			c.stateMu.Unlock()
			_ = h.sendInjectionGrant(ctx, c, old, "abort")
			h.publishInjectionSafety(c, map[string]any{"stage": "abort", "transaction": old.transaction, "epoch": old.epoch})
			return map[string]any{"supported": true, "state": "busy"}, nil
		}
		if st.active != nil {
			c.stateMu.Unlock()
			return map[string]any{"supported": true, "state": "busy"}, nil
		}
		if _, exists := st.writers[page]; !exists && len(st.writers) >= 32 {
			c.stateMu.Unlock()
			return nil, fmt.Errorf("writer limit")
		}
		st.writers[page] = time.Now().Add(15 * time.Second)
		st.activity[page] = req.Active == nil || *req.Active
		c.stateMu.Unlock()
		h.sendInjectionViewState(ctx, c)
		return map[string]any{"supported": true, "state": "registered", "lease_ms": 10000}, nil
	}
	if req.Action == "release" {
		delete(st.writers, page)
		delete(st.activity, page)
		c.stateMu.Unlock()
		h.sendInjectionViewState(ctx, c)
		return map[string]any{"supported": true}, nil
	}
	op := st.active
	if op == nil || op.transaction != req.Transaction || op.epoch != req.Epoch || !st.writers[page].After(time.Now()) || !op.waiting[page] || op.granted {
		c.stateMu.Unlock()
		return nil, fmt.Errorf("stale input safety confirmation")
	}
	if req.Action == "nack" {
		st.active = nil
		c.stateMu.Unlock()
		_ = h.sendInjectionGrant(ctx, c, op, "abort")
		h.publishInjectionSafety(c, map[string]any{"stage": "abort", "transaction": op.transaction, "epoch": op.epoch})
		return map[string]any{"supported": true}, nil
	}
	delete(op.waiting, page)
	grant := len(op.waiting) == 0
	if grant {
		op.granted = true
	}
	c.stateMu.Unlock()
	if grant {
		if err := h.sendInjectionGrant(ctx, c, op, "grant"); err != nil {
			return nil, err
		}
	}
	return map[string]any{"supported": true}, nil
}
func writeInjectionSafetyResponse(w interface{ Write([]byte) (int, error) }, result map[string]any) {
	raw, _ := json.Marshal(map[string]any{"ok": true, "input_safety": result})
	_, _ = w.Write(raw)
}
