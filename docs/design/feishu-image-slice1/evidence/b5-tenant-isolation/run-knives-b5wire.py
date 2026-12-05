#!/usr/bin/env python3
"""B5 wire-leak root-fix knives: K-FIX-CAP (fixture capability), K-FIX-WIRE
(manifest_json back on the wire), K-FIX-OPT (helper unconditional digest check).
Each must red on its business assertion; restore green. Readings verbatim."""
import os, subprocess, sys, tempfile

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../../../.."))
GO = "/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go"
PY = "/tmp/qwen-defguide-venv/bin/python3"
RUNNER = os.path.join(ROOT, "docs/design/feishu-image-slice1/evidence/b5-tenant-isolation/bisect-fullchain.py")
TEST = "internal/m8/feishu_inbound_image_test.go"
TRANS = "internal/m8/feishu_media_transport.go"
INB = "internal/m8/feishu_inbound_image.go"
HELP = "tools/sessionhelper/sessionhelper/feishu_media.py"

KNIVES = [
 ("K-FIX-CAP", [(TEST, "\tclient.feishuImageInputV1 = true\n", "")],
  "go", "IMAGE_PLACEHOLDER_NOT_ROUTED"),
 ("K-FIX-WIRE", [
   (TRANS, "type feishuMediaDescriptor struct {\n\tManifestSHA  string",
    "type feishuMediaDescriptor struct {\n\tManifestJSON string\n\tManifestSHA  string"),
   (TRANS, '\tenv.Meta[feishuMediaDescriptorKey] = map[string]any{\n\t\t"manifest_sha":  desc.ManifestSHA,',
    '\tenv.Meta[feishuMediaDescriptorKey] = map[string]any{\n\t\t"manifest_json": desc.ManifestJSON,\n\t\t"manifest_sha":  desc.ManifestSHA,'),
   (INB, "\tdesc := &feishuMediaDescriptor{\n\t\tManifestSHA: cur.ManifestSHA, AssetID: cur.AssetSHA,",
    "\tdesc := &feishuMediaDescriptor{\n\t\tManifestJSON: cur.ManifestJSON, ManifestSHA: cur.ManifestSHA, AssetID: cur.AssetSHA,")],
  "go", "IMAGE_RESOURCE_KEY_OR_FILE_ID_LEAKED_TO_ENVELOPE"),
 ("K-FIX-ASSETID", [
   (INB, "ManifestSHA: cur.ManifestSHA, AssetID: cur.AssetSHA,",
    "ManifestSHA: cur.ManifestSHA, AssetID: cur.FileID,"),
   (TRANS, "binding.ManifestSHA != manifestSHA || binding.AssetSHA != assetID || !binding.Expires.After(now)",
    "binding.ManifestSHA != manifestSHA || binding.FileID != assetID || !binding.Expires.After(now)")],
  "go", "IMAGE_RESOURCE_KEY_OR_FILE_ID_LEAKED_TO_ENVELOPE"),
 ("K-FIX-OPT", [(HELP, "        if manifest_json and sha256_hex(manifest_json.encode(\"utf-8\")) != manifest_sha:",
    "        if sha256_hex(manifest_json.encode(\"utf-8\")) != manifest_sha:")],
  "helper", "test_wire_descriptor_without_manifest_json"),
]

def go_run():
    gh = tempfile.mkdtemp(prefix="qwgh.")
    gt = tempfile.mkdtemp(prefix="qwkn.", dir="/tmp")
    env = {"PATH": "/tmp/qwen-defguide-venv/bin:" + os.path.dirname(GO) + ":/usr/local/bin:/usr/bin:/bin",
           "HOME": gh, "GOPATH": "/home/is3/go", "GOTOOLCHAIN": "local", "GOPROXY": "off",
           "GOSUMDB": "off", "GOFLAGS": "-mod=readonly", "GOMODCACHE": "/home/is3/go/pkg/mod",
           "GOCACHE": "/home/is3/.cache/go-build", "TMPDIR": gt,
           "PGTEST_BIN": "/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh",
           "HUB_TEST_PG_STRICT": "1", "HUB_TEST_PG_SKIP_OK": "0"}
    p = subprocess.run([GO, "test", "./internal/m8/", "-run",
                        "TestFeishuImageSlice1HappyPathOnceAndReplaySilent",
                        "-count=1", "-p=1", "-timeout=15m"],
                       cwd=ROOT, env=env, capture_output=True, text=True, timeout=1200)
    return p.returncode, p.stdout + p.stderr

def helper_run():
    td = tempfile.mkdtemp(prefix="qwkn.", dir="/tmp")
    env = {"PATH": "/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin",
           "HOME": "/tmp/qw-home-b5", "TMPDIR": td, "BISECT_PROFILE": "codex"}
    p = subprocess.run([PY, RUNNER, "test_feishu_media"], cwd=ROOT, env=env,
                       capture_output=True, text=True, timeout=900)
    return p.returncode, p.stdout + p.stderr

def main():
    allok = True
    for name, edits, kind, sig in KNIVES:
        paths = [p for p, _, _ in edits]
        snapshots = {p: open(os.path.join(ROOT, p), "rb").read() for p in paths}
        def restore():
            for p, data in snapshots.items():
                open(os.path.join(ROOT, p), "wb").write(data)
        applied = True
        for path, old, new in edits:
            full = os.path.join(ROOT, path)
            src = open(full, encoding="utf-8").read()
            if src.count(old) != 1:
                print(f"=== {name}: ANCHOR COUNT {src.count(old)} in {path} (want 1) - FAIL ===", flush=True)
                allok = False
                applied = False
                break
            open(full, "w", encoding="utf-8").write(src.replace(old, new, 1))
        if not applied:
            restore()
            continue
        try:
            rc_red, log_red = go_run() if kind == "go" else helper_run()
        finally:
            restore()
        rc_green, log_green = go_run() if kind == "go" else helper_run()
        ok = rc_red != 0 and sig in log_red and rc_green == 0
        print(f"=== {name} red_rc={rc_red} sig_present={sig in log_red} green_rc={rc_green} => {'OK' if ok else 'FAIL'} ===", flush=True)
        for l in [l for l in log_red.splitlines() if sig in l or l.startswith(("FAIL:", "--- FAIL", "FAILED", "ERROR:"))][:6]:
            print("  RED " + l, flush=True)
        for l in log_green.splitlines()[-3:]:
            print("  GREEN " + l, flush=True)
        allok = allok and ok
    print("ALL_KNIVES_OK" if allok else "KNIVES_FAILED", flush=True)
    sys.exit(0 if allok else 1)

if __name__ == "__main__":
    main()
