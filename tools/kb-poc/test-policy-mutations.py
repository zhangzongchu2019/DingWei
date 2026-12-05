#!/usr/bin/env python3
"""Go overlays only: seven path-gate removals must fail their business tests."""
import json
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
SOURCE = ROOT / "internal/kbpoc/policy.go"
CASES = [
    ("ref", "if !approvedRef(ref) {", "if false {", "TestApprovedRefMatrix", "unapproved ref admitted"),
    ("raw", "if strings.EqualFold(segment, ExcludedRawDirectory) {", "if false {", "TestRawAtEveryDepth", "raw admitted"),
    ("evidence", "if !approvedEvidenceName(base) {", "if false {", "TestEvidenceNamesOnly", "evidence scope widened"),
    ("tasks", "if ref == RefTasks {", "if false {", "TestTasksRunbooksOnly", "tasks scope widened"),
    ("mode", "if mode != ModeFile && mode != ModeExecutable {", "if false {", "TestGitModes", "unsafe Git mode admitted"),
    ("sensitive", "if forbiddenSegment(segment) {", "if false {", "TestSensitivePathsBeforeEvidence", "sensitive path admitted"),
    ("canonical", "if !canonicalGitPath(p) {", "if false {", "TestCanonicalGitPath", "noncanonical Git path admitted"),
]


def main():
    original = SOURCE.read_text()
    records = []
    for name, old, new, test, red in CASES:
        if original.count(old) != 1:
            raise RuntimeError(f"{name}: mutation anchor count must equal 1")
        with tempfile.TemporaryDirectory(prefix="kbk-cut-") as d:
            d = Path(d)
            mutant = d / "policy.go"
            mutant.write_text(original.replace(old, new, 1))
            overlay = d / "overlay.json"
            overlay.write_text(json.dumps({"Replace": {str(SOURCE): str(mutant)}}))
            result = subprocess.run(["go", "test", f"-overlay={overlay}", "-count=1", "-run", f"^{test}$", "."],
                                    cwd=SOURCE.parent, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        print(f"KNIFE {name} rc={result.returncode}\n{result.stdout}", flush=True)
        if result.returncode != 1 or red not in result.stdout:
            raise RuntimeError(f"{name}: missing expected business red {red!r}")
        records.append({"name": name, "rc": result.returncode, "red": red})
    restored = subprocess.run(["go", "test", "-count=1", "./internal/kbpoc"], cwd=ROOT)
    if restored.returncode:
        return restored.returncode
    print("MUTATIONS_OK " + json.dumps(records), flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
