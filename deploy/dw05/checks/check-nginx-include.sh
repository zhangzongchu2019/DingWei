#!/bin/sh
# 判据：0.5 入口 include 片段的形状（DW05-CT-005）。
#
# 本脚本只判**形状**，不判 nginx 语法 —— 语法由上线时的 `nginx -t` 判（S04），
# 两者不互相顶替：nginx -t 能过的配置完全可能带着 default_server 或多开一条 location。
set -eu
cd "$(dirname "$0")/../../.."
ROOT="$(pwd)"
FILE="$ROOT/deploy/dw05/nginx-dw05-include.conf"
RUNBOOK="${DW05_RUNBOOK_DIR:-$ROOT/docs/runbooks}/DW05-ROLLBACK.md"

# 手册在不在由 skips.py 自己去核；核不出来就按「在」算，照跑。
SKIPS="$ROOT/tests/dw05-acceptance/skips.py"
NO_RB=0; if python3 "$SKIPS" probe SK-05; then NO_RB=1; fi
skip_rb() { python3 "$SKIPS" allow SK-05 "$1" || { RC=1; fail_st=1; }; }
DEFAULT_RB="$RUNBOOK"
SELFTEST=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --file) FILE="$2"; shift 2 ;;
    --runbook) RUNBOOK="$2"; shift 2 ;;
    --self-test) SELFTEST=1; shift ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

# 主机名从环境读（见 deploy/dw05/site.env.example）；不设时用仓内文档里的示例名。
PUBLIC_HOST="${DW05_PUBLIC_HOST:-hub.example.com}"

RC=0
ok() { printf 'OK %s %s\n' "$1" "$2"; }
bad() { printf 'FAIL %s %s\n' "$1" "$2" >&2; RC=1; }

run_checks() {
  file="$1"; runbook="$2"
  [ -f "$file" ] || { bad DW05-CT-005-S01 "include 文件不存在：$file"; return; }
  # 去注释后的有效内容。判据只看有效内容，注释里出现 default_server 之类的字眼不算违规。
  body="$(sed 's/#.*$//' "$file")"

  # ---- S01 这是一个独立 include 片段，不是一个 server 块
  if printf '%s\n' "$body" | grep -qE '(^|[[:space:]])(server|http|upstream)[[:space:]]*\{'; then
    bad DW05-CT-005-S01 "片段里出现了 server/http/upstream 块：它必须只是被 include 进宿主 server 块的一段"
  else
    ok DW05-CT-005-S01 "只有 location，没有 server/http/upstream 块"
  fi
  if printf '%s\n' "$body" | grep -qE '(^|[[:space:]])(listen|ssl_certificate|ssl_certificate_key)[[:space:]]'; then
    bad DW05-CT-005-S01 "片段里出现了 listen 或 ssl_certificate：证书与 listen 都归宿主那边的 server 块管，本片段不得带这些指令"
  else
    ok DW05-CT-005-S01 "不带 listen 与 ssl_certificate（证书归宿主那边的 server 块管）"
  fi

  # ---- S02 放行面恰好两条，其余 404
  locs="$(printf '%s\n' "$body" | grep -E '^[[:space:]]*location[[:space:]]' | sed 's/[[:space:]]*{[[:space:]]*$//' | sed 's/^[[:space:]]*//')"
  n="$(printf '%s\n' "$locs" | grep -c 'location' || true)"
  if [ "$n" -ne 4 ]; then
    bad DW05-CT-005-S02 "location 条数是 $n，要求恰好 4 条（两条放行 ＋ 兜底 /dw05/ ＋ 精确兜 /dw05）；实际读到：$(printf '%s' "$locs" | tr '\n' '|')"
  else
    ok DW05-CT-005-S02 "location 恰好 4 条"
  fi
  for want in 'location ^~ /dw05/login/' 'location ^~ /dw05/device/' 'location ^~ /dw05/' 'location = /dw05'; do
    if printf '%s\n' "$locs" | grep -qxF "$want"; then
      ok DW05-CT-005-S02 "存在 $want"
    else
      bad DW05-CT-005-S02 "缺少或写法不符：$want"
    fi
  done
  if printf '%s\n' "$locs" | grep -vxE 'location (\^~ /dw05/(login/|device/)?|= /dw05)' | grep -q 'location'; then
    bad DW05-CT-005-S02 "出现了不在放行面内的 location：$(printf '%s\n' "$locs" | grep -vxE 'location (\^~ /dw05/(login/|device/)?|= /dw05)' | tr '\n' '|')"
  else
    ok DW05-CT-005-S02 "没有放行面之外的 location"
  fi
  if printf '%s\n' "$locs" | grep -qxF 'location = /dw05'; then
    ok DW05-CT-005-S02 "不带尾斜杠的 /dw05 由精确匹配兜住（不是正则）"
  else
    bad DW05-CT-005-S02 "缺 location = /dw05：GET /dw05 会落回旧版的 location /，兜底名不副实"
  fi
  rewrite_hits=""
  for d in proxy_cookie_path proxy_cookie_domain proxy_redirect more_set_headers more_clear_headers; do
    if printf '%s\n' "$body" | grep -qE "^[[:space:]]*$d[[:space:]]"; then
      rewrite_hits="$rewrite_hits $d"
    fi
  done
  if printf '%s\n' "$body" | grep -qiE "^[[:space:]]*add_header[[:space:]]+Set-Cookie"; then
    rewrite_hits="$rewrite_hits add_header-Set-Cookie"
  fi
  if [ -n "$rewrite_hits" ]; then
    bad DW05-CT-005-S02 "片段里出现了改写 Cookie／响应头的指令：$rewrite_hits（它们能在边缘把 Path 改回 /，使 DW05-CT-006-S02 的补偿失效）"
  else
    ok DW05-CT-005-S02 "片段里没有 proxy_cookie_path／proxy_cookie_domain／proxy_redirect／add_header Set-Cookie／more_set_headers"
  fi
  # 兜底那条必须 return 404，且不得 proxy_pass。
  tail_block="$(printf '%s\n' "$body" | awk '/^[[:space:]]*location \^~ \/dw05\/[[:space:]]*\{/{f=1} f{print} f&&/^[[:space:]]*\}/{exit}')"
  if printf '%s\n' "$tail_block" | grep -qE 'return[[:space:]]+404'; then
    ok DW05-CT-005-S02 "兜底 location ^~ /dw05/ 返回 404"
  else
    bad DW05-CT-005-S02 "兜底 location ^~ /dw05/ 没有 return 404"
  fi
  if printf '%s\n' "$tail_block" | grep -q 'proxy_pass'; then
    bad DW05-CT-005-S02 "兜底 location 里有 proxy_pass：兜底必须只 404，不得转发"
  else
    ok DW05-CT-005-S02 "兜底 location 不转发"
  fi
  # 两条放行 location 的 proxy_pass 必须不带 URI（带了 URI 会剥掉 /dw05/ 这一层，
  # 上游据此下发的 Cookie Path 会变成 /，DW05-CT-006-S02 的 Path=/dw05/ 当场失效）。
  passes="$(printf '%s\n' "$body" | grep -E '^[[:space:]]*proxy_pass' | sed 's/^[[:space:]]*//')"
  pass_n="$(printf '%s\n' "$passes" | grep -c proxy_pass || true)"
  if [ "$pass_n" -ne 2 ]; then
    bad DW05-CT-005-S02 "proxy_pass 条数是 $pass_n，要求恰好 2 条"
  else
    ok DW05-CT-005-S02 "proxy_pass 恰好 2 条"
  fi
  if printf '%s\n' "$passes" | grep -q proxy_pass && \
     ! printf '%s\n' "$passes" | grep -vxF 'proxy_pass http://127.0.0.1:8905;' | grep -q proxy_pass; then
    ok DW05-CT-005-S02 "两条 proxy_pass 都指向 http://127.0.0.1:8905 且不带 URI（原始 /dw05/ 前缀原样转给上游）"
  else
    bad DW05-CT-005-S02 "proxy_pass 必须恰为 http://127.0.0.1:8905;（回环、无 URI）；实际：$(printf '%s' "$passes" | tr '\n' '|')"
  fi

  # ---- S03 不带 default_server、不写正则、不落 /api/ 下
  if printf '%s\n' "$body" | grep -q 'default_server'; then
    bad DW05-CT-005-S03 "片段里出现 default_server：0.5 的 location 不得带它，默认块由宿主那边定"
  else
    ok DW05-CT-005-S03 "不带 default_server"
  fi
  if printf '%s\n' "$body" | grep -qE '^[[:space:]]*location[[:space:]]+~'; then
    bad DW05-CT-005-S03 "出现正则 location：正则按书写顺序匹配，会影响宿主那边已有的规则"
  else
    ok DW05-CT-005-S03 "没有正则 location（四条全是前缀或精确匹配，与书写顺序无关）"
  fi
  if printf '%s\n' "$body" | grep -qE '^[[:space:]]*location[^/]*/api/'; then
    bad DW05-CT-005-S03 "新前缀落在 /api/ 下：那是公用前缀，最长前缀匹配容易出意外"
  else
    ok DW05-CT-005-S03 "前缀在顶层 /dw05/，不在 /api/ 下"
  fi

  # ---- S05 目标 server 块必须写在件里，不许靠推断
  # 🔴 为什么判一行机器读的标记而不是判散文里有没有「443」：散文里会解释「为什么不是别的端口」，
  #    按关键词判会把自己的理由判成违规。
  #    所以单独起一行 `DW05-INGRESS-TARGET: server_name=… listen=…`，判据只认这一行。
  target_line() {   # $1=文件；打印那一行的值部分，没有就什么都不打印
    sed -n 's/^[^A-Za-z]*DW05-INGRESS-TARGET:[[:space:]]*//p' "$1" | head -1
  }
  s5_bad=""
  set -- "$file" "$runbook"
  if [ "$NO_RB" = 1 ] && [ "$runbook" = "$DEFAULT_RB" ]; then skip_rb "DW05-CT-005-S05（回滚手册那一半）"; set -- "$file"; fi
  for f in "$@"; do
    tl="$(target_line "$f")"
    if [ -z "$tl" ]; then
      s5_bad="$s5_bad ${f##*/}(缺 DW05-INGRESS-TARGET 那一行)"
      continue
    fi
    sn="$(printf '%s' "$tl" | sed -n 's/.*server_name=\([^ ]*\).*/\1/p')"
    li="$(printf '%s' "$tl" | sed -n 's/.*listen=//p')"
    [ "$sn" = "$PUBLIC_HOST" ] || s5_bad="$s5_bad ${f##*/}(server_name=$sn，要求 $PUBLIC_HOST)"
    case "$li" in
      443|443\ *) ;;
      *) s5_bad="$s5_bad ${f##*/}(listen=$li，要求端口恰为 443：TLS 在 nginx 终止，只有 443 那块能承)" ;;
    esac
  done
  if [ -n "$s5_bad" ]; then
    bad DW05-CT-005-S05 "目标 server 块没写清：$s5_bad"
  else
    ok DW05-CT-005-S05 "判了 $# 份件，都写明 include 落进 $PUBLIC_HOST 的 443 ssl 那一块（机器读那一行一致）"
  fi

  # ---- S04 上线与回滚都要先过 nginx -t
  if [ "$NO_RB" = 1 ] && [ "$runbook" = "$DEFAULT_RB" ]; then
    skip_rb DW05-CT-005-S04
  elif [ ! -f "$runbook" ]; then
    bad DW05-CT-005-S04 "回滚 runbook 不存在：$runbook"
  else
    s4miss=""
    grep -q 'nginx -t' "$runbook" || s4miss="$s4miss nginx-t"
    grep -q 'systemctl reload nginx' "$runbook" || s4miss="$s4miss reload命令"
    grep -q 'dw05-include\.conf' "$runbook" || s4miss="$s4miss 撤include那一行"
    grep -qE '(通过才|reload 失败)' "$runbook" || s4miss="$s4miss 先后顺序的明文"
    if [ -n "$s4miss" ]; then
      bad DW05-CT-005-S04 "回滚 runbook 缺项：$s4miss（必须写明 nginx -t 通过才 reload、reload 失败即撤那一行 include）"
    else
      ok DW05-CT-005-S04 "回滚 runbook 写明 nginx -t 通过才 reload、失败即撤那一行 include"
    fi
  fi
}

if [ "$SELFTEST" -eq 0 ]; then
  run_checks "$FILE" "$RUNBOOK"
  [ "$RC" -eq 0 ] && echo "ALL_OK check-nginx-include"
  exit "$RC"
fi

# ---------------------------------------------------------------- 自测
# 每条变异必须转红，且红在它该红的那条判据上。
T="$(mktemp -d "${TMPDIR:-/tmp}/dw05nginx.XXXXXX")"
trap 'rm -rf -- "$T"' EXIT INT TERM
fail_st=0
expect_red() {
  name="$1"; want="$2"; shift 2
  if out="$("$@" 2>&1)"; then rc=0; else rc=$?; fi
  if printf '%s\n' "$out" | grep -q "^FAIL $want" && [ "$rc" -ne 0 ]; then
    printf '%s\n' "$out" | grep "^FAIL $want" | head -1
    echo "SELFTEST_OK mutation=$name red_on=$want effect=red rc=$rc"
  else
    echo "SELFTEST_FAIL mutation=$name 期望红在 $want 且 rc 非零（实际 rc=$rc）：$(printf '%s' "$out" | grep '^FAIL' | tr '\n' '|')" >&2
    fail_st=1
  fi
}
base="$ROOT/deploy/dw05/nginx-dw05-include.conf"
sed 's|location \^~ /dw05/login/ {|location ^~ /dw05/login/ default_server {|' "$base" > "$T/m1.conf"
expect_red default_server DW05-CT-005-S03 "$0" --file "$T/m1.conf" --runbook "$RUNBOOK"
{ cat "$base"; printf 'location ^~ /dw05/admin/ {\n    proxy_pass http://127.0.0.1:8905;\n}\n'; } > "$T/m2.conf"
expect_red extra-location DW05-CT-005-S02 "$0" --file "$T/m2.conf" --runbook "$RUNBOOK"
sed 's|location \^~ /dw05/device/ {|location ~ "^/dw05/device/.*$" {|' "$base" > "$T/m3.conf"
expect_red regex-location DW05-CT-005-S03 "$0" --file "$T/m3.conf" --runbook "$RUNBOOK"
sed 's|    proxy_pass http://127.0.0.1:8905;|    proxy_cookie_path /dw05/ /;\n    proxy_pass http://127.0.0.1:8905;|' "$base" > "$T/m6.conf"
expect_red proxy-cookie-path DW05-CT-005-S02 "$0" --file "$T/m6.conf" --runbook "$RUNBOOK"
sed 's|    proxy_pass http://127.0.0.1:8905;|    proxy_redirect / /dw05/;\n    proxy_pass http://127.0.0.1:8905;|' "$base" > "$T/m7.conf"
expect_red proxy-redirect DW05-CT-005-S02 "$0" --file "$T/m7.conf" --runbook "$RUNBOOK"
sed 's|    proxy_pass http://127.0.0.1:8905;|    add_header Set-Cookie "dw05_session=x; Path=/";\n    proxy_pass http://127.0.0.1:8905;|' "$base" > "$T/m8.conf"
expect_red add-header-set-cookie DW05-CT-005-S02 "$0" --file "$T/m8.conf" --runbook "$RUNBOOK"
grep -v 'location = /dw05' "$base" > "$T/m9.conf"
expect_red drop-exact-dw05 DW05-CT-005-S02 "$0" --file "$T/m9.conf" --runbook "$RUNBOOK"
sed 's|proxy_pass http://127.0.0.1:8905;|proxy_pass http://127.0.0.1:8905/login/;|' "$base" > "$T/m4.conf"
expect_red proxy_pass-with-uri DW05-CT-005-S02 "$0" --file "$T/m4.conf" --runbook "$RUNBOOK"
sed 's|location \^~ /dw05/login/ {|server { listen 443 ssl;\nlocation ^~ /dw05/login/ {|' "$base" > "$T/m5.conf"
expect_red server-block DW05-CT-005-S01 "$0" --file "$T/m5.conf" --runbook "$RUNBOOK"

echo "== 正例 =="
"$0" --file "$base" --runbook "$RUNBOOK"
# ---- S05：目标 server 块必须写在件里。五刀，各自红在 S05。
#      为什么夹具是现造的副本：判据要读的是「件里那一行」，而变异不许改仓内的件。
cp "$FILE" "$T/frag.conf"
if [ "$NO_RB" = 1 ]; then { echo "# 替身"; grep DW05-INGRESS-TARGET "$FILE"; } > "$T/rb.md"; else cp "$RUNBOOK" "$T/rb.md"; fi
sed 's/listen=443 ssl/listen=1443 ssl/' "$T/frag.conf" > "$T/s05-port.conf"
expect_red target-says-other-port DW05-CT-005-S05 "$0" --file "$T/s05-port.conf" --runbook "$T/rb.md"
sed "s/server_name=$PUBLIC_HOST/server_name=other.example.com/" "$T/frag.conf" > "$T/s05-host.conf"
expect_red target-says-other-host DW05-CT-005-S05 "$0" --file "$T/s05-host.conf" --runbook "$T/rb.md"
sed 's/listen=443 ssl/listen=80/' "$T/frag.conf" > "$T/s05-80.conf"
expect_red target-says-80-redirect-block DW05-CT-005-S05 "$0" --file "$T/s05-80.conf" --runbook "$T/rb.md"
grep -v 'DW05-INGRESS-TARGET' "$T/frag.conf" > "$T/s05-nomark.conf"
expect_red target-marker-missing-in-fragment DW05-CT-005-S05 "$0" --file "$T/s05-nomark.conf" --runbook "$T/rb.md"
grep -v 'DW05-INGRESS-TARGET' "$T/rb.md" > "$T/s05-nomark.md"
expect_red target-marker-missing-in-runbook DW05-CT-005-S05 "$0" --file "$T/frag.conf" --runbook "$T/s05-nomark.md"

exit "$fail_st"
