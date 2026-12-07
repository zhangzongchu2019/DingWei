#!/bin/sh
# First-install TOFU template; the release renderer embeds same-SOURCE verifier code.
set -eu
printf '%s\n' '首次安装信任下载源，若下载源已失陷则首次安装不设防' >&2
printf '%s\n' '可选加固：先从独立可信公告核验安装入口摘要，再执行' >&2
command -v python3 >/dev/null 2>&1 || { printf '%s\n' 'prerequisite_unavailable: Python 3.9+' >&2; exit 1; }
python3 - "$@" <<'DW_LITE_BOOTSTRAP_PYTHON'
# DW_LITE_RENDERED_BODY
raise SystemExit("installer_template_requires_release_rendering")
DW_LITE_BOOTSTRAP_PYTHON
