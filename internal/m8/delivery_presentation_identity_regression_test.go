package m8

import (
	"encoding/json"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

var p2dcPublicFields = []string{"delivery_state", "queue_position", "terminal_reason", "withdrawn"}

func p2dcDeliveryEvents(t *testing.T, h *Hub, keyID, sessionName string) []map[string]any {
	t.Helper()
	replay, _, unsubscribe := h.subscribeSessionEvents(keyID, sessionName, "p2dc-identity-"+keyID+"-"+sessionName)
	unsubscribe()
	out := make([]map[string]any, 0, len(replay))
	for _, raw := range replay {
		var event map[string]any
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatal(err)
		}
		out = append(out, event)
	}
	return out
}

func TestP2DCDeliveryUpdatePublicFieldsRequireOriginalIdentities(t *testing.T) {
	for _, tc := range []struct {
		name, sourceID, targetID string
		valid                    bool
	}{
		{name: "valid", valid: true},
		{name: "previous-source", sourceID: "retired-source-agent"},
		{name: "previous-target", targetID: "retired-target-agent"},
		{name: "legacy-no-provenance"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newWithdrawEnv(t)
			sourceID, targetID := tc.sourceID, tc.targetID
			if tc.valid {
				sourceID, targetID = e.sourceID, e.targetID
			} else {
				if sourceID == "" && tc.name != "legacy-no-provenance" {
					sourceID = e.sourceID
				}
				if targetID == "" && tc.name != "legacy-no-provenance" {
					targetID = e.targetID
				}
			}
			raw, _ := json.Marshal(model.Envelope{From: sessionAddress(e.source.sessionName, e.source.keyID), Body: "private withdrawn body"})
			d := model.SessionDelivery{ID: "delivery-p2dc-identity", KeyID: e.target.keyID, SessionName: e.target.sessionName, Envelope: string(raw), SourceMessageID: "source-p2dc-identity", SourceType: "agent_route", SourceAgentID: sourceID, TargetAgentID: targetID}
			e.h.publishDeliveryUpdateForDelivery(d, "withdrawn", "helper_received", "withdrawn", "")
			for _, outlet := range []struct {
				name, keyID, sessionName string
			}{
				{name: "primary", keyID: e.target.keyID, sessionName: e.target.sessionName},
				{name: "source-copy", keyID: e.source.keyID, sessionName: e.source.sessionName},
			} {
				t.Run(outlet.name, func(t *testing.T) {
					events := p2dcDeliveryEvents(t, e.h, outlet.keyID, outlet.sessionName)
					if len(events) != 1 || events[0]["kind"] != "delivery_update" {
						t.Fatalf("P2DC_LEGACY_EVENT_MUST_REMAIN case=%s outlet=%s events=%+v", tc.name, outlet.name, events)
					}
					event := events[0]
					if tc.valid {
						if event["delivery_state"] != "withdrawn" || event["terminal_reason"] != "withdrawn_by_sender" || event["withdrawn"] != true {
							t.Fatalf("P2DC_VALID_ORIGINAL_IDENTITIES_CONTROL outlet=%s event=%+v", outlet.name, event)
						}
						return
					}
					for _, field := range p2dcPublicFields {
						if _, leaked := event[field]; leaked {
							assertion := "P2DC_REBUILT_IDENTITY_SSE_MUST_NOT_LEAK"
							if tc.name == "previous-source" {
								assertion = "P2DC_REBUILT_SOURCE_SSE_MUST_NOT_LEAK"
							} else if tc.name == "previous-target" {
								assertion = "P2DC_REBUILT_TARGET_SSE_MUST_NOT_LEAK"
							}
							t.Fatalf("%s case=%s outlet=%s field=%s event=%+v", assertion, tc.name, outlet.name, field, event)
						}
					}
				})
			}
		})
	}
}

func TestP2DCLegacyCancelledDoesNotInventAuthorizedProjection(t *testing.T) {
	h := &Hub{terminals: make(map[string]*terminalState)}
	h.publishDeliveryCancelled("u_zzc", "legacy", "message-legacy", "delivery-legacy", "helper_received")
	events := p2dcDeliveryEvents(t, h, "u_zzc", "legacy")
	if len(events) != 1 {
		t.Fatalf("P2DC_LEGACY_CANCEL_EVENT_MUST_REMAIN events=%+v", events)
	}
	for _, field := range p2dcPublicFields {
		if _, leaked := events[0][field]; leaked {
			t.Fatalf("P2DC_LEGACY_CANCEL_SSE_MUST_NOT_LEAK field=%s event=%+v", field, events[0])
		}
	}
}

func TestP2DCDeliveryUpdatePublicFieldsRequireCurrentCommunicationGrant(t *testing.T) {
	e := newWithdrawEnv(t)
	raw, _ := json.Marshal(model.Envelope{From: sessionAddress(e.source.sessionName, e.source.keyID), Body: "private withdrawn body"})
	d := model.SessionDelivery{ID: "delivery-p2dc-acl", KeyID: e.target.keyID, SessionName: e.target.sessionName, Envelope: string(raw), SourceMessageID: "source-p2dc-acl", SourceType: "agent_route", SourceAgentID: e.sourceID, TargetAgentID: e.targetID}
	var original model.Envelope
	if json.Unmarshal(raw, &original) != nil || !e.h.deliveryUpdatePublicStateAuthorized(&d, original, true) {
		t.Fatal("P2DC_VALID_COMMUNICATION_GRANT_CONTROL")
	}
	groups, err := e.h.Identity.Store.ListAgentGroups(e.ctx, e.sourceID)
	if err != nil || len(groups) == 0 {
		t.Fatalf("P2DC_COMMUNICATION_GRANT_FIXTURE groups=%v err=%v", groups, err)
	}
	changed := false
	for _, group := range groups {
		g, err := e.h.Identity.Store.GetGroup(e.ctx, group)
		if err != nil {
			t.Fatal(err)
		}
		if g.LeaderAgentID == e.sourceID {
			continue
		}
		if err := e.h.Identity.SetGroupLeaderOnly(e.ctx, "zzc", group, true); err != nil {
			t.Fatal(err)
		}
		changed = true
	}
	if !changed {
		t.Fatal("P2DC_COMMUNICATION_GRANT_FIXTURE_NO_SHARED_GROUP")
	}
	if e.h.deliveryUpdatePublicStateAuthorized(&d, original, true) {
		t.Fatal("P2DC_REVOKED_COMMUNICATION_GRANT_MUST_NOT_PUBLISH")
	}
	e.h.publishDeliveryUpdateForDelivery(d, "withdrawn", "helper_received", "withdrawn", "")
	for _, outlet := range []struct {
		name, keyID, sessionName string
	}{
		{name: "primary", keyID: e.target.keyID, sessionName: e.target.sessionName},
		{name: "source-copy", keyID: e.source.keyID, sessionName: e.source.sessionName},
	} {
		t.Run(outlet.name, func(t *testing.T) {
			events := p2dcDeliveryEvents(t, e.h, outlet.keyID, outlet.sessionName)
			if len(events) != 1 {
				t.Fatalf("P2DC_LEGACY_EVENT_MUST_REMAIN events=%+v", events)
			}
			for _, field := range p2dcPublicFields {
				if _, leaked := events[0][field]; leaked {
					t.Fatalf("P2DC_REVOKED_COMMUNICATION_GRANT_MUST_NOT_LEAK outlet=%s field=%s event=%+v", outlet.name, field, events[0])
				}
			}
		})
	}
}
