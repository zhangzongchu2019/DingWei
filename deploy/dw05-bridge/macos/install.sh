#!/bin/sh
# DingWei 0.5 bridge 常驻体 · macOS 基线安装（LaunchAgent，全程不提权）。
#
# 本脚本是 dw05-install-residency 这条能力在 macOS 上的安装件，被测判据见
# openspec/changes/dingwei-05-macos-residency/specs/dw05-install-residency/spec.md，
# 核它的判据由私有侧承，见 docs/criteria-private-side.md。
#
# 口径（不得改动而不同步改规格）：
#   - 常驻方式固定为 LaunchAgent（DW_RESIDENCY_MODE=agent），落点在用户自己的 ~/Library/LaunchAgents。
#     要「无人登录时也在线」须另装 LaunchDaemon（需要管理员），本脚本不做、也不提示可以这样做。
#   - 目录 0700、文件 0600，**显式 chmod 后回读核对**，不依赖调用方 umask；回读不符即拒，不默默改。
#   - token 目录 MUST 被 tmutil 显式排除在 Time Machine 之外；tmutil 不可用或排除失败即拒绝完成安装。
#   - 全程不调用 sudo；以 root 运行即拒。
#
# 用法:
#   ./install.sh --bridge-bin <常驻体可执行路径> [--no-load]
#   ./install.sh --perm-only            只建目录与文件并核权限位（不碰 Time Machine、不写 plist、不 load）
#   ./install.sh --verify-perms         只回读现有目录与文件的权限位
#
# 环境变量:
#   DW_BRIDGE_HOME  覆盖家目录（仅供校验与演练；默认 $HOME）
#
# 退出码: 0 成功；2 用法或提权；3 tmutil 不可用；4 Time Machine 排除失败；
#        5 权限位不符；6 launchctl 失败；7 plist 写入失败。
set -u

# ---- 单一声明处------------------
DW_RESIDENCY_MODE=agent
DW_LABEL=dev.dingwei.bridge
DW_DIR_MODE=700
DW_FILE_MODE=600
DW_PLIST_MODE=644
DW_HOME="${DW_BRIDGE_HOME:-$HOME}"
DW_STATE_DIR="${DW_HOME}/Library/Application Support/dingwei-bridge"
DW_TOKEN_DIR="${DW_STATE_DIR}/token"
DW_TOKEN_FILE="${DW_TOKEN_DIR}/bridge-token"
DW_LOG_DIR="${DW_HOME}/Library/Logs/dingwei-bridge"
DW_AGENT_DIR="${DW_HOME}/Library/LaunchAgents"
DW_AGENT_PLIST="${DW_AGENT_DIR}/${DW_LABEL}.plist"
DW_TM_EXCLUSIONS="${DW_TOKEN_DIR}
${DW_STATE_DIR}"
# ---------------------------------------------------------------------------

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
TEMPLATE="${SCRIPT_DIR}/${DW_LABEL}.plist.tmpl"

MODE=install
BRIDGE_BIN=""
DO_LOAD=yes

while [ $# -gt 0 ]; do
  case "$1" in
    --perm-only) MODE=perm-only; shift ;;
    --verify-perms) MODE=verify-perms; shift ;;
    --no-load) DO_LOAD=no; shift ;;
    --bridge-bin) BRIDGE_BIN="${2:-}"; shift 2 ;;
    -h|--help) sed -n '1,30p' "$0"; exit 0 ;;
    *) printf '未知参数: %s\n' "$1" >&2; exit 2 ;;
  esac
done

die() { printf 'INSTALL_FAIL rc=%s %s\n' "$1" "$2" >&2; exit "$1"; }
log() { printf '%s\n' "$*"; }

# 参数校验在动任何东西之前做：参数不全时 MUST 零副作用——不建目录、不建文件、
# 不碰 Time Machine、不写 plist（判据 DW05-IN-003-S06）。
if [ "$MODE" = install ]; then
  [ -n "$BRIDGE_BIN" ] || die 2 "install 模式必须给 --bridge-bin 常驻体可执行路径（此前未落任何副作用）"
fi

# 八进制权限位：macOS 用 BSD 的 stat -f，别的系统回落 GNU 的 stat -c。
file_mode() {
  m="$(stat -f '%Lp' "$1" 2>/dev/null)"
  case "$m" in ''|*[!0-7]*) m="$(stat -c '%a' "$1" 2>/dev/null)" ;; esac
  printf '%s' "${m:-???}"
}

# 不提权：以 root 跑会让「全程不提权」这条判据失去意义，直接拒。
if [ "$(id -u)" = "0" ]; then
  die 2 "以 root 运行被拒：基线安装全程不提权（判据 DW05-IN-001-S01/S02，macOS 落点 DW05-IN-003）"
fi

ensure_dir() { # ensure_dir <path>
  mkdir -p "$1" || die 5 "建目录失败: $1"
  chmod "$DW_DIR_MODE" "$1" || die 5 "chmod 目录失败: $1"
}

ensure_file() { # ensure_file <path>  只在不存在时创建空文件，内容由常驻体自己写
  if [ ! -e "$1" ]; then
    touch "$1" || die 5 "建文件失败: $1"
  fi
  chmod "$DW_FILE_MODE" "$1" || die 5 "chmod 文件失败: $1"
}

verify_modes() { # 回读核对；不符即拒，MUST NOT 悄悄改
  rc=0
  for d in "$DW_STATE_DIR" "$DW_TOKEN_DIR" "$DW_LOG_DIR"; do
    got="$(file_mode "$d")"
    if [ "$got" = "$DW_DIR_MODE" ]; then
      log "PERM_OK dir ${got} ${d}"
    else
      printf 'PERM_BAD dir want=%s got=%s %s\n' "$DW_DIR_MODE" "$got" "$d" >&2
      rc=5
    fi
  done
  got="$(file_mode "$DW_TOKEN_FILE")"
  if [ "$got" = "$DW_FILE_MODE" ]; then
    log "PERM_OK file ${got} ${DW_TOKEN_FILE}"
  else
    printf 'PERM_BAD file want=%s got=%s %s\n' "$DW_FILE_MODE" "$got" "$DW_TOKEN_FILE" >&2
    rc=5
  fi
  [ "$rc" = "0" ] || die 5 "权限位回读不符（判据 DW05-IN-004-S01/S02）"
}

make_paths() {
  ensure_dir "$DW_STATE_DIR"
  ensure_dir "$DW_TOKEN_DIR"
  ensure_dir "$DW_LOG_DIR"
  ensure_file "$DW_TOKEN_FILE"
}

exclude_from_time_machine() {
  command -v tmutil >/dev/null 2>&1 || \
    die 3 "tmutil 不可用，无法把 token 目录排除在 Time Machine 之外（判据 DW05-IN-002-S02/S05）"
  printf '%s\n' "$DW_TM_EXCLUSIONS" | while IFS= read -r p; do
    [ -n "$p" ] || continue
    tmutil addexclusion "$p" >/dev/null 2>&1 || exit 4
    out="$(tmutil isexcluded "$p" 2>/dev/null)"
    case "$out" in
      *'[Excluded]'*) printf 'TM_EXCLUDED %s\n' "$p" ;;
      *) printf 'TM_NOT_EXCLUDED %s -> %s\n' "$p" "${out:-空}" >&2; exit 4 ;;
    esac
  done || die 4 "Time Machine 排除失败：拒绝完成安装（判据 DW05-IN-002-S05）"
}

write_plist() {
  # --bridge-bin 已在开头校验过（零副作用那一条），这里只管模板与落位。
  [ -f "$TEMPLATE" ] || die 7 "找不到模板: $TEMPLATE"
  ensure_dir "$DW_AGENT_DIR"
  tmp="${DW_AGENT_PLIST}.tmp.$$"
  sed -e "s|@@BRIDGE_BIN@@|${BRIDGE_BIN}|g" -e "s|@@LOG_DIR@@|${DW_LOG_DIR}|g" "$TEMPLATE" > "$tmp" || die 7 "写 plist 失败"
  mv "$tmp" "$DW_AGENT_PLIST" || die 7 "落位 plist 失败"
  chmod "$DW_PLIST_MODE" "$DW_AGENT_PLIST" || die 7 "chmod plist 失败"
  log "PLIST_INSTALLED mode=${DW_RESIDENCY_MODE} ${DW_AGENT_PLIST}"
}

load_agent() {
  command -v launchctl >/dev/null 2>&1 || die 6 "launchctl 不可用"
  uid="$(id -u)"
  launchctl bootout "gui/${uid}/${DW_LABEL}" >/dev/null 2>&1
  launchctl bootstrap "gui/${uid}" "$DW_AGENT_PLIST" || die 6 "launchctl bootstrap 失败"
  launchctl enable "gui/${uid}/${DW_LABEL}" || die 6 "launchctl enable 失败"
  log "AGENT_LOADED gui/${uid}/${DW_LABEL}"
}

case "$MODE" in
  perm-only)
    make_paths
    verify_modes
    log "PERM_ONLY_OK residency=${DW_RESIDENCY_MODE}"
    ;;
  verify-perms)
    verify_modes
    log "VERIFY_PERMS_OK"
    ;;
  install)
    make_paths
    verify_modes
    exclude_from_time_machine
    write_plist
    if [ "$DO_LOAD" = yes ]; then load_agent; else log "AGENT_LOAD_SKIPPED --no-load"; fi
    log "INSTALL_OK residency=${DW_RESIDENCY_MODE} admin=not-required"
    log "提示: 本基线是「登录期间在线」。这台机器重启之后，在有人交互登录之前本常驻体不会运行；"
    log "      需要无人值守常驻，要另装 LaunchDaemon（需要管理员），本脚本不做。"
    ;;
esac
exit 0
