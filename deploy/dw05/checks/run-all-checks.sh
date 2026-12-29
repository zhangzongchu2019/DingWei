#!/bin/sh
# 0.5 容器制件的全部判据，一次跑完。
#
# 用法：
#   deploy/dw05/checks/run-all-checks.sh --self-test
#   deploy/dw05/checks/run-all-checks.sh --on-host
set -eu
cd "$(dirname "$0")/../../.."
ROOT="$(pwd)"
CHECKS="$ROOT/deploy/dw05/checks"
MODE=""
for a in "$@"; do
  case "$a" in
    --self-test) MODE=selftest ;;
    --on-host) MODE=host ;;
    *) echo "未知参数：$a" >&2; exit 2 ;;
  esac
done
[ -n "$MODE" ] || { echo "必须显式给 --self-test 或 --on-host" >&2; exit 2; }

if [ "$MODE" = host ] && [ ! -d "${DW05_RUNBOOK_DIR:-$ROOT/docs/runbooks}" ]; then
  echo "拒跑：--on-host 需要部署手册，先设 DW05_RUNBOOK_DIR" >&2; exit 2
fi

FAILED=""
LOG="$(mktemp "${TMPDIR:-/tmp}/dw05all.XXXXXX")"
trap 'rm -f -- "$LOG" "$LOG.one"' EXIT
run() {
  name="$1"; shift
  echo "======== $name"
  rc=0; "$@" > "$LOG.one" || rc=$?
  cat "$LOG.one"; cat "$LOG.one" >> "$LOG"
  if [ "$rc" -eq 0 ]; then
    echo "-------- $name rc=0"
  else
    echo "-------- $name rc=$rc" >&2
    FAILED="$FAILED $name"
  fi
}

python3 -B "$ROOT/tools/dw05-readings/source_digest.py" container start
need() {
  case ",${DW05_SELFTEST_FORCE_MISSING:-}," in
    *",$1,"*) ;;
    *) command -v "$1" >/dev/null 2>&1 && return 0 ;;
  esac
  case "$1" in ss) sk=SK-06 ;; *) sk=SK-07 ;; esac
  # 工具其实在、却走到这里，就不许跳：照跑。
  python3 "$ROOT/tests/dw05-acceptance/skips.py" allow "$sk" "$2" > "$LOG.one" || return 0
  cat "$LOG.one"; cat "$LOG.one" >> "$LOG"
  return 1
}

if [ "$MODE" = selftest ]; then
  run check-build-definition   sh "$CHECKS/check-build-definition.sh" --self-test
  run check-image-contents     sh "$CHECKS/check-image-contents.sh" --self-test
  run check-host-layout        sh "$CHECKS/check-host-layout.sh" --self-test
  run check-unit-contract      sh "$CHECKS/check-unit-contract.sh" --self-test
  if need ss check-loopback-only; then
    run check-loopback-only    sh "$CHECKS/check-loopback-only.sh" --self-test
  fi
  run check-nginx-include      sh "$CHECKS/check-nginx-include.sh" --self-test
  run check-rollback-runbook   sh "$CHECKS/check-rollback-runbook.sh" --self-test
  run check-backup-units       sh "$CHECKS/check-backup-units.sh" --self-test
  if need sqlite3 check-backup-snapshot; then
    run check-backup-snapshot  python3 -I "$CHECKS/check-backup-snapshot.py" --self-test
  fi
  run check-prelaunch          python3 "$CHECKS/check-prelaunch-checklist.py" --self-test
  run check-session-cookie     python3 "$CHECKS/check-session-cookie.py" --self-test
  run check-authz              python3 "$CHECKS/check-authz-not-cookie-only.py" --self-test
  if need sqlite3 restore-drill; then
    run restore-drill-green    sh "$ROOT/scripts/dw05/dw05-restore-drill.sh" --workdir "${TMPDIR:-/tmp}"
    echo "======== 两条备份变异（它们**必须**非零退出；在此处把「红」当成通过）"
    for m in cp-live-db existence-only; do
      if sh "$ROOT/scripts/dw05/dw05-restore-drill.sh" --workdir "${TMPDIR:-/tmp}" --mutation="$m" >/dev/null 2>"${TMPDIR:-/tmp}/dw05m-$m.err"; then
        echo "-------- mutation=$m 竟然绿了：判据失效" >&2
        FAILED="$FAILED restore-drill-mutation-$m"
      else
        # 🔴 不要在这里按字节截断（cut -c 在 C locale 下按字节切，会把一个 UTF-8 汉字劈成半个，
        #    下游按 utf-8 解码就会炸）。整行照原样打印。
        echo "-------- mutation=$m 按预期转红：$(grep '^FAIL' "${TMPDIR:-/tmp}/dw05m-$m.err" | head -1)"
      fi
      rm -f "${TMPDIR:-/tmp}/dw05m-$m.err"
    done
  fi
else
  run check-build-definition   sh "$CHECKS/check-build-definition.sh"
  run check-host-layout        sh "$CHECKS/check-host-layout.sh"
  run check-unit-contract-installed sh "$CHECKS/check-unit-contract.sh" \
      --unit /etc/systemd/system/dingwei-dw05-hub.service --image-env /etc/dingwei-dw05/image.env
  run check-unit-contract-effective sh "$CHECKS/check-unit-contract.sh" \
      --from-systemctl dingwei-dw05-hub.service
  run check-loopback-only      sh "$CHECKS/check-loopback-only.sh" --port 8905 --container dingwei-dw05-hub
  run check-nginx-include      sh "$CHECKS/check-nginx-include.sh"
  run check-rollback-runbook   sh "$CHECKS/check-rollback-runbook.sh"
  run check-backup-units       sh "$CHECKS/check-backup-units.sh" --service /etc/systemd/system/dingwei-dw05-backup.service --timer /etc/systemd/system/dingwei-dw05-backup.timer
  run check-prelaunch          python3 "$CHECKS/check-prelaunch-checklist.py"
  run check-session-cookie     python3 "$CHECKS/check-session-cookie.py"
  echo "======== 需要现场参数、本脚本不替你猜的两项"
  echo "  · check-image-contents.sh --rootfs DIR   （先 docker export 展开最终层；build-image.sh 里已串好）"
  echo "  · check-authz-not-cookie-only.py --base-url http://127.0.0.1:8905 --cookie ... --token ..."
  echo "    （需要一份真的会话 Cookie 与一枚带范围的令牌，不得把它们写进任何仓内文件）"
fi

python3 -B "$ROOT/tools/dw05-readings/source_digest.py" container end
python3 "$ROOT/tests/dw05-acceptance/skips.py" audit "$LOG" || FAILED="$FAILED skip-audit"
if [ -n "$FAILED" ]; then
  echo "RUN_ALL_CHECKS_RED:$FAILED" >&2
  exit 1
fi
echo "RUN_ALL_CHECKS_OK mode=$MODE"
