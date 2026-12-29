#!/bin/sh
# 用法：
#   deploy/dw05/checks/check-backup-units.sh [--service F] [--timer F] [--layout F]
#                                            [--backup-script F] [--validator F]
#   deploy/dw05/checks/check-backup-units.sh --self-test
#   deploy/dw05/checks/check-backup-units.sh --identity-only [--fire F]   # 只跑「发信号先核身份」那几条；F＝换一份发信号的件
#   deploy/dw05/checks/check-backup-units.sh --eval-knife <刀名> <输出文件> <rc>   # 只给元测用
set -eu
CDPATH=''
SELF="$0"
case "$SELF" in
  /*) ;;
  *) SELF="$(pwd)/$SELF" ;;
esac
cd "$(dirname "$0")/../../.."
ROOT="$(pwd)"
SERVICE="$ROOT/deploy/dw05/dingwei-dw05-backup.service"
TIMER="$ROOT/deploy/dw05/dingwei-dw05-backup.timer"
LAYOUT="$ROOT/deploy/dw05/host-layout.tsv"
# 🔴 本脚本已有 --service／--timer／--layout 三个覆盖参数，独缺这一个，
#    于是变异只能**就地换掉仓内的 dw05-backup.sh 再还原**。那条还原路径一旦被中断
#    （CI 超时、Ctrl-C、OOM），被摘掉的恰好是刚补上的保护，而且是**受跟踪文件**，
#    残骸会一直留着。补上这个参数之后，变异跑的是副本，工作树一个字不动。
BACKUP_SCRIPT="$ROOT/scripts/dw05/dw05-backup.sh"
VALIDATOR="$ROOT/deploy/dw05/checks/check-backup-snapshot.py"
SELFTEST=0
EVAL_KNIFE=""
FIRE=""
IDENTITY_ONLY=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --service) SERVICE="$2"; shift 2 ;;
    --timer) TIMER="$2"; shift 2 ;;
    --layout) LAYOUT="$2"; shift 2 ;;
    --backup-script) BACKUP_SCRIPT="$2"; shift 2 ;;
    --validator) VALIDATOR="$2"; shift 2 ;;
    --fire) FIRE="$2"; shift 2 ;;
    --identity-only) IDENTITY_ONLY=1; shift ;;
    --self-test) SELFTEST=1; shift ;;
    --eval-knife) EVAL_KNIFE="$2"; EVAL_OUT="$3"; EVAL_RC="$4"; shift 4 ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

RC=0
ok() { printf 'OK %s %s\n' "$1" "$2"; }
bad() { printf 'FAIL %s %s\n' "$1" "$2" >&2; RC=1; }
TAB="$(printf '\t')"
last_value() { printf '%s\n' "$2" | grep "^$1=" | tail -1 | sed "s/^$1=//"; }

nb_count() {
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

# 数备份目录里属于本次产出的件（按 hub-* 前缀数，三件套之外的 -wal／-shm 残骸也要算进去）。
# 🔴 **只用 shell 自己的通配**，不经 find、不经 ls：没有外部命令，也就没有「它失败了被读成 0」。
#    但「数得出 0 件」与「这个目录压根列不出来」必须分开 —— 后者回 1 并打印原因。
# 回 0＝数成了（stdout 是件数）；回 1＝没数成（stdout 是原因）。
snap_count() {
  _sc_dir="$1"
  if [ ! -d "$_sc_dir" ]; then
    printf '%s' "$_sc_dir 此刻不是一个目录（注意：不是「落地 0 件」）"
    return 1
  fi
  if [ ! -r "$_sc_dir" ] || [ ! -x "$_sc_dir" ]; then
    printf '%s' "$_sc_dir 此刻列不出来：mode=0$(stat -c '%a' "$_sc_dir" 2>/dev/null || echo '???')，当前用户 $(id -un) 读不到或穿不过去（注意：不是「落地 0 件」）"
    return 1
  fi
  _sc_n=0
  for _sc_f in "$_sc_dir"/hub-*; do
    [ -e "$_sc_f" ] || continue
    _sc_n=$((_sc_n + 1))
  done
  printf '%s' "$_sc_n"
}

write_signal_kit() {
  cat > "$1/launch" <<'LAUNCH'
#!/bin/sh
# 用法：DW05_FIXTURE=<夹具目录> sh launch 命令 参数…
read -r _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ start _ < "/proc/$$/stat"
echo "$$ $start" > "$DW05_FIXTURE/target"
printf '%s\0' "$@" > "$DW05_FIXTURE/target.cmd"
exec "$@"
LAUNCH
  cat > "$1/fire.py" <<'FIRE'
"""给 launch 记下的那个进程发信号：python3 -I fire.py <夹具目录> <信号名>。先钉住进程，再核身份，对不上不发。"""
import os, pathlib, shutil, signal, sys

d = pathlib.Path(sys.argv[1])
try:
    pid, start = map(int, (d / "target").read_text().split())
    cmd = (d / "target.cmd").read_bytes().split(b"\0")[:-1]
    fd = os.pidfd_open(pid)
    p = pathlib.Path(f"/proc/{pid}")
    wrong = []
    if os.readlink(p / "exe") != os.path.realpath(shutil.which(cmd[0].decode())): wrong.append("可执行件")      # IDENTITY:exe
    if int((p / "stat").read_text(errors="replace").rpartition(")")[2].split()[19]) != start: wrong.append("启动时刻")      # IDENTITY:start
    if (p / "cmdline").read_bytes().split(b"\0")[:-1] != cmd: wrong.append("命令行")      # IDENTITY:cmd
    if f"DW05_FIXTURE={d}".encode() not in (p / "environ").read_bytes().split(b"\0"): wrong.append("夹具令牌")      # IDENTITY:token
    if wrong: raise LookupError(f"PID {pid} 对不上：{'、'.join(wrong)}")
    signal.pidfd_send_signal(fd, signal.Signals[f"SIG{sys.argv[2]}"])
except (OSError, LookupError, ValueError, TypeError) as e:
    with open(d / "misfire", "a", encoding="utf-8") as fh: fh.write(f"{type(e).__name__}: {e}\n")
    print(f"没有发信号：{e}", file=sys.stderr)
    sys.exit(97)
FIRE
  cat > "$1/identity.py" <<'IDENTITY'
"""核 fire.py 真的核身份：python3 -I identity.py <工作目录> <fire.py>。诱饵全是这里自己起的 sleep，收尾用自己手里的句柄。"""
import os, pathlib, shutil, subprocess, sys, time

base, fire = pathlib.Path(sys.argv[1]), sys.argv[2]
SLEEP = shutil.which("sleep")


def pull(d):
    """叫 fire.py 发 TERM。隔一层临时壳：它若按父进程去找目标，被误伤的是这层壳，看得见，也不会把本件带走。回 fire 的 rc；-1＝壳没了。"""
    r = subprocess.run(["sh", "-c", '"$0" -I "$1" "$2" TERM; echo "host-alive rc=$?"', sys.executable, fire, str(d)],
                       stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=60)
    return int(r.stdout.rpartition("host-alive rc=")[2]) if "host-alive rc=" in r.stdout else -1


def hit(p):
    """TERM 到了没有：已经死了、正在退出、或者致命信号已经挂在它身上，都算到了。发信号的调用一返回，这三样必居其一，不用等几秒去猜。"""
    for _ in range(3):
        if p.poll() is not None: return True
        try:
            st = dict(x.split(":", 1) for x in pathlib.Path(f"/proc/{p.pid}/status").read_text().splitlines() if ":" in x)
            flags = int(pathlib.Path(f"/proc/{p.pid}/stat").read_text(errors="replace").rpartition(")")[2].split()[6])
        except (OSError, IndexError): return True
        pending = int(st.get("ShdPnd", "0"), 16) | int(st.get("SigPnd", "0"), 16)
        if st["State"].split()[0] in "ZX" or pending & (1 << 14 | 1 << 8) or flags & 0x4: return True      # TERM／KILL 挂起；PF_EXITING
        time.sleep(0.1)
    return False


def shot(name, spoil=None, token=None):
    """起一个诱饵，记下它的身份，按 spoil 改坏其中一项，再叫 fire.py 发 TERM。回：(死了没有, fire 的 rc, 记了一笔没有)"""
    d = base / name; d.mkdir()
    p = subprocess.Popen([SLEEP, "77"], stdin=subprocess.DEVNULL, env={**os.environ, "DW05_FIXTURE": token or str(d)})
    try:
        start = int(pathlib.Path(f"/proc/{p.pid}/stat").read_text().rpartition(")")[2].split()[19])
        rec = {"start": start, "cmd": [SLEEP, "77"]}
        if spoil: spoil(rec)
        (d / "target").write_text(f"{p.pid} {rec['start']}\n"); (d / "target.cmd").write_bytes(b"".join(c.encode() + b"\0" for c in rec["cmd"]))
        rc = pull(d)
        return hit(p), rc, (d / "misfire").exists()
    finally:
        if p.poll() is None: p.kill()
        p.wait()


dead, rc, noted = shot("right")
print(("OK" if dead and rc == 0 else "FAIL") + f" 四项都对得上的真目标{'收到了信号' if dead else '没收到信号'}（rc={rc}）")
# 命令行那一格连可执行件的名字一起是对的，只错参数；可执行件那一格把记下的 argv[0] 换成另一个真有的命令，命令行也就跟着错，所以单看它的点名
SPOIL = {"启动时刻": dict(spoil=lambda r: r.update(start=r["start"] + 1)), "命令行": dict(spoil=lambda r: r.update(cmd=[SLEEP, "78"])),
         "夹具令牌": dict(token="别人的夹具")}
for name, how in SPOIL.items():
    dead, rc, noted = shot(name, **how); good = not dead and rc == 97 and noted
    print(("OK" if good else "FAIL") + f" 只有「{name}」不对的诱饵{'被误伤' if dead else '没有被碰'}（rc={rc}，{'记了一笔' if noted else '没有记'}）")
# 可执行件：起一个 argv 写得一模一样、实际跑的却是另一个程序的诱饵
d = base / "exe"; d.mkdir(); py = os.path.realpath(sys.executable)
p = subprocess.Popen([SLEEP, "-c", "import time; time.sleep(77)"], executable=py, stdin=subprocess.DEVNULL, env={**os.environ, "DW05_FIXTURE": str(d)})
try:
    start = int(pathlib.Path(f"/proc/{p.pid}/stat").read_text().rpartition(")")[2].split()[19])
    (d / "target").write_text(f"{p.pid} {start}\n"); (d / "target.cmd").write_bytes(b"".join(c.encode() + b"\0" for c in [SLEEP, "-c", "import time; time.sleep(77)"]))
    rc = pull(d); dead = hit(p)
finally:
    if p.poll() is None: p.kill()
    p.wait()
good = not dead and rc == 97 and (d / "misfire").exists()
print(("OK" if good else "FAIL") + f" 只有「可执行件」不对的诱饵{'被误伤' if dead else '没有被碰'}（rc={rc}）")
# 目标早就没了，fire.py 的父进程是个不相干的壳：它不许被牵连
d = base / "orphan"; d.mkdir(); gone = subprocess.Popen([SLEEP, "0"]); gone.wait()
(d / "target").write_text(f"{gone.pid} 1\n"); (d / "target.cmd").write_bytes(SLEEP.encode() + b"\0" + b"0\0")
rc = pull(d); good = rc == 97 and (d / "misfire").exists()
print(("OK" if good else "FAIL") + f" 目标早已不在时父进程{'没有被牵连' if rc >= 0 else '被误伤'}（rc={rc}）")
IDENTITY
}
# $1=工作目录（里头已有那三件）
identity_checks() {
  id_rc=0
  mkdir -m 0700 "$1/identity"
  python3 -I "$1/identity.py" "$1/identity" "${FIRE:-$1/fire.py}" > "$1/identity.log" 2>&1 || id_rc=$?
  id_n=0
  while IFS= read -r id_line; do
    case "$id_line" in
      "OK "*) ok DW05-CT-004-S01 "发信号先核身份：${id_line#OK }"; id_n=$((id_n + 1)) ;;
      "FAIL "*) bad DW05-CT-004-S01 "发信号先核身份：${id_line#FAIL }"; id_n=$((id_n + 1)) ;;
    esac
  done < "$1/identity.log"
  if [ "$id_rc" -ne 0 ] || [ "$id_n" -ne 6 ]; then
    bad DW05-CT-004-S01 "发信号先核身份那一组没跑完（rc=$id_rc，读数 $id_n 条，期望 6 条）：$(tail -2 "$1/identity.log" | tr '\n' '|')"
  fi
}

run_checks() {
  if [ "$IDENTITY_ONLY" -eq 1 ]; then      # 只跑「发信号先核身份」那一组
    W="$(mktemp -d "${TMPDIR:-/tmp}/dw05buid.XXXXXX")"
    write_signal_kit "$W"
    identity_checks "$W"
    rm -rf -- "$W"
    return
  fi
  svc="$1"; tmr="$2"; layout="$3"
  echo "backup_script_under_test=$BACKUP_SCRIPT"
  echo "validator_under_test=$VALIDATOR"
  for f in "$svc" "$tmr" "$layout" "$BACKUP_SCRIPT" "$VALIDATOR"; do
    [ -f "$f" ] || { bad DW05-CT-004-S01 "文件不存在：$f"; return; }
  done
  sbody="$(sed 's/^[[:space:]]*#.*$//' "$svc")"
  tbody="$(sed 's/^[[:space:]]*#.*$//' "$tmr")"

  # ---- ① ExecStart 的可执行件必须在清单里
  exec_line="$(last_value ExecStart "$sbody")"
  [ -n "$exec_line" ] || { bad DW05-CT-004-S01 "service 没有 ExecStart"; return; }
  exec_bin="$(printf '%s' "$exec_line" | awk '{print $1}')"
  echo "backup_execstart=$exec_line"
  if grep -v '^[[:space:]]*#' "$layout" | awk -F"$TAB" -v p="$exec_bin" '$1 == p && $2 == "file" && $6 == "required" {found=1} END {exit !found}'; then
    lmode="$(grep -v '^[[:space:]]*#' "$layout" | awk -F"$TAB" -v p="$exec_bin" '$1 == p {print $3}')"
    ok DW05-CT-004-S01 "ExecStart 的 $exec_bin 是落点清单里的 required 文件（mode=$lmode），装机步骤会把它放到位"
  else
    bad DW05-CT-004-S01 "ExecStart 指向 $exec_bin，但它不是落点清单里的 required 文件：timer 起来必 203/EXEC，而且是静默的"
  fi
  lmode="$(grep -v '^[[:space:]]*#' "$layout" | awk -F"$TAB" -v p="$exec_bin" '$1 == p {print $3}')"
  case "${lmode#0}" in
    1*|3*|5*|7*) ok DW05-CT-004-S01 "清单给 $exec_bin 的 mode=$lmode 带属主执行位" ;;
    "") bad DW05-CT-004-S01 "清单里查不到 $exec_bin 的 mode" ;;
    *) bad DW05-CT-004-S01 "清单给 $exec_bin 的 mode=$lmode 不带属主执行位：装到位也起不来" ;;
  esac
  for arg in $exec_line; do
    case "$arg" in
      /data/*)
        if grep -v '^[[:space:]]*#' "$layout" | awk -F"$TAB" -v p="$arg" '$1 == p {found=1} END {exit !found}'; then
          ok DW05-CT-004-S01 "ExecStart 里的 $arg 在落点清单里"
        else
          bad DW05-CT-004-S01 "ExecStart 里的 $arg 不在落点清单里"
        fi
        ;;
    esac
  done

  # ---- service 的形态
  for pair in 'Type=oneshot' 'User=dingwei-dw05' 'Group=dingwei-dw05' 'Nice=19' 'IOSchedulingClass=idle' 'UMask=0077'; do
    k="${pair%%=*}"; want="${pair#*=}"
    got="$(last_value "$k" "$sbody")"
    if [ "$got" = "$want" ]; then
      ok DW05-CT-004-S01 "service $k 生效值=$got"
    else
      bad DW05-CT-004-S01 "service $k 生效值=${got:-（缺）}，要求 $want"
    fi
  done
  if printf '%s\n' "$sbody" | grep -q '^ReadWritePaths=.*backup'; then
    ok DW05-CT-004-S02 "service 的 ReadWritePaths 覆盖备份目录"
  else
    bad DW05-CT-004-S02 "service 的 ReadWritePaths 没覆盖备份目录：ProtectSystem=strict 下写不进去"
  fi

  # ---- timer 的形态
  oncal="$(last_value OnCalendar "$tbody")"
  if [ -n "$oncal" ]; then
    if command -v systemd-analyze >/dev/null 2>&1; then
      if cal_out="$(systemd-analyze calendar "$oncal" 2>&1)"; then
        ok DW05-CT-004-S01 "timer OnCalendar=$oncal 可解析（下次：$(printf '%s' "$cal_out" | sed -n 's/.*Next elapse: //p' | head -1)）"
      else
        bad DW05-CT-004-S01 "timer OnCalendar=$oncal 解析失败：$(printf '%s' "$cal_out" | head -1)"
      fi
    else
      echo "SKIP DW05-CT-004-S01 跳过条件：本机无 systemd-analyze，OnCalendar 只做存在性判"
    fi
  else
    bad DW05-CT-004-S01 "timer 缺 OnCalendar"
  fi
  got="$(last_value Persistent "$tbody")"
  if [ "$got" = true ]; then
    ok DW05-CT-004-S01 "timer Persistent=true（机器睡过了会补一次，不静默跳过整天）"
  else
    bad DW05-CT-004-S01 "timer Persistent 生效值=${got:-（缺）}，要求 true"
  fi
  got="$(last_value Unit "$tbody")"
  if [ "$got" = dingwei-dw05-backup.service ]; then
    ok DW05-CT-004-S01 "timer Unit=$got 指向备份 service"
  else
    bad DW05-CT-004-S01 "timer Unit 生效值=${got:-（缺）}，要求 dingwei-dw05-backup.service"
  fi
  if printf '%s\n' "$tbody" | grep -q '^WantedBy=timers.target'; then
    ok DW05-CT-004-S01 "timer 的 [Install] WantedBy=timers.target（enable 之后才真的会被拉起）"
  else
    bad DW05-CT-004-S01 "timer 缺 WantedBy=timers.target：enable 了也不会被 timers.target 拉起"
  fi

  # ---- ② 203/EXEC 的等价读数
  if ! command -v systemd-analyze >/dev/null 2>&1; then
    echo "SKIP DW05-CT-004-S01 跳过条件：本机无 systemd-analyze，203/EXEC 等价读数取不到"
  else
    tmp="$(mktemp -d "${TMPDIR:-/tmp}/dw05bu.XXXXXX")"
    cp "$svc" "$tmp/a.service"
    raw_out="$(systemd-analyze verify "$tmp/a.service" 2>&1 || true)"
    echo "verify_as_written=$(printf '%s' "$raw_out" | tr '\n' '|')"
    stage_bin="$tmp/dw05-backup.sh"
    cp "$BACKUP_SCRIPT" "$stage_bin"
    chmod 0755 "$stage_bin"
    sed "s#^ExecStart=$exec_bin#ExecStart=$stage_bin#" "$svc" > "$tmp/b.service"
    if staged_out="$(systemd-analyze verify "$tmp/b.service" 2>&1)"; then
      if printf '%s\n' "$staged_out" | grep -q 'not executable'; then
        bad DW05-CT-004-S01 "装到位之后 verify 仍报 not executable：$(printf '%s' "$staged_out" | tr '\n' '|')"
      else
        ok DW05-CT-004-S01 "203/EXEC 等价读数：ExecStart 指到真实存在的脚本后 systemd-analyze verify rc=0、无 not executable$([ -n "$staged_out" ] && printf '（其余提示：%s）' "$(printf '%s' "$staged_out" | tr '\n' '|')")"
      fi
    else
      bad DW05-CT-004-S01 "装到位之后 systemd-analyze verify 仍非零：$(printf '%s' "$staged_out" | tr '\n' '|')"
    fi
    rm -rf -- "$tmp"
  fi

  if ! command -v sqlite3 >/dev/null 2>&1; then
    echo "SKIP DW05-CT-004-S01 跳过条件：本机无 sqlite3，跑不了③至⑦（用例名 cmdline-produces-backup／"
    echo "  absent-source／unreadable-source／zero-byte-source／corrupt-source／empty-schema-source／"
    echo "  sha256sum-fails／date-silent／retain-not-a-number／signal-* ／leftover-*）"
    return
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    echo "SKIP DW05-CT-004-S01 跳过条件：本机无 python3，跑不了「校验器判它好」那几条（用例名 cmdline-produces-backup／empty-schema-source）"
    return
  fi

  W="$(mktemp -d "${TMPDIR:-/tmp}/dw05bur.XXXXXX")"

  # ---- ③ 单元里那条命令行真的能跑出一份备份，而且**校验器判它好**
  mkdir -m 0700 -p "$W/db" "$W/daily"
  sqlite3 "$W/db/hub.db" "PRAGMA journal_mode=WAL; CREATE TABLE t(x); INSERT INTO t VALUES(1);" >/dev/null
  args="$(printf '%s' "$exec_line" | cut -d' ' -f2-)"
  args="$(printf '%s' "$args" | sed "s#/data/dingwei-dw05/db/hub.db#$W/db/hub.db#; s#/data/dingwei-dw05/backup/daily#$W/daily#")"
  run_rc=0
  # shellcheck disable=SC2086
  sh "$BACKUP_SCRIPT" $args > "$W/run.log" 2> "$W/run.err" || run_rc=$?
  if [ "$run_rc" -ne 0 ]; then
    bad DW05-CT-004-S01 "按 ExecStart 的参数形状跑备份脚本失败（rc=$run_rc）：$(tail -3 "$W/run.err" | tr '\n' '|')"
  else
    snap="$(printf '%s\n' "$(ls -1 "$W/daily"/hub-*.db 2>/dev/null)" | head -1)"
    if [ -z "$snap" ]; then
      bad DW05-CT-004-S01 "命令行 rc=0 但没有产出快照：$(tail -2 "$W/run.log" | tr '\n' '|')"
    else
      ok DW05-CT-004-S01 "单元里那条命令行真跑出了一份备份：$(basename "$snap") mode=0$(stat -c '%a' "$snap")"
      ok_lines="$(nb_count "$(grep '^OK \|^ALL_OK' "$W/run.log" "$W/run.err" 2>/dev/null || true)")"
      if [ "$ok_lines" -eq 0 ]; then
        ok DW05-CT-004-S02 "备份脚本**一条 OK／ALL_OK 都没印**（$ok_lines 条）—— 它不对「这份备份好不好」下结论，所以不可能假断言；结论由 $(basename "$VALIDATOR") 单独给"
      else
        bad DW05-CT-004-S02 "备份脚本印了 $ok_lines 条 OK／ALL_OK —— 它不该替自己说好话，印了就等于没改：$(grep '^OK \|^ALL_OK' "$W/run.log" "$W/run.err" 2>/dev/null | head -2 | tr '\n' '|')"
      fi
      vrc=0
      python3 -I "$VALIDATOR" --snapshot "$snap" --source "$W/db/hub.db" > "$W/validate.log" 2>&1 || vrc=$?
      if [ "$vrc" -eq 0 ] && grep -q '^ALL_OK check-backup-snapshot' "$W/validate.log"; then
        ok DW05-CT-004-S02 "校验器判这份备份好：rc=$vrc、末行 ALL_OK（判的是三件套齐备、摘要重算对得上、meta 事实对得上、integrity_check=ok、表数与逐表行数都数得出来）"
      else
        bad DW05-CT-004-S02 "校验器没判这份备份好（rc=$vrc）：$(grep '^FAIL' "$W/validate.log" | head -2 | tr '\n' '|')"
      fi
    fi
  fi

  # ---- ④ 负向：源库四档
  # 🔴 每一档在开跑之前先核一遍**它确实是那个形状**，不是那个形状就判红或具名跳过 ——
  #    负向用例最容易烂在「源库没构造成功 → 什么都没测 → 然后报绿」上。
  # 🔴 「落地 0 件」这条断言配一个**正对照**：同一个探针、同一个计数法，
  #    喂一个正常源库必须**数得出**快照件；否则「数到 0 件」完全可能是探针在看错目录。
  N="$W/neg"; mkdir -m 0700 -p "$N/ctl-out"
  sqlite3 "$N/ctl.db" "PRAGMA journal_mode=WAL; CREATE TABLE t(x); INSERT INTO t VALUES(1);" >/dev/null
  ctl_rc=0
  sh "$BACKUP_SCRIPT" --db "$N/ctl.db" --out "$N/ctl-out" --retain 0 >"$N/ctl.log" 2>&1 || ctl_rc=$?
  if [ "$ctl_rc" -ne 0 ]; then
    bad DW05-CT-004-S01 "负向组的正对照没立住：正常源库上那次备份自己就没跑成（rc=$ctl_rc）：$(tail -2 "$N/ctl.log" | tr '\n' '|')"
  elif ! ctl_n="$(snap_count "$N/ctl-out")"; then
    bad DW05-CT-004-S01 "负向组的正对照**没数成**（注意：不是「数到 0」）：$ctl_n —— 计数本身没成功，这个探针此刻证明不了任何事"
  elif [ "$ctl_n" -ge 3 ]; then
    ok DW05-CT-004-S01 "负向组的正对照立住了：同一个探针、同一个计数法，在正常源库上数出 $ctl_n 件 —— 下面那几条「落地 0 件」因此是真的没落地，不是探针看错了目录"
  else
    bad DW05-CT-004-S01 "负向组的正对照没立住：正常源库上只数出 $ctl_n 件（期望 >=3）"
  fi

  neg_case() {
    cname="$1"; want_rc="$2"; ndb="$3"; want_verdict="$4"
    nout="$N/out-$cname"
    mkdir -m 0700 -p "$nout"
    if sh "$BACKUP_SCRIPT" --db "$ndb" --out "$nout" --retain 0 >"$N/$cname.log" 2>&1; then
      nrc=0
    else
      nrc=$?
    fi
    if ! nleft="$(snap_count "$nout")"; then
      bad DW05-CT-004-S01 "负向 $cname 的落地件**没数成**（注意：不是「落地 0 件」）：$nleft（rc=$nrc）"
      return
    fi
    nfail="$(grep "^FAIL DW05-CT-004-S01 $want_verdict" "$N/$cname.log" | head -1 || true)"
    if [ "$nrc" -eq "$want_rc" ] && [ -n "$nfail" ] && [ "$nleft" -eq 0 ]; then
      ok DW05-CT-004-S01 "负向 $cname：rc=$nrc（该档专用退出码）、判词就在编号之后、落地 $nleft 件 —— $nfail"
    else
      bad DW05-CT-004-S01 "负向 $cname 不合格：rc=$nrc（期望 $want_rc）、落地 $nleft 件（期望 0 件）、按判词「$want_verdict」锚在 ^FAIL DW05-CT-004-S01 之后找到的行=${nfail:-（一行都没有）}。该档日志里实际的 FAIL 行：$(grep '^FAIL' "$N/$cname.log" | tr '\n' '|' || true)"
    fi
  }

  a_db="$N/absent-dir/hub.db"
  if [ -e "$a_db" ]; then
    bad DW05-CT-004-S01 "负向用例 absent-source 没构造成：$a_db 居然存在，这一条没有读数"
  else
    ok DW05-CT-004-S01 "负向用例 absent-source 构造已核：$a_db 确实不存在，且上级目录穿得过去（所以应判「不存在」而不是「读不到」）"
    neg_case absent-source 3 "$a_db" "源库不存在："
  fi

  b_db="$N/zero-hub.db"
  : > "$b_db"
  if [ -f "$b_db" ] && [ ! -s "$b_db" ]; then
    ok DW05-CT-004-S01 "负向用例 zero-byte-source 构造已核：$b_db 是常规文件且 \`[ -s ]\` 为假（0 字节）"
    neg_case zero-byte-source 5 "$b_db" "源库是 0 字节的空文件："
  else
    bad DW05-CT-004-S01 "负向用例 zero-byte-source 没构造成：is_file=$([ -f "$b_db" ] && echo 是 || echo 否) non_empty=$([ -s "$b_db" ] && echo 是 || echo 否)（期望常规文件且 0 字节），这一条没有读数"
  fi

  c_db="$N/corrupt-hub.db"
  head -c 5000 /dev/urandom > "$c_db" 2>/dev/null || true
  if [ -s "$c_db" ] && ! sqlite3 -readonly "$c_db" 'PRAGMA integrity_check;' >/dev/null 2>&1; then
    ok DW05-CT-004-S01 "负向用例 corrupt-source 构造已核：$c_db 非 0 字节，且 PRAGMA integrity_check 对它确实跑不通"
    neg_case corrupt-source 10 "$c_db" "在线备份接口（.backup）那一步没跑成："
  else
    bad DW05-CT-004-S01 "负向用例 corrupt-source 没构造成（期望非 0 字节且 integrity_check 跑不通），这一条没有读数"
  fi

  d_db="$N/noread-hub.db"
  sqlite3 "$d_db" "CREATE TABLE t(x); INSERT INTO t VALUES(1);" >/dev/null
  chmod 0000 "$d_db"
  if [ ! -s "$d_db" ]; then
    bad DW05-CT-004-S01 "负向用例 unreadable-source 的夹具**没构造成**：$d_db 是 0 字节（期望非空）—— 它要支撑的那句「非空，所以红的理由只能是读不到」在 0 字节上根本不成立，这一条没有读数"
  elif [ "$(id -u)" -eq 0 ]; then
    echo "SKIP DW05-CT-004-S01 跳过条件：以 root 跑时 mode 0000 照样读得过去，「读不到」这一档的源库在 root 下根本造不出来（用例名 unreadable-source）。这一条在非 root 下必判"
  elif ( : < "$d_db" ) 2>/dev/null; then
    bad DW05-CT-004-S01 "负向用例 unreadable-source 没构造成：$d_db mode=0$(stat -c '%a' "$d_db") 当前用户 $(id -un) 仍然打得开，这一条没有读数"
  else
    ok DW05-CT-004-S01 "负向用例 unreadable-source 构造已核：$d_db **已核非空**（所以红的理由只能是读不到、不能是 0 字节），mode=0$(stat -c '%a' "$d_db")，当前用户 $(id -un) 确实打不开它"
    neg_case unreadable-source 4 "$d_db" "源库\*\*读不到\*\*"
  fi
  chmod 0600 "$d_db" 2>/dev/null || true

  e_db="$N/empty-schema-hub.db"; e_out="$N/out-empty-schema"
  mkdir -m 0700 -p "$e_out"
  sqlite3 "$e_db" "PRAGMA journal_mode=WAL; PRAGMA user_version=7;" >/dev/null
  e_tables="$(sqlite3 -readonly "$e_db" "SELECT count(*) FROM sqlite_master WHERE type='table';" 2>&1 || true)"
  if [ ! -s "$e_db" ] || [ "$e_tables" != 0 ]; then
    bad DW05-CT-004-S01 "负向用例 empty-schema-source 没构造成：non_empty=$([ -s "$e_db" ] && echo 是 || echo 否) tables=$e_tables（期望非空且 0 张表），这一条没有读数"
  else
    e_rc=0
    sh "$BACKUP_SCRIPT" --db "$e_db" --out "$e_out" --retain 0 >"$N/empty-schema.log" 2>&1 || e_rc=$?
    e_snap="$(printf '%s\n' "$(ls -1 "$e_out"/hub-*.db 2>/dev/null)" | head -1)"
    e_vrc=0
    if [ -n "$e_snap" ]; then
      python3 -I "$VALIDATOR" --snapshot "$e_snap" > "$N/empty-schema-validate.log" 2>&1 || e_vrc=$?
    fi
    e_hit="$(grep -c '^FAIL DW05-CT-004-S02 快照里\*\*一张业务表都没有\*\*' "$N/empty-schema-validate.log" 2>/dev/null || true)"
    case "${e_hit:-x}" in ''|*[!0-9]*) e_hit=0 ;; esac
    if [ "$e_rc" -eq 0 ] && [ -n "$e_snap" ] && [ "$e_vrc" -ne 0 ] && [ "$e_hit" -ge 1 ]; then
      ok DW05-CT-004-S01 "零表源库 empty-schema-source：备份脚本 rc=$e_rc 照产三件套（**它不判**，所以既不替零表库说好话也不替它判红），而校验器 rc=$e_vrc 红在「快照里一张业务表都没有」—— 这一档从脚本搬到校验器之后仍然逮得住"
    else
      bad DW05-CT-004-S01 "零表源库 empty-schema-source 不合格：脚本 rc=$e_rc（期望 0）、快照=${e_snap:-（没产出）}、校验器 rc=$e_vrc（期望非 0）、「一张业务表都没有」命中 $e_hit 次（期望 >=1）。校验器日志：$(grep '^FAIL' "$N/empty-schema-validate.log" 2>/dev/null | head -2 | tr '\n' '|')"
    fi
  fi

  # ---- ⑥ 失败注入与信号
  F="$W/inj"; mkdir -m 0700 -p "$F"
  write_signal_kit "$F"
  identity_checks "$F"
  # $1=用例名 $2=要注入的命令名（空＝不注入） $3=包装器文件（空＝不注入）
  # $4=期望退出码 $5=**完整的锚定判词** $6=额外参数
  inject_case() {
    iname="$1"; icmd="$2"; iwrap="$3"; iwant="$4"; ipat="$5"; iextra="${6:-}"
    idir="$F/$iname"; mkdir -m 0700 -p "$idir/out" "$idir/bin"
    sqlite3 "$idir/hub.db" "PRAGMA journal_mode=WAL; CREATE TABLE t(x); INSERT INTO t VALUES(1);" >/dev/null
    if [ ! -s "$idir/hub.db" ]; then
      bad DW05-CT-004-S01 "注入用例 $iname 的源库没构造成（0 字节）—— 这一条没有读数"
      return
    fi
    if [ -n "$icmd" ]; then
      cp "$iwrap" "$idir/bin/$icmd"; chmod 0755 "$idir/bin/$icmd"
    fi
    irc=0
    # shellcheck disable=SC2086
    ( cd "$idir" && ulimit -c 0 2>/dev/null; \
      DW05_FIXTURE="$idir" PATH="$idir/bin:$PATH" sh "$F/launch" sh "$BACKUP_SCRIPT" --db "$idir/hub.db" --out "$idir/out" --retain 0 $iextra \
      >"$idir/run.log" 2>&1 ) || irc=$?
    if [ -e "$idir/misfire" ]; then
      bad DW05-CT-004-S01 "注入用例 $iname 要发信号的目标身份对不上，**没有发**（$(tr '\n' '|' < "$idir/misfire")）—— 这一条没有读数"
      return
    fi
    iok="$(nb_count "$(grep '^OK \|^ALL_OK' "$idir/run.log" 2>/dev/null || true)")"
    ifail="$(grep "$ipat" "$idir/run.log" | head -1 || true)"
    if ! ileft="$(snap_count "$idir/out")"; then
      bad DW05-CT-004-S01 "注入用例 $iname 的落地件**没数成**（不是「落地 0 件」）：$ileft"
      return
    fi
    if [ "$irc" -eq "$iwant" ] && [ "$iok" -eq 0 ] && [ "$ileft" -eq 0 ] && [ -n "$ifail" ]; then
      ok DW05-CT-004-S01 "注入 $iname：rc=$irc、印出的 OK／ALL_OK 行 $iok 条、落地 $ileft 件、判词就在编号之后 —— $ifail"
    else
      bad DW05-CT-004-S01 "注入 $iname 不合格：rc=$irc（期望 $iwant）、印出的 OK／ALL_OK 行 $iok 条（期望 0 条）、落地 $ileft 件（期望 0 件）、按判词 /$ipat/ 找到的行=${ifail:-（一行都没有）}。实际的 FAIL 行：$(grep '^FAIL' "$idir/run.log" | tr '\n' '|' || true)"
    fi
  }

  printf '#!/bin/sh\nexit 74\n' > "$F/bin-sha256sum"
  inject_case sha256sum-fails sha256sum "$F/bin-sha256sum" 12 \
    '^FAIL DW05-CT-004-S02 算摘要那一步没跑成'
  printf '#!/bin/sh\nexit 0\n' > "$F/bin-date"
  inject_case date-silent date "$F/bin-date" 14 \
    '^FAIL DW05-CT-004-S02 取不到 UTC 时间戳'
  inject_case retain-not-a-number '' '' 2 \
    '^FAIL DW05-CT-004-S02 --retain 必须是非负整数' '--retain 14d'

  for sigpair in 'TERM:143' 'INT:130' 'HUP:129' 'QUIT:131' 'PIPE:141' 'ALRM:142' 'USR1:138' 'USR2:140'; do
    signame="${sigpair%%:*}"; sigrc="${sigpair##*:}"
    printf '#!/bin/sh\n/usr/bin/chmod "$@"\nrc=$?\nfor a in "$@"; do\n  case "$a" in\n    *.db) python3 -I "%s" "$DW05_FIXTURE" %s ;;\n  esac\ndone\nexit $rc\n' \
      "${FIRE:-$F/fire.py}" "$signame" > "$F/bin-chmod-$signame"
    inject_case "signal-$signame" chmod "$F/bin-chmod-$signame" "$sigrc" \
      "^FAIL DW05-CT-004-S0[12] 收到 SIG$signame："
  done

  # ---- ⑦ 残骸：出目录删不动／列不出来
  # 🔴 这一组**不许用脚本自己的 leftover_list 去核**（那正是被测的东西）：
  #    跑完先把出目录权限还原，再用两路各自独立的办法列件（find -printf ／ ls -1）。
  # 🔴 对照组同手法但 chmod 0500：那一格列得出来，判据本来就该说「没清干净」并点名，
  #    必须**保持对** —— 只断言 0000 那一格的话，分不出是真修好了还是把两格一起判糊了。
  leftover_case() {
    lname="$1"; lmode="$2"; lcmd="$3"; lwrap="$4"; lwant_rc="$5"; lmust="$6"; lmustnot="$7"
    ldir="$F/$lname"; mkdir -m 0700 -p "$ldir/out" "$ldir/bin"
    sqlite3 "$ldir/hub.db" "PRAGMA journal_mode=WAL; CREATE TABLE t(x); INSERT INTO t VALUES(1);" >/dev/null
    sed "s|@MODE@|$lmode|; s|@FIRE@|${FIRE:-$F/fire.py}|" "$lwrap" > "$ldir/bin/$lcmd"; chmod 0755 "$ldir/bin/$lcmd"
    lrc=0
    # 同上：信号的副产物（core）也不许掉进仓里。
    ( cd "$ldir" && ulimit -c 0 2>/dev/null; \
      DW05_FIXTURE="$ldir" PATH="$ldir/bin:$PATH" sh "$F/launch" sh "$BACKUP_SCRIPT" --db "$ldir/hub.db" --out "$ldir/out" --retain 0 \
      >"$ldir/run.log" 2>&1 ) || lrc=$?
    /usr/bin/chmod 0700 "$ldir/out" 2>/dev/null || true
    if [ -e "$ldir/misfire" ]; then
      bad DW05-CT-004-S01 "残骸用例 $lname 要发信号的目标身份对不上，**没有发**（$(tr '\n' '|' < "$ldir/misfire")）—— 这一条没有读数"
      return
    fi
    lfind="$(/usr/bin/find "$ldir/out" -maxdepth 1 -name 'hub-*' -printf '%f\n' 2>/dev/null | sort || true)"
    lls="$(/usr/bin/ls -1 "$ldir/out" 2>/dev/null | sort || true)"
    lnf="$(nb_count "$lfind")"
    lnl="$(nb_count "$lls")"
    if [ "$lnf" -ne "$lnl" ]; then
      bad DW05-CT-004-S01 "残骸用例 $lname 的两路列件对不上（find 列出 $lnf 件、ls 列出 $lnl 件）—— 这一条没有读数"
      return
    fi
    lhit="$(nb_count "$(grep "$lmust" "$ldir/run.log" || true)")"
    lno="$(nb_count "$(grep "$lmustnot" "$ldir/run.log" || true)")"
    lok="$(nb_count "$(grep '^OK \|^ALL_OK' "$ldir/run.log" || true)")"
    if [ "$lrc" -eq "$lwant_rc" ] && [ "$lhit" -ge 1 ] && [ "$lno" -eq 0 ] \
       && [ "$lnf" -ge 1 ] && [ "$lok" -eq 0 ]; then
      ok DW05-CT-004-S01 "残骸用例 $lname（出目录 chmod $lmode）：rc=$lrc、印出的 OK／ALL_OK 行 $lok 条、两路独立列件都是 $lnf 件（$(printf '%s' "$lfind" | tr '\n' ',')）、日志里点名了 /$lmust/ 且没有出现 /$lmustnot/ —— $(grep "$lmust" "$ldir/run.log" | head -1)"
    else
      bad DW05-CT-004-S01 "残骸用例 $lname 不合格：rc=$lrc（期望 $lwant_rc）、OK／ALL_OK 行 $lok 条（期望 0）、两路列件 find=$lnf／ls=$lnl 件（期望 >=1，残骸确实还在）、点名 /$lmust/ 命中 $lhit 次（期望 >=1）、不该出现的 /$lmustnot/ 命中 $lno 次（期望 0）。日志里的 FAIL 行：$(grep '^FAIL' "$ldir/run.log" | tr '\n' '|' || true)"
    fi
  }
  cat > "$F/wrap-chmod-dir" <<'WCD'
#!/bin/sh
/usr/bin/chmod "$@"
rc=$?
for a in "$@"; do
  case "$a" in
    *.db) /usr/bin/chmod @MODE@ "$(dirname "$a")"; python3 -I "@FIRE@" "$DW05_FIXTURE" TERM ;;
  esac
done
exit $rc
WCD
  cat > "$F/wrap-sha256-dir" <<'WSD'
#!/bin/sh
/usr/bin/chmod @MODE@ "$(dirname "$2")"
exit 74
WSD
  leftover_case sigterm-outdir-unlistable 0000 chmod "$F/wrap-chmod-dir" 143 \
    '残骸\*\*没列成\*\*' '半成品已全部清掉'
  leftover_case sigterm-outdir-readonly 0500 chmod "$F/wrap-chmod-dir" 143 \
    '残骸\*\*没清干净\*\*' '残骸\*\*没列成\*\*'
  leftover_case sha256-fail-outdir-unlistable 0000 sha256sum "$F/wrap-sha256-dir" 12 \
    '残骸\*\*没列成\*\*' '半成品已全部清掉'
  leftover_case sha256-fail-outdir-readonly 0500 sha256sum "$F/wrap-sha256-dir" 12 \
    '残骸\*\*没清干净\*\*' '残骸\*\*没列成\*\*'

  rm -rf -- "$W"
}

knife_must() {
  case "$1" in
    execstart-not-in-layout) printf '%s\n' '^FAIL DW05-CT-004-S01 ExecStart 指向 .*，但它不是落点清单里的 required 文件' ;;
    layout-drops-script) printf '%s\n' '^FAIL DW05-CT-004-S01 ExecStart 指向 .*，但它不是落点清单里的 required 文件' '^FAIL DW05-CT-004-S01 清单里查不到 .* 的 mode' ;;
    script-not-executable) printf '%s\n' '^FAIL DW05-CT-004-S01 清单给 .* 的 mode=0640 不带属主执行位' ;;
    timer-not-persistent) printf '%s\n' '^FAIL DW05-CT-004-S01 timer Persistent 生效值=' ;;
    timer-no-wantedby) printf '%s\n' '^FAIL DW05-CT-004-S01 timer 缺 WantedBy=timers.target' ;;
    timer-bad-oncalendar) printf '%s\n' '^FAIL DW05-CT-004-S01 timer OnCalendar=.* 解析失败' ;;
    out-dir-not-in-layout) printf '%s\n' '^FAIL DW05-CT-004-S01 ExecStart 里的 /data/dingwei-dw05/backup/nightly 不在落点清单里' ;;
    bad-argument-name) printf '%s\n' '^FAIL DW05-CT-004-S01 按 ExecStart 的参数形状跑备份脚本失败' ;;
    backup-script-says-ok) printf '%s\n' '^FAIL DW05-CT-004-S02 备份脚本印了 [1-9][0-9]* 条 OK／ALL_OK' ;;
    validator-always-green) printf '%s\n' '^FAIL DW05-CT-004-S01 零表源库 empty-schema-source 不合格' ;;
    source-gate-removed) printf '%s\n' '^FAIL DW05-CT-004-S01 负向 absent-source 不合格' '^FAIL DW05-CT-004-S01 负向 zero-byte-source 不合格' ;;
    signal-traps-reverted) printf '%s\n' '^FAIL DW05-CT-004-S01 注入 signal-HUP 不合格' '^FAIL DW05-CT-004-S01 注入 signal-QUIT 不合格' ;;
    leftover-list-reverted) printf '%s\n' '^FAIL DW05-CT-004-S01 残骸用例 sigterm-outdir-unlistable 不合格' '^FAIL DW05-CT-004-S01 残骸用例 sha256-fail-outdir-unlistable 不合格' ;;
    retain-check-removed) printf '%s\n' '^FAIL DW05-CT-004-S01 注入 retain-not-a-number 不合格' ;;
    fire-skips-exe) printf '%s\n' '^FAIL DW05-CT-004-S01 发信号先核身份：只有「可执行件」不对的诱饵被误伤' ;;
    fire-skips-start) printf '%s\n' '^FAIL DW05-CT-004-S01 发信号先核身份：只有「启动时刻」不对的诱饵被误伤' ;;
    fire-skips-cmd) printf '%s\n' '^FAIL DW05-CT-004-S01 发信号先核身份：只有「命令行」不对的诱饵被误伤' ;;
    fire-skips-token) printf '%s\n' '^FAIL DW05-CT-004-S01 发信号先核身份：只有「夹具令牌」不对的诱饵被误伤' ;;
    fire-at-parent) printf '%s\n' '^FAIL DW05-CT-004-S01 发信号先核身份：目标早已不在时父进程被误伤' ;;
    stamp-check-removed) printf '%s\n' '^FAIL DW05-CT-004-S01 注入 date-silent 不合格' ;;
    *) printf '%s\n' "__刀表里没有这把刀：$1__" ;;
  esac
}
knife_mustnot() {
  case "$1" in
    # 这几把刀都只摘掉**一处**保护，所以「单元那条命令行真跑出一份备份」与
    # 「校验器判它好」这两条对照组必须仍绿；跟着红就说明这一刀判糊了。
    source-gate-removed|signal-traps-reverted|leftover-list-reverted|retain-check-removed|stamp-check-removed)
      printf '%s\n' '^FAIL DW05-CT-004-S01 按 ExecStart 的参数形状跑备份脚本失败' '^FAIL DW05-CT-004-S01 负向组的正对照没立住' ;;
    backup-script-says-ok|validator-always-green)
      printf '%s\n' '^FAIL DW05-CT-004-S01 按 ExecStart 的参数形状跑备份脚本失败' ;;
    # 只摘掉一项核对：真目标照样收得到信号，别的诱饵照样没人碰。
    fire-skips-exe|fire-skips-start|fire-skips-cmd|fire-skips-token)
      printf '%s\n' '^FAIL DW05-CT-004-S01 发信号先核身份：四项都对得上的真目标没收到' '^FAIL DW05-CT-004-S01 发信号先核身份：目标早已不在时'
      for _km in exe:可执行件 start:启动时刻 cmd:命令行 token:夹具令牌; do
        [ "$1" = "fire-skips-${_km%%:*}" ] || printf '%s\n' "^FAIL DW05-CT-004-S01 发信号先核身份：只有「${_km#*:}」不对"
      done ;;
    # 🔴 这一把的判词（「按 ExecStart 的参数形状跑备份脚本失败」）**空刀也能满足** ——
    #    空刀让备份脚本一上来就退 9，③ 照样红。元测一当场逮出了这件事。
    #    所以给它配对照组：这一刀只改参数名，负向那几档（它们各自给 --retain 0）必须仍绿。
    bad-argument-name)
      printf '%s\n' '^FAIL DW05-CT-004-S01 负向 absent-source 不合格' '^FAIL DW05-CT-004-S01 零表源库 empty-schema-source 不合格' ;;
    *) : ;;
  esac
}
# 回 0＝这把刀的断言在这份输出上成立。
# $1=刀名 $2=输出落在哪个文件 $3=那次跑的 rc
knife_holds() {
  _kh_name="$1"; _kh_file="$2"; _kh_rc="$3"
  _kh_ok=1
  if [ "$_kh_rc" -eq 0 ]; then _kh_ok=0; fi                      # ASSERT:rc
  knife_must "$_kh_name" > "$_kh_file.must"
  while IFS= read -r _kh_re; do
    [ -n "$_kh_re" ] || continue
    if ! grep -q "$_kh_re" "$_kh_file"; then _kh_ok=0; fi        # ASSERT:must
  done < "$_kh_file.must"
  knife_mustnot "$_kh_name" > "$_kh_file.mustnot"
  while IFS= read -r _kh_re; do
    [ -n "$_kh_re" ] || continue
    if grep -q "$_kh_re" "$_kh_file"; then _kh_ok=0; fi          # ASSERT:mustnot
  done < "$_kh_file.mustnot"
  [ "$_kh_ok" -eq 1 ]
}

if [ -n "$EVAL_KNIFE" ]; then
  # 只给元测用：把一份已经录下来的输出喂给判定入口，把判定印出来。
  if knife_holds "$EVAL_KNIFE" "$EVAL_OUT" "$EVAL_RC"; then
    echo "knife_verdict=PASS"
  else
    echo "knife_verdict=FAIL"
  fi
  exit 0
fi

if [ "$SELFTEST" -eq 0 ]; then
  run_checks "$SERVICE" "$TIMER" "$LAYOUT"
  [ "$RC" -eq 0 ] && echo "ALL_OK check-backup-units"
  exit "$RC"
fi

# ---------------------------------------------------------------- 自测
T="$(mktemp -d "${TMPDIR:-/tmp}/dw05bust.XXXXXX")"
trap 'rm -rf -- "$T"' EXIT INT TERM
fail_st=0
KNIFE_NAMES=""

# 原件跑一遍：所有刀的**对照组**都从这一份输出上取。
echo "== 对照组：原件（什么都没摘）=="
pristine_rc=0
"$SELF" > "$T/pristine.out" 2>&1 || pristine_rc=$?
if [ "$pristine_rc" -eq 0 ] && grep -q '^ALL_OK check-backup-units' "$T/pristine.out"; then
  echo "SELFTEST_OK control=pristine（原件 rc=$pristine_rc、末行 ALL_OK —— 下面每把刀的「这条红原本不该有」都是在这一份上核的）"
else
  echo "SELFTEST_FAIL control=pristine 原件自己就不绿（rc=$pristine_rc）：$(grep '^FAIL' "$T/pristine.out" | head -3 | tr '\n' '|')" >&2
  fail_st=1
fi

# 空刀：只在第 2 行插一句 `exit 9`，**什么闸都没摘**。
# 🔴 这一份输出下面要喂给**每一把刀的判定入口**，一把都不许认它为通过。
echo "== 空刀：只插 exit 9，什么闸都没摘 =="
awk 'NR==1{print; print "exit 9"; next} {print}' "$ROOT/scripts/dw05/dw05-backup.sh" > "$T/empty-backup.sh"
chmod +x "$T/empty-backup.sh"
echo "（插进去的那一行：$(sed -n '2p' "$T/empty-backup.sh")；sh -n 语法自检：$(sh -n "$T/empty-backup.sh" 2>&1 && echo 过)）"
empty_rc=0
"$SELF" --backup-script "$T/empty-backup.sh" > "$T/empty.out" 2>&1 || empty_rc=$?
echo "（空刀那一跑：rc=$empty_rc、FAIL 行 $(nb_count "$(grep '^FAIL' "$T/empty.out" || true)") 条）"

# $1=刀名 $2=这把刀的跑法说明 其余=命令
expect_red() {
  name="$1"; why="$2"; shift 2
  KNIFE_NAMES="$KNIFE_NAMES $name"
  rc=0
  "$@" > "$T/$name.out" 2>&1 || rc=$?
  if knife_holds "$name" "$T/$name.out" "$rc"; then
    knife_must "$name" | while IFS= read -r re; do
      [ -n "$re" ] || continue
      grep "$re" "$T/$name.out" | head -1
    done
    echo "SELFTEST_OK mutation=$name red_on=$(knife_must "$name" | sed -n 's/^^FAIL \(DW05-CT-[0-9]*-S[0-9]*\) .*/\1/p' | sort -u | tr '\n' ',' | sed 's/,$//') effect=red rc=$rc（$why；断言的是它自己那几句判词，不是「红在某编号上」）"
  else
    echo "SELFTEST_FAIL mutation=$name 断言不成立（rc=$rc，$why）。该刀登记的判词：$(knife_must "$name" | tr '\n' '|')；不许出现的：$(knife_mustnot "$name" | tr '\n' '|')；实际 FAIL 行：$(grep '^FAIL' "$T/$name.out" | head -4 | tr '\n' '|')" >&2
    fail_st=1
  fi
}

base_svc="$ROOT/deploy/dw05/dingwei-dw05-backup.service"

echo "== 单元与清单那八把（判词化）=="
sed 's#^ExecStart=/opt/dingwei/dw05/dw05-backup.sh#ExecStart=/opt/dingwei/scripts/dw05/dw05-backup.sh#' \
  "$base_svc" > "$T/m1.service"
expect_red execstart-not-in-layout 'ExecStart 指回那个不在清单里的旧路径' "$SELF" --service "$T/m1.service"
grep -v '^/opt/dingwei/dw05/dw05-backup.sh' "$LAYOUT" > "$T/m2.tsv"
expect_red layout-drops-script '清单里那条脚本落点被删掉（单元没动）' "$SELF" --layout "$T/m2.tsv"
sed "s#^/opt/dingwei/dw05/dw05-backup.sh\tfile\t0750#/opt/dingwei/dw05/dw05-backup.sh\tfile\t0640#" "$LAYOUT" > "$T/m3.tsv"
expect_red script-not-executable '清单里把脚本的执行位去掉' "$SELF" --layout "$T/m3.tsv"
grep -v '^Persistent=true' "$TIMER" > "$T/m4.timer"
expect_red timer-not-persistent 'timer 去掉 Persistent' "$SELF" --timer "$T/m4.timer"
grep -v '^WantedBy=timers.target' "$TIMER" > "$T/m5.timer"
expect_red timer-no-wantedby 'timer 去掉 [Install] WantedBy' "$SELF" --timer "$T/m5.timer"
sed 's#^OnCalendar=.*#OnCalendar=每天凌晨三点一刻#' "$TIMER" > "$T/m6.timer"
expect_red timer-bad-oncalendar 'OnCalendar 写成一个解析不了的值' "$SELF" --timer "$T/m6.timer"
sed 's#--out /data/dingwei-dw05/backup/daily#--out /data/dingwei-dw05/backup/nightly#' "$base_svc" > "$T/m7.service"
expect_red out-dir-not-in-layout 'ExecStart 的 --out 指到一个不在清单里的目录' "$SELF" --service "$T/m7.service"
sed 's#--retain 14#--retain-days 14#' "$base_svc" > "$T/m8.service"
expect_red bad-argument-name '把备份脚本的必填参数名改掉' "$SELF" --service "$T/m8.service"

echo "== 那两把承重的刀 =="
{
  cat "$ROOT/scripts/dw05/dw05-backup.sh"
  printf '%s\n' 'echo "OK DW05-CT-004-S01 在线备份接口（.backup）产出 $SNAP"'
  printf '%s\n' 'echo "OK DW05-CT-004-S02 备份已自证通过"'
} > "$T/m-says-ok.sh"
chmod +x "$T/m-says-ok.sh"
echo "（加回去的 OK 行数：$(nb_count "$(grep '^echo "OK DW05-CT-004' "$T/m-says-ok.sh" || true)")；sh -n 语法自检：$(sh -n "$T/m-says-ok.sh" 2>&1 && echo 过)）"
expect_red backup-script-says-ok '备份脚本末尾重新印两行 OK（一个闸都没摘，产出一字不差）' \
  "$SELF" --backup-script "$T/m-says-ok.sh"

printf '#!/usr/bin/env python3\nimport sys\nprint("ALL_OK check-backup-snapshot snapshot=（桩：永远说好）")\nsys.exit(0)\n' \
  > "$T/m-validator-green.py"
chmod +x "$T/m-validator-green.py"
expect_red validator-always-green '把校验器换成一个永远说好的桩' \
  "$SELF" --validator "$T/m-validator-green.py"

echo "== 摘掉备份脚本里那几处保护 =="
awk '/^# >>> 源库输入闸/{s=1} /^# <<< 源库输入闸/{s=0;next} !s' \
  "$ROOT/scripts/dw05/dw05-backup.sh" > "$T/m-nogate.sh"
chmod +x "$T/m-nogate.sh"
echo "（摘掉的行数：$(( $(nb_count "$(cat "$ROOT/scripts/dw05/dw05-backup.sh")") - $(nb_count "$(cat "$T/m-nogate.sh")") ))；摘后 sh -n 语法自检：$(sh -n "$T/m-nogate.sh" 2>&1 && echo 过)）"
expect_red source-gate-removed '把源库输入闸整块摘掉（四档文件测试全没了）' \
  "$SELF" --backup-script "$T/m-nogate.sh"

{
  awk '/^# >>> 信号登记/{exit} {print}' "$ROOT/scripts/dw05/dw05-backup.sh"
  printf '%s\n' "trap 'on_signal INT' INT"
  printf '%s\n' "trap 'on_signal TERM' TERM"
  awk 'f; /^# <<< 信号登记/{f=1}' "$ROOT/scripts/dw05/dw05-backup.sh"
} > "$T/m-signals.sh"
chmod +x "$T/m-signals.sh"
echo "（换后只剩这几条 trap：$(grep -c "^trap 'on_signal" "$T/m-signals.sh" || true) 条；sh -n 语法自检：$(sh -n "$T/m-signals.sh" 2>&1 && echo 过)）"
expect_red signal-traps-reverted '信号登记换回「只 trap INT／TERM」（HUP/QUIT/PIPE/ALRM/USR1 各留残骸、一条 FAIL 都不印）' \
  "$SELF" --backup-script "$T/m-signals.sh"

{
  awk '/^# >>> 残骸列件/{exit} {print}' "$ROOT/scripts/dw05/dw05-backup.sh"
  cat <<'LEGACYLEFT'
leftover_list() {
  ls -1d -- "$SNAP" "$SNAP-wal" "$SNAP-shm" "$SNAP.sha256" "$META" 2>/dev/null | tr '\n' ' ' || true
}
cleanup_partial() {
  [ "$DONE" -eq 1 ] && return 0
  rm -f -- "$SNAP" "$SNAP-wal" "$SNAP-shm" "$SNAP.sha256" "$META" 2>/dev/null || true
  _left="$(leftover_list)"
  if [ -n "$_left" ]; then
    [ "$CLEANUP_FAILED" -eq 1 ] || \
      echo "FAIL DW05-CT-004-S02 残骸**没清干净**：rm 之后这些还在 —— $_left。" >&2
    CLEANUP_FAILED=1
  fi
}
LEGACYLEFT
  awk 'f; /^# <<< 残骸列件/{f=1}' "$ROOT/scripts/dw05/dw05-backup.sh"
} > "$T/m-leftover.sh"
chmod +x "$T/m-leftover.sh"
echo "（换后 sh -n 语法自检：$(sh -n "$T/m-leftover.sh" 2>&1 && echo 过)）"
expect_red leftover-list-reverted '残骸列件换回旧写法（ls 的退出码没人判、stderr 丢掉）' \
  "$SELF" --backup-script "$T/m-leftover.sh"

python3 -I - "$ROOT/scripts/dw05/dw05-backup.sh" "$T/m-retain.sh" <<'PYRETAIN'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding="utf-8").read()
a = '''case "$RETAIN" in
  ''|*[!0-9]*)'''
assert t.count(a) == 1, "锚点没匹到（%d 处），这一刀没有读数" % t.count(a)
b = '''case "$RETAIN" in
  __这一档已被变异摘掉__)'''
open(dst, "w", encoding="utf-8").write(t.replace(a, b))
PYRETAIN
chmod +x "$T/m-retain.sh"
echo "（摘掉 --retain 取值闸之后 sh -n 语法自检：$(sh -n "$T/m-retain.sh" 2>&1 && echo 过)）"
expect_red retain-check-removed '摘掉 --retain 的取值闸（--retain 14d 之下 Illegal number 而整条仍 rc=0）' \
  "$SELF" --backup-script "$T/m-retain.sh"

python3 -I - "$ROOT/scripts/dw05/dw05-backup.sh" "$T/m-stamp.sh" <<'PYSTAMP'
import sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding="utf-8").read()
a = 'if [ -z "$STAMP" ]; then'
assert t.count(a) == 1, "锚点没匹到（%d 处），这一刀没有读数" % t.count(a)
b = 'if false; then   # 这一档已被变异摘掉'
open(dst, "w", encoding="utf-8").write(t.replace(a, b))
PYSTAMP
chmod +x "$T/m-stamp.sh"
echo "（摘掉时间戳闸之后 sh -n 语法自检：$(sh -n "$T/m-stamp.sh" 2>&1 && echo 过)）"
expect_red stamp-check-removed '摘掉时间戳闸（date 无输出时件名成 hub-.db 而整条仍 rc=0）' \
  "$SELF" --backup-script "$T/m-stamp.sh"

echo "== 发信号先核身份那五把（只跑身份那一组）=="
mkdir -m 0700 "$T/kit"
write_signal_kit "$T/kit"
for part in exe start cmd token; do
  grep -v "# IDENTITY:$part\$" "$T/kit/fire.py" > "$T/m-fire-$part.py"
  echo "（摘掉 $part 那一行：少了 $(($(wc -l < "$T/kit/fire.py") - $(wc -l < "$T/m-fire-$part.py"))) 行）"
  expect_red "fire-skips-$part" "发信号前不核 $part 这一项，只错这一项的诱饵必被误伤" "$SELF" --identity-only --fire "$T/m-fire-$part.py"
done
printf 'import os, signal, sys\nos.kill(os.getppid(), signal.Signals["SIG" + sys.argv[2]])\n' > "$T/m-fire-parent.py"
expect_red fire-at-parent '换回按父进程发信号（本条之前的写法）' "$SELF" --identity-only --fire "$T/m-fire-parent.py"
# 空刀五种形态：什么核对都没摘，只是没走到（或多了一句注释）。五把刀一把都不许认它
fire_null_bad=""
for shape in exit-0 exit-9 exit-12 kill-self comment; do
  case "$shape" in
    exit-0) null_line='raise SystemExit(0)' ;;
    exit-9) null_line='raise SystemExit(9)' ;;
    exit-12) null_line='raise SystemExit(12)' ;;
    kill-self) null_line='import os; os.kill(os.getpid(), 15)' ;;
    comment) null_line='# 什么都没摘' ;;
  esac
  { printf '%s\n' "$null_line"; cat "$T/kit/fire.py"; } > "$T/n-fire-$shape.py"
  null_rc=0
  "$SELF" --identity-only --fire "$T/n-fire-$shape.py" > "$T/n-fire-$shape.out" 2>&1 || null_rc=$?
  for kn in fire-skips-exe fire-skips-start fire-skips-cmd fire-skips-token fire-at-parent; do
    if knife_holds "$kn" "$T/n-fire-$shape.out" "$null_rc"; then fire_null_bad="$fire_null_bad $shape→$kn"; fi
  done
  if [ "$shape" = comment ]; then want_null=0; else want_null=1; fi
  if [ "$null_rc" -ne "$want_null" ]; then fire_null_bad="$fire_null_bad $shape(rc=$null_rc，期望 $want_null)"; fi
done
if [ -z "$fire_null_bad" ]; then
  echo "SELFTEST_OK meta=fire-null-rejected（五种空刀没有一把刀认它；前四种判红在「真目标没收到信号」，只加注释的照样绿）"
else
  echo "SELFTEST_FAIL meta=fire-null-rejected 这几格不对：$fire_null_bad" >&2
  fail_st=1
fi

# ---------------------------------------------------------------- 元测
echo "== 元测一：空刀元测（把空刀的输出喂给每一把刀的同一个判定入口）=="
meta1_bad=""
for kn in $KNIFE_NAMES; do
  if knife_holds "$kn" "$T/empty.out" "$empty_rc"; then
    meta1_bad="$meta1_bad $kn"
  fi
done
if [ -z "$meta1_bad" ]; then
  echo "SELFTEST_OK meta=empty-knife-rejected（$(nb_count "$(printf '%s\n' $KNIFE_NAMES)") 把刀，没有一把认空刀为通过。空刀那一跑 rc=$empty_rc，FAIL 行 $(nb_count "$(grep '^FAIL' "$T/empty.out" || true)") 条 —— 只看「有没有红」的写法会把空刀认成通过）"
else
  echo "SELFTEST_FAIL meta=empty-knife-rejected 这几把刀把空刀认成了通过：$meta1_bad" >&2
  fail_st=1
fi

echo "== 元测二：删行元测（把判定入口里的断言整行删掉，再真的跑一遍）=="
#    做法：对每条带 `# ASSERT:` 标记的断言，造一份删掉它的副本，
#    再用 `--eval-knife` 把一份**已经录下来的输出**喂给那份副本的判定入口，看判定翻不翻面。
meta2_bad=""
for tag in rc must mustnot; do
  python3 -I - "$SELF" "$T/cut-$tag.sh" "$tag" <<'PYCUT'
import sys
src, dst, tag = sys.argv[1], sys.argv[2], sys.argv[3]
keep, removed = [], 0
for line in open(src, encoding="utf-8").read().split("\n"):
    if line.rstrip().endswith("# ASSERT:" + tag):
        removed += 1
        continue
    keep.append(line)
open(dst, "w", encoding="utf-8").write("\n".join(keep))
print("cut_lines=%d" % removed)
PYCUT
  chmod +x "$T/cut-$tag.sh"
  # 挑一份「只违反这一条」的读数：
  #   rc      → 原件那一份输出（rc=0、没有那几句判词）配 rc=0
  #   must    → 原件那一份输出配一个非零 rc（判词不在，但 rc 条件满足）
  #   mustnot → 空刀那一份输出（rc 非零、判词在、但对照组那条红也在）
  case "$tag" in
    rc)      ev_out="$T/source-gate-removed.out"; ev_rc=0; ev_knife=source-gate-removed ;;
    must)    ev_out="$T/pristine.out"; ev_rc=9;  ev_knife=source-gate-removed ;;
    mustnot) ev_out="$T/empty.out";    ev_rc=9;  ev_knife=source-gate-removed ;;
  esac
  keep_v="$("$SELF" --eval-knife "$ev_knife" "$ev_out" "$ev_rc" 2>&1 | tail -1)"
  cut_v="$(sh "$T/cut-$tag.sh" --eval-knife "$ev_knife" "$ev_out" "$ev_rc" 2>&1 | tail -1)"
  if [ "$keep_v" = "knife_verdict=FAIL" ] && [ "$cut_v" = "knife_verdict=PASS" ]; then
    echo "SELFTEST_OK meta=assertion-line-load-bearing[$tag]（把 \`# ASSERT:$tag\` 那一行整行删掉：同一份读数在原件上判 FAIL、在删掉之后判 PASS —— 这一行承重）"
  else
    meta2_bad="$meta2_bad $tag(原件=$keep_v 删后=$cut_v)"
  fi
done
if [ -n "$meta2_bad" ]; then
  echo "SELFTEST_FAIL meta=assertion-line-load-bearing 这几条断言整行删掉之后判定没翻面（＝恒真）：$meta2_bad" >&2
  fail_st=1
fi

echo "== 正例 =="
"$SELF"
exit "$fail_st"
