#!/usr/bin/env python3
"""Add the Kimi Code driver to an existing sessionHelper factory package."""
from __future__ import annotations

import argparse
import ast
import os
import shutil
from pathlib import Path


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("target", type=Path)
    args = parser.parse_args()
    package = args.target.resolve()
    adapter = package / "driver_adapter.py"
    source = Path(__file__).resolve().parents[1] / "tools/sessionhelper"
    if not adapter.is_file() or not (package / "contract.py").is_file():
        raise RuntimeError("target is not a sessionHelper factory package")
    original = adapter.read_text()
    if "from .kimiDriver import KimiProtocolDriver" in original:
        raise RuntimeError("Kimi driver is already installed")
    anchor = "        # 默认 codex ——"
    if original.count(anchor) != 1:
        raise RuntimeError("factory anchor missing or ambiguous")
    branch = '''        if which == "kimi":
            from .kimiDriver import KimiProtocolDriver
            return KimiProtocolDriver(store_path=store, cwd=cwd,
                                      binary=env_get("SH_KIMI_BIN") or "kimi",
                                      node=env_get("SH_KIMI_NODE") or "node",
                                      wrapper=os.path.join(os.path.dirname(__file__), "kimi_stdin.mjs"),
                                      model=model or "", base_url=env_get("SH_KIMI_BASE_URL") or "")
'''
    updated = original.replace(anchor, branch + anchor, 1)
    ast.parse(updated, filename=str(adapter))
    driver = source / "sessionhelper/kimiDriver.py"
    ast.parse(driver.read_text(), filename=str(driver))
    wrapper = source / "kimi_stdin.mjs"
    if not wrapper.is_file():
        raise RuntimeError("stdin wrapper missing")
    backup = adapter.with_suffix(".py.before-kimi")
    if backup.exists():
        raise RuntimeError("Kimi backup already exists")
    shutil.copy2(adapter, backup)
    shutil.copy2(driver, package / "kimiDriver.py")
    shutil.copy2(wrapper, package / "kimi_stdin.mjs")
    adapter.write_text(updated)
    print(f"KIMI_OVERLAY_INSTALLED target={package} backup={backup}")


if __name__ == "__main__":
    main()
