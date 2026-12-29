#!/bin/sh
# 判据：镜像里只有 0.5 Hub 自己（DW05-CT-001-S01）。
#
# 判的对象是**最终层展开后的根文件系统**，不是 Dockerfile 的文字。
# 取法（build-image.sh 里已经串好）：
#   docker create --name tmp <image> && docker export tmp | tar -x -C <rootfs>
# 为什么判展开后的根而不是只判 Dockerfile：Dockerfile 里没写 apt-get，
# 不等于基础镜像里没带；基础镜像换一个标签就可能带回一个 shell。
#
# 已知不覆盖（写明不假装）：
#  · 只判文件的**存在与名字**，判不了「这个二进制里静态链接进了什么」。
#    一个被改名的 postgres 二进制躲得过本闸；判据二（只有一个可执行件）是对它的兜底。
#  · 静态链接判据按「ELF 里有没有 ld-linux 解释器路径」判，这是启发式；
#    它拦得住常规动态链接件，拦不住刻意构造的样本。
#
# 用法：
#   deploy/dw05/checks/check-image-contents.sh --rootfs DIR
#   deploy/dw05/checks/check-image-contents.sh --self-test
set -eu
ROOTFS=""
SELFTEST=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --rootfs) ROOTFS="$2"; shift 2 ;;
    --self-test) SELFTEST=1; shift ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

RC=0
ok() { printf 'OK %s %s\n' "$1" "$2"; }
bad() { printf 'FAIL %s %s\n' "$1" "$2" >&2; RC=1; }

# 外部组件：按**效果**列，不按某一个发行版的包名列。
FORBIDDEN_COMPONENTS='postgres postmaster psql pg_ctl pg_dump initdb redis-server redis-cli redis-sentinel kafka-server-start.sh zookeeper-server-start.sh mysqld mariadbd mongod etcd nginx httpd memcached rabbitmq-server prometheus grafana-server'
# shell 与包管理器：留一个就等于把「镜像里没有外部组件」这条判据退化成自述。
FORBIDDEN_TOOLS='sh bash dash ash zsh busybox apt apt-get dpkg apk yum dnf rpm pip pip3 npm curl wget python python3 perl ruby node'

run_checks() {
  rootfs="$1"
  [ -d "$rootfs" ] || { bad DW05-CT-001-S01 "rootfs 目录不存在：$rootfs"; return; }

  if [ ! -r "$rootfs" ] || [ ! -x "$rootfs" ]; then
    bad DW05-CT-001-S01 "rootfs 的**根目录自己就读不到**（注意：不是「里面一个常规文件都没有」）：$rootfs mode=0$(stat -c '%a' "$rootfs" 2>/dev/null || echo '???') owner=$(stat -c '%U:%G' "$rootfs" 2>/dev/null || echo '?:?')，当前用户 $(id -un) 进不去，本脚本五条判据一条都判不动 —— 请以读得全这棵树的身份重跑，不要照着「空镜像」去处置"
    return
  fi
  fe="$(mktemp "${TMPDIR:-/tmp}/dw05imgf.XXXXXX")"
  if tf_out="$(find "$rootfs" -type f 2>"$fe")"; then tf_rc=0; else tf_rc=$?; fi
  tf_errn="$(grep -c . "$fe" || true)"
  tf_err1="$(head -1 "$fe" || true)"
  rm -f -- "$fe"
  total_files="$(printf '%s' "$tf_out" | grep -c . || true)"
  de="$(mktemp "${TMPDIR:-/tmp}/dw05imgd.XXXXXX")"
  if du_out="$(du -sb "$rootfs" 2>"$de")"; then du_rc=0; else du_rc=$?; fi
  rm -f -- "$de"
  total_bytes="$(printf '%s' "$du_out" | cut -f1)"
  echo "image_rootfs_files=$total_files"
  echo "image_rootfs_bytes=${total_bytes:-（没量成）} du_rc=$du_rc"
  if [ "$tf_rc" -ne 0 ] || [ "$tf_errn" -gt 0 ]; then
    echo "image_rootfs_files_partial=1 find_rc=$tf_rc find_err_lines=$tf_errn first_err=$tf_err1"
    if [ "$total_files" -eq 0 ]; then
      bad DW05-CT-001-S01 "rootfs 的常规文件数**没数成**（注意：不是「一个常规文件都没有」）：find 在 $rootfs 上 rc=$tf_rc、报了 $tf_errn 行错（首行：$tf_err1），数出来的 0 不作数 —— 读不到即判红"
      return
    fi
    # 数出来 >0 但有报错：计数是残缺的，往下仍然判（判据五那条凭据件闸会按「没判成」判红），
    # 但这里先把「这不是总数」说出来，免得后面的读数被当成全量。
  fi

  if [ "$total_files" -eq 0 ]; then
    bad DW05-CT-001-S01 "rootfs 里一个常规文件都没有：$rootfs —— 这不是一份展开好的镜像根。本文件五条判据全是「没找到就判绿」的形状，在空输入上会一起回绿，所以这里直接判红，后面五条一条都不跑（docker export 失败、tar 解到别处、--rootfs 指错目录都长这个样子）"
    return
  fi

  # ---- 判据一：没有外部组件（按文件名，含非可执行件如 .jar/.so）
  hits=""
  for name in $FORBIDDEN_COMPONENTS; do
    h="$(find "$rootfs" -name "$name" -o -name "$name.*" 2>/dev/null | head -3 || true)"
    [ -z "$h" ] || hits="$hits $(printf '%s' "$h" | tr '\n' ',')"
  done
  for d in var/lib/postgresql etc/postgresql var/lib/redis etc/redis opt/kafka var/lib/mysql; do
    [ ! -e "$rootfs/$d" ] || hits="$hits $rootfs/$d"
  done
  if [ -n "$hits" ]; then
    bad DW05-CT-001-S01 "镜像里有外部组件：$hits"
  else
    ok DW05-CT-001-S01 "没有 PostgreSQL/Redis/Kafka/MySQL/Mongo/nginx 一类外部组件"
  fi

  execs="$(find "$rootfs" \( -type f -perm /u+x,g+x,o+x \) -o -type l | sed "s|^$rootfs||" | sort)"
  echo "image_executable_candidates=$(printf '%s\n' "$execs" | grep -c . || true)"
  tool_hits=""
  for name in $FORBIDDEN_TOOLS; do
    if printf '%s\n' "$execs" | grep -qx ".*/$name"; then
      tool_hits="$tool_hits $name"
    fi
  done
  if [ -n "$tool_hits" ]; then
    bad DW05-CT-001-S01 "镜像里有 shell 或包管理器：$tool_hits（留一个就等于这条判据只能靠自述）"
  else
    ok DW05-CT-001-S01 "没有 shell、没有包管理器、没有 curl/wget/解释器"
  fi

  shebang_interp() {   # 打印 shebang 行里的解释器路径；不是 shebang 就什么都不打印
    first="$(head -1 "$1" 2>/dev/null)"
    case "$first" in
      '#!'*) printf '%s' "$first" | sed 's|^#!\s*||' | awk '{print $1}' ;;
    esac
  }
  is_entry_point() {   # $1 = 真实路径；回 0 表示它是一个**真能被执行**的入口
    [ -f "$1" ] || return 1
    [ -n "$(find "$1" -maxdepth 0 -perm /u+x,g+x,o+x 2>/dev/null)" ] || return 1
    magic="$(od -An -N4 -tx1 < "$1" 2>/dev/null | tr -d ' \n')"
    case "$magic" in 7f454c46*) return 0 ;; esac
    interp="$(shebang_interp "$1")"
    if [ -n "$interp" ]; then
      case "$interp" in
        /*) [ -e "$rootfs$interp" ] && return 0 ;;
        *)  return 0 ;;   # 相对解释器：判不准就从严，算入口
      esac
      inert_scripts="$inert_scripts${1#$rootfs}(解释器 $interp 不在镜像里)
"
    fi
    return 1
  }
  inert_scripts=""
  entries=""
  for rel in $execs; do
    abs="$rootfs$rel"
    if [ -L "$abs" ]; then
      tgt="$(readlink "$abs")"
      case "$tgt" in
        /*) resolved="$rootfs$tgt" ;;
        *)  resolved="$(dirname "$abs")/$tgt" ;;
      esac
      is_entry_point "$resolved" && entries="$entries$rel
"
    else
      is_entry_point "$abs" && entries="$entries$rel
"
    fi
  done
  entries="$(printf '%s' "$entries" | sort)"
  n_exec="$(printf '%s\n' "$entries" | grep -c . || true)"
  echo "image_entry_points=$(printf '%s' "$entries" | tr '\n' ',')"
  echo "image_nonentry_candidates=$(( $(printf '%s\n' "$execs" | grep -c . || true) - n_exec ))（带 x 位或是符号链接、但不是 ELF 也无 shebang：时区别名、证书、os-release、docker 注入的那几个）"
  echo "image_inert_scripts=$(printf '%s' "$inert_scripts" | tr '\n' ',')"
  if [ "$n_exec" -eq 1 ] && printf '%s\n' "$entries" | grep -qx '/app/dw05hub'; then
    ok DW05-CT-001-S01 "可执行入口（ELF 或 shebang；符号链接按解析后的目标算）恰好 1 个，且是 /app/dw05hub"
  else
    bad DW05-CT-001-S01 "可执行入口有 $n_exec 个：$(printf '%s' "$entries" | tr '\n' ',')；要求恰好 1 个且为 /app/dw05hub"
  fi
  # /app/dw05hub 自己必须对运行期 uid 可执行：容器以 2005:2005 跑，镜像里属主是 2005，
  # 所以属主 x 位就够；但 0 执行位的二进制同样是「装了等于没装」，单列一条。
  if [ -f "$rootfs/app/dw05hub" ]; then
    hub_mode="$(stat -c '%a' "$rootfs/app/dw05hub")"
    case "$hub_mode" in
      *1|*3|*5|*7|1??|3??|5??|7??) ok DW05-CT-001-S01 "/app/dw05hub mode=0$hub_mode 带执行位" ;;
      *) bad DW05-CT-001-S01 "/app/dw05hub mode=0$hub_mode 没有任何执行位" ;;
    esac
  fi

  # ---- 判据四：Hub 是静态链接件（没有动态链接器依赖，distroless/static 里也没有它）
  hub="$rootfs/app/dw05hub"
  if [ ! -f "$hub" ]; then
    bad DW05-CT-001-S01 "缺 /app/dw05hub"
  elif ! head -c 4 "$hub" | od -An -c | grep -q 'E   L   F'; then
    bad DW05-CT-001-S01 "/app/dw05hub 不是 ELF 文件"
  elif grep -q -a 'ld-linux' "$hub"; then
    bad DW05-CT-001-S01 "/app/dw05hub 里有 ld-linux 解释器路径：它是动态链接件，distroless/static 里没有动态链接器可用"
  else
    ok DW05-CT-001-S01 "/app/dw05hub 是 ELF 且不依赖 ld-linux（静态链接）"
  fi

  cred_err="$(mktemp "${TMPDIR:-/tmp}/dw05cred.XXXXXX")"
  if cred_all="$(find "$rootfs" \( -name '*.env' -o -name 'id_rsa*' -o -name '*.pem' -o -name '*.key' -o -name '.netrc' \) 2>"$cred_err")"; then
    cred_rc=0
  else
    cred_rc=$?
  fi
  cred_errn="$(grep -c . "$cred_err" || true)"
  cred_err1="$(head -1 "$cred_err" || true)"
  rm -f -- "$cred_err"
  if [ "$cred_rc" -ne 0 ] || [ "$cred_errn" -gt 0 ]; then
    bad DW05-CT-001-S01 "凭据件这一条**没判成**（注意：不是「没有凭据件」）：find 在 $rootfs 上 rc=$cred_rc、报了 $cred_errn 行错（首行：$cred_err1）—— 多半是某层目录当前用户 $(id -un) 穿不过去。读不到即判红，请以读得全这棵树的身份重跑"
  elif [ -n "$cred_all" ]; then
    bad DW05-CT-001-S01 "镜像里有疑似凭据件：$(printf '%s\n' "$cred_all" | head -5 | tr '\n' ',')（key/凭据/env 一律不得进包）"
  else
    ok DW05-CT-001-S01 "镜像里没有 .env / 私钥 / 证书私钥一类凭据件（这棵树 $total_files 个常规文件全部遍历到，find 无报错）"
  fi
}

if [ "$SELFTEST" -eq 0 ]; then
  [ -n "$ROOTFS" ] || { echo "必须给 --rootfs DIR" >&2; exit 2; }
  run_checks "$ROOTFS"
  [ "$RC" -eq 0 ] && echo "ALL_OK check-image-contents rootfs=$ROOTFS"
  exit "$RC"
fi

cd "$(dirname "$0")/../../.."
ROOT="$(pwd)"
T="$(mktemp -d "${TMPDIR:-/tmp}/dw05img.XXXXXX")"
trap 'rm -rf -- "$T"' EXIT INT TERM
fail_st=0

mk_green() {  # $1=dir
  mkdir -p "$1/app" "$1/data/db" "$1/data/state" "$1/etc/ssl/certs" "$1/var/lib/dpkg/status.d" "$1/home/nonroot" "$1/tmp"
  printf 'nonroot:x:65532:65532:nonroot:/home/nonroot:/sbin/nologin\n' > "$1/etc/passwd"
  printf '# ca bundle placeholder\n' > "$1/etc/ssl/certs/ca-certificates.crt"
  printf 'Package: base-files\n' > "$1/var/lib/dpkg/status.d/base-files"
  cp "$2" "$1/app/dw05hub"
  chmod 0755 "$1/app/dw05hub"
}

if command -v go >/dev/null 2>&1; then
  # 正例要一个**真的**静态 Go 二进制，就用 0.5 Hub 自己。
  CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$T/static-hub" ./cmd/dw05hub
  mk_green "$T/green" "$T/static-hub"
  echo "== 正例：只有一个静态 Hub 的 rootfs =="
  if "$0" --rootfs "$T/green" > "$T/green.log" 2>&1; then
    grep -E '^(image_|OK)' "$T/green.log"
    echo "SELFTEST_OK case=hub-only-rootfs"
  else
    cat "$T/green.log" >&2; echo "SELFTEST_FAIL case=hub-only-rootfs 期望绿" >&2; fail_st=1
  fi

  echo "== 正例之二：带 x 位的数据文件与指向数据的符号链接，都不算可执行入口 =="
  cp -r "$T/green" "$T/g2"
  mkdir -p "$T/g2/usr/share/zoneinfo/Etc" "$T/g2/etc/ssl/certs"
  printf 'TZif2fake\n' > "$T/g2/usr/share/zoneinfo/Etc/UTC"; chmod 0755 "$T/g2/usr/share/zoneinfo/Etc/UTC"
  printf -- '-----BEGIN CERTIFICATE-----\n' > "$T/g2/etc/ssl/certs/ca-certificates.crt"; chmod 0755 "$T/g2/etc/ssl/certs/ca-certificates.crt"
  printf 'PRETTY_NAME="x"\n' > "$T/g2/usr/lib-os-release"; chmod 0755 "$T/g2/usr/lib-os-release"
  ln -s ../zoneinfo/Etc/UTC "$T/g2/usr/share/localtime"
  ln -s /usr/share/zoneinfo/Etc/UTC "$T/g2/etc/localtime"
  : > "$T/g2/.dockerenv"; chmod 0755 "$T/g2/.dockerenv"
  if "$0" --rootfs "$T/g2" > "$T/g2.log" 2>&1; then
    grep -E '^(image_entry_points|image_nonentry_candidates|OK DW05-CT-001-S01 可执行入口)' "$T/g2.log"
    echo "SELFTEST_OK case=data-with-x-bit-is-not-an-entry-point"
  else
    grep -E '^(FAIL|image_)' "$T/g2.log" >&2
    echo "SELFTEST_FAIL case=data-with-x-bit-is-not-an-entry-point 期望绿（数据不算入口）" >&2; fail_st=1
  fi

  echo "== 正例之三：shebang 脚本但解释器不在镜像里 —— 不计入，但要出现在 inert 读数里 =="
  cp -r "$T/green" "$T/g3"
  mkdir -p "$T/g3/etc/update-motd.d"
  printf '#!/bin/sh\nuname -snrvm\n' > "$T/g3/etc/update-motd.d/10-uname"; chmod 0755 "$T/g3/etc/update-motd.d/10-uname"
  if "$0" --rootfs "$T/g3" > "$T/g3.log" 2>&1; then
    grep -E '^(image_entry_points|image_inert_scripts|OK DW05-CT-001-S01 可执行入口)' "$T/g3.log"
    echo "SELFTEST_OK case=shebang-without-interpreter-is-inert"
  else
    grep -E '^(FAIL|image_)' "$T/g3.log" >&2
    echo "SELFTEST_FAIL case=shebang-without-interpreter-is-inert 期望绿且出现在 inert 读数里" >&2; fail_st=1
  fi

  echo "== 变异零之二：同一个脚本，但把解释器也放进镜像 —— 必须红 =="
  cp -r "$T/g3" "$T/m0b"
  mkdir -p "$T/m0b/bin"
  cp "$T/static-hub" "$T/m0b/bin/sh"
  out="$("$0" --rootfs "$T/m0b" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01' ; then
    printf '%s\n' "$out" | grep '^FAIL' | head -2 | cut -c1-200
    echo "SELFTEST_OK mutation=shebang-with-interpreter-counts red_on=DW05-CT-001-S01 effect=red"
  else
    printf '%s\n' "$out" | grep -E '^(image_entry|image_inert)' >&2
    echo "SELFTEST_FAIL mutation=shebang-with-interpreter-counts 期望红在 DW05-CT-001-S01" >&2; fail_st=1
  fi

  echo "== 变异零：符号链接指向真入口（不是数据）必须仍然红 =="
  cp -r "$T/green" "$T/m0"
  mkdir -p "$T/m0/usr/local/bin"
  ln -s /app/dw05hub "$T/m0/usr/local/bin/hub-alias"
  out="$("$0" --rootfs "$T/m0" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01 可执行入口有 2 个'; then
    printf '%s\n' "$out" | grep '^FAIL' | head -1
    echo "SELFTEST_OK mutation=symlink-to-real-entry-still-counts red_on=DW05-CT-001-S01 effect=red"
  else
    printf '%s\n' "$out" | grep -E '^(FAIL|image_entry)' >&2
    echo "SELFTEST_FAIL mutation=symlink-to-real-entry-still-counts 期望红在 DW05-CT-001-S01" >&2; fail_st=1
  fi

  echo "== 变异一：往镜像里塞一个外部组件（postgres）=="
  cp -r "$T/green" "$T/m1"
  mkdir -p "$T/m1/usr/lib/postgresql/16/bin"
  cp "$T/static-hub" "$T/m1/usr/lib/postgresql/16/bin/postgres"
  out="$("$0" --rootfs "$T/m1" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01.*外部组件'; then
    printf '%s\n' "$out" | grep '^FAIL' | head -2
    echo "SELFTEST_OK mutation=inject-postgres red_on=DW05-CT-001-S01 effect=red"
  else
    echo "SELFTEST_FAIL mutation=inject-postgres 期望红在 DW05-CT-001-S01" >&2; fail_st=1
  fi

  echo "== 变异二：往镜像里塞一个 shell =="
  cp -r "$T/green" "$T/m2"
  mkdir -p "$T/m2/bin"
  cp "$T/static-hub" "$T/m2/bin/sh"
  out="$("$0" --rootfs "$T/m2" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01.*shell 或包管理器'; then
    printf '%s\n' "$out" | grep '^FAIL' | head -2
    echo "SELFTEST_OK mutation=inject-shell red_on=DW05-CT-001-S01 effect=red"
  else
    echo "SELFTEST_FAIL mutation=inject-shell 期望红在 DW05-CT-001-S01" >&2; fail_st=1
  fi

  echo "== 变异二之二：塞一个 mode 0005 的 shell（属主无 x、other 有 x）=="
  # 容器以 --user 2005:2005 跑，靠 other 的 x 位执行 —— 旧写法 `-perm -u+x` 对此完全盲。
  cp -r "$T/green" "$T/m2b"
  mkdir -p "$T/m2b/bin"
  cp "$T/static-hub" "$T/m2b/bin/sh"
  chmod 0005 "$T/m2b/bin/sh"
  out="$("$0" --rootfs "$T/m2b" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01.*shell 或包管理器'; then
    printf '%s\n' "$out" | grep '^FAIL' | head -2
    echo "SELFTEST_OK mutation=inject-mode-0005-shell red_on=DW05-CT-001-S01 effect=red"
  else
    echo "SELFTEST_FAIL mutation=inject-mode-0005-shell 期望红在 DW05-CT-001-S01" >&2; fail_st=1
  fi

  echo "== 变异二之三：塞一个指向外部的符号链接当入口 =="
  cp -r "$T/green" "$T/m2c"
  mkdir -p "$T/m2c/bin"
  ln -s /bin/busybox "$T/m2c/bin/sh"
  out="$("$0" --rootfs "$T/m2c" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01'; then
    printf '%s\n' "$out" | grep '^FAIL' | head -2
    echo "SELFTEST_OK mutation=inject-symlink-shell red_on=DW05-CT-001-S01 effect=red"
  else
    echo "SELFTEST_FAIL mutation=inject-symlink-shell 期望红在 DW05-CT-001-S01" >&2; fail_st=1
  fi

  echo "== 变异三：把 Hub 换成动态链接件 =="
  cp -r "$T/green" "$T/m3"
  cp /bin/true "$T/m3/app/dw05hub"
  out="$("$0" --rootfs "$T/m3" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01.*ld-linux'; then
    printf '%s\n' "$out" | grep '^FAIL' | head -2
    echo "SELFTEST_OK mutation=dynamic-hub red_on=DW05-CT-001-S01 effect=red"
  else
    echo "SELFTEST_FAIL mutation=dynamic-hub 期望红在 DW05-CT-001-S01" >&2; fail_st=1
  fi

  echo "== 变异四：镜像里带了一个 .env =="
  cp -r "$T/green" "$T/m4"
  printf 'DW05_TOKEN=xxx\n' > "$T/m4/app/hub.env"
  out="$("$0" --rootfs "$T/m4" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01.*凭据件'; then
    printf '%s\n' "$out" | grep '^FAIL' | head -2
    echo "SELFTEST_OK mutation=credential-in-image red_on=DW05-CT-001-S01 effect=red"
  else
    echo "SELFTEST_FAIL mutation=credential-in-image 期望红在 DW05-CT-001-S01" >&2; fail_st=1
  fi

  echo "== 变异五：rootfs 是一个空目录（五条判据会一起回绿，必须判红）=="
  mkdir -p "$T/m5-empty"
  out="$("$0" --rootfs "$T/m5-empty" 2>&1 || true)"
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01 rootfs 里一个常规文件都没有' \
     && ! printf '%s\n' "$out" | grep -q '^OK DW05-CT-001-S01'; then
    printf '%s\n' "$out" | grep '^FAIL' | head -1
    echo "SELFTEST_OK mutation=empty-rootfs-is-red red_on=DW05-CT-001-S01 effect=red（且一条 OK 都没打印：五条判据没有在空输入上回绿）"
  else
    printf '%s\n' "$out" | grep -E '^(OK|FAIL|image_)' >&2
    echo "SELFTEST_FAIL mutation=empty-rootfs-is-red 期望红在 DW05-CT-001-S01 且不打印任何 OK" >&2; fail_st=1
  fi

  echo "== 变异五之二：凭据件那一条**没判成**时，不许报成「没有凭据件」=="
  # 子目录 mode 0000 → find 穿不过去。旧写法 `2>/dev/null | head -5 || true`
  # 把报错与退出码双双吞掉，于是照样打印「OK ... 没有 .env / 私钥 ...」。
  if [ "$(id -u)" -eq 0 ]; then
    echo "SELFTEST_SKIP mutation=unreadable-subtree-is-not-clean 跳过条件：以 root 跑时 mode 0000 照样穿得过去，这一刀只在非 root 下有意义"
  else
    cp -r "$T/green" "$T/m5b"
    mkdir -p "$T/m5b/opt/hidden"
    printf 'DW05_TOKEN=xxx\n' > "$T/m5b/opt/hidden/leaked.env"
    chmod 0000 "$T/m5b/opt/hidden"
    out="$("$0" --rootfs "$T/m5b" 2>&1 || true)"
    chmod 0755 "$T/m5b/opt/hidden"
    if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-001-S01 凭据件这一条\*\*没判成\*\*' \
       && ! printf '%s\n' "$out" | grep -q '^OK DW05-CT-001-S01 镜像里没有'; then
      printf '%s\n' "$out" | grep '^FAIL DW05-CT-001-S01 凭据件' | head -1
      echo "SELFTEST_OK mutation=unreadable-subtree-is-not-clean red_on=DW05-CT-001-S01 effect=red（而且那个藏在穿不过去的目录里的 .env 确实没被看见——所以这一条只能报「没判成」，不能报「没有」）"
    else
      printf '%s\n' "$out" | grep -E '^(OK DW05-CT-001-S01 镜像里没有|FAIL)' >&2
      echo "SELFTEST_FAIL mutation=unreadable-subtree-is-not-clean 期望红在 DW05-CT-001-S01 且不出现「镜像里没有...凭据件」那句绿" >&2; fail_st=1
    fi
  fi

  echo "== 变异五之三：**整根读不到**不许报成「里面一个常规文件都没有」=="
  # 这一刀要钉的是「两种输入给出两种结论」，所以同时跑**真·空目录**作对照：
  # 只断言「读不到那一份报了读不到」还不够 —— 基线上两份输入给的是一字不差的同一句话，
  # 单看一份根本分不出判据到底有没有在区分它们。
  mkdir -p "$T/m5c-empty"
  rm -rf "$T/m5c-noread"; mkdir -p "$T/m5c-noread/app"
  printf 'x\n' > "$T/m5c-noread/app/dw05hub"
  empty_out="$("$0" --rootfs "$T/m5c-empty" 2>&1 || true)"
  if [ "$(id -u)" -eq 0 ]; then
    echo "SELFTEST_SKIP mutation=unreadable-root-is-not-empty 跳过条件：以 root 跑时 mode 0000 照样进得去，这一刀只在非 root 下有意义"
  else
    chmod 0000 "$T/m5c-noread"
    noread_out="$("$0" --rootfs "$T/m5c-noread" 2>&1 || true)"
    chmod 0755 "$T/m5c-noread"
    if printf '%s\n' "$noread_out" | grep -q '^FAIL DW05-CT-001-S01 rootfs 的\*\*根目录自己就读不到\*\*' \
       && ! printf '%s\n' "$noread_out" | grep -q '^FAIL DW05-CT-001-S01 rootfs 里一个常规文件都没有' \
       && printf '%s\n' "$empty_out" | grep -q '^FAIL DW05-CT-001-S01 rootfs 里一个常规文件都没有' \
       && ! printf '%s\n' "$empty_out" | grep -q '读不到'; then
      printf '%s\n' "$noread_out" | grep '根目录自己就读不到' | head -1
      echo "SELFTEST_OK mutation=unreadable-root-is-not-empty red_on=DW05-CT-001-S01 effect=red（读不到那一份说「读不到」且不说「一个文件都没有」；真·空目录那一份说「一个常规文件都没有」且不说「读不到」——基线上这两份输入给的是一字不差的同一句话）"
    else
      printf '%s\n' "$noread_out" | grep '^FAIL' | head -2 >&2
      printf '%s\n' "$empty_out" | grep '^FAIL' | head -2 >&2
      echo "SELFTEST_FAIL mutation=unreadable-root-is-not-empty 期望两种输入给出两种结论（读不到／空目录各说各的）" >&2; fail_st=1
    fi
  fi
else
  echo "SKIP 跳过条件：本机没有 go，造不出静态二进制正例"
fi
exit "$fail_st"
