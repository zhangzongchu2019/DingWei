"""B3 driver typed image input criteria (S-FEISHU-IMAGE-SLICE1).

Covers: versioned logical digest (pure text unchanged), same-delivery image
swap refusal, codex localImage / claude base64 image blocks from the private
cache only, read-time integrity, frame budget, read lease protecting an
in-flight native read from cleanup, near-expiry no-new-commit, honest failure
placeholders, and the control-command guard for media deliveries.
"""
import base64
import hashlib
import json
import os
import stat
import struct
import sys
import tempfile
import threading
import time
import unittest
import zlib
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

from sessionhelper.feishu_media import (
    FeishuMediaCache, logical_body_hash, failure_placeholder, sha256_hex,
    MEDIA_FAILURE_PLACEHOLDERS, NEAR_EXPIRY_GUARD, ABSOLUTE_TTL,
)
from sessionhelper.codexDriver import CodexProtocolDriver
from sessionhelper.claudeDriver import ClaudeProtocolDriver
from sessionhelper.contract import DeliveryReceipt
from sessionhelper.driver_adapter import DriverAdapter

try:
    from _home_isolation import HomeIsolation
except ImportError:
    from tests._home_isolation import HomeIsolation

_HOME = HomeIsolation()


def setUpModule():
    _HOME.start()


def tearDownModule():
    _HOME.finish()


def make_png(width=16, height=16):
    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF)
    raw = b"".join(b"\x00" + b"\x80\x40\x20" * width for _ in range(height))
    return (b"\x89PNG\r\n\x1a\n"
            + chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(raw))
            + chunk(b"IEND", b""))


SUCCESS_BODY = "[飞书图片1，PNG，16×16，随本条输入提供]"


def seed_cache(tmp, png=None, age=0.0, terminal_age=None):
    png = png if png is not None else make_png()
    cache = FeishuMediaCache(str(tmp))
    asset_sha = sha256_hex(png)
    manifest = json.dumps({"v": 1, "asset_sha": asset_sha, "size": len(png)}, sort_keys=True)
    manifest_sha = sha256_hex(manifest.encode())
    now = time.time()
    cache.write(asset_sha, png, {
        "delivery_id": "dw-dlv_" + "a" * 32, "asset_sha": asset_sha,
        "manifest_sha": manifest_sha, "size": len(png), "media_type": "image/png",
        "width": 16, "height": 16, "created_at": now - age,
    })
    if terminal_age is not None:
        cache.mark_terminal(asset_sha, now - terminal_age)
    descriptor = {
        "manifest_json": manifest, "manifest_sha": manifest_sha,
        "asset_id": asset_sha, "asset_sha": asset_sha, "media_type": "image/png",
        "width": 16, "height": 16, "size": len(png),
    }
    return cache, asset_sha, descriptor, png


class LogicalDigestTest(unittest.TestCase):
    def test_pure_text_digest_unchanged(self):
        body = "普通文字消息"
        want = hashlib.sha256(body.encode("utf-8")).hexdigest()
        self.assertEqual(logical_body_hash(body, None), want)
        self.assertEqual(logical_body_hash(body, []), want)

    def test_media_digest_versioned_order_and_manifest(self):
        a = {"sha256": "a" * 64, "media_type": "image/png", "manifest_sha": "m" * 64}
        b = {"sha256": "b" * 64, "media_type": "image/png", "manifest_sha": "m" * 64}
        h1 = logical_body_hash(SUCCESS_BODY, [a, b])
        h2 = logical_body_hash(SUCCESS_BODY, [b, a])
        h3 = logical_body_hash(SUCCESS_BODY, [a, dict(b, manifest_sha="n" * 64)])
        self.assertNotEqual(h1, h2)
        self.assertNotEqual(h1, h3)
        self.assertEqual(h1, logical_body_hash(SUCCESS_BODY, [a, b]))
        self.assertNotEqual(h1, logical_body_hash(SUCCESS_BODY, None))

    def test_failure_placeholder_replaces_success_claim(self):
        for reason, text in MEDIA_FAILURE_PLACEHOLDERS.items():
            self.assertEqual(failure_placeholder(SUCCESS_BODY, reason), text)
        self.assertEqual(failure_placeholder(SUCCESS_BODY, "bogus"),
                         MEDIA_FAILURE_PLACEHOLDERS["fetch_failed"])
        self.assertEqual(failure_placeholder("前文 " + SUCCESS_BODY + " 后文", "expired"),
                         "前文 " + MEDIA_FAILURE_PLACEHOLDERS["expired"] + " 后文")


class CacheLeaseTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="b3-lease-", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)

    def test_lease_protects_expired_asset_until_release(self):
        cache, asset_id, _, png = seed_cache(self.tmp.name, age=ABSOLUTE_TTL + 10)
        now = time.time()
        self.assertTrue(cache.acquire_lease(asset_id, now))
        self.assertTrue(cache.lease_active(asset_id, now))
        self.assertEqual(cache.cleanup(now), 0)
        self.assertTrue(cache.asset_path(asset_id).exists())
        cache.release_lease(asset_id)
        self.assertFalse(cache.lease_active(asset_id, now))
        cache.cleanup(now)
        self.assertFalse(cache.asset_path(asset_id).exists())

    def test_remaining_lifetime_and_resolve(self):
        cache, asset_id, desc, png = seed_cache(self.tmp.name)
        now = time.time()
        self.assertGreater(cache.remaining_lifetime(asset_id, now), ABSOLUTE_TTL - 5)
        cache.mark_terminal(asset_id, now - 23 * 3600)
        self.assertLess(cache.remaining_lifetime(asset_id, now), 2 * 3600)
        rec = cache.resolve(asset_id)
        self.assertEqual(rec["sha256"], desc["asset_sha"])
        self.assertEqual(rec["manifest_sha"], desc["manifest_sha"])
        self.assertEqual(Path(rec["path"]).read_bytes(), png)
        self.assertIsNone(cache.resolve("not-an-opaque-id"))
        self.assertIsNone(cache.resolve("f" * 64))


class FakeCodexRpc:
    def __init__(self, workdir):
        self.calls = []
        self.turns = 0
        self.workdir = workdir

    def healthy(self):
        return True

    def request(self, method, params, timeout=30):
        self.calls.append((method, json.loads(json.dumps(params))))
        if method == "turn/start":
            self.turns += 1
            return {"turn": {"id": f"turn{self.turns}", "status": "inProgress"}}
        if method == "thread/turns/list":
            return {"data": []}
        if method in ("thread/read", "thread/resume"):
            return {"thread": {"id": "bound", "cwd": self.workdir,
                               "status": {"type": "idle"}, "canAcceptDirectInput": True}}
        return {}


class CodexTypedInputTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="b3-codex-", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)
        self.cache, self.asset_id, self.desc, self.png = seed_cache(self.tmp.name)
        self.driver = CodexProtocolDriver(workdir=self.tmp.name,
                                          store_path=str(Path(self.tmp.name) / "ledger.db"))
        self.driver._initialized = True
        self.driver._thread_id = self.driver._session_id = "bound"
        self.rpc = FakeCodexRpc(self.tmp.name)
        self.driver._rpc = self.rpc
        self.did = "dw-dlv_" + "a" * 32

    def media(self):
        return [self.cache.resolve(self.asset_id)]

    def turn_params(self):
        return [p for m, p in self.rpc.calls if m == "turn/start"]

    def test_local_image_input_ordered_after_text(self):
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        self.assertIn(receipt.state, ("processing", "accepted"))
        params = self.turn_params()
        self.assertEqual(len(params), 1)
        items = params[0]["input"]
        self.assertEqual(len(items), 2)
        self.assertEqual(items[0], {"type": "text", "text": SUCCESS_BODY})
        self.assertEqual(items[1]["type"], "localImage")
        self.assertEqual(items[1]["path"], os.path.realpath(str(self.cache.asset_path(self.asset_id))))
        self.assertEqual(params[0]["clientUserMessageId"], self.did)

    def test_path_escape_refused_before_submission(self):
        outside = Path(self.tmp.name) / "outside.img"
        outside.write_bytes(self.png)
        link = self.cache.root / "escape.img"
        link.symlink_to(outside)
        rec = dict(self.cache.resolve(self.asset_id), path=str(link))
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=[rec])
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_path_invalid", receipt.detail)
        self.assertEqual(self.turn_params(), [])

    def test_read_sha_mismatch_refused(self):
        rec = dict(self.cache.resolve(self.asset_id), sha256="0" * 64)
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=[rec])
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_integrity_mismatch", receipt.detail)
        self.assertEqual(self.turn_params(), [])

    def test_same_delivery_image_swap_refused_no_second_turn(self):
        self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        other_png = make_png(24, 24)
        cache2, asset2, desc2, _ = seed_cache(Path(self.tmp.name) / "second", other_png)
        swapped = [cache2.resolve(asset2)]
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=swapped)
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_swap_rejected", receipt.detail)
        self.assertEqual(self.rpc.turns, 1)

    def test_text_then_media_upgrade_refused(self):
        self.driver.deliver(self.did, SUCCESS_BODY)
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_swap_rejected", receipt.detail)
        self.assertEqual(self.rpc.turns, 1)

    def test_failed_media_attempt_then_placeholder_text_redelivery_proceeds(self):
        rec = dict(self.cache.resolve(self.asset_id), sha256="0" * 64)
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=[rec])
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_integrity_mismatch", receipt.detail)
        placeholder = failure_placeholder(SUCCESS_BODY, "integrity")
        receipt2 = self.driver.deliver(self.did, placeholder)
        self.assertNotIn("media_swap_rejected", receipt2.detail)
        self.assertIn(receipt2.state, ("processing", "accepted", "unknown"))
        self.assertEqual(self.rpc.turns, 1)

    def test_unknown_redelivery_never_second_turn(self):
        self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        self.driver._store.upsert("bound", self.did, "", logical_body_hash(SUCCESS_BODY, self.media()),
                                  "unknown", "model_admission_unknown: dispatch pending")
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        self.assertIn(receipt.state, ("failed", "unknown"))
        self.assertEqual(self.rpc.turns, 1)

    def test_pure_text_store_hash_unchanged(self):
        self.driver.deliver("dw-dlv_" + "b" * 32, "普通文字")
        row = self.driver._store.get("bound", "dw-dlv_" + "b" * 32)
        self.assertEqual(row.body_hash, hashlib.sha256("普通文字".encode("utf-8")).hexdigest())


class FakeClaudeStdin:
    def __init__(self, driver):
        self.driver = driver
        self.frames = []

    def write(self, data):
        self.frames.append(json.loads(data))
        with self.driver._active_lock:
            active = self.driver._active
        if active is not None:
            active.accepted.set()

    def flush(self):
        pass


class FakeClaudeProc:
    def __init__(self, driver):
        self.stdin = FakeClaudeStdin(driver)
        self.stdout = None
        self.stderr = None

    def poll(self):
        return None


class ClaudeTypedInputTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="b3-claude-", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)
        self.cache, self.asset_id, self.desc, self.png = seed_cache(self.tmp.name)
        self.driver = ClaudeProtocolDriver(store_path=str(Path(self.tmp.name) / "ledger.db"),
                                           cwd=self.tmp.name)
        self.driver._proc = FakeClaudeProc(self.driver)
        self._reader_stop = threading.Event()
        self.addCleanup(self._reader_stop.set)
        self.driver._reader_thread = threading.Thread(
            target=self._reader_stop.wait, args=(60,), daemon=True)
        self.driver._reader_thread.start()
        self.did = "dw-dlv_" + "c" * 32

    def media(self):
        return [self.cache.resolve(self.asset_id)]

    def frames(self):
        return self.driver._proc.stdin.frames

    def test_image_block_ordered_after_text(self):
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        self.assertEqual(receipt.state, "accepted")
        frames = self.frames()
        self.assertEqual(len(frames), 1)
        content = frames[0]["message"]["content"]
        self.assertEqual(len(content), 2)
        self.assertEqual(content[0], {"type": "text", "text": SUCCESS_BODY})
        self.assertEqual(content[1]["type"], "image")
        source = content[1]["source"]
        self.assertEqual(source["type"], "base64")
        self.assertEqual(source["media_type"], "image/png")
        self.assertEqual(base64.b64decode(source["data"]), self.png)

    def test_read_sha_mismatch_no_frame(self):
        rec = dict(self.cache.resolve(self.asset_id), sha256="0" * 64)
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=[rec])
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_integrity_mismatch", receipt.detail)
        self.assertEqual(self.frames(), [])

    def test_frame_budget_exceeded_no_turn(self):
        with patch("sessionhelper.claudeDriver.CLAUDE_FRAME_BUDGET", 10):
            receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        self.assertEqual(receipt.state, "failed")
        self.assertIn("frame_budget_exceeded", receipt.detail)
        self.assertEqual(self.frames(), [])
        self.assertIsNone(self.driver._active)

    def test_path_escape_refused(self):
        outside = Path(self.tmp.name) / "outside.img"
        outside.write_bytes(self.png)
        link = self.cache.root / "escape.img"
        link.symlink_to(outside)
        rec = dict(self.cache.resolve(self.asset_id), path=str(link))
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=[rec])
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_path_invalid", receipt.detail)
        self.assertEqual(self.frames(), [])

    def test_same_delivery_image_swap_refused(self):
        self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        other_png = make_png(24, 24)
        cache2, asset2, _, _ = seed_cache(Path(self.tmp.name) / "second", other_png)
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=[cache2.resolve(asset2)])
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_swap_rejected", receipt.detail)
        self.assertEqual(len(self.frames()), 1)

    def test_text_then_media_upgrade_refused(self):
        self.driver.deliver(self.did, SUCCESS_BODY)
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=self.media())
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_swap_rejected", receipt.detail)
        self.assertEqual(len(self.frames()), 1)

    def test_failed_media_attempt_then_placeholder_text_redelivery_proceeds(self):
        rec = dict(self.cache.resolve(self.asset_id), sha256="0" * 64)
        receipt = self.driver.deliver(self.did, SUCCESS_BODY, media=[rec])
        self.assertEqual(receipt.state, "failed")
        self.assertIn("media_integrity_mismatch", receipt.detail)
        placeholder = failure_placeholder(SUCCESS_BODY, "integrity")
        receipt2 = self.driver.deliver(self.did, placeholder)
        self.assertNotIn("media_swap_rejected", receipt2.detail)
        self.assertEqual(receipt2.state, "accepted")
        self.assertEqual(len(self.frames()), 1)
        self.assertEqual(self.frames()[0]["message"]["content"],
                         [{"type": "text", "text": placeholder}])


class AdapterMediaTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="b3-adapter-", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)
        self.cache, self.asset_id, self.desc, self.png = seed_cache(self.tmp.name)
        self.fake = SimpleNamespace(feishu_image_input_ok=True, calls=[])

        def deliver(envelope_id, body, *, media=None):
            self.fake.calls.append((envelope_id, body, media))
            return DeliveryReceipt(envelope_id, "accepted", "fake", "turn=t1")

        self.fake.deliver = deliver
        self.fake.deliver_control = lambda envelope_id, body: self.fake.calls.append(
            ("control", envelope_id, body))
        self.fake.health = lambda: True
        self.adapter = DriverAdapter(
            SimpleNamespace(busy_buffer_max=5, turn_terminal_timeout_seconds=1),
            driver=self.fake)
        self.adapter._which = "codex"
        self.adapter.feishu_media_cache = self.cache
        self.notices = []
        self.adapter.on_FAKE0_0000000 = lambda did, desc, reason: self.notices.append((did, reason))

    def command(self, body=SUCCESS_BODY, media=True, delivery_id=None):
        meta = {"delivery_id": delivery_id or "dw-dlv_" + "d" * 32, "source_kind": "agent"}
        if media:
            meta["feishu_media"] = self.desc
        env = {"body": body, "meta": meta}
        return self.adapter._commands.enqueue(env).command

    def test_prepare_resolves_and_leases(self):
        rec = self.cache.resolve(self.asset_id)
        self.adapter.feishu_media_resolver = lambda cmd, drv: (rec, "")
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        self.assertEqual(cmd._resolved_media, [rec])
        self.assertTrue(self.cache.lease_active(self.asset_id, time.time()))
        self.assertEqual(cmd.text, SUCCESS_BODY)
        self.assertEqual(self.notices, [])

    def test_prepare_failure_rewrites_and_reports(self):
        self.adapter.feishu_media_resolver = lambda cmd, drv: (None, "expired")
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        self.assertIsNone(cmd._resolved_media)
        self.assertEqual(cmd.text, MEDIA_FAILURE_PLACEHOLDERS["expired"])
        self.assertEqual(self.notices, [(cmd.delivery_id, "expired")])
        self.assertFalse(self.cache.lease_active(self.asset_id, time.time()))

    def test_terminal_releases_lease(self):
        rec = self.cache.resolve(self.asset_id)
        self.adapter.feishu_media_resolver = lambda cmd, drv: (rec, "")
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        self.adapter._commands.start_next()
        self.adapter._finish_settled_command(cmd, "completed")
        self.assertFalse(self.cache.lease_active(self.asset_id, time.time()))

    def test_claude_branch_passes_media(self):
        self.adapter._which = "claude"
        rec = self.cache.resolve(self.asset_id)
        self.adapter.feishu_media_resolver = lambda cmd, drv: (rec, "")
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        receipt = self.adapter._bounded_deliver(cmd)
        self.assertEqual(receipt.state, "accepted")
        self.assertEqual(len(self.fake.calls), 1)
        envelope_id, body, media = self.fake.calls[0]
        self.assertEqual(envelope_id, cmd.delivery_id)
        self.assertEqual(body, SUCCESS_BODY)
        self.assertEqual(media, [rec])

    def test_control_guard_media_never_control(self):
        routed = []
        self.adapter._deliver_regular_command = lambda cmd: routed.append(("regular", cmd.delivery_id))
        self.adapter._deliver_control_command = lambda cmd: routed.append(("control", cmd.delivery_id))
        media_cmd = self.command(body="/compact")
        self.adapter._deliver_command(media_cmd)
        self.assertEqual(routed, [("regular", media_cmd.delivery_id)])
        routed.clear()
        plain_cmd = self.command(body="/compact", media=False, delivery_id="dw-dlv_" + "c" * 32)
        self.adapter._deliver_command(plain_cmd)
        self.assertEqual(routed, [("control", plain_cmd.delivery_id)])

    def test_delayed_native_read_survives_cleanup(self):
        cache, asset_id, desc, png = seed_cache(Path(self.tmp.name) / "late", age=ABSOLUTE_TTL + 10)
        self.adapter.feishu_media_cache = cache
        rec = cache.resolve(asset_id)
        self.adapter.feishu_media_resolver = lambda cmd, drv: (rec, "")
        cmd = self.command()
        cmd.media = desc
        self.adapter._prepare_media(cmd)
        self.assertTrue(cache.lease_active(asset_id, time.time()))
        started = threading.Event()
        read_back = []

        def model_read():
            started.set()
            time.sleep(0.25)
            try:
                read_back.append(Path(rec["path"]).read_bytes())
            except Exception as exc:
                read_back.append(exc)

        worker = threading.Thread(target=model_read, daemon=True)
        worker.start()
        self.assertTrue(started.wait(1))
        time.sleep(0.05)
        self.assertEqual(cache.cleanup(time.time()), 0)
        worker.join(2)
        self.assertEqual(read_back, [png])
        self.adapter._release_media_lease(cmd)
        cache.cleanup(time.time())
        self.assertFalse(Path(rec["path"]).exists())


class DispatchResolverTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="b3-resolver-", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)
        self.cache, self.asset_id, self.desc, self.png = seed_cache(self.tmp.name)
        from sessionhelper.app import SessionHelper
        self.resolve = SessionHelper._resolve_feishu_media_for_dispatch
        self.stub = SimpleNamespace(feishu_media_cache=self.cache)
        self.driver = SimpleNamespace(feishu_image_input_ok=True)

    def call(self, desc=None, driver=None):
        cmd = SimpleNamespace(media=desc if desc is not None else self.desc)
        return self.resolve(self.stub, cmd, driver if driver is not None else self.driver)

    def test_fresh_asset_resolves(self):
        rec, reason = self.call()
        self.assertEqual(reason, "")
        self.assertEqual(rec["sha256"], self.desc["asset_sha"])

    def test_unsupported_driver(self):
        rec, reason = self.call(driver=SimpleNamespace(feishu_image_input_ok=False))
        self.assertIsNone(rec)
        self.assertEqual(reason, "unsupported")

    def test_missing_asset_fetch_failed(self):
        rec, reason = self.call(desc=dict(self.desc, asset_id="f" * 64))
        self.assertIsNone(rec)
        self.assertEqual(reason, "fetch_failed")

    def test_descriptor_integrity_mismatch(self):
        rec, reason = self.call(desc=dict(self.desc, asset_sha="0" * 64))
        self.assertIsNone(rec)
        self.assertEqual(reason, "integrity")

    def test_near_expiry_no_new_commit(self):
        cache, asset_id, desc, _ = seed_cache(Path(self.tmp.name) / "old",
                                              age=ABSOLUTE_TTL - NEAR_EXPIRY_GUARD + 30)
        self.stub.feishu_media_cache = cache
        rec, reason = self.call(desc=desc)
        self.assertIsNone(rec)
        self.assertEqual(reason, "expired")


FAKE_CODEX_B3 = """
import json, os, sys, time
TRACE = os.environ["FAKE_CODEX_TRACE"]
PARAMS = os.environ["FAKE_CODEX_PARAMS"]
DELAY = float(os.environ.get("FAKE_CODEX_IMAGE_DELAY", "0"))
READLOG = os.environ.get("FAKE_CODEX_READLOG", "")
for line in sys.stdin:
    try:
        msg = json.loads(line)
    except Exception:
        continue
    rid = msg.get("id")
    method = msg.get("method", "")
    with open(TRACE, "a") as trace:
        trace.write(method + "\\n")
    if rid is None:
        continue
    if method == "initialize":
        out = {"id": rid, "result": {"serverInfo": {"name": "fake", "version": "0"}}}
    elif method == "thread/start":
        out = {"id": rid, "result": {"thread": {"id": "th_fake"}}}
    elif method in ("thread/read", "thread/resume"):
        out = {"id": rid, "result": {"thread": {"id": "th_fake",
                "cwd": os.environ.get("SH_CLI_CWD", ""),
                "status": {"type": "idle"}, "canAcceptDirectInput": True}}}
    elif method == "turn/start":
        params = msg.get("params", {})
        with open(PARAMS, "a") as handle:
            handle.write(json.dumps(params) + "\\n")
        for item in params.get("input", []):
            if item.get("type") == "localImage":
                if DELAY:
                    time.sleep(DELAY)
                try:
                    with open(item["path"], "rb") as handle:
                        data = handle.read()
                    if READLOG:
                        with open(READLOG, "a") as handle:
                            handle.write(json.dumps({"ok": True, "size": len(data)}) + "\\n")
                except Exception as exc:
                    if READLOG:
                        with open(READLOG, "a") as handle:
                            handle.write(json.dumps({"ok": False, "error": type(exc).__name__}) + "\\n")
        out = {"id": rid, "result": {"turn": {"id": "turn_fake", "status": "inProgress"}}}
    else:
        out = {"id": rid, "result": {}}
    sys.stdout.write(json.dumps(out) + "\\n")
    sys.stdout.flush()
"""

BASE_ENV_B3 = {
    "SH_SESSION_NAME": "dev",
    "SH_OWNER": "zzc",
    "SH_KEY_ID": "FB-2642",
    "SH_SECRET": "secret",
    "SH_HUB_URL": "ws://127.0.0.1:1/ws",
}


class FullChainFakeCodexTest(unittest.TestCase):
    """Real DriverAdapter + real CodexProtocolDriver + fake app-server CLI."""

    _orig_rpc_init = None

    def mk_adapter(self, td, image_delay=0.0, terminal_timeout=5):
        from sessionhelper.config import load_config
        import sessionhelper.codexDriver as codex_mod
        fake = os.path.join(td, "fake_codex_b3.py")
        Path(fake).write_text(FAKE_CODEX_B3)
        os.chmod(fake, stat.S_IRUSR | stat.S_IXUSR)
        patcher = patch.dict(os.environ, {
            "SH_DRIVER": "codex",
            "SH_CODEX_BIN": sys.executable,
            "FAKE_CODEX_TRACE": os.path.join(td, "rpc-methods.log"),
            "FAKE_CODEX_PARAMS": os.path.join(td, "turn-params.jsonl"),
            "FAKE_CODEX_READLOG": os.path.join(td, "image-read.jsonl"),
            "FAKE_CODEX_IMAGE_DELAY": str(image_delay),
            "SH_CLI_CWD": td,
            "SH_TURN_TERMINAL_TIMEOUT_SECONDS": str(terminal_timeout),
        })
        patcher.start()
        self.addCleanup(patcher.stop)
        cfg = load_config(dict(BASE_ENV_B3, SH_MODE="driver", SH_CLI_CWD=td,
                               SH_TURN_TERMINAL_TIMEOUT_SECONDS=str(terminal_timeout)))
        adapter = DriverAdapter(cfg)
        codex_mod._CODEX_BIN = sys.executable
        adapter.driver._workdir = td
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
        return adapter

    @classmethod
    def _unpatch_cmd(cls):
        import sessionhelper.codexDriver as codex_mod
        if cls._orig_rpc_init is not None:
            codex_mod.StdioJsonRpc.__init__ = cls._orig_rpc_init
            cls._orig_rpc_init = None

    def wire_media(self, adapter, cache):
        from sessionhelper.app import SessionHelper
        stub = SimpleNamespace(feishu_media_cache=cache)
        adapter.feishu_media_cache = cache
        adapter.feishu_media_resolver = lambda cmd, drv: SessionHelper._resolve_feishu_media_for_dispatch(stub, cmd, drv)
        notices = []
        adapter.on_FAKE0_0000000 = lambda did, desc, reason: notices.append((did, reason))
        return notices

    def wait_params(self, td, count=1, timeout=15):
        path = Path(td) / "turn-params.jsonl"
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            if path.exists():
                lines = [json.loads(x) for x in path.read_text().splitlines() if x.strip()]
                if len(lines) >= count:
                    return lines
            time.sleep(0.05)
        self.fail(f"turn/start params not captured (count={count})")

    def test_full_chain_local_image_delivered(self):
        with tempfile.TemporaryDirectory(prefix="b3-chain-", dir="/tmp") as td:
            cache, asset_id, desc, png = seed_cache(td)
            adapter = self.mk_adapter(td)
            self.wire_media(adapter, cache)
            did = "dw-dlv_" + "e" * 32
            adapter.handle_delivery({"body": SUCCESS_BODY, "meta": {
                "delivery_id": did, "source_kind": "agent", "feishu_media": desc}})
            params = self.wait_params(td)[0]
            items = params["input"]
            self.assertEqual(len(items), 2)
            self.assertEqual(items[0], {"type": "text", "text": SUCCESS_BODY})
            self.assertEqual(items[1]["type"], "localImage")
            self.assertEqual(items[1]["path"], os.path.realpath(str(cache.asset_path(asset_id))))
            deadline = time.monotonic() + 8
            while time.monotonic() < deadline and cache.lease_active(asset_id, time.time()):
                time.sleep(0.05)
            self.assertFalse(cache.lease_active(asset_id, time.time()),
                             "terminal must release the read lease")

    def test_full_chain_delayed_read_survives_cleanup(self):
        with tempfile.TemporaryDirectory(prefix="b3-chain-late-", dir="/tmp") as td:
            cache, asset_id, desc, png = seed_cache(td)
            adapter = self.mk_adapter(td, image_delay=1.5, terminal_timeout=8)
            self.wire_media(adapter, cache)
            did = "dw-dlv_" + "f" * 32
            adapter.handle_delivery({"body": SUCCESS_BODY, "meta": {
                "delivery_id": did, "source_kind": "agent", "feishu_media": desc}})
            self.wait_params(td)
            meta_path = cache._meta_path(asset_id)
            record = json.loads(meta_path.read_text())
            record["created_at"] = time.time() - ABSOLUTE_TTL - 10
            meta_path.write_text(json.dumps(record, sort_keys=True))
            self.assertEqual(cache.cleanup(time.time()), 0)
            self.assertTrue(cache.asset_path(asset_id).exists())
            deadline = time.monotonic() + 6
            readlog = Path(td) / "image-read.jsonl"
            while time.monotonic() < deadline and not readlog.exists():
                time.sleep(0.05)
            self.assertTrue(readlog.exists(), "fake CLI never read the image")
            entry = json.loads(readlog.read_text().splitlines()[0])
            self.assertTrue(entry["ok"], f"mid-read cleanup deleted the file: {entry}")
            self.assertEqual(entry["size"], len(png))

    def test_full_chain_near_expiry_honest_placeholder(self):
        with tempfile.TemporaryDirectory(prefix="b3-chain-exp-", dir="/tmp") as td:
            cache, asset_id, desc, png = seed_cache(td, age=ABSOLUTE_TTL - NEAR_EXPIRY_GUARD + 30)
            adapter = self.mk_adapter(td)
            notices = self.wire_media(adapter, cache)
            did = "dw-dlv_" + "1" * 32
            adapter.handle_delivery({"body": SUCCESS_BODY, "meta": {
                "delivery_id": did, "source_kind": "agent", "feishu_media": desc}})
            params = self.wait_params(td)[0]
            items = params["input"]
            self.assertEqual(len(items), 1)
            self.assertEqual(items[0]["type"], "text")
            self.assertEqual(items[0]["text"], MEDIA_FAILURE_PLACEHOLDERS["expired"])
            self.assertNotIn("随本条输入提供", items[0]["text"])
            deadline = time.monotonic() + 5
            while time.monotonic() < deadline and not notices:
                time.sleep(0.05)
            self.assertEqual(notices, [(did, "expired")])

    def test_full_chain_redelivery_no_second_turn(self):
        with tempfile.TemporaryDirectory(prefix="b3-chain-dup-", dir="/tmp") as td:
            cache, asset_id, desc, png = seed_cache(td)
            adapter = self.mk_adapter(td)
            self.wire_media(adapter, cache)
            did = "dw-dlv_" + "2" * 32
            env = {"body": SUCCESS_BODY, "meta": {
                "delivery_id": did, "source_kind": "agent", "feishu_media": desc}}
            adapter.handle_delivery(env)
            self.wait_params(td)
            adapter.handle_delivery(dict(env))
            time.sleep(1.0)
            lines = (Path(td) / "turn-params.jsonl").read_text().splitlines()
            self.assertEqual(len(lines), 1, "duplicate delivery must not start a second turn")


if __name__ == "__main__":
    unittest.main()
