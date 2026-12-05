# P3 计划件复算命令

计划与 OpenSpec SOURCE：`1f6c8cf9694417fdcfee147b30b8994d6489c827`。本目录后续只加证据，不改产品。

```bash
OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive

PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH \
SOURCE_COMMIT=1f6c8cf9694417fdcfee147b30b8994d6489c827 \
SOURCE=1f6c8cf9694417fdcfee147b30b8994d6489c827 \
  bash scripts/run-build-tests.sh
```

第一次 build 未使用锁定 venv，属于调用环境错误；第二、三次使用上述完整命令。三轮原始 stdout/stderr、rc 和起止 UTC 均保留，不删除失败读数。
