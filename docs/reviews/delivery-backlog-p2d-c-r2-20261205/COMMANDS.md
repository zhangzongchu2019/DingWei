# P2d-c F-P2DC-01 返工复现命令

基线为 `40f8e865a8641c116e1b7785f7e8fae76fd25d6a`；产品 SOURCE 与证据 tip 以最终交件信为准。全程不连接现网、不部署、不启用 L04。

## 定向负例与合法控制

```bash
GO=/home/is3/tools/go1.22.2-official/go/bin/go
env -i PATH=/home/is3/tools/go1.22.2-official/go/bin:/usr/bin:/bin \
  HOME="$T/home" TMPDIR="$T/tmp" GOCACHE="$T/gocache" \
  GOMODCACHE=/home/is3/go/pkg/mod GOPROXY=off GOMAXPROCS=2 \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
  "$GO" test ./internal/m8 \
  -run '^(TestP2DCDeliveryUpdatePublicFieldsRequireOriginalIdentities|TestP2DCLegacyCancelledDoesNotInventAuthorizedProjection|TestP2DCDeliveryUpdatePublicFieldsRequireCurrentCommunicationGrant)$' \
  -count=3 -p=1 -v
```

coder56 两个 F-P2DC-01 原探针逐字存于 `probes/independent_p2dc_projection_identity_test.go`。把四份 `probes/independent_*.go` 临时 overlay 到 `internal/m8/` 后：

```bash
# 两例 F-P2DC-01 探针，含真实目标 ACK 与 publisher 边界。
"$GO" test ./internal/m8 \
  -run '^TestIndependentP2dcSSEMustNotLeakNewStateToRebuilt(Source|Target)$' \
  -count=3 -p=1 -v

# A-01／B-01／B-02 原探针。
"$GO" test ./internal/m8 \
  -run 'TestIndependentOriginalP2d|TestIndependentP2dOffline|TestIndependentP2dAdmission|TestReviewP2d' \
  -count=1 -p=1 -timeout=10m -v
```

overlay 在整包门前移除；探针原件只保留在本证据目录。

## 兼容面

```bash
# 旧 b260 客户端与当前 HEAD 客户端各 8 种结果，共 16 格。
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/bin:/bin \
  HOME="$T/home" TMPDIR="$T/tmp" PYTHONPATH="$PWD/tools/sessionhelper" \
  /opt/dingwei/sessionhelper-venv/bin/python docs/reviews/delivery-backlog-p2d-c-r2-20261205/evidence/legacy_cli_compare.py

# 旧 helper 四字段线协议 7 子格及公共投影／renderer golden。
"$GO" test ./internal/m8 \
  -run '^(TestP2DWithdrawResultWireKeepsLegacyShape|TestP2DDeliveryUpdateUsesPublicStatusProjection|TestHubDeliveryV2EventsMatchRendererGolden|TestDeliveryUpdateCancellableUsesAuthoritativeState)$' \
  -count=1 -p=1 -v
```

## 撤修刀

- `identity-knives/`：目标主事件强制附字段、源副本强制附字段、绕过当前通信授权三刀；各案保存 diff、log、rc，分别红在 coder56 目标／源具名断言和本轮 ACL 具名断言。
- `author-knives/`：作者 10 刀与 coder56 原 2 刀复跑。原 diff 逐字保存；原独立两刀仅按本轮 helper 提取后的赋值形式做同语义替换，替换串见 `coder56-knife-equivalents.json`。
- `knives-summary.json` 机器核 rc 与具名业务断言；编译失败、依赖缺失不算刀效。

## m8 PG strict 与 OpenSpec

```bash
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/home/is3/tools/go1.22.2-official/go/bin:/usr/local/bin:/usr/bin:/bin \
  HOME=/home/is3 TMPDIR="$T/tmp" \
  GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPROXY=off \
  GOMAXPROCS=2 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
  PGTEST_BIN=/home/is3/.cache/dingwei-pgtest/pgtest-bcd4d3e792c108e5 \
  PYTHONPATH="$PWD/tools/sessionhelper" \
  DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python \
  "$GO" test -json -p=1 -timeout=30m -count=1 ./internal/m8

OPENSPEC_TELEMETRY=0 /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict
```

第一次整包尝试误用空 HOME 且未给锁定 Python，造成 PG 二进制下载与 websockets 环境失败，随后人工中止；原文以 `pg-strict-m8-environment-invalid.*` 保留，不计业务红。最终门使用上列缓存与官方解释器，读数以 `pg-strict-m8-final.*` 为准。
