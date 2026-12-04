#!/usr/bin/env python3
import os, subprocess, sys, tempfile, shutil

ROOT = "/tmp/qw-kb-b2r2-knives"
GO = "/usr/bin/go"

KNIVES = [
    ("K-B2R2-SWALLOW", "internal/kbpoc/collector.go",
     '\t\tif e := c.RebuildRef(ctx, ref, tip); e != nil {\n\t\t\tc.failures[ref]++\n\t\t\tc.failedTip[ref] = tip\n\t\t\tsyncErr = errors.Join(syncErr, closedSyncError(ref, e))\n',
     '\t\tif e := c.RebuildRef(ctx, ref, tip); e != nil {\n\t\t\tc.failures[ref]++\n\t\t\tc.failedTip[ref] = tip\n',
     "TestKB009PeriodicGuardAlertOnce", "KB009_PERIODIC_ALERT_NOT_EXACTLY_ONCE"),
    ("K-B2R2-MISSING", "internal/kbpoc/collector.go",
     '\t\t\tif c.seen[ref] != "" {\n\t\t\t\tsyncErr = errors.Join(syncErr, fmt.Errorf("%w:ref_missing:%s", ErrSource, ref))\n',
     '\t\t\tif c.seen[ref] != "" {\n',
     "TestMissingRefNoOverwrite", "KB009_MISSING_REF_ALERT_MISSING"),
    ("K-B2R2-RAW", "internal/kbpoc/collector.go",
     '\tdefault:\n\t\tclosed = ErrSource\n\t}\n',
     '\tdefault:\n\t\tclosed = e\n\t}\n',
     "TestSyncFailureClosedLabels", "KB009_SYNC_ALERT_LEAKS_RAW"),
]

def run_test(name):
    home = tempfile.mkdtemp(prefix="qwkbh.", dir="/tmp")
    tmp = tempfile.mkdtemp(prefix="qwkbt.", dir="/tmp")
    env = {
        "PATH": "/usr/local/bin:/usr/bin:/bin", "HOME": home, "TMPDIR": tmp,
        "GOPATH": "/home/is3/go", "GOMODCACHE": "/home/is3/go/pkg/mod",
        "GOCACHE": "/home/is3/.cache/go-build", "GOTOOLCHAIN": "local",
        "GOFLAGS": "-mod=readonly", "GOPROXY": "off", "GOSUMDB": "off",
        "GOMAXPROCS": "2", "LANG": "C.UTF-8", "TZ": "UTC",
    }
    p = subprocess.run([GO, "test", "./internal/kbpoc", "-run", name, "-count=1", "-p=1", "-timeout", "5m"],
                       cwd=ROOT, env=env, capture_output=True, text=True)
    shutil.rmtree(home, ignore_errors=True)
    shutil.rmtree(tmp, ignore_errors=True)
    return p.returncode, p.stdout + p.stderr

ok = True
for name, rel, old, new, test, want in KNIVES:
    path = os.path.join(ROOT, rel)
    with open(path, "rb") as f:
        snapshot = f.read()
    text = snapshot.decode()
    assert text.count(old) == 1, (name, text.count(old))
    print(f"=== {name} apply -> expect RED ({want}) ===", flush=True)
    with open(path, "w") as f:
        f.write(text.replace(old, new))
    rc, out = run_test(test)
    print(out, flush=True)
    red_ok = rc != 0 and want in out
    print(f"{name} RED rc={rc} assertion_hit={want in out}", flush=True)
    with open(path, "wb") as f:
        f.write(snapshot)
    print(f"=== {name} restore -> expect GREEN ===", flush=True)
    rc2, out2 = run_test(test)
    print(out2, flush=True)
    print(f"{name} RESTORE rc={rc2}", flush=True)
    if not red_ok or rc2 != 0:
        ok = False
print("ALL_B2R2_KNIVES_OK" if ok else "B2R2_KNIVES_FAILED", flush=True)
sys.exit(0 if ok else 1)
