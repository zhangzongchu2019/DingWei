#!/usr/bin/env python3
"""可选独立Claude Code无工具摘要入口；非默认开启，不恢复人工session。"""
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys


def command(executable):
    r = subprocess.run([executable, '--version'], capture_output=True, text=True, timeout=5)
    versions = re.findall(r'\b\d+\.\d+\.\d+\b', r.stdout[:512])
    if r.returncode or versions not in (['2.1.215'], ['2.1.331']):
        raise ValueError('unsupported_summary_cli')
    return [executable, '--print', '--tools', '', '--strict-mcp-config',
            '--mcp-config', '{"mcpServers":{}}', '--no-session-persistence',
            '--setting-sources', '', '--output-format', 'text']


def main():
    exe = shutil.which('claude')
    if not exe:
        return 1
    exe = str(Path(exe).resolve())
    data = sys.stdin.buffer.read(32769)
    if len(data) > 32768:
        return 1
    # 不在argv中放正文；无shell、无resume、无继承MCP或项目配置。
    env = {k:v for k,v in os.environ.items() if not k.startswith(('DW_', 'DINGWEI_', 'SH_'))}
    env['DW_RECV_WORKER'] = '1'
    result = subprocess.run(command(exe), input=data, stdout=sys.stdout.buffer,
                            stderr=subprocess.DEVNULL, env=env, timeout=110)
    return result.returncode


if __name__ == '__main__':
    try:
        sys.exit(main())
    except (OSError, ValueError, subprocess.TimeoutExpired):
        sys.exit(1)
