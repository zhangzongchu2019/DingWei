#!/bin/sh
set -eu
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
if [ -d "$script_dir/factory/sessionhelper" ]; then script_dir="$script_dir/factory"; fi
PYTHONPATH=$script_dir
SH_PROFILE=external
export SH_PROFILE PYTHONPATH
exec python3 -m sessionhelper "$@"
