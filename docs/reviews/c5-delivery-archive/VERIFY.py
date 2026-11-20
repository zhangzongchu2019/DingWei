#!/usr/bin/env python3
"""S-C5-ARCHIVE 交件核验：产品/测试按 Git 对象核 SHA；证据按 SHA256SUMS 核；范围核。
用法：python3 docs/reviews/c5-delivery-archive/VERIFY.py（在仓库工作树内任意位置，或传仓库根为第一参数）。
"""
import hashlib
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = sys.argv[1] if len(sys.argv) > 1 else os.path.abspath(os.path.join(HERE, "..", "..", ".."))


def git(*args):
    return subprocess.check_output(["git", "-C", ROOT] + list(args))


def fail(msg):
    print("VERIFY_FAIL: " + msg)
    sys.exit(1)


def main():
    with open(os.path.join(HERE, "product-manifest.json"), encoding="utf-8") as fh:
        manifest = json.load(fh)
    head = git("rev-parse", "HEAD").decode().strip()
    counts = {}
    for kind in ("products", "tests"):
        for entry in manifest[kind]:
            data = git("show", "HEAD:" + entry["path"])
            actual = hashlib.sha256(data).hexdigest()
            if actual != entry["sha256"]:
                fail("%s %s sha mismatch: manifest=%s git=%s" % (kind, entry["path"], entry["sha256"], actual))
        counts[kind] = len(manifest[kind])
    declared = {e["path"] for k in ("products", "tests") for e in manifest[k]}
    changed = git("diff", "--name-only", manifest["design_freeze"], head).decode().splitlines()
    for path in changed:
        if path in declared:
            continue
        if path.startswith("docs/") or path.startswith("openspec/"):
            continue
        fail("out-of-scope change since design freeze: " + path)
    missing = declared - set(changed)
    if missing:
        fail("declared files not changed since design freeze: %s" % sorted(missing))
    sums_path = os.path.join(HERE, "SHA256SUMS")
    listed = {}
    with open(sums_path, encoding="utf-8") as fh:
        for line in fh:
            line = line.rstrip("\n")
            if not line:
                continue
            digest, rel = line.split("  ", 1)
            rel = rel.lstrip("./")
            target = os.path.join(HERE, rel)
            if not os.path.isfile(target):
                fail("SHA256SUMS entry missing on disk: " + rel)
            with open(target, "rb") as tf:
                actual = hashlib.sha256(tf.read()).hexdigest()
            if actual != digest:
                fail("SHA256SUMS mismatch: " + rel)
            listed[rel] = digest
    on_disk = set()
    for base, _dirs, files in os.walk(HERE):
        for name in files:
            rel = os.path.relpath(os.path.join(base, name), HERE)
            if rel == "SHA256SUMS":
                continue
            on_disk.add(rel)
    uncovered = on_disk - set(listed)
    if uncovered:
        fail("files not covered by SHA256SUMS: %s" % sorted(uncovered))
    knives = sorted(rel for rel in listed if rel.startswith("evidence/knife-K") and rel.endswith(".log"))
    want_knives = ["evidence/knife-K%d.log" % n for n in (1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12)]
    if knives != sorted(want_knives):
        fail("expected 11 knife logs K1-K8/K10/K11/K12, found %s" % knives)
    with open(os.path.join(HERE, "evidence", "c5-knives-summary.json"), encoding="utf-8") as sf:
        summ = json.load(sf)
    if len(summ) != 11 or any(x["verdict"] != "OK" for x in summ):
        fail("knife summary bad: %s" % [x["knife"] for x in summ if x["verdict"] != "OK"])
    rc_files = [
        "store-archive-count3.rc", "m8-archive-count3.rc", "cmd-archive-count3.rc",
        "store-full-count1.rc", "focused-race.rc", "c5-knives.rc", "m8-full-count1.rc",
        "browser-full.rc", "build-tests.rc", "openspec-strict-all-final.rc", "openspec-strict-change-final.rc",
    ]
    for rc in rc_files:
        if not os.path.isfile(os.path.join(HERE, "evidence", rc)):
            fail("gate rc file missing: " + rc)
    for marker in ("gates.start", "gates.end", "gates-head.txt"):
        if not os.path.isfile(os.path.join(HERE, "evidence", marker)):
            fail("gate marker missing: " + marker)
    print(
        "VERIFY_OK head=%s products=%d tests=%d raw_files=%d mutations=%d scope_changed=%d"
        % (head, counts["products"], counts["tests"], len(listed), len(knives), len(changed))
    )


if __name__ == "__main__":
    main()
