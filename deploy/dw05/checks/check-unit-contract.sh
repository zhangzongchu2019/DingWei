#!/bin/sh
# 判据：常驻形态、资源限额、日志去向、以及「宿主侧只在回环上发布」的**静态**一半
# （DW05-CT-003-S01、S03、S04、S05、S06）。
#
# 用法：
#   deploy/dw05/checks/check-unit-contract.sh [--unit F] [--image-env F]
#   deploy/dw05/checks/check-unit-contract.sh --from-systemctl dingwei-dw05-hub.service   # 判生效配置（含 drop-in）
#   deploy/dw05/checks/check-unit-contract.sh --self-test
set -eu
cd "$(dirname "$0")/../../.."
ROOT="$(pwd)"
UNIT="$ROOT/deploy/dw05/dingwei-dw05-hub.service"
IMAGE_ENV=""
FROM_SYSTEMCTL=""
SELFTEST=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --unit) UNIT="$2"; shift 2 ;;
    --image-env) IMAGE_ENV="$2"; shift 2 ;;
    --from-systemctl) FROM_SYSTEMCTL="$2"; shift 2 ;;
    --self-test) SELFTEST=1; shift ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

RC=0
ok() { printf 'OK %s %s\n' "$1" "$2"; }
bad() { printf 'FAIL %s %s\n' "$1" "$2" >&2; RC=1; }

# 取某条指令的**生效值**（最后一次赋值）。systemd 对标量指令就是这么取的。
last_value() {
  printf '%s\n' "$2" | grep "^$1=" | tail -1 | sed "s/^$1=//"
}
line_match() {   # $1=文本 $2=glob
  printf '%s\n' "$1" | {
    while IFS= read -r _lm; do
      # shellcheck disable=SC2254
      case "$_lm" in
        $2) exit 0 ;;
      esac
    done
    exit 1
  }
}
# 整段文本里有没有这个**字面子串**。纯 shell。回 0＝有。
has_substr() {   # $1=文本 $2=字面子串
  case "$1" in
    *"$2"*) return 0 ;;
  esac
  return 1
}
has_empty_assign() {   # $1=unit 正文 $2=键名
  printf '%s\n' "$1" | {
    while IFS= read -r _ea; do
      case "$_ea" in
        "$2"=*)
          case "${_ea#"$2"=}" in
            *[![:space:]]*) ;;
            *) exit 0 ;;
          esac ;;
      esac
    done
    exit 1
  }
}
count_assign() {   # $1=指令名 $2=unit 正文 → 该指令的赋值次数（纯 shell，不经任何外部命令）
  printf '%s\n' "$2" | {
    _ca=0
    while IFS= read -r _cal; do
      case "$_cal" in
        "$1="*) _ca=$((_ca + 1)) ;;
      esac
    done
    printf '%s' "$_ca"
  }
}
nonblank_count() {   # $1=文本 → 非空白行条数（纯 shell，同上）
  printf '%s\n' "$1" | {
    _nb=0
    while IFS= read -r _nbl; do
      case "$_nbl" in
        *[![:space:]]*) _nb=$((_nb + 1)) ;;
      esac
    done
    printf '%s' "$_nb"
  }
}
_FL_NL='
'
first_line() { printf '%s' "${1%%"$_FL_NL"*}"; }
# 取「匹配某正则的那些行」。🔴 **不许把 grep 的失败折成「一行都没匹到」**：
#    这几处的空串都被读成「没有错」（`unit_err` 为空＝无语法/指令错，直接发绿），
#    所以 grep 自己出错必须单独报，不留中间地带。
# 回 0＝匹完了（stdout 是匹到的行，空串表示真的一行都没有）；回 1＝没匹成（stdout 是原因）。
filter_lines() {   # $1=ERE $2=文本
  _fl_rc=0
  _fl_out="$(printf '%s\n' "$2" | grep -E -e "$1" 2>&1)" || _fl_rc=$?
  if [ "$_fl_rc" -gt 1 ]; then
    printf '%s' "按 /$1/ 取行时 grep 自己出错（rc=$_fl_rc，注意：不是「一行都没匹到」）：$(printf '%s' "$_fl_out" | tr '\n' '|')"
    return 1
  fi
  if [ "$_fl_rc" -eq 0 ] && [ -z "$_fl_out" ]; then
    printf '%s' "按 /$1/ 取行时 grep 回 rc=0（＝至少匹到一行）却一个字节都没输出 —— 这次取数没立住"
    return 1
  fi
  if [ "$_fl_rc" -eq 1 ] && [ -n "$_fl_out" ]; then
    printf '%s' "按 /$1/ 取行时 grep 回 rc=1（＝一行都没匹到）却有输出：$(printf '%s' "$_fl_out" | tr '\n' '|')"
    return 1
  fi
  printf '%s' "$_fl_out"
}

# 把 ExecStart 里**全部**发布相关的项解析出来，一行一条。
# 覆盖：-p X / -pX / --publish X / --publish=X / --expose X / --expose=X
#       -P / --publish-all / 短选项聚合（如 -dp X、-itp X）
# 输出形如 "publish 127.0.0.1:8905:8905" / "expose 9000" / "publish-all -P"
collect_publish() {
  # shellcheck disable=SC2086
  set -- $1
  while [ "$#" -gt 0 ]; do
    tok="$1"
    case "$tok" in
      --publish=*) echo "publish ${tok#--publish=}" ;;
      --publish) shift; [ "$#" -gt 0 ] && echo "publish $1" ;;
      --expose=*) echo "expose ${tok#--expose=}" ;;
      --expose) shift; [ "$#" -gt 0 ] && echo "expose $1" ;;
      --publish-all|--publish-all=*) echo "publish-all $tok" ;;
      --*) : ;;
      -*)
        letters="${tok#-}"
        case "$letters" in
          *P*) echo "publish-all $tok" ;;
        esac
        # 形如 -p8905:8905 / -dp8905:8905：p 后面直接跟值
        rest_after_p="${letters#*p}"
        case "$letters" in
          *p*)
            if [ -n "$rest_after_p" ]; then
              echo "publish $rest_after_p"
            else
              shift; [ "$#" -gt 0 ] && echo "publish $1"
            fi
            ;;
        esac
        ;;
    esac
    [ "$#" -gt 0 ] && shift
  done
}

exec_lines_of() {
  printf '%s\n' "$2" | awk -v pfx="$1" '
    index($0, pfx) == 1 { f = 1; line = $0 }
    f && index($0, pfx) != 1 { line = line " " $0 }
    f { if ($0 !~ /\\$/) { print line; f = 0 } }
  ' | sed 's/\\ / /g'
}

run_checks() {
  unit_label="$1"; body="$2"
  TMP_BODY="$(mktemp "${TMPDIR:-/tmp}/dw05uc.XXXXXX")"
  # 主 ExecStart（不含 Pre／Post）：限额、日志、镜像引用这些判据只看它。
  exec_start="$(printf '%s\n' "$body" | awk '/^ExecStart=/{f=1} f{printf "%s ", $0} f&&!/\\$/{exit}' | sed 's/\\ / /g')"
  # 发布面判据看**全部** ExecStart*（Pre／Post 里同样能 docker run）。
  exec_all="$(exec_lines_of ExecStart "$body")"

  if [ -z "$exec_start" ]; then
    bad DW05-CT-003-S01 "[$unit_label] 取不到主 ExecStart= 的命令行（空输入）：本脚本的限额、加固、日志、镜像引用四组判据全都从它算出来，取不到就等于那几组一条都没判 —— 一律判红，不在空输入上回绿"
  else
    ok DW05-CT-003-S01 "[$unit_label] 取到主 ExecStart= 命令行（$(printf '%s' "$exec_start" | wc -c) 字节），下面按它判的那几组判据有真实输入"
  fi

  # ---- S01 宿主侧只在回环上发布（按解析出的**全部**发布项判）
  n_exec_start="$(count_assign ExecStart "$body")"
  if has_empty_assign "$body" ExecStart; then
    bad DW05-CT-003-S01 "[$unit_label] 出现空的 ExecStart= 重置：drop-in 整条换掉发布映射的标准手法，不许有"
  elif [ "$n_exec_start" -ne 1 ]; then
    bad DW05-CT-003-S01 "[$unit_label] ExecStart= 出现 $n_exec_start 次，要求恰好 1 次（多条即有人在追加或替换）"
  else
    ok DW05-CT-003-S01 "[$unit_label] ExecStart= 恰好 1 次且无空赋值重置"
  fi

  # 🔴 发布项从**每一条** ExecStart*= 解析（R2），不只第一条 ExecStart=。
  specs="$(collect_publish "$exec_all")"
  pub_list="$(printf '%s\n' "$specs" | awk '$1=="publish"{print $2}')"
  n_pub="$(nonblank_count "$pub_list")"
  echo "[$unit_label] parsed_publish_specs=$(printf '%s' "$pub_list" | tr '\n' ',')"
  if [ "$n_pub" -ne 1 ]; then
    bad DW05-CT-003-S01 "[$unit_label] 解析出 $n_pub 条发布映射，要求恰好 1 条：$(printf '%s' "$pub_list" | tr '\n' ',')"
  elif [ "$pub_list" = "127.0.0.1:8905:8905" ]; then
    ok DW05-CT-003-S01 "[$unit_label] 发布映射恰好一条且绑死回环：127.0.0.1:8905:8905"
  else
    bad DW05-CT-003-S01 "[$unit_label] 发布映射不是 127.0.0.1:8905:8905，实际：$pub_list"
  fi
  # 逐条再核一遍 HostIp：集合里任何一条不以 127.0.0.1: 开头即红（白名单语义）。
  bad_pub=""
  printf '%s\n' "$pub_list" > "$TMP_BODY"
  while IFS= read -r _bp; do
    case "$_bp" in
      '') ;;
      127.0.0.1:*) ;;
      *) bad_pub="$bad_pub$_bp;" ;;
    esac
  done < "$TMP_BODY"
  if [ -n "$bad_pub" ]; then
    bad DW05-CT-003-S01 "[$unit_label] 有发布映射未绑回环：$(printf '%s' "$bad_pub" | tr '\n' ',')"
  else
    ok DW05-CT-003-S01 "[$unit_label] 全部发布映射都以 127.0.0.1: 开头"
  fi
  if line_match "$specs" 'publish-all*'; then
    bad DW05-CT-003-S01 "[$unit_label] 出现 --publish-all/-P（含短选项聚合）：会把镜像里所有 EXPOSE 端口发布到 0.0.0.0"
  else
    ok DW05-CT-003-S01 "[$unit_label] 没有 --publish-all/-P"
  fi
  side_run=""
  printf '%s\n' "$body" > "$TMP_BODY"
  while IFS= read -r _sr; do
    case "$_sr" in
      ExecStartPre=*|ExecStartPost=*)
        case "$_sr" in
          *"docker run"*|*"docker  run"*) side_run="$side_run$_sr;" ;;
        esac ;;
    esac
  done < "$TMP_BODY"
  if [ -n "$side_run" ]; then
    bad DW05-CT-003-S01 "[$unit_label] ExecStartPre/Post 里出现了 docker run（R2）：旁挂一个容器就能把别的端口发到 0.0.0.0，而运行期那一半只问 hub 这一个容器：$(printf '%s' "$side_run" | tr '\n' ';')"
  else
    ok DW05-CT-003-S01 "[$unit_label] ExecStartPre/Post 里没有 docker run"
  fi
  if line_match "$specs" 'expose*'; then
    bad DW05-CT-003-S01 "[$unit_label] 出现 --expose：它与 -P 合起来就是对外发布，不许在 run 命令里出现"
  else
    ok DW05-CT-003-S01 "[$unit_label] 没有 --expose"
  fi
  if has_substr "$exec_all" '--network=host' || has_substr "$exec_all" '--network host'; then
    bad DW05-CT-003-S01 "[$unit_label] 出现 --network host：容器与宿主共用 netns，容器内的 0.0.0.0 监听就是宿主上的对外监听"
  else
    ok DW05-CT-003-S01 "[$unit_label] 没有 --network host（容器在自己的 netns 里，容器内绑 0.0.0.0 不构成宿主对外监听）"
  fi
  # 🔴 专用网络，不用默认桥：默认桥 icc=true，
  #    同机其它容器可以直接连 0.5 容器的 8905，不经回环发布端口。
  if has_substr "$exec_start" '--network dw05-net'; then
    ok DW05-CT-003-S01 "[$unit_label] 显式 --network dw05-net（0.5 专用网络，不挂默认桥）"
  else
    bad DW05-CT-003-S01 "[$unit_label] 没有显式 --network dw05-net：挂默认桥时同机其它容器可直连 8905（默认桥 icc=true）"
  fi

  # ---- S03 常驻与重启（按生效值判）
  for pair in 'Type=exec' 'Restart=always'; do
    k="${pair%%=*}"; want="${pair#*=}"
    got="$(last_value "$k" "$body")"
    if [ "$got" = "$want" ]; then
      ok DW05-CT-003-S03 "[$unit_label] $k 生效值=$got"
    else
      bad DW05-CT-003-S03 "[$unit_label] $k 生效值=${got:-（缺）}，要求 $want（systemd 取最后一次赋值，末尾追加一行就能翻盘）"
    fi
  done
  for k in RestartSec StartLimitIntervalSec StartLimitBurst ExecStop TimeoutStopSec; do
    got="$(last_value "$k" "$body")"
    if [ -n "$got" ]; then
      ok DW05-CT-003-S03 "[$unit_label] $k 生效值=$got"
    else
      bad DW05-CT-003-S03 "[$unit_label] 缺 $k"
    fi
  done
  if has_substr "$exec_start" '--rm'; then
    ok DW05-CT-003-S03 "[$unit_label] docker run --rm：退出即清容器，重启不会撞同名容器"
  else
    bad DW05-CT-003-S03 "[$unit_label] 缺 --rm"
  fi

  # ---- S04 资源限额
  for flag in '--memory 2g' '--memory-swap 2g' '--pids-limit 512' '--cpus 2' '--ulimit nofile=65536:65536'; do
    if has_substr "$exec_start" "$flag"; then
      ok DW05-CT-003-S04 "[$unit_label] 容器侧限额 $flag"
    else
      bad DW05-CT-003-S04 "[$unit_label] 缺容器侧限额 $flag（写在 unit 的 LimitNOFILE/MemoryMax 上管不到容器里的进程）"
    fi
  done
  got="$(last_value LimitNOFILE "$body")"
  if [ "$got" = 65536 ]; then
    ok DW05-CT-003-S04 "[$unit_label] 单元侧 LimitNOFILE 生效值=65536（只管 docker 客户端，与容器侧 --ulimit 两处都要有）"
  else
    bad DW05-CT-003-S04 "[$unit_label] 单元侧 LimitNOFILE 生效值=${got:-（缺）}，要求 65536"
  fi
  got="$(last_value MemoryAccounting "$body")"
  if [ "$got" = yes ]; then
    ok DW05-CT-003-S04 "[$unit_label] 单元侧 MemoryAccounting 生效值=yes"
  else
    bad DW05-CT-003-S04 "[$unit_label] 单元侧 MemoryAccounting 生效值=${got:-（缺）}，要求 yes"
  fi
  for flag in '--read-only' '--cap-drop ALL' '--security-opt no-new-privileges'; do
    if has_substr "$exec_start" "$flag"; then
      ok DW05-CT-003-S04 "[$unit_label] 容器侧加固 $flag"
    else
      bad DW05-CT-003-S04 "[$unit_label] 缺容器侧加固 $flag"
    fi
  done

  # ---- S05 日志去向
  if has_substr "$exec_start" '--log-driver journald'; then
    ok DW05-CT-003-S05 "[$unit_label] --log-driver journald"
  else
    bad DW05-CT-003-S05 "[$unit_label] 缺 --log-driver journald"
  fi
  if has_substr "$exec_start" '--log-driver json-file'; then
    bad DW05-CT-003-S05 "[$unit_label] 用了 json-file：日志会在 /srv/docker-data 下无声长大，且与宿主日志轮转脱节"
  else
    ok DW05-CT-003-S05 "[$unit_label] 没有 json-file"
  fi
  got="$(last_value SyslogIdentifier "$body")"
  if [ "$got" = dingwei-dw05-hub ]; then
    ok DW05-CT-003-S05 "[$unit_label] SyslogIdentifier 生效值=$got（journalctl -t 能单独取本服务）"
  else
    bad DW05-CT-003-S05 "[$unit_label] SyslogIdentifier 生效值=${got:-（缺）}，要求 dingwei-dw05-hub"
  fi

  # ---- S06 镜像按 ID/digest 钉死
  if has_empty_assign "$body" EnvironmentFile; then
    bad DW05-CT-003-S06 "[$unit_label] 出现空的 EnvironmentFile= 重置：镜像引用的来源被清掉了"
  elif line_match "$body" 'EnvironmentFile=/etc/dingwei-dw05/image.env*'; then
    ok DW05-CT-003-S06 "[$unit_label] 镜像引用来自 /etc/dingwei-dw05/image.env"
  else
    bad DW05-CT-003-S06 "[$unit_label] 缺 EnvironmentFile=/etc/dingwei-dw05/image.env"
  fi
  if has_substr "$exec_start" '${DW05_IMAGE}'; then
    ok DW05-CT-003-S06 "[$unit_label] ExecStart 用 \${DW05_IMAGE}，回退只改那一行"
  else
    bad DW05-CT-003-S06 "[$unit_label] ExecStart 没有用 \${DW05_IMAGE}（把 tag 写死在 unit 里，回退就要改 unit）"
  fi
  if [ -z "$exec_start" ]; then
    bad DW05-CT-003-S06 "[$unit_label] 「没写死可变标签」这一项**没判成**（注意：不是「没写死」）：主 ExecStart= 的命令行是空的，没有任何东西可匹 —— 空输入不许回绿"
  elif has_substr "$exec_start" ' dingwei-dw05-hub:0' || has_substr "$exec_start" ' dingwei-dw05-hub:1' \
       || has_substr "$exec_start" ' dingwei-dw05-hub:2' || has_substr "$exec_start" ' dingwei-dw05-hub:3' \
       || has_substr "$exec_start" ' dingwei-dw05-hub:4' || has_substr "$exec_start" ' dingwei-dw05-hub:5' \
       || has_substr "$exec_start" ' dingwei-dw05-hub:6' || has_substr "$exec_start" ' dingwei-dw05-hub:7' \
       || has_substr "$exec_start" ' dingwei-dw05-hub:8' || has_substr "$exec_start" ' dingwei-dw05-hub:9'; then
    bad DW05-CT-003-S06 "[$unit_label] ExecStart 里直接写了可变标签：标签会被重推，不构成来源"
  else
    ok DW05-CT-003-S06 "[$unit_label] ExecStart 里没有写死可变标签（在一条 $(printf '%s' "$exec_start" | wc -c) 字节的真实命令行上判的）"
  fi
}

body_of_file() { sed 's/^[[:space:]]*#.*$//' "$1"; }

path_unseeable() {
  d="$(dirname "$1")"
  while [ -n "$d" ] && [ "$d" != "/" ] && [ "$d" != "." ]; do
    if [ -e "$d" ] && [ ! -x "$d" ]; then printf '%s' "$d"; return 0; fi
    d="$(dirname "$d")"
  done
  return 1
}
gate_unit_input() {
  u="$1"
  if [ ! -e "$u" ]; then
    if blocker="$(path_unseeable "$u")"; then
      echo "FAIL DW05-CT-003-S03 unit **读不到**（注意：不是「不存在」）：$u 的上级目录 $blocker 当前用户 $(id -un) 穿不过去，看不见里面有没有这份 unit。请以读得到它的身份重跑，再据结果下结论" >&2
      exit 1
    fi
    echo "FAIL DW05-CT-003-S03 unit 文件不存在：$u" >&2
    exit 1
  fi
  if [ ! -f "$u" ]; then
    echo "FAIL DW05-CT-003-S03 unit 不是常规文件：$u（type=$(stat -c '%F' "$u" 2>/dev/null || echo 未知)）" >&2
    exit 1
  fi
  if ! ( : < "$u" ) 2>/dev/null; then
    echo "FAIL DW05-CT-003-S03 unit **读不到**（权限不足，不是「不存在」，更不是「空输入」）：$u mode=0$(stat -c '%a' "$u" 2>/dev/null || echo '???') owner=$(stat -c '%U:%G' "$u" 2>/dev/null || echo '?:?')，当前用户 $(id -un) 打不开它 —— 本脚本下面那十几条反向判据在空 body 上会分项回绿，所以这里直接退，一条分项都不判" >&2
    exit 1
  fi
}

check_image_env() {
  f="$1"
  if [ ! -e "$f" ]; then
    if blocker="$(path_unseeable "$f")"; then
      bad DW05-CT-003-S06 "image.env **读不到**（注意：不是「不存在」）：$f 的上级目录 $blocker 当前用户 $(id -un) 穿不过去，看不见里面有没有这份 image.env —— 不要照着「不存在」去重装一份（那会盖掉真正的镜像钉值），请以进得去那个目录的身份重跑"
      return
    fi
    bad DW05-CT-003-S06 "image.env 不存在：$f（上级目录都穿得过去，确实没有这份文件）"
    return
  fi
  if [ ! -f "$f" ]; then
    bad DW05-CT-003-S06 "image.env 不是常规文件：$f（type=$(stat -c '%F' "$f" 2>/dev/null || echo 未知)）"
    return
  fi
  if ! ( : < "$f" ) 2>/dev/null; then
    bad DW05-CT-003-S06 "image.env **读不到**（权限不足，不是「不存在」，更不是「DW05_IMAGE 写错了」）：$f mode=0$(stat -c '%a' "$f" 2>/dev/null || echo '???') owner=$(stat -c '%U:%G' "$f" 2>/dev/null || echo '?:?')，当前用户 $(id -un) 打不开它 —— 请以读得到它的身份重跑，再据结果下结论"
    return
  fi
  if [ ! -s "$f" ]; then
    bad DW05-CT-003-S06 "image.env **是空的**（0 字节；注意：不是「读不到」，也不是「DW05_IMAGE 写错了」）：$f —— 空文件里没有任何可判的镜像钉值"
    return
  fi
  raw_rc=0
  raw="$(sed -n 's/^DW05_IMAGE=//p' "$f" 2>&1)" || raw_rc=$?
  if [ "$raw_rc" -ne 0 ]; then
    bad DW05-CT-003-S06 "image.env 里的 DW05_IMAGE **没读成**（注意：不是「值不对」）：sed rc=$raw_rc，原文「$(printf '%s' "$raw" | tr '\n' '|')」（$f）"
    return
  fi
  if [ -z "$raw" ]; then
    bad DW05-CT-003-S06 "image.env 里**没有 DW05_IMAGE= 这一行**（注意：不是「值不是 sha256: 开头」）：$f 共 $(wc -c < "$f") 字节，但一行 DW05_IMAGE= 都没有 —— 空值不许拿去跟 sha256: 比，那会把「这一行丢了」报成「值写错了」"
    return
  fi
  v="$(printf '%s\n' "$raw" | head -1)"
  case "$v" in
    sha256:*) ;;
    *) bad DW05-CT-003-S06 "DW05_IMAGE=$v 不是 sha256: 开头的镜像 ID"; return ;;
  esac
  d="${v#sha256:}"
  if [ "${#d}" -eq 64 ] && ! printf '%s' "$d" | grep -q '[^0-9a-f]'; then
    ok DW05-CT-003-S06 "DW05_IMAGE 按 64 位 sha256 钉死（在一份读得到、非空、确有 DW05_IMAGE= 那一行的 image.env 上判的：$f）"
  else
    bad DW05-CT-003-S06 "DW05_IMAGE 的 sha256 不是 64 位小写十六进制：$v"
  fi
}

UNKNOWN_PAT='[Uu]nknown[[:space:]]+(lvalue|key|section|setting|directive)|Failed to parse|Invalid'
UNKNOWN_KEY_PAT='[Uu]nknown[[:space:]]+(lvalue|key|section|setting|directive)'
PROBE_KEY=DW05ProbeUnknownDirective

av_run() {
  printf '%s\n' "$1" > "$2"
  _av_rc=0
  _av_out="$(systemd-analyze verify "$2" 2>&1)" || _av_rc=$?
  printf '%s' "$_av_rc" > "$3"
  printf '%s\n' "$_av_out"
}
word_re() { printf '(^|[^A-Za-z0-9_])%s([^A-Za-z0-9_]|$)' "$1"; }
msgs_of_unit() {
  printf '%s\n' "$1" | while IFS= read -r _ml; do
    case "$_ml" in
      "$2":*) ;;
      *) continue ;;
    esac
    _rest="${_ml#"$2":}"
    _lno="${_rest%%:*}"
    case "$_lno" in
      ''|*[!0-9]*) printf '%s\n' "$_rest" ;;
      *) _body="${_rest#"$_lno":}"; printf '%s\n' "${_body# }" ;;
    esac
  done
}

systemd_verify() {
  unit="$1"
  if ! command -v systemd-analyze >/dev/null 2>&1; then
    echo "SKIP DW05-CT-003-S03 systemd-analyze 不在本机（跳过条件：命令不存在；上线机上必跑）"
    return
  fi
  ubody="$(cat "$unit")"
  avd="$(mktemp -d "${TMPDIR:-/tmp}/dw05av.XXXXXX")"
  mkdir -p "$avd/real" "$avd/probe"
  real_path="$avd/real/dingwei-dw05-hub.service"
  probe_path="$avd/probe/dingwei-dw05-hub.service"
  out="$(av_run "$ubody" "$real_path" "$avd/rc-real")"
  out_rc="$(cat "$avd/rc-real")"

  # ---- 措辞假设自身的判据：拿一条必然未知的指令探当前宿主。
  # 追加一个 [Service] 节（systemd 允许同名节重复出现），这样无论喂进来的是仓内 unit、
  # drop-in 合并后的 `systemctl cat` 形状、还是自测里那份空壳，探针键都落在 [Service] 里。
  probe_out="$(av_run "$ubody
[Service]
$PROBE_KEY=1" "$probe_path" "$avd/rc-probe")"
  probe_rc="$(cat "$avd/rc-probe")"
  rm -rf -- "$avd"
  probe_msgs="$(msgs_of_unit "$probe_out" "$probe_path")"
  probe_any=''; probe_hit=''; unit_err=''
  _p_any=''; _p_key=''; _p_hit=''; _u_err=''
  unit_msgs="$(msgs_of_unit "$out" "$real_path")"
  if ! _p_any="$(filter_lines "$(word_re "$PROBE_KEY")" "$probe_msgs")" \
     || ! _p_key="$(filter_lines "$UNKNOWN_KEY_PAT" "$probe_msgs")" \
     || ! _p_hit="$(filter_lines "$(word_re "$PROBE_KEY")" "$_p_key")" \
     || ! _u_err="$(filter_lines "$UNKNOWN_PAT" "$unit_msgs")"; then
    bad DW05-CT-003-S03 "探针与真 unit 的那几次取行里有**没匹成**的（注意：不是「一行都没匹到」，更不是「无语法/指令错」）：探针键名「$_p_any」／未知指令措辞「$_p_key」／两者同行「$_p_hit」／真 unit 的错「$_u_err」—— 取数没立住，这一项一条绿都不发。verify 原始输出照录（真 unit rc=$out_rc）：$(printf '%s' "$out" | tr '\n' '|')"
    return
  fi
  probe_any="$(first_line "$_p_any")"
  probe_hit="$(first_line "$_p_hit")"
  unit_err="$(first_line "$_u_err")"
  echo "unknown_directive_probe=$(printf '%s' "${probe_any:-（本宿主对它一声不吭）}" | tr '\n' '|') probe_verify_rc=$probe_rc unit_verify_rc=$out_rc systemd=$(systemd-analyze --version 2>/dev/null | head -1)"
  if [ -n "$probe_hit" ]; then
    ok DW05-CT-003-S03 "未知指令探针命中：对一条必然未知的 $PROBE_KEY=1，本宿主报「$probe_hit」，本脚本的正则对它有命中 —— 按措辞判这把刀在这台机上是活的"
  elif [ -n "$probe_any" ]; then
    bad DW05-CT-003-S03 "**措辞假设已失效**：本宿主确实报了那条必然未知的指令（原文：$probe_any），但本脚本按措辞判「未知指令」的正则 /$UNKNOWN_KEY_PAT/ 对它 0 条命中 —— 这把刀在这台机上是死的，unit 里塞未知指令会被无声放行。要改的是正则（照录上面那句原文），不是把这条红关掉"
  else
    bad DW05-CT-003-S03 "**措辞假设已失效**（更彻底的一种）：往 unit 里塞了 $PROBE_KEY=1 这条必然未知的指令，本宿主的 systemd-analyze verify 对它**一声不吭**（整份输出里 $PROBE_KEY 一次都没出现）—— 不是正则的问题，是「按 verify 的措辞判未知指令」这条路在这台机上整条失效，得换一种不依赖它的判法。探针原始输出：$(printf '%s' "$probe_out" | tr '\n' '|')"
  fi

  if [ "$out_rc" -ne 0 ]; then
    # 🔴 退出码不许消去：未知指令这一类 verify 回 0，但别的失败它是回非零的
    #    （例如 ExecStart 指到一个不存在的可执行件 → rc=1，那正是 203/EXEC 的前身）。
    bad DW05-CT-003-S03 "systemd-analyze verify 对真 unit **返回了非零退出码**（rc=$out_rc，注意：不是「措辞上没匹到」）：按措辞判只覆盖「未知指令」那一类（它回 0），退出码非零说明 verify 自己就判定这份 unit 有问题 —— 原始输出照录：$(printf '%s' "$out" | tr '\n' '|')"
  elif [ -z "$probe_hit" ]; then
    bad DW05-CT-003-S03 "「systemd-analyze verify 无语法/指令错」这一项**没判成**（注意：不是「无错」）：措辞假设在本宿主上没立住（见上一条），拿同一个正则去判真 unit 得到的绿什么都不保证。真 unit 的原始输出照录备查（verify rc=$out_rc）：$(printf '%s' "$out" | tr '\n' '|')"
  elif [ -n "$unit_err" ]; then
    bad DW05-CT-003-S03 "systemd-analyze verify 报语法/指令错（这一行说的就是本 unit）：$unit_err"
  else
    ok DW05-CT-003-S03 "systemd-analyze verify 无语法/指令错（verify rc=$out_rc，且在一次已被探针证明抓得到未知指令的判法上判的；按「同一行里带本 unit 路径」取，别的 unit 的提示不计）$([ -n "$out" ] && printf '（环境类提示，含别的 unit 的：%s）' "$(printf '%s' "$out" | tr '\n' '|')")"
  fi
}

if [ "$SELFTEST" -eq 0 ]; then
  if [ -n "$FROM_SYSTEMCTL" ]; then
    # 🔴 判**生效配置**（含 drop-in）。/etc/systemd/system/x.service.d/*.conf 里
    #    先 `ExecStart=` 清空再给一行，就能把发布映射整条换掉，而仓内副本一个字没变。
    if ! command -v systemctl >/dev/null 2>&1; then
      echo "SKIP DW05-CT-003-S01 跳过条件：本机没有 systemctl（--from-systemctl 只在上线机上有意义）"
      exit 0
    fi
    if ! cat_out="$(systemctl cat "$FROM_SYSTEMCTL" 2>&1)"; then
      bad DW05-CT-003-S01 "systemctl cat $FROM_SYSTEMCTL 读不到：$(printf '%s' "$cat_out" | head -1)"
      exit "$RC"
    fi
    # `systemctl cat` rc=0 但输出是空的（单元被屏蔽成 /dev/null、或某些版本对空片段就这样）：
    # 空输入同样不许往下判 —— 理由与 --unit 那一支完全一样。
    if ! printf '%s\n' "$cat_out" | grep -q '[^[:space:]]'; then
      bad DW05-CT-003-S01 "systemctl cat $FROM_SYSTEMCTL rc=0 但**输出是空的**（注意：不是「读不到」也不是「合规」）：没有任何可判的生效配置，本脚本那十几条反向判据在空输入上会分项回绿，所以这里直接判红"
      exit "$RC"
    fi
    echo "systemctl_cat_sources=$(printf '%s\n' "$cat_out" | grep -c '^# /' || true)"
    cat_body="$(printf '%s\n' "$cat_out" | sed 's/^[[:space:]]*#.*$//')"
    if ! printf '%s\n' "$cat_body" | grep -q '[^[:space:]]'; then
      bad DW05-CT-003-S01 "systemctl cat $FROM_SYSTEMCTL **只回来源注释、没有一行可判的生效配置**（注意：不是「输出是空的」，更不是「合规」）：$(printf '%s\n' "$cat_out" | grep -c '^#' || true) 行注释、0 行正文 —— 单元被屏蔽成 /dev/null 或片段为空时就长这样。那十几条反向判据在空 body 上会分项回绿，所以这里直接退，一条分项都不判。原文照录：$(printf '%s' "$cat_out" | tr '\n' '|')"
      exit "$RC"
    fi
    run_checks "systemctl cat $FROM_SYSTEMCTL" "$cat_body"
    [ "$RC" -eq 0 ] && echo "ALL_OK check-unit-contract from-systemctl=$FROM_SYSTEMCTL"
    exit "$RC"
  fi
  gate_unit_input "$UNIT"
  UNIT_BODY="$(body_of_file "$UNIT")"
  if ! printf '%s\n' "$UNIT_BODY" | grep -q '[^[:space:]]'; then
    echo "FAIL DW05-CT-003-S03 unit 读得到，但剥掉注释之后**一行可判的内容都没有**（注意：不是「读不到」）：$UNIT 共 $(wc -c < "$UNIT") 字节 —— 0 字节的文件和整份都是注释的文件都长这个样子，两种都不许往下判" >&2
    exit 1
  fi
  run_checks "$UNIT" "$UNIT_BODY"
  [ -z "$IMAGE_ENV" ] || check_image_env "$IMAGE_ENV"
  systemd_verify "$UNIT"
  [ "$RC" -eq 0 ] && echo "ALL_OK check-unit-contract unit=$UNIT"
  exit "$RC"
fi

# ---------------------------------------------------------------- 自测
T="$(mktemp -d "${TMPDIR:-/tmp}/dw05unitst.XXXXXX")"
trap 'rm -rf -- "$T"' EXIT INT TERM
fail_st=0
expect_red() {
  name="$1"; want="$2"; verdict="$3"; shift 3
  if out="$("$@" 2>&1)"; then rc=0; else rc=$?; fi
  _er_pat="^FAIL $want \\(\\[[^]]*\\] \\)*$verdict"
  if printf '%s\n' "$out" | grep -q "$_er_pat" && [ "$rc" -ne 0 ] \
     && ! printf '%s\n' "$PRISTINE_OUT" | grep -q "$_er_pat"; then
    printf '%s\n' "$out" | grep "$_er_pat" | head -1
    echo "SELFTEST_OK mutation=$name red_on=$want effect=red rc=$rc（判词「$verdict」就在编号之后；原件上没有这一条红）"
  else
    echo "SELFTEST_FAIL mutation=$name 期望红在 $want、判词为「$verdict」（按 /$_er_pat/ 找）且 rc 非零、而原件上没有这一条（实际 rc=$rc）：$(printf '%s' "$out" | grep '^FAIL' | tr '\n' '|')" >&2
    fail_st=1
  fi
}
base="$ROOT/deploy/dw05/dingwei-dw05-hub.service"

# 原件跑一遍：每把刀的**对照组**都从这一份输出上取（「这条红原本不该有」）。
echo "== 对照组：原件（什么都没摘）=="
PRISTINE_RC=0
PRISTINE_OUT="$("$0" --unit "$base" 2>&1)" || PRISTINE_RC=$?
if [ "$PRISTINE_RC" -eq 0 ] && printf '%s\n' "$PRISTINE_OUT" | grep -q '^ALL_OK check-unit-contract'; then
  echo "SELFTEST_OK control=pristine（原件 rc=$PRISTINE_RC、末行 ALL_OK）"
else
  echo "SELFTEST_FAIL control=pristine 原件自己就不绿（rc=$PRISTINE_RC）：$(printf '%s' "$PRISTINE_OUT" | grep '^FAIL' | head -3 | tr '\n' '|')" >&2
  fail_st=1
fi

sed 's|--publish 127\.0\.0\.1:8905:8905|--publish 0.0.0.0:8905:8905|' "$base" > "$T/m1.service"
expect_red publish-0.0.0.0 DW05-CT-003-S01 "发布映射不是 127.0.0.1:8905:8905" "$0" --unit "$T/m1.service"
sed 's|--network dw05-net|--network host|' "$base" > "$T/m2.service"
expect_red network-host DW05-CT-003-S01 "出现 --network host" "$0" --unit "$T/m2.service"
sed 's|  --memory 2g \\||' "$base" > "$T/m3.service"
expect_red no-memory-limit DW05-CT-003-S04 "缺容器侧限额 --memory 2g" "$0" --unit "$T/m3.service"
sed 's|--log-driver journald|--log-driver json-file|' "$base" > "$T/m4.service"
expect_red json-file-logs DW05-CT-003-S05 "用了 json-file" "$0" --unit "$T/m4.service"
sed 's|\${DW05_IMAGE}|dingwei-dw05-hub:0.3.0.1-latest|' "$base" > "$T/m5.service"
expect_red mutable-tag DW05-CT-003-S06 'ExecStart 没有用 \${DW05_IMAGE}' "$0" --unit "$T/m5.service"
sed 's|^Restart=always|Restart=no|' "$base" > "$T/m6.service"
expect_red no-restart DW05-CT-003-S03 "Restart 生效值=no" "$0" --unit "$T/m6.service"
sed 's|  --ulimit nofile=65536:65536 \\||' "$base" > "$T/m7.service"
expect_red no-container-nofile DW05-CT-003-S04 "缺容器侧限额 --ulimit nofile=65536:65536" "$0" --unit "$T/m7.service"
if command -v systemd-analyze >/dev/null 2>&1; then
  sed 's|^Type=exec|Type=exec\nBogusDirective=1|' "$base" > "$T/m8.service"
  expect_red unknown-directive DW05-CT-003-S03 "systemd-analyze verify 报语法/指令错" "$0" --unit "$T/m8.service"
else
  echo "SKIP mutation=unknown-directive 跳过条件：本机无 systemd-analyze"
fi

echo "== 分项判定不许再靠 grep 的退出码 =="
mkdir -p "$T/fakebin"
sed 's|  --publish 127\.0\.0\.1:8905:8905 \\|  --publish 127.0.0.1:8905:8905 \\\n  -P \\|' "$base" > "$T/mP.service"
cat > "$T/fakebin/grep" <<'GREPRC2'
#!/bin/sh
for a in "$@"; do
  case "$a" in
    *publish-all*|*network*) echo "grep: 包装器要求这一次失败（变异 grep-rc2-must-not-be-green）" >&2; exit 2 ;;
  esac
done
exec /usr/bin/grep "$@"
GREPRC2
chmod +x "$T/fakebin/grep"
gp_bad="$(PATH="$T/fakebin:$PATH" "$0" --unit "$T/mP.service" 2>&1 || true)"
gp_ctl="$("$0" --unit "$T/mP.service" 2>&1 || true)"
rm -f "$T/fakebin/grep"
gp_want='^FAIL DW05-CT-003-S01 .*出现 --publish-all/-P'
if printf '%s\n' "$gp_bad" | grep -q "$gp_want" \
   && ! printf '%s\n' "$gp_bad" | grep -q '^ALL_OK' \
   && printf '%s\n' "$gp_ctl" | grep -q "$gp_want"; then
  printf '%s\n' "$gp_bad" | grep "$gp_want" | head -1
  echo "SELFTEST_OK mutation=grep-rc2-must-not-be-green red_on=DW05-CT-003-S01 effect=red（那一次 grep 回 2 之下仍红在「出现 --publish-all/-P」、且不 ALL_OK；对照组不注入坏 grep 时同一句判词照样红 —— 这条判定已经不经 grep 的退出码）"
else
  printf '%s\n' "$gp_bad" | grep -E '^(OK|FAIL) DW05-CT-003-S01|^ALL_OK' | head -3 >&2
  echo "SELFTEST_FAIL mutation=grep-rc2-must-not-be-green 期望坏 grep 之下照样红在那句判词、不 ALL_OK，且对照组同样红" >&2
  fail_st=1
fi

echo "== 并列再加一条短选项发布项 =="
# 原样保留 --publish 127.0.0.1:8905:8905，另外并列加一行 -p 0.0.0.0:9905:8905。
# 旧版按 `grep -c -- '--publish'` 数，数出 1 条、判绿；docker 却会把 9905 发到 0.0.0.0。
sed 's|  --publish 127\.0\.0\.1:8905:8905 \\|  --publish 127.0.0.1:8905:8905 \\\n  -p 0.0.0.0:9905:8905 \\|' "$base" > "$T/m9.service"
grep -c -- '-p 0.0.0.0:9905:8905' "$T/m9.service"
expect_red extra-short-publish DW05-CT-003-S01 "解析出 2 条发布映射" "$0" --unit "$T/m9.service"
sed 's|  --publish 127\.0\.0\.1:8905:8905 \\|  --publish 127.0.0.1:8905:8905 \\\n  -p8906:8905 \\|' "$base" > "$T/m10.service"
expect_red attached-short-publish DW05-CT-003-S01 "解析出 2 条发布映射" "$0" --unit "$T/m10.service"
sed 's|  --publish 127\.0\.0\.1:8905:8905 \\|  --publish 127.0.0.1:8905:8905 \\\n  -dP \\|' "$base" > "$T/m11.service"
expect_red clustered-publish-all DW05-CT-003-S01 "出现 --publish-all/-P" "$0" --unit "$T/m11.service"
sed 's|  --publish 127\.0\.0\.1:8905:8905 \\|  --publish 127.0.0.1:8905:8905 \\\n  --expose 9000 \\|' "$base" > "$T/m12.service"
expect_red expose-flag DW05-CT-003-S01 "出现 --expose" "$0" --unit "$T/m12.service"

echo "== --publish-all=true（带值写法）=="
sed 's|  --publish 127\.0\.0\.1:8905:8905 \\|  --publish 127.0.0.1:8905:8905 \\\n  --publish-all=true \\|' "$base" > "$T/m16.service"
grep -c -- '--publish-all=true' "$T/m16.service"
expect_red publish-all-with-value DW05-CT-003-S01 "出现 --publish-all/-P" "$0" --unit "$T/m16.service"

echo "== ExecStartPost 里旁挂一个容器把别的端口发到 0.0.0.0 =="
sed 's|^ExecStop=|ExecStartPost=/usr/bin/docker run -d --name dw05-side -p 0.0.0.0:9905:8905 busybox\nExecStop=|' "$base" > "$T/m17.service"
grep -c 'ExecStartPost=' "$T/m17.service"
expect_red side-container-in-execstartpost DW05-CT-003-S01 "ExecStartPre/Post 里出现了 docker run" "$0" --unit "$T/m17.service"
sed 's|^ExecStartPre=-/usr/bin/docker rm -f dingwei-dw05-hub|ExecStartPre=-/usr/bin/docker rm -f dingwei-dw05-hub\nExecStartPre=/usr/bin/docker run -d --name dw05-pre --publish-all busybox|' "$base" > "$T/m18.service"
expect_red side-container-in-execstartpre DW05-CT-003-S01 "ExecStartPre/Post 里出现了 docker run" "$0" --unit "$T/m18.service"

echo "== systemd 取最后一次赋值 =="
{ cat "$base"; printf 'Restart=no\n'; } > "$T/m13.service"
expect_red trailing-restart-no DW05-CT-003-S03 "Restart 生效值=no" "$0" --unit "$T/m13.service"
{ cat "$base"; printf 'SyslogIdentifier=something-else\n'; } > "$T/m14.service"
expect_red trailing-syslogidentifier DW05-CT-003-S05 "SyslogIdentifier 生效值=something-else" "$0" --unit "$T/m14.service"

echo "== drop-in 把 ExecStart 整条换掉（喂 systemctl cat 形状的输入）=="
{
  printf '# /etc/systemd/system/dingwei-dw05-hub.service\n'
  cat "$base"
  printf '\n# /etc/systemd/system/dingwei-dw05-hub.service.d/override.conf\n'
  printf '[Service]\n'
  printf 'ExecStart=\n'
  printf 'ExecStart=/usr/bin/docker run --rm --name dingwei-dw05-hub -p 0.0.0.0:8905:8905 ${DW05_IMAGE}\n'
} > "$T/m15.cat"
expect_red dropin-replaces-execstart DW05-CT-003-S01 "出现空的 ExecStart= 重置" "$0" --unit "$T/m15.cat"

echo "== image.env 正反例 =="
printf 'DW05_IMAGE=sha256:%064d\n' 0 > "$T/good.env"
printf 'DW05_IMAGE=dingwei-dw05-hub:latest\n' > "$T/bad.env"
if "$0" --unit "$base" --image-env "$T/good.env" >/dev/null 2>&1; then
  echo "SELFTEST_OK image-env-pinned"
else
  echo "SELFTEST_FAIL image-env-pinned 正例应为绿" >&2; fail_st=1
fi
expect_red image-env-mutable-tag DW05-CT-003-S06 "DW05_IMAGE=.* 不是 sha256: 开头的镜像 ID" "$0" --unit "$base" --image-env "$T/bad.env"

echo "== image.env 的输入闸：不存在／上级穿不过去／文件读不到／是空的／没有那一行 =="
VER='^FAIL DW05-CT-003-S06 '
env_pair_holds() {
  if ENV_OUT="$(sh "$1" --unit "$base" --image-env "$4" 2>&1)"; then ENV_RC=0; else ENV_RC=$?; fi
  printf '%s\n' "$ENV_OUT" | grep -q "$VER$2" || return 1
  [ "$ENV_RC" -ne 0 ] || return 1
  ! printf '%s\n' "$ENV_OUT" | grep -q "$VER$3" || return 1
  ! printf '%s\n' "$ENV_OUT" | grep -q '^OK DW05-CT-003-S06 DW05_IMAGE 按 64 位 sha256 钉死' || return 1
  return 0
}
expect_env_red() {
  name="$1"; must="$2"; mustnot="$3"; envf="$4"
  if env_pair_holds "$0" "$must" "$mustnot" "$envf"; then
    printf '%s\n' "$ENV_OUT" | grep "$VER$must" | head -1
    echo "SELFTEST_OK mutation=$name red_on=DW05-CT-003-S06 effect=red rc=$ENV_RC（正向：判词「$must」在；反向：没有一条 S06 的红把它判成「$mustnot」，也不出现那条钉死的绿）"
  else
    printf '%s\n' "$ENV_OUT" | grep -E '^(OK|FAIL) DW05-CT-003-S06' | head -4 >&2
    echo "SELFTEST_FAIL mutation=$name 期望红在 S06 且判词为「$must」、同时没有一条 S06 的红判成「$mustnot」（实际 rc=$ENV_RC）" >&2
    fail_st=1
  fi
}
# 给上面那五条反向断言各配一刀：变异之下那一对断言**必须不成立**（成立就说明它还是恒真的）。
# $1=用例名 $2=变异脚本 $3=must $4=mustnot $5=image.env 路径
expect_env_pair_broken() {
  if env_pair_holds "$2" "$3" "$4" "$5"; then
    printf '%s\n' "$ENV_OUT" | grep -E '^FAIL DW05-CT-003-S06' | head -2 >&2
    echo "SELFTEST_FAIL mutation=$1 那一对断言在这一刀之下**仍然成立** —— 说明反向断言还是恒真的，这一挡什么都没测" >&2
    fail_st=1
  else
    printf '%s\n' "$ENV_OUT" | grep -E '^FAIL DW05-CT-003-S06' | head -1
    echo "SELFTEST_OK mutation=$1 red_on=DW05-CT-003-S06 effect=${6:-wording}（把这一挡的措辞换成另一挡那句之后，那一对断言不再成立 —— 反向断言是承重的，不是恒真的）"
  fi
}
# ① 不存在（上级目录都穿得过去）：必须说「不存在」，**不许**说「读不到」。
expect_env_red image-env-absent 'image.env 不存在' 'image.env \*\*读不到\*\*' "$T/没有这个文件.env"
mkdir -p "$T/blockdir"
printf 'DW05_IMAGE=sha256:%064d\n' 0 > "$T/blockdir/image.env"
if [ "$(id -u)" -eq 0 ]; then
  echo "SKIP mutation=image-env-unseeable-dir 跳过条件：以 root 跑时 mode 0000 的目录照样穿得过去，这一挡的输入在 root 下造不出来。非 root 下必判"
else
  chmod 0000 "$T/blockdir"
  if [ -e "$T/blockdir/image.env" ]; then
    echo "SELFTEST_FAIL mutation=image-env-unseeable-dir 夹具没构造成：mode=0$(stat -c '%a' "$T/blockdir") 的目录当前用户 $(id -un) 仍然穿得过去，这一条没有读数" >&2
    fail_st=1
  else
    expect_env_red image-env-unseeable-dir 'image.env \*\*读不到\*\*（注意：不是「不存在」）' 'image.env 不存在' "$T/blockdir/image.env"
  fi
  chmod 0700 "$T/blockdir" 2>/dev/null || true
fi
# ③ 文件自己读不到：必须说「读不到（权限不足」，**不许**说「不存在」。
cp "$T/good.env" "$T/noread.env"; chmod 0000 "$T/noread.env"
if [ "$(id -u)" -eq 0 ]; then
  echo "SKIP mutation=image-env-unreadable-file 跳过条件：以 root 跑时 mode 0000 照样读得过去。非 root 下必判"
elif ( : < "$T/noread.env" ) 2>/dev/null; then
  echo "SELFTEST_FAIL mutation=image-env-unreadable-file 夹具没构造成：mode=0$(stat -c '%a' "$T/noread.env") 当前用户 $(id -un) 仍然打得开它，这一条没有读数" >&2
  fail_st=1
else
  expect_env_red image-env-unreadable-file 'image.env \*\*读不到\*\*（权限不足' 'image.env 不存在' "$T/noread.env"
fi
chmod 0600 "$T/noread.env" 2>/dev/null || true
# ④ 0 字节：必须说「是空的」，**不许**说「读不到」。
: > "$T/empty.env"
expect_env_red image-env-empty 'image.env \*\*是空的\*\*' 'image.env \*\*读不到\*\*' "$T/empty.env"
# ⑤ 读得到、非空，但没有 DW05_IMAGE= 那一行：必须说「没有 DW05_IMAGE= 这一行」，
#    **不许**说成「值不是 sha256: 开头」（基线把空值直接拿去跟 sha256: 比，报的就是后者）。
printf '# 只有注释，没有那一行\nDW05_OTHER=1\n' > "$T/nokey.env"
expect_env_red image-env-no-key 'image.env 里\*\*没有 DW05_IMAGE= 这一行\*\*' 'DW05_IMAGE=.* 不是 sha256: 开头的镜像 ID' "$T/nokey.env"

echo "== 那五条反向断言的专属变异：把某一挡的措辞换成另一挡那句 =="
mk_env_mut() {   # $1=落地文件 $2=原文 $3=换成
  python3 - "$0" "$1" "$2" "$3" <<'MUTPY'
import sys
# 🔴 只在**自测分界线之前**那一半里找锚点：同一句判词在自测里（生成这一刀的那几行）
#    也会原样出现，整份文件去数一定是 2 处 —— 那样这一刀要么匹不到、要么改错地方。
src, dst, a, b = sys.argv[1:5]
t = open(src, encoding='utf-8').read()
SPLIT = '# ---------------------------------------------------------------- 自测'
head, sep, tail = t.partition(SPLIT)
assert sep, '找不到自测分界线，这一刀没有读数'
assert head.count(a) == 1, '锚点在判据那一半里没匹到（%d 处），这一刀没有读数：%s' % (head.count(a), a[:40])
open(dst, 'w', encoding='utf-8').write(head.replace(a, b) + sep + tail)
MUTPY
  chmod +x "$1"
}
# ① 「不存在」那一挡改口说「读不到」
mk_env_mut "$T/me1.sh" 'image.env 不存在：$f（上级目录都穿得过去，确实没有这份文件）' \
                       'image.env **读不到**（上级目录都穿得过去，确实没有这份文件）：$f'
expect_env_pair_broken env-absent-says-unreadable "$T/me1.sh" 'image.env 不存在' 'image.env \*\*读不到\*\*' "$T/没有这个文件.env"
# ② 「上级目录穿不过去」那一挡改口说「不存在」
mk_env_mut "$T/me2.sh" 'image.env **读不到**（注意：不是「不存在」）' 'image.env 不存在（注意：原本这里说的是读不到）'
if [ "$(id -u)" -eq 0 ]; then
  echo "SKIP mutation=env-unseeable-says-absent 跳过条件：这一挡的夹具（0000 的上级目录）在 root 下造不出来"
else
  chmod 0000 "$T/blockdir"
  if [ -e "$T/blockdir/image.env" ]; then
    echo "SELFTEST_FAIL mutation=env-unseeable-says-absent 夹具没构造成：0000 的目录仍然穿得过去，这一条没有读数" >&2
    fail_st=1
  else
    expect_env_pair_broken env-unseeable-says-absent "$T/me2.sh" 'image.env \*\*读不到\*\*（注意：不是「不存在」）' 'image.env 不存在' "$T/blockdir/image.env"
  fi
  chmod 0700 "$T/blockdir" 2>/dev/null || true
fi
# ③ 「文件自己读不到」那一挡改口说「不存在」
mk_env_mut "$T/me3.sh" 'image.env **读不到**（权限不足，不是「不存在」，更不是「DW05_IMAGE 写错了」）' \
                       'image.env 不存在（权限不足，原本这里说的是读不到）'
chmod 0000 "$T/noread.env"
if [ "$(id -u)" -eq 0 ] || ( : < "$T/noread.env" ) 2>/dev/null; then
  echo "SKIP mutation=env-unreadable-says-absent 跳过条件：mode 0000 在本身份下照样读得过去，这一挡的夹具造不出来"
else
  expect_env_pair_broken env-unreadable-says-absent "$T/me3.sh" 'image.env \*\*读不到\*\*（权限不足' 'image.env 不存在' "$T/noread.env"
fi
chmod 0600 "$T/noread.env" 2>/dev/null || true
# ④ 「是空的」那一挡改口说「读不到」
mk_env_mut "$T/me4.sh" 'image.env **是空的**（0 字节；注意：不是「读不到」，也不是「DW05_IMAGE 写错了」）' \
                       'image.env **读不到**（0 字节；原本这里说的是「是空的」）'
expect_env_pair_broken env-empty-says-unreadable "$T/me4.sh" 'image.env \*\*是空的\*\*' 'image.env \*\*读不到\*\*' "$T/empty.env"
# ⑤ 「没有 DW05_IMAGE= 这一行」那一挡：把那个分支整个摘掉，空值直接拿去跟 sha256: 比
#    —— 这正是基线的行为（把「这一行丢了」报成「值写错了」）。
python3 - "$0" "$T/me5.sh" <<'MUT5'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
SPLIT = '# ---------------------------------------------------------------- 自测'
head, sep, tail = t.partition(SPLIT)
assert sep, '找不到自测分界线，这一刀没有读数'
a = '  if [ -z "$raw" ]; then\n'
assert head.count(a) == 1, '锚点在判据那一半里没匹到（%d 处）' % head.count(a)
i = head.index(a)
j = head.index('\n  fi\n', i)
open(dst, 'w', encoding='utf-8').write(head[:i] + head[j + len('\n  fi\n'):] + sep + tail)
MUT5
chmod +x "$T/me5.sh"
echo "（⑤ 那一刀摘后 sh -n 语法自检：$(sh -n "$T/me5.sh" 2>&1 && echo 过)）"
expect_env_pair_broken env-nokey-says-value-wrong "$T/me5.sh" 'image.env 里\*\*没有 DW05_IMAGE= 这一行\*\*' 'DW05_IMAGE=.* 不是 sha256: 开头的镜像 ID' "$T/nokey.env" load-bearing

echo "== 空输入那一挡：unit 里根本没有 ExecStart= =="
printf '[Unit]\nDescription=空壳\n[Service]\nType=exec\n' > "$T/m19.service"
expect_red exec-start-missing-is-red DW05-CT-003-S01 "取不到主 ExecStart= 的命令行（空输入）" "$0" --unit "$T/m19.service"
# 光红在 S01 还不够——要钉死的是**那一项不再回绿**，所以单独核一遍它的措辞。
out="$("$0" --unit "$T/m19.service" 2>&1 || true)"
if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-003-S06 .*「没写死可变标签」这一项\*\*没判成\*\*' \
   && ! printf '%s\n' "$out" | grep -q '^OK DW05-CT-003-S06 .*没有写死可变标签'; then
  # 证据行取**被断言的那一条**，不是该编号下的第一条 FAIL：
  # 这份空壳 unit 在 S06 上还会红一条「缺 EnvironmentFile」，拿它当证据等于答非所问。
  printf '%s\n' "$out" | grep '^FAIL DW05-CT-003-S06 .*「没写死可变标签」这一项' | head -1
  echo "SELFTEST_OK mutation=mutable-tag-item-not-green-on-empty red_on=DW05-CT-003-S06 effect=red"
else
  printf '%s\n' "$out" | grep -E '^(OK|FAIL) DW05-CT-003-S06' >&2
  echo "SELFTEST_FAIL mutation=mutable-tag-item-not-green-on-empty 期望「没写死可变标签」那一项报「没判成」而不是回绿" >&2
  fail_st=1
fi

echo "== 输入闸那三挡：不存在／读不到／读得到但没内容 =="
expect_red unit-absent DW05-CT-003-S03 "unit 文件不存在" "$0" --unit "$T/没有这个文件.service"
: > "$T/m20.service"
out="$("$0" --unit "$T/m20.service" 2>&1 || true)"
if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-003-S03 .*一行可判的内容都没有' \
   && [ "$(printf '%s\n' "$out" | grep -c '^OK ' || true)" -eq 0 ]; then
  printf '%s\n' "$out" | grep '一行可判的内容都没有' | head -1
  echo "SELFTEST_OK mutation=unit-empty-file red_on=DW05-CT-003-S03 effect=red OK行=0"
else
  printf '%s\n' "$out" | grep -E '^(OK|FAIL)' | head -3 >&2
  echo "SELFTEST_FAIL mutation=unit-empty-file 期望点名「一行可判的内容都没有」且一条 OK 都不印" >&2
  fail_st=1
fi
# 读不到那一挡：承重的是**两件事** —— 说「读不到」而不是「空输入」，并且**一条分项绿都不发**。
cp "$base" "$T/m21.service"; chmod 0000 "$T/m21.service"
if [ "$(id -u)" -eq 0 ]; then
  echo "SKIP mutation=unit-unreadable 跳过条件：以 root 跑时 mode 0000 照样读得过去，这一挡的输入在 root 下造不出来。非 root 下必判"
elif ( : < "$T/m21.service" ) 2>/dev/null; then
  echo "SELFTEST_FAIL mutation=unit-unreadable 夹具没构造成：mode=0$(stat -c '%a' "$T/m21.service") 当前用户 $(id -un) 仍然打得开它，这一条没有读数" >&2
  fail_st=1
else
  out="$("$0" --unit "$T/m21.service" 2>&1 || true)"
nok=''
if _nokl="$(filter_lines '^OK ' "$out")"; then
  nok="$(nonblank_count "$_nokl")"
else
  echo "SELFTEST_FAIL 这一条的 OK 行**没数成**（注意：不是「0 条」）：$_nokl —— 没有读数" >&2
  fail_st=1
  nok=-1
fi
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-003-S03 unit \*\*读不到\*\*（权限不足' && [ "$nok" -eq 0 ]; then
    printf '%s\n' "$out" | grep '^FAIL DW05-CT-003-S03 unit \*\*读不到\*\*' | head -1
    echo "SELFTEST_OK mutation=unit-unreadable red_on=DW05-CT-003-S03 effect=red OK行=$nok（原先这里是 6 条 OK、且全文无「读不到」字样）"
  else
    printf '%s\n' "$out" | grep -E '^(OK|FAIL)' | head -4 >&2
    echo "SELFTEST_FAIL mutation=unit-unreadable 期望点名「读不到（权限不足」且一条 OK 都不印（实际 OK $nok 条）" >&2
    fail_st=1
  fi
fi
chmod 0600 "$T/m21.service" 2>/dev/null || true

echo "== 措辞假设自身的那条判据=="
if ! command -v systemd-analyze >/dev/null 2>&1; then
  echo "SKIP mutation=wording-assumption-stale 跳过条件：本机无 systemd-analyze（用例名 wording-assumption-stale／probe-key-not-unknown）"
else
  sed -e "s|^UNKNOWN_PAT=.*|UNKNOWN_PAT='Unknown lvalue'|" \
      -e "s|^UNKNOWN_KEY_PAT=.*|UNKNOWN_KEY_PAT='Unknown lvalue'|" "$0" > "$T/mw1.sh"
  echo "（换掉的正则行数：$(diff "$0" "$T/mw1.sh" | grep -c "^< UNKNOWN" || true)）"
  chmod +x "$T/mw1.sh"
  out="$(sh "$T/mw1.sh" --unit "$base" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-003-S03 \*\*措辞假设已失效\*\*：本宿主确实报了' \
     && printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-003-S03 「systemd-analyze verify 无语法/指令错」这一项\*\*没判成\*\*' \
     && ! printf '%s\n' "$out" | grep -q '^OK DW05-CT-003-S03 systemd-analyze verify 无语法/指令错'; then
    printf '%s\n' "$out" | grep '措辞假设已失效' | head -1
    echo "SELFTEST_OK mutation=wording-assumption-stale red_on=DW05-CT-003-S03 effect=red 且真 unit 那一项改口为「没判成」"
  else
    printf '%s\n' "$out" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -4 >&2
    echo "SELFTEST_FAIL mutation=wording-assumption-stale 期望点名「措辞假设已失效」，且「无语法/指令错」那一项不得回绿" >&2
    fail_st=1
  fi
  # 变异 B：把探针键换成一个**本来就认识**的指令（TimeoutStopSec），于是宿主对它一声不吭 ——
  # 判据必须报出「更彻底的那一种」，而不是把「宿主没吭声」读成「刀还活着」。
  sed "s|^PROBE_KEY=.*|PROBE_KEY=TimeoutStopSec|" "$0" > "$T/mw2.sh"
  chmod +x "$T/mw2.sh"
  out="$(sh "$T/mw2.sh" --unit "$base" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '一声不吭'; then
    printf '%s\n' "$out" | grep '^FAIL .*一声不吭' | head -1
    echo "SELFTEST_OK mutation=probe-key-not-unknown red_on=DW05-CT-003-S03 effect=red"
  else
    printf '%s\n' "$out" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -4 >&2
    echo "SELFTEST_FAIL mutation=probe-key-not-unknown 期望报「本宿主对它一声不吭」那一支" >&2
    fail_st=1
  fi
fi

echo "== 探针同行条件那三挡：冒领身份／键名只是子串／退出码被消去 =="
if ! command -v systemd-analyze >/dev/null 2>&1; then
  echo "SKIP mutation=probe-impersonated-by-other-unit／probe-key-substring-only／verify-nonzero-rc-not-swallowed 跳过条件：本机无 systemd-analyze"
else
  mkdir -p "$T/fakebin"
  # 变异 C：verify 只报**别的 unit** 的未知指令，而那个 unit 的**路径里**恰好带着探针键名。
  #   子串匹配会命中（键名后面跟的是 `-`，连整词边界都挡不住），只有「这一行必须说的是
  #   被探的那份 unit」这个条件挡得住。期望：报「一声不吭」，且不得出现「探针命中」。
  cat > "$T/fakebin/systemd-analyze" <<'AVC1'
#!/bin/sh
case "$1" in
  verify) printf "/etc/systemd/system/%s-foo.service:1: Unknown key 'Bogus' in section [Service], ignoring.\n" DW05ProbeUnknownDirective; exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC1
  chmod +x "$T/fakebin/systemd-analyze"
  out="$(PATH="$T/fakebin:$PATH" "$0" --unit "$base" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '一声不吭' \
     && ! printf '%s\n' "$out" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中'; then
    printf '%s\n' "$out" | grep '^FAIL .*一声不吭' | head -1
    echo "SELFTEST_OK mutation=probe-impersonated-by-other-unit red_on=DW05-CT-003-S03 effect=red（别的 unit 的提示冒领不了：同行条件里有本 unit 的身份）"
  else
    printf '%s\n' "$out" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -3 >&2
    echo "SELFTEST_FAIL mutation=probe-impersonated-by-other-unit 期望报「一声不吭」且不出现「探针命中」" >&2
    fail_st=1
  fi
  # 变异 D：verify 报的就是**被探的那份 unit**，但键名只是一个更长键名的**前缀**。
  #   身份条件这时拦不住，只有整词边界拦得住。期望同样是「一声不吭」。
  cat > "$T/fakebin/systemd-analyze" <<'AVC2'
#!/bin/sh
case "$1" in
  verify) printf "%s:9: Unknown key 'DW05ProbeUnknownDirectiveXYZ' in section [Service], ignoring.\n" "$2"; exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC2
  chmod +x "$T/fakebin/systemd-analyze"
  out="$(PATH="$T/fakebin:$PATH" "$0" --unit "$base" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '一声不吭' \
     && ! printf '%s\n' "$out" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中'; then
    printf '%s\n' "$out" | grep '^FAIL .*一声不吭' | head -1
    echo "SELFTEST_OK mutation=probe-key-substring-only red_on=DW05-CT-003-S03 effect=red（键名按整词判：DW05ProbeUnknownDirectiveXYZ 不算命中）"
  else
    printf '%s\n' "$out" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -3 >&2
    echo "SELFTEST_FAIL mutation=probe-key-substring-only 期望报「一声不吭」且不出现「探针命中」" >&2
    fail_st=1
  fi
  cat > "$T/fakebin/systemd-analyze" <<'AVC3'
#!/bin/sh
case "$1" in
  verify) printf "%s:9: Unknown key 'DW05ProbeUnknownDirective' in section [Service], ignoring.\n" "$2"; exit 3 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC3
  chmod +x "$T/fakebin/systemd-analyze"
  out="$(PATH="$T/fakebin:$PATH" "$0" --unit "$base" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-003-S03 systemd-analyze verify 对真 unit \*\*返回了非零退出码\*\*（rc=3' \
     && ! printf '%s\n' "$out" | grep -q '^OK DW05-CT-003-S03 systemd-analyze verify 无语法/指令错'; then
    printf '%s\n' "$out" | grep '返回了非零退出码' | head -1
    echo "SELFTEST_OK mutation=verify-nonzero-rc-not-swallowed red_on=DW05-CT-003-S03 effect=red（退出码不再被 || true 消去）"
  else
    printf '%s\n' "$out" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -3 >&2
    echo "SELFTEST_FAIL mutation=verify-nonzero-rc-not-swallowed 期望点名 verify 返回非零退出码，且那条「无语法/指令错」不得回绿" >&2
    fail_st=1
  fi
  POISON="$T/DW05ProbeUnknownDirective"      # 路径里带着探针键名：TMPDIR 一设就有
  mkdir -p "$POISON"
  # 变异 F（路径片段冒领）：提示说的是本 unit，但**消息正文里没有键名** ——
  #   键名只出现在行首那段路径里。旧写法 `grep -F "$PROBE_KEY"` 按整行找，这一行就能冒领。
  cat > "$T/fakebin/systemd-analyze" <<'AVC4'
#!/bin/sh
case "$1" in
  verify) printf "%s:9: Invalid environment assignment\n" "$2"; exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC4
  chmod +x "$T/fakebin/systemd-analyze"
  out_bad="$(TMPDIR="$POISON" PATH="$T/fakebin:$PATH" "$0" --unit "$base" 2>&1 || true)"
  rm -f "$T/fakebin/systemd-analyze"
  # 对照组：同一个被投毒的 TMPDIR，但用**真的** systemd-analyze —— 探针必须照样命中。
  out_ctl="$(TMPDIR="$POISON" "$0" --unit "$base" 2>&1 || true)"
  if printf '%s\n' "$out_bad" | grep -q '一声不吭' \
     && ! printf '%s\n' "$out_bad" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中' \
     && printf '%s\n' "$out_ctl" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中'; then
    printf '%s\n' "$out_bad" | grep '^FAIL .*一声不吭' | head -1
    echo "SELFTEST_OK mutation=probe-impersonated-by-path-fragment red_on=DW05-CT-003-S03 effect=red（TMPDIR=$POISON 投毒：键名只在路径里时不算命中；对照组同一个 TMPDIR 下真提示仍命中）"
  else
    printf '%s\n' "$out_bad" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -3 >&2
    echo "SELFTEST_FAIL mutation=probe-impersonated-by-path-fragment 期望「键名只在路径里」不算命中，且对照组（同一 TMPDIR、真 verify）仍命中" >&2
    fail_st=1
  fi
  # 变异 G（无关提示类别冒领）：消息正文里**确实有键名**，但那不是一条「未知指令」提示，
  #   而是 `Invalid environment assignment …`。旧写法用 UNKNOWN_PAT（含 Invalid 分支）认探针，
  #   这一行就能替那条未知指令背书。对照组：同一个包装器只把措辞换成真的 Unknown key。
  cat > "$T/fakebin/systemd-analyze" <<'AVC5'
#!/bin/sh
case "$1" in
  verify) printf "%s:9: Invalid environment assignment DW05ProbeUnknownDirective=1\n" "$2"; exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC5
  chmod +x "$T/fakebin/systemd-analyze"
  out_bad="$(PATH="$T/fakebin:$PATH" "$0" --unit "$base" 2>&1 || true)"
  cat > "$T/fakebin/systemd-analyze" <<'AVC6'
#!/bin/sh
case "$1" in
  verify) printf "%s:9: Unknown key 'DW05ProbeUnknownDirective' in section [Service], ignoring.\n" "$2"; exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC6
  chmod +x "$T/fakebin/systemd-analyze"
  out_ctl="$(PATH="$T/fakebin:$PATH" "$0" --unit "$base" 2>&1 || true)"
  rm -f "$T/fakebin/systemd-analyze"
  if ! printf '%s\n' "$out_bad" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中' \
     && printf '%s\n' "$out_bad" | grep -qE '措辞假设已失效|一声不吭' \
     && printf '%s\n' "$out_ctl" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中'; then
    printf '%s\n' "$out_bad" | grep -E '^FAIL .*(措辞假设已失效|一声不吭)' | head -1
    echo "SELFTEST_OK mutation=probe-impersonated-by-unrelated-hint red_on=DW05-CT-003-S03 effect=red（Invalid environment assignment 那类提示不算「未知指令」命中；对照组换成真 Unknown key 立刻命中）"
  else
    printf '%s\n' "$out_bad" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -3 >&2
    echo "SELFTEST_FAIL mutation=probe-impersonated-by-unrelated-hint 期望无关类别的提示不算命中，而同一包装器换成真 Unknown key 时命中" >&2
    fail_st=1
  fi
  sed "s|^UNKNOWN_PAT=.*|UNKNOWN_PAT='Failed to parse\|Invalid'|" "$0" > "$T/mw3.sh"
  chmod +x "$T/mw3.sh"
  cat > "$T/fakebin/systemd-analyze" <<'AVC7'
#!/bin/sh
case "$1" in
  verify) printf "%s:9: Invalid environment assignment DW05ProbeUnknownDirective=1\n" "$2"; exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC7
  chmod +x "$T/fakebin/systemd-analyze"
  out="$(PATH="$T/fakebin:$PATH" sh "$T/mw3.sh" --unit "$base" 2>&1 || true)"
  rm -f "$T/fakebin/systemd-analyze"
  if ! printf '%s\n' "$out" | grep -q '^ALL_OK' \
     && printf '%s\n' "$out" | grep -qE '措辞假设已失效|一声不吭' \
     && ! printf '%s\n' "$out" | grep -q '^OK DW05-CT-003-S03 systemd-analyze verify 无语法/指令错'; then
    printf '%s\n' "$out" | grep -E '^FAIL .*(措辞假设已失效|一声不吭)' | head -1
    echo "SELFTEST_OK mutation=wording-drift-plus-impersonation red_on=DW05-CT-003-S03 effect=red（措辞漂移 ＋ 冒领同时发生时不再 ALL_OK，那条「无语法/指令错」也不回绿）"
  else
    printf '%s\n' "$out" | grep -E '^(ALL_OK|OK DW05-CT-003-S03|FAIL DW05-CT-003-S03)' | head -3 >&2
    echo "SELFTEST_FAIL mutation=wording-drift-plus-impersonation 期望不 ALL_OK、点名措辞假设失效、且那条绿不许出现" >&2
    fail_st=1
  fi
fi


echo "== 探针剥法那三挡：TMPDIR 里带「: 」／带多个「: 」／路径里带换行 =="
if ! command -v systemd-analyze >/dev/null 2>&1; then
  echo "SKIP mutation=probe-impersonated-via-colon-space／probe-impersonated-via-many-colons／probe-path-with-newline 跳过条件：本机无 systemd-analyze"
else
  mkdir -p "$T/fakebin"
  cat > "$T/fakebin/systemd-analyze" <<'AVC8'
#!/bin/sh
case "$1" in
  verify)
    case "$2" in
      */probe/*) printf "%s:9: Unknown key 'Bogus' in section [Service], ignoring.\n" "$2" ;;
    esac
    exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC8
  chmod +x "$T/fakebin/systemd-analyze"
  # 同一个桩，但消息正文里**确实**带着探针键名 —— 用作对照组：不许把探针整个判死。
  cat > "$T/fakebin/systemd-analyze-true" <<'AVC9'
#!/bin/sh
case "$1" in
  verify)
    case "$2" in
      */probe/*) printf "%s:9: Unknown key 'DW05ProbeUnknownDirective' in section [Service], ignoring.\n" "$2" ;;
    esac
    exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC9
  chmod +x "$T/fakebin/systemd-analyze-true"
  probe_poison_case() {   # $1=用例名 $2=投毒 TMPDIR
    mkdir -p "$2" 2>/dev/null || true
    if [ ! -d "$2" ]; then
      echo "SELFTEST_FAIL mutation=$1 夹具没构造成：建不出这个 TMPDIR（$2），这一条没有读数" >&2
      fail_st=1
      return
    fi
    pp_bad="$(TMPDIR="$2" PATH="$T/fakebin:$PATH" "$0" --unit "$base" 2>&1 || true)"
    cp "$T/fakebin/systemd-analyze-true" "$T/fakebin2-systemd-analyze" 2>/dev/null || true
    mkdir -p "$T/fakebin2"
    cp "$T/fakebin/systemd-analyze-true" "$T/fakebin2/systemd-analyze"
    chmod +x "$T/fakebin2/systemd-analyze"
    pp_ctl="$(TMPDIR="$2" PATH="$T/fakebin2:$PATH" "$0" --unit "$base" 2>&1 || true)"
    pp_hit_bad=0; pp_hit_ctl=0; pp_allok_bad=0
    if printf '%s\n' "$pp_bad" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中'; then pp_hit_bad=1; fi
    if printf '%s\n' "$pp_ctl" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中'; then pp_hit_ctl=1; fi
    if printf '%s\n' "$pp_bad" | grep -q '^ALL_OK'; then pp_allok_bad=1; fi
    # $3=1 表示这个形状下**取得到**对照组（要求它命中）；为空表示取不到，照实记。
    if [ "$pp_hit_bad" -eq 0 ] && [ "$pp_allok_bad" -eq 0 ] \
       && { [ -z "${3:-}" ] || [ "$pp_hit_ctl" -eq 1 ]; }; then
      printf '%s\n' "$pp_bad" | grep -E '^FAIL .*(措辞假设已失效|一声不吭)' | head -1
      if [ -n "${3:-}" ]; then
        echo "SELFTEST_OK mutation=$1 red_on=DW05-CT-003-S03 effect=red（TMPDIR=$2：无关提示冒领不了「探针命中」、也不 ALL_OK；对照组同一个 TMPDIR、同一个桩，只把消息正文换成真键名就立刻命中 —— 不是把探针判死了）"
      else
        echo "SELFTEST_OK mutation=$1 red_on=DW05-CT-003-S03 effect=red（TMPDIR 里带换行：冒领不了、也不 ALL_OK。🔴 这个形状下**对照组取不到**，照实记：路径里带换行时 verify 的每行提示自己就被换行截断，本 unit 那一行恒等匹不上，所以判据只会 fail-closed 地报「一声不吭」——「真键名照样命中」这条在这个形状下没有读数，不为它伪造一个。实测对照组命中 $pp_hit_ctl 条）"
      fi
    else
      printf '%s\n' "$pp_bad" | grep -E '^(OK|FAIL) DW05-CT-003-S03|^ALL_OK' | head -3 >&2
      echo "SELFTEST_FAIL mutation=$1 期望冒领那一格不命中（实际 $pp_hit_bad）、不 ALL_OK（实际 $pp_allok_bad）、对照组命中（实际 $pp_hit_ctl，本挡要求=${3:-不要求}）" >&2
      fail_st=1
    fi
  }
  probe_poison_case probe-impersonated-via-colon-space "$T/cs/a: b/DW05ProbeUnknownDirective" 1
  probe_poison_case probe-impersonated-via-many-colons "$T/mc/a: b: c: d/DW05ProbeUnknownDirective" 1
  probe_poison_case probe-path-with-newline "$T/nl/a
b/DW05ProbeUnknownDirective"
  rm -rf -- "$T/fakebin2" "$T/fakebin/systemd-analyze" "$T/fakebin/systemd-analyze-true"
  echo "== 对照组：TMPDIR 里带空格（真 systemd）=="
  mkdir -p "$T/sp/with space"
  sp_out="$(TMPDIR="$T/sp/with space" "$0" --unit "$base" 2>&1 || true)"
  if printf '%s\n' "$sp_out" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中'; then
    printf '%s\n' "$sp_out" | grep '^OK DW05-CT-003-S03 未知指令探针命中' | head -1
    echo "SELFTEST_OK control=probe-path-with-space-still-hits（新剥法不靠分隔符，路径里带空格照样剥得对、探针照样命中）"
  else
    printf '%s\n' "$sp_out" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -3 >&2
    echo "SELFTEST_FAIL mutation=probe-path-with-space-still-hits 期望真 systemd 下探针照样命中" >&2
    fail_st=1
  fi
  echo "== 变异（剥法本身）：把剥路径换回 \${_ml#*: }（按第一个「冒号＋空格」剥）=="
  python3 - "$0" "$T/mstrip.sh" <<'MSTRIP'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
SPLIT = '# ---------------------------------------------------------------- 自测'
head, sep, tail = t.partition(SPLIT)
assert sep, '找不到自测分界线，这一刀没有读数'
a = '''    esac
    _rest="${_ml#"$2":}"
    _lno="${_rest%%:*}"
    case "$_lno" in
      ''|*[!0-9]*) printf '%s\\n' "$_rest" ;;
      *) _body="${_rest#"$_lno":}"; printf '%s\\n' "${_body# }" ;;
    esac'''
b = '''    esac
    printf '%s\\n' "${_ml#*: }"'''
assert head.count(a) == 1, '锚点在判据那一半里没匹到（%d 处）' % head.count(a)
open(dst, 'w', encoding='utf-8').write(head.replace(a, b) + sep + tail)
MSTRIP
  chmod +x "$T/mstrip.sh"
  echo "（换回旧剥法之后 sh -n 语法自检：$(sh -n "$T/mstrip.sh" 2>&1 && echo 过)）"
  mkdir -p "$T/fakebin3"
  cat > "$T/fakebin3/systemd-analyze" <<'AVC10'
#!/bin/sh
case "$1" in
  verify)
    case "$2" in
      */probe/*) printf "%s:9: Unknown key 'Bogus' in section [Service], ignoring.\n" "$2" ;;
    esac
    exit 0 ;;
esac
exec /usr/bin/systemd-analyze "$@"
AVC10
  chmod +x "$T/fakebin3/systemd-analyze"
  ms_out="$(TMPDIR="$T/cs/a: b/DW05ProbeUnknownDirective" PATH="$T/fakebin3:$PATH" sh "$T/mstrip.sh" --unit "$base" 2>&1 || true)"
  if printf '%s\n' "$ms_out" | grep -q '^OK DW05-CT-003-S03 未知指令探针命中'; then
    printf '%s\n' "$ms_out" | grep '^OK DW05-CT-003-S03 未知指令探针命中' | head -1
    echo "SELFTEST_OK mutation=strip-by-first-colon-space-can-be-impersonated red_on=DW05-CT-003-S03 effect=load-bearing 被冒领 1 处（旧剥法把路径尾巴当成了消息正文，ALL_OK=$(printf '%s\n' "$ms_out" | grep -c '^ALL_OK')）—— 所以新剥法那一段是承重的"
  else
    printf '%s\n' "$ms_out" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -3 >&2
    echo "SELFTEST_FAIL mutation=strip-by-first-colon-space-can-be-impersonated 期望旧剥法在同一个投毒 TMPDIR 下真的被冒领（证明这一段是承重的）" >&2
    fail_st=1
  fi
  rm -rf -- "$T/fakebin3"
fi

echo "== 第 ⑤ 条边界：会不会真按**别人的** unit 判红 =="
if ! command -v systemd-analyze >/dev/null 2>&1; then
  echo "SKIP mutation=other-unit-must-not-be-judged-as-ours 跳过条件：本机无 systemd-analyze"
else
  mkdir -p "$T/sib"
  printf '[Unit]\nDescription=sibling probe\n[Service]\nType=oneshot\nExecStart=/bin/true\nEnvironment=NOT_AN_ASSIGNMENT\n' \
    > "$T/sib/dw05-sibling-probe.service"
  sed 's|^\[Service\]|Requires=dw05-sibling-probe.service\nAfter=dw05-sibling-probe.service\n[Service]|' \
    "$base" > "$T/sib/dingwei-dw05-hub.service"
  sib_rc=0
  sib_raw="$(systemd-analyze verify "$T/sib/dingwei-dw05-hub.service" 2>&1)" || sib_rc=$?
  echo "other_unit_hint_raw=$(printf '%s' "$sib_raw" | tr '\n' '|') rc=$sib_rc"
  sib_line="$(printf '%s\n' "$sib_raw" | grep "^$T/sib/dw05-sibling-probe.service:" | head -1 || true)"
  if [ -z "$sib_line" ]; then
    echo "SELFTEST_FAIL mutation=other-unit-must-not-be-judged-as-ours 夹具没构造成：verify 这一次没有打印任何一行**别人家 unit** 的提示（原文见上一行），这一条没有读数" >&2
    fail_st=1
  elif ! printf '%s\n' "$sib_line" | grep -qE "$UNKNOWN_PAT"; then
    echo "SELFTEST_FAIL mutation=other-unit-must-not-be-judged-as-ours 夹具没构造成：那一行不属于本脚本按措辞判的那一类（/$UNKNOWN_PAT/ 不命中），拿它测不出「会不会按别人的 unit 判红」：$sib_line" >&2
    fail_st=1
  else
    mkdir -p "$T/fakebin4"
    {
      printf '#!/bin/sh\n'
      printf 'case "$1" in\n'
      printf '  verify)\n'
      printf '    case "$2" in\n'
      printf "      */probe/*) printf \"%%s:9: Unknown key 'DW05ProbeUnknownDirective' in section [Service], ignoring.\\\\n\" \"\$2\" ;;\n"
      printf '    esac\n'
      printf '    printf '"'"'%%s\\n'"'"' %s\n' "$(printf '%s' "$sib_line" | sed "s/'/'\\\\''/g; s/^/'/; s/\$/'/")"
      printf '    exit 0 ;;\n'
      printf 'esac\n'
      printf 'exec /usr/bin/systemd-analyze "$@"\n'
    } > "$T/fakebin4/systemd-analyze"
    chmod +x "$T/fakebin4/systemd-analyze"
    ou_out="$(PATH="$T/fakebin4:$PATH" "$0" --unit "$base" 2>&1 || true)"
    ou_red="$(printf '%s\n' "$ou_out" | grep '^FAIL DW05-CT-003-S03 systemd-analyze verify 报语法/指令错' | head -1 || true)"
    # 同一份回放喂给**去掉身份条件**的副本：那一条必须真的按别人的 unit 判红 ——
    # 不然这条测的就是「反正不会红」，而不是「身份条件在起作用」。
    python3 - "$0" "$T/mident.sh" <<'MIDENT'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
SPLIT = '# ---------------------------------------------------------------- 自测'
head, sep, tail = t.partition(SPLIT)
assert sep, '找不到自测分界线，这一刀没有读数'
a = '''    case "$_ml" in
      "$2":*) ;;
      *) continue ;;'''
b = '''    case "$_ml" in
      *) ;;'''
assert head.count(a) == 1, '锚点在判据那一半里没匹到（%d 处）' % head.count(a)
open(dst, 'w', encoding='utf-8').write(head.replace(a, b) + sep + tail)
MIDENT
    chmod +x "$T/mident.sh"
    oi_out="$(PATH="$T/fakebin4:$PATH" sh "$T/mident.sh" --unit "$base" 2>&1 || true)"
    oi_red="$(printf '%s\n' "$oi_out" | grep '^FAIL DW05-CT-003-S03 systemd-analyze verify 报语法/指令错' | head -1 || true)"
    if [ -z "$ou_red" ] && [ -n "$oi_red" ]; then
      printf '%s\n' "$ou_out" | grep '^OK DW05-CT-003-S03 systemd-analyze verify 无语法/指令错' | head -1
      echo "SELFTEST_OK mutation=other-unit-must-not-be-judged-as-ours red_on=DW05-CT-003-S03 effect=load-bearing（verify 会顺带打印别的单元的 /$UNKNOWN_PAT/ 类提示；把那一行回放给判据，现行代码**不**按它判红，而去掉身份条件的副本**会**判红 —— 所以身份条件是承重的。去掉身份条件那一格的红：$oi_red）"
    else
      echo "  现行代码的那条红：${ou_red:-（没有）}" >&2
      echo "  去身份条件副本的那条红：${oi_red:-（没有）}" >&2
      echo "SELFTEST_FAIL mutation=other-unit-must-not-be-judged-as-ours 期望现行代码不按别人的 unit 判红、而去掉身份条件的副本会判红" >&2
      fail_st=1
    fi
    rm -rf -- "$T/fakebin4"
  fi
fi

echo "== --from-systemctl 只回来源注释那一挡=="
mkdir -p "$T/fakebin"
cat > "$T/fakebin/systemctl" <<'SCTL'
#!/bin/sh
case "$1" in
  cat) printf '# /etc/systemd/system/%s\n# /etc/systemd/system/%s.d/override.conf\n' "$2" "$2"; exit 0 ;;
esac
exec /usr/bin/systemctl "$@"
SCTL
chmod +x "$T/fakebin/systemctl"
out="$(PATH="$T/fakebin:$PATH" "$0" --from-systemctl dingwei-dw05-hub.service 2>&1 || true)"
nok=''
if _nokl="$(filter_lines '^OK ' "$out")"; then
  nok="$(nonblank_count "$_nokl")"
else
  echo "SELFTEST_FAIL 这一条的 OK 行**没数成**（注意：不是「0 条」）：$_nokl —— 没有读数" >&2
  fail_st=1
  nok=-1
fi
if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-003-S01 systemctl cat .* \*\*只回来源注释、没有一行可判的生效配置\*\*' \
   && [ "$nok" -eq 0 ]; then
  printf '%s\n' "$out" | grep '只回来源注释' | head -1
  echo "SELFTEST_OK mutation=systemctl-cat-comments-only red_on=DW05-CT-003-S01 effect=red OK行=$nok"
else
  printf '%s\n' "$out" | grep -E '^(OK|FAIL)' | head -4 >&2
  echo "SELFTEST_FAIL mutation=systemctl-cat-comments-only 期望点名「只回来源注释」且一条 OK 都不印（实际 OK $nok 条）" >&2
  fail_st=1
fi
rm -f "$T/fakebin/systemctl"


echo "== 两处取数各配一刀 =="
mkdir -p "$T/fakebin"
printf '#!/bin/sh\nfor a in "$@"; do\n  case "$a" in\n    -c*) exit 1 ;;\n  esac\ndone\nexec /usr/bin/grep "$@"\n' \
  > "$T/fakebin/grep"
chmod +x "$T/fakebin/grep"
# 喂一份**真有两条 ExecStart=** 的 unit：两条判据（ExecStart 次数、发布映射条数）都该报 2。
{ cat "$base"; printf 'ExecStart=/usr/bin/docker run -d --name dw05-side -p 0.0.0.0:9905:8905 busybox\n'; } > "$T/mz.service"
# 现行代码（纯 shell 计数，外部命令坏了也不影响）
mz_now="$(PATH="$T/fakebin:$PATH" "$0" --unit "$T/mz.service" 2>&1 || true)"
# 旧写法副本：两个计数都换回 `grep -c … || true`
python3 - "$0" "$T/mz-old.sh" <<'MZPY'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
SPLIT = '# ---------------------------------------------------------------- 自测'
head, sep, tail = t.partition(SPLIT)
assert sep, '找不到自测分界线，这一刀没有读数'
a = '''count_assign() {   # $1=指令名 $2=unit 正文 → 该指令的赋值次数（纯 shell，不经任何外部命令）
  printf '%s\\n' "$2" | {
    _ca=0
    while IFS= read -r _cal; do
      case "$_cal" in
        "$1="*) _ca=$((_ca + 1)) ;;
      esac
    done
    printf '%s' "$_ca"
  }
}'''
b = '''count_assign() { printf '%s\\n' "$2" | grep -c "^$1=" || true; }'''
assert head.count(a) == 1, '锚点（count_assign）在判据那一半里没匹到（%d 处）' % head.count(a)
head = head.replace(a, b)
c = '''  n_pub="$(nonblank_count "$pub_list")"'''
d = '''  n_pub="$(printf '%s\\n' "$pub_list" | grep -c . || true)"'''
assert head.count(c) == 1, '锚点（n_pub）在判据那一半里没匹到（%d 处）' % head.count(c)
open(dst, 'w', encoding='utf-8').write(head.replace(c, d) + sep + tail)
MZPY
chmod +x "$T/mz-old.sh"
echo "（旧写法副本 sh -n 语法自检：$(sh -n "$T/mz-old.sh" 2>&1 && echo 过)）"
mz_old="$(PATH="$T/fakebin:$PATH" sh "$T/mz-old.sh" --unit "$T/mz.service" 2>&1 || true)"
mz_bad=0
for want in '^FAIL DW05-CT-003-S01 .*ExecStart= 出现 2 次' \
            '^FAIL DW05-CT-003-S01 .*解析出 2 条发布映射'; do
  if printf '%s\n' "$mz_now" | grep -q "$want"; then
    printf '%s\n' "$mz_now" | grep "$want" | head -1
  else
    echo "  ↑ 现行代码缺这条红：/$want/" >&2
    mz_bad=1
  fi
done
if ! printf '%s\n' "$mz_old" | grep -q '^OK DW05-CT-003-S01 .*ExecStart= 恰好 1 次'; then
  echo "  ↑ 旧写法副本没给出那条假绿（那这一刀就证明不了纯 shell 计数是承重的）" >&2
  mz_bad=1
fi
if [ "$mz_bad" -eq 0 ]; then
  printf '%s\n' "$mz_old" | grep '^OK DW05-CT-003-S01 .*ExecStart= 恰好 1 次' | head -1
  echo "SELFTEST_OK mutation=count-assign-fetch-fails red_on=DW05-CT-003-S01 effect=load-bearing（同一个坏 grep、同一份有两条 ExecStart 的 unit：现行代码按真读数判红，换回 \`grep -c … || true\` 的副本却打印「恰好 1 次」那条假绿 —— 纯 shell 计数是承重的；旧写法那一格 ALL_OK=$(printf '%s\n' "$mz_old" | grep -c '^ALL_OK')）"
else
  printf '%s\n' "$mz_now" | grep -E '^(OK|FAIL) DW05-CT-003-S01' | head -3 >&2
  echo "SELFTEST_FAIL mutation=count-assign-fetch-fails 期望现行代码报「出现 2 次」「解析出 2 条」，而旧写法副本给出「恰好 1 次」那条假绿" >&2
  fail_st=1
fi

# 第二刀：让**判真 unit 那一次** grep 自己出错（只劫持带 `Failed to parse` 的那条正则，
# 探针那一侧用的 UNKNOWN_KEY_PAT 不含这一支，所以探针照样命中 —— 分得开才测得出这一条）。
cat > "$T/fakebin/grep" <<'GREPERR'
#!/bin/sh
for a in "$@"; do
  case "$a" in
    *"Failed to parse"*) echo "grep: 这一次按包装器要求失败（变异 unit-err-grep-fails）" >&2; exit 2 ;;
  esac
done
exec /usr/bin/grep "$@"
GREPERR
chmod +x "$T/fakebin/grep"
ue_now="$(PATH="$T/fakebin:$PATH" "$0" --unit "$base" 2>&1 || true)"
python3 - "$0" "$T/mue-old.sh" <<'UEPY'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
SPLIT = '# ---------------------------------------------------------------- 自测'
head, sep, tail = t.partition(SPLIT)
assert sep, '找不到自测分界线，这一刀没有读数'
a = '''  if ! _p_any="$(filter_lines "$(word_re "$PROBE_KEY")" "$probe_msgs")" \\
     || ! _p_key="$(filter_lines "$UNKNOWN_KEY_PAT" "$probe_msgs")" \\
     || ! _p_hit="$(filter_lines "$(word_re "$PROBE_KEY")" "$_p_key")" \\
     || ! _u_err="$(filter_lines "$UNKNOWN_PAT" "$unit_msgs")"; then'''
b = '''  _p_any="$(filter_lines "$(word_re "$PROBE_KEY")" "$probe_msgs")"
  _p_key="$(filter_lines "$UNKNOWN_KEY_PAT" "$probe_msgs")"
  _p_hit="$(filter_lines "$(word_re "$PROBE_KEY")" "$_p_key")"
  _u_err="$(printf '%s\\n' "$unit_msgs" | grep -E "$UNKNOWN_PAT" | head -1 || true)"
  if false; then'''
assert head.count(a) == 1, '锚点（filter_lines 那一组）在判据那一半里没匹到（%d 处）' % head.count(a)
open(dst, 'w', encoding='utf-8').write(head.replace(a, b) + sep + tail)
UEPY
chmod +x "$T/mue-old.sh"
echo "（旧写法副本 sh -n 语法自检：$(sh -n "$T/mue-old.sh" 2>&1 && echo 过)）"
ue_old="$(PATH="$T/fakebin:$PATH" sh "$T/mue-old.sh" --unit "$base" 2>&1 || true)"
rm -f "$T/fakebin/grep"
ue_bad=0
if ! printf '%s\n' "$ue_now" | grep -q '^FAIL DW05-CT-003-S03 探针与真 unit 的那几次取行里有\*\*没匹成\*\*的'; then
  echo "  ↑ 现行代码没报「那几次取行里有没匹成的」" >&2; ue_bad=1
fi
if printf '%s\n' "$ue_now" | grep -q '^OK DW05-CT-003-S03 systemd-analyze verify 无语法/指令错'; then
  echo "  ↑ 现行代码还在发「无语法/指令错」那条绿（取数没立住不许发绿）" >&2; ue_bad=1
fi
if ! printf '%s\n' "$ue_old" | grep -q '^OK DW05-CT-003-S03 systemd-analyze verify 无语法/指令错'; then
  echo "  ↑ 旧写法副本没给出那条假绿（那这一刀就证明不了 filter_lines 是承重的）" >&2; ue_bad=1
fi
if [ "$ue_bad" -eq 0 ]; then
  printf '%s\n' "$ue_now" | grep '^FAIL DW05-CT-003-S03 探针与真 unit 的那几次取行' | head -1
  echo "SELFTEST_OK mutation=unit-err-grep-fails red_on=DW05-CT-003-S03 effect=load-bearing（让判真 unit 那一次 grep 回 rc=2：现行代码报「没匹成」且不发绿，换回 \`grep -E … | head -1 || true\` 的副本却照发「无语法/指令错」那条假绿 —— 旧写法那一格 ALL_OK=$(printf '%s\n' "$ue_old" | grep -c '^ALL_OK')）"
else
  printf '%s\n' "$ue_now" | grep -E '^(OK|FAIL) DW05-CT-003-S03' | head -3 >&2
  echo "SELFTEST_FAIL mutation=unit-err-grep-fails 期望现行代码报「没匹成」不发绿，而旧写法副本给出那条假绿" >&2
  fail_st=1
fi

echo "== 正例 =="
"$0" --unit "$base"
exit "$fail_st"
