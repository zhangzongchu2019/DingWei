#!/usr/bin/env python3
"""B3/B2 full-gate root-fix knives: remove one fix point, must red on the
corresponding business assertion (or the fixture's own AttributeError face),
restore green. Readings pasted verbatim."""
import os, subprocess, sys, tempfile

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "../../../../.."))
PY = "/tmp/qwen-defguide-venv/bin/python3"
RUNNER = os.path.join(ROOT, "docs/design/feishu-image-slice1/evidence/b5-tenant-isolation/bisect-fullchain.py")
APP = "tools/sessionhelper/sessionhelper/app.py"
CODEX = "tools/sessionhelper/sessionhelper/codexDriver.py"
CLAUDE = "tools/sessionhelper/sessionhelper/claudeDriver.py"
FACES = "tools/sessionhelper/tests/test_driver_failure_faces.py"

KNIVES = [
 ("K-FIX-DRAIN", APP,
  '            drain_media_notices = getattr(self, "_drain_feishu_media_failure_notices", None)\n            if drain_media_notices is not None:\n                await drain_media_notices(ws)\n',
  '            await self._drain_feishu_media_failure_notices(ws)\n',
  ["test_connection_claim_cancellation"], "False is not true"),
 ("K-FIX-RECV", APP,
  '            media_client = getattr(self, "feishu_media_client", None)\n            if media_client is not None and media_client.handle_response(env):\n',
  '            if self.feishu_media_client.handle_response(env):\n',
  ["test_connection_receive_quiescence"], "feishu_media_client"),
 ("K-FIX-CLEANUP", APP,
  '                        self.feishu_media_cleanup_loop() if getattr(self, "feishu_media_cache", None) is not None else asyncio.Event().wait(),\n',
  '                        self.feishu_media_cleanup_loop(),\n',
  ["test_ipc_socket_path_isolation"], "feishu_media_cleanup_loop"),
 ("K-FIX-SWAP-CODEX", CODEX,
  '            if media and existing is not None and existing.body_hash and existing.body_hash != body_hash:\n',
  '            if existing is not None and existing.body_hash and existing.body_hash != body_hash:\n',
  ["test_feishu_media_input"], "test_failed_media_attempt_then_placeholder_text_redelivery_proceeds"),
 ("K-FIX-SWAP-CLAUDE", CLAUDE,
  '        if media and existing is not None and existing.body_hash and existing.body_hash != body_hash:\n',
  '        if existing is not None and existing.body_hash and existing.body_hash != body_hash:\n',
  ["test_feishu_media_input"], "test_failed_media_attempt_then_placeholder_text_redelivery_proceeds"),
 ("K-FIX-RIG", FACES,
  '        self.addCleanup(rig.doCleanups)\n',
  '',
  ["test_driver_failure_faces", "test_feishu_image_fullchain"], "turn/start params not captured"),
]

def run(mods):
    td = tempfile.mkdtemp(prefix="qwkn.", dir="/tmp")
    env = {"PATH": "/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin",
           "HOME": "/tmp/qw-home-b5", "TMPDIR": td, "BISECT_PROFILE": "codex"}
    p = subprocess.run([PY, RUNNER] + mods, cwd=ROOT, env=env,
                       capture_output=True, text=True, timeout=900)
    return p.returncode, p.stdout + p.stderr

def restore(path):
    subprocess.run(["git", "checkout", "--", path], cwd=ROOT, check=True)

def main():
    allok = True
    for name, path, old, new, mods, sig in KNIVES:
        full = os.path.join(ROOT, path)
        src = open(full, encoding="utf-8").read()
        cnt = src.count(old)
        if cnt != 1:
            print(f"=== {name}: MUTATION ANCHOR COUNT {cnt} (want 1) - FAIL ===", flush=True)
            allok = False
            continue
        open(full, "w", encoding="utf-8").write(src.replace(old, new, 1))
        try:
            rc_red, log_red = run(mods)
        finally:
            restore(path)
        rc_green, log_green = run(mods)
        red_ok = rc_red != 0 and sig in log_red
        green_ok = rc_green == 0
        print(f"=== {name} mods={mods} red_rc={rc_red} sig_present={sig in log_red} green_rc={rc_green} => {'OK' if red_ok and green_ok else 'FAIL'} ===", flush=True)
        lines = [l for l in log_red.splitlines() if sig in l or l.startswith(("FAIL:", "ERROR:", "FAILED", "AssertionError"))]
        print("RED EXCERPT:", flush=True)
        for l in lines[:8]:
            print("  " + l, flush=True)
        print("GREEN TAIL:", flush=True)
        for l in log_green.splitlines()[-4:]:
            print("  " + l, flush=True)
        allok = allok and red_ok and green_ok
    print("ALL_KNIVES_OK" if allok else "KNIVES_FAILED", flush=True)
    sys.exit(0 if allok else 1)

if __name__ == "__main__":
    main()
