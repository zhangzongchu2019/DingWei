"""B3 real-CLI codex vision probe through the product helper driver path.

Path under test: DriverAdapter.handle_delivery -> _prepare_media (lease) ->
CodexProtocolDriver.deliver(media=...) -> real `codex app-server --stdio`
localImage input. Agent text is collected from the adapter's own structured
event queue (next_session_event), turn params from the product on_turn_start
hook. No product code is modified. Credentials: own seat QWEN_API_KEY read
from own app-server /proc environ, never printed or written to evidence.
"""
import hashlib
import json
import os
import shutil
import sys
import time
from pathlib import Path
from types import SimpleNamespace

REPO = Path(os.environ.get("PROBE_REPO", "/home/is3/dw-imgslice1"))
sys.path.insert(0, str(REPO / "tools" / "sessionhelper"))

ROOT = Path(os.environ["PROBE_ROOT"])
BIN = os.environ["PROBE_CODEX_BIN"]
KEY_PID = os.environ["PROBE_KEY_PID"]
IMGDIR = Path(os.environ["PROBE_IMGDIR"])
N = int(os.environ.get("PROBE_N", "3"))


def own_key():
    for entry in open(f"/proc/{KEY_PID}/environ", "rb").read().split(b"\0"):
        if entry.startswith(b"QWEN_API_KEY="):
            return entry.split(b"=", 1)[1].decode()
    raise SystemExit("no own key")


KEY = own_key()
HOME = ROOT / "home"
WORK = ROOT / "work"
TMP = ROOT / "tmp"
for directory in (HOME, WORK, TMP):
    directory.mkdir(parents=True, exist_ok=True)
shutil.copyfile(os.environ["PROBE_CODEX_CONFIG"], HOME / "config.toml")

os.environ.update({
    "HOME": str(HOME), "CODEX_HOME": str(HOME), "QWEN_API_KEY": KEY,
    "TMPDIR": str(TMP), "SH_SESSION_NAME": f"b3probe-{os.getpid()}",
    "OPENAI_LOG": "error", "PYTHONUTF8": "1",
    "SH_DRIVER": "codex", "SH_CODEX_BIN": BIN,
})

from sessionhelper.config import load_config
from sessionhelper.driver_adapter import DriverAdapter
from sessionhelper.feishu_media import FeishuMediaCache, sha256_hex
from sessionhelper.app import SessionHelper

BASE = {"SH_SESSION_NAME": "b3probe", "SH_OWNER": "zzc", "SH_KEY_ID": "FB-2642",
        "SH_SECRET": "secret", "SH_HUB_URL": "ws://127.0.0.1:1/ws"}


def seed(cache_root, png, did):
    cache = FeishuMediaCache(str(cache_root))
    asset_sha = sha256_hex(png)
    manifest = json.dumps({"v": 1, "asset_sha": asset_sha, "size": len(png)}, sort_keys=True)
    manifest_sha = sha256_hex(manifest.encode())
    cache.write(asset_sha, png, {
        "delivery_id": did, "asset_sha": asset_sha, "manifest_sha": manifest_sha,
        "size": len(png), "media_type": "image/png", "width": 640, "height": 200,
        "created_at": time.time(),
    })
    descriptor = {"manifest_json": manifest, "manifest_sha": manifest_sha,
                  "asset_id": asset_sha, "asset_sha": asset_sha,
                  "media_type": "image/png", "width": 640, "height": 200,
                  "size": len(png)}
    return cache, asset_sha, descriptor


def run_case(idx, marker, png_path, with_image):
    case_dir = ROOT / f"case{idx}"
    case_dir.mkdir(parents=True, exist_ok=True)
    did = "dw-dlv_" + hashlib.sha256(f"b3probe-{idx}-{marker}".encode()).hexdigest()[:32]
    out = {"idx": idx, "marker": marker, "with_image": with_image, "delivery_id": did}
    cache = asset_id = None
    if with_image:
        png = Path(png_path).read_bytes()
        out["image_sha256"] = sha256_hex(png)
        out["image"] = str(png_path)
        cache, asset_id, descriptor = seed(case_dir / "cache", png, did)
    cfg = load_config(dict(BASE, SH_MODE="driver", SH_CLI_CWD=str(case_dir),
                           SH_TURN_TERMINAL_TIMEOUT_SECONDS="240"))
    adapter = DriverAdapter(cfg)
    adapter.driver._workdir = str(case_dir)
    adapter.driver._transport_mode = "direct"
    adapter.driver._manage_daemon = False
    notices = []
    if with_image:
        stub = SimpleNamespace(feishu_media_cache=cache)
        adapter.feishu_media_cache = cache
        adapter.feishu_media_resolver = (
            lambda cmd, drv: SessionHelper._resolve_feishu_media_for_dispatch(stub, cmd, drv))
        adapter.on_media_failure = lambda d, ds, reason: notices.append((d, reason))
    try:
        adapter.start()
        turns = []
        orig_writing = adapter.driver._turn_start_writing
        def recording_writing(params):
            turns.append(params)
            return orig_writing(params)
        adapter.driver._turn_start_writing = recording_writing
        if with_image:
            body = ("[飞书图片1，PNG，640×200，随本条输入提供] Read the marker string "
                    "printed in the attached image. Output only that exact marker "
                    "string, nothing else.")
            meta = {"delivery_id": did, "source_kind": "agent", "feishu_media": descriptor}
        else:
            body = ("Read the marker string printed in the attached image. Output only "
                    "that exact marker string. If there is no image attached, output "
                    "only NOIMAGE.")
            meta = {"delivery_id": did, "source_kind": "agent"}
        adapter.handle_delivery({"body": body, "meta": meta})
        texts = []
        deadline = time.time() + 240
        state, detail = "timeout", ""
        while time.time() < deadline:
            raw = adapter.next_session_event(timeout=0.5)
            if raw:
                event = json.loads(raw)
                if event.get("kind") == "assistant_text":
                    texts.append(event.get("text", ""))
            row = adapter.driver._store.get_by_envelope(did)
            if row is not None and row.state in ("done", "failed"):
                state, detail = row.state, row.detail or ""
                break
        drain_end = time.time() + 2
        while time.time() < drain_end:
            raw = adapter.next_session_event(timeout=0.2)
            if raw:
                event = json.loads(raw)
                if event.get("kind") == "assistant_text":
                    texts.append(event.get("text", ""))
        joined = "".join(texts)
        out["receipt_state"] = state
        out["receipt_detail"] = detail[:200]
        out["agent_texts"] = texts
        out["hit"] = (marker in joined) if with_image else ("NOIMAGE" in joined and marker not in joined)
        out["turn_input_types"] = [[item.get("type") for item in turn.get("input", [])] for turn in turns]
        out["media_failure_notices"] = notices
        if with_image:
            lease_deadline = time.time() + 15
            while time.time() < lease_deadline and cache.lease_active(asset_id, time.time()):
                time.sleep(0.1)
            out["lease_released"] = not cache.lease_active(asset_id, time.time())
    except Exception as exc:
        out["error"] = repr(exc)
        out["hit"] = False
    finally:
        try:
            adapter._lane_stop.set()
            adapter.driver.stop()
        except Exception:
            pass
    return out


def main():
    manifest = json.loads((IMGDIR / "manifest.json").read_text())
    runs = []
    for idx in range(N):
        entry = manifest["markers"][idx]
        runs.append(run_case(idx, entry["marker"], entry["path"], True))
    negative = manifest["negative"]
    runs.append(run_case(N, negative["marker"], None, False))
    hits = sum(1 for run in runs if run["with_image"] and run.get("hit"))
    result = {"driver": "codex", "path": "DriverAdapter->CodexProtocolDriver->real app-server",
              "bin": BIN, "runs": runs, "hits": hits, "n": N,
              "negative_hit": runs[-1].get("hit", False)}
    out_path = ROOT / "codex-driver-result.json"
    out_path.write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n")
    print(json.dumps({"hits": hits, "n": N, "negative_hit": result["negative_hit"],
                      "states": [run.get("receipt_state") for run in runs]}))
    if hits != N or not result["negative_hit"]:
        sys.exit(1)


if __name__ == "__main__":
    main()
