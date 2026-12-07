package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

type r64aArchiveFileState struct {
	Size     int64
	Modified time.Time
	Digest   [32]byte
	Mode     os.FileMode
}

func r64aArchiveFiles(t *testing.T, dir string) map[string]r64aArchiveFileState {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[string]r64aArchiveFileState)
	for _, file := range files {
		path := filepath.Join(dir, file.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		out[file.Name()] = r64aArchiveFileState{info.Size(), info.ModTime(), sha256.Sum256(data), info.Mode()}
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	out["."] = r64aArchiveFileState{Modified: info.ModTime(), Mode: info.Mode()}
	return out
}

func TestR64AArchiveDryRunPhysicalAndLogicalZeroWrite(t *testing.T) {
	for _, source := range []string{"helper_update_audit", "ops_host_record"} {
		t.Run(source, func(t *testing.T) {
			f := newDeliveryArchiveFixture(t, "0.2.3.41")
			args := f.args(t)
			if source == "ops_host_record" {
				args = []string{"--operator", "ops-1", "--seat", f.seat, "--cutoff", f.confirmedTS(t).Format(time.RFC3339), "--source", source}
			}
			// Required columns exist, but the migration ledger needs a write to repair.
			// Preview must not perform that repair or any other migration.
			raw, err := repo.OpenSQLite(f.ctx, f.dbPath)
			if err != nil {
				t.Fatal(err)
			}
			access, err := repo.NewAccessCtx("test", "r64a-readonly")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = raw.Exec(f.ctx, access, `DELETE FROM schema_migrations WHERE version='0082_c5_delivery_archive.sql'`); err != nil {
				t.Fatal(err)
			}
			if err = raw.Close(); err != nil {
				t.Fatal(err)
			}
			before := r64aArchiveFiles(t, filepath.Dir(f.dbPath))
			if _, ok := before["hub.db-wal"]; !ok {
				t.Fatal("fixture needs committed WAL")
			}
			var out bytes.Buffer
			result, runErr := r64aArchiveCLIProcess(t, f.dbPath, args)
			out.Write(result)
			after := r64aArchiveFiles(t, filepath.Dir(f.dbPath))
			if !reflect.DeepEqual(before, after) {
				t.Fatalf("R64A_DRY_RUN_PHYSICAL_WRITE before=%+v after=%+v err=%v", before, after, runErr)
			}
			if runErr != nil {
				t.Fatalf("R64A_DRY_RUN_MUST_NOT_MIGRATE: %v", runErr)
			}
			if !strings.Contains(out.String(), "DELIVERY_ARCHIVE_DRY_RUN") || !strings.Contains(out.String(), "total=3") {
				t.Fatalf("WAL preview output=%q", out.String())
			}
			d, err := f.db.GetSessionDelivery(f.ctx, "dw-dlv_00000000000000000000000000000001")
			if err != nil || d == nil || d.State != "admission_unknown" {
				t.Fatalf("R64A_DRY_RUN_LOGICAL_WRITE delivery=%+v err=%v", d, err)
			}
			audit, err := f.db.ListAuditByActorAction(f.ctx, "ops-1", "delivery_archive_applied", 10)
			if err != nil || len(audit) != 0 {
				t.Fatalf("R64A_DRY_RUN_AUDIT_WRITE %v %v", audit, err)
			}
		})
	}
}

func TestR64AArchiveDryRunMissingAndOldSchemaNeverCreatesOrMigrates(t *testing.T) {
	for _, old := range []bool{false, true} {
		name := "missing"
		if old {
			name = "old_schema"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "literal?mode=rw#hub.db")
			t.Setenv("WP_DB_PATH", path)
			if old {
				if err := os.WriteFile(path, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			before := r64aArchiveFiles(t, dir)
			_, err := r64aArchiveCLIProcess(t, path, []string{"--operator", "ops-1", "--seat", "u_arch:seat", "--cutoff", "2026-01-01T00:00:00Z", "--source", "ops_host_record"})
			if err == nil {
				t.Fatal("old or missing schema unexpectedly accepted")
			}
			after := r64aArchiveFiles(t, dir)
			if !reflect.DeepEqual(before, after) {
				t.Fatalf("R64A_DRY_RUN_MISSING_OR_OLD_SCHEMA_WRITE before=%+v after=%+v", before, after)
			}
		})
	}
}

// Use a real process boundary: a writer fixture in this process has a shared
// WAL mapping, while delivery-archive is a standalone command in production.
func r64aArchiveCLIProcess(t *testing.T, path string, args []string) ([]byte, error) {
	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestR64AArchiveChild$", "-test.count=1")
	for _, v := range os.Environ() {
		k := strings.SplitN(v, "=", 2)[0]
		if strings.HasPrefix(k, "SH_") || strings.HasPrefix(k, "DW_") || strings.HasPrefix(k, "DINGWEI_") || strings.HasPrefix(k, "DATAD_") || strings.HasPrefix(k, "WP_") || k == "HOME" || strings.HasPrefix(k, "R64A_ARCHIVE_") {
			continue
		}
		cmd.Env = append(cmd.Env, v)
	}
	cmd.Env = append(cmd.Env, "HOME="+t.TempDir(), "WP_DB_PATH="+path, "R64A_ARCHIVE_CHILD=1", "R64A_ARCHIVE_ARGS="+string(data))
	return cmd.CombinedOutput()
}

func TestR64AArchiveChild(t *testing.T) {
	if os.Getenv("R64A_ARCHIVE_CHILD") != "1" {
		t.Skip("standalone CLI subprocess helper")
	}
	var args []string
	if err := json.Unmarshal([]byte(os.Getenv("R64A_ARCHIVE_ARGS")), &args); err != nil {
		t.Fatal(err)
	}
	if err := runDeliveryArchive(context.Background(), args, os.Stdout); err != nil {
		t.Fatal(err)
	}
}
