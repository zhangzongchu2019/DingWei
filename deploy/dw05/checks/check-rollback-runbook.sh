#!/bin/sh
set -eu
cd "$(dirname "$0")/../../.."
ROOT="$(pwd)"
RUNBOOK="${DW05_RUNBOOK_DIR:-$ROOT/docs/runbooks}/DW05-ROLLBACK.md"
DEPLOY_DOC="${DW05_RUNBOOK_DIR:-$ROOT/docs/runbooks}/DW05-CONTAINER-DEPLOY.md"

# 手册在不在由 skips.py 自己去核；核不出来就按「在」算，照跑。
SKIPS="$ROOT/tests/dw05-acceptance/skips.py"
NO_RB=0; if python3 "$SKIPS" probe SK-05; then NO_RB=1; fi
skip_rb() { python3 "$SKIPS" allow SK-05 "$1" || { RC=1; fail_st=1; }; }
DEFAULT_RB="$RUNBOOK"
BACKUP="$ROOT/scripts/dw05/dw05-backup.sh"
SELFTEST=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --runbook) RUNBOOK="$2"; shift 2 ;;
    --deploy-doc) DEPLOY_DOC="$2"; shift 2 ;;
    --backup) BACKUP="$2"; shift 2 ;;
    --self-test) SELFTEST=1; shift ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

RC=0
ok() { printf 'OK %s %s\n' "$1" "$2"; }
bad() { printf 'FAIL %s %s\n' "$1" "$2" >&2; RC=1; }

# 备份脚本那一处的边界说明。不需要手册，所以手册在不在都判。
backup_note() {
  if grep -E 'integrity_check' "$BACKUP" | grep -qE '(不等于|不足以|必要条件)'; then
    ok DW05-CT-004-S06 "备份脚本 里也有这条边界说明"
  else
    bad DW05-CT-004-S06 "备份脚本 里没有这条边界说明：三处（回滚手册、部署手册、备份脚本）缺一，就会有人在那一处踩进去"
  fi
}
# 按标记整块摘掉那段说明；一行都没摘到就是刀钝了。
cut_backup_note() {
  awk '/^# >>> 恢复边界/{s=1} !s; /^# <<< 恢复边界/{s=0}' "$1" > "$2"
  ! cmp -s "$1" "$2"
}

if [ "$NO_RB" = 1 ] && [ "$RUNBOOK" = "$DEFAULT_RB" ]; then
  fail_st=0
  for i in DW05-CT-004-S04 "DW05-CT-004-S06（回滚手册与部署手册那两处）" DW05-CT-004-S07 DW05-CT-005-S04; do skip_rb "$i"; done
  backup_note
  if [ "$SELFTEST" = 1 ]; then
    t="$(mktemp "${TMPDIR:-/tmp}/dw05rbk.XXXXXX")"; trap 'rm -f -- "$t"' EXIT
    if cut_backup_note "$BACKUP" "$t" && ! "$0" --backup "$t" >/dev/null 2>"$t.err" \
       && grep -q '^FAIL DW05-CT-004-S06 备份脚本 里没有这条边界说明' "$t.err"; then
      echo "SELFTEST_OK mutation=drop-integrity-warning-from-backup-script red_on=DW05-CT-004-S06 effect=red"
    else
      echo "SELFTEST_FAIL mutation=drop-integrity-warning-from-backup-script 没摘到、或摘掉之后没红在它自己那句上" >&2; RC=1
    fi
    rm -f -- "$t.err"
  fi
  exit "$RC"
fi

# 取某一节（从 "## <标题前缀>" 到下一个 "## "）。次序与「这一节里不许有什么」都靠它。
section() { awk -v pat="^## $2" '$0 ~ pat {f=1; next} /^## /{f=0} f' "$1"; }

verify_block_of() { awk "/<<'VERIFY_SNAPSHOT'/{f=1;next} /^VERIFY_SNAPSHOT\$/{f=0} f" "$1"; }
# 抽出手册自己写明用什么壳跑那一段（连选项一起，例如 `sh -eu `）——
# 🔴 跑的时候**用手册写的那个壳**，不是我们自己挑一个：这一条判的正是「手册让人用的那个壳
#    到底会不会停步」。自己补一个 -eu 上去，等于替手册把这条判据做掉。
verify_shell_of() { sed -n "s/^sudo -u dingwei-dw05 \(sh[^<]*\)<<'VERIFY_SNAPSHOT'.*/\1/p" "$1" | head -1; }
# 造一份**齐备且校验得过**的三件套（.meta 里带一个标记行，用来判那段有没有跑到最后一步）。
verify_make_fixture() {   # $1=目录 $2=STAMP
  mkdir -p "$1"
  sqlite3 "$1/hub-$2.db" "CREATE TABLE t(x); INSERT INTO t VALUES(1);" >/dev/null
  ( cd "$1" && sha256sum "hub-$2.db" > "hub-$2.db.sha256" )
  printf 'snapshot_tables=1\nDW05_VERIFY_BLOCK_MARKER=reached-the-end\n' > "$1/hub-$2.meta"
}
# 把那一段落到沙盒里跑一遍。读数落在 VB_RC／VB_OUT（命令替换是子壳，带不回变量）。
verify_run_block() {   # $1=沙盒目录 $2=STAMP $3=从哪个工作目录跑
  printf '%s\n' "$VB_BODY" \
    | sed "s#^D=.*#D=$1#; s#^STAMP=.*#STAMP=$2#; s#/data/dingwei-dw05/backup/daily#$1#g" \
    > "$1/verify-block.sh"
  VB_RC=0
  # shellcheck disable=SC2086
  VB_OUT="$(cd "$3" && $VB_SHELL "$1/verify-block.sh" 2>&1)" || VB_RC=$?
}

run_checks() {
  rb="$1"; dd="$2"; bk="$3"
  for f in "$rb" "$dd" "$bk"; do
    [ -f "$f" ] || { bad DW05-CT-004-S04 "文件不存在：$f"; return; }
  done

  # ---- S04 三条回退路径各自成节，且数据回退先停服
  for want in '镜像回退' '数据回退' '入口回退'; do
    if grep -q "## .*$want" "$rb"; then
      ok DW05-CT-004-S04 "回滚手册有独立一节：$want"
    else
      bad DW05-CT-004-S04 "回滚手册里没有「$want」这一节：三条路径必须分开写，混成一步会「为了退一个版本顺手把一天的数据也退了」"
    fi
  done
  sec_image="$(section "$rb" '一、镜像回退')"
  sec_data="$(section "$rb" '二、数据回退')"
  sec_entry="$(section "$rb" '三、入口回退')"

  if printf '%s\n' "$sec_data" | grep -q 'systemctl stop dingwei-dw05-hub'; then
    ok DW05-CT-004-S04 "数据回退一节带停服那一步"
  else
    bad DW05-CT-004-S04 "数据回退没有停服那一步：活动库不能一边被写一边被替换"
  fi
  if printf '%s\n' "$sec_image" | grep -q 'DW05_IMAGE'; then
    ok DW05-CT-004-S04 "镜像回退只改 image.env 的那一行"
  else
    bad DW05-CT-004-S04 "镜像回退没有写明改哪一行（应为 image.env 的 DW05_IMAGE）"
  fi
  # 🔴 B1：镜像回退那一节 MUST NOT 出现任何动库目录的命令。
  #    判的是「这一节里有没有写」，不是「全文件里有没有」——数据回退那一节当然要动库。
  db_touch="$(printf '%s\n' "$sec_image" | grep -nE '^[^#]*(rm|mv|cp|chmod|chown|truncate|dd|sqlite3)[^|]*/data/dingwei-dw05/db' || true)"
  if [ -n "$db_touch" ]; then
    bad DW05-CT-004-S04 "镜像回退那一节里出现了动库目录的命令（规格写明它 MUST NOT 碰库目录）：$(printf '%s' "$db_touch" | tr '\n' ';')"
  else
    ok DW05-CT-004-S04 "镜像回退那一节里没有任何动 /data/dingwei-dw05/db 的命令"
  fi
  # D5：现库拷贝落在清单里的 quarantine，且显式给 mode。
  if printf '%s\n' "$sec_data" | grep -q 'backup/quarantine'; then
    ok DW05-CT-004-S04 "数据回退把现库挪进清单里的 backup/quarantine"
  else
    bad DW05-CT-004-S04 "数据回退的现库落点不是 backup/quarantine（drill/ 下现建目录既不在清单里、也与 drill 的语义相反）"
  fi
  if printf '%s\n' "$sec_data" | grep -qE 'install -d -m 0700[^|]*quarantine'; then
    ok DW05-CT-004-S04 "quarantine 目录显式给 mode 0700，不靠 umask"
  else
    bad DW05-CT-004-S04 "quarantine 目录没有显式给 mode（它装的是事故现场唯一一份现库拷贝，靠 umask 等于没定）"
  fi

  # ---- S06 integrity_check 的警告句还在，且在显眼处
  head_30="$(head -30 "$rb")"
  if printf '%s\n' "$head_30" | grep -q 'integrity_check'; then
    ok DW05-CT-004-S06 "回滚手册前 30 行内就提到 integrity_check 的边界（显眼处）"
  else
    bad DW05-CT-004-S06 "回滚手册前 30 行内没有那条 integrity_check 警告：埋在手册深处等于没写，动手的人读不到"
  fi
  if printf '%s\n' "$head_30" | grep -qE '(不等于|不足以|必要条件)'; then
    ok DW05-CT-004-S06 "那条警告写明了「ok 不等于备份能用」这层意思"
  else
    bad DW05-CT-004-S06 "回滚手册开头只提了 integrity_check，没写明它读到 ok 也不等于备份能用"
  fi
  if printf '%s\n' "$head_30" | grep -qE '(行数|摘要)'; then
    ok DW05-CT-004-S06 "那条警告给出了替代判法（行数与摘要比对）"
  else
    bad DW05-CT-004-S06 "那条警告没给替代判法：只说「别用 integrity_check」而不说该用什么，等于没给出路"
  fi
  backup_note
  for pair in "$dd:部署手册"; do
    f="${pair%%:*}"; label="${pair##*:}"
    if grep -E 'integrity_check' "$f" | grep -qE '(不等于|不足以|必要条件)'; then
      ok DW05-CT-004-S06 "$label 里也有这条边界说明"
    else
      bad DW05-CT-004-S06 "$label 里没有这条边界说明：三处（回滚手册、部署手册、备份脚本）缺一，就会有人在那一处踩进去"
    fi
  done

  sqlite_lines="$(printf '%s\n' "$sec_data" | grep -E '^[^#]*sqlite3' || true)"
  no_ro="$(printf '%s\n' "$sqlite_lines" | grep -v -- '-readonly' | grep -v '^$' | grep -v 'db/hub.db' || true)"
  if ! printf '%s\n' "$sqlite_lines" | grep -q '[^[:space:]]'; then
    bad DW05-CT-004-S07 "数据回退一节里一条 sqlite3 都没有：验备份这一步不见了"
  elif [ -n "$no_ro" ]; then
    bad DW05-CT-004-S07 "数据回退里有读备份件的 sqlite3 没带 -readonly：$(printf '%s' "$no_ro" | sed 's/^ *//' | tr '\n' ';')"
  else
    ok DW05-CT-004-S07 "读备份件的 sqlite3 全部带 -readonly（恢复前那份备份来路不明，这是第一层）"
  fi
  if printf '%s\n' "$sec_data" | grep -q "format('SELECT %Q"; then
    ok DW05-CT-004-S07 "逐表行数用 format('%Q'/'%w') 正确引用标识符与字面量（第二层）"
  else
    bad DW05-CT-004-S07 "逐表行数没有用 format('%Q'/'%w') 引用：裸拼表名时一张恶意表名能让这段「只读核对」在库外真的写出文件"
  fi
  if printf '%s\n' "$sec_data" | grep -qE "\|\| *name *\|\|"; then
    bad DW05-CT-004-S07 "数据回退里仍有把 name 裸拼进 SQL 的写法（|| name ||）"
  else
    ok DW05-CT-004-S07 "没有把表名裸拼进 SQL 的写法"
  fi
  # 🔴 只看**非注释行**：本节的红字里就写着「不许写成 NOT LIKE 'sqlite_%'」这句话，
  #    按全文匹配的话，这条判据会被自己要禁的那句说明顶成红 —— 判据不许被自己的注释触发。
  if printf '%s\n' "$sec_data" | grep -vE '^[[:space:]]*#' | grep -q "NOT LIKE 'sqlite_%'"; then
    bad DW05-CT-004-S07 "表数仍用 \`NOT LIKE 'sqlite_%'\` 排除系统表：LIKE 的 \`_\` 匹配任一字符，一张合法业务表 sqliteXdemo 会被当成系统表滤掉，表数偏低、与 .meta 对不上（四张表的库旧写法数出 2 张、GLOB 口径数出 3 张）"
  elif printf '%s\n' "$sec_data" | grep -vE '^[[:space:]]*#' | grep -q "NOT GLOB 'sqlite_\*'"; then
    ok DW05-CT-004-S07 "表数按 \`lower(name) NOT GLOB 'sqlite_*'\` 排除系统表（与校验器 check-backup-snapshot.py 数表的口径同一条：都排除 sqlite_ 前缀的系统表；GLOB 的 _ 是字面量，不会误滤 sqliteXdemo 这类合法业务表。备份脚本自己已经不数表了）"
  else
    bad DW05-CT-004-S07 "表数没排除 sqlite_ 系统表：读数会偏高，与 .meta 对不上"
  fi
  # 🔴🔴 改成**实跑**（三条绕过的读数见本文件上面那段红字）：
  #    把手册里那段核验原样抽出来，用**手册自己写明的那个壳**在暂存目录上跑一遍，
  #    喂失败场景看它停不停步、换个工作目录看它过不过。
  if ! command -v sqlite3 >/dev/null 2>&1; then
    echo "SKIP DW05-CT-004-S07 跳过条件：本机无 sqlite3，跑不了手册那段核验的三条实跑判据（用例名 verify-block-stops-on-zero-byte-meta／verify-block-stops-on-sha256-mismatch／verify-block-runs-from-any-cwd）"
  else
    VB_BODY="$(verify_block_of "$rb")"
    VB_SHELL="$(verify_shell_of "$rb")"
    if ! printf '%s\n' "$VB_BODY" | grep -q '[^[:space:]]' || [ -z "$VB_SHELL" ]; then
      bad DW05-CT-004-S07 "手册里那段备份核验**抽不出来**（注意：不是「核验不合格」，更不是「合格」）：按 \`<<'VERIFY_SNAPSHOT'\` 抽到的正文$(printf '%s\n' "$VB_BODY" | grep -q '[^[:space:]]' && echo 非空 || echo 是空的)、壳写的是「${VB_SHELL:-（没抽到）}」—— 抽不出来就跑不了下面那三条实跑判据，一律判红，不在空输入上回绿"
    else
      w="$(mktemp -d "${TMPDIR:-/tmp}/dw05rbvb.XXXXXX")"
      mkdir -p "$w/elsewhere"
      echo "verify_block_shell=$VB_SHELL verify_block_lines=$(printf '%s\n' "$VB_BODY" | grep -c '[^[:space:]]' || true)"
      # ① 三件套：**三件各试一遍**，每一件 0 字节时都必须停在第 2 步。
      triple_bad=""
      st=20261227T000001Z
      for which in db db.sha256 meta; do
        verify_make_fixture "$w/a-$which" "$st"
        : > "$w/a-$which/hub-$st.$which"
        verify_run_block "$w/a-$which" "$st" "$w/elsewhere"
        if [ "$VB_RC" -ne 0 ] && ! printf '%s\n' "$VB_OUT" | grep -q '三件套齐备'; then
          echo "verify_block_triple[$which]=rc=$VB_RC 停在「三件套齐备」之前"
        else
          triple_bad="$triple_bad $which(rc=$VB_RC$(printf '%s\n' "$VB_OUT" | grep -q '三件套齐备' && echo ,还印出了三件套齐备 || true))"
        fi
      done
      if [ -z "$triple_bad" ]; then
        ok DW05-CT-004-S07 "恢复前真的会被三件套闸拦下：**三件各喂一次 0 字节**（.db／.db.sha256／.meta），手册那段核验每一次都当场停步、都没走到「三件套齐备」那一句（这一条是**实跑**出来的，不是在手册里找字串；只试一件的话，另外两件被摘掉也发现不了）"
      else
        bad DW05-CT-004-S07 "恢复前那道三件套闸**拦不住**这几件：$triple_bad —— 读到一份 hub-*.db 不等于那次备份成功了（SIGKILL／掉电会留 1～5 件半成品），而 check-host-layout.sh 只判权限不判内容"
      fi
      # ② 失败即停步：sha256sum -c 对不上时**必须停**，不许接着把 .meta 读出来。
      st=20261227T000002Z
      verify_make_fixture "$w/b" "$st"
      printf '%064d  %s\n' 0 "hub-$st.db" > "$w/b/hub-$st.db.sha256"
      verify_run_block "$w/b" "$st" "$w/elsewhere"
      if [ "$VB_RC" -ne 0 ] && ! printf '%s\n' "$VB_OUT" | grep -q 'DW05_VERIFY_BLOCK_MARKER'; then
        ok DW05-CT-004-S07 "备份核验那一段真的「失败即停步」：把 .sha256 换成一个对不上的摘要，rc=$VB_RC 并且**没有**走到最后那一步（.meta 里的标记行一次都没印出来）—— 人不会带着一份没验过的备份去做第 3 步"
      else
        bad DW05-CT-004-S07 "备份核验那一段**不会停步**：摘要对不上时 rc=$VB_RC（期望非 0）、$(printf '%s\n' "$VB_OUT" | grep -q 'DW05_VERIFY_BLOCK_MARKER' && echo 还是走到了最后一步 || echo 虽然没走到最后一步)。平铺的命令里某一条失败只留一行红字，人照样往下敲，而第 3 步一上来就把现库挪走。壳写的是「$VB_SHELL」，输出照录：$(printf '%s' "$VB_OUT" | tr '\n' '|')"
      fi
      # ③ cd 的位置：从**别的工作目录**跑，整段必须照样过（件里记的是 basename）。
      #    把 cd 挪到 -c 之后，这一条就会在「No such file or directory」上红。
      st=20261227T000003Z
      verify_make_fixture "$w/c" "$st"
      verify_run_block "$w/c" "$st" "$w/elsewhere"
      if [ "$VB_RC" -eq 0 ] && printf '%s\n' "$VB_OUT" | grep -q "hub-$st.db: OK" \
         && printf '%s\n' "$VB_OUT" | grep -q 'DW05_VERIFY_BLOCK_MARKER'; then
        ok DW05-CT-004-S07 "sha256sum -c 真的在先 cd 进备份目录之后跑：在一个无关的工作目录（$w/elsewhere）里跑完整段 rc=$VB_RC、校验打印「hub-$st.db: OK」、并走到最后一步 —— 件里记的是 basename，换目录跑不会变成「找不到文件」"
      else
        bad DW05-CT-004-S07 "sha256sum -c 没能在任意工作目录下跑通：在 $w/elsewhere 里跑整段得到 rc=$VB_RC（期望 0）、$(printf '%s\n' "$VB_OUT" | grep -q "hub-$st.db: OK" && echo 有 || echo 没有)那行「hub-$st.db: OK」—— .sha256 件里记的是 basename，在别的工作目录下跑会报「No such file or directory」，既不是通过也不是失败，照着它判会把一份好备份当成坏的。输出照录：$(printf '%s' "$VB_OUT" | tr '\n' '|')"
      fi
      # ④ integrity_check 报问题、但它**以 rc=0 把问题印成几行文字**时，必须停步。
      st=20261227T000004Z
      mkdir -p "$w/d"
      sqlite3 "$w/d/hub-$st.db" "PRAGMA page_size=4096; CREATE TABLE t(x); CREATE INDEX ix ON t(x); INSERT INTO t VALUES(1),(2),(3),(4),(5);" >/dev/null
      python3 -I - "$w/d/hub-$st.db" <<'PYCORRUPT'
import pathlib, sys
p = pathlib.Path(sys.argv[1])
b = bytearray(p.read_bytes())
ps = 4096
assert len(b) >= 3 * ps, "夹具没造够三页（%d 字节），这一条没有读数" % len(b)
b[2 * ps:3 * ps] = b"\x0a" + b"\x00" * (ps - 1)
p.write_bytes(bytes(b))
PYCORRUPT
      printf 'snapshot_file=hub-%s.db\nDW05_VERIFY_BLOCK_MARKER=reached-the-end\n' "$st" > "$w/d/hub-$st.meta"
      ( cd "$w/d" && sha256sum "hub-$st.db" > "hub-$st.db.sha256" )
      ic_rc=0
      ic_out="$(sqlite3 -readonly "$w/d/hub-$st.db" 'PRAGMA integrity_check;' 2>&1)" || ic_rc=$?
      if [ "$ic_rc" -ne 0 ] || [ "$ic_out" = ok ]; then
        bad DW05-CT-004-S07 "夹具没构造成：这一条要的是「integrity_check **rc=0** 地报出问题」，实际 rc=$ic_rc、输出「$(printf '%s' "$ic_out" | head -1)」—— 这一条没有读数"
      else
        verify_run_block "$w/d" "$st" "$w/elsewhere"
        if [ "$VB_RC" -ne 0 ] && ! printf '%s\n' "$VB_OUT" | grep -q 'DW05_VERIFY_BLOCK_MARKER'; then
          ok DW05-CT-004-S07 "integrity_check 以 rc=0 报出问题时手册那段核验也停得住：摘要对得上、而 integrity_check 印了 $(printf '%s\n' "$ic_out" | grep -c . || true) 行问题，手册那段 rc=$VB_RC 并且**没有**走到最后一步"
        else
          bad DW05-CT-004-S07 "integrity_check 以 rc=0 报出问题时手册那段核验**不停步**：rc=$VB_RC（期望非 0）、$(printf '%s\n' "$VB_OUT" | grep -q 'DW05_VERIFY_BLOCK_MARKER' && echo 还是走到了最后一步 || echo 虽然没走到最后一步) —— 光靠 \`sh -eu\` 接退出码在这一步上不成立，必须把输出接住再比「恰好是 ok」。手册段输出照录：$(printf '%s' "$VB_OUT" | tr '\n' '|')"
        fi
      fi
      rm -rf -- "$w"
    fi
  fi

  # ---- DW05-CT-005-S04 先 nginx -t 通过才 reload（判**次序**，不是判存在）
  t_line="$(printf '%s\n' "$sec_entry" | grep -n '^[^#]*nginx -t' | head -1 | cut -d: -f1)"
  r_line="$(printf '%s\n' "$sec_entry" | grep -n '^[^#]*systemctl reload nginx' | head -1 | cut -d: -f1)"
  if [ -z "$t_line" ] || [ -z "$r_line" ]; then
    bad DW05-CT-005-S04 "入口回退一节里缺 nginx -t 或 systemctl reload nginx（t=${t_line:-无} reload=${r_line:-无}）"
  elif [ "$t_line" -lt "$r_line" ]; then
    ok DW05-CT-005-S04 "入口回退里 nginx -t（第 $t_line 行）排在 systemctl reload nginx（第 $r_line 行）**之前**"
  else
    bad DW05-CT-005-S04 "入口回退里 reload 排在 nginx -t 之前（t=$t_line reload=$r_line）：顺序反了就等于没检查"
  fi
  if printf '%s\n' "$sec_entry" | grep -q 'dw05-include'; then
    ok DW05-CT-005-S04 "入口回退写明撤的是那一行 include"
  else
    bad DW05-CT-005-S04 "入口回退没写明撤哪一行 include"
  fi
  if grep -qE '(通过才|reload 失败)' "$rb"; then
    ok DW05-CT-005-S04 "手册有「通过才 reload／reload 失败即回滚」的明文"
  else
    bad DW05-CT-005-S04 "手册缺「通过才 reload／reload 失败即回滚」的明文"
  fi
}

if [ "$SELFTEST" -eq 0 ]; then
  run_checks "$RUNBOOK" "$DEPLOY_DOC" "$BACKUP"
  [ "$RC" -eq 0 ] && echo "ALL_OK check-rollback-runbook"
  exit "$RC"
fi

# ---------------------------------------------------------------- 自测
T="$(mktemp -d "${TMPDIR:-/tmp}/dw05rb.XXXXXX")"
trap 'rm -rf -- "$T"' EXIT INT TERM
fail_st=0
expect_red() {
  name="$1"; want="$2"; verdict="$3"; shift 3
  if out="$("$@" 2>&1)"; then rc=0; else rc=$?; fi
  if printf '%s\n' "$out" | grep -q "^FAIL $want $verdict" && [ "$rc" -ne 0 ] \
     && ! printf '%s\n' "$PRISTINE_OUT" | grep -q "^FAIL $want $verdict"; then
    printf '%s\n' "$out" | grep "^FAIL $want $verdict" | head -1
    echo "SELFTEST_OK mutation=$name red_on=$want effect=red rc=$rc（判词「$verdict」就在编号之后；原件上没有这一条红）"
  else
    echo "SELFTEST_FAIL mutation=$name 期望红在 $want、判词为「$verdict」且 rc 非零、而原件上没有这一条（实际 rc=$rc）：$(printf '%s' "$out" | grep '^FAIL' | tr '\n' '|')" >&2
    fail_st=1
  fi
}
expect_red_msg() {
  name="$1"; want="$2"; msg="$3"; shift 3
  if out="$("$@" 2>&1)"; then rc=0; else rc=$?; fi
  # 🔴 对照组：同一句判词在原件上必须不出现。
  if printf '%s\n' "$PRISTINE_OUT" | grep -q "^FAIL $want $msg"; then
    echo "SELFTEST_FAIL mutation=$name 原件上本来就有这一条红（/$msg/）—— 这把刀证明不了任何事" >&2
    fail_st=1
    return
  fi
  if printf '%s\n' "$out" | grep -q "^FAIL $want $msg" && [ "$rc" -ne 0 ]; then
    printf '%s\n' "$out" | grep "^FAIL $want $msg" | head -1
    echo "SELFTEST_OK mutation=$name red_on=$want effect=red rc=$rc（断言的是它自己那句判词，不是该编号下随便哪一条红）"
  else
    echo "SELFTEST_FAIL mutation=$name 期望红在 $want 且判词为「$msg」（实际 rc=$rc）：$(printf '%s' "$out" | grep '^FAIL' | tr '\n' '|')" >&2
    fail_st=1
  fi
}
RB="${DW05_RUNBOOK_DIR:-$ROOT/docs/runbooks}/DW05-ROLLBACK.md"
DD="${DW05_RUNBOOK_DIR:-$ROOT/docs/runbooks}/DW05-CONTAINER-DEPLOY.md"
BK="$ROOT/scripts/dw05/dw05-backup.sh"

# 原件跑一遍：每把刀的对照组都从这一份输出上取。
echo "== 对照组：原件（什么都没摘）=="
PRISTINE_RC=0
PRISTINE_OUT="$("$0" 2>&1)" || PRISTINE_RC=$?
if [ "$PRISTINE_RC" -eq 0 ] && printf '%s\n' "$PRISTINE_OUT" | grep -q '^ALL_OK check-rollback-runbook'; then
  echo "SELFTEST_OK control=pristine（原件 rc=$PRISTINE_RC、末行 ALL_OK）"
else
  echo "SELFTEST_FAIL control=pristine 原件自己就不绿（rc=$PRISTINE_RC）：$(printf '%s' "$PRISTINE_OUT" | grep '^FAIL' | head -3 | tr '\n' '|')" >&2
  fail_st=1
fi

echo "== 变异一：把那条 integrity_check 警告从回滚手册开头删掉 =="
awk 'NR<=30 && /integrity_check/ {next} {print}' "$RB" > "$T/m1.md"
expect_red drop-integrity-warning-from-top DW05-CT-004-S06 "回滚手册前 30 行内没有那条 integrity_check 警告" "$0" --runbook "$T/m1.md"

echo "== 变异二：把备份脚本里那段边界说明删掉 =="
cut_backup_note "$BK" "$T/m2.sh" || { echo "SELFTEST_FAIL mutation=drop-integrity-warning-from-backup-script 一行都没摘到，刀是钝的" >&2; fail_st=1; }
expect_red drop-integrity-warning-from-backup-script DW05-CT-004-S06 "备份脚本 里没有这条边界说明" "$0" --backup "$T/m2.sh"

echo "== 变异三：把数据回退那一节的停服步骤删掉 =="
grep -v 'systemctl stop dingwei-dw05-hub' "$RB" > "$T/m3.md"
expect_red drop-stop-before-data-rollback DW05-CT-004-S04 "数据回退没有停服那一步" "$0" --runbook "$T/m3.md"

echo "== 变异四：把入口回退那一节并掉 =="
sed 's|^## 三、入口回退（撤掉那一行 include）|（并进上一节）|' "$RB" > "$T/m4.md"
expect_red merge-rollback-paths DW05-CT-004-S04 "回滚手册里没有「入口回退」这一节" "$0" --runbook "$T/m4.md"

echo "== 变异五（B1）：往镜像回退那一节插一行删库 =="
awk '/^# 4\. 重启并核对/ && !done {print "sudo rm -rf /data/dingwei-dw05/db/hub.db"; done=1} {print}' "$RB" > "$T/m5.md"
expect_red image-rollback-touches-db DW05-CT-004-S04 "镜像回退那一节里出现了动库目录的命令" "$0" --runbook "$T/m5.md"

echo "== 变异六（B2）：把 nginx -t 与 reload 两行互换 =="
python3 - "$RB" "$T/m6.md" <<'PY'
import sys
src, dst = sys.argv[1], sys.argv[2]
lines = open(src, encoding='utf-8').read().split('\n')
ti = next(i for i, l in enumerate(lines) if l.strip() == 'sudo nginx -t')
ri = next(i for i, l in enumerate(lines) if l.strip() == 'sudo systemctl reload nginx')
lines[ti], lines[ri] = lines[ri], lines[ti]
open(dst, 'w', encoding='utf-8').write('\n'.join(lines))
PY
expect_red reload-before-nginx-t DW05-CT-005-S04 "入口回退里 reload 排在 nginx -t 之前" "$0" --runbook "$T/m6.md"

echo "== 变异七（D3）：把只读核对那两段的 -readonly 去掉 =="
sed 's|sqlite3 -readonly /data/dingwei-dw05/backup|sqlite3 /data/dingwei-dw05/backup|g' "$RB" > "$T/m7.md"
expect_red drop-readonly DW05-CT-004-S07 "数据回退里有读备份件的 sqlite3 没带 -readonly" "$0" --runbook "$T/m7.md"

echo "== 变异八（D3）：把 format('%Q'/'%w') 换回裸拼表名 =="
python3 - "$RB" "$T/m8.md" <<'PY'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
t = t.replace("""format('SELECT %Q || ''='' || count(*) FROM \\"%w\\";', name, name)""",
              """'SELECT ''' || name || '='' || count(*) FROM \\"' || name || '\\";'""")
open(dst, 'w', encoding='utf-8').write(t)
PY
expect_red naked-identifier-concat DW05-CT-004-S07 "逐表行数没有用 format('%Q'/'%w') 引用" "$0" --runbook "$T/m8.md"

echo "== 变异九（D5）：把现库拷贝落点改回 drill/quarantine =="
sed 's|backup/quarantine|backup/drill/quarantine|g' "$RB" > "$T/m9.md"
expect_red quarantine-in-drill DW05-CT-004-S04 "数据回退的现库落点不是 backup/quarantine" "$0" --runbook "$T/m9.md"

echo "== 变异十（D5）：quarantine 目录改回 mkdir -p（不给 mode）=="
sed 's|install -d -m 0700 -o dingwei-dw05 -g dingwei-dw05 /data/dingwei-dw05/backup/quarantine|mkdir -p /data/dingwei-dw05/backup/quarantine|' "$RB" > "$T/m10.md"
expect_red quarantine-umask-mode DW05-CT-004-S04 "quarantine 目录没有显式给 mode" "$0" --runbook "$T/m10.md"

echo "== 变异十一：表数不排除 sqlite_ 系统表 =="
sed "s|AND lower(name) NOT GLOB 'sqlite_\*'||g" "$RB" > "$T/m11.md"
echo "（摘掉的处数：$(diff "$RB" "$T/m11.md" | grep -c "^< .*NOT GLOB" || true)）"
expect_red_msg system-tables-counted DW05-CT-004-S07 "表数没排除 sqlite_ 系统表" "$0" --runbook "$T/m11.md"

echo "== 变异十二：把排除系统表的写法换回 LIKE 'sqlite_%'（下划线当通配）=="
sed "s|AND lower(name) NOT GLOB 'sqlite_\*'|AND name NOT LIKE 'sqlite_%'|g" "$RB" > "$T/m12.md"
echo "（换掉的处数：$(diff "$RB" "$T/m12.md" | grep -c "^< .*NOT GLOB" || true)）"
expect_red_msg system-table-filter-uses-like DW05-CT-004-S07 "表数仍用" "$0" --runbook "$T/m12.md"

echo "== 变异十三：把 \`[ -s ]\` 那三行删掉、只留后面那句 \`ls -l\` =="
python3 - "$RB" "$T/m13.md" <<'PY13'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
a = ('for f in "$D/hub-$STAMP.db" "$D/hub-$STAMP.db.sha256" "$D/hub-$STAMP.meta"; do\n'
     '  [ -s "$f" ] || { echo "三件套缺这一件、或者它是 0 字节：$f —— 停步，不要往下做第 3 步" >&2; exit 1; }\n'
     'done\n')
assert t.count(a) == 1, '锚点没匹到（%d 处），这一刀没有读数' % t.count(a)
open(dst, 'w', encoding='utf-8').write(t.replace(a, ''))
PY13
echo "（摘掉之后那一节里还剩几行 ls -l：$(section "$T/m13.md" '二、数据回退' | grep -c '^ls -l' || true)）"
expect_red_msg no-triple-existence-check DW05-CT-004-S07 "恢复前那道三件套闸\*\*拦不住\*\*" "$0" --runbook "$T/m13.md"

echo "== 变异十四：\`sh -eu\` 改回 \`sh\`，并在本节塞一句**无关的** \`set -e\` =="
sed -e "s|^sudo -u dingwei-dw05 sh -eu <<'VERIFY_SNAPSHOT'|sudo -u dingwei-dw05 sh <<'VERIFY_SNAPSHOT'|" \
    -e "s|^ls -l /data/dingwei-dw05/backup/daily/|ls -l /data/dingwei-dw05/backup/daily/\n# 下面这句 set -e 与那一段核验无关（它在子壳外面），只是为了让按字样判的判据被它满足\nset -e|" \
    "$RB" > "$T/m14.md"
echo "（改掉的处数：$(diff "$RB" "$T/m14.md" | grep -c '^< .*sh -eu' || true)；塞进去的 set -e 行数：$(grep -c '^set -e' "$T/m14.md" || true)）"
expect_red_msg verify-block-not-fail-fast DW05-CT-004-S07 "备份核验那一段\*\*不会停步\*\*" "$0" --runbook "$T/m14.md"

echo "== 变异十五：把 sha256sum -c 之前那条 cd 删掉 =="
grep -v '^cd "\$D"' "$RB" > "$T/m15.md"
echo "（摘掉的行数：$(( $(grep -c . "$RB") - $(grep -c . "$T/m15.md") ))）"
expect_red_msg sha256-c-without-cd DW05-CT-004-S07 "sha256sum -c 没能在任意工作目录下跑通" "$0" --runbook "$T/m15.md"

echo "== 变异十六：把那条 \`cd \"\$D\"\` **挪到** sha256sum -c 之后 =="
python3 - "$RB" "$T/m16.md" <<'PY16'
import sys
src, dst = sys.argv[1], sys.argv[2]
lines = open(src, encoding='utf-8').read().split('\n')
ci = [i for i, l in enumerate(lines) if l.startswith('cd "$D"')]
si = [i for i, l in enumerate(lines) if l.strip() == 'sha256sum -c "hub-$STAMP.db.sha256"']
assert len(ci) == 1 and len(si) == 1, '锚点没匹到（cd %d 处、-c %d 处），这一刀没有读数' % (len(ci), len(si))
lines[ci[0]], lines[si[0]] = lines[si[0]], lines[ci[0]]
open(dst, 'w', encoding='utf-8').write('\n'.join(lines))
PY16
echo "（互换之后那一节里 cd 与 -c 的先后：$(section "$T/m16.md" '二、数据回退' | grep -nE '^(cd "\$D"|sha256sum -c)' | tr '\n' ' ')）"
expect_red_msg cd-after-sha256-c DW05-CT-004-S07 "sha256sum -c 没能在任意工作目录下跑通" "$0" --runbook "$T/m16.md"

echo "== 变异十七：把手册那个 for 循环改成**只核 .meta** =="
python3 -I - "$RB" "$T/m17.md" <<'PY17'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding="utf-8").read()
a = 'for f in "$D/hub-$STAMP.db" "$D/hub-$STAMP.db.sha256" "$D/hub-$STAMP.meta"; do'
b = 'for f in "$D/hub-$STAMP.meta"; do'
assert t.count(a) == 1, "锚点没匹到（%d 处），这一刀没有读数" % t.count(a)
open(dst, "w", encoding="utf-8").write(t.replace(a, b))
PY17
echo "（改后那一行：$(grep -n '^for f in "\$D/hub-\$STAMP' "$T/m17.md" | head -1)）"
expect_red_msg triple-check-only-meta DW05-CT-004-S07 "恢复前那道三件套闸\*\*拦不住\*\*这几件" "$0" --runbook "$T/m17.md"

echo "== 变异十八：把 integrity_check 那条「输出恰好是 ok」删掉 =="
python3 -I - "$RB" "$T/m18.md" <<'PY18'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding="utf-8").read()
a = ('INTEG="$(sqlite3 -readonly "$D/hub-$STAMP.db" \'PRAGMA integrity_check;\')"\n'
     '[ "$INTEG" = ok ] || { echo "integrity_check 不是 ok（注意：它会 rc=0 地把问题印成几行文字）'
     '：$INTEG —— 停步，不要往下做第 3 步" >&2; exit 1; }\n')
b = "sqlite3 -readonly \"$D/hub-$STAMP.db\" 'PRAGMA integrity_check;'\n"
assert t.count(a) == 1, "锚点没匹到（%d 处），这一刀没有读数" % t.count(a)
open(dst, "w", encoding="utf-8").write(t.replace(a, b))
PY18
echo "（改后还剩几处那条判等：$(grep -c '\[ "\$INTEG" = ok \]' "$T/m18.md" || true)）"
expect_red_msg integrity-gate-removed DW05-CT-004-S07 "integrity_check 以 rc=0 报出问题时手册那段核验\*\*不停步\*\*" "$0" --runbook "$T/m18.md"

echo "== 正例 =="
"$0"
exit "$fail_st"
