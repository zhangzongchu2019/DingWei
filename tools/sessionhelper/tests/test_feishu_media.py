"""B2 helper private media cache + chunk fetch criteria (S-FEISHU-IMAGE-SLICE1)."""
import asyncio
import base64
import hashlib
import json
import os
import struct
import tempfile
import time
import unittest
import zlib
from pathlib import Path

from sessionhelper.feishu_media import (
    FeishuMediaCache, FeishuMediaClient, verify_image, sha256_hex,
    CHUNK_BYTES, MAX_IMAGE_BYTES, TERMINAL_TTL, ABSOLUTE_TTL,
)


def make_png(width, height):
    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF)
    raw = b"".join(b"\x00" + b"\x80\x40\x20" * width for _ in range(height))
    return (b"\x89PNG\r\n\x1a\n"
            + chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(raw))
            + chunk(b"IEND", b""))


def make_png_noise(width, height):
    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF)
    raw = b"".join(b"\x00" + os.urandom(width * 3) for _ in range(height))
    return (b"\x89PNG\r\n\x1a\n"
            + chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(raw, 0))
            + chunk(b"IEND", b""))


def descriptor_for(png, delivery_id="dw-dlv_test1"):
    sha = sha256_hex(png)
    manifest = json.dumps({"v": 1, "asset_sha": sha, "size": len(png)}, sort_keys=True)
    return {
        "manifest_json": manifest, "manifest_sha": sha256_hex(manifest.encode()),
        "asset_id": sha, "asset_sha": sha, "media_type": "image/png",
        "width": 16, "height": 16, "size": len(png),
    }, delivery_id


class FakeWS:
    """Captures chunk requests and resolves them with synthetic responses."""
    def __init__(self, client, png, delivery_id, manifest_sha, asset_id, tamper=None):
        self.client = client
        self.png = png
        self.delivery_id = delivery_id
        self.manifest_sha = manifest_sha
        self.asset_id = asset_id
        self.tamper = tamper or {}
        self.requests = []

    async def send(self, raw):
        env = json.loads(raw)
        meta = env["meta"]
        self.requests.append(meta)
        offset = int(meta["offset"])
        data = self.png[offset:offset + CHUNK_BYTES]
        resp = {
            "ok": True, "delivery_id": self.delivery_id, "manifest_sha": self.manifest_sha,
            "asset_id": self.asset_id, "offset": offset,
            "data": base64.b64encode(data).decode(), "size": len(self.png),
            "asset_sha": sha256_hex(self.png), "media_type": "image/png", "width": 16, "height": 16,
        }
        resp.update(self.tamper)
        asyncio.get_running_loop().call_soon(
            self.client.handle_response, {"meta": dict(resp, type="feishu_media_chunk_response", request_id=meta["request_id"])})


class Book:
    key_id = "u_zzc"
    self_addr = "agentalpha167#u_zzc"


class VerifyImageTest(unittest.TestCase):
    def test_png_ok(self):
        self.assertTrue(verify_image(make_png(16, 16), "image/png", 16, 16))

    def test_small_rejected(self):
        with self.assertRaises(ValueError):
            verify_image(make_png(9, 9), "image/png", 9, 9)

    def test_dimension_mismatch(self):
        with self.assertRaises(ValueError):
            verify_image(make_png(16, 16), "image/png", 32, 32)

    def test_unsupported_format(self):
        with self.assertRaises(ValueError):
            verify_image(b"GIF89a....", "image/gif", 16, 16)

    def test_oversize(self):
        with self.assertRaises(ValueError):
            verify_image(b"\x89PNG\r\n\x1a\n" + b"x" * (MAX_IMAGE_BYTES + 1), "image/png", 16, 16)


class CacheTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="qw4cache.")
        self.cache = FeishuMediaCache(self.tmp.name)

    def tearDown(self):
        self.tmp.cleanup()

    def test_write_modes(self):
        png = make_png(16, 16)
        path = self.cache.write(sha256_hex(png), png, {"delivery_id": "d1"})
        self.assertEqual(path.stat().st_mode & 0o777, 0o600)
        self.assertEqual(self.cache.root.stat().st_mode & 0o777, 0o700)
        self.assertEqual(path.read_bytes(), png)

    def test_terminal_cleanup(self):
        png = make_png(16, 16)
        aid = sha256_hex(png)
        self.cache.write(aid, png, {"delivery_id": "d1"})
        now = time.time()
        self.cache.mark_terminal(aid, now - TERMINAL_TTL - 10)
        self.cache.cleanup(now)
        self.assertFalse(self.cache.asset_path(aid).exists())

    def test_absolute_cleanup(self):
        png = make_png(16, 16)
        aid = sha256_hex(png)
        self.cache.write(aid, png, {"delivery_id": "d1", "created_at": time.time() - ABSOLUTE_TTL - 10})
        self.cache.cleanup(time.time())
        self.assertFalse(self.cache.asset_path(aid).exists())

    def test_tombstone_blocks_refetch(self):
        self.cache.write_tombstone("d1", "a" * 64, time.time())
        self.assertTrue(self.cache.has_tombstone("d1"))


class FetchTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="qw4fetch.")
        self.cache = FeishuMediaCache(self.tmp.name)
        self.client = FeishuMediaClient(self.cache)

    def tearDown(self):
        self.tmp.cleanup()

    def _run(self, png, tamper=None, delivery_id="dw-dlv_test1"):
        desc, did = descriptor_for(png, delivery_id)
        ws = FakeWS(self.client, png, did, desc["manifest_sha"], desc["asset_id"], tamper)
        return asyncio.run(self.client.fetch(ws, Book(), desc, did)), ws, desc

    def test_fetch_ok(self):
        png = make_png(16, 16)
        path, ws, desc = self._run(png)
        self.assertEqual(path.read_bytes(), png)
        self.assertTrue(self.cache.has_tombstone("dw-dlv_test1"))
        self.assertTrue(all(r["type"] == "feishu_media_chunk_request" for r in ws.requests))

    def test_wire_descriptor_without_manifest_json(self):
        png = make_png(16, 16)
        desc, did = descriptor_for(png)
        del desc["manifest_json"]
        ws = FakeWS(self.client, png, did, desc["manifest_sha"], desc["asset_id"])
        path = asyncio.run(self.client.fetch(ws, Book(), desc, did))
        self.assertEqual(path.read_bytes(), png)

    def test_asset_integrity_still_enforced_without_manifest_json(self):
        png = make_png(16, 16)
        desc, did = descriptor_for(png, "dw-dlv_test2")
        del desc["manifest_json"]
        ws = FakeWS(self.client, png, did, desc["manifest_sha"], desc["asset_id"],
                    {"data": base64.b64encode(b"\x00" * len(png)).decode()})
        with self.assertRaises(ValueError):
            asyncio.run(self.client.fetch(ws, Book(), desc, did))

    def test_manifest_sha_mismatch(self):
        png = make_png(16, 16)
        desc, did = descriptor_for(png)
        desc["manifest_sha"] = "f" * 64
        ws = FakeWS(self.client, png, did, desc["manifest_sha"], desc["asset_id"])
        with self.assertRaises(ValueError):
            asyncio.run(self.client.fetch(ws, Book(), desc, did))

    def test_chunk_binding_mismatch(self):
        png = make_png(16, 16)
        with self.assertRaises(ValueError):
            self._run(png, tamper={"delivery_id": "dw-dlv_other"})

    def test_asset_integrity_mismatch(self):
        png = make_png(16, 16)
        with self.assertRaises(ValueError):
            self._run(png, tamper={"data": base64.b64encode(b"\x00" * len(png)).decode()})

    def test_tombstoned_delivery_refused(self):
        png = make_png(16, 16)
        self.cache.write_tombstone("dw-dlv_test1", "a" * 64, time.time())
        with self.assertRaises(ValueError):
            self._run(png)

    def test_inflight_window(self):
        png = make_png_noise(128, 128)  # > 16 KiB, multiple chunks
        desc, did = descriptor_for(png)
        desc["size"] = len(png)
        desc["width"] = 128
        desc["height"] = 128
        ws = FakeWS(self.client, png, did, desc["manifest_sha"], desc["asset_id"])
        path = asyncio.run(self.client.fetch(ws, Book(), desc, did))
        self.assertEqual(path.read_bytes(), png)
        self.assertGreater(len(ws.requests), 1)


if __name__ == "__main__":
    unittest.main()
