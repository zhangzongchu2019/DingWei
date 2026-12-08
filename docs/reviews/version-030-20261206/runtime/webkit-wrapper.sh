#!/usr/bin/env bash
WK=/home/is3/.cache/ms-playwright/webkit-2035/minibrowser-wpe
LOCAL=/tmp/k31-wk-libs/root/usr/lib/x86_64-linux-gnu
TLS=/tmp/k31-wk-tls/root/usr/lib/x86_64-linux-gnu
export WEBKIT_EXEC_PATH="$WK/bin"
export WEBKIT_INJECTED_BUNDLE_PATH="$WK/lib"
export LD_LIBRARY_PATH="$WK/lib:$WK/sys/lib:$TLS:$LOCAL${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
export GST_PLUGIN_PATH="$LOCAL/gstreamer-1.0${GST_PLUGIN_PATH:+:$GST_PLUGIN_PATH}"
export GST_PLUGIN_SYSTEM_PATH="$LOCAL/gstreamer-1.0${GST_PLUGIN_SYSTEM_PATH:+:$GST_PLUGIN_SYSTEM_PATH}"
export GIO_EXTRA_MODULES=/tmp/k31-wk-tls/gio
export LIBGL_ALWAYS_SOFTWARE=1
export __EGL_VENDOR_LIBRARY_FILENAMES=/tmp/k31-wk-libs/root/usr/share/glvnd/egl_vendor.d/50_mesa.json
exec "$WK/bin/MiniBrowser" "$@"
