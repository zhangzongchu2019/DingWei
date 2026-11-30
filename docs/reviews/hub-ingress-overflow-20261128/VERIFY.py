#!/usr/bin/env python3
"""离线核对证据、Git对象、第一段新增范围与固定测试源；不接生产。"""
import hashlib
import json
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parents[3]
HERE = Path(__file__).resolve().parent
BASE = "3ee430cfc95f11b1543e060eb227d0e4793241aa"
SOURCE = "894053a7deaed4d29c3a49927cefc6193334927c"

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)

def need(condition, message):
    if not condition:
        raise SystemExit("VERIFY_FAIL " + message)

names = []
for line in (HERE / "SHA256SUMS").read_text().splitlines():
    digest, relative = line.split("  ", 1)
    path = HERE / relative
    need(path.resolve().is_relative_to(HERE), "unsafe manifest path")
    need(hashlib.sha256(path.read_bytes()).hexdigest() == digest, "file SHA: " + relative)
    head_bytes = git("show", "HEAD:" + str(path.relative_to(ROOT)))
    need(hashlib.sha256(head_bytes).hexdigest() == digest, "Git SHA: " + relative)
    names.append(relative)
need("VERIFY.py" in names and "GATES.json" in names and "REPORT.md" in names, "manifest completeness")
tracked = {str(Path(p).relative_to(HERE.relative_to(ROOT))) for p in git("ls-tree", "-r", "--name-only", "HEAD", "--", str(HERE.relative_to(ROOT))).decode().splitlines()}
need(len(set(names)) == len(names) and set(names) == tracked - {"SHA256SUMS"}, "manifest does not cover exact Git file inventory")
for item in json.loads((HERE / "MANIFEST.json").read_text())["files"]:
    path = HERE / item["file"]
    need(item["file"] in names and path.stat().st_size == item["bytes"] and hashlib.sha256(path.read_bytes()).hexdigest() == item["sha256"], "original raw file mismatch")
for filename in ["internal/m8/ingress_overflow_probe_test.go", "tools/hub-ingress-overflow/run-probes.py"]:
    need(git("show", "HEAD:"+filename) == git("show", SOURCE+":"+filename), "test source changed: " + filename)
allowed = ("openspec/changes/hub-ingress-overflow/", "docs/reviews/hub-ingress-overflow-20261128/")
for line in git("diff", "--name-status", BASE, "HEAD").decode().splitlines():
    status, filename = line.split("\t", 1)
    need(status == "A", "existing file modified: " + line)
    need(filename in ["internal/m8/ingress_overflow_probe_test.go", "tools/hub-ingress-overflow/run-probes.py"] or filename.startswith(allowed), "unexpected scope: " + filename)
for line in git("diff", "--name-only", SOURCE, "HEAD").decode().splitlines():
    need(line.startswith(allowed), "post-gate execution source changed: " + line)
gates = json.loads((HERE / "GATES.json").read_text())
for mode in ["canonical", "measure", "controls"]:
    need(gates[mode]["rc"] == 0 and gates[mode]["source"] == SOURCE, "wrong gate source/result: " + mode)
need(gates["red"]["source"] == SOURCE and gates["red"]["rc"] == 1, "wrong red source/result")
red = (HERE / "evidence/source-final/red.log").read_text()
need("HIO-S001:" in red and "[build failed]" not in red and "delivered=false overflow=true ended=true" in red, "red not on required business assertion")
need("BUILD_TESTS_OK helper_profiles=2 python=27 shell=2" in (HERE / "evidence/source-final/canonical.log").read_text(), "canonical incomplete")
need(gates["strict"]["rc"] == 0, "strict failed")
print(f"VERIFY_OK sha_files={len(names)} Git_objects=verified scope=additions_only runtime_unchanged=True expected_business_red=True")
