#!/usr/bin/env python3
import os, subprocess, sys, tempfile, shutil

ROOT = "/home/is3/dw-kb-phase1"
GO = "/usr/bin/go"

KNIVES = [
    ("K-B2R-SKIP", "internal/kbpoc/generation.go",
     '\t\tif rule != "" {\n\t\t\tif e = gen.Stats.countRejection(rule); e != nil {\n\t\t\t\treturn e\n\t\t\t}\n\t\t\tcontinue\n\t\t}\n',
     '\t\tif rule != "" {\n\t\t\treturn ErrAdmission\n\t\t}\n',
     "TestKB009RejectionSkipClosedLabels", "KB009_REJECTION_ABORTED_WHOLE_GEN"),
    ("K-B2R-GUARD", "internal/kbpoc/generation.go",
     '\tif e := b.poisonGuard(s, state, &gen); e != nil {\n\t\treturn e\n\t}\n',
     '',
     "TestKB009GuardRejectRatioFirstGen", "KB009_RATIO_GUARD_NOT_TRIPPED"),
    ("K-B2R-SYSFAIL", "internal/kbpoc/metadata.go",
     'func (g *AdmissionGate) classifyMeta(s Snapshot, e TreeEntry) (string, error) {\n\tif g == nil || s != g.snapshot || g.tree[e.Path] != e {\n\t\treturn "", ErrAdmission\n\t}\n',
     'func (g *AdmissionGate) classifyMeta(s Snapshot, e TreeEntry) (string, error) {\n\tif g == nil || s != g.snapshot || g.tree[e.Path] != e {\n\t\treturn "KBK_META", nil\n\t}\n',
     "TestKB009StructuralFailureAbortsWholeGen", "KB009_STRUCTURAL_FAILURE_NOT_ABORT"),
    ("K-B2R-ROOT", "internal/kbpoc/local_git.go",
     '\tif !withinTrustedRoot(sandbox) {\n\t\treturn ErrSource\n\t}\n',
     '',
     "TestKB010TrustedRootWhitelist", "KB010_OUT_OF_WHITELIST_ACCEPTED"),
    ("K-B2R-0700", "internal/kbpoc/local_git.go",
     '\t\tif q == sandbox {\n\t\t\tif st.Mode().Perm() != 0700 {\n\t\t\t\treturn ErrSource\n\t\t\t}\n\t\t\tbreak\n\t\t}\n',
     '\t\tif q == sandbox {\n\t\t\tbreak\n\t\t}\n',
     "TestKB010Non0700Rejected", "KB010_NON_0700_ACCEPTED"),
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
print("ALL_KNIVES_OK" if ok else "KNIVES_FAILED", flush=True)
sys.exit(0 if ok else 1)
