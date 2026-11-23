#!/usr/bin/env python3
"""仅本地重核证据，不访问生产或网络。"""
import gzip, hashlib, json
from pathlib import Path
root = Path(__file__).resolve().parent
for line in (root / "SHA256SUMS").read_text().splitlines():
    digest, name = line.split("  ", 1)
    assert hashlib.sha256((root / name).read_bytes()).hexdigest() == digest, name
rows = json.loads((root / "evidence/GATES.json").read_text())
assert {r["name"] for r in rows} == {"canonical", "cmd-workpulse", "internal-m8", "internal-store"}
assert all(r["rc"] == 0 for r in rows)
knives = json.loads((root / "evidence/KNIVES.json").read_text())
assert len(knives) == 5
for row in knives:
    assert row["assertion_matched"], row
    assert row["rc"] == (1 if row["expected_red"] else 0), row
    path = root / "evidence" / (row["name"] + ".log.gz")
    txt = gzip.open(path, "rt").read()
    if row["expected_red"]:
        assert row["expected_red"] in txt
assert "57 passed, 0 failed" in gzip.open(root / "evidence/openspec-strict.log.gz", "rt").read()
print("R64A_EVIDENCE_OK gates=4 knives=3 restores=2 openspec=57/0 sha256=all")
