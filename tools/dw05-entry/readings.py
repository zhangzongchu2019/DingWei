#!/usr/bin/env python3
"""0.5 Hub 入口的机读数字 —— 件里的数一律从这里抄，不手写。

用法（仓根执行，普通用户）：
    python3 tools/dw05-entry/readings.py

打印：新增文件与各自 sha256、行数、导出符号清单与个数、用例清单与条数、
三个环境变量名与默认值、路由面条数、六条要求各自的用例名。
"""

import hashlib
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
FILES = [
    "cmd/dw05hub/main.go",
    "internal/dw05hub/entry.go",
    "internal/dw05hub/entry_test.go",
    "internal/dw05hub/umask_unix.go",
    "internal/dw05hub/umask_other.go",
    "tools/dw05-entry/mutations.py",
    "tools/dw05-entry/readings.py",
]
ENTRY = ROOT / "internal/dw05hub/entry.go"
TESTS = ROOT / "internal/dw05hub/entry_test.go"


def go(*args):
    return subprocess.run(["go", *args], cwd=ROOT, capture_output=True,
                          text=True, check=False)


def main():
    print("== 新增文件（sha256 / 行数 / 字节数）==")
    for rel in FILES:
        p = ROOT / rel
        if not p.exists():
            print(f"{rel}\tMISSING")
            continue
        data = p.read_bytes()
        print(f"{rel}\tsha256={hashlib.sha256(data).hexdigest()}"
              f"\tlines={data.decode('utf-8').count(chr(10))}\tbytes={len(data)}")
    print(f"files_added={len(FILES)}")

    print("\n== internal/dw05hub 的导出面（go doc）==")
    doc = go("doc", "-all", "./internal/dw05hub")
    symbols = sorted(set(re.findall(
        r"^(?:func|type|const|var)\s+(?:\([^)]*\)\s*)?([A-Z]\w*)",
        doc.stdout, re.M)))
    for s in symbols:
        print(f"exported\t{s}")
    print(f"exported_symbols={len(symbols)}")

    print("\n== 用例清单（go test -list）==")
    listed = go("test", "-list", ".*", "./internal/dw05hub/...")
    cases = sorted(l.strip() for l in listed.stdout.splitlines()
                   if l.strip().startswith("Test"))
    for c in cases:
        print(f"case\t{c}")
    print(f"test_cases={len(cases)}")

    print("\n== 六条接口要求 ↔ 用例 ==")
    src = TESTS.read_text(encoding="utf-8")
    codes = re.findall(r'^\tcode(R\d)\s*=\s*"([^"]+)"\s*//\s*(.*)$', src, re.M)
    mapping = []
    for num, code, desc in codes:
        names = re.findall(rf"^func (Test{num}_\w+)\(", src, re.M)
        mapping.append((num, code, desc, names))
        print(f"{code}\tcases={len(names)}\t{','.join(names) or 'NONE'}\t{desc}")
    print(f"requirements={len(mapping)} "
          f"requirements_with_case={sum(1 for m in mapping if m[3])} "
          f"requirements_without_case={sum(1 for m in mapping if not m[3])}")

    print("\n== 三个环境变量与镜像默认值（从源码取）==")
    for name, pat in (("EnvAddr", r'EnvAddr\s*=\s*"([^"]+)"'),
                      ("EnvDBPath", r'EnvDBPath\s*=\s*"([^"]+)"'),
                      ("EnvStateDir", r'EnvStateDir\s*=\s*"([^"]+)"'),
                      ("DefaultAddr", r'DefaultAddr\s*=\s*"([^"]+)"'),
                      ("DefaultDBPath", r'DefaultDBPath\s*=\s*"([^"]+)"'),
                      ("DefaultStateDir", r'DefaultStateDir\s*=\s*"([^"]+)"')):
        m = re.search(pat, ENTRY.read_text(encoding="utf-8"))
        print(f"{name}\t{m.group(1) if m else 'MISSING'}")

    print("\n== 路由面（从 R6 用例的表里取）==")
    table = re.search(r"cases := \[\]struct \{.*?\n\t\}\{\n(.*?)\n\t\}\n",
                      src, re.S)
    rows = re.findall(r'\{"([^"]+)",\s*http\.(Status\w+)', table.group(1) if table else "")
    for path, status in rows:
        print(f"route\t{path}\t{status}")
    print(f"route_readings={len(rows)}")

    print("\n== go list 读数（与 build-hub.sh 同一判法）==")
    name = go("list", "-e", "-f", "{{.Name}}", "./cmd/dw05hub")
    gofiles = go("list", "-e", "-f", "{{len .GoFiles}}", "./cmd/dw05hub")
    print(f"cmd_pkg_name={name.stdout.strip()}")
    print(f"cmd_non_test_go_files={gofiles.stdout.strip()}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
