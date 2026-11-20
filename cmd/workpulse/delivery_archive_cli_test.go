package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

type deliveryArchiveFixture struct {
	dbPath  string
	db      *store.SQLite
	ctx     context.Context
	cutoff  time.Time
	seat    string
	jobID   string
	agentID string
}

func newDeliveryArchiveFixture(t *testing.T, version string) deliveryArchiveFixture {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "hub.db")
	t.Setenv("WP_DB_PATH", dbPath)
	db, err := store.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	fixture := deliveryArchiveFixture{dbPath: dbPath, db: db, ctx: ctx, seat: "u_arch:seat", jobID: "job-1", agentID: "agent-1"}
	if err := db.UpsertSessionEndpoint(ctx, model.SessionEndpoint{KeyID: "u_arch", SessionName: "seat", Version: version, Active: true}); err != nil {
		t.Fatal(err)
	}
	fixture.cutoff = time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	for index, state := range []string{"admission_unknown", "injected", "delivered"} {
		id := fmt.Sprintf("dw-dlv_%032x", index+1)
		if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: id, KeyID: "u_arch", SessionName: "seat", Envelope: `{}`, SourceType: "session_inbound", State: state, CreatedAt: fixture.cutoff.Add(-time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	detail, _ := json.Marshal(map[string]any{"job_id": fixture.jobID, "agent_id": fixture.agentID, "reason": ""})
	if err := db.WriteAudit(ctx, "u_arch", "helper_update_confirmed", string(detail)); err != nil {
		t.Fatal(err)
	}
	// 边界行：created_at 恰等于有效 cutoff（审计 ts，RFC3339 秒精度），不归档。
	audits, err := db.ListAuditByActorAction(ctx, "u_arch", "helper_update_confirmed", 10)
	if err != nil || len(audits) != 1 {
		t.Fatalf("fixture audits=%+v err=%v", audits, err)
	}
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "dw-dlv_boundary", KeyID: "u_arch", SessionName: "seat", Envelope: `{}`, SourceType: "session_inbound", State: "admission_unknown", CreatedAt: audits[0].TS}); err != nil {
		t.Fatal(err)
	}
	job, _ := json.Marshal(map[string]any{"job_id": fixture.jobID, "agent_name": "seat", "version": "0.2.3.41"})
	if err := db.UpsertAppConfig(ctx, "helper_update.job."+fixture.agentID, string(job)); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (f deliveryArchiveFixture) confirmedTS(t *testing.T) time.Time {
	t.Helper()
	rows, err := f.db.ListAuditByActorAction(f.ctx, "u_arch", "helper_update_confirmed", 10)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	return rows[0].TS
}

func (f deliveryArchiveFixture) args(t *testing.T, extra ...string) []string {
	t.Helper()
	base := []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", f.confirmedTS(t).Format(time.RFC3339), "--source", "helper_update_audit", "--job-id", f.jobID}
	return append(base, extra...)
}

// C5-C1 补点 2：不可解析 created_at 行 fail-closed 不归档，计数单列进
// dry-run 输出与 apply 审计（unparseable=N）。
func TestDeliveryArchiveDryRunReportsUnparseable(t *testing.T) {
	f := newDeliveryArchiveFixture(t, "0.2.3.41")
	raw, err := repo.OpenSQLite(f.ctx, f.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	access, err := repo.NewAccessCtx("test", "delivery-archive")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(f.ctx, access, `INSERT INTO session_delivery(id,key_id,session_name,envelope_json,source_type,state,attempts,next_attempt_at,created_at,updated_at)
		VALUES('dw-dlv_bad','u_arch','seat','{}','session_inbound','delivered',0,?,?,?)`,
		"2026-11-19T12:00:00BAD", "2026-11-19T12:00:00BAD", "2026-11-19T12:00:00BAD"); err != nil {
		t.Fatal(err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runDeliveryArchive(f.ctx, f.args(t), &out); err != nil {
		t.Fatal(err)
	}
	line := out.String()
	if !strings.Contains(line, "DELIVERY_ARCHIVE_DRY_RUN") || !strings.Contains(line, "total=3") || !strings.Contains(line, "unparseable=1") {
		t.Fatalf("C5_CUTOFF_UNPARSEABLE_COUNT dry-run: %s", line)
	}
	out.Reset()
	if err := runDeliveryArchive(f.ctx, f.args(t, "--apply", "--expected-total", "3"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "archived=3") {
		t.Fatalf("apply output: %s", out.String())
	}
	audits, err := f.db.ListAuditByActorAction(f.ctx, "ops-1", "delivery_archive_applied", 10)
	if err != nil || len(audits) != 1 {
		t.Fatalf("audits=%+v err=%v", audits, err)
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(audits[0].Target), &detail); err != nil {
		t.Fatal(err)
	}
	if value, ok := detail["unparseable"].(float64); !ok || value != 1 {
		t.Fatalf("C5_CUTOFF_UNPARSEABLE_COUNT audit detail: %+v", detail)
	}
	if info, err := f.db.GetSessionDeliveryArchive(f.ctx, "dw-dlv_bad"); err != nil || info != nil {
		t.Fatalf("C5_CUTOFF_LEXICAL_APPLY malformed row archived: info=%+v err=%v", info, err)
	}
}

// G9：--operator 缺失／空白拒绝（usage 错误，零行变更）。
func TestDeliveryArchiveRequiresOperator(t *testing.T) {
	f := newDeliveryArchiveFixture(t, "0.2.3.41")
	var out bytes.Buffer
	if err := runDeliveryArchive(f.ctx, []string{"--seat", f.seat, "--cutoff", f.cutoff.Format(time.RFC3339), "--source", "ops_host_record"}, &out); err == nil || !strings.Contains(err.Error(), "usage:") {
		t.Fatalf("missing operator accepted: %v", err)
	}
	if err := runDeliveryArchive(f.ctx, []string{"--operator", "  ", "--seat", f.seat, "--cutoff", f.cutoff.Format(time.RFC3339), "--source", "ops_host_record"}, &out); err == nil {
		t.Fatal("blank operator accepted")
	}
}

// G13：升级资格门＋来源复核 fail-closed。
func TestDeliveryArchiveEligibilityAndSourceVerification(t *testing.T) {
	for _, version := range []string{"", "0.2.3.39"} {
		f := newDeliveryArchiveFixture(t, version)
		var out bytes.Buffer
		err := runDeliveryArchive(f.ctx, []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", f.cutoff.Format(time.RFC3339), "--source", "ops_host_record"}, &out)
		if err == nil || !strings.Contains(err.Error(), "not upgraded") {
			t.Fatalf("version=%q accepted: %v", version, err)
		}
	}
	f := newDeliveryArchiveFixture(t, "0.2.3.41")
	var out bytes.Buffer
	wrongCutoff := f.confirmedTS(t).Add(-time.Minute).Format(time.RFC3339)
	err := runDeliveryArchive(f.ctx, []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", wrongCutoff, "--source", "helper_update_audit", "--job-id", f.jobID}, &out)
	if err == nil || !strings.Contains(err.Error(), "does not match confirmed audit") {
		t.Fatalf("mismatched cutoff accepted: %v", err)
	}
	err = runDeliveryArchive(f.ctx, []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", f.confirmedTS(t).Format(time.RFC3339), "--source", "helper_update_audit"}, &out)
	if err == nil || !strings.Contains(err.Error(), "requires --job-id") {
		t.Fatalf("missing job-id accepted: %v", err)
	}
	err = runDeliveryArchive(f.ctx, []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", f.confirmedTS(t).Format(time.RFC3339), "--source", "helper_update_audit", "--job-id", "job-other"}, &out)
	if err == nil || !strings.Contains(err.Error(), "no helper_update_confirmed audit") {
		t.Fatalf("unknown job accepted: %v", err)
	}
	job, _ := json.Marshal(map[string]any{"job_id": f.jobID, "agent_name": "seat", "version": "0.2.3.42"})
	if err := f.db.UpsertAppConfig(f.ctx, "helper_update.job."+f.agentID, string(job)); err != nil {
		t.Fatal(err)
	}
	err = runDeliveryArchive(f.ctx, f.args(t), &out)
	if err == nil || !strings.Contains(err.Error(), "no longer verifies") {
		t.Fatalf("wrong catalog version accepted: %v", err)
	}
}

// G1/G2/G3/G10：dry-run 清单计数；apply 护栏；幂等重跑 0 行＋审计。
func TestDeliveryArchiveDryRunApplyGuardAndIdempotence(t *testing.T) {
	f := newDeliveryArchiveFixture(t, "0.2.3.41")
	var out bytes.Buffer
	if err := runDeliveryArchive(f.ctx, f.args(t), &out); err != nil {
		t.Fatal(err)
	}
	line := out.String()
	if !strings.Contains(line, "DELIVERY_ARCHIVE_DRY_RUN") || !strings.Contains(line, "total=3") || !strings.Contains(line, "endpoint_version=0.2.3.41") || !strings.Contains(line, "token=") {
		t.Fatalf("dry-run output=%q", line)
	}
	if row, err := f.db.GetSessionDelivery(f.ctx, "dw-dlv_00000000000000000000000000000001"); err != nil || row == nil || row.State != "admission_unknown" {
		t.Fatalf("dry-run mutated rows: %+v %v", row, err)
	}
	out.Reset()
	err := runDeliveryArchive(f.ctx, f.args(t, "--apply", "--expected-total", "2"), &out)
	if err == nil || !strings.Contains(err.Error(), "expected-total mismatch") {
		t.Fatalf("guard bypassed: %v", err)
	}
	out.Reset()
	if err := runDeliveryArchive(f.ctx, f.args(t, "--apply", "--expected-total", "3"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "DELIVERY_ARCHIVE_APPLIED") || !strings.Contains(out.String(), "archived=3") {
		t.Fatalf("apply output=%q", out.String())
	}
	if row, err := f.db.GetSessionDelivery(f.ctx, "dw-dlv_boundary"); err != nil || row == nil || row.State != "admission_unknown" {
		t.Fatalf("boundary row archived: %+v %v", row, err)
	}
	out.Reset()
	if err := runDeliveryArchive(f.ctx, f.args(t, "--apply", "--expected-total", "0"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "archived=0") {
		t.Fatalf("idempotent rerun output=%q", out.String())
	}
	audits, err := f.db.ListAuditByActorAction(f.ctx, "ops-1", "delivery_archive_applied", 10)
	if err != nil || len(audits) != 2 {
		t.Fatalf("audits=%+v err=%v", audits, err)
	}
	var detail struct {
		Seat            string `json:"seat"`
		Source          string `json:"source"`
		EndpointVersion string `json:"endpoint_version"`
		Archived        int64  `json:"archived"`
	}
	if err := json.Unmarshal([]byte(audits[0].Target), &detail); err != nil || detail.Seat != f.seat || detail.Source != "helper_update_audit" || detail.EndpointVersion != "0.2.3.41" || detail.Archived != 3 {
		t.Fatalf("audit detail=%+v err=%v", detail, err)
	}
	if audits[0].Actor != "ops-1" {
		t.Fatalf("audit actor=%s", audits[0].Actor)
	}
}

// 源二（手工升级席）：无审计复核，--job-id 拒收；cutoff 过去时刻校验。
func TestDeliveryArchiveOpsHostRecordSource(t *testing.T) {
	f := newDeliveryArchiveFixture(t, "0.2.3.41")
	var out bytes.Buffer
	err := runDeliveryArchive(f.ctx, []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", f.cutoff.Format(time.RFC3339), "--source", "ops_host_record", "--job-id", f.jobID}, &out)
	if err == nil || !strings.Contains(err.Error(), "only valid with --source helper_update_audit") {
		t.Fatalf("job-id on source two accepted: %v", err)
	}
	out.Reset()
	if err := runDeliveryArchive(f.ctx, []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", f.cutoff.Format(time.RFC3339), "--source", "ops_host_record", "--apply", "--expected-total", "3"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "archived=3") {
		t.Fatalf("source two apply=%q", out.String())
	}
	err = runDeliveryArchive(f.ctx, []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", time.Now().UTC().Add(time.Hour).Format(time.RFC3339), "--source", "ops_host_record"}, &out)
	if err == nil || !strings.Contains(err.Error(), "must be in the past") {
		t.Fatalf("future cutoff accepted: %v", err)
	}
}
