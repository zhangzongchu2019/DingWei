"""External lite installation preparation; no CLI, service or activation side effects.

The release renderer embeds this source and its stdlib dependencies in a trusted
installer. Never import a verifier from an as-yet unverified downloaded archive.
"""
from __future__ import annotations

import argparse
import base64
import datetime as dt
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request

from .default_rules import RulesError, UTC, canonical, strict_json

TOFU_NOTICE = "首次安装信任下载源，若下载源已失陷则首次安装不设防"
HARDENING_NOTICE = "可选加固：先从独立可信公告核验安装入口摘要，再执行"
MAX_PACKAGE = 32 * 1024 * 1024
SPKI_PREFIX = bytes.fromhex("302a300506032b6570032100")
VERSION = re.compile(r"[0-9]+(?:\.[0-9]+){3}")
SHA = re.compile(r"[0-9a-f]{64}")


class InstallError(ValueError):
    pass


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def public_der(pem):
    try:
        lines = pem.decode("ascii").strip().splitlines()
        if lines[0] != "-----BEGIN PUBLIC KEY-----" or lines[-1] != "-----END PUBLIC KEY-----":
            raise ValueError()
        der = base64.b64decode("".join(lines[1:-1]), validate=True)
        if len(der) != 44 or not der.startswith(SPKI_PREFIX):
            raise ValueError()
        return der
    except (UnicodeError, ValueError, IndexError):
        raise InstallError("root_invalid") from None


def openssl_verify(executable, key, message, signature):
    public_der(key)
    if len(signature) != 64:
        return False
    with tempfile.TemporaryDirectory(prefix="lite-signature-") as directory:
        root = Path(directory)
        for name, data in (("root.pub", key), ("message", message), ("signature", signature)):
            (root / name).write_bytes(data)
        try:
            result = subprocess.run(
                [executable, "pkeyutl", "-verify", "-pubin", "-inkey", str(root / "root.pub"),
                 "-rawin", "-in", str(root / "message"), "-sigfile", str(root / "signature")],
                env={"PATH": os.defpath, "OPENSSL_CONF": os.devnull, "LC_ALL": "C"},
                stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=10)
            return result.returncode == 0
        except (OSError, subprocess.SubprocessError):
            return False


def verifier_tool():
    executable = shutil.which("openssl")
    if not executable:
        raise InstallError("prerequisite_unavailable: OpenSSL Ed25519")
    # Public RFC8032 test vector 2; no private key and no custom crypto.
    der = SPKI_PREFIX + bytes.fromhex("3d4017c3e843895a92b70aa74d1b7ebc9c982ccf2ec4968cc0cd55f12af4660c")
    pem = b"-----BEGIN PUBLIC KEY-----\n" + base64.b64encode(der) + b"\n-----END PUBLIC KEY-----\n"
    signature = bytes.fromhex(
        "92a009a9f0d4cab8720e820b5f642540a2b27b5416503f8fb3762223ebdb69da"
        "085ac1e43e15996e458f3613d0f11d8c387b2eaeb4302aeeb00d291612bb0c00")
    if not openssl_verify(executable, pem, b"\x72", signature):
        raise InstallError("prerequisite_unavailable: OpenSSL Ed25519")
    return executable


def private_directory(path):
    try:
        path.mkdir(mode=0o700)
    except FileExistsError:
        pass
    info = path.lstat()
    if not stat.S_ISDIR(info.st_mode) or info.st_uid != os.getuid() or stat.S_IMODE(info.st_mode) != 0o700:
        raise InstallError("unsafe_install_directory")


def owned_read(path, limit, mode=None):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    try:
        info = os.fstat(fd)
        if (not stat.S_ISREG(info.st_mode) or info.st_uid != os.getuid() or info.st_nlink != 1
                or info.st_size > limit or (mode is not None and stat.S_IMODE(info.st_mode) != mode)):
            raise InstallError("unsafe_local_file")
        with os.fdopen(fd, "rb", closefd=False) as source:
            raw = source.read(limit + 1)
        if len(raw) > limit:
            raise InstallError("file_too_large")
        return raw
    finally:
        os.close(fd)


def pinned_root(install_root, bootstrap_root):
    trust = install_root / "trust"
    if os.path.lexists(trust):
        private_directory(trust)
        # Once installed, ignore any root supplied by a later download.
        key = owned_read(trust / "root.pub", 256, 0o444)
    else:
        key = bootstrap_root
    public_der(key)
    return key


def validate_catalog(raw, signature, key, executable, platform, now):
    try:
        catalog = strict_json(raw, limit=65536)
        required = {"format", "version", "platform", "url", "sha256", "min_version",
                    "sequence", "issued_at", "valid_until", "source_commit"}
        if set(catalog) != required or catalog["format"] != "dingwei-lite-catalog/v1":
            raise ValueError()
        if not openssl_verify(executable, key, canonical(catalog), signature):
            raise InstallError("signature_invalid")
        if (not isinstance(catalog["version"], str) or len(catalog["version"]) > 63 or not VERSION.fullmatch(catalog["version"])
                or not isinstance(catalog["min_version"], str) or not VERSION.fullmatch(catalog["min_version"])
                or catalog["platform"] != platform or platform not in ("linux", "darwin")
                or not isinstance(catalog["sha256"], str) or not SHA.fullmatch(catalog["sha256"])
                or not isinstance(catalog["source_commit"], str)
                or not re.fullmatch(r"[0-9a-f]{40}", catalog["source_commit"])
                or type(catalog["sequence"]) is not int or not 0 < catalog["sequence"] < 2**63):
            raise ValueError()
        times = []
        for name in ("issued_at", "valid_until"):
            value = catalog[name]
            if not isinstance(value, str) or not UTC.fullmatch(value):
                raise ValueError()
            times.append(dt.datetime.fromisoformat(value[:-1] + "+00:00").timestamp())
        issued, expires = times
        if not issued <= now < expires or not 0 < expires - issued <= 14 * 86400:
            raise InstallError("catalog_expired_or_clock_uncertain")
        public_url(catalog["url"])
        return catalog
    except (RulesError, TypeError, ValueError, OverflowError) as error:
        if isinstance(error, InstallError):
            raise
        raise InstallError("catalog_invalid") from None


def public_url(url):
    try:
        if not isinstance(url, str) or not url.isascii() or any(ord(x) <= 32 or ord(x) == 127 for x in url):
            raise ValueError()
        value = urllib.parse.urlsplit(url)
        if (value.scheme != "https" or not value.hostname or value.username is not None
                or value.password is not None or value.query or value.fragment):
            raise ValueError()
        return value.scheme, value.hostname.lower(), value.port or 443
    except (TypeError, ValueError):
        raise InstallError("public_url_invalid") from None


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        raise InstallError("redirect_denied")


def download(url, limit):
    public_url(url)
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    deadline, chunks, size = time.monotonic() + 60, [], 0
    try:
        request = urllib.request.Request(url, headers={"User-Agent": "DingWei-lite-install/1"})
        with opener.open(request, timeout=15) as response:
            if time.monotonic() > deadline:
                raise InstallError("download_limit")
            if response.status != 200:
                raise InstallError("download_failed")
            while True:
                chunk = response.read(65536)
                if time.monotonic() > deadline:
                    raise InstallError("download_limit")
                if not chunk:
                    break
                size += len(chunk)
                if size > limit or time.monotonic() > deadline:
                    raise InstallError("download_limit")
                chunks.append(chunk)
        return b"".join(chunks)
    except (OSError, urllib.error.URLError):
        raise InstallError("download_failed") from None


def create_file(path, raw, mode=0o600):
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, mode)
    try:
        with os.fdopen(fd, "wb", closefd=False) as target:
            target.write(raw)
            target.flush()
            os.fsync(target.fileno())
        os.fchmod(fd, mode)
    finally:
        os.close(fd)


def prepare(home, bootstrap_root, catalog_raw, signature, artifact, *, platform=None, now=None):
    from helper_update_package import PackageError, verify
    executable = verifier_tool()
    install_root = Path(home) / ".dingwei-lite"
    private_directory(install_root)
    lock = os.open(install_root / "install.lock", os.O_RDWR | os.O_CREAT | os.O_NOFOLLOW, 0o600)
    try:
        info = os.fstat(lock)
        if (not stat.S_ISREG(info.st_mode) or info.st_uid != os.getuid()
                or info.st_nlink != 1 or stat.S_IMODE(info.st_mode) != 0o600):
            raise InstallError("unsafe_install_lock")
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            raise InstallError("installation_busy") from None
        key = pinned_root(install_root, bootstrap_root)
        catalog = validate_catalog(catalog_raw, signature, key, executable,
                                   platform or sys.platform, time.time() if now is None else now)
        # Snapshot caller input before hashing or parsing; never re-open it after verification.
        blob = owned_read(Path(artifact), MAX_PACKAGE)
        if digest(blob) != catalog["sha256"]:
            raise InstallError("package_sha256_mismatch")
        with tempfile.TemporaryDirectory(prefix=".prepare-", dir=install_root) as directory:
            stage = Path(directory)
            snapshot = stage / "package.tgz"
            create_file(snapshot, blob)
            try:
                manifest, files = verify(snapshot)  # Outer digest already checked on this private snapshot.
            except (PackageError, OSError, ValueError):
                raise InstallError("package_invalid") from None
            if (manifest.get("profile") != "lite" or manifest["version"] != catalog["version"]
                    or manifest["platform"] != catalog["platform"] or manifest["commit"] != catalog["source_commit"]):
                raise InstallError("package_catalog_mismatch")
            destination = install_root / catalog["version"]
            if os.path.lexists(destination):
                raise InstallError("version_already_prepared")
            tree = stage / "release"
            tree.mkdir(mode=0o700)
            for name, content in sorted(files.items()):
                path = tree / name  # verify() has already rejected links, traversal and unknown paths.
                path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
                create_file(path, content, 0o644)
            receipt = dict(status="prepared", version=catalog["version"], source_commit=manifest["commit"],
                           sequence=catalog["sequence"], sha256=catalog["sha256"], root_sha256=digest(public_der(key)))
            create_file(tree / "LITE-PREPARED.json", canonical(receipt))
            trust = install_root / "trust"
            if not os.path.lexists(trust):
                # No package code is run; publish the fixed root only after all validation.
                with tempfile.TemporaryDirectory(prefix=".trust-", dir=install_root) as temp_trust:
                    create_file(Path(temp_trust) / "root.pub", key, 0o444)
                    os.rename(temp_trust, trust)
            os.rename(tree, destination)
            return receipt
    finally:
        os.close(lock)


def verify_and_execute(installer, expected_sha, argv=()):
    """This verifier itself must already be trusted independently of the candidate."""
    raw = owned_read(Path(installer), 2 * 1024 * 1024)
    if not SHA.fullmatch(expected_sha) or digest(raw) != expected_sha:
        raise InstallError("installer_sha256_mismatch")
    # Execute the verified snapshot, not a pathname susceptible to replacement.
    return subprocess.run(["/bin/sh", "-s", "--", *argv], input=raw, check=False).returncode


def main(bootstrap_root, argv=None):
    print(TOFU_NOTICE + "；" + HARDENING_NOTICE, file=sys.stderr)
    parser = argparse.ArgumentParser(description="L01 安装准备；不启动CLI/服务或激活current")
    parser.add_argument("--catalog")
    parser.add_argument("--signature")
    parser.add_argument("--package")
    parser.add_argument("--catalog-url")
    parser.add_argument("--verify-installer")
    parser.add_argument("--installer-sha256")
    args, rest = parser.parse_known_args(argv)
    try:
        if args.verify_installer:
            if not args.installer_sha256:
                raise InstallError("independent_installer_digest_required")
            return verify_and_execute(args.verify_installer, args.installer_sha256, rest)
        if rest:
            parser.error("unexpected arguments")
        if args.catalog_url:
            if any((args.catalog, args.signature, args.package)):
                parser.error("choose local files or catalog URL")
            executable = verifier_tool()
            root = Path.home() / ".dingwei-lite"
            # Do not follow an existing unsafe root even for the initial network read.
            private_directory(root)
            key = pinned_root(root, bootstrap_root)
            raw = download(args.catalog_url, 65536)
            signature = download(args.catalog_url + ".sig", 64)
            catalog = validate_catalog(raw, signature, key, executable, sys.platform, time.time())
            if public_url(catalog["url"]) != public_url(args.catalog_url):
                raise InstallError("package_origin_denied")
            with tempfile.TemporaryDirectory(prefix="lite-download-") as directory:
                artifact = Path(directory) / "package.tgz"
                create_file(artifact, download(catalog["url"], MAX_PACKAGE))
                receipt = prepare(Path.home(), bootstrap_root, raw, signature, artifact)
        else:
            if not all((args.catalog, args.signature, args.package)):
                parser.error("supply catalog/signature/package, or catalog-url")
            receipt = prepare(Path.home(), bootstrap_root,
                              owned_read(Path(args.catalog), 65536), owned_read(Path(args.signature), 64),
                              Path(args.package))
        print(json.dumps(receipt, sort_keys=True))
        return 0
    except (InstallError, OSError, ValueError) as error:
        # Fixed codes only: never print downloaded fields, paths or package data.
        code = str(error) if isinstance(error, InstallError) else "local_install_failed"
        print("LITE_INSTALL_REJECTED " + code, file=sys.stderr)
        return 1
