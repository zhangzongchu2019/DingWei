#!/usr/bin/env python3
"""Install the Qwen driver into an existing 0.2.3.57 factory tree.

The hosted factory may contain local integrations absent from the public
snapshot. Only three exact adapter hooks are added; existing code stays intact.
"""
from __future__ import annotations

import argparse
import shutil
from pathlib import Path


def replace_once(text: str, old: str, new: str) -> str:
    count = text.count(old)
    if count != 1:
        raise RuntimeError(f"expected one adapter anchor, found {count}: {old[:70]!r}")
    return text.replace(old, new, 1)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("target", type=Path, help="existing factory/sessionhelper directory")
    args = parser.parse_args()
    package = args.target.resolve()
    adapter = package / "driver_adapter.py"
    source = Path(__file__).resolve().parents[1] / "tools/sessionhelper/sessionhelper/qwenDriver.py"
    if not adapter.is_file() or not (package / "contract.py").is_file():
        raise RuntimeError("target is not a sessionhelper factory package")
    original = adapter.read_text()
    if "from .qwenDriver import QwenProtocolDriver" in original:
        raise RuntimeError("Qwen adapter is already installed")
    driver_branch = '''        if which == "qwen":
            from .qwenDriver import QwenProtocolDriver
            return QwenProtocolDriver(store_path=store, cwd=cwd,
                                      binary=env_get("SH_QWEN_BIN") or env_get("SH_CLI_BIN") or "qwen",
                                      model=model or None)
'''
    updated = replace_once(original, "        # 默认 codex ——", driver_branch + "        # 默认 codex ——")
    control_branch = '''            elif self._which == 'qwen' and name in ('/compact', '/usage'):
                self._deliver_regular_command(command)
                if command.state in ('queued', 'admitting', 'admitted'):
                    return
                native = self.driver.control_result(command.delivery_id)
                if command.state == 'completed' and not native.get('is_error'):
                    result_text = name + ' 原生命令已完成：' + (native.get('result') or native.get('terminal_reason') or 'completed')
                else:
                    result_text = name + ' 失败或结果未知：' + (native.get('terminal_reason') or '未取得原生完成帧')
'''
    updated = replace_once(updated, "            elif self._which == 'codex' and name == '/compact':", control_branch + "            elif self._which == 'codex' and name == '/compact':")
    old = "if command_name(command.text) and not command.media and authorize(command.envelope, self.cfg, self.control_agent_id):"
    new = old[:-1] + " and callable(getattr(old_driver, 'deliver_control', None)):"
    updated = replace_once(updated, old, new)
    import ast
    ast.parse(updated, filename=str(adapter))
    ast.parse(source.read_text(), filename=str(source))
    backup = adapter.with_suffix(".py.before-qwen")
    if backup.exists():
        raise RuntimeError(f"backup already exists: {backup}")
    shutil.copy2(adapter, backup)
    shutil.copy2(source, package / "qwenDriver.py")
    adapter.write_text(updated)
    print(f"QWEN_OVERLAY_INSTALLED target={package} backup={backup}")


if __name__ == "__main__":
    main()
