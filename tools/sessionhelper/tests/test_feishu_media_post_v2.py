"""S-FEISHU-IMAGE-SLICE2 B4: post v2 multi-part fetch, per-position honest
placeholders, dispatch-point resolution, deterministic frame-budget prefix
fit and the consolidated closed-set failure report. v1 single-image behavior
is pinned by test_feishu_media.py / test_feishu_media_input.py and unchanged.
"""
import asyncio
import base64
import json
import tempfile
import time
import unittest
from pathlib import Path
from types import SimpleNamespace

from sessionhelper.feishu_media import (
    FeishuMediaCache, FeishuMediaClient, sha256_hex, failure_placeholder_at,
    MEDIA_FAILURE_PLACEHOLDERS, CHUNK_BYTES, MAX_POST_PARTS,
)
from sessionhelper.driver_adapter import DriverAdapter
from sessionhelper.contract import DeliveryReceipt

try:
    from _home_isolation import HomeIsolation
except ImportError:
    from tests._home_isolation import HomeIsolation

try:
    from test_feishu_media import make_png
except ImportError:
    from tests.test_feishu_media import make_png

_HOME = HomeIsolation()


def setUpModule():
    _HOME.start()


def tearDownModule():
    _HOME.finish()


def post_body(positions, width=16, height=16):
    return "前文 " + " ".join(
        "[飞书图片%d，PNG，%d×%d，随本条输入提供]" % (pos, width, height) for pos in positions) + " 后文"


def descriptor_body(descriptor):
    return "前文 " + " ".join(
        "[飞书图片%d，PNG，%d×%d，随本条输入提供]" % (p["position"], p["width"], p["height"])
        for p in descriptor["parts"]) + " 后文"


def seed_post_cache(tmp, count=2, delivery_id=None):
    delivery_id = delivery_id or "dw-dlv_" + "f" * 32
    cache = FeishuMediaCache(str(tmp))
    manifest_sha = sha256_hex(b"post-v2-manifest")
    parts = []
    pngs = {}
    now = time.time()
    for pos in range(1, count + 1):
        png = make_png(16 + pos, 16 + pos)
        asset_sha = sha256_hex(png)
        cache.write(asset_sha, png, {
            "delivery_id": delivery_id, "asset_sha": asset_sha,
            "manifest_sha": manifest_sha, "size": len(png), "media_type": "image/png",
            "width": 16 + pos, "height": 16 + pos, "created_at": now,
        })
        parts.append({"position": pos, "asset_id": asset_sha, "asset_sha": asset_sha,
                      "media_type": "image/png", "width": 16 + pos, "height": 16 + pos,
                      "size": len(png), "expires_at": "2026-12-13T00:00:00Z"})
        pngs[asset_sha] = png
    descriptor = {"v": 2, "manifest_sha": manifest_sha, "parts": parts}
    return cache, descriptor, pngs, delivery_id


class FakePostWS:
    """Routes chunk requests by asset_id; per-asset tamper and refusal."""

    def __init__(self, client, pngs, delivery_id, manifest_sha, tamper=None, refuse=()):
        self.client = client
        self.pngs = pngs
        self.delivery_id = delivery_id
        self.manifest_sha = manifest_sha
        self.tamper = tamper or {}
        self.refuse = set(refuse)
        self.requests = []

    async def send(self, raw):
        env = json.loads(raw)
        meta = env["meta"]
        self.requests.append(meta)
        asset_id = str(meta["asset_id"])
        offset = int(meta["offset"])
        if asset_id in self.refuse:
            resp = {"ok": False, "error": "not_found", "delivery_id": self.delivery_id,
                    "manifest_sha": self.manifest_sha, "asset_id": asset_id, "offset": offset}
        else:
            png = self.pngs[asset_id]
            data = png[offset:offset + CHUNK_BYTES]
            resp = {"ok": True, "delivery_id": self.delivery_id, "manifest_sha": self.manifest_sha,
                    "asset_id": asset_id, "offset": offset,
                    "data": base64.b64encode(data).decode(), "size": len(png),
                    "asset_sha": sha256_hex(png), "media_type": "image/png",
                    "width": 16, "height": 16}
            resp.update(self.tamper.get(asset_id, {}))
        asyncio.get_running_loop().call_soon(
            self.client.handle_response,
            {"meta": dict(resp, type="feishu_media_chunk_response", request_id=meta["request_id"])})


class Book:
    key_id = "u_zzc"
    self_addr = "opus50ts#u_zzc"


class FetchPartsTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="qw-s2-fetch.", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)
        self.cache = FeishuMediaCache(self.tmp.name)
        self.client = FeishuMediaClient(self.cache)
        self.png1 = make_png(17, 17)
        self.png2 = make_png(18, 18)
        self.asset1 = sha256_hex(self.png1)
        self.asset2 = sha256_hex(self.png2)
        self.manifest_sha = sha256_hex(b"post-v2-manifest")
        self.delivery_id = "dw-dlv_" + "c" * 32
        self.descriptor = {"v": 2, "manifest_sha": self.manifest_sha, "parts": [
            {"position": 1, "asset_id": self.asset1, "asset_sha": self.asset1,
             "media_type": "image/png", "width": 17, "height": 17, "size": len(self.png1)},
            {"position": 2, "asset_id": self.asset2, "asset_sha": self.asset2,
             "media_type": "image/png", "width": 18, "height": 18, "size": len(self.png2)},
        ]}

    def ws(self, **kwargs):
        return FakePostWS(self.client, {self.asset1: self.png1, self.asset2: self.png2},
                          self.delivery_id, self.manifest_sha, **kwargs)

    def test_two_assets_cached_one_tombstone(self):
        ws = self.ws()
        results = asyncio.run(self.client.fetch_parts(ws, Book, self.descriptor, self.delivery_id))
        self.assertEqual([r["ok"] for r in results], [True, True])
        self.assertEqual(self.cache.asset_path(self.asset1).read_bytes(), self.png1)
        self.assertEqual(self.cache.asset_path(self.asset2).read_bytes(), self.png2)
        self.assertTrue(self.cache.has_tombstone(self.delivery_id))
        tomb = json.loads(self.cache.tombstone_path(self.delivery_id).read_text())
        self.assertEqual(tomb["asset_ids"], [self.asset1, self.asset2])

    def test_tombstone_blocks_refetch_v2_and_v1(self):
        asyncio.run(self.client.fetch_parts(self.ws(), Book, self.descriptor, self.delivery_id))
        with self.assertRaises(ValueError):
            asyncio.run(self.client.fetch_parts(self.ws(), Book, self.descriptor, self.delivery_id))
        v1 = {"manifest_sha": self.manifest_sha, "asset_id": self.asset1, "asset_sha": self.asset1,
              "media_type": "image/png", "width": 17, "height": 17, "size": len(self.png1)}
        with self.assertRaises(ValueError):
            asyncio.run(self.client.fetch(self.ws(), Book, v1, self.delivery_id))

    def test_part_failure_does_not_abort_other_parts(self):
        ws = self.ws(refuse=(self.asset1,))
        results = asyncio.run(self.client.fetch_parts(ws, Book, self.descriptor, self.delivery_id))
        self.assertEqual(results[0]["ok"], False)
        self.assertEqual(results[0]["reason"], "fetch_failed")
        self.assertEqual(results[1]["ok"], True)
        self.assertFalse(self.cache.asset_path(self.asset1).exists())
        self.assertEqual(self.cache.asset_path(self.asset2).read_bytes(), self.png2)
        self.assertTrue(self.cache.has_tombstone(self.delivery_id))

    def test_integrity_tamper_closed_reason(self):
        corrupted = b"\x00" + self.png2[1:]
        ws = self.ws(tamper={self.asset2: {"data": base64.b64encode(corrupted).decode()}})
        results = asyncio.run(self.client.fetch_parts(ws, Book, self.descriptor, self.delivery_id))
        self.assertEqual(results[0]["ok"], True)
        self.assertEqual(results[1]["ok"], False)
        self.assertEqual(results[1]["reason"], "integrity")

    def test_invalid_descriptors_refused(self):
        bad = [
            dict(self.descriptor, v=1),
            dict(self.descriptor, parts=[]),
            dict(self.descriptor, manifest_sha="xyz"),
            dict(self.descriptor, parts=self.descriptor["parts"] * 3),
            dict(self.descriptor, parts=[dict(self.descriptor["parts"][0], position=0)]),
            dict(self.descriptor, parts=[self.descriptor["parts"][0],
                                         dict(self.descriptor["parts"][1], position=1)]),
        ]
        for descriptor in bad:
            with self.assertRaises(ValueError):
                asyncio.run(self.client.fetch_parts(self.ws(), Book, descriptor, self.delivery_id))
        self.assertFalse(self.cache.has_tombstone(self.delivery_id))


class PlaceholderAtTest(unittest.TestCase):
    def test_only_named_position_rewritten(self):
        body = post_body([1, 2, 3])
        out = failure_placeholder_at(body, 2, "expired")
        self.assertIn("[飞书图片1，PNG，16×16，随本条输入提供]", out)
        self.assertIn("[飞书图片3，PNG，16×16，随本条输入提供]", out)
        self.assertIn("[飞书图片2未提供：图片资源已过期，请发送方重发]", out)
        self.assertNotIn("[飞书图片2，", out)

    def test_missing_position_leaves_body(self):
        body = post_body([1])
        self.assertEqual(failure_placeholder_at(body, 2, "integrity"), body)

    def test_unknown_reason_closed_set(self):
        out = failure_placeholder_at(post_body([1]), 1, "bogus")
        self.assertEqual(out, "前文 " + MEDIA_FAILURE_PLACEHOLDERS["fetch_failed"] + " 后文")

    def test_frame_budget_placeholder(self):
        out = failure_placeholder_at(post_body([1, 2]), 2, "frame_budget")
        self.assertIn("[飞书图片2未提供：超出单轮输入预算，请发送方分条发送]", out)
        self.assertIn("[飞书图片1，PNG，16×16，随本条输入提供]", out)


class ResolverV2Test(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="qw-s2-resolve.", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)
        self.cache, self.descriptor, self.pngs, self.delivery_id = seed_post_cache(self.tmp.name)
        from sessionhelper.app import SessionHelper
        self.stub = SimpleNamespace(feishu_media_cache=self.cache)
        self.resolve = lambda cmd, drv: SessionHelper._resolve_feishu_media_for_dispatch(self.stub, cmd, drv)
        self.driver = SimpleNamespace(feishu_image_input_ok=True)

    def command(self, descriptor=None):
        return SimpleNamespace(media=descriptor or self.descriptor, delivery_id=self.delivery_id)

    def test_ordered_records_with_position_and_size(self):
        records, failures = self.resolve(self.command(), self.driver)
        self.assertEqual(failures, [])
        self.assertEqual([r["position"] for r in records], [1, 2])
        self.assertEqual([r["size"] for r in records],
                         [p["size"] for p in self.descriptor["parts"]])

    def test_per_part_integrity_and_missing(self):
        parts = [dict(p) for p in self.descriptor["parts"]]
        parts[0]["asset_sha"] = "0" * 64
        descriptor = dict(self.descriptor, parts=parts)
        self.cache.asset_path(parts[1]["asset_id"]).unlink()
        records, failures = self.resolve(self.command(descriptor), self.driver)
        self.assertEqual(records, [])
        self.assertEqual(failures, [(1, "integrity"), (2, "fetch_failed")])

    def test_manifest_mismatch_is_integrity(self):
        descriptor = dict(self.descriptor, manifest_sha="1" * 64)
        records, failures = self.resolve(self.command(descriptor), self.driver)
        self.assertEqual(records, [])
        self.assertEqual(failures, [(1, "integrity"), (2, "integrity")])

    def test_unsupported_driver_all_positions(self):
        driver = SimpleNamespace(feishu_image_input_ok=False)
        records, failures = self.resolve(self.command(), driver)
        self.assertEqual(records, [])
        self.assertEqual(failures, [(1, "unsupported"), (2, "unsupported")])

    def test_near_expiry_part_expired(self):
        asset_id = self.descriptor["parts"][1]["asset_id"]
        self.cache.mark_terminal(asset_id, time.time() - (24 * 3600 - 60))
        records, failures = self.resolve(self.command(), self.driver)
        self.assertEqual([r["position"] for r in records], [1])
        self.assertEqual(failures, [(2, "expired")])


class AdapterV2Test(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="qw-s2-adapter.", dir="/tmp")
        self.addCleanup(self.tmp.cleanup)
        self.cache, self.descriptor, self.pngs, self.delivery_id = seed_post_cache(self.tmp.name)
        self.fake = SimpleNamespace(feishu_image_input_ok=True, calls=[])

        def deliver(envelope_id, body, *, media=None):
            self.fake.calls.append((envelope_id, body, media))
            return DeliveryReceipt(envelope_id, "accepted", "fake", "turn=t1")

        self.fake.deliver = deliver
        self.fake.health = lambda: True
        self.adapter = DriverAdapter(
            SimpleNamespace(busy_buffer_max=5, turn_terminal_timeout_seconds=1), driver=self.fake)
        self.adapter._which = "codex"
        self.adapter.feishu_media_cache = self.cache
        self.notices = []
        self.adapter.on_media_failure = lambda did, desc, reason, parts=None: self.notices.append(
            (did, reason, parts))
        from sessionhelper.app import SessionHelper
        stub = SimpleNamespace(feishu_media_cache=self.cache)
        self.adapter.feishu_media_resolver = lambda cmd, drv: SessionHelper._resolve_feishu_media_for_dispatch(stub, cmd, drv)

    def command(self, body=None, descriptor=None):
        meta = {"delivery_id": self.delivery_id, "source_kind": "agent",
                "feishu_media": descriptor or self.descriptor}
        env = {"body": body if body is not None else descriptor_body(descriptor or self.descriptor),
               "meta": meta}
        return self.adapter._commands.enqueue(env).command

    def test_happy_path_two_images_ordered_no_notice(self):
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        self.assertEqual([r["position"] for r in cmd._resolved_media], [1, 2])
        self.assertEqual(cmd.text, descriptor_body(self.descriptor))
        self.assertEqual(self.notices, [])
        for part in self.descriptor["parts"]:
            self.assertTrue(self.cache.lease_active(part["asset_id"], time.time()))

    def test_one_part_failed_text_kept_consolidated_notice(self):
        self.cache.asset_path(self.descriptor["parts"][0]["asset_id"]).unlink()
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        self.assertEqual([r["position"] for r in cmd._resolved_media], [2])
        self.assertIn("[飞书图片1未提供：图片取流失败，请发送方重发]", cmd.text)
        self.assertIn("[飞书图片2，PNG，18×18，随本条输入提供]", cmd.text)
        self.assertEqual(len(self.notices), 1)
        did, reason, parts = self.notices[0]
        self.assertEqual(did, self.delivery_id)
        self.assertEqual(parts, [(1, "fetch_failed")])

    def test_all_failed_text_still_dispatched_no_media(self):
        for part in self.descriptor["parts"]:
            self.cache.asset_path(part["asset_id"]).unlink()
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        self.assertIsNone(cmd._resolved_media)
        self.assertIn("[飞书图片1未提供：", cmd.text)
        self.assertIn("[飞书图片2未提供：", cmd.text)
        self.assertNotIn("随本条输入提供", cmd.text)
        self.assertEqual(self.notices[0][2], [(1, "fetch_failed"), (2, "fetch_failed")])

    def test_frame_budget_prefix_fit_never_splits(self):
        self.fake.feishu_frame_budget = 8 * 1024 * 1024
        parts = [dict(p) for p in self.descriptor["parts"]]
        parts[0]["size"] = 5 * 1024 * 1024
        parts[1]["size"] = 5 * 1024 * 1024
        descriptor = dict(self.descriptor, parts=parts)
        cmd = self.command(descriptor=descriptor)
        self.adapter._prepare_media(cmd)
        self.assertEqual([r["position"] for r in cmd._resolved_media], [1])
        self.assertIn("[飞书图片2未提供：超出单轮输入预算，请发送方分条发送]", cmd.text)
        self.assertIn("[飞书图片1，PNG，17×17，随本条输入提供]", cmd.text)
        self.assertEqual(self.notices[0][2], [(2, "frame_budget")])

    def test_frame_budget_small_images_all_fit(self):
        self.fake.feishu_frame_budget = 8 * 1024 * 1024
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        self.assertEqual([r["position"] for r in cmd._resolved_media], [1, 2])
        self.assertEqual(self.notices, [])

    def test_lease_failure_expired_per_position(self):
        asset_id = self.descriptor["parts"][0]["asset_id"]
        original = self.cache.acquire_lease

        def deny(asset, now):
            return False if asset == asset_id else original(asset, now)

        self.cache.acquire_lease = deny
        cmd = self.command()
        self.adapter._prepare_media(cmd)
        self.assertEqual([r["position"] for r in cmd._resolved_media], [2])
        self.assertIn("[飞书图片1未提供：图片资源已过期，请发送方重发]", cmd.text)
        self.assertEqual(self.notices[0][2], [(1, "expired")])


class ConsolidatedReportTest(unittest.TestCase):
    def test_meta_parts_closed_set_no_keys(self):
        from sessionhelper.app import SessionHelper
        stub = SimpleNamespace(
            book=SimpleNamespace(key_id="u_zzc", self_addr="qwen38mvb4#u_zzc"),
            _feishu_media_failure_notices=[])
        descriptor = {"v": 2, "manifest_sha": "a" * 64,
                      "parts": [{"position": 1, "asset_id": "b" * 64}]}
        SessionHelper._report_feishu_media_failure(
            stub, "dw-dlv_" + "d" * 32, descriptor, "frame_budget", parts=[(2, "frame_budget")])
        notice = stub._feishu_media_failure_notices[0]
        meta = notice["meta"]
        self.assertEqual(meta["type"], "feishu_media_failed")
        self.assertEqual(meta["parts"], [{"position": 2, "reason": "frame_budget"}])
        self.assertTrue(meta["no_mirror"])
        raw = json.dumps(notice, ensure_ascii=False)
        self.assertNotIn("b" * 64, raw)
        self.assertNotIn("image_key", raw)


if __name__ == "__main__":
    unittest.main()
