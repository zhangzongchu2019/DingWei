#!/bin/bash
GOROOT=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64
W=/home/is3/dw-gcaa
E=/tmp/gcaa-evidence
cd "$W"
run() {
  env -i PATH="$GOROOT/bin:/usr/local/bin:/usr/bin:/bin" GOROOT="$GOROOT" \
    GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go \
    GOPROXY=https://goproxy.cn,direct GOSUMDB=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOMAXPROCS=2 \
    TMPDIR=/tmp TZ=UTC LANG=C.UTF-8 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
    HOME=/tmp/gcaa-home bash -c "$1"
}
echo "FOCUSED_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
run "cd $W && go test -count=1 -p 1 -timeout=20m -v -run 'TestGroupLeaderOnlyCommunicationAndBypass|TestMemStoreContract' ./internal/identity/" > "$E/focused-identity-mem.log" 2>&1
echo "IDENTITY_MEM_RC=$?"
run "cd $W && go test -count=1 -p 1 -timeout=20m -v -run 'TestPGStoreContract' ./internal/identity/" > "$E/focused-identity-pg.log" 2>&1
echo "IDENTITY_PG_RC=$?"
run "cd $W && go test -count=1 -p 1 -timeout=20m -v -run 'TestExternalGroupsLegacyAndDirectShareLeaderOnlyGuardPG|TestExternalGroupsAnyAllowPerGroupPG|TestExternalGroupsTenantAndLeaderOnlyRemainHardBoundariesPG' ./internal/extseat/" > "$E/focused-extseat.log" 2>&1
echo "EXTSEAT_RC=$?"
run "cd $W && go test -count=1 -p 1 -timeout=20m -v -run 'TestNewPlatformDirectoryLeaderOnlyAndReplacement|TestNewPlatformDirectoryAnyAllowVisibilitySync' ./internal/m8/" > "$E/focused-m8.log" 2>&1
echo "M8_RC=$?"
echo "FOCUSED_DONE_UTC=$(date -u +%FT%TZ)"
