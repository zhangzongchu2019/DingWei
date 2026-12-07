package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunRejectsUnsafeConfigurationWithoutSync(t *testing.T) {
	for _, args := range [][]string{{}, {"-registry", "relative.json", "-once"}, {"-registry", "/tmp/missing.json", "-once", "-interval", time.Second.String()}} {
		var out, errOut strings.Builder
		if rc := run(context.Background(), args, &out, &errOut); rc == 0 {
			t.Fatalf("unsafe args accepted: %v", args)
		}
	}
}
