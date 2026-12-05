package repotree

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	maxActivePins = 8
	maxTotalPins  = 64
	maxPinFiles   = 256
	pinLifetime   = 120 * time.Second
	pinMaxBytes   = 4096
)

var pinNameRE = regexp.MustCompile(`^[a-f0-9]{32}\.json$`)

type pinRecord struct {
	RepoID     string    `json:"repo_id"`
	Gen        uint64    `json:"gen"`
	Commit     string    `json:"commit"`
	RequestID  string    `json:"request_id"`
	StartedUTC time.Time `json:"started_utc"`
	ExpiresAt  time.Time `json:"expires_at"`
	OwnerPID   int       `json:"owner_pid"`
	OwnerStart uint64    `json:"owner_start"`
}

type pinLease struct {
	root string
	rec  pinRecord
}

func processStart(pid int) (uint64, error) {
	if pid <= 0 {
		return 0, ErrInvalid
	}
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, err
	}
	// The command in parentheses may contain spaces. Fields after the final ')'
	// retain proc's documented ordering; starttime is field 22 overall.
	i := bytes.LastIndexByte(raw, ')')
	if i < 0 || i+2 >= len(raw) {
		return 0, ErrInvalid
	}
	fields := strings.Fields(string(raw[i+2:]))
	if len(fields) < 20 {
		return 0, ErrInvalid
	}
	return strconv.ParseUint(fields[19], 10, 64)
}

func newPinRecord(repoID string, gen uint64, commit string, now time.Time) (pinRecord, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return pinRecord{}, err
	}
	start, err := processStart(os.Getpid())
	if err != nil {
		return pinRecord{}, err
	}
	return pinRecord{RepoID: repoID, Gen: gen, Commit: commit, RequestID: hex.EncodeToString(id[:]), StartedUTC: now.UTC(), ExpiresAt: now.Add(pinLifetime).UTC(), OwnerPID: os.Getpid(), OwnerStart: start}, nil
}

func readPins(dir, repoID string) (map[string]pinRecord, error) {
	out := make(map[string]pinRecord)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if len(entries) > maxPinFiles {
		return nil, ErrLimit
	}
	for _, entry := range entries {
		if !pinNameRE.MatchString(entry.Name()) || entry.IsDir() {
			return nil, ErrInvalid
		}
		path := filepath.Join(dir, entry.Name())
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > pinMaxBytes {
			return nil, ErrInvalid
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(io.LimitReader(f, pinMaxBytes+1))
		_ = f.Close()
		if err != nil || len(raw) > pinMaxBytes {
			return nil, ErrInvalid
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		var p pinRecord
		if dec.Decode(&p) != nil || !jsonEOF(dec) || p.RepoID != repoID || p.Gen == 0 || p.RequestID+".json" != entry.Name() || p.StartedUTC.IsZero() || !p.ExpiresAt.After(p.StartedUTC) || p.OwnerPID <= 0 || p.Commit != "" && !commitRE.MatchString(p.Commit) {
			return nil, ErrInvalid
		}
		out[entry.Name()] = p
	}
	return out, nil
}

// reapExpired removes only expired pins whose exact owner process is proven
// absent. Live processes, clock anomalies and unknown process state stay pinned.
func reapExpired(dir string, pins map[string]pinRecord, now time.Time) error {
	for name, p := range pins {
		if now.Before(p.ExpiresAt) || now.Add(60*time.Second).Before(p.StartedUTC) {
			continue
		}
		start, err := processStart(p.OwnerPID)
		if err == nil && start == p.OwnerStart {
			continue // an over-deadline live reader must never lose object protection
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			continue // unknown is not dead
		}
		if err == nil && start != p.OwnerStart {
			// PID reuse proves the original process is gone.
			_ = start
		} else if err != nil {
			// /proc/<pid>/stat can wrap ENOENT in PathError.
			var pe *os.PathError
			if !errors.As(err, &pe) || !errors.Is(pe.Err, os.ErrNotExist) {
				continue
			}
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		delete(pins, name)
	}
	return nil
}

func acquirePin(ctx context.Context, registry *Registry, repoID, commit string, now time.Time) (*pinLease, snapshot, error) {
	root, ok := registry.root(repoID)
	if !ok || commit != "" && !commitRE.MatchString(commit) {
		return nil, snapshot{}, ErrNotFound
	}
	var lease *pinLease
	var snap snapshot
	err := lockedRepo(ctx, root, pinsLock(root), func() error {
		if err := os.MkdirAll(pinsDir(root), 0700); err != nil {
			return err
		}
		pins, err := readPins(pinsDir(root), repoID)
		if err != nil {
			return err
		}
		if err := reapExpired(pinsDir(root), pins, now); err != nil {
			return err
		}
		if len(pins) >= maxTotalPins {
			return ErrLimit
		}
		active := 0
		for _, p := range pins {
			start, err := processStart(p.OwnerPID)
			gone := err == nil && start != p.OwnerStart || errors.Is(err, os.ErrNotExist)
			if !gone {
				active++ // live or unknown: conservative cross-process admission
			}
		}
		if active >= maxActivePins {
			return ErrLimit
		}
		snap, err = registry.loadSnapshot(repoID)
		if err != nil {
			return err
		}
		gen := snap.Published.Gen
		if commit != "" {
			var found bool
			gen, found = snap.Closed[commit]
			if !found {
				return ErrNotFound
			}
		}
		rec, err := newPinRecord(repoID, gen, commit, now)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(rec)
		if err != nil {
			return err
		}
		if err := atomicWrite(filepath.Join(pinsDir(root), rec.RequestID+".json"), raw, 0600); err != nil {
			return err
		}
		lease = &pinLease{root: root, rec: rec}
		return nil
	})
	if err != nil {
		return nil, snapshot{}, err
	}
	return lease, snap, nil
}

func (p *pinLease) release(ctx context.Context) error {
	if p == nil {
		return nil
	}
	return lockedRepo(ctx, p.root, pinsLock(p.root), func() error {
		path := filepath.Join(pinsDir(p.root), p.rec.RequestID+".json")
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	})
}
