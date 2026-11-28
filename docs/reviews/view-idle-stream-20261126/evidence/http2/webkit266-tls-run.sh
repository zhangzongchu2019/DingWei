#!/bin/sh
export GIO_EXTRA_MODULES=/tmp/coder-view-idle-h2-tls/gio
export GIO_USE_TLS=gnutls
export GIO_MODULE_DIR=/tmp/coder-view-idle-h2-tls/gio
export G_MESSAGES_DEBUG=all
exec /tmp/coder-mobile2-followup-20261122/webkit266-run.sh "$@"
