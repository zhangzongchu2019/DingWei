#!/bin/sh
# B1 关闭刀复跑：在仓根执行 sh docs/reviews/kb-phase1-b1-20261203/evidence/knives/run-knives.sh
# 需官方 go1.22.2 在 PATH；overlay 不改工作树。预期：三刀 FAIL、KBK2-007 FAIL、基线 ok。
set -eu
ROOT=$(CDPATH= cd -- "$(dirname "$0")/../../../../.." && pwd)
KN="$ROOT/docs/reviews/kb-phase1-b1-20261203/evidence/knives"
TMP=$(mktemp -d /tmp/b1-knives.XXXXXX)
cd "$ROOT"
for K in c1 c3; do
  printf '{"Replace":{"%s/internal/datad/kb.go":"%s/%s-kb.go.txt"}}\n' "$ROOT" "$KN" "$K" > "$TMP/$K.json"
  echo "== KNIFE $K (expect RED)"
  go test -overlay "$TMP/$K.json" -count=1 -run "TestKBIngestClosedMUST|TestKBLegacyQueryBypassClosed|TestKBProviderInterfaceBoundary" ./internal/datad/ || true
done
printf '{"Replace":{"%s/cmd/dingwei-datad/main.go":"%s/c2-main.go.txt"}}\n' "$ROOT" "$KN" > "$TMP/c2.json"
echo "== KNIFE c2 (expect RED)"
go test -overlay "$TMP/c2.json" -count=1 -run TestLegacyKBEnv ./cmd/dingwei-datad/ || true
printf '{"Replace":{"%s/internal/kbpoc/provider.go":"%s/kbk2-007-provider.go.txt"}}\n' "$ROOT" "$KN" > "$TMP/kbk2.json"
echo "== KNIFE KBK2-007 (expect RED)"
go test -overlay "$TMP/kbk2.json" -count=1 -run TestK2NoLegacyQueryOrIngestBypass ./internal/kbpoc/ || true
echo "== BASELINE (expect GREEN)"
go test -count=1 -run "TestKB|TestP8TokenRotation" ./internal/datad/
go test -count=1 -run TestLegacyKBEnv ./cmd/dingwei-datad/
go test -count=1 -run TestK2NoLegacyQueryOrIngestBypass ./internal/kbpoc/
rm -rf "$TMP"
