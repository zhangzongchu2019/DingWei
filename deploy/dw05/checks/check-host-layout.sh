#!/bin/sh
# 判据：宿主落点与权限（DW05-CT-002）。清单来自 deploy/dw05/host-layout.tsv，本脚本不另存一份。
set -eu
cd "$(dirname "$0")/../../.."
ROOT="$(pwd)"
LAYOUT="$ROOT/deploy/dw05/host-layout.tsv"
DEPLOY_DOC="${DW05_RUNBOOK_DIR:-$ROOT/docs/runbooks}/DW05-CONTAINER-DEPLOY.md"

# 手册在不在由 skips.py 自己去核；核不出来就按「在」算，照跑。
SKIPS="$ROOT/tests/dw05-acceptance/skips.py"
NO_RB=0; if python3 "$SKIPS" probe SK-05; then NO_RB=1; fi
skip_rb() { python3 "$SKIPS" allow SK-05 "$1" || { RC=1; fail_st=1; }; }
PREFIX=""
OWNER_CHECK=1
MODE=check
STAGE=""
SELFTEST=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --layout) LAYOUT="$2"; shift 2 ;;
    --deploy-doc) DEPLOY_DOC="$2"; shift 2 ;;
    --root) PREFIX="$2"; shift 2 ;;
    --no-owner) OWNER_CHECK=0; shift ;;
    --print-install) MODE=print; shift ;;
    --stage) MODE=stage; STAGE="$2"; shift 2 ;;
    --self-test) SELFTEST=1; shift ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

RC=0
ok() { printf 'OK %s %s\n' "$1" "$2"; }
bad() { printf 'FAIL %s %s\n' "$1" "$2" >&2; RC=1; }

[ -f "$LAYOUT" ] || { echo "FAIL DW05-CT-002-S02 清单不存在：$LAYOUT" >&2; exit 2; }
if ! ( : < "$LAYOUT" ) 2>/dev/null; then
  echo "FAIL DW05-CT-002-S02 清单**读不到**（权限不足，不是「不存在」也不是「清单是空的」）：$LAYOUT mode=0$(stat -c '%a' "$LAYOUT" 2>/dev/null || echo '???') owner=$(stat -c '%U:%G' "$LAYOUT" 2>/dev/null || echo '?:?')，当前用户 $(id -un) 打不开它。宿主上请改用 sudo 重跑本判据" >&2
  exit 2
fi
TAB="$(printf '\t')"
ROWS_FILE="$(mktemp "${TMPDIR:-/tmp}/dw05rows.XXXXXX")"
trap 'rm -f -- "$ROWS_FILE"' EXIT INT TERM
# `|| true`：这里**不许**再让 grep 的返回码掐死脚本 —— 空清单要走到下面那条判据上去，
# 由它打一行说得清的 FAIL，而不是在这里无声地变成一个零输出的 rc=1。
# 运维账号每处不同，清单里写 @OPS_USER@，从 DW05_OPS_USER 取（见 deploy/dw05/site.env.example）。
OPS_USER="${DW05_OPS_USER:-ops}"
{ grep -v '^[[:space:]]*#' "$LAYOUT" | grep -v '^[[:space:]]*$' | sed "s/@OPS_USER@/$OPS_USER/g" > "$ROWS_FILE"; } || true
ROWS_N="$(grep -c . "$ROWS_FILE" || true)"
[ "$MODE" = check ] && echo "layout_rows=$ROWS_N source=$LAYOUT"
if [ "$ROWS_N" -eq 0 ]; then
  echo "FAIL DW05-CT-002-S02 清单里一条落点都没读到（$LAYOUT：空文件，或整篇都是注释与空行）。本脚本的每一条结论都从这张清单算出来，清单是空的就等于一条都没判 —— 空输入一律判红，不在空清单上回绿" >&2
  exit 1
fi

if [ "$MODE" = print ]; then
  echo "# 由 deploy/dw05/checks/check-host-layout.sh --print-install 生成，清单源是 host-layout.tsv"
  echo "groupadd --gid 2005 dingwei-dw05"
  echo "useradd --uid 2005 --gid 2005 --no-create-home --shell /usr/sbin/nologin --comment 'DingWei 0.5 Hub' dingwei-dw05"
  while IFS="$TAB" read -r path type mode owner group presence rest; do
    [ "$type" = dir ] || continue
    [ "$presence" = required ] || continue
    echo "install -d -m $mode -o $owner -g $group $path"
  done < "$ROWS_FILE"
  # 代码落点：required 的文件按清单从仓内装过去（不是手抄一遍路径与权限）。
  while IFS="$TAB" read -r path type mode owner group presence rest; do
    [ "$type" = file ] || continue
    [ "$presence" = required ] || continue
    echo "install -m $mode -o $owner -g $group scripts/dw05/$(basename "$path") $path"
  done < "$ROWS_FILE"
  while IFS="$TAB" read -r path type mode owner group presence rest; do
    [ "$type" = file ] || continue
    [ "$presence" = operator ] || continue
    echo "# $path 由运维在上线时创建（用途：$rest）；建好后 chown $owner:$group 并 chmod $mode"
  done < "$ROWS_FILE"
  exit 0
fi

if [ "$MODE" = stage ]; then
  umask 0077
  while IFS="$TAB" read -r path type mode owner group presence rest; do
    [ "$presence" = required ] || continue
    target="$STAGE$path"
    if [ "$type" = dir ]; then
      mkdir -p "$target"
      chmod "$mode" "$target"
    else
      mkdir -p "$(dirname "$target")"
      : > "$target"
      chmod "$mode" "$target"
    fi
  done < "$ROWS_FILE"
  echo "staged_root=$STAGE"
  exit 0
fi

if [ "$SELFTEST" -eq 0 ]; then
  # ---- S01 专用系统用户
  if [ "$OWNER_CHECK" -eq 1 ]; then
    if command -v getent >/dev/null 2>&1 && getent passwd dingwei-dw05 >/dev/null 2>&1; then
      ent="$(getent passwd dingwei-dw05)"
      uid="$(printf '%s' "$ent" | cut -d: -f3)"
      gid="$(printf '%s' "$ent" | cut -d: -f4)"
      shell="$(printf '%s' "$ent" | cut -d: -f7)"
      if [ "$uid" = 2005 ]; then
        ok DW05-CT-002-S01 "uid=2005（与容器 --user 2005:2005 同号）"
      else
        bad DW05-CT-002-S01 "uid=$uid，要求 2005（容器以 --user 2005:2005 运行，号对不上就写不进 bind mount）"
      fi
      if [ "$gid" = 2005 ]; then
        ok DW05-CT-002-S01 "gid=2005"
      else
        bad DW05-CT-002-S01 "gid=$gid，要求 2005"
      fi
      case "$shell" in
        */nologin|*/false) ok DW05-CT-002-S01 "登录 shell 是 $shell（不可登录）" ;;
        *) bad DW05-CT-002-S01 "登录 shell 是 $shell：服务账号必须 nologin/false" ;;
      esac
    else
      echo "SKIP DW05-CT-002-S01 跳过条件：本机没有 dingwei-dw05 这个用户（开发机上必然如此；上线机上此项必判）"
    fi
  else
    echo "SKIP DW05-CT-002-S01 跳过条件：显式 --no-owner（判暂存树时属主无意义）"
  fi

  outside="$(awk -F"$TAB" '$1 !~ /^\/data\// {print $1}' "$ROWS_FILE")"
  outside_bad="$(printf '%s\n' "$outside" | grep -vE '^(/etc/dingwei-dw05|/opt/dingwei/dw05)' | grep -vE '^/opt/dingwei$' | grep -v '^$' || true)"
  if [ -n "$outside_bad" ]; then
    bad DW05-CT-002-S02 "清单里有既不在 /data 下、也不在 /etc/dingwei-dw05 或 /opt/dingwei[/dw05] 下的落点：$(printf '%s' "$outside_bad" | tr '\n' ',')"
  else
    ok DW05-CT-002-S02 "数据落点全在 /data 下；/ 上只有 /etc/dingwei-dw05（两个 env）与 /opt/dingwei[/dw05]（父目录 ＋ 两个脚本），都以 KB 计"
  fi
  n_outside="$(printf '%s\n' "$outside" | grep -c '^/' || true)"
  if [ "$n_outside" -le 7 ]; then
    ok DW05-CT-002-S02 "/ 上的条目共 $n_outside 个，不超过 7（配置 3 ＋ 代码 4：/opt/dingwei 父目录 ＋ /opt/dingwei/dw05 ＋ 两个脚本）"
  else
    bad DW05-CT-002-S02 "/ 上的条目有 $n_outside 个，超过 7：配置与代码面在膨胀，数据必须留在 /data"
  fi
  # 非 /data 的落点里 MUST NOT 有 runtime 条目：运行期自己长出来的东西就是数据。
  rt_outside="$(awk -F"$TAB" '$1 !~ /^\/data\// && $6 == "runtime" {print $1}' "$ROWS_FILE")"
  if [ -n "$rt_outside" ]; then
    bad DW05-CT-002-S02 "/ 上出现 runtime 落点（运行期自己长出来的即数据，必须在 /data）：$(printf '%s' "$rt_outside" | tr '\n' ',')"
  else
    ok DW05-CT-002-S02 "/ 上没有 runtime 落点（配置与代码由运维放置，不在运行期增长）"
  fi
  unseeable() {  # 回 0 并打印挡住的那一层；回 1 表示路径确实不存在而不是看不见
    d="$(dirname "$1")"
    while [ -n "$d" ] && [ "$d" != "/" ] && [ "$d" != "." ]; do
      if [ -e "$d" ] && [ ! -x "$d" ]; then printf '%s' "$d"; return 0; fi
      d="$(dirname "$d")"
    done
    return 1
  }
  missing=""
  blocked=""
  while IFS="$TAB" read -r path type mode owner group presence rest; do
    target="$PREFIX$path"
    case "$presence" in
      required)
        absent=0
        [ "$type" = dir ] && [ ! -d "$target" ] && absent=1
        [ "$type" = file ] && [ ! -f "$target" ] && absent=1
        if [ "$absent" -eq 1 ]; then
          if blocker="$(unseeable "$target")"; then
            blocked="$blocked $path(被 $blocker 挡住)"
          else
            missing="$missing $path"
          fi
        fi
        ;;
      *)
        if [ ! -e "$target" ]; then
          if blocker="$(unseeable "$target")"; then
            blocked="$blocked $path(被 $blocker 挡住)"
          else
            echo "PENDING $path（$presence：$rest）"
          fi
        fi
        ;;
    esac
  done < "$ROWS_FILE"
  if [ -n "$blocked" ]; then
    bad DW05-CT-002-S02 "这些落点**判不动**（注意：不是「缺失」）：$blocked —— 当前用户 $(id -un) 穿不过上级目录，看不见里面有没有东西。宿主上请改用 sudo 重跑本判据，再据结果下结论"
  fi
  if [ -n "$missing" ]; then
    bad DW05-CT-002-S02 "必备落点缺失：$missing"
  elif [ -z "$blocked" ]; then
    ok DW05-CT-002-S02 "清单里所有 required 落点都存在"
  fi

  while IFS="$TAB" read -r path type mode owner group presence rest; do
    m="${mode#0}"
    [ "${#m}" -eq 3 ] || { bad DW05-CT-002-S03 "$path 的 mode=$mode 不是四位八进制"; continue; }
    g_bits="$(printf '%s' "$m" | cut -c2)"
    o_bits="$(printf '%s' "$m" | cut -c3)"
    case "$g_bits" in 2|3|6|7) bad DW05-CT-002-S03 "$path mode=$mode 带 group-write 位：清单自己就突破了权限下限" ;; esac
    case "$o_bits" in 2|3|6|7) bad DW05-CT-002-S03 "$path mode=$mode 带 other-write 位：清单自己就突破了权限下限" ;; esac
    case "$path" in
      */db|*/db/*|*/backup|*/backup/*)
        if [ "$g_bits" != 0 ] || [ "$o_bits" != 0 ]; then
          bad DW05-CT-002-S04 "$path mode=$mode 在 db／backup 之下却带 group／other 位：库与备份面只许属主可达"
        fi
        ;;
      */image.env)
        case "$o_bits" in
          4|5|6|7)
            case "$rest" in
              *无密钥*) : ;;
              *) bad DW05-CT-002-S03 "$path 允许 other-read 却没在用途字段里写明「无密钥」" ;;
            esac
            ;;
        esac
        ;;
      *)
        case "$o_bits" in
          0) : ;;
          *) bad DW05-CT-002-S03 "$path mode=$mode 带 other 位：只有 image.env 允许被所有人读" ;;
        esac
        ;;
    esac
  done < "$ROWS_FILE"
  [ "$RC" -eq 0 ] && ok DW05-CT-002-S03 "清单自身过权限下限：无 group/other-write；db 与 backup 之下无任何 group/other 位；只有 image.env 允许 other-read"

  # ---- S03 落点实际权限按等值判；S04 库/WAL/备份各自的位置与权限
  while IFS="$TAB" read -r path type mode owner group presence rest; do
    target="$PREFIX$path"
    [ -e "$target" ] || continue
    actual="$(stat -c '%a' "$target")"
    # stat 省略前导 0，清单写四位，比较前对齐成三位有效位。
    want="${mode#0}"
    case "$path" in
      */db|*/db/*|*/backup|*/backup/*) aid=DW05-CT-002-S04 ;;
      *) aid=DW05-CT-002-S03 ;;
    esac
    if [ "$actual" = "$want" ]; then
      ok "$aid" "$path mode=0$actual"
    else
      bad "$aid" "$path mode=0$actual，清单要求 $mode（权限按绝对值判，不依赖 umask）"
    fi
    if [ "$OWNER_CHECK" -eq 1 ]; then
      ao="$(stat -c '%U:%G' "$target")"
      if [ "$ao" = "$owner:$group" ]; then
        ok "$aid" "$path owner=$ao"
      else
        bad "$aid" "$path owner=$ao，清单要求 $owner:$group"
      fi
    fi
  done < "$ROWS_FILE"
  # 备份目录里的任何文件都必须 0600（权限不是只在建目录那一刻对）。
  bdir="$PREFIX/data/dingwei-dw05/backup"
  if [ -d "$bdir" ]; then
    loose="$(find "$bdir" -type f ! -perm 600 2>/dev/null | head -5 || true)"
    if [ -n "$loose" ]; then
      bad DW05-CT-002-S04 "备份目录里有非 0600 的文件：$(printf '%s' "$loose" | tr '\n' ',')"
    else
      ok DW05-CT-002-S04 "备份目录里的文件全是 0600"
    fi
  fi

  if [ "$NO_RB" = 1 ] && [ ! -f "$DEPLOY_DOC" ]; then
    skip_rb "DW05-CT-002-S03（手册落点表与清单逐行一致这一半）"
  elif [ ! -f "$DEPLOY_DOC" ]; then
    bad DW05-CT-002-S03 "部署手册不存在：$DEPLOY_DOC"
  else
    doc_rows="$(grep -E '^\| /(data|etc|opt)' "$DEPLOY_DOC" || true)"
    if [ -z "$doc_rows" ]; then
      bad DW05-CT-002-S03 "部署手册里没有那张落点表（应为以 | /data 或 | /etc 开头的表格行）"
    else
      doc_n=0
      printf '%s\n' "$doc_rows" | while IFS='|' read -r _ dpath dmode drest; do
        dpath="$(printf '%s' "$dpath" | tr -d ' ')"
        dmode="$(printf '%s' "$dmode" | tr -d ' `')"
        tsv_mode="$(awk -F"$TAB" -v p="$dpath" '$1 == p {print $3}' "$ROWS_FILE")"
        if [ -z "$tsv_mode" ]; then
          echo "DOCFAIL $dpath 手册里有这条、清单里没有"
        elif [ "$tsv_mode" != "$dmode" ]; then
          echo "DOCFAIL $dpath 手册写 $dmode、清单写 $tsv_mode"
        fi
      done > "${TMPDIR:-/tmp}/dw05doc.$$" 2>&1 || true
      doc_bad="$(cat "${TMPDIR:-/tmp}/dw05doc.$$" 2>/dev/null || true)"
      rm -f "${TMPDIR:-/tmp}/dw05doc.$$"
      doc_n="$(printf '%s\n' "$doc_rows" | grep -c . || true)"
      tsv_n="$(grep -c . "$ROWS_FILE" || true)"
      if [ -n "$doc_bad" ]; then
        bad DW05-CT-002-S03 "部署手册的落点表与清单不一致：$(printf '%s' "$doc_bad" | tr '\n' ';')"
      elif [ "$doc_n" -ne "$tsv_n" ]; then
        bad DW05-CT-002-S03 "部署手册的落点表有 $doc_n 行、清单有 $tsv_n 行：少抄或多抄都算不一致"
      else
        ok DW05-CT-002-S03 "部署手册的落点表与清单逐行一致（$doc_n 行）"
      fi
    fi
  fi

  [ "$RC" -eq 0 ] && echo "ALL_OK check-host-layout root=${PREFIX:-/}"
  exit "$RC"
fi

# ---------------------------------------------------------------- 自测
T="$(mktemp -d "${TMPDIR:-/tmp}/dw05layout.XXXXXX")"
trap 'rm -rf -- "$T"; rm -f -- "$ROWS_FILE"' EXIT INT TERM
fail_st=0

expect_red() {
  name="$1"; want="$2"; shift 2
  if out="$("$@" 2>&1)"; then rc=0; else rc=$?; fi
  hit=0
  printf '%s\n' "$out" | grep -q "^FAIL $want" && hit=1
  if [ "$hit" -eq 1 ] && [ "$rc" -ne 0 ]; then
    printf '%s\n' "$out" | grep "^FAIL $want" | head -1
    echo "SELFTEST_OK mutation=$name red_on=$want effect=red rc=$rc"
  elif [ "$hit" -eq 1 ]; then
    echo "SELFTEST_FAIL mutation=$name 文本红在 $want 但**退出码是 0**：按退出码判的调用方会读成绿" >&2
    fail_st=1
  else
    echo "SELFTEST_FAIL mutation=$name 期望红在 $want（rc=$rc），实际：$(printf '%s' "$out" | grep '^FAIL' | tr '\n' '|')" >&2
    fail_st=1
  fi
}

"$0" --stage "$T/tree" >/dev/null
echo "== 正例：按清单造的暂存树 =="
if "$0" --root "$T/tree" --no-owner > "$T/green.log" 2>&1; then
  tail -3 "$T/green.log"
  echo "SELFTEST_OK case=staged-tree"
else
  cat "$T/green.log" >&2; echo "SELFTEST_FAIL case=staged-tree 期望绿" >&2; fail_st=1
fi

echo "== 变异一：把库目录权限放松成 0755（退出码必须也非零）=="
chmod 0755 "$T/tree/data/dingwei-dw05/db"
expect_red loosen-db-dir DW05-CT-002-S04 "$0" --root "$T/tree" --no-owner
chmod 0700 "$T/tree/data/dingwei-dw05/db"

echo "== 变异二：备份目录里放一个 0644 的备份件 =="
: > "$T/tree/data/dingwei-dw05/backup/daily/hub-loose.db"
chmod 0644 "$T/tree/data/dingwei-dw05/backup/daily/hub-loose.db"
expect_red loose-backup-file DW05-CT-002-S04 "$0" --root "$T/tree" --no-owner
rm -f "$T/tree/data/dingwei-dw05/backup/daily/hub-loose.db"

echo "== 变异三：属主不符（这一支以前和 mode 走同一个管道子 shell，RC 一样丢）=="
# 暂存树的属主是当前用户，清单要的是 dingwei-dw05 —— 把属主判据打开即必然不符。
# 要证的不是「当前用户不是 dingwei-dw05」这件显然的事，而是**这一支的红带得出退出码**。
expect_red owner-mismatch-propagates-rc DW05-CT-002-S03 "$0" --root "$T/tree"

echo "== 变异四：删掉一个必备目录 =="
rmdir "$T/tree/data/dingwei-dw05/backup/drill"
expect_red missing-required-dir DW05-CT-002-S02 "$0" --root "$T/tree" --no-owner
mkdir -m 0700 "$T/tree/data/dingwei-dw05/backup/drill"

echo "== 变异五：把一条落点从 /data 挪到 / 下 =="
sed 's|^/data/dingwei-dw05/state|/srv/dingwei-dw05/state|' "$LAYOUT" > "$T/moved.tsv"
expect_red path-outside-data DW05-CT-002-S02 "$0" --layout "$T/moved.tsv" --root "$T/tree" --no-owner

echo "== 变异四之二：上级目录穿不过去时，必须报「判不动」而不是「缺失」=="
if [ "$(id -u)" -eq 0 ]; then
  echo "SELFTEST_SKIP mutation=unseeable-is-not-missing 跳过条件：以 root 跑时 mode 0000 也穿得过去，这一刀只在非 root 下有意义"
else
  chmod 0000 "$T/tree/data/dingwei-dw05"
  if out="$("$0" --root "$T/tree" --no-owner 2>&1)"; then rc=0; else rc=$?; fi
  chmod 0750 "$T/tree/data/dingwei-dw05"
  if printf '%s\n' "$out" | grep -q "^FAIL DW05-CT-002-S02 这些落点" \
     && printf '%s\n' "$out" | grep -q "判不动" \
     && ! printf '%s\n' "$out" | grep -q "必备落点缺失" \
     && [ "$rc" -ne 0 ]; then
    printf '%s\n' "$out" | grep "^FAIL DW05-CT-002-S02 这些落点" | head -1 | cut -c1-240
    echo "SELFTEST_OK mutation=unseeable-is-not-missing red_on=DW05-CT-002-S02 effect=red rc=$rc"
  else
    echo "SELFTEST_FAIL mutation=unseeable-is-not-missing 期望红在 S02 且文本说「判不动」、不出现「必备落点缺失」（实际 rc=$rc）" >&2
    printf '%s\n' "$out" | grep "^FAIL" >&2
    fail_st=$((fail_st + 1))
  fi
fi

echo "== 变异五之三：把源码树挪回 / 上必须红（「源码树不在 / 上」由清单挡着，不靠自觉）=="
sed 's|^/data/dingwei-dw05-src|/home/deploy/dw05-src|' "$LAYOUT" > "$T/srcroot.tsv"
expect_red src-tree-on-root-is-red DW05-CT-002-S02 "$0" --layout "$T/srcroot.tsv" --root "$T/tree" --no-owner

echo "== 变异五之二：/opt/dingwei 那条前缀是**确切路径**，不是前缀通配 =="
sed 's|^/data/dingwei-dw05/state|/opt/dingwei-evil/state|' "$LAYOUT" > "$T/sibling.tsv"
expect_red opt-prefix-is-exact-path DW05-CT-002-S02 "$0" --layout "$T/sibling.tsv" --root "$T/tree" --no-owner

echo "== 变异六：把清单里三条目录改成 0777（清单自己的权限下限）=="
sed -e "s#^/data/dingwei-dw05/state${TAB}dir${TAB}0700#/data/dingwei-dw05/state${TAB}dir${TAB}0777#" \
    -e "s#^/data/dingwei-dw05/backup${TAB}dir${TAB}0700#/data/dingwei-dw05/backup${TAB}dir${TAB}0777#" \
    -e "s#^/data/dingwei-dw05/backup/daily${TAB}dir${TAB}0700#/data/dingwei-dw05/backup/daily${TAB}dir${TAB}0777#" \
    "$LAYOUT" > "$T/loose.tsv"
echo "（被改成 0777 的条数：$(grep -c "${TAB}0777${TAB}" "$T/loose.tsv")）"
expect_red layout-floor-0777 DW05-CT-002-S03 "$0" --layout "$T/loose.tsv" --root "$T/tree" --no-owner

echo "== 变异七：把部署手册那张落点表里的一个权限值改掉（散文与清单不一致）=="
if [ "$NO_RB" = 1 ]; then skip_rb "mutation=doc-table-drift"; else
sed 's#^| /data/dingwei-dw05/db | 0700 #| /data/dingwei-dw05/db | 0750 #' "$DEPLOY_DOC" > "$T/doc.md"
expect_red doc-table-drift DW05-CT-002-S03 "$0" --deploy-doc "$T/doc.md" --root "$T/tree" --no-owner
fi

echo "== 变异八：清单是空文件（空输入必须判红，而且要打得出一行带编号的 FAIL）=="
: > "$T/empty.tsv"
expect_red layout-empty-is-red DW05-CT-002-S02 "$0" --layout "$T/empty.tsv" --root "$T/tree" --no-owner

echo "== 变异八之二：清单整篇都是注释与空行（grep 同样返回 1，形状与空文件一致）=="
printf '# 只有注释\n\n#   以及空行\n' > "$T/comments.tsv"
expect_red layout-comments-only-is-red DW05-CT-002-S02 "$0" --layout "$T/comments.tsv" --root "$T/tree" --no-owner

echo "== 变异八之三：清单读不到（权限不足必须与「不存在」「空清单」分开报）=="
if [ "$(id -u)" -eq 0 ]; then
  echo "SELFTEST_SKIP mutation=layout-unreadable-is-not-empty 跳过条件：以 root 跑时 mode 0000 照样读得到，这一刀只在非 root 下有意义"
else
  cp "$LAYOUT" "$T/noread.tsv"
  chmod 0000 "$T/noread.tsv"
  if out="$("$0" --layout "$T/noread.tsv" --root "$T/tree" --no-owner 2>&1)"; then rc=0; else rc=$?; fi
  chmod 0600 "$T/noread.tsv"
  # 三件一起判：红在 S02、rc 非零、**文本里说的是「读不到」且不说成「一条落点都没读到」**。
  if printf '%s\n' "$out" | grep -q '^FAIL DW05-CT-002-S02 清单\*\*读不到\*\*' \
     && ! printf '%s\n' "$out" | grep -q '一条落点都没读到' \
     && [ "$rc" -ne 0 ]; then
    # 🔴 整行照原样打印，**不按字节截断**：`cut -c` 在 C locale 下按字节切，
    #    会把一个 UTF-8 汉字劈成半个，下游按 utf-8 解码就炸（run-all-checks.sh 里记过同一条）。
    printf '%s\n' "$out" | grep '^FAIL DW05-CT-002-S02' | head -1
    echo "SELFTEST_OK mutation=layout-unreadable-is-not-empty red_on=DW05-CT-002-S02 effect=red rc=$rc"
  else
    echo "SELFTEST_FAIL mutation=layout-unreadable-is-not-empty 期望红在 S02 且文本说「读不到」、不说成「一条落点都没读到」（实际 rc=$rc）" >&2
    printf '%s\n' "$out" | grep '^FAIL' >&2
    fail_st=1
  fi
fi

exit "$fail_st"
