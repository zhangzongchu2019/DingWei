#!/bin/bash
set -u
cd /home/is3/dw-hide-dissolved
source /tmp/r65-env.sh
EV=/tmp/hide-dissolved-evidence
cp internal/identity/httpapi/httpapi.go /tmp/httpapi.go.bak
cp internal/identity/console_visibility.go /tmp/console_visibility.go.bak
restore(){ cp /tmp/httpapi.go.bak internal/identity/httpapi/httpapi.go; cp /tmp/console_visibility.go.bak internal/identity/console_visibility.go; }
mutate(){ python3 - "$1" "$2" "$3" <<'PY'
import sys
path, old, new = sys.argv[1], sys.argv[2], sys.argv[3]
text = open(path).read()
assert text.count(old) == 1, f"anchor count {text.count(old)} for {old!r}"
open(path, 'w').write(text.replace(old, new))
PY
}
runtests(){ go test ./internal/identity/ -run 'TestDissolvedTempGroupOnlyAgentIDsPG|TestConsoleAgentsEndpointHidesDissolvedPG' -count=1 -p 1 > "$1" 2>&1; echo "rc=$?"; }

echo "== knife go-hide-filter"
mutate internal/identity/httpapi/httpapi.go '		if hidden[ag.ID] {
			continue
		}
' ''
runtests $EV/go-hide-filter.log
restore

echo "== knife go-expiry-criterion"
mutate internal/identity/console_visibility.go 'AND (g.dissolved_at IS NOT NULL OR g.expires_at<=$2)' 'AND (g.dissolved_at IS NOT NULL OR g.expires_at<=$2 AND false)'
runtests $EV/go-expiry-criterion.log
restore

echo "== knife go-regular-group-guard"
mutate internal/identity/console_visibility.go '		  AND NOT EXISTS (SELECT 1 FROM np_group_member gm WHERE gm.agent_id=m.agent_id
		      AND NOT EXISTS (SELECT 1 FROM np_temp_group t WHERE t.code=gm.code))' ''
runtests $EV/go-regular-group-guard.log
restore

echo "== knife go-owner-scope"
mutate internal/identity/console_visibility.go 'a.owner_lc=$1' 'a.owner_lc<>$1'
runtests $EV/go-owner-scope.log
restore

echo "== restored green"
runtests $EV/go-restored-green.log
go test ./internal/identity/httpapi/ -run 'TestConsoleAgents' -count=1 > $EV/go-httpapi-restored.log 2>&1; echo "httpapi rc=$?"
