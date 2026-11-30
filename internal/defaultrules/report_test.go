package defaultrules

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestReportPinIsObservationNotNewestOrTransportProof(t *testing.T) {
	store, admin := pgStore(t)
	peer := seedPeer(t, store, admin)
	ctx := context.Background()
	now := time.Now()
	release := sample(t)
	if _, e := store.Publish(ctx, admin, "platform", release, 0, "fixture", now); e != nil {
		t.Fatal(e)
	}
	resolver, _ := NewResolver(store, "https://fixture.invalid", admin.Org(), func() time.Time { return now })
	service := NewService(resolver)
	offer, e := service.Get(ctx, peer, Selection{})
	if e != nil {
		t.Fatal(e)
	}
	report := Report{ClientInstance: strings.Repeat("c", 16), HelperBoot: strings.Repeat("b", 16), CLIGeneration: "1", Version: offer.Manifest.Version, ManifestHash: offer.Manifest.SHA256, ActivationSeq: offer.ActivationSeq, CacheScope: offer.CacheScope, State: "loader_confirmed", Confidence: "loader_confirmed"}
	send := func(binding, source string) (Observation, error) {
		raw, _ := json.Marshal(report)
		return service.Accept(ctx, peer, binding, source, raw)
	}
	first, e := send("token-generation-1", "mcp")
	if e != nil || first.Report.Confidence != "client_reported" {
		t.Fatal("MCP self report became server load proof", first, e)
	}
	report.ClientInstance = strings.Repeat("d", 16)
	if _, e = send("token-generation-1", "mcp"); !errors.Is(e, ErrConflict) {
		t.Fatal("instance rotation bypassed transport rate limit", e)
	}
	now = now.Add(time.Second)
	if _, e = send("helper-generation-2", "helper"); e != nil {
		t.Fatal(e)
	}
	if got := service.Snapshot(ctx, peer, "wrong-connection"); len(got) != 0 {
		t.Fatal("cross-connection observation", got)
	}
	// A new default/overlay is available, but an existing CLI keeps its A pin.
	next, _ := Build("next", strings.Repeat("3", 40), release.Documents)
	if _, e = store.Publish(ctx, admin, "platform", next, 1, "update", now); e != nil {
		t.Fatal(e)
	}
	if _, e = store.Publish(ctx, admin, "group:alpha", next, 0, "new-overlay", now); e != nil {
		t.Fatal(e)
	}
	now = now.Add(time.Second)
	if _, e = send("helper-generation-2", "helper"); e != nil {
		t.Fatal("new availability invalidated old running CLI pin", e)
	}
	now = now.Add(181 * time.Second)
	got := service.Snapshot(ctx, peer, "helper-generation-2")
	if len(got) != 1 || got[0].Status != "stale" {
		t.Fatal("stale report displayed current", got)
	}
	if e = store.Revoke(ctx, admin, "platform", release.Manifest.Version, "revoke", now); e != nil {
		t.Fatal(e)
	}
	if got = service.Snapshot(ctx, peer, "helper-generation-2"); len(got) != 0 {
		t.Fatal("revoked pin remained valid", got)
	}
	if _, e = send("helper-generation-2", "helper"); !errors.Is(e, ErrRevoked) {
		t.Fatal("revoked report accepted", e)
	}
}

func TestReportRejectsUnboundedPrivateFieldsAndImpossibleEvidence(t *testing.T) {
	base := Report{ClientInstance: strings.Repeat("c", 16), HelperBoot: strings.Repeat("b", 16), CLIGeneration: "1", State: "blocked", Confidence: "none", Reason: "awaiting_rules"}
	for _, mutate := range []func(*Report){func(r *Report) { r.Reason = "/private/path" }, func(r *Report) { r.CacheAgeSec = 86401 }, func(r *Report) { r.CLIGeneration = "01" }, func(r *Report) { r.Confidence = "loader_confirmed" }, func(r *Report) { r.State = "downloaded_and_obeyed" }, func(r *Report) { r.PendingSeq = "9007199254740993.0" }, func(r *Report) { r.UsingCache = true }} {
		r := base
		mutate(&r)
		if r.validate() == nil {
			t.Fatal("impossible report accepted", r)
		}
	}
	for _, raw := range []string{`{"client_instance":"abcdefghijklmnop","body":"private"}`, `{"state":"blocked","state":"loader_confirmed"}`, `{"State":"blocked"}`} {
		var r Report
		if Decode([]byte(raw), &r, ReportMax) == nil && r.validate() == nil {
			t.Fatal("unknown, case or duplicate fields accepted")
		}
	}
}

func TestReportRateLimitedIsBlockedNotCached(t *testing.T) {
	r := Report{ClientInstance: strings.Repeat("c", 16), HelperBoot: strings.Repeat("b", 16), CLIGeneration: "1", State: "blocked", Confidence: "none", Reason: "rate_limited"}
	if err := r.validate(); err != nil {
		t.Fatal("DRD_429_REPORT: bounded rate-limit refusal must be observable", err)
	}
	r.UsingCache = true
	if err := r.validate(); err == nil {
		t.Fatal("DRD_429_REPORT_CACHE: refusal cannot claim cache admission")
	}
}
