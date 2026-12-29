#!/usr/bin/env python3
"""把一次全量变异跑的结果渲染成读数留档的表格。

    python3 tools/dw05-mutation/render_readings.py <outdir> > /tmp/table.md"""
import json
import pathlib
import re
import sys


def main():
    outdir = pathlib.Path(sys.argv[1])
    data = json.loads((outdir / "summary.json").read_text(encoding="utf-8"))
    # 兼容旧格式（直接是一个列表）；新格式带 run 这一节。
    meta = data.get("run", {}) if isinstance(data, dict) else {}
    results = data["results"] if isinstance(data, dict) else data
    if meta:
        aligned = meta.get("tool_aligned")
        print(f"来源：{'干净快照 ' + meta['from_commit'] if meta.get('from_commit') else '当前工作树'}"
              f"；根摘要 `{meta.get('snapshot_root_digest', '')[:16]}`"
              f"；工具对齐 **{aligned}**"
              f"（本地 `{meta.get('tool_digest_local', '')[:16]}`、"
              f"快照 `{meta.get('tool_digest_snapshot', '')[:16]}`）"
              f"；算不算验收 **{meta.get('is_acceptance')}**。")
        if not aligned:
            print()
            print("> 🔴 **这一批不算验收**：跑着的 run.py／变异表与固定头不是同一份字节。")
        print()
    rows = []
    counts = {}
    for r in results:
        mid = r["id"]
        verdict = r.get("verdict", "")
        mark = "RED_OK" if verdict == "TARGET_ASSERTION_FAILED" and \
            r.get("restored_green") else verdict
        counts[mark] = counts.get(mark, 0) + 1
        cite = ""
        log = outdir / f"{mid}.log"
        if log.exists():
            for line in log.read_text(encoding="utf-8").splitlines():
                m = re.match(r"^# 咬住的是 (.*)$", line)
                if m:
                    cite = m.group(1)
        green = "逐叶绿" if r.get("restored_green") else "**未复绿**"
        rows.append(f'| {mid} | {r["task"]} | {r["title"]} | {mark} | {green} | `{cite}` |')
    print("| 编号 | 任务 | 变异 | 判定 | 还原 | 咬住的那一句 |")
    print("|---|---|---|---|---|---|")
    print("\n".join(rows))
    print()
    total = len(results)
    red_ok = counts.get("RED_OK", 0)
    print(f"合计 {total} 条，RED_OK {red_ok} 条；"
          + "；".join(f"{k} {v} 条" for k, v in sorted(counts.items()) if k != "RED_OK")
          + ("（其余各项判定各 0 条）" if red_ok == total else ""))


def orphan_codes(repo_root):
    """算出**没有专属变异**的那些断言码（从变异表与测试树现算，不手写）。"""
    import importlib.util
    spec = importlib.util.spec_from_file_location(
        "mutrun", str(pathlib.Path(repo_root) / "tools/dw05-mutation/run.py"))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    ids = {x["id"] for x in mod.MUTATIONS}
    declared = {w for x in mod.MUTATIONS for (_, w) in x["fails"]}
    codes = {}
    for path in pathlib.Path(repo_root, "internal/dw05").rglob("*_test.go"):
        for i, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
            for c in re.findall(r"\[DW05-MUT-([A-Za-z0-9-]+)\]", line):
                codes.setdefault(c, []).append(f"{path.parent.name}/{path.name}:{i}")
    orphan = sorted(c for c in codes if c not in ids and c not in declared)
    dup = {c: v for c, v in codes.items() if len(v) > 1}
    return len(codes), orphan, dup


if __name__ == "__main__":
    if len(sys.argv) > 2 and sys.argv[1] == "--orphans":
        total, orphan, dup = orphan_codes(sys.argv[2])
        print(f"断言码共 {total} 个，其中**没有专属变异**的 {len(orphan)} 个"
              f"（本段由 `render_readings.py --orphans` 生成，不手写）：")
        print()
        print("、".join("`" + c + "`" for c in orphan) + "。")
        if dup:
            print()
            print(f"🔴 重复挂在多处断言上的码（应为空）：{dup}")
        sys.exit(0)
    main()
