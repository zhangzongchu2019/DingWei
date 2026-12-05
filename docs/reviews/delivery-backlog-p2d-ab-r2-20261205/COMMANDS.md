# 复跑命令

产品 SOURCE：`b260fe257470d513870ab83734af9652bc3b7f4c`。所有 Go 门使用短真实 TMPDIR、清洁环境、固定 helper venv 与独立 Go 缓存；`$TMP`／`$CACHE` 为本次新建目录。

```sh
# 修后定向（状态、撤回、原身份与离线续办）
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
 HOME=/home/is3 GOPATH=/home/is3/go GOCACHE="$CACHE" TMPDIR="$TMP" \
 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
 go test -json -p=1 -count=1 -timeout=20m ./internal/m8 \
 -run '^(TestReviewP2d.*|TestDeliveryWithdraw.*)$'

# store／m8 撤回 race，分别替换包路径
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
 HOME=/home/is3 GOPATH=/home/is3/go GOCACHE="$CACHE" TMPDIR="$TMP" \
 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
 go test -json -race -p=1 -count=3 -timeout=30m ./internal/m8 \
 -run '^(TestDeliveryWithdraw.*|TestReviewP2d.*)$'

# 两包 PG strict，分别替换包路径
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
 HOME=/home/is3 GOPATH=/home/is3/go GOCACHE="$CACHE" TMPDIR="$TMP" \
 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
 go test -json -p=1 -count=1 -timeout=40m ./internal/m8

# 完整 build 与 OpenSpec
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
 HOME=/home/is3 GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod \
 GOCACHE="$CACHE" TMPDIR="$TMP" OPENSPEC_TELEMETRY=0 scripts/run-build-tests.sh
env -i PATH=/usr/local/bin:/usr/bin:/bin HOME=/home/is3 OPENSPEC_TELEMETRY=0 \
 /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
 validate --all --strict --no-interactive
```

修前撤回身份探针在 `9e0b98feebdd377cb228dc744af1cfb2c1115375` 独立 worktree 放入 `probes/p2d_withdraw_identity_regression_test.go`，运行 `^TestReviewP2dWithdrawRequiresImmutableOriginalIdentities$`；合法控制通过，previous-source／previous-target／missing-provenance 红在原身份断言。

修前离线探针在 `2adbbf5db` 独立 worktree 放入 `probes/p2d_offline_withdrawal_regression_test.go`，运行同一 `TestReviewP2dOfflineWithdrawalIntentMustPersist`，rc1 且红在 `P2D_OFFLINE_WITHDRAWAL_INTENT_MUST_PERSIST`。

`evidence/run_mutations.py` 固定五刀的 SOURCE、文本锚点、测试与具名断言；每刀使用独立 detached worktree，结束后清理。
