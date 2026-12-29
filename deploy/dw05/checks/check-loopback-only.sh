#!/bin/sh
# 判据：运行期「宿主侧只监听回环」（DW05-CT-003-S02）。
#
# 这是 DW05-CT-003 两半判据里的**运行期**那一半（静态那一半在 check-unit-contract.sh）。
# 为什么两半都要：unit 写得对，现场仍可能是别人手工 `docker run -p 8905:8905` 起的；
# 现场读数对，unit 里仍可能埋着下次重启就生效的 0.0.0.0。缺哪一半都不够。
#
# 🔴 判的是**宿主 network namespace**。容器自己的 netns 里 dw05hub 绑的是 0.0.0.0:8905，
#    那是 --publish 127.0.0.1:8905:8905 能转发到它的前提，不是漏洞；
#    详见 deploy/dw05/Dockerfile 文件头与 dingwei-dw05-hub.service 文件头 ③。
#
# 用法：
#   deploy/dw05/checks/check-loopback-only.sh [--port 8905] [--container dingwei-dw05-hub]
#   deploy/dw05/checks/check-loopback-only.sh --inspect-file F   # 判一份定值的端口绑定清单
#   deploy/dw05/checks/check-loopback-only.sh --self-test
set -eu
PORT=8905
CONTAINER=""
INSPECT_FILE=""
PS_FILE=""
SELFTEST=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --port) PORT="$2"; shift 2 ;;
    --container) CONTAINER="$2"; shift 2 ;;
    --inspect-file) INSPECT_FILE="$2"; shift 2 ;;
    --docker-ps-file) PS_FILE="$2"; shift 2 ;;
    --self-test) SELFTEST=1; shift ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

RC=0
ok() { printf 'OK %s %s\n' "$1" "$2"; }
bad() { printf 'FAIL %s %s\n' "$1" "$2" >&2; RC=1; }

check_port() {
  port="$1"
  command -v ss >/dev/null 2>&1 || { bad DW05-CT-003-S02 "本机没有 ss（iproute2），运行期判据的 ss 这一支跑不了"; return; }
  # ss 的本地地址列形如 127.0.0.1:8905 / 0.0.0.0:8905 / [::]:8905 / *:8905
  lines="$(ss -ltnH 2>/dev/null | awk '{print $4}' | grep -E "[:.]${port}\$" || true)"
  if [ -z "$lines" ]; then
    bad DW05-CT-003-S02 "端口 $port 上没有任何 LISTEN：服务没起，或者没发布（这条判据要求先有一个回环监听）"
    return
  fi
  echo "listen_sockets_on_${port}=$(printf '%s' "$lines" | tr '\n' ',')"
  bad_lines="$(printf '%s\n' "$lines" | grep -vE '^(127\.0\.0\.1|\[::1\])' || true)"
  if [ -n "$bad_lines" ]; then
    bad DW05-CT-003-S02 "端口 $port 上存在非回环监听：$(printf '%s' "$bad_lines" | tr '\n' ',')（0.0.0.0/::/路由地址一律不允许）"
  else
    ok DW05-CT-003-S02 "端口 $port 的全部 LISTEN 都在回环：$(printf '%s' "$lines" | tr '\n' ',')"
  fi
  owner="$(ss -ltnpH 2>/dev/null | awk -v p=":$port\$" '$4 ~ p {print $0}' | sed 's/.*users://' || true)"
  echo "listen_owner_on_${port}=${owner:-unavailable(非 root 读不到 PID，属环境限制不属判据失败)}"
}

judge_bindings() {
  src="$1"; bindings="$2"
  n="$(printf '%s\n' "$bindings" | grep -c . || true)"
  echo "container_port_bindings($src)=$(printf '%s' "$bindings" | tr '\n' ' ')"
  if [ "$n" -eq 0 ]; then
    bad DW05-CT-003-S02 "[$src] 一条端口绑定都没读到：0.5 必须恰好发布一条回环映射，读不到即判红（没发布也不算通过）"
    return
  fi
  # 白名单：HostIp 必须恰为 127.0.0.1 或 ::1，其余（含空串、0.0.0.0、::、任意路由地址）一律红。
  printf '%s\n' "$bindings" | while IFS='|' read -r cport hip hport; do
    case "$hip" in
      127.0.0.1|::1) echo "WL-OK $cport $hip:$hport" ;;
      "") echo "WL-BAD $cport （HostIp 为空＝所有接口）:$hport" ;;
      *) echo "WL-BAD $cport $hip:$hport" ;;
    esac
  done > "${TMPDIR:-/tmp}/dw05wl.$$"
  wl_bad="$(grep '^WL-BAD' "${TMPDIR:-/tmp}/dw05wl.$$" || true)"
  rm -f "${TMPDIR:-/tmp}/dw05wl.$$"
  if [ -n "$wl_bad" ]; then
    bad DW05-CT-003-S02 "[$src] 有端口绑定的 HostIp 不在白名单 {127.0.0.1, ::1} 内：$(printf '%s' "$wl_bad" | sed 's/^WL-BAD //' | tr '\n' ',')"
  else
    ok DW05-CT-003-S02 "[$src] 全部 $n 条端口绑定的 HostIp 都在白名单 {127.0.0.1, ::1} 内"
  fi
  if [ "$n" -ne 1 ]; then
    bad DW05-CT-003-S02 "[$src] 读到 $n 条端口绑定，要求恰好 1 条：$(printf '%s' "$bindings" | tr '\n' ' ')"
  else
    want="8905/tcp|127.0.0.1|8905"
    if [ "$bindings" = "$want" ]; then
      ok DW05-CT-003-S02 "[$src] 端口绑定恰好一条且为 $want"
    else
      bad DW05-CT-003-S02 "[$src] 唯一那条端口绑定不是 $want，实际 $bindings"
    fi
  fi
}

judge_docker_ps() {
  src="$1"; rows="$2"
  echo "docker_ps_port_map($src)="
  printf '%s\n' "$rows" | sed 's/^/    /'
  others="$(printf '%s\n' "$rows" | grep -iE '(^|[^a-z0-9_-])(dw05|dingwei-dw05)' | grep -v '^dingwei-dw05-hub|' || true)"
  if [ -n "$others" ]; then
    bad DW05-CT-003-S02 "[$src] 除 hub 外还有名字带 dw05 的容器在跑（旁挂容器会绕开只问 hub 那一条判据）：$(printf '%s' "$others" | tr '\n' ';')"
  else
    ok DW05-CT-003-S02 "[$src] 除 dingwei-dw05-hub 外没有别的 dw05 容器"
  fi
  p8905="$(printf '%s\n' "$rows" | grep -E '(:|->)8905(->|/|,|$)' | grep -v '^dingwei-dw05-hub|' || true)"
  if [ -n "$p8905" ]; then
    bad DW05-CT-003-S02 "[$src] 宿主端口 8905 被 hub 以外的容器占着：$(printf '%s' "$p8905" | tr '\n' ';')"
  else
    ok DW05-CT-003-S02 "[$src] 宿主端口 8905 只被 dingwei-dw05-hub 占"
  fi
}

check_docker_ps() {
  if ! command -v docker >/dev/null 2>&1; then
    echo "SKIP DW05-CT-003-S02 跳过条件：本机没有 docker 命令（全机端口对照取不到）"
    return
  fi
  if ! rows="$(docker ps --format '{{.Names}}|{{.Ports}}' 2>/dev/null)"; then
    echo "SKIP DW05-CT-003-S02 跳过条件：当前用户无 docker 访问权（全机端口对照取不到）"
    return
  fi
  judge_docker_ps "docker ps" "$rows"
}

check_container() {
  name="$1"
  if ! command -v docker >/dev/null 2>&1; then
    echo "SKIP DW05-CT-003-S02 跳过条件：本机没有 docker 命令"
    return
  fi
  if ! docker inspect "$name" >/dev/null 2>&1; then
    echo "SKIP DW05-CT-003-S02 跳过条件：读不到容器 $name（未运行或当前用户无 docker 访问权）"
    return
  fi
  bindings="$(docker inspect -f '{{range $p, $conf := .NetworkSettings.Ports}}{{range $conf}}{{$p}}|{{.HostIp}}|{{.HostPort}}
{{end}}{{end}}' "$name" | grep -v '^$' || true)"
  judge_bindings "docker inspect $name" "$bindings"
  net="$(docker inspect -f '{{range $k, $v := .NetworkSettings.Networks}}{{$k}} {{end}}' "$name" | tr -s ' ')"
  echo "container_networks=$net"
  case "$net" in
    *bridge\ *|*\ bridge|bridge) bad DW05-CT-003-S02 "[docker inspect $name] 容器挂在默认桥 bridge 上：默认桥 icc=true，同机别的容器可直连 8905" ;;
    *dw05-net*) ok DW05-CT-003-S02 "[docker inspect $name] 容器只在 dw05-net 上" ;;
    *) bad DW05-CT-003-S02 "[docker inspect $name] 容器所在网络是 $net，既不是 dw05-net 也读不出来" ;;
  esac
}

if [ "$SELFTEST" -eq 0 ]; then
  if [ -n "$INSPECT_FILE" ]; then
    [ -f "$INSPECT_FILE" ] || { echo "FAIL DW05-CT-003-S02 端口绑定清单不存在：$INSPECT_FILE" >&2; exit 1; }
    judge_bindings "$INSPECT_FILE" "$(grep -v '^[[:space:]]*#' "$INSPECT_FILE" | grep -v '^$' || true)"
    [ "$RC" -eq 0 ] && echo "ALL_OK check-loopback-only inspect-file=$INSPECT_FILE"
    exit "$RC"
  fi
  if [ -n "$PS_FILE" ]; then
    [ -f "$PS_FILE" ] || { echo "FAIL DW05-CT-003-S02 端口表不存在：$PS_FILE" >&2; exit 1; }
    judge_docker_ps "$PS_FILE" "$(grep -v '^[[:space:]]*#' "$PS_FILE" | grep -v '^$' || true)"
    [ "$RC" -eq 0 ] && echo "ALL_OK check-loopback-only docker-ps-file=$PS_FILE"
    exit "$RC"
  fi
  check_port "$PORT"
  [ -z "$CONTAINER" ] || check_container "$CONTAINER"
  [ -z "$CONTAINER" ] || check_docker_ps
  [ "$RC" -eq 0 ] && echo "ALL_OK check-loopback-only port=$PORT"
  exit "$RC"
fi

# ---------------------------------------------------------------- 自测
command -v python3 >/dev/null 2>&1 || { echo "自测需要 python3" >&2; exit 2; }
fail_st=0
T="$(mktemp -d "${TMPDIR:-/tmp}/dw05lo.XXXXXX")"
trap 'rm -rf -- "$T"' EXIT INT TERM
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

echo "== 端口绑定清单：正例 =="
printf '8905/tcp|127.0.0.1|8905\n' > "$T/green.ports"
if "$0" --inspect-file "$T/green.ports" > "$T/green.log" 2>&1; then
  cat "$T/green.log"; echo "SELFTEST_OK case=bindings-loopback-only"
else
  cat "$T/green.log" >&2; echo "SELFTEST_FAIL case=bindings-loopback-only 期望绿" >&2; fail_st=1
fi

echo "== 变异：HostIp 写成一个路由地址（旧版黑名单写法会走 else 判绿）=="
printf '8905/tcp|1.2.3.4|8905\n' > "$T/routable.ports"
expect_red hostip-routable DW05-CT-003-S02 "$0" --inspect-file "$T/routable.ports"

echo "== 变异：HostIp 为空（等于所有接口）=="
printf '8905/tcp||8905\n' > "$T/empty.ports"
expect_red hostip-empty DW05-CT-003-S02 "$0" --inspect-file "$T/empty.ports"

echo "== 变异：HostIp 0.0.0.0 =="
printf '8905/tcp|0.0.0.0|8905\n' > "$T/anyaddr.ports"
expect_red hostip-0.0.0.0 DW05-CT-003-S02 "$0" --inspect-file "$T/anyaddr.ports"

echo "== 变异：并列多发布一条（运行期一半）=="
printf '8905/tcp|127.0.0.1|8905\n8905/tcp|0.0.0.0|9905\n' > "$T/extra.ports"
expect_red extra-published-port DW05-CT-003-S02 "$0" --inspect-file "$T/extra.ports"

echo "== 变异：一条绑定都没有（没发布也不算通过）=="
: > "$T/none.ports"
expect_red no-bindings DW05-CT-003-S02 "$0" --inspect-file "$T/none.ports"

echo "== 全机端口对照：正例（只有 hub 那一条 dw05 容器）=="
printf 'dingwei-dw05-hub|127.0.0.1:8905->8905/tcp\nother-app|0.0.0.0:18080->18080/tcp\n' > "$T/green.ps"
if "$0" --docker-ps-file "$T/green.ps" > "$T/greenps.log" 2>&1; then
  grep -E '^OK' "$T/greenps.log"; echo "SELFTEST_OK case=docker-ps-only-hub"
else
  cat "$T/greenps.log" >&2; echo "SELFTEST_FAIL case=docker-ps-only-hub 期望绿" >&2; fail_st=1
fi

echo "== 变异（R2 运行期一半）：旁挂一个 dw05 侧容器 =="
printf 'dingwei-dw05-hub|127.0.0.1:8905->8905/tcp\ndw05-side|0.0.0.0:9905->8905/tcp\n' > "$T/side.ps"
expect_red side-container-visible-in-docker-ps DW05-CT-003-S02 "$0" --docker-ps-file "$T/side.ps"

echo "== 变异：8905 被别的容器占着 =="
printf 'other-app|0.0.0.0:8905->8905/tcp\n' > "$T/taken.ps"
expect_red port-8905-taken-by-other DW05-CT-003-S02 "$0" --docker-ps-file "$T/taken.ps"

pick_port() {
  p=18905
  while [ "$p" -lt 18999 ]; do
    if ! ss -ltnH 2>/dev/null | awk '{print $4}' | grep -qE "[:.]${p}\$"; then printf '%s' "$p"; return; fi
    p=$((p + 1))
  done
  echo "找不到空闲自测端口" >&2; exit 2
}
if command -v ss >/dev/null 2>&1; then
  P="$(pick_port)"
  serve() {
    python3 -m http.server "$P" --bind "$1" --directory "$T" >"$T/http.log" 2>&1 &
    SRV=$!
    i=0
    while [ "$i" -lt 100 ]; do
      ss -ltnH 2>/dev/null | awk '{print $4}' | grep -qE "[:.]${P}\$" && return 0
      i=$((i + 1)); sleep 0.05
    done
    echo "自测监听没起来（$1:$P）" >&2; return 1
  }
  stop() { kill "$SRV" 2>/dev/null || true; wait "$SRV" 2>/dev/null || true;
    i=0; while [ "$i" -lt 100 ]; do
      ss -ltnH 2>/dev/null | awk '{print $4}' | grep -qE "[:.]${P}\$" || return 0
      i=$((i + 1)); sleep 0.05
    done; }

  echo "== ss 这一支 · 边界：端口上没有任何监听 =="
  expect_red no-listener DW05-CT-003-S02 "$0" --port "$P"

  echo "== ss 这一支 · 正例：绑 127.0.0.1 =="
  serve 127.0.0.1
  out="$("$0" --port "$P" 2>&1 || true)"
  printf '%s\n' "$out"
  printf '%s\n' "$out" | grep -q '^ALL_OK' || { echo "SELFTEST_FAIL case=loopback 期望绿" >&2; fail_st=1; }
  stop

  echo "== ss 这一支 · 变异：把监听改成 0.0.0.0 =="
  serve 0.0.0.0
  expect_red bind-0.0.0.0 DW05-CT-003-S02 "$0" --port "$P"
  stop
else
  echo "SKIP ss 这一支 跳过条件：本机没有 ss"
fi
exit "$fail_st"
