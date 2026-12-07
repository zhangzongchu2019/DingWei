package main

import (
	"io"
	"log/slog"
	"testing"
)

// kb-phase1 B1:DATAD_KB_DIR 不得再接线旧无授权 provider(设计 §14 关闭旧旁路)。
func TestLegacyKBEnvNeverWiresProvider(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, dir := range []string{"", "/tmp/legacy-kb-dir", "/var/lib/dingwei/kb"} {
		if provider := legacyKBEnv(dir, logger); provider != nil {
			t.Fatalf("DATAD_KB_DIR=%q 仍接线了 provider(%T):旧旁路必须保持关闭", dir, provider)
		}
	}
}
