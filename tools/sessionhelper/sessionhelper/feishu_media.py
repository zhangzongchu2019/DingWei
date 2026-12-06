"""B2 private Feishu image cache + bounded chunk fetch (S-FEISHU-IMAGE-SLICE1).

The helper never holds Feishu credentials and never opens a public URL. It
requests 16 KiB chunks over the authenticated Hub WS (capability
feishu_image_input_v1), re-verifies the full SHA/size/format/dimensions against
the immutable manifest descriptor, and writes bytes only into its own private
cache (dir 0700 / file 0600) under cfg.state_dir. Binary never enters the
canonical event history; chunk responses are no_mirror control frames consumed
before the generic mirror filter. Cleanup: terminal+24h, absolute 7d, startup
and periodic; tombstones (no bytes) cover the delivery dedup window.
"""
import asyncio
import base64
import hashlib
import json
import os
import re
import struct
import threading
import time
from pathlib import Path

CHUNK_BYTES = 16 * 1024
MAX_INFLIGHT = 4
MAX_IMAGE_BYTES = 5 * 1024 * 1024
TERMINAL_TTL = 24 * 3600
ABSOLUTE_TTL = 7 * 24 * 3600
CACHE_DIRNAME = "feishu-media-private"
_OPAQUE = re.compile(r"^[0-9a-f]{64}$")

LEASE_TTL = 1800.0
NEAR_EXPIRY_GUARD = 300.0

MEDIA_FAILURE_REASONS = ("fetch_failed", "expired", "unsupported", "integrity", "frame_budget")
_MEDIA_FAILURE_TEXTS = {
    "fetch_failed": "图片取流失败，请发送方重发",
    "expired": "图片资源已过期，请发送方重发",
    "unsupported": "该席位驱动不支持图片输入，请发送方改用文字说明",
    "integrity": "图片校验失败，请发送方重发",
    "frame_budget": "超出单轮输入预算，请发送方分条发送",
}
MEDIA_FAILURE_PLACEHOLDERS = {
    reason: "[飞书图片1未提供：" + text + "]" for reason, text in _MEDIA_FAILURE_TEXTS.items()
}
_SUCCESS_PLACEHOLDER = re.compile(r"\[飞书图片(\d+)，(?:PNG|JPEG)，\d+×\d+，随本条输入提供\]")
MAX_POST_PARTS = 4


def logical_body_hash(body: str, media) -> str:
    """Versioned logical digest: text + ordered image byte SHA + manifest.

    Pure-text deliveries keep the historical sha256(body) byte-for-byte; a
    media delivery hashes a canonical v2 structure so the same delivery ID
    with different images is a different logical message (swap refused).
    """
    if not media:
        return hashlib.sha256(body.encode("utf-8")).hexdigest()
    parts = [{"sha256": str(m.get("sha256") or ""),
              "media_type": str(m.get("media_type") or ""),
              "manifest_sha": str(m.get("manifest_sha") or "")} for m in media]
    payload = {"v": 2, "text_sha": hashlib.sha256(body.encode("utf-8")).hexdigest(), "parts": parts}
    canonical = json.dumps(payload, sort_keys=True, separators=(",", ":"))
    return hashlib.sha256(canonical.encode("utf-8")).hexdigest()


def failure_placeholder(body: str, reason: str) -> str:
    """Replace the success claim with a closed-set failure placeholder.

    The model-facing text must never claim an image was provided when the
    typed input does not carry it. Only allowed metadata appears; no
    image_key, credentials, reusable URLs or foreign cache paths.
    """
    text = MEDIA_FAILURE_PLACEHOLDERS.get(reason, MEDIA_FAILURE_PLACEHOLDERS["fetch_failed"])
    if _SUCCESS_PLACEHOLDER.search(body or ""):
        return _SUCCESS_PLACEHOLDER.sub(text, body)
    return text


def failure_placeholder_at(body: str, position: int, reason: str) -> str:
    """Rewrite only the success claim at one image position (post v2).

    Other positions keep their claims; a position without a success claim is
    left untouched, so the text can never gain a "provided" assertion.
    """
    text = MEDIA_FAILURE_PLACEHOLDERS.get(reason, MEDIA_FAILURE_PLACEHOLDERS["fetch_failed"])
    text = text.replace("飞书图片1", "飞书图片%d" % position, 1)

    def _replace(match):
        return text if int(match.group(1)) == position else match.group(0)

    return _SUCCESS_PLACEHOLDER.sub(_replace, body or "")


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def png_dimensions(data: bytes):
    if len(data) < 24 or data[:8] != b"\x89PNG\r\n\x1a\n" or data[12:16] != b"IHDR":
        return None
    width, height = struct.unpack(">II", data[16:24])
    return width, height


def jpeg_dimensions(data: bytes):
    if len(data) < 4 or data[:2] != b"\xff\xd8":
        return None
    i = 2
    while i + 9 < len(data):
        if data[i] != 0xFF:
            i += 1
            continue
        marker = data[i + 1]
        if marker in (0xD8, 0x01) or 0xD0 <= marker <= 0xD7:
            i += 2
            continue
        if i + 4 > len(data):
            return None
        seglen = struct.unpack(">H", data[i + 2:i + 4])[0]
        if marker in (0xC0, 0xC1, 0xC2, 0xC3, 0xC5, 0xC6, 0xC7, 0xC9, 0xCA, 0xCB, 0xCD, 0xCE, 0xCF):
            if i + 9 > len(data):
                return None
            height, width = struct.unpack(">HH", data[i + 5:i + 9])
            return width, height
        i += 2 + seglen
    return None


def verify_image(data: bytes, media_type: str, width: int, height: int):
    """Re-verify magic, dimensions and bounds; never trust the descriptor alone."""
    if not data or len(data) > MAX_IMAGE_BYTES:
        raise ValueError("size_out_of_bounds")
    if media_type == "image/png":
        dims = png_dimensions(data)
    elif media_type in ("image/jpeg", "image/jpg"):
        dims = jpeg_dimensions(data)
    else:
        raise ValueError("unsupported_format")
    if dims is None:
        raise ValueError("format_mismatch")
    if dims != (width, height):
        raise ValueError("dimension_mismatch")
    if not (10 <= width <= 8192 and 10 <= height <= 8192 and width * height <= 16 * 1024 * 1024):
        raise ValueError("dimension_out_of_bounds")
    return True


class FeishuMediaCache:
    def __init__(self, state_dir: str):
        self.root = Path(os.path.expanduser(state_dir or "~/.dingwei")) / CACHE_DIRNAME
        self._leases: dict[str, float] = {}
        self._lease_lock = threading.Lock()

    def acquire_lease(self, asset_id: str, now: float, ttl: float = LEASE_TTL) -> bool:
        with self._lease_lock:
            if not self.asset_path(asset_id).exists():
                return False
            self._leases[asset_id] = now + max(0.0, float(ttl))
            return True

    def release_lease(self, asset_id: str) -> None:
        with self._lease_lock:
            self._leases.pop(asset_id, None)

    def lease_active(self, asset_id: str, now: float) -> bool:
        with self._lease_lock:
            expiry = self._leases.get(asset_id)
            return expiry is not None and expiry > now

    def remaining_lifetime(self, asset_id: str, now: float):
        mp = self._meta_path(asset_id)
        if not mp.exists():
            return None
        try:
            rec = json.loads(mp.read_text())
        except Exception:
            return None
        created = float(rec.get("created_at", 0))
        remaining = ABSOLUTE_TTL - (now - created)
        terminal = rec.get("terminal_at")
        if terminal is not None:
            remaining = min(remaining, TERMINAL_TTL - (now - float(terminal)))
        return remaining

    def resolve(self, asset_id: str):
        """Local dispatch resolution: path comes only from this private cache."""
        if not _OPAQUE.match(asset_id or ""):
            return None
        path = self.asset_path(asset_id)
        mp = self._meta_path(asset_id)
        if not path.exists() or not mp.exists():
            return None
        try:
            rec = json.loads(mp.read_text())
        except Exception:
            return None
        return {
            "asset_id": asset_id,
            "path": str(path),
            "cache_root": str(self.root),
            "media_type": str(rec.get("media_type") or ""),
            "sha256": str(rec.get("asset_sha") or ""),
            "manifest_sha": str(rec.get("manifest_sha") or ""),
            "width": int(rec.get("width") or 0),
            "height": int(rec.get("height") or 0),
        }

    def ensure(self):
        self.root.mkdir(parents=True, exist_ok=True)
        os.chmod(self.root, 0o700)

    def asset_path(self, asset_id: str) -> Path:
        if not _OPAQUE.match(asset_id):
            raise ValueError("invalid_asset_id")
        return self.root / (asset_id + ".img")

    def _meta_path(self, asset_id: str) -> Path:
        return self.root / (asset_id + ".json")

    def write(self, asset_id: str, data: bytes, meta: dict):
        self.ensure()
        path = self.asset_path(asset_id)
        tmp = path.with_suffix(".tmp")
        fd = os.open(str(tmp), os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
        try:
            with os.fdopen(fd, "wb") as out:
                out.write(data)
                out.flush()
                os.fsync(out.fileno())
            os.replace(tmp, path)
        except BaseException:
            tmp.unlink(missing_ok=True)
            raise
        os.chmod(path, 0o600)
        record = dict(meta)
        record.setdefault("created_at", time.time())
        mtmp = self._meta_path(asset_id).with_suffix(".tmp")
        mtmp.write_text(json.dumps(record, sort_keys=True))
        os.chmod(mtmp, 0o600)
        os.replace(mtmp, self._meta_path(asset_id))
        return path

    def mark_terminal(self, asset_id: str, now: float):
        mp = self._meta_path(asset_id)
        if not mp.exists():
            return
        record = json.loads(mp.read_text())
        record["terminal_at"] = now
        mp.write_text(json.dumps(record, sort_keys=True))
        os.chmod(mp, 0o600)

    def tombstone_path(self, delivery_id: str) -> Path:
        safe = re.sub(r"[^A-Za-z0-9_.-]", "_", delivery_id)[:128]
        return self.root / ("tomb-" + safe + ".json")

    def write_tombstone(self, delivery_id: str, asset_id: str, now: float, asset_ids=None):
        self.ensure()
        tp = self.tombstone_path(delivery_id)
        record = {"delivery_id": delivery_id, "asset_id": asset_id, "at": now}
        if asset_ids is not None:
            record["asset_ids"] = list(asset_ids)
        tp.write_text(json.dumps(record, sort_keys=True))
        os.chmod(tp, 0o600)

    def has_tombstone(self, delivery_id: str) -> bool:
        return self.tombstone_path(delivery_id).exists()

    def cleanup(self, now: float):
        if not self.root.exists():
            return 0
        removed = 0
        for mp in self.root.glob("*.json"):
            if mp.name.startswith("tomb-"):
                try:
                    rec = json.loads(mp.read_text())
                    if now - float(rec.get("at", 0)) > ABSOLUTE_TTL:
                        mp.unlink()
                        removed += 1
                except Exception:
                    mp.unlink(missing_ok=True)
                continue
            try:
                rec = json.loads(mp.read_text())
            except Exception:
                continue
            created = float(rec.get("created_at", 0))
            terminal = rec.get("terminal_at")
            expired = (now - created > ABSOLUTE_TTL) or (
                terminal is not None and now - float(terminal) > TERMINAL_TTL)
            if expired:
                asset_id = mp.stem
                if self.lease_active(asset_id, now):
                    continue
                self.asset_path(asset_id).unlink(missing_ok=True)
                mp.unlink(missing_ok=True)
                removed += 1
        for tmp in self.root.glob("*.tmp"):
            tmp.unlink(missing_ok=True)
        return removed


class FeishuMediaClient:
    """Chunk fetch over the authenticated WS; waiters keyed by request_id."""

    def __init__(self, cache: FeishuMediaCache):
        self.cache = cache
        self.waiters = {}
        self._inflight = asyncio.Semaphore(MAX_INFLIGHT)

    def handle_response(self, env: dict) -> bool:
        meta = env.get("meta") or {}
        if meta.get("type") != "feishu_media_chunk_response":
            return False
        request_id = str(meta.get("request_id") or "")
        waiter = self.waiters.get(request_id)
        if waiter is not None and not waiter.done():
            waiter.set_result({k: meta.get(k) for k in (
                "ok", "error", "delivery_id", "manifest_sha", "asset_id",
                "offset", "data", "size", "asset_sha", "media_type", "width", "height")})
        return True

    async def _request_chunk(self, ws, book, delivery_id, manifest_sha, asset_id, offset):
        from .protocol import envelope, session_addr
        request_id = os.urandom(12).hex()
        loop = asyncio.get_running_loop()
        waiter = loop.create_future()
        self.waiters[request_id] = waiter
        request = envelope(
            session_addr("workpulse", book.key_id), "", book.self_addr,
            {"type": "feishu_media_chunk_request", "request_id": request_id,
             "delivery_id": delivery_id, "manifest_sha": manifest_sha,
             "asset_id": asset_id, "offset": offset, "no_mirror": True})
        async with self._inflight:
            try:
                await ws.send(json.dumps(request, ensure_ascii=False))
                return await asyncio.wait_for(waiter, timeout=15)
            finally:
                self.waiters.pop(request_id, None)

    async def _fetch_asset(self, ws, book, delivery_id: str, manifest_sha: str, part: dict) -> Path:
        asset_id = str(part.get("asset_id") or "")
        asset_sha = str(part.get("asset_sha") or "")
        media = str(part.get("media_type") or "")
        width = int(part.get("width") or 0)
        height = int(part.get("height") or 0)
        size = int(part.get("size") or 0)
        if not _OPAQUE.match(asset_id) or not _OPAQUE.match(asset_sha):
            raise ValueError("invalid_descriptor")
        if size <= 0 or size > MAX_IMAGE_BYTES:
            raise ValueError("size_out_of_bounds")
        offsets = list(range(0, size, CHUNK_BYTES))
        pending = [self._request_chunk(ws, book, delivery_id, manifest_sha, asset_id, off) for off in offsets]
        responses = await asyncio.gather(*pending)
        chunks = {}
        for off, resp in zip(offsets, responses):
            if not resp.get("ok"):
                raise ValueError("chunk_refused:" + str(resp.get("error") or "unknown"))
            if str(resp.get("delivery_id")) != delivery_id or str(resp.get("manifest_sha")) != manifest_sha \
                    or str(resp.get("asset_id")) != asset_id or int(resp.get("offset")) != off:
                raise ValueError("chunk_binding_mismatch")
            data = base64.b64decode(str(resp.get("data") or ""), validate=True)
            if len(data) != min(CHUNK_BYTES, size - off):
                raise ValueError("chunk_length_mismatch")
            chunks[off] = data
        assembled = b"".join(chunks[off] for off in offsets)
        if len(assembled) != size or sha256_hex(assembled) != asset_sha:
            raise ValueError("asset_integrity_mismatch")
        verify_image(assembled, media, width, height)
        path = self.cache.write(asset_id, assembled, {
            "delivery_id": delivery_id, "asset_sha": asset_sha, "manifest_sha": manifest_sha,
            "size": size, "media_type": media, "width": width, "height": height})
        return path

    async def fetch(self, ws, book, descriptor: dict, delivery_id: str) -> Path:
        manifest_json = str(descriptor.get("manifest_json") or "")
        manifest_sha = str(descriptor.get("manifest_sha") or "")
        asset_id = str(descriptor.get("asset_id") or "")
        asset_sha = str(descriptor.get("asset_sha") or "")
        size = int(descriptor.get("size") or 0)
        if not _OPAQUE.match(manifest_sha) or not _OPAQUE.match(asset_id) or not _OPAQUE.match(asset_sha):
            raise ValueError("invalid_descriptor")
        if manifest_json and sha256_hex(manifest_json.encode("utf-8")) != manifest_sha:
            raise ValueError("manifest_sha_mismatch")
        if size <= 0 or size > MAX_IMAGE_BYTES:
            raise ValueError("size_out_of_bounds")
        if self.cache.has_tombstone(delivery_id):
            raise ValueError("delivery_tombstoned")
        path = await self._fetch_asset(ws, book, delivery_id, manifest_sha, descriptor)
        self.cache.write_tombstone(delivery_id, asset_id, time.time())
        return path

    async def fetch_parts(self, ws, book, descriptor: dict, delivery_id: str) -> list:
        """Post v2: fetch every stored part once; one tombstone per delivery.

        Per-part failures are recorded with a closed-set reason and never
        abort the remaining parts; the dispatch point re-resolves from the
        private cache and rewrites failed positions to honest placeholders.
        """
        manifest_sha = str(descriptor.get("manifest_sha") or "")
        parts = descriptor.get("parts")
        if int(descriptor.get("v") or 0) != 2 or not _OPAQUE.match(manifest_sha) \
                or not isinstance(parts, list) or not parts or len(parts) > MAX_POST_PARTS:
            raise ValueError("invalid_descriptor")
        positions = []
        for part in parts:
            if not isinstance(part, dict):
                raise ValueError("invalid_descriptor")
            position = int(part.get("position") or 0)
            if position < 1 or position > MAX_POST_PARTS or position in positions:
                raise ValueError("invalid_descriptor")
            positions.append(position)
        if self.cache.has_tombstone(delivery_id):
            raise ValueError("delivery_tombstoned")
        results = []
        asset_ids = []
        for part in parts:
            position = int(part.get("position") or 0)
            asset_id = str(part.get("asset_id") or "")
            try:
                await self._fetch_asset(ws, book, delivery_id, manifest_sha, part)
                results.append({"position": position, "asset_id": asset_id, "ok": True, "reason": ""})
                asset_ids.append(asset_id)
            except Exception as exc:
                message = str(exc)
                reason = "integrity" if ("integrity" in message or "binding_mismatch" in message) else "fetch_failed"
                results.append({"position": position, "asset_id": asset_id, "ok": False, "reason": reason})
        self.cache.write_tombstone(delivery_id, asset_ids[0] if asset_ids else "", time.time(), asset_ids=asset_ids)
        return results
