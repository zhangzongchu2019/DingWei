#!/bin/sh
# 0.5 Hub 的恢复演练（DW05-CT-004-S03、S05）。
#
# 🔴 为什么要有这个脚本：一次没被还原过的备份等于没有备份。本脚本把「造库→写入→备份→损坏→恢复→核对」
#    整段跑成一条命令，任何一步不符即非零退出，并把红点落在对应判据编号上。
#
# 用法：
#   scripts/dw05/dw05-restore-drill.sh [--workdir DIR] [--rows N] [--keep]
#   scripts/dw05/dw05-restore-drill.sh --mutation=cp-live-db      变异一：用 cp 拷活动库
#   scripts/dw05/dw05-restore-drill.sh --mutation=existence-only  变异二：校验退化成「文件存在即通过」
#
# 两条变异都**必须**转红，且红在各自的判据上：
#   cp-live-db      → FAIL DW05-CT-004-S01（备份必须走在线接口）
#   existence-only  → FAIL DW05-CT-004-S05（只核对备份文件存在不算通过）
set -eu

WORKDIR=/data/dingwei-dw05/backup/drill
ROWS=50
EXTRA=10
MUTATION=none
KEEP=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --workdir) WORKDIR="$2"; shift 2 ;;
    --rows) ROWS="$2"; shift 2 ;;
    --keep) KEEP=1; shift ;;
    --mutation=*) MUTATION="${1#--mutation=}"; shift ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done
case "$MUTATION" in
  none|cp-live-db|existence-only) : ;;
  *) echo "未知变异：$MUTATION" >&2; exit 2 ;;
esac

command -v sqlite3 >/dev/null 2>&1 || { echo "FAIL DW05-CT-004-S03 缺 sqlite3，演练跑不了" >&2; exit 2; }
SELF_DIR="$(cd "$(dirname "$0")" && pwd)"

umask 0077
mkdir -p "$WORKDIR"
RUN="$(mktemp -d "$WORKDIR/run.XXXXXX")"
LIVE="$RUN/live"
SNAPDIR="$RUN/backup"
QUAR="$RUN/quarantine"
mkdir -m 0700 -p "$LIVE" "$SNAPDIR" "$QUAR"
DB="$LIVE/hub.db"
FIFO="$RUN/writer.fifo"
WLOG="$RUN/writer.log"

fail() {
  echo "FAIL $1 $2" >&2
  echo "DW05_RESTORE_DRILL_RED assertion=$1 mutation=$MUTATION workdir=$RUN"
  exit 1
}

cleanup() {
  [ -z "${WRITER_PID:-}" ] || kill "$WRITER_PID" 2>/dev/null || true
  [ "$KEEP" -eq 1 ] || rm -rf -- "$RUN"
}
trap cleanup EXIT INT TERM

# ---------------------------------------------------------------- 1. 造库
# 写入方是一条**保持打开**的连接：最后一条连接关闭时 SQLite 会做一次 checkpoint，
# 把 WAL 并回主库——那正好会把「cp 只拷主库」这条变异掩盖掉。演练要的是真实形态：
# 活动库 + 已提交但未 checkpoint 的事务。
mkfifo "$FIFO"
sqlite3 "$DB" < "$FIFO" > "$WLOG" 2>&1 &
WRITER_PID=$!
exec 3> "$FIFO"

send() { printf '%s\n' "$1" >&3; }
sync_writer() {
  send "SELECT 'SYNCMARK-$1';"
  i=0
  while [ "$i" -lt 200 ]; do
    if grep -q "SYNCMARK-$1" "$WLOG" 2>/dev/null; then return 0; fi
    i=$((i + 1))
    sleep 0.05
  done
  fail DW05-CT-004-S03 "写入方在 10 秒内没有回应 SYNCMARK-$1；演练前提不成立"
}

send "PRAGMA journal_mode=WAL;"
send "PRAGMA wal_autocheckpoint=0;"
send "CREATE TABLE msg(id INTEGER PRIMARY KEY, body TEXT NOT NULL);"
send "INSERT INTO msg(id, body) WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM s WHERE i < $ROWS) SELECT i, 'row-' || i FROM s;"
sync_writer 1

JMODE="$(sqlite3 "$DB" 'PRAGMA journal_mode;')"
[ "$JMODE" = wal ] || fail DW05-CT-004-S03 "演练库不是 WAL 模式（读到 $JMODE），测不出 WAL 下的备份语义"
WAL_BYTES_BEFORE=0
[ ! -f "$DB-wal" ] || WAL_BYTES_BEFORE="$(wc -c < "$DB-wal")"
echo "drill_rows_committed=$ROWS"
echo "drill_journal_mode=$JMODE"
echo "drill_wal_bytes_before_backup=$WAL_BYTES_BEFORE"

# 🔴 两个读数函数都把「表都不在」当成一个**读数**而不是一次脚本崩溃：
#    cp 活动库这条变异产出的恰好是一个连 CREATE TABLE 都还在 WAL 里的空库，
#    此时 sqlite3 报 no such table。若让它直接把脚本带崩，红点就落在
#    一行 sqlite 报错上，而不是落在 DW05-CT-004-S01 那一句判据上。
digest_of() {
  sqlite3 "$1" "SELECT id || '|' || body FROM msg ORDER BY id;" 2>/dev/null | sha256sum | cut -d' ' -f1
}
count_of() { sqlite3 "$1" 'SELECT count(*) FROM msg;' 2>/dev/null || echo NO-TABLE; }

PRE_DIGEST="$(digest_of "$DB")"
PRE_COUNT="$(count_of "$DB")"
[ "$PRE_COUNT" = "$ROWS" ] || fail DW05-CT-004-S03 "备份前行数 $PRE_COUNT 不等于写入的 $ROWS"
echo "drill_pre_backup_count=$PRE_COUNT"
echo "drill_pre_backup_digest=$PRE_DIGEST"

# ---------------------------------------------------------------- 2. 备份
if [ "$MUTATION" = cp-live-db ]; then
  # 🔴 变异一：拿 cp 拷活动库的主文件。活动写入方还开着、WAL 未 checkpoint，
  #    所以这份拷贝缺最近提交 —— 正是「不许直接 cp 活动库」要拦的那件事。
  SNAP="$SNAPDIR/hub-mutation-cp.db"
  cp "$DB" "$SNAP"
  chmod 0600 "$SNAP"
  echo "drill_backup_method=cp(live main db only) MUTATION"
else
  SNAP_BEFORE="$(ls "$SNAPDIR" 2>/dev/null | wc -l)"
  "$SELF_DIR/dw05-backup.sh" --db "$DB" --out "$SNAPDIR" --retain 0 --label drill > "$RUN/backup.log" 2>&1 \
    || { cat "$RUN/backup.log" >&2; fail DW05-CT-004-S01 "在线备份脚本非零退出"; }
  SNAP="$(ls -1 "$SNAPDIR"/hub-*.db | tail -1)"
  echo "drill_backup_method=sqlite3 .backup (online backup API)"
  echo "drill_backup_files_added=$(( $(ls "$SNAPDIR" | wc -l) - SNAP_BEFORE ))"
fi
SNAP_MODE="$(stat -c '%a' "$SNAP")"
[ "$SNAP_MODE" = 600 ] || fail DW05-CT-004-S02 "备份件权限是 0$SNAP_MODE，要求 0600（不依赖 umask）"
echo "drill_snapshot=$SNAP"
echo "drill_snapshot_mode=0$SNAP_MODE"
echo "drill_snapshot_bytes=$(wc -c < "$SNAP")"
echo "drill_snapshot_sha256=$(sha256sum "$SNAP" | cut -d' ' -f1)"

# 备份之后再写入一批：这批**不在**快照里，恢复之后它们必须缺席。
# 这是恢复点语义，要在读数里写明是「已知的丢失窗口」，不是 bug。
send "INSERT INTO msg(id, body) WITH RECURSIVE s(i) AS (SELECT $((ROWS + 1)) UNION ALL SELECT i+1 FROM s WHERE i < $((ROWS + EXTRA))) SELECT i, 'post-' || i FROM s;"
sync_writer 2
echo "drill_rows_after_backup=$(count_of "$DB")"

# 写入方退场：这一刻起主库才允许被当成静止文件处理。
exec 3>&-
wait "$WRITER_PID" 2>/dev/null || true
WRITER_PID=""

# ---------------------------------------------------------------- 3. 损坏
dd if=/dev/urandom of="$DB" bs=1 seek=24 count=200 conv=notrunc status=none
rm -f "$DB-wal" "$DB-shm"
CORRUPT_READ="$(sqlite3 "$DB" 'PRAGMA integrity_check;' 2>&1 | head -1 || true)"
[ "$CORRUPT_READ" != "ok" ] || fail DW05-CT-004-S03 "人为损坏之后 integrity_check 仍读到 ok，损坏这一步没生效"
echo "drill_corrupted_integrity_check=$CORRUPT_READ"

# ------------------------------------------------- 4. 校验备份（恢复之前）
if [ "$MUTATION" = existence-only ]; then
  # 🔴 变异二：把备份件也损坏掉，然后用「文件存在即通过」这种退化校验去验它。
  #    退化校验会放行，这正是要证明的事：只核对存在不算通过。
  dd if=/dev/urandom of="$SNAP" bs=1 seek=24 count=200 conv=notrunc status=none
  if [ -s "$SNAP" ]; then
    echo "drill_verify_mode=existence-only RESULT=pass（退化校验放行了一份已损坏的备份）"
  fi
  STRICT="$(sqlite3 "$SNAP" 'PRAGMA integrity_check;' 2>&1 | head -1 || true)"
  echo "drill_verify_mode=strict RESULT=$STRICT"
  fail DW05-CT-004-S05 "退化成「备份文件存在即通过」时，一份已损坏的备份被放行（严格校验读数：$STRICT）"
fi

SNAP_INTEG="$(sqlite3 "$SNAP" 'PRAGMA integrity_check;' 2>&1 | head -1 || true)"
[ "$SNAP_INTEG" = ok ] || fail DW05-CT-004-S02 "备份件 integrity_check=$SNAP_INTEG，不可用于恢复"
echo "drill_snapshot_integrity_check=$SNAP_INTEG"

mv "$DB" "$QUAR/hub.db.corrupt"
rm -f "$DB-wal" "$DB-shm"
cp "$SNAP" "$DB"            # 这一次 cp 的是静止的备份件，不是活动库 —— 合法
chmod 0600 "$DB"
RESTORED_INTEG="$(sqlite3 "$DB" 'PRAGMA integrity_check;' 2>&1 | head -1 || true)"
[ "$RESTORED_INTEG" = ok ] || fail DW05-CT-004-S03 "恢复后 integrity_check=$RESTORED_INTEG"

# ---------------------------------------------------------------- 6. 核对
POST_COUNT="$(count_of "$DB")"
POST_DIGEST="$(digest_of "$DB")"
echo "drill_restored_count=$POST_COUNT"
echo "drill_restored_digest=$POST_DIGEST"
echo "drill_restored_integrity_check=$RESTORED_INTEG"
echo "drill_restored_mode=0$(stat -c '%a' "$DB")"

[ "$POST_COUNT" = "$PRE_COUNT" ] || fail DW05-CT-004-S01 \
  "恢复后行数 $POST_COUNT 与备份时刻的 $PRE_COUNT 不一致：这份备份没有拿到一致快照（缺的那些行当时在 WAL 里）。注意恢复后的 integrity_check 读到的是 $RESTORED_INTEG —— 一个少了数据的库在格式上完全合法，所以这条只能由行数与摘要比对判出来，integrity_check 判不出来"
[ "$POST_DIGEST" = "$PRE_DIGEST" ] || fail DW05-CT-004-S01 \
  "恢复后内容摘要与备份时刻不一致：pre=$PRE_DIGEST post=$POST_DIGEST"

LOST="$(sqlite3 "$DB" "SELECT count(*) FROM msg WHERE body LIKE 'post-%';")"
[ "$LOST" = 0 ] || fail DW05-CT-004-S03 "恢复后出现了备份时刻之后才写入的 $LOST 行，恢复点语义不成立"

echo "drill_known_loss_window_rows=$EXTRA（备份之后、损坏之前写入的行；恢复到备份点即丢，属已知窗口）"
echo "OK DW05-CT-004-S01 备份走在线接口，恢复后行数与摘要都与备份时刻一致"
echo "OK DW05-CT-004-S02 备份件 0600、integrity_check=ok、sha256 已记"
echo "OK DW05-CT-004-S03 造库→写入→备份→损坏→恢复→核对 全程跑通"
echo "OK DW05-CT-004-S05 校验走 integrity_check 与逐行摘要，不是「文件存在即通过」"
echo "DW05_RESTORE_DRILL_OK rows=$PRE_COUNT digest=$PRE_DIGEST sqlite=$(sqlite3 --version | cut -d' ' -f1)"
