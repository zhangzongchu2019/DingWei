#!/usr/bin/env python3
"""S-EXTSEAT-DEDUP-A 交件核验：产品/测试按 Git 对象核 SHA；证据按 SHA256SUMS 核；范围核。
用法：python3 docs/reviews/extseat-dedup-a/VERIFY.py（在仓库工作树内任意位置，或传仓库根为第一参数）。
"""
import hashlib
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = sys.argv[1] if len(sys.argv) > 1 else os.path.abspath(os.path.join(HERE, "..", "..", ".."))
REL = os.path.relpath(HERE, ROOT)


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
    knives = [rel for rel in listed if rel.startswith("evidence/knife-K") and rel.endswith(".log")]
    if len(knives) != 14:
        fail("expected 14 knife logs, found %d" % len(knives))
    rework_knives = [rel for rel in listed if rel.startswith("evidence/rework-final/knife-K") and rel.endswith(".log")]
    if len(rework_knives) != 15:
        fail("expected 15 rework-final knife logs, found %d" % len(rework_knives))
    for sub, want in (("evidence/rework", 14), ("evidence/rework-final", 15)):
        sp = os.path.join(HERE, sub, "alpha-knives-summary.json")
        with open(sp, encoding="utf-8") as sf:
            summ = json.load(sf)
        if len(summ) != want or any(x["verdict"] != "OK" for x in summ):
            fail("rework knife summary bad: " + sub)
    f3_knives = [rel for rel in listed if rel.startswith("evidence/rework-f3/knife-K") and rel.endswith(".log")]
    if len(f3_knives) != 2:
        fail("expected 2 rework-f3 knife logs, found %d" % len(f3_knives))
    with open(os.path.join(HERE, "evidence/rework-f3/f3-knives-summary.json"), encoding="utf-8") as sf:
        summ = json.load(sf)
    if len(summ) != 2 or any(x["verdict"] != "OK" for x in summ):
        fail("rework-f3 knife summary bad")
    f4_knives = [rel for rel in listed if rel.startswith("evidence/rework-f4/knife-K") and rel.endswith(".log")]
    if len(f4_knives) != 1:
        fail("expected 1 rework-f4 knife log, found %d" % len(f4_knives))
    with open(os.path.join(HERE, "evidence/rework-f4/f4-knives-summary.json"), encoding="utf-8") as sf:
        summ = json.load(sf)
    if len(summ) != 1 or any(x["verdict"] != "OK" for x in summ):
        fail("rework-f4 knife summary bad")
    print(
        "VERIFY_OK head=%s products=%d tests=%d raw_files=%d mutations=%d rework_mutations=%d f3_mutations=%d f4_mutations=%d scope_changed=%d"
        % (head, counts["products"], counts["tests"], len(listed), len(knives), len(rework_knives), len(f3_knives), len(f4_knives), len(changed))
    )


if __name__ == "__main__":
    main()
