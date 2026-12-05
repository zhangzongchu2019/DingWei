# 复跑命令

产品 SOURCE：`a0f2d3154f0df8f631039ed31296981fd8c9079d`。
Go：`go version go1.22.2 linux/amd64`（`readlink -f $(command -v go)` 为 `/usr/lib/go-1.22/bin/go`）。
所有测试均用独立短 TMPDIR、清洁环境、固定 helper venv；未连接现网。

```sh
# 两目标测试：GOMAXPROCS=2 时 count=10；基线／默认对照改为 count=5。
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
 HOME=/home/is3 GOPATH=/home/is3/go GOCACHE="$CACHE" TMPDIR="$TMP" \
 DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
 GOMAXPROCS=2 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
 go test -p=1 -count=10 -timeout=20m ./internal/m8 \
 -run '^(TestHostedBodySendSameRequestIDAcrossCLIProcesses|TestReceiverBacklogSlowQueriesDoNotDelayOriginalDoubleCLI)$' -v

# m8 PG strict 整包。
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
 HOME=/home/is3 GOPATH=/home/is3/go GOCACHE="$CACHE" TMPDIR="$TMP" \
 DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
 GOMAXPROCS=2 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
 go test -json -p=1 -count=1 -timeout=45m ./internal/m8

# helper 原套件，分别以 test_outbound_queue.py 替换文件名。
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
 HOME=/home/is3 TMPDIR="$TMP" PYTHONPATH="$PWD/tools/sessionhelper" \
 /opt/dingwei/sessionhelper-venv/bin/python3 -B -m unittest discover \
 -s tools/sessionhelper/tests -p test_delivery_status.py -v

# 完整仓门。
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
 HOME=/home/is3 GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod \
 GOCACHE="$CACHE" TMPDIR="$TMP" OPENSPEC_TELEMETRY=0 scripts/run-build-tests.sh
```

撤修刀只把 `ipc_listener.py` 的 `status_local` 选择恢复为 `status`，补丁原文见 `evidence/mutation-restore-remote-status.diff`；在同一目标命令下应红在原业务断言。
