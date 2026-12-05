// repotree-sync publishes local bare mirrors through repotree's generation
// manifest. It never pushes and never serves repository bytes.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repotree"
)

func readRegistry(path string) (map[string]string, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("registry path must be absolute")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || len(raw) > 64<<10 {
		return nil, errors.New("registry empty or exceeds 64KiB")
	}
	var roots map[string]string
	if err := json.Unmarshal(raw, &roots); err != nil {
		return nil, err
	}
	return roots, nil
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("repotree-sync", flag.ContinueOnError)
	flags.SetOutput(stderr)
	registryPath := flags.String("registry", "", "absolute repo_id to bare-root JSON file")
	once := flags.Bool("once", false, "sync every registered repository once and exit")
	interval := flags.Duration("interval", 60*time.Second, "sync interval (60s to 300s)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 || *interval < 60*time.Second || *interval > 300*time.Second {
		fmt.Fprintln(stderr, "invalid arguments; interval must be between 60s and 300s")
		return 2
	}
	roots, err := readRegistry(*registryPath)
	if err != nil {
		fmt.Fprintln(stderr, "registry unavailable")
		return 2
	}
	registry, err := repotree.NewRegistry(roots)
	if err != nil {
		fmt.Fprintln(stderr, "registry invalid")
		return 2
	}
	syncer, err := repotree.NewSyncer(registry)
	if err != nil {
		return 2
	}
	syncRound := func() bool {
		allOK := true
		for _, id := range registry.RepoIDs() {
			report, syncErr := syncer.Sync(ctx, id, time.Now().UTC())
			if syncErr != nil {
				allOK = false
			}
			// Errors are reported only as a closed status, not with remote URLs,
			// credential-bearing command lines or upstream response bodies.
			_ = json.NewEncoder(stdout).Encode(report)
		}
		return allOK
	}
	if *once {
		if !syncRound() {
			return 1
		}
		return 0
	}
	if !syncRound() {
		// A continuous worker remains available for a later successful round;
		// readers continue to see the last complete published manifest.
		fmt.Fprintln(stderr, "one or more initial syncs failed; will retry")
	}
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return 0
		case <-ticker.C:
			if !syncRound() {
				fmt.Fprintln(stderr, "one or more syncs failed; will retry")
			}
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
