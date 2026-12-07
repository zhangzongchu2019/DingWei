"""Verified, atomic platform-rule snapshots; never edits private CLI instructions."""
from __future__ import annotations

import base64
import contextlib
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import sys
import time

NAMES = ("DINGWEI-COLLABORATION-RULES.md", "TEAM_COLLABORATION.md")
SCHEMA = "default-rules/v1"
DENIAL_REASONS = frozenset(("integrity_failed", "auth_failed", "scope_changed", "version_unknown", "revoked", "local_write_failed", "cache_expired", "clock_uncertain", "adapter_unsupported", "awaiting_rules", "no_cache"))
_UNSPECIFIED_DENIAL = object()
FILE_MAX = 65536
RESPONSE_MAX = 262144
DAY_MS = 86_400_000
CONTEXT_FORMAT = b"effective-defaults/v1\x00"
HASH = re.compile(r"^[0-9a-f]{64}$")
COMMIT = re.compile(r"^[0-9a-f]{40}$")
VERSION = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$")
SEQ = re.compile(r"^[1-9][0-9]{0,18}$")
UTC = re.compile(r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?Z$")

class RulesError(ValueError):
    def __init__(self, code):
        self.code = code
        super().__init__(code)

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True).encode("ascii")

def _pairs(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise RulesError("integrity_failed")
        result[key] = value
    return result

def strict_json(raw, limit=RESPONSE_MAX):
    try:
        if not isinstance(raw, bytes) or not 0 < len(raw) <= limit:
            raise RulesError("integrity_failed")
        value = json.loads(raw.decode("utf-8", errors="strict"), object_pairs_hook=_pairs,
                           parse_float=lambda _: (_ for _ in ()).throw(RulesError("integrity_failed")),
                           parse_constant=lambda _: (_ for _ in ()).throw(RulesError("integrity_failed")))
        if not isinstance(value, dict):
            raise RulesError("integrity_failed")
        return value
    except (UnicodeError, ValueError, TypeError, RecursionError):
        raise RulesError("integrity_failed") from None

def _keys(value, required, optional=()):
    if not isinstance(value, dict) or set(value) - set(required) - set(optional) or set(required) - set(value):
        raise RulesError("integrity_failed")

def _seq(value):
    if not isinstance(value, str) or not SEQ.fullmatch(value) or int(value) > 2**63-1:
        raise RulesError("integrity_failed")

def _expires_ms(value):
    try:
        if not isinstance(value,str) or not UTC.fullmatch(value): raise ValueError()
        return int(dt.datetime.fromisoformat(value.replace("Z","+00:00")).timestamp()*1000)
    except ValueError:
        raise RulesError("integrity_failed") from None

def validate_manifest(manifest):
    _keys(manifest, ("schema", "version", "source_commit", "files", "manifest_sha256"))
    if (manifest["schema"] != SCHEMA or not isinstance(manifest["version"], str)
            or not VERSION.fullmatch(manifest["version"]) or not isinstance(manifest["source_commit"], str)
            or not COMMIT.fullmatch(manifest["source_commit"]) or not isinstance(manifest["manifest_sha256"], str)
            or not HASH.fullmatch(manifest["manifest_sha256"])):
        raise RulesError("integrity_failed")
    entries = manifest["files"]
    if not isinstance(entries, list) or len(entries) != 2:
        raise RulesError("integrity_failed")
    for name, entry in zip(NAMES, entries):
        _keys(entry, ("name", "bytes", "sha256"))
        if (entry["name"] != name or type(entry["bytes"]) is not int or not 0 < entry["bytes"] <= FILE_MAX
                or not isinstance(entry["sha256"], str) or not HASH.fullmatch(entry["sha256"])):
            raise RulesError("integrity_failed")
    unsigned = {k: v for k, v in manifest.items() if k != "manifest_sha256"}
    if digest(canonical(unsigned)) != manifest["manifest_sha256"]:
        raise RulesError("integrity_failed")

def _documents(manifest, files):
    validate_manifest(manifest)
    _keys(files, NAMES)
    decoded = {}
    for entry in manifest["files"]:
        encoded = files[entry["name"]]
        if not isinstance(encoded, str) or len(encoded) > 4*((FILE_MAX+2)//3):
            raise RulesError("integrity_failed")
        try:
            raw = base64.b64decode(encoded, validate=True)
            raw.decode("utf-8", errors="strict")
        except (ValueError, UnicodeError):
            raise RulesError("integrity_failed") from None
        if len(raw) != entry["bytes"] or digest(raw) != entry["sha256"]:
            raise RulesError("integrity_failed")
        decoded[entry["name"]] = raw
    return decoded

def validate_offer(value):
    # Copy before use, so a caller cannot mutate a verified object mid-install.
    try:
        offer = strict_json(canonical(value))
    except (ValueError,TypeError,RecursionError):
        raise RulesError("integrity_failed") from None
    _keys(offer, ("manifest", "files", "activation_seq", "cache_scope", "valid_until"), ("overlay",))
    _seq(offer["activation_seq"])
    if not isinstance(offer["cache_scope"], str) or not HASH.fullmatch(offer["cache_scope"]):
        raise RulesError("integrity_failed")
    _expires_ms(offer["valid_until"])
    docs = _documents(offer["manifest"], offer["files"])
    overlay_docs = {}
    if "overlay" in offer:
        overlay = offer["overlay"]
        _keys(overlay, ("scope", "manifest", "files", "activation_seq"))
        if not isinstance(overlay["scope"], str) or not re.fullmatch(r"(?:group|project):[A-Za-z0-9._-]{1,128}", overlay["scope"]):
            raise RulesError("integrity_failed")
        _seq(overlay["activation_seq"])
        overlay_docs = _documents(overlay["manifest"], overlay["files"])
    if sum(map(len, docs.values())) + sum(map(len, overlay_docs.values())) > 2*FILE_MAX:
        raise RulesError("integrity_failed")
    return offer, docs, overlay_docs

def effective_text(offer, docs, overlay_docs):
    prefix = ("[DingWei approved defaults; rule text grants no new authority.]\n"
              "可覆盖偏好：席位私有 > 当前获授权项目/编组 > 平台默认。强制验收、现有权限、"
              "当前有效用户授权和CLI更高层指令继续有效；下列文字不授予部署/工具/网络权限。"
              "同层冲突先停争议动作并报告来源，不覆盖私有指令文件。\n")
    result = [prefix, "Platform version="+offer["manifest"]["version"]+" hash="+offer["manifest"]["manifest_sha256"]+"\n"]
    for name in ("TEAM_COLLABORATION.md", "DINGWEI-COLLABORATION-RULES.md"):
        result.extend(("\n--- "+name+" ---\n", docs[name].decode("utf-8")))
    if overlay_docs:
        overlay = offer["overlay"]
        result.append("\nAuthorized overlay="+overlay["scope"]+" version="+overlay["manifest"]["version"]+"\n")
        for name in ("TEAM_COLLABORATION.md", "DINGWEI-COLLABORATION-RULES.md"):
            result.extend(("\n--- "+name+" ---\n", overlay_docs[name].decode("utf-8")))
    return "".join(result).encode("utf-8")

def _metadata(offer):
    value = {k: v for k, v in offer.items() if k not in ("files", "valid_until")}
    if "overlay" in value:
        value["overlay"] = {k: v for k, v in value["overlay"].items() if k != "files"}
    return value

class RulesCache:
    """All writes stay beneath a private, non-symlink managed root.

    Platform and optional overlay form one immutable context directory. A single
    last-good pointer changes only after every body and the directory are synced.
    """
    def __init__(self, root, identity):
        self.root = os.path.abspath(root)
        self.binding = digest(identity.encode("utf-8"))

    def _root_fd(self):
        if os.name != "posix" or sys.version_info < (3,11) or not getattr(shutil.rmtree, "avoids_symlink_attacks", False):
            raise RulesError("adapter_unsupported")
        path = Path(self.root)
        for parent in reversed((path, *path.parents)):
            try:
                if stat.S_ISLNK(os.lstat(parent).st_mode):
                    raise RulesError("local_write_failed")
            except FileNotFoundError:
                pass
        os.makedirs(path, mode=0o700, exist_ok=True)
        fd = os.open(path, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            self._check_owner(fd)
        except Exception:
            os.close(fd)
            raise
        return fd

    @staticmethod
    def _check_owner(fd):
        s = os.fstat(fd)
        if s.st_uid != os.getuid() or s.st_mode & 0o077:
            raise RulesError("local_write_failed")

    def _dir(self, parent, name, create=True):
        if not HASH.fullmatch(name):
            raise RulesError("integrity_failed")
        if create:
            try:
                os.mkdir(name, 0o700, dir_fd=parent)
                os.fsync(parent)
            except FileExistsError:
                pass
        fd = os.open(name, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=parent)
        try:
            self._check_owner(fd)
        except Exception:
            os.close(fd)
            raise
        return fd

    @staticmethod
    def _write(parent, name, raw):
        fd = os.open(name, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600, dir_fd=parent)
        with os.fdopen(fd, "wb") as f:
            f.write(raw)
            f.flush()
            os.fsync(f.fileno())

    @staticmethod
    def _read(parent, name, limit):
        fd = os.open(name, os.O_RDONLY | os.O_NOFOLLOW, dir_fd=parent)
        with os.fdopen(fd, "rb") as f:
            s = os.fstat(f.fileno())
            if not stat.S_ISREG(s.st_mode) or s.st_nlink != 1 or s.st_uid != os.getuid() or s.st_mode & 0o077:
                raise RulesError("integrity_failed")
            raw = f.read(limit+1)
        if len(raw) > limit:
            raise RulesError("integrity_failed")
        return raw

    @contextlib.contextmanager
    def _locked(self):
        import fcntl
        root = self._root_fd()
        binding = lock = None
        try:
            binding = self._dir(root, self.binding)
            lock = os.open(".lock", os.O_RDWR | os.O_CREAT | os.O_NOFOLLOW, 0o600, dir_fd=binding)
            self._check_owner(lock)
            s = os.fstat(lock)
            if not stat.S_ISREG(s.st_mode) or s.st_nlink != 1:
                raise RulesError("local_write_failed")
            fcntl.flock(lock, fcntl.LOCK_EX)
            yield binding
        finally:
            if lock is not None:
                os.close(lock)
            if binding is not None:
                os.close(binding)
            os.close(root)

    def _denial(self, binding):
        try:
            value = strict_json(self._read(binding, "denied.json", 512), 512)
        except FileNotFoundError:
            return None
        _keys(value, ("schema", "reason", "token"))
        if (value["schema"] != SCHEMA or not isinstance(value["reason"], str) or value["reason"] not in DENIAL_REASONS
                or not isinstance(value["token"], str) or not re.fullmatch(r"[0-9a-f]{32}", value["token"])):
            raise RulesError("integrity_failed")
        return value

    def denial_token(self):
        try:
            with self._locked() as binding:
                denied = self._denial(binding)
                return denied["token"] if denied else None
        except RulesError:
            raise
        except (OSError, ValueError, TypeError, KeyError):
            raise RulesError("integrity_failed") from None

    def mark_denied(self, reason):
        if reason not in DENIAL_REASONS:
            raise RulesError("integrity_failed")
        try:
            with self._locked() as binding:
                name = ".denied-" + os.urandom(16).hex()
                try:
                    self._write(binding, name, canonical(dict(schema=SCHEMA, reason=reason, token=os.urandom(16).hex())))
                    os.replace(name, "denied.json", src_dir_fd=binding, dst_dir_fd=binding)
                    os.fsync(binding)
                finally:
                    try: os.unlink(name, dir_fd=binding)
                    except FileNotFoundError: pass
        except RulesError:
            raise
        except OSError:
            raise RulesError("local_write_failed") from None

    def install(self, value, *, wall_ms=None, mono_ns=None, boot_id="", expected_denial=_UNSPECIFIED_DENIAL):
        offer, docs, overlays = validate_offer(value)
        wall_ms = int(time.time()*1000) if wall_ms is None else wall_ms
        mono_ns = time.monotonic_ns() if mono_ns is None else mono_ns
        if not isinstance(boot_id,str) or not re.fullmatch(r"[A-Za-z0-9._:-]{1,128}",boot_id):
            raise RulesError("clock_uncertain")
        if type(wall_ms) is not int or type(mono_ns) is not int or wall_ms<0 or mono_ns<0:
            raise RulesError("clock_uncertain")
        expires = _expires_ms(offer["valid_until"])
        if expires<wall_ms:
            raise RulesError("cache_expired")
        if expires>wall_ms+DAY_MS+60_000:
            raise RulesError("clock_uncertain")
        metadata = canonical(_metadata(offer))
        bundle = digest(CONTEXT_FORMAT+metadata)
        pointer = dict(binding=self.binding, cache_scope=offer["cache_scope"], manifest_hash=offer["manifest"]["manifest_sha256"],
                       bundle=bundle, wall_ms=wall_ms, mono_ns=mono_ns, boot_id=boot_id, valid_until=offer["valid_until"])
        try:
            with self._locked() as binding:
                denied = self._denial(binding)
                token = denied["token"] if denied else None
                if expected_denial is not _UNSPECIFIED_DENIAL and token != expected_denial:
                    raise RulesError(denied["reason"] if denied else "integrity_failed")
                with contextlib.ExitStack() as stack:
                    scope = self._dir(binding, offer["cache_scope"]); stack.callback(os.close, scope)
                    manifest = self._dir(scope, offer["manifest"]["manifest_sha256"]); stack.callback(os.close, manifest)
                    try:
                        existing = self._dir(manifest, bundle, create=False)
                    except FileNotFoundError:
                        existing = None
                    if existing is not None:
                        os.close(existing)
                        self._load_bundle(manifest, pointer)
                    else:
                        tmp = ".install-"+os.urandom(16).hex()
                        os.mkdir(tmp,0o700,dir_fd=manifest)
                        try:
                            temp = os.open(tmp, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW,dir_fd=manifest)
                            try:
                                for name, raw in docs.items(): self._write(temp, name, raw)
                                for name, raw in overlays.items(): self._write(temp, "overlay-"+name, raw)
                                self._write(temp, "snapshot.json", metadata)
                                self._write(temp, "effective-defaults.md", effective_text(offer, docs, overlays))
                                self._write(temp, ".committed", bundle.encode("ascii"))
                                os.fsync(temp)
                            finally:
                                os.close(temp)
                            os.rename(tmp, bundle, src_dir_fd=manifest, dst_dir_fd=manifest)
                            os.fsync(manifest)
                        finally:
                            try: shutil.rmtree(tmp,dir_fd=manifest)
                            except FileNotFoundError: pass
                    # Verify committed disk bytes before activating the pointer.
                    self._load_bundle(manifest,pointer)
                    name = ".pointer-"+os.urandom(16).hex()
                    try:
                        self._write(binding, name, canonical(pointer))
                        os.replace(name, "last-good.json", src_dir_fd=binding, dst_dir_fd=binding)
                        os.fsync(binding)
                        # Only a complete, authenticated installation may clear
                        # a known denial; a later denial has a different token.
                        if denied:
                            os.unlink("denied.json", dir_fd=binding)
                            os.fsync(binding)
                    finally:
                        try: os.unlink(name, dir_fd=binding)
                        except FileNotFoundError: pass
            path=str(Path(self.root)/self.binding/offer["cache_scope"]/offer["manifest"]["manifest_sha256"]/bundle/"effective-defaults.md")
            return offer,path
        except RulesError:
            raise
        except OSError:
            raise RulesError("local_write_failed") from None

    def _load_bundle(self, manifest, pointer):
        bundle = self._dir(manifest, pointer["bundle"], create=False)
        try:
            raw = self._read(bundle, "snapshot.json", RESPONSE_MAX)
            if digest(CONTEXT_FORMAT+raw) != pointer["bundle"] or self._read(bundle, ".committed", 64) != pointer["bundle"].encode("ascii"):
                raise RulesError("integrity_failed")
            offer = strict_json(raw)
            offer["valid_until"] = pointer["valid_until"]
            offer["files"] = {name:base64.b64encode(self._read(bundle,name,FILE_MAX)).decode("ascii") for name in NAMES}
            if "overlay" in offer:
                offer["overlay"]["files"] = {name:base64.b64encode(self._read(bundle,"overlay-"+name,FILE_MAX)).decode("ascii") for name in NAMES}
            offer, docs, overlays = validate_offer(offer)
            if offer["cache_scope"] != pointer["cache_scope"] or offer["manifest"]["manifest_sha256"] != pointer["manifest_hash"]:
                raise RulesError("integrity_failed")
            if self._read(bundle,"effective-defaults.md",2*FILE_MAX+8192) != effective_text(offer,docs,overlays):
                raise RulesError("integrity_failed")
            return offer
        finally:
            os.close(bundle)

    def load(self, *, offline, wall_ms=None, mono_ns=None, boot_id="", include_age=False):
        wall_ms = int(time.time()*1000) if wall_ms is None else wall_ms
        mono_ns = time.monotonic_ns() if mono_ns is None else mono_ns
        try:
            with self._locked() as binding:
                if offline:
                    denied = self._denial(binding)
                    if denied:
                        raise RulesError(denied["reason"])
                pointer = strict_json(self._read(binding,"last-good.json",4096),4096)
                _keys(pointer,("binding","cache_scope","manifest_hash","bundle","wall_ms","mono_ns","boot_id","valid_until"))
                if pointer["binding"] != self.binding: raise RulesError("scope_changed")
                for key in ("cache_scope","manifest_hash","bundle"):
                    if not isinstance(pointer[key],str) or not HASH.fullmatch(pointer[key]): raise RulesError("integrity_failed")
                if (type(pointer["wall_ms"]) is not int or type(pointer["mono_ns"]) is not int
                        or min(pointer["wall_ms"],pointer["mono_ns"])<0
                        or not isinstance(pointer["boot_id"],str) or not 1<=len(pointer["boot_id"])<=128): raise RulesError("integrity_failed")
                expires = _expires_ms(pointer["valid_until"])
                if offline:
                    if not boot_id or boot_id != pointer["boot_id"]: raise RulesError("clock_uncertain")
                    age = wall_ms-pointer["wall_ms"]; elapsed = (mono_ns-pointer["mono_ns"])//1_000_000
                    if age<0 or elapsed<0 or abs(age-elapsed)>300_000: raise RulesError("clock_uncertain")
                    if age>DAY_MS or elapsed>DAY_MS or wall_ms>expires: raise RulesError("cache_expired")
                with contextlib.ExitStack() as stack:
                    scope=self._dir(binding,pointer["cache_scope"],create=False);stack.callback(os.close,scope)
                    manifest=self._dir(scope,pointer["manifest_hash"],create=False);stack.callback(os.close,manifest)
                    offer=self._load_bundle(manifest,pointer)
                path=str(Path(self.root)/self.binding/pointer["cache_scope"]/pointer["manifest_hash"]/pointer["bundle"]/"effective-defaults.md")
                return (offer,path,max(0,(wall_ms-pointer["wall_ms"])//1000)) if include_age else (offer,path)
        except FileNotFoundError:
            raise RulesError("no_cache") from None
        except RulesError:
            raise
        except (OSError,ValueError,TypeError,KeyError):
            raise RulesError("integrity_failed") from None

    def verify_pin(self, value, path):
        """Revalidate this launch's immutable pin, even after another writer wins."""
        value,_,_=validate_offer(value)
        pointer=dict(cache_scope=value["cache_scope"],manifest_hash=value["manifest"]["manifest_sha256"],
                     bundle=digest(CONTEXT_FORMAT+canonical(_metadata(value))),valid_until=value["valid_until"])
        expected=str(Path(self.root)/self.binding/pointer["cache_scope"]/pointer["manifest_hash"]/pointer["bundle"]/"effective-defaults.md")
        if path!=expected: raise RulesError("integrity_failed")
        try:
            with self._locked() as binding, contextlib.ExitStack() as stack:
                scope=self._dir(binding,pointer["cache_scope"],create=False);stack.callback(os.close,scope)
                manifest=self._dir(scope,pointer["manifest_hash"],create=False);stack.callback(os.close,manifest)
                verified=self._load_bundle(manifest,pointer)
                if verified!=value: raise RulesError("integrity_failed")
            _,docs,overlays=validate_offer(verified)
            return effective_text(verified,docs,overlays).decode("utf-8")
        except RulesError: raise
        except (OSError,ValueError,TypeError,KeyError): raise RulesError("integrity_failed") from None
