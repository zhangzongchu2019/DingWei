#!/bin/sh
bundle=/home/dev/.cache/ms-playwright/webkit-2359/minibrowser-wpe
export WEBKIT_FORCE_COMPLEX_TEXT=1
export WEBKIT_EXEC_PATH="$bundle/bin"
export WEBKIT_INJECTED_BUNDLE_PATH="$bundle/lib"
export WEBKIT_INSPECTOR_RESOURCES_PATH="$bundle/share"
export LD_LIBRARY_PATH="$bundle/lib:$bundle/sys/lib:/tmp/coder56-webkit-libs/root/usr/lib/x86_64-linux-gnu:${LD_LIBRARY_PATH:-}"
export __EGL_VENDOR_LIBRARY_FILENAMES=/tmp/coder56-webkit-libs/root/usr/share/glvnd/egl_vendor.d/50_mesa.json
export LIBGL_DRIVERS_PATH=/tmp/coder56-webkit-libs/root/usr/lib/x86_64-linux-gnu/dri
export LIBGL_ALWAYS_SOFTWARE=1
exec "$bundle/bin/MiniBrowser" "$@"
