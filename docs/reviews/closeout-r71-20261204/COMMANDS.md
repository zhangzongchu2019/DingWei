# 复算命令

发布候选：`29657998e3a69abebd4da691dea9455948b5aa39`。归档及 PG 门源锚：`bd0a127d661fd1513b5d47375260a57f7bdc144a`。

## 坐标

```sh
python3 docs/reviews/openspec-tasks-reconcile/check_coords.py
python3 docs/reviews/closeout-r71-20261204/check_all_coords.py
```

## OpenSpec

```sh
OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive
```

## 八包 PG strict

实际执行器 `run_pg_gate.py` 使用 allowlist 环境、隔离 HOME/WP、独立短 TMPDIR、只读模块与共享 Go 缓存；未继承 `SH_*`、`DINGWEI_*`、`DW_*`、`DATAD_*`，未设置生产 DSN。核心命令：

```sh
HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
  go test -v -count=1 -p=1 -timeout=60m \
  ./cmd/workpulse ./internal/changeflow ./internal/coordinatereview \
  ./internal/specconfirm ./internal/specread ./internal/taskdispatch \
  ./internal/store ./internal/m8
```

开跑前 `df -h /tmp /data` 原文在 `evidence/gates/pg-final/df-before.txt`。

专项实际运行：

```sh
DW_SPEC_E2E_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
  go test -v -count=1 -p=1 -timeout=10m ./internal/m8 \
  -run '^(TestGroupReplyMCP|TestSpecMCPEndToEnd)$'
```

## 产品树零差

```sh
git diff --exit-code 29657998e3a69abebd4da691dea9455948b5aa39 HEAD -- \
  . ':(exclude)docs/**' ':(exclude)openspec/**'
```

输出为空且 rc0。本件不执行 `run-build-tests`、全量 runner 或 `build.sh`，因为派单第 4 步只要求 OpenSpec 与上述八包 PG strict；r71 发布候选自身已有独立完整门与生产证据。
