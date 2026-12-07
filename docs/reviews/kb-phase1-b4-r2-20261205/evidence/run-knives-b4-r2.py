#!/usr/bin/env python3
"""B4-R2 knives: original 8 (rerun, no regression) + 2 new registry knives
(F-KB-B4-01) + k31 independent probe mutant leg. Go overlay mutations only,
never modify the tested source tree. Each mutant RED on a NAMED business
assertion; baseline and restore GREEN."""
import json, pathlib, subprocess, tempfile, shutil

ROOT = pathlib.Path("/home/is3/dw-kb-phase1")
OUT = ROOT / "docs/reviews/kb-phase1-b4-r2-20261205/evidence"
GO = "/usr/bin/go"

KNIVES = [
    ("K-B4-NOCRED", "internal/datad", "internal/datad/kb_read.go",
     [("id.Role != RoleHubKBReader", "false")],
     "TestKBReadNonHubCredentialRejected", "非 hub-kb-reader 凭据 want 403"),
    ("K-B4-SERVICEACCOUNT", "internal/datad", "internal/datad/kb_read.go",
     [('principal == "" || serviceAccount', 'principal == ""')],
     "TestKBReadServiceAccountRejected", "ServiceAccount want 404 统一拒绝"),
    ("K-B4-ROLETRUST", "internal/datad", "internal/datad/kb_read.go",
     [("Role: \"\"", "Role: assertedRole")],
     "TestKBReadHubCredentialConveysPrincipal", "断言角色必须被置空不采信"),
    ("K-B4-SCOPED", "internal/datad", "internal/datad/server.go",
     [("if !s.kbScoped {", "if true {")],
     "TestKBScopedNonKBRoutesHidden", "KB-scoped 非 KB 面"),
    ("K-B4-UNIFIED", "internal/datad", "internal/datad/kb_read.go",
     [('"error": "NOT_FOUND_OR_HIDDEN"', '"error": "private_backend_detail"')],
     "TestKBReadUnifiedDeny", "ErrKBHidden want 404 统一拒绝"),
    ("K-B4-EMPTYSET", "internal/kbwire", "internal/kbwire/wire.go",
     [("\tif !anySuccess {\n\t\treturn nil, datad.ErrKBHidden\n\t}",
       "\tif !anySuccess {\n\t\treturn kbpoc.SearchPage{Hits: []kbpoc.SearchHit{}}, nil\n\t}")],
     "TestReadAdapterZeroGrantUnifiedDeny", "零授权主体须统一拒绝"),
    ("K-B4-NOSTORE", "internal/datad", "internal/datad/kb_read.go",
     [('func (s *Server) handleKBReadQuery(w http.ResponseWriter, r *http.Request, id Identity) {\n\tw.Header().Set("Cache-Control", "no-store")\n',
       'func (s *Server) handleKBReadQuery(w http.ResponseWriter, r *http.Request, id Identity) {\n')],
     "TestKBReadNoStore", "必须 no-store"),
    ("K-B4-METHOD", "internal/m8", "internal/m8/console_kb_read.go",
     [('func (h *Hub) HandleKBRead(w http.ResponseWriter, r *http.Request) {\n\tw.Header().Set("Cache-Control", "no-store")\n\tw.Header().Set("X-Content-Type-Options", "nosniff")\n\tif h.KBReader == nil {\n\t\tkbReadError(w, kbErrUnavailable)\n\t\treturn\n\t}\n\tif r.Method != http.MethodGet {',
       'func (h *Hub) HandleKBRead(w http.ResponseWriter, r *http.Request) {\n\tw.Header().Set("Cache-Control", "no-store")\n\tw.Header().Set("X-Content-Type-Options", "nosniff")\n\tif h.KBReader == nil {\n\t\tkbReadError(w, kbErrUnavailable)\n\t\treturn\n\t}\n\tif false {')],
     "TestKBReadMethodGuard", "want 405"),
    ("K-B4-DEFAULTOFF", "cmd/workpulse", "cmd/workpulse/console_routes.go",
     [("if prefixHub.KBReadConfigured() {", "if true {")],
     "TestKBRouteRegistrationSides", "KB_DEFAULT_OFF_ROUTE_REGISTERED"),
    ("K-B4-ROUTEAUTH", "cmd/workpulse", "cmd/workpulse/console_routes.go",
     [('\t\tmux.HandleFunc("GET /console/kb", prefixHub.RequireConsolePrincipal(prefixHub.HandleKBReadPage))\n\t\tmux.HandleFunc("GET /api/console/kb-read", prefixHub.RequireConsolePrincipal(prefixHub.HandleKBRead))\n\t\tmux.HandleFunc("GET /api/console/kb-fetch", prefixHub.RequireConsolePrincipal(prefixHub.HandleKBFetch))',
       '\t\tmux.HandleFunc("GET /console/kb", prefixHub.HandleKBReadPage)\n\t\tmux.HandleFunc("GET /api/console/kb-read", prefixHub.HandleKBRead)\n\t\tmux.HandleFunc("GET /api/console/kb-fetch", prefixHub.HandleKBFetch)')],
     "TestKBRouteRegistrationSides", "KB_ROUTE_AUTH_MISSING"),
]

def run_test(pkg, name, overlay=None, vet_off=False):
    home = tempfile.mkdtemp(prefix="qwkb4r2h.", dir="/tmp")
    tmp = tempfile.mkdtemp(prefix="qwkb4r2t.", dir="/tmp")
    env = {"PATH": "/usr/local/bin:/usr/bin:/bin", "HOME": home, "TMPDIR": tmp,
           "GOPATH": "/home/is3/go", "GOMODCACHE": "/home/is3/go/pkg/mod",
           "GOCACHE": "/home/is3/.cache/go-build", "GOTOOLCHAIN": "local",
           "GOFLAGS": "-mod=readonly", "GOPROXY": "off", "GOSUMDB": "off",
           "GOMAXPROCS": "2", "LANG": "C.UTF-8", "TZ": "UTC"}
    cmd = [GO, "test", "./" + pkg, "-run", "^" + name + "$", "-count=1", "-p=1", "-timeout", "5m"]
    if vet_off:
        cmd.insert(2, "-vet=off")
    if overlay:
        cmd.insert(2, "-overlay=" + str(overlay))
    p = subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True)
    shutil.rmtree(home, ignore_errors=True); shutil.rmtree(tmp, ignore_errors=True)
    return p.returncode, p.stdout + p.stderr

rows = []; ok = True
for label, pkg, rel, cuts, test, assertion in KNIVES:
    path = ROOT / rel; text = path.read_text(); mutated = text
    for old, new in cuts:
        assert text.count(old) == 1, (label, "anchor count", text.count(old))
        mutated = mutated.replace(old, new)
    with tempfile.TemporaryDirectory(prefix="qwkb4r2cut.") as tmp:
        tmp = pathlib.Path(tmp)
        replacement = tmp / pathlib.Path(rel).name; replacement.write_text(mutated)
        overlay = tmp / "overlay.json"; overlay.write_text(json.dumps({"Replace": {str(path): str(replacement)}}))
        phases = {}
        for phase, ov in [("baseline", None), ("mutant", overlay), ("restore", None)]:
            rc, log = run_test(pkg, test, ov)
            (OUT / (label + "-" + phase + ".log")).write_text(log)
            phases[phase] = (rc, log); print(f"{label} {phase} rc={rc}", flush=True)
        red_ok = phases["mutant"][0] != 0 and assertion in phases["mutant"][1] and ("--- FAIL: " + test) in phases["mutant"][1]
        row = {"id": label, "pkg": pkg, "test": test, "baseline": phases["baseline"][0],
               "mutant": phases["mutant"][0], "restore": phases["restore"][0], "assertion_red": red_ok}
        rows.append(row); print(json.dumps(row, ensure_ascii=False), flush=True)
        if not (row["baseline"] == 0 and row["mutant"] != 0 and row["restore"] == 0 and red_ok):
            ok = False

# k31 independent probe: baseline GREEN on fixed tree; mutant (unconditional registration) RED on K31 named assertion.
probe_src = OUT / "default_routes_k31_test.go.txt"
routes = ROOT / "cmd/workpulse/console_routes.go"
mutated = routes.read_text().replace("if prefixHub.KBReadConfigured() {", "if true {")
with tempfile.TemporaryDirectory(prefix="qwkb4r2probe.") as tmp:
    tmp = pathlib.Path(tmp)
    probe_go = tmp / "default_routes_k31_test.go"; probe_go.write_text(probe_src.read_text())
    repl = tmp / "console_routes.go"; repl.write_text(mutated)
    base_ov = tmp / "base.json"; base_ov.write_text(json.dumps({"Replace": {str(ROOT / "cmd/workpulse/default_routes_k31_test.go"): str(probe_go)}}))
    mut_ov = tmp / "mut.json"; mut_ov.write_text(json.dumps({"Replace": {str(ROOT / "cmd/workpulse/default_routes_k31_test.go"): str(probe_go), str(routes): str(repl)}}))
    phases = {}
    for phase, ov in [("baseline", base_ov), ("mutant", mut_ov), ("restore", base_ov)]:
        rc, log = run_test("cmd/workpulse", "TestK31B4DefaultOffDoesNotRegisterKBRoutes", ov, vet_off=True)
        (OUT / ("K31-PROBE-" + phase + ".log")).write_text(log)
        phases[phase] = (rc, log); print(f"K31-PROBE {phase} rc={rc}", flush=True)
    red_ok = phases["mutant"][0] != 0 and "K31_B4_DEFAULT_OFF_ROUTE_REGISTERED" in phases["mutant"][1]
    row = {"id": "K31-PROBE", "pkg": "cmd/workpulse", "test": "TestK31B4DefaultOffDoesNotRegisterKBRoutes",
           "baseline": phases["baseline"][0], "mutant": phases["mutant"][0], "restore": phases["restore"][0], "assertion_red": red_ok}
    rows.append(row); print(json.dumps(row, ensure_ascii=False), flush=True)
    if not (row["baseline"] == 0 and row["mutant"] != 0 and row["restore"] == 0 and red_ok):
        ok = False

(OUT / "KNIVES-RESULT.json").write_text(json.dumps(rows, indent=2, ensure_ascii=False) + "\n")
print("ALL_B4_R2_KNIVES_OK" if ok else "B4_R2_KNIVES_FAILED", flush=True)
