"""B4 full-chain fake-API integration (S-FEISHU-IMAGE-SLICE1).

Chain under test: fake Hub WS chunk responses -> FeishuMediaClient.fetch ->
private cache -> DriverAdapter (resolver wired as app.py does) -> real
CodexProtocolDriver -> fake app-server CLI localImage input. Also covers
replay-once (tombstone refuses refetch, duplicate envelope no second turn)
and tampered/revoked chunk refusal -> honest failure placeholder.

Hub-side chain (event -> orchestrator -> binding -> dispatch descriptor,
replay silent, revoked target refused) is covered by the Go PG-strict tests
TestFeishuImageSlice1* and TestFeishuMediaChunk*; unknown-no-redelivery and
near-expiry placeholder by tests.test_feishu_media_input (B3).
"""
import asyncio
import hashlib
import json
import os
import stat
import sys
import tempfile
import time
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

from sessionhelper.feishu_media import (
    FeishuMediaCache, FeishuMediaClient, sha256_hex, CHUNK_BYTES,
    MEDIA_FAILURE_PLACEHOLDERS,
)
from sessionhelper.driver_adapter import DriverAdapter
from tests.test_feishu_media import FakeWS, Book, make_png_noise
from tests.test_feishu_media_input import FAKE_CODEX_B3, BASE_ENV_B3, SUCCESS_BODY

try:
    from _home_isolation import HomeIsolation
except ImportError:
    from tests._home_isolation import HomeIsolation

_HOME = HomeIsolation()


def setUpModule():
    _HOME.start()


def tearDownModule():
    _HOME.finish()


def descriptor_for(png, width, height, delivery_id):
    sha = sha256_hex(png)
    manifest = json.dumps({"v": 1, "asset_sha": sha, "size": len(png)}, sort_keys=True)
    return {
        "manifest_json": manifest, "manifest_sha": sha256_hex(manifest.encode()),
        "asset_id": sha, "asset_sha": sha, "media_type": "image/png",
        "width": width, "height": height, "size": len(png),
    }


class FullChainImageTest(unittest.TestCase):
    _orig_rpc_init = None

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="b4-chain-", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)
        self.td = self.tmp.name
        self.png = make_png_noise(128, 128)
        self.did = "dw-dlv_" + hashlib.sha256(self._testMethodName.encode()).hexdigest()[:32]
        self.desc = descriptor_for(self.png, 128, 128, self.did)
        self.cache = FeishuMediaCache(str(Path(self.td) / "cache"))
        self.client = FeishuMediaClient(self.cache)

    def fetch(self, tamper=None):
        ws = FakeWS(self.client, self.png, self.did,
                    self.desc["manifest_sha"], self.desc["asset_id"],
                    tamper=dict(tamper or {}, width=128, height=128))
        path = asyncio.run(self.client.fetch(ws, Book(), self.desc, self.did))
        return path, ws

    def mk_adapter(self, terminal_timeout=5):
        from sessionhelper.config import load_config
        import sessionhelper.codexDriver as codex_mod
        fake = os.path.join(self.td, "fake_codex_b4.py")
        Path(fake).write_text(FAKE_CODEX_B3)
        os.chmod(fake, stat.S_IRUSR | stat.S_IXUSR)
        patcher = patch.dict(os.environ, {
            "SH_DRIVER": "codex",
            "SH_CODEX_BIN": sys.executable,
            "FAKE_CODEX_TRACE": os.path.join(self.td, "rpc-methods.log"),
            "FAKE_CODEX_PARAMS": os.path.join(self.td, "turn-params.jsonl"),
            "FAKE_CODEX_READLOG": os.path.join(self.td, "image-read.jsonl"),
            "FAKE_CODEX_IMAGE_DELAY": "0",
            "SH_CLI_CWD": self.td,
            "SH_TURN_TERMINAL_TIMEOUT_SECONDS": str(terminal_timeout),
        })
        patcher.start()
        self.addCleanup(patcher.stop)
        cfg = load_config(dict(BASE_ENV_B3, SH_MODE="driver", SH_CLI_CWD=self.td,
                               SH_TURN_TERMINAL_TIMEOUT_SECONDS=str(terminal_timeout)))
        adapter = DriverAdapter(cfg)
        codex_mod._CODEX_BIN = sys.executable
        adapter.driver._workdir = self.td
        adapter.driver._transport_mode = "direct"
        adapter.driver._manage_daemon = False
        cls = type(self)
        if cls._orig_rpc_init is None:
            cls._orig_rpc_init = codex_mod.StdioJsonRpc.__init__
        orig = cls._orig_rpc_init
        prefix = [sys.executable, fake]

        def patched(rpc_self, cmd, *, cwd, env=None):
            orig(rpc_self, prefix + cmd[1:], cwd=cwd, env=env)

        codex_mod.StdioJsonRpc.__init__ = patched
        self.addCleanup(self._unpatch_cmd)
        self._adapter = adapter
        self.addCleanup(self._stop_adapter)
        return adapter

    def _stop_adapter(self):
        adapter = getattr(self, "_adapter", None)
        if adapter is None:
            return
        try:
            adapter._lane_stop.set()
            adapter._bridge_wake.set()
            adapter.driver.stop()
            bridge = getattr(adapter, "_bridge_thread", None)
            if bridge is not None:
                bridge.join(2)
        except Exception:
            pass

    @classmethod
    def _unpatch_cmd(cls):
        import sessionhelper.codexDriver as codex_mod
        if cls._orig_rpc_init is not None:
            codex_mod.StdioJsonRpc.__init__ = cls._orig_rpc_init
            cls._orig_rpc_init = None

    def wire_media(self, adapter):
        from sessionhelper.app import SessionHelper
        stub = SimpleNamespace(feishu_media_cache=self.cache)
        adapter.feishu_media_cache = self.cache
        adapter.feishu_media_resolver = (
            lambda cmd, drv: SessionHelper._resolve_feishu_media_for_dispatch(stub, cmd, drv))
        notices = []
        adapter.on_FAKE0_0000000 = lambda did, desc, reason: notices.append((did, reason))
        return notices

    def envelope(self):
        return {"body": SUCCESS_BODY, "meta": {
            "delivery_id": self.did, "source_kind": "agent", "feishu_media": self.desc}}

    def wait_params(self, count=1, timeout=15):
        path = Path(self.td) / "turn-params.jsonl"
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            if path.exists():
                lines = [json.loads(x) for x in path.read_text().splitlines() if x.strip()]
                if len(lines) >= count:
                    return lines
            time.sleep(0.05)
        self.fail(f"turn/start params not captured (count={count})")

    def wait_lease_released(self, asset_id, timeout=10):
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline and self.cache.lease_active(asset_id, time.time()):
            time.sleep(0.05)
        self.assertFalse(self.cache.lease_active(asset_id, time.time()),
                         "terminal must release the read lease")

    def test_full_chain_fetch_cache_driver_local_image(self):
        path, ws = self.fetch()
        self.assertEqual(path.read_bytes(), self.png)
        self.assertTrue(self.cache.has_tombstone(self.did))
        expected_chunks = (len(self.png) + CHUNK_BYTES - 1) // CHUNK_BYTES
        self.assertGreater(expected_chunks, 1)
        self.assertEqual(len(ws.requests), expected_chunks)
        self.assertEqual(sorted(int(r["offset"]) for r in ws.requests),
                         list(range(0, len(self.png), CHUNK_BYTES)))
        self.assertTrue(all(r["type"] == "feishu_media_chunk_request" for r in ws.requests))
        adapter = self.mk_adapter()
        self.wire_media(adapter)
        adapter.handle_delivery(self.envelope())
        params = self.wait_params()[0]
        items = params["input"]
        self.assertEqual(len(items), 2)
        self.assertEqual(items[0], {"type": "text", "text": SUCCESS_BODY})
        self.assertEqual(items[1]["type"], "localImage")
        self.assertEqual(items[1]["path"],
                         os.path.realpath(str(self.cache.asset_path(self.desc["asset_id"]))))
        self.wait_lease_released(self.desc["asset_id"])

    def test_full_chain_replay_never_second_fetch_or_turn(self):
        self.fetch()
        adapter = self.mk_adapter()
        self.wire_media(adapter)
        adapter.handle_delivery(self.envelope())
        self.wait_params()
        with self.assertRaises(ValueError) as caught:
            asyncio.run(self.client.fetch(
                FakeWS(self.client, self.png, self.did,
                       self.desc["manifest_sha"], self.desc["asset_id"],
                       tamper={"width": 128, "height": 128}),
                Book(), self.desc, self.did))
        self.assertIn("tombstoned", str(caught.exception))
        adapter.handle_delivery(self.envelope())
        time.sleep(1.0)
        lines = (Path(self.td) / "turn-params.jsonl").read_text().splitlines()
        self.assertEqual(len(lines), 1, "replay must not start a second turn")

    def test_full_chain_tampered_chunk_refused_honest_placeholder(self):
        with self.assertRaises(ValueError) as caught:
            self.fetch(tamper={"manifest_sha": "0" * 64})
        self.assertIn("chunk_binding_mismatch", str(caught.exception))
        self.assertFalse(self.cache.asset_path(self.desc["asset_id"]).exists())
        adapter = self.mk_adapter()
        notices = self.wire_media(adapter)
        adapter.handle_delivery(self.envelope())
        params = self.wait_params()[0]
        items = params["input"]
        self.assertEqual(len(items), 1)
        self.assertEqual(items[0]["type"], "text")
        self.assertEqual(items[0]["text"], MEDIA_FAILURE_PLACEHOLDERS["fetch_failed"])
        self.assertNotIn("随本条输入提供", items[0]["text"])
        deadline = time.monotonic() + 5
        while time.monotonic() < deadline and not notices:
            time.sleep(0.05)
        self.assertEqual(notices, [(self.did, "fetch_failed")])


if __name__ == "__main__":
    unittest.main()
