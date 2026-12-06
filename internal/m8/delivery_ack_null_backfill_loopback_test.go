package m8

// Real Hub (production handler + SQLite store) over a real loopback WebSocket
// plus the real Python helper inbox startup recovery, production ACK outbox
// loop and production confirm handling. The seeded row is a migration-era
// NULL-provenance processed row whose own envelope meta is complete. No native
// CLI or model is involved; only the app shell is fixture glue.
import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestNullACKBackfillProcessedRowAcrossRealHub(t *testing.T) {
	python := os.Getenv("DW_DESKTOP_INTEGRATION_PYTHON")
	if python == "" {
		t.Skip("set explicit isolated integration interpreter")
	}
	e := newAgentEnv(t)
	secret, _ := e.enroll("null-ack-device", "NullBack")
	root, _ := filepath.Abs("../..")
	home := t.TempDir()
	now := time.Now().UTC().Truncate(time.Microsecond)
	received := now.Add(-10 * time.Second)
	intent := now.Add(-9 * time.Second)
	admitted := now.Add(-8 * time.Second)
	processed := now.Add(-7 * time.Second)
	did := "null-ack-wire"
	turnID := "turn-null-backfill"
	wire := map[string]any{"id": "null-ack-source", "from": "nullsrc#" + AgentKeyID("zzc"),
		"to": "nullback#" + AgentKeyID("zzc"), "body": "NULL provenance backfill loopback probe",
		"meta": map[string]any{"type": "delivery", "delivery_id": did,
			"delivery_ack_protocol": 2, "processing_mode": "driver", "ack_generation": 1}}
	body, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.hub.Repo.EnqueueSessionDelivery(e.ctx, model.SessionDelivery{ID: did,
		KeyID: AgentKeyID("zzc"), SessionName: "nullback", SourceMessageID: "null-ack-source",
		SourceType: "session_inbound", Envelope: string(body), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(e.ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "-B", filepath.Join(root, "tools/sessionhelper/tests/null_ack_backfill_hub_client.py"))
	stderr := newBoundedStderr(childStderrLimit)
	cmd.Stderr = stderr
	logChildStderrOnFailure(t, "null ack backfill helper child", stderr)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home,
		"PYTHONPATH=" + filepath.Join(root, "tools/sessionhelper"), "PYTHONDONTWRITEBYTECODE=1"}
	input, _ := cmd.StdinPipe()
	output, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		input.Close()
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	seed := map[string]any{"home": home, "secret": secret,
		"base": "ws" + strings.TrimPrefix(e.srv.URL, "http"), "session": "nullback",
		"key_id": AgentKeyID("zzc"), "delivery_id": did, "envelope": wire, "turn_id": turnID,
		"received_at": float64(received.UnixMicro()) / 1e6, "dispatch_intent_at": float64(intent.UnixMicro()) / 1e6,
		"admitted_at": float64(admitted.UnixMicro()) / 1e6, "processed_at": float64(processed.UnixMicro()) / 1e6}
	if err := json.NewEncoder(input).Encode(seed); err != nil {
		t.Fatal(err)
	}
	scan := bufio.NewScanner(output)
	marker := func(prefix string) map[string]any {
		t.Helper()
		for scan.Scan() {
			line := scan.Text()
			if strings.HasPrefix(line, prefix+" ") {
				var payload map[string]any
				if json.Unmarshal([]byte(strings.TrimPrefix(line, prefix+" ")), &payload) != nil {
					t.Fatalf("bad %s payload", prefix)
				}
				return payload
			}
		}
		t.Fatalf("helper child ended before %s; stderr: %s", prefix, stderr.report())
		return nil
	}
	seeded := marker("NULL_ACK_SEEDED")
	if seeded["ack_protocol"] != float64(2) || seeded["processing_mode"] != "driver" || seeded["ack_generation"] != float64(1) {
		t.Fatalf("NULL provenance row was not backfilled from its own complete meta: %+v", seeded)
	}
	waitFor(t, 25*time.Second, "NULL provenance row reaches processed across real Hub", func() bool {
		d, err := e.hub.Repo.GetSessionDelivery(e.ctx, did)
		return err == nil && d != nil && d.State == "processed" && d.TurnOutcome == "completed"
	})
	record, err := e.hub.Repo.GetSessionDelivery(e.ctx, did)
	if err != nil || record == nil {
		t.Fatalf("delivery record %+v %v", record, err)
	}
	if record.TurnID != turnID || record.ProcessedAt == nil || !record.ProcessedAt.Equal(processed) ||
		record.InjectedAt == nil || !record.InjectedAt.Equal(admitted) || record.DeliveredAt == nil {
		t.Fatalf("backfilled ACK chain lost original helper evidence: %+v", record)
	}
	chain := marker("NULL_ACK_CHAIN_CONFIRMED")
	cursor, _ := chain["cursor"].(map[string]any)
	if cursor == nil || cursor["confirmed_sequence"] != float64(3) {
		t.Fatalf("helper cursor did not confirm the whole chain: %+v", chain)
	}
	turnProcessed := 0
	e.hub.mu.Lock()
	st := e.hub.terminals[terminalKey(record.KeyID, record.SessionName)]
	var raw []string
	if st != nil {
		raw = append(raw, st.eventRing...)
	}
	e.hub.mu.Unlock()
	for _, line := range raw {
		var event map[string]any
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		if event["kind"] == "delivery_update" && event["observed_delivery_id"] == did &&
			event["delivery_stage"] == "turn_processed" {
			if delivery, _ := event["delivery"].(map[string]any); delivery != nil && delivery["role"] == "primary" {
				turnProcessed++
			}
		}
	}
	if turnProcessed != 1 {
		t.Fatalf("expected exactly one primary turn_processed projection, got %d", turnProcessed)
	}
	io.WriteString(input, "replay\n")
	replay := marker("NULL_ACK_REPLAY_CONFIRMED")
	if replay["processed_confirms"] != float64(2) {
		t.Fatalf("Hub did not confirm the byte-identical duplicate processed ACK: %+v", replay)
	}
	after, err := e.hub.Repo.GetSessionDelivery(e.ctx, did)
	if err != nil || after == nil {
		t.Fatalf("delivery record after replay %+v %v", after, err)
	}
	if after.State != "processed" || after.TurnOutcome != "completed" || after.TurnID != turnID ||
		after.ProcessedAt == nil || !after.ProcessedAt.Equal(processed) ||
		after.InjectedAt == nil || !after.InjectedAt.Equal(admitted) {
		t.Fatalf("duplicate processed ACK changed durable Hub state: %+v", after)
	}
	replayCursor, _ := replay["cursor"].(map[string]any)
	if replayCursor == nil || replayCursor["confirmed_sequence"] != float64(3) {
		t.Fatalf("duplicate ACK changed the helper cursor: %+v", replay)
	}
	io.WriteString(input, "stop\n")
	if err := cmd.Wait(); err != nil {
		t.Fatalf("helper child exit failed: %v; stderr: %s", err, stderr.report())
	}
	t.Log("migration-era NULL processed row backfilled from its own complete meta; real Hub received and confirmed queued/injected/processed with original helper times; byte-identical duplicate processed ACK re-confirmed with zero durable state or cursor change")
}
