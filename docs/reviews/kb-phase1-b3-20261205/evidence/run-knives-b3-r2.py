#!/usr/bin/env python3
"""B3-R2 knives (9): Go overlay mutations, never modify the tested source tree. Outputs r2-prefixed."""
import json, os, pathlib, subprocess, tempfile, shutil

ROOT = pathlib.Path("/home/is3/dw-kb-phase1")
OUT = ROOT / "docs/reviews/kb-phase1-b3-20261205/evidence"
GO = "/usr/bin/go"

KNIVES = [
    ("K-B3-SERVICE", "internal/kbpoc/access_np.go",
     [("id.ServiceAccount || ", "")],
     "TestNPServiceAccountRejected", "NP service account identity must be rejected even with grants"),
    ("K-B3-RECHECK", "internal/kbpoc/access_np.go",
     [("\t\tagain, e := ids.AuthenticatedNPIdentity(ctx)\n\t\tif e != nil || again != id {\n\t\t\treturn Access{}, ErrHidden\n\t\t}\n", "")],
     "TestNPIdentityRevokedMidResolution", "NP mid-resolution identity revocation not rejected"),
    ("K-B3-FILEMODE", "internal/kbpoc/access_np.go",
     [("info.Mode().Perm() != 0600 || ", "")],
     "TestFileOwnerGrantsLooseModeRejected", "NP owner file with group/other permission bits must be rejected"),
    ("K-B3-STRICT0600", "internal/kbpoc/access_np.go",
     [("info.Mode().Perm() != 0600", "info.Mode().Perm()&0077 != 0")],
     "TestFileOwnerGrantsStrictMode", "must fail closed (strict 0600)"),
    ("K-B3-ZEROFAIL", "internal/kbpoc/access_np.go",
     [("\t\treturn nil, doc.Revision, nil\n",
       "\t\tall := []Grant{}\n\t\tfor _, other := range doc.Principals {\n\t\t\tfor _, item := range other.Grants {\n\t\t\t\tall = append(all, Grant{item.OwnerKey, item.Domain, item.Visibility})\n\t\t\t}\n\t\t}\n\t\treturn all, doc.Revision, nil\n")],
     "TestNPUnknownPrincipalZeroGrants", "NP unknown principal must default to zero grants"),
    ("K-B3-SELECTOR", "internal/kbpoc/provider.go",
     [("if permitted(a, entry.meta) {", "if permitted(a, entry.meta) || !permitted(a, entry.meta) {")],
     "TestNPMatrixRolesAndFilterFirst", "NP filter-first violated"),
    ("K-B3-UNIFORM", "internal/kbpoc/provider.go",
     [('errors.New("NOT_FOUND_OR_HIDDEN")', 'errors.New("private_backend_detail")')],
     "TestNPUniformDenyNoSideChannel", "nonuniform hidden/notfound error"),
    ("K-B3-BINDING", "internal/kbpoc/provider.go",
     [("return s.Kind == kind && s.Binding == accessFingerprint(a) && s.Generation == p.catalog.generation && s.Scope == p.scope()",
       "return s.Kind == kind")],
     "TestNPCrossPrincipalCursorRejected", "NP cursor must be bound to its principal"),
    ("K-B3-FRESH", "internal/kbpoc/access_np.go",
     [("func NewNPResolveAccess(enterprise string, ids NPPrincipalSource, owners OwnerGrantSource) ResolveAccess {\n\treturn func(ctx context.Context) (Access, error) {",
       "func NewNPResolveAccess(enterprise string, ids NPPrincipalSource, owners OwnerGrantSource) ResolveAccess {\n\tvar npCache *Access\n\treturn func(ctx context.Context) (Access, error) {\n\t\tif npCache != nil {\n\t\t\treturn *npCache, nil\n\t\t}"),
      ("\t\treturn out, nil\n\t}\n}", "\t\tnpCache = &out\n\t\treturn out, nil\n\t}\n}")],
     "TestNPRevocationInvalidatesCursorAndFetch", "NP revoked principal must not continue old cursor"),
]

def run_test(name, overlay=None):
    home = tempfile.mkdtemp(prefix="qwkb3h.", dir="/tmp")
    tmp = tempfile.mkdtemp(prefix="qwkb3t.", dir="/tmp")
    env = {
        "PATH": "/usr/local/bin:/usr/bin:/bin", "HOME": home, "TMPDIR": tmp,
        "GOPATH": "/home/is3/go", "GOMODCACHE": "/home/is3/go/pkg/mod",
        "GOCACHE": "/home/is3/.cache/go-build", "GOTOOLCHAIN": "local",
        "GOFLAGS": "-mod=readonly", "GOPROXY": "off", "GOSUMDB": "off",
        "GOMAXPROCS": "2", "LANG": "C.UTF-8", "TZ": "UTC",
    }
    cmd = [GO, "test", "./internal/kbpoc", "-run", "^" + name + "$", "-count=1", "-p=1", "-timeout", "5m"]
    if overlay:
        cmd.insert(2, "-overlay=" + str(overlay))
    p = subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True)
    shutil.rmtree(home, ignore_errors=True)
    shutil.rmtree(tmp, ignore_errors=True)
    return p.returncode, p.stdout + p.stderr

rows = []
ok = True
for label, rel, cuts, test, assertion in KNIVES:
    path = ROOT / rel
    text = path.read_text()
    mutated = text
    for old, new in cuts:
        assert text.count(old) == 1, (label, "anchor count", text.count(old))
        mutated = mutated.replace(old, new)
    with tempfile.TemporaryDirectory(prefix="qwkb3cut.") as tmp:
        tmp = pathlib.Path(tmp)
        replacement = tmp / pathlib.Path(rel).name
        replacement.write_text(mutated)
        overlay = tmp / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(path): str(replacement)}}))
        phases = {}
        for phase, ov in [("baseline", None), ("mutant", overlay), ("restore", None)]:
            rc, log = run_test(test, ov)
            (OUT / (label + "-r2-" + phase + ".log")).write_text(log)
            phases[phase] = (rc, log)
            print(f"{label} {phase} rc={rc}", flush=True)
        red_ok = phases["mutant"][0] != 0 and assertion in phases["mutant"][1] and ("--- FAIL: " + test) in phases["mutant"][1]
        row = {"id": label, "test": test, "baseline": phases["baseline"][0], "mutant": phases["mutant"][0],
               "restore": phases["restore"][0], "assertion_red": red_ok}
        rows.append(row)
        print(json.dumps(row), flush=True)
        if not (row["baseline"] == 0 and row["mutant"] != 0 and row["restore"] == 0 and red_ok):
            ok = False
(OUT / "KNIVES-RESULT-r2.json").write_text(json.dumps(rows, indent=2) + "\n")
print("ALL_B3R2_KNIVES_OK" if ok else "B3R2_KNIVES_FAILED", flush=True)
raise SystemExit(0 if ok else 1)
