#!/bin/sh
# 0.5 Hub 的在线备份（DW05-CT-004-S01、S02）。在宿主上跑，不进容器。
#
# 🔴 本脚本不对「这份备份好不好」下结论。它只做三件事：产出三件套、把失败点与残骸说出来、
#    退出码照实反映跑到哪一步。好不好由 deploy/dw05/checks/check-backup-snapshot.py 判。
#
# >>> 恢复边界。本块由 check-rollback-runbook.sh 的变异整块摘掉，标记勿删。
# 🔴 恢复时别拿 integrity_check 单独当判据：它读到 ok 只是必要条件，不等于备份能用（DW05-CT-004-S06）。
#    直接拷活动库得到的件可以一张表都没有，integrity_check 照样是 ok。全不全要比表数、行数与逐行摘要。
# <<< 恢复边界
#
# 🔴 **绝不 cp 活动库。** WAL 模式下，已提交但尚未 checkpoint 的事务在 -wal 里，
#    单拷 hub.db 拿到的是一个**缺最近提交**的库；连 -wal 一起拷又可能拷到
#    撕裂的中间态（两个文件不是同一瞬间读的）。唯一正确的做法是走 SQLite 的
#    在线备份接口（sqlite3 的 `.backup` 命令即该接口的 CLI 形态），
#    它在备份期间与写入方协调，产出的是一个一致快照。
#    这条不是风格偏好：scripts/dw05/dw05-restore-drill.sh --mutation=cp-live-db
#    会在有活动写入方的情况下用 cp 做一次，演练**必定转红**，红在 DW05-CT-004-S01 上。
#
# 产出（落 /data/dingwei-dw05/backup/daily，不落 /）：
#   hub-<UTC时间戳>.db        0600  在线备份快照
#   hub-<UTC时间戳>.db.sha256 0600  快照的 sha256（**由 sha256sum 自己写**，本脚本不切字段、不判格式）
#   hub-<UTC时间戳>.meta      0600  只记**不需要判断就能写下的事实**：时间、来源路径、件名、尺寸
#
# 🔴 退出码分档（**说的是「跑到哪一步」，不是「这份备份好不好」**）：
#      0   三件套都产出了。**不表示它能用** —— 由 check-backup-snapshot.py 判。
#      2   用法／环境：参数不认、--retain 不是非负整数、宿主缺 sqlite3、备份目录不在
#      3   源库**不存在**（上级目录都穿得过去）
#      4   源库**读不到**（权限不足，或上级目录穿不过去）—— 与「不存在」分开报
#      5   源库是 **0 字节**（`[ -s ]` 文件测试，不经任何取数）
#      7   残骸清理不成（rm 之后半成品还在），而本来要以 0 退出
#      10  在线备份接口（`.backup`）那一步没跑成
#      11  给快照件定权限那一步没跑成
#      12  算摘要那一步没跑成
#      13  写 meta 或给它定权限那一步没跑成
#      14  取不到 UTC 时间戳（`date` 没输出）—— 不许拿空戳拼出 `hub-.db` 那种件名
#      128+n  收到可捕获信号（INT 130／TERM 143／HUP 129／QUIT 131／PIPE 141／ALRM 142／USR1 138／USR2 140）
#    🔴 **3／4／5 这三档是文件测试，不是判定**：`[ -e ]`／`[ -f ]`／`( : < f )`／`[ -s ]`，
#       一个数都不取。它们属于「把失败点照实说出来」，不属于「替自己说好话」。
#    🔴 **「源库一张业务表都没有」这一档（旧 rc=6）已经移走**：它要数表，所以不在本脚本里判。
#       新机首建库那一刻的零表库照样会被备出来，**由校验器判红**，本脚本不替它说话、也不替它背书。
set -eu

CDPATH=''

DB=/data/dingwei-dw05/db/hub.db
OUTDIR=/data/dingwei-dw05/backup/daily
RETAIN=14
LABEL=""

while [ "$#" -gt 0 ]; do
  case "$1" in
    --db) DB="$2"; shift 2 ;;
    --out) OUTDIR="$2"; shift 2 ;;
    --retain) RETAIN="$2"; shift 2 ;;
    --label) LABEL="$2"; shift 2 ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

case "$RETAIN" in
  ''|*[!0-9]*)
    echo "FAIL DW05-CT-004-S02 --retain 必须是非负整数（十进制，不带单位），实际给的是「$RETAIN」—— 取值没立住就不往下跑，不把保留期清理静默跳过" >&2
    exit 2 ;;
esac

command -v sqlite3 >/dev/null 2>&1 || { echo "FAIL DW05-CT-004-S01 宿主缺 sqlite3，无法走在线备份接口" >&2; exit 2; }

# >>> 源库输入闸（DW05-CT-004-S01）。本块由 check-backup-units.sh 的变异「摘掉源库输入闸」整块摘掉，标记勿删。
# 🔴 这一整块**只用文件测试**：`[ -e ]`／`[ -f ]`／`( : < f )`／`[ -s ]`，一个数都不取、一条结论都不下。
#    它回答的是「这次压根不该开跑」，不是「这份备份好不好」。
src_unseeable() {   # 打印挡住的那一层；回 1 表示上级目录都穿得过去（即路径确实不存在）
  d="$(dirname "$1")"
  while [ -n "$d" ] && [ "$d" != "/" ] && [ "$d" != "." ]; do
    if [ -e "$d" ] && [ ! -x "$d" ]; then printf '%s' "$d"; return 0; fi
    d="$(dirname "$d")"
  done
  return 1
}
if [ ! -e "$DB" ]; then
  if src_blocker="$(src_unseeable "$DB")"; then
    echo "FAIL DW05-CT-004-S01 源库**读不到**（注意：不是「不存在」）：$DB 的上级目录 $src_blocker 当前用户 $(id -un) 穿不过去，看不见里面有没有库。请以能读该库的身份重跑，再据结果下结论" >&2
    exit 4
  fi
  echo "FAIL DW05-CT-004-S01 源库不存在：$DB" >&2
  exit 3
fi
if [ ! -f "$DB" ]; then
  echo "FAIL DW05-CT-004-S01 源库不是常规文件：$DB（type=$(stat -c '%F' "$DB" 2>/dev/null || echo 未知)）" >&2
  exit 3
fi
if ! ( : < "$DB" ) 2>/dev/null; then
  echo "FAIL DW05-CT-004-S01 源库**读不到**（权限不足，不是「不存在」也不是「损坏」）：$DB mode=0$(stat -c '%a' "$DB" 2>/dev/null || echo '???') owner=$(stat -c '%U:%G' "$DB" 2>/dev/null || echo '?:?')，当前用户 $(id -un) 打不开它" >&2
  exit 4
fi
if [ ! -s "$DB" ]; then
  echo "FAIL DW05-CT-004-S01 源库是 0 字节的空文件：$DB —— 不备份、不产快照。实测过：对 0 字节源库走 .backup 会 rc=0 地产出一个 4096 字节、一张表都没有的快照；本脚本不判快照好不好，所以这一档在**开跑之前**用文件测试挡掉" >&2
  exit 5
fi
# <<< 源库输入闸

[ -d "$OUTDIR" ] || { echo "FAIL DW05-CT-004-S02 备份目录不存在：$OUTDIR（按 deploy/dw05/host-layout.tsv 建）" >&2; exit 2; }

umask 0077
STAMP="$(date -u +%Y%m%dT%H%M%SZ)" || STAMP=""
if [ -z "$STAMP" ]; then
  echo "FAIL DW05-CT-004-S02 取不到 UTC 时间戳（date -u +%Y%m%dT%H%M%SZ 没有输出）—— 不拿空戳去拼件名（那会产出 hub-.db 这种会被下次覆盖的件）" >&2
  exit 14
fi
[ -z "$LABEL" ] || STAMP="${STAMP}-${LABEL}"
SNAP="$OUTDIR/hub-$STAMP.db"
SNAP_BASE="hub-$STAMP.db"
META="$OUTDIR/hub-$STAMP.meta"

DONE=0
CLEANUP_FAILED=0
# >>> 残骸列件。本块由 check-backup-units.sh 的变异「残骸列件换回旧写法」整块换回旧写法，标记勿删。
# 回 0＝列成了（stdout 是还在的那几件，空串表示一件都不剩）；回 1＝没列成（stdout 是原因）。
# 不用 ls：它对「不存在的参数」也回非零，退出码分不出「没有」与「列不出来」。
leftover_list() {
  if [ ! -d "$OUTDIR" ]; then
    printf '%s' "备份目录此刻不是一个目录（$OUTDIR），列不出还剩哪几件"
    return 1
  fi
  if [ ! -r "$OUTDIR" ] || [ ! -x "$OUTDIR" ]; then
    printf '%s' "备份目录此刻列不出来：$OUTDIR mode=0$(stat -c '%a' "$OUTDIR" 2>/dev/null || echo '???') owner=$(stat -c '%U:%G' "$OUTDIR" 2>/dev/null || echo '?:?')，当前用户 $(id -un) 读不到或穿不过去 —— 「列不出来」不等于「一件都不剩」"
    return 1
  fi
  _ll=""
  for _lf in "$SNAP" "$SNAP-wal" "$SNAP-shm" "$SNAP.sha256" "$META"; do
    if [ -e "$_lf" ]; then
      _ll="$_ll$_lf "
    fi
  done
  printf '%s' "$_ll"
}
cleanup_partial() {
  [ "$DONE" -eq 1 ] && return 0
  rm -f -- "$SNAP" "$SNAP-wal" "$SNAP-shm" "$SNAP.sha256" "$META" 2>/dev/null || true
  # 🔴 「清掉了」要自己核一遍，不靠 rm 的沉默推断（rm -f 对删不动的文件也可能回 0 之外的码，
  #    而这里刻意吞掉了它的码）。清不干净即判红并点名，不许带着残骸静悄悄地退。
  if _left="$(leftover_list)"; then
    if [ -n "$_left" ]; then
      # 这一条只报一次：信号那一支清一遍、EXIT 再清一遍，同一句话印两遍只会让人以为有两处残骸。
      [ "$CLEANUP_FAILED" -eq 1 ] || \
        echo "FAIL DW05-CT-004-S02 残骸**没清干净**：rm 之后这些还在 —— $_left。备份目录里留着半成品会被后来的人读成「这里有一份备份」，而 check-host-layout.sh 的「备份目录里的文件全是 0600」只判权限、不判内容，读不出这是半成品" >&2
      CLEANUP_FAILED=1
    fi
  else
    # 🔴 列不出来 ≠ 一件都不剩。这里**不许**接着说「已全部清掉」。
    [ "$CLEANUP_FAILED" -eq 1 ] || \
      echo "FAIL DW05-CT-004-S02 残骸**没列成**（注意：不是「已全部清掉」，也不是「落地 0 件」）：$_left。这一步以「列出来是 0 件」为通过条件，列不成就一概不作数 —— 请以读得到该目录的身份去看还剩哪几件，不要照着「没留痕迹」处置" >&2
    CLEANUP_FAILED=1
  fi
}
# <<< 残骸列件
# 信号处理器必须自己退出：POSIX sh 的 trap 处理函数返回之后，脚本会接着往下跑。
on_signal() {
  _sig="$1"
  trap '' INT TERM HUP QUIT PIPE ALRM USR1 USR2   # 清理期间再来一发不重入
  if [ "$DONE" -eq 1 ]; then
    echo "FAIL DW05-CT-004-S02 收到 SIG$_sig：三件套此刻已经都落地了，所以**不删**；但本次是被信号打断的，不以 0 退出 —— 这份备份好不好仍要由 check-backup-snapshot.py 判，本脚本从不替它背书" >&2
  else
    cleanup_partial
    if [ "$CLEANUP_FAILED" -eq 1 ]; then
      echo "FAIL DW05-CT-004-S02 收到 SIG$_sig：备份未完成，且半成品没清干净（见上一条）" >&2
    else
      echo "FAIL DW05-CT-004-S01 收到 SIG$_sig：备份**未完成**，半成品已全部清掉（本次落地 0 件），不在备份台账上留任何痕迹" >&2
    fi
  fi
  case "$_sig" in
    INT)  exit 130 ;;
    HUP)  exit 129 ;;
    QUIT) exit 131 ;;
    USR1) exit 138 ;;
    USR2) exit 140 ;;
    PIPE) exit 141 ;;
    ALRM) exit 142 ;;
    *)    exit 143 ;;
  esac
}
on_exit() {
  _st=$?
  cleanup_partial
  # 清理不成却本来要以 0 退出：翻成 7，不许 rc0 带着残骸退出。
  if [ "$CLEANUP_FAILED" -eq 1 ] && [ "$_st" -eq 0 ]; then
    exit 7
  fi
}
trap on_exit EXIT
# >>> 信号登记。本块由 check-backup-units.sh 的变异「只 trap INT／TERM」整块换回旧写法，标记勿删。
trap 'on_signal INT' INT
trap 'on_signal TERM' TERM
trap 'on_signal HUP' HUP
trap 'on_signal QUIT' QUIT
trap 'on_signal PIPE' PIPE
trap 'on_signal ALRM' ALRM
trap 'on_signal USR1' USR1
trap 'on_signal USR2' USR2
# <<< 信号登记

# 🔴 在线备份接口。注意这里是 `.backup`，不是 cp/install/rsync。
BACKUP_RC=0
BACKUP_OUT="$(sqlite3 "$DB" ".backup '$SNAP'" 2>&1)" || BACKUP_RC=$?
if [ "$BACKUP_RC" -ne 0 ]; then
  echo "FAIL DW05-CT-004-S01 在线备份接口（.backup）那一步没跑成：sqlite3 rc=$BACKUP_RC，原文 $(printf '%s' "$BACKUP_OUT" | tr '\n' '|')（源库 $DB → $SNAP）" >&2
  exit 10
fi
chmod 0600 "$SNAP" || { echo "FAIL DW05-CT-004-S02 给快照件定权限那一步没跑成：chmod 0600 $SNAP" >&2; exit 11; }

SHA_RC=0
SHA_ERR="$( (cd "$OUTDIR" && sha256sum "$SNAP_BASE" > "$SNAP_BASE.sha256") 2>&1 )" || SHA_RC=$?
if [ "$SHA_RC" -ne 0 ]; then
  echo "FAIL DW05-CT-004-S02 算摘要那一步没跑成（sha256sum rc=$SHA_RC）：$(printf '%s' "$SHA_ERR" | tr '\n' '|')（$SNAP）—— 没有摘要就没有可比对的异地副本判据，不以 0 退出" >&2
  exit 12
fi
chmod 0600 "$SNAP.sha256" || { echo "FAIL DW05-CT-004-S02 给 .sha256 件定权限那一步没跑成：$SNAP.sha256" >&2; exit 12; }

META_RC=0
{
  SRC_SIZE="$(wc -c < "$DB")" || META_RC=1
  SNAP_SIZE="$(wc -c < "$SNAP")" || META_RC=1
} 2>/dev/null
if [ "$META_RC" -ne 0 ]; then
  echo "FAIL DW05-CT-004-S02 量件的字节数那一步没跑成（wc -c）—— 不往 meta 里写一个猜的尺寸" >&2
  exit 13
fi
{
  echo "backup_utc=$STAMP"
  echo "source_db=$DB"
  echo "source_bytes=$SRC_SIZE"
  echo "snapshot=$SNAP"
  echo "snapshot_file=$SNAP_BASE"
  echo "snapshot_bytes=$SNAP_SIZE"
  echo "sha256_file=$SNAP_BASE.sha256"
  echo "method=sqlite3 .backup (online backup API)"
  echo "verdict_by=deploy/dw05/checks/check-backup-snapshot.py"
  echo "verdict_note=本件只记事实，不含任何由备份脚本算出来的结论；这份备份好不好由上面那个校验器判"
} > "$META" || { echo "FAIL DW05-CT-004-S02 写 meta 那一步没跑成：$META" >&2; exit 13; }
chmod 0600 "$META" || { echo "FAIL DW05-CT-004-S02 给 meta 定权限那一步没跑成：$META" >&2; exit 13; }

# 三件套都落地了：撤掉残骸清理。
# 🔴 这里**不印 OK、不印 ALL_OK、不说「自证通过」**。只把产出了哪几件说出来，
#    外加一句「本脚本没有判定」——谁要结论，去跑校验器。
DONE=1
echo "produced_db=$SNAP"
echo "produced_sha256=$SNAP.sha256"
echo "produced_meta=$META"
echo "verdict=not-judged-by-this-script"
echo "verdict_how=deploy/dw05/checks/check-backup-snapshot.py --snapshot $SNAP --meta $META --sha256 $SNAP.sha256"
cat "$META"

# 保留期：只删本目录下自己产的三件套，不碰别的。
# 🔴 挪在产出之后：保留期清理属于善后，不该掺进「这次跑到哪一步」。
#    三条 find 的码不再折叠成 `|| true` 的沉默 —— 失败时点名报一行 WARN 并带上 rc。
#    刻意**不**因此翻红：本次三件套已经落地了（好不好另判），把它报成失败会在台账上多一条假的失败；
#    但旧件没删干净会让 $OUTDIR 一直长大，所以这一行必须留痕，由巡检去看。
if [ "$RETAIN" -gt 0 ]; then
  RET_RC=0
  find "$OUTDIR" -maxdepth 1 -type f -name 'hub-*.db' -mtime "+$RETAIN" -print -delete || RET_RC=$?
  find "$OUTDIR" -maxdepth 1 -type f -name 'hub-*.db.sha256' -mtime "+$RETAIN" -delete || RET_RC=$?
  find "$OUTDIR" -maxdepth 1 -type f -name 'hub-*.meta' -mtime "+$RETAIN" -delete || RET_RC=$?
  if [ "$RET_RC" -ne 0 ]; then
    echo "WARN DW05-CT-004-S02 保留期清理有失败（find rc=$RET_RC，retain=$RETAIN 天）：本次三件套已经落地（好不好由校验器判），所以不翻红；但旧件可能没删干净，$OUTDIR 会一直长大 —— 这一行刻意不折叠成静默的 || true" >&2
  fi
fi
