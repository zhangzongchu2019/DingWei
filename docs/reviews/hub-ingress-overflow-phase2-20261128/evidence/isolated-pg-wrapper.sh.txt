#!/bin/sh
exec /tmp/hio-pgtest-real -cache-root /home/dev/.embedded-postgres-go -stale-cutoff 0 "$@"
