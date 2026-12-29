#!/bin/sh
# 0.5 的构建闸：编译、静态检查、全部测试。任何一项红就以非零退出。
set -eu
cd "$(dirname "$0")/../.."
go build ./...
go vet ./internal/... ./cmd/...
go test ./internal/... ./cmd/...
# 每条跳过都要在 skips.tsv 里登记，前提由 skips.py 自己核；计数与名单绿也印。
python3 -B tests/dw05-acceptance/skips.py run \
  tests/dw05-acceptance/test_dw05_skips.py \
  tests/dw05-acceptance/test_dw05_acceptance_harness.py \
  tests/dw05-acceptance/test_dw05_product_acceptance.py \
  tests/dw05-deploy/test_dw05_deploy_artifacts.py
echo GATE_OK
