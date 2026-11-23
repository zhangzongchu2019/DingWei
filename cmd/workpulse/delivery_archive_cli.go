package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/config"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

const deliveryArchiveUsage = "workpulse delivery-archive --operator <ops-id> --seat <key_id:session_name> --cutoff <RFC3339> --source <helper_update_audit|ops_host_record> [--job-id <id>] [--expected-total <N>] [--apply]"

// deliveryArchiveEligibleVersion 是升级资格门：席位 session_endpoint.version
// 必须逐字等于本轮升级目标版本（C5A-S011；未升级席不执行）。
const deliveryArchiveEligibleVersion = "0.2.3.41"

// helperUpdateJobConfigPrefix 与 internal/m8/helper_update.go:24 同值
// （m8 包内常量不可导出；CLI 直接开应用库，照 helper-update-register 先例）。
const helperUpdateJobConfigPrefix = "helper_update.job."

// runDeliveryArchive 是运维归档执行面（PM04 裁 CLI 为主）：直接开应用库，
// 与运行中 Hub 经 WAL＋busy_timeout 共存；缺省 dry-run，--apply 才执行。
// 按席执行、≤500 行分批短事务、幂等、expected-total 护栏、审计同 Console 路径。
func runDeliveryArchive(ctx context.Context, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("delivery-archive", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	operator := fs.String("operator", "", "")
	seat := fs.String("seat", "", "")
	cutoffRaw := fs.String("cutoff", "", "")
	source := fs.String("source", "", "")
	jobID := fs.String("job-id", "", "")
	expectedTotal := fs.Int("expected-total", -1, "")
	apply := fs.Bool("apply", false, "")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || strings.TrimSpace(*operator) == "" {
		return errors.New("usage: " + deliveryArchiveUsage)
	}
	keyID, sessionName, ok := splitDeliveryArchiveSeat(*seat)
	if !ok {
		return fmt.Errorf("delivery-archive: invalid --seat (want key_id:session_name): %q", *seat)
	}
	cutoff, err := time.Parse(time.RFC3339, strings.TrimSpace(*cutoffRaw))
	if err != nil {
		return fmt.Errorf("delivery-archive: invalid --cutoff (want RFC3339): %w", err)
	}
	cutoff = cutoff.UTC()
	if !cutoff.Before(time.Now().UTC()) {
		return fmt.Errorf("delivery-archive: --cutoff must be in the past")
	}
	if *source != "helper_update_audit" && *source != "ops_host_record" {
		return fmt.Errorf("delivery-archive: invalid --source %q (want helper_update_audit|ops_host_record)", *source)
	}
	if *apply && *expectedTotal < 0 {
		return errors.New("delivery-archive: --apply requires --expected-total")
	}
	bs := config.LoadBootstrap()
	open := store.OpenSQLiteZeroWrite
	if *apply {
		open = store.OpenSQLite
	}
	db, err := open(bs.DBPath)
	if err != nil {
		return fmt.Errorf("delivery-archive: %w", err)
	}
	defer db.Close()
	// A preview must neither migrate nor create/open a writable database.
	// Missing schema is an operator-visible error, never an implicit upgrade.
	if *apply {
		if err := db.Migrate(ctx); err != nil {
			return fmt.Errorf("delivery-archive: %w", err)
		}
	}
	version, err := db.GetSessionEndpointVersion(ctx, keyID, sessionName)
	if err != nil {
		return fmt.Errorf("delivery-archive: %w", err)
	}
	if version != deliveryArchiveEligibleVersion {
		return fmt.Errorf("delivery-archive: seat %s not upgraded (endpoint version=%q, want %s) — refusing", *seat, version, deliveryArchiveEligibleVersion)
	}
	if *source == "helper_update_audit" {
		if err := verifyDeliveryArchiveCutoffFromAudit(ctx, db, keyID, sessionName, strings.TrimSpace(*jobID), cutoff); err != nil {
			return err
		}
	} else if strings.TrimSpace(*jobID) != "" {
		return fmt.Errorf("delivery-archive: --job-id is only valid with --source helper_update_audit")
	}
	candidates, err := db.ListSessionDeliveryArchiveCandidates(ctx, keyID, sessionName, cutoff)
	if err != nil {
		return fmt.Errorf("delivery-archive: %w", err)
	}
	unparseable, err := db.CountSessionDeliveryArchiveUnparseable(ctx, keyID, sessionName)
	if err != nil {
		return fmt.Errorf("delivery-archive: %w", err)
	}
	ids := make([]string, len(candidates))
	for index, item := range candidates {
		ids[index] = item.ID
	}
	digest := sha256.Sum256([]byte(strings.Join(ids, "\n")))
	token := hex.EncodeToString(digest[:])
	if !*apply {
		samples := ids
		if len(samples) > 10 {
			samples = samples[:10]
		}
		_, err := fmt.Fprintf(out, "DELIVERY_ARCHIVE_DRY_RUN seat=%s endpoint_version=%s cutoff=%s source=%s total=%d unparseable=%d token=%s samples=%s\n",
			*seat, version, cutoff.Format(time.RFC3339Nano), *source, len(candidates), unparseable, token, strings.Join(samples, ","))
		return err
	}
	if *expectedTotal != len(candidates) {
		return fmt.Errorf("delivery-archive: expected-total mismatch (want %d, got %d) — aborting with zero changes", len(candidates), *expectedTotal)
	}
	batchBytes := make([]byte, 16)
	if _, err := rand.Read(batchBytes); err != nil {
		return fmt.Errorf("delivery-archive: %w", err)
	}
	batch := "arch-" + hex.EncodeToString(batchBytes)
	now := time.Now().UTC()
	archived := int64(0)
	for {
		affected, err := db.ApplySessionDeliveryArchiveBatch(ctx, keyID, sessionName, cutoff, batch, strings.TrimSpace(*operator), now, 500)
		if err != nil {
			return fmt.Errorf("delivery-archive: %w", err)
		}
		archived += affected
		if affected == 0 {
			break
		}
	}
	detail, _ := json.Marshal(map[string]any{
		"seat": *seat, "key_id": keyID, "session_name": sessionName,
		"cutoff": cutoff.Format(time.RFC3339Nano), "source": *source,
		"endpoint_version": version, "job_id": strings.TrimSpace(*jobID),
		"batch": batch, "archived": archived, "expected_total": *expectedTotal, "token": token, "unparseable": unparseable,
	})
	if err := db.WriteAudit(ctx, strings.TrimSpace(*operator), "delivery_archive_applied", string(detail)); err != nil {
		return fmt.Errorf("delivery-archive: audit: %w", err)
	}
	_, err = fmt.Fprintf(out, "DELIVERY_ARCHIVE_APPLIED seat=%s archived=%d batch=%s\n", *seat, archived, batch)
	return err
}

func splitDeliveryArchiveSeat(seat string) (string, string, bool) {
	parts := strings.SplitN(strings.TrimSpace(seat), ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	keyID := strings.TrimSpace(parts[0])
	sessionName := strings.TrimSpace(parts[1])
	if keyID == "" || sessionName == "" || strings.ContainsAny(sessionName, "#:") {
		return "", "", false
	}
	return keyID, sessionName, true
}

// verifyDeliveryArchiveCutoffFromAudit 源一服务端复核（C5A-S012）：cutoff 必须
// 等于该席 helper_update_confirmed 审计（匹配 --job-id）的最早 ts，且 app_config
// 内该 job 的版本逐字＝0.2.3.41、席位名匹配。任一不符 fail-closed 拒绝。
func verifyDeliveryArchiveCutoffFromAudit(ctx context.Context, db *store.SQLite, keyID, sessionName, jobID string, cutoff time.Time) error {
	if jobID == "" {
		return fmt.Errorf("delivery-archive: --source helper_update_audit requires --job-id")
	}
	rows, err := db.ListAuditByActorAction(ctx, keyID, "helper_update_confirmed", 1000)
	if err != nil {
		return fmt.Errorf("delivery-archive: %w", err)
	}
	var confirmed *time.Time
	agentID := ""
	for _, row := range rows {
		var detail struct {
			JobID   string `json:"job_id"`
			AgentID string `json:"agent_id"`
		}
		if json.Unmarshal([]byte(row.Target), &detail) != nil || detail.JobID != jobID {
			continue
		}
		if confirmed == nil || row.TS.Before(*confirmed) {
			ts := row.TS
			confirmed = &ts
			agentID = detail.AgentID
		}
	}
	if confirmed == nil {
		return fmt.Errorf("delivery-archive: no helper_update_confirmed audit for seat key %s job %s — refusing", keyID, jobID)
	}
	if !cutoff.Equal(*confirmed) {
		return fmt.Errorf("delivery-archive: --cutoff %s does not match confirmed audit ts %s — refusing", cutoff.Format(time.RFC3339), confirmed.Format(time.RFC3339))
	}
	configs, err := db.ListAppConfig(ctx)
	if err != nil {
		return fmt.Errorf("delivery-archive: %w", err)
	}
	jobKey := helperUpdateJobConfigPrefix + strings.TrimSpace(agentID)
	for _, row := range configs {
		if row.Key != jobKey {
			continue
		}
		var job struct {
			JobID     string `json:"job_id"`
			AgentName string `json:"agent_name"`
			Version   string `json:"version"`
		}
		if json.Unmarshal([]byte(row.ValueJSON), &job) != nil {
			return fmt.Errorf("delivery-archive: unreadable helper update job %s — refusing", jobKey)
		}
		if job.JobID != jobID || job.Version != deliveryArchiveEligibleVersion || job.AgentName != sessionName {
			return fmt.Errorf("delivery-archive: job %s no longer verifies seat %s at version %s (job_id=%s version=%s agent_name=%s) — refusing", jobKey, sessionName, deliveryArchiveEligibleVersion, job.JobID, job.Version, job.AgentName)
		}
		return nil
	}
	return fmt.Errorf("delivery-archive: helper update job %s missing from catalog — refusing", jobKey)
}
