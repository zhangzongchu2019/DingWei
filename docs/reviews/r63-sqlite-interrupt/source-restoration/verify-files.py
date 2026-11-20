#!/usr/bin/env python3
"""Compare the restored module tree with its official Go module zip."""
import sys
import zipfile
from pathlib import Path


def main():
    if len(sys.argv) != 3:
        raise SystemExit("usage: verify-files.py official-v1.34.1.zip module-source-dir")
    archive = Path(sys.argv[1])
    source = Path(sys.argv[2])
    prefix = "modernc.org/sqlite@v1.34.1/"
    allowed_differences = {"sqlite.go", "func_test.go"}
    upstream = {}
    with zipfile.ZipFile(archive) as z:
        for name in z.namelist():
            if not name.startswith(prefix) or name.endswith("/"):
                continue
            rel = name[len(prefix):]
            upstream[rel] = z.read(name)

    local_paths = {p.relative_to(source).as_posix() for p in source.rglob("*") if p.is_file()}
    upstream_paths = set(upstream)
    missing = sorted(upstream_paths - local_paths)
    extra = sorted(local_paths - upstream_paths)
    if missing:
        raise SystemExit(f"missing files ({len(missing)}): {missing[:20]}")

    identical = []
    different = []
    for rel, expected in upstream.items():
        actual = (source / rel).read_bytes()
        if actual == expected:
            identical.append(rel)
        else:
            different.append(rel)
    if set(different) != allowed_differences:
        raise SystemExit(f"unexpected byte differences: {different}")
    if extra != ["UPSTREAM-SOURCE.md"]:
        raise SystemExit(f"unexpected extra files ({len(extra)}): {extra[:20]}")
    print(f"upstream_files={len(upstream)} byte_identical={len(identical)} approved_patch_differences={len(different)} extra_provenance_files={len(extra)}")
    print("patch_differences=" + ",".join(sorted(different)))
    print("extra_files=" + ",".join(extra))


if __name__ == "__main__":
    main()
