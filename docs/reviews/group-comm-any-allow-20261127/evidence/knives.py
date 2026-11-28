import subprocess, sys, os, time
W="/home/is3/dw-gcaa"; E="/tmp/gcaa-evidence"
GOROOT="/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64"
ENV=dict(os.environ)
ENV.update({
 "PATH":GOROOT+"/bin:/usr/local/bin:/usr/bin:/bin","GOROOT":GOROOT,
 "GOCACHE":"/home/is3/.cache/go-build","GOMODCACHE":"/home/is3/go/pkg/mod","GOPATH":"/home/is3/go",
 "GOPROXY":"https://goproxy.cn,direct","GOSUMDB":"off","GOFLAGS":"-mod=readonly","GOTOOLCHAIN":"local",
 "GOMAXPROCS":"2","TMPDIR":"/tmp","TZ":"UTC","LANG":"C.UTF-8",
 "HUB_TEST_PG_STRICT":"1","HUB_TEST_PG_SKIP_OK":"0","HOME":"/tmp/gcaa-home",
})
# strip inherited vars not in the proven set
for k in list(ENV):
    if k not in {"PATH","GOROOT","GOCACHE","GOMODCACHE","GOPATH","GOPROXY","GOSUMDB","GOFLAGS","GOTOOLCHAIN","GOMAXPROCS","TMPDIR","TZ","LANG","HUB_TEST_PG_STRICT","HUB_TEST_PG_SKIP_OK","HOME"}:
        del ENV[k]

G="internal/identity/group.go"; C="internal/identity/communication.go"
KNIVES=[
 ("K1_internal_revert_continue", G,
  "\t\tif g.LeaderOnly && source.ID != g.LeaderAgentID && target.ID != g.LeaderAgentID {\n\t\t\tcontinue\n\t\t}",
  "\t\tif g.LeaderOnly && source.ID != g.LeaderAgentID && target.ID != g.LeaderAgentID {\n\t\t\treturn false, nil\n\t\t}",
  "go test -count=1 -p 1 -timeout=10m -run 'TestGroupLeaderOnlyCommunicationAndBypass|TestMemStoreContract/G_group_communication_any_allow_per_group' ./internal/identity/"),
 ("K2_external_revert_continue", C,
  "\t\t\tif leaderOnly && sourceID != leader && targetID != leader {\n\t\t\t\tcontinue\n\t\t\t}",
  "\t\t\tif leaderOnly && sourceID != leader && targetID != leader {\n\t\t\t\treturn out, deny\n\t\t\t}",
  "go test -count=1 -p 1 -timeout=10m -run 'TestExternalGroupsAnyAllowPerGroupPG|TestExternalGroupsLegacyAndDirectShareLeaderOnlyGuardPG' ./internal/extseat/"),
 ("K3_external_no_leader_only_constraint", C,
  "\t\t\tif leaderOnly && sourceID != leader && targetID != leader {\n\t\t\t\tcontinue\n\t\t\t}",
  "\t\t\tif leaderOnly && sourceID != leader && targetID != leader {\n\t\t\t\t_ = leaderOnly\n\t\t\t}",
  "go test -count=1 -p 1 -timeout=10m -run 'TestExternalGroupsTenantAndLeaderOnlyRemainHardBoundariesPG|TestExternalGroupsAnyAllowPerGroupPG' ./internal/extseat/"),
 ("K4_external_ref_not_pinned", C,
  "\t\t\tif selected == \"\" && (choice.Mode == \"direct\" || choice.Ref == ref) {",
  "\t\t\tif selected == \"\" {",
  "go test -count=1 -p 1 -timeout=10m -run 'TestExternalGroupsAnyAllowPerGroupPG' ./internal/extseat/"),
 ("K5_internal_no_leader_exemption", G,
  "\t\tif g.LeaderOnly && source.ID != g.LeaderAgentID && target.ID != g.LeaderAgentID {",
  "\t\tif g.LeaderOnly {",
  "go test -count=1 -p 1 -timeout=10m -run 'TestGroupLeaderOnlyCommunicationAndBypass|TestMemStoreContract/G_group_communication_any_allow_per_group' ./internal/identity/"),
 ("K6_external_no_leader_exemption", C,
  "\t\t\tif leaderOnly && sourceID != leader && targetID != leader {",
  "\t\t\tif leaderOnly {",
  "go test -count=1 -p 1 -timeout=10m -run 'TestExternalGroupsAnyAllowPerGroupPG' ./internal/extseat/"),
 ("K7_recheck_drifts_to_direct", C,
  "extshared.Routing{Mode: \"group\", Kind: previous.Kind, Ref: previous.Ref}",
  "extshared.Routing{Mode: \"direct\"}",
  "go test -count=1 -p 1 -timeout=10m -run 'TestExternalGroupsAnyAllowPerGroupPG' ./internal/extseat/"),
]
def mutate(path, old, new):
    p=os.path.join(W,path); s=open(p).read()
    n=s.count(old)
    assert n==1, f"{path}: expected 1 occurrence got {n}"
    open(p,"w").write(s.replace(old,new)); return s
def restore(path, orig):
    open(os.path.join(W,path),"w").write(orig)
results=[]
for label,path,old,new,cmd in KNIVES:
    orig=mutate(path,old,new)
    log=os.path.join(E,f"knife-{label}.log")
    t=time.time()
    with open(log,"w") as f:
        rc=subprocess.call(["bash","-c",f"cd {W} && {cmd}"],env=ENV,stdout=f,stderr=subprocess.STDOUT)
    dt=time.time()-t
    restore(path,orig)
    # capture first failing assertion line
    fail=""
    for line in open(log):
        if "_test.go:" in line and ("Fatal" in line or "leader" in line.lower() or "allow" in line.lower() or "Ref" in line or "grant" in line.lower() or "director" in line.lower() or "mention" in line.lower() or "bypass" in line.lower() or "policy" in line.lower() or "drift" in line.lower()):
            fail=line.strip(); break
    if not fail:
        for line in open(log):
            if "_test.go:" in line:
                fail=line.strip(); break
    results.append((label,rc,round(dt,1),fail))
    print(f"{label} rc={rc} dt={dt:.1f}s :: {fail}",flush=True)
with open(os.path.join(E,"knives-summary.txt"),"w") as f:
    for label,rc,dt,fail in results:
        f.write(f"{label}\trc={rc}\tdt={dt}s\t{fail}\n")
print("KNIVES_DONE",flush=True)
