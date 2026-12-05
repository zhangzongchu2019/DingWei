#!/usr/bin/env python3
"""B5 tenant-isolation knives: each removes one implementation point, must red on
that marker's business assertion, restore green. Readings pasted verbatim."""
import os, subprocess, sys, tempfile

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../../../.."))
GO = "/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go"
GH = tempfile.mkdtemp(prefix="qwknhome.")
GT = tempfile.mkdtemp(prefix="qwkn.")
BASEENV = {
    "PATH": os.path.dirname(GO) + ":/usr/local/bin:/usr/bin:/bin",
    "HOME": GH, "GOPATH": "/home/is3/go", "GOTOOLCHAIN": "local",
    "GOPROXY": "off", "GOSUMDB": "off", "GOFLAGS": "-mod=readonly",
    "GOMODCACHE": "/home/is3/go/pkg/mod", "GOCACHE": "/home/is3/.cache/go-build",
    "TMPDIR": GT,
}
PGENV = dict(BASEENV, PGTEST_BIN="/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh",
             HUB_TEST_PG_STRICT="1", HUB_TEST_PG_SKIP_OK="0")

FS = "internal/fileservice/feishu_media.go"
M8 = "internal/m8/feishu_inbound_image.go"
GATE = '\tproof, ok := feishuImageProof(msg)\n\tif !ok {\n\t\th.feishuImageDenyAudit("feishu_image_proof")\n\t\treturn reply(feishuImageRefuseIdentity)\n\t}'
READERR = '\tif e != nil {\n\t\th.denyAudit("tenant_or_missing")\n\t\thide(w)\n\t\treturn\n\t}'

KNIVES = [
 ("K-FS-PEP", FS,
  '\tif h.Repo == nil || h.Token == "" || !sameSecret(bearer(r), h.Token) {',
  '\tif h.Repo == nil {',
  "TestYizuFeishuMediaPEPBeforeResolve", "./internal/fileservice/", False),
 ("K-FS-DENY", FS, READERR,
  '\tif e != nil {\n\t\th.denyAudit("tenant_or_missing")\n\t\tw.WriteHeader(http.StatusOK)\n\t\tw.Write([]byte("[]"))\n\t\treturn\n\t}',
  "TestYizuFeishuMediaDenyNotEmptySet", "./internal/fileservice/", False),
 ("K-FS-EXIST", FS, READERR,
  '\tif e != nil {\n\t\th.denyAudit("tenant_or_missing")\n\t\tvar n int\n\t\tif h.Repo.db.QueryRowContext(r.Context(), `SELECT count(*) FROM feishu_private_media WHERE id=?`, q.Get("file_id")).Scan(&n) == nil && n > 0 {\n\t\t\thttp.Error(w, "forbidden", http.StatusForbidden)\n\t\t\treturn\n\t\t}\n\t\thide(w)\n\t\treturn\n\t}',
  "TestYizuFeishuMediaExistenceIndistinguishable", "./internal/fileservice/", False),
 ("K-FS-AUDIT", FS,
  '\tif e != nil {\n\t\th.denyAudit("tenant_or_missing")\n\t\thide(w)',
  '\tif e != nil {\n\t\thide(w)',
  "TestYizuFeishuMediaMinimalDenyAudit", "./internal/fileservice/", False),
 ("K-ID-PEP", M8, GATE,
  '\tproof, ok := feishuImageProof(msg)\n\tif !ok {\n\t\tproof = msg.FeishuAccount\n\t}',
  "TestYizuFeishuImageProofPEPBeforeResolve", "./internal/m8/", True),
 ("K-ID-DENY", M8, GATE,
  '\tproof, ok := feishuImageProof(msg)\n\tif !ok {\n\t\treturn model.PrefixDispatchResult{}, false, nil\n\t}',
  "TestYizuFeishuImageProofDenyNotEmptySet", "./internal/m8/", True),
 ("K-ID-EXIST", M8, GATE,
  '\tproof, ok := feishuImageProof(msg)\n\tif !ok {\n\t\th.feishuImageDenyAudit("feishu_image_proof")\n\t\tif bs := h.feishuMediaBindings(); bs != nil {\n\t\t\tif ex, _ := bs.MediaBindingByMessage(ctx, msg.BotChannelID, msg.FeishuMsgID, imageKey); ex != nil {\n\t\t\t\treturn reply(feishuImageRefuseIdentity + "（已存在）")\n\t\t\t}\n\t\t}\n\t\treturn reply(feishuImageRefuseIdentity)\n\t}',
  "TestYizuFeishuImageProofExistenceIndistinguishable", "./internal/m8/", True),
 ("K-ID-AUDIT", M8,
  '\tif !ok {\n\t\th.feishuImageDenyAudit("feishu_image_proof")\n\t\treturn reply(feishuImageRefuseIdentity)\n\t}',
  '\tif !ok {\n\t\treturn reply(feishuImageRefuseIdentity)\n\t}',
  "TestYizuFeishuImageProofMinimalDenyAudit", "./internal/m8/", True),
]

def run(test, pkg, pg):
    env = PGENV if pg else BASEENV
    p = subprocess.run([GO, "test", pkg, "-run", test, "-count=1", "-p=1", "-v"],
                       cwd=ROOT, env=env, capture_output=True, text=True, timeout=900)
    return p.returncode, p.stdout + p.stderr

def restore(path):
    subprocess.run(["git", "checkout", "--", path], cwd=ROOT, check=True)

def main():
    out = []
    allok = True
    for name, path, old, new, test, pkg, pg in KNIVES:
        full = os.path.join(ROOT, path)
        src = open(full, encoding="utf-8").read()
        cnt = src.count(old)
        if cnt != 1:
            out.append(f"=== {name}: MUTATION ANCHOR COUNT {cnt} (want 1) — SKIP/FAIL ===")
            allok = False
            continue
        open(full, "w", encoding="utf-8").write(src.replace(old, new, 1))
        try:
            rc_red, log_red = run(test, pkg, pg)
        finally:
            restore(path)
        rc_green, log_green = run(test, pkg, pg)
        red_ok = rc_red != 0
        green_ok = rc_green == 0
        allok = allok and red_ok and green_ok
        out.append(f"=== {name} | {test} | mutate rc={rc_red} (want non-zero) | restore rc={rc_green} (want 0) | {'OK' if red_ok and green_ok else 'BAD'} ===")
        out.append("--- RED (mutated) tail ---")
        out.append("\n".join(log_red.strip().splitlines()[-14:]))
        out.append("--- GREEN (restored) tail ---")
        out.append("\n".join(log_green.strip().splitlines()[-6:]))
        out.append("")
        print(f"{name}: red_rc={rc_red} green_rc={rc_green} {'OK' if red_ok and green_ok else 'BAD'}", flush=True)
    text = "\n".join(out)
    open(os.path.join(os.path.dirname(__file__), "knives.log"), "w", encoding="utf-8").write(text + "\n")
    print("ALL_KNIVES_OK" if allok else "SOME_KNIVES_BAD")
    return 0 if allok else 1

if __name__ == "__main__":
    sys.exit(main())
