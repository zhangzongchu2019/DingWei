// Command kb-poc inspects or builds only an explicitly prepared private sandbox.
// It has no fetch/clone, HTTP, query, helper, credentials or production entry point.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/zhangzongchu2019/dingwei/internal/kbpoc"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type config struct {
	Sandbox      string                `json:"sandbox"`
	Bare         string                `json:"bare"`
	RepositoryID string                `json:"repository_id"`
	Enterprise   string                `json:"enterprise"`
	Pins         map[string]string     `json:"pins"`
	Metadata     kbpoc.TrustedMetadata `json:"metadata"`
}

func run() int {
	file := flag.String("config", "", "explicit private sandbox config")
	inventory := flag.Bool("inventory-only", false, "tree metadata only; never reads bodies or publishes")
	flag.Parse()
	absolute, e := filepath.Abs(*file)
	if e != nil || absolute != *file || filepath.Base(absolute) != "config.json" {
		return 2
	}
	relative, e := filepath.Rel("/tmp", absolute)
	if e != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return 2
	}
	real, e := filepath.EvalSymlinks(absolute)
	if e != nil || real != absolute {
		return 2
	}
	st, e := os.Lstat(*file)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || st.Size() > 8<<20 {
		return 2
	}
	f, e := os.Open(*file)
	if e != nil {
		return 2
	}
	defer f.Close()
	var c config
	decoder := json.NewDecoder(io.LimitReader(f, 8<<20))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&c) != nil {
		return 2
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return 2
	}
	if c.Sandbox != filepath.Dir(absolute) {
		return 2
	}
	reader, e := kbpoc.NewGitReader(kbpoc.ReaderConfig{Sandbox: c.Sandbox, Bare: c.Bare, RepositoryID: c.RepositoryID, Pins: c.Pins})
	if e != nil {
		fmt.Println(`{"outcome":"rejected","rule":"KBK_SOURCE"}`)
		return 1
	}
	refs := []string{kbpoc.RefMain, kbpoc.RefPreprod, kbpoc.RefRulings, kbpoc.RefTasks}
	if len(c.Pins) != len(refs) {
		return 2
	}
	var builder *kbpoc.Builder
	if !*inventory {
		root := filepath.Join(c.Sandbox, "index")
		if e = os.Mkdir(root, 0700); e != nil && !os.IsExist(e) {
			return 2
		}
		builder, e = kbpoc.NewBuilder(c.Sandbox, root, c.Enterprise, c.RepositoryID, kbpoc.DefaultBudget(), time.Now)
		if e != nil {
			return 2
		}
	}
	rc := 0
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	for _, ref := range refs {
		started := time.Now()
		s, e := reader.ResolveLocal(ctx, ref)
		if e != nil {
			json.NewEncoder(os.Stdout).Encode(map[string]any{"ref": ref, "outcome": "rejected", "rule": "KBK_SOURCE"})
			rc = 1
			continue
		}
		entries, e := reader.ListTree(ctx, s)
		if e != nil {
			rc = 1
			json.NewEncoder(os.Stdout).Encode(map[string]any{"ref": ref, "outcome": "rejected", "rule": "KBK_SOURCE"})
			continue
		}
		candidates := 0
		var total, max int64
		for _, entry := range entries {
			if ok, _ := kbpoc.CheckPath(ref, entry.Path, entry.Mode); ok {
				candidates++
				total += entry.Size
				if entry.Size > max {
					max = entry.Size
				}
			}
		}
		outcome := "inventory-only"
		if !*inventory {
			gate, err := kbpoc.NewAdmissionGate(s, entries, c.Metadata)
			if err != nil {
				e = err
			} else {
				e = builder.RebuildLocal(ctx, s, reader, gate)
			}
			if e != nil {
				rc = 1
				outcome = "rejected"
			} else {
				outcome = "published"
			}
		}
		json.NewEncoder(os.Stdout).Encode(map[string]any{"ref": ref, "commit": s.Commit, "tree": s.TreeID, "outcome": outcome, "tree_entries": len(entries), "candidates": candidates, "declared_bytes": total, "max_declared_blob_bytes": max, "blob_reads": reader.BlobReads(), "elapsed_ms": time.Since(started).Milliseconds()})
	}
	return rc
}
func main() { os.Exit(run()) }
