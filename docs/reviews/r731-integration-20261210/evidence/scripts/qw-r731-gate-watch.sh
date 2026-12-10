#!/bin/bash
META=/tmp/qw-r731-fullgate/fullgate.meta
BODY=/home/is3/outbox/qw-r731-gate-wake.txt
RID=qw-r731-gate-wake-20261210
send_wake() {
  cd /home/is3/dingwei || return 1
  python3 "$HOME/.dingwei/send.py" qwen38mvb4.zzc --request-id "$RID" --file "$BODY"
}
for i in $(seq 1 720); do
  if grep -qE "FULLGATE_DONE|DIRTY_TREE_ABORT" "$META" 2>/dev/null; then
    send_wake; exit 0
  fi
  if ! pgrep -f "bash /tmp/qw-r731-fullgate.sh" >/dev/null 2>&1; then
    send_wake; exit 0
  fi
  sleep 60
done
send_wake
