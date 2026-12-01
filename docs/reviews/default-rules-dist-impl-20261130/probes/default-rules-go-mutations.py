from pathlib import Path
import sys
import subprocess,json,re,hashlib,datetime
root=Path('/tmp/wt-coder-drd-go-mutations-20261130');out=Path('/tmp/default-rules-dist-gates/'+('go-mutations-case-sensitive' if '--case-sensitive-only' in sys.argv else 'go-mutations-reserved-v2' if '--reserved-only' in sys.argv else 'go-mutations'));out.mkdir(exist_ok=True)
source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
probe=root/'internal/defaultrules/review_probe_test.go'
probe_text='''package defaultrules
import("context";"errors";"testing";"time")
func TestReviewCurrentGroupAuthority(t *testing.T){
 s,a:=pgStore(t);peer:=seedPeer(t,s,a);ctx:=context.Background();now:=time.Now();v:=sample(t)
 for _,scope:=range []string{"platform","group:alpha"}{if _,e:=s.Publish(ctx,a,scope,v,0,"synthetic-approval",now);e!=nil{t.Fatal(e)}}
 if _,e:=s.Pool.Exec(ctx,a,`DELETE FROM np_group_member WHERE code='alpha' AND agent_id='ag-peer'`);e!=nil{t.Fatal(e)}
 r,e:=NewResolver(s,"https://fixture.invalid",a.Org(),nil);if e!=nil{t.Fatal(e)}
 if _,e=r.Get(ctx,peer,Selection{ProjectRef:"group:alpha"});!errors.Is(e,ErrScope){t.Fatal("DRD_CURRENT_SCOPE: removed member could read an existing published group snapshot")}
}
func TestReviewUnknownErrorDoesNotPublishPrivateDetail(t *testing.T){
 if FixedCode(errors.New("SYNTHETIC_PRIVATE_BODY_PATH_CREDENTIAL_MARKER"))!="unavailable"{t.Fatal("DRD_PRIVATE_DIAGNOSTIC: unknown error text escaped fixed error codes")}
}
'''
assert not probe.exists();probe.write_text(probe_text)
G=lambda test,pkg='./internal/defaultrules':['go','test',pkg,'-count=1','-v','-run','^'+test+'$']
cases=[
 ('publisher-role','DRD-001','internal/defaultrules/store.go','func publisher(ctx context.Context, tx repo.Tx, a repo.AccessCtx, scope string) error {','func publisher(ctx context.Context, tx repo.Tx, a repo.AccessCtx, scope string) error {\n if a.Principal()!="" { return nil }',G('TestPGScopesCurrentRolesAndRevocation'),'member published'),
 ('activation-cas','DRD-001','internal/defaultrules/store.go','if current != expectedSeq {','if false && current != expectedSeq {',G('TestPGImmutableActivationCASRollbackAndPinnedRead'),'stale CAS accepted'),
 ('immutable-release','DRD-001','internal/store/migrate/migrations/0120_default_rules_distribution.sql','CREATE TRIGGER np_rules_release_immutable BEFORE UPDATE OR DELETE','CREATE TRIGGER np_rules_release_immutable BEFORE DELETE',G('TestPGImmutableActivationCASRollbackAndPinnedRead'),'immutable release was rewritten'),
 ('current-group-authority','DRD-002/007','internal/defaultrules/resolver.go','if _, ok := p.Groups[project]; !ok {','if _, ok := p.Groups[project]; false && !ok {',G('TestReviewCurrentGroupAuthority'),'DRD_CURRENT_SCOPE'),
 ('overlay-conflict','DRD-007','internal/defaultrules/resolver.go','if active {\n\t\t\t\t\tif chosen != "" {','if active {\n\t\t\t\t\tif false && chosen != "" {',G('TestResolverOverlayConflictExplicitProjectAndExactComposite'),'multiple overlays arbitrarily selected'),
 ('exact-mcp-pin','DRD-005','internal/mcpgw/default_rules.go','offer, e := g.cfg.Rules.Get(ctx, a, q)','offer, e := g.cfg.Rules.Get(ctx, a, defaultrules.Selection{})',G('TestRulesBothCodecsKeepAuthPinMetadataAndBusinessBoundaries','./internal/mcpgw'),'DRD_MCP_EXACT_AUTH'),
 ('mcp-evidence-tier','DRD-006','internal/defaultrules/report.go','if source == "mcp" && v.Confidence != "none" {','if false && source == "mcp" && v.Confidence != "none" {',G('TestReportPinIsObservationNotNewestOrTransportProof'),'MCP self report became server load proof'),
 ('post-validation-capacity','DRD-006','internal/defaultrules/report.go','if _, exists := s.reports[key]; !exists && len(s.reports) >= 4096 {','if _, exists := s.reports[key]; false && !exists && len(s.reports) >= 4096 {',G('TestReportValidationCannotOverrunObservationCapacity'),'DRD_REPORT_CAPACITY'),
 ('fixed-private-error','DRD-009','internal/defaultrules/resolver.go','return ErrUnavailable.Error()','return err.Error()',G('TestReviewUnknownErrorDoesNotPublishPrivateDetail'),'DRD_PRIVATE_DIAGNOSTIC'),
 ('case-sensitive-keys','DRD-009','internal/defaultrules/snapshot.go','json.Unmarshal(raw, &value) != nil || checkFields(value, reflect.TypeOf(dst)) != nil','json.Unmarshal(raw, &value) != nil',G('TestRulesBothCodecsKeepAuthPinMetadataAndBusinessBoundaries','./internal/mcpgw'),'DRD_MCP_STRICT_ARGUMENTS'),
]
cases.append(('reserved-controls-off','DRD-002/008','internal/m8/default_rules.go','if h.DefaultRules == nil || c == nil || !c.defaultRulesV1 {\n\t\treturn true','if h.DefaultRules == nil || c == nil || !c.defaultRulesV1 {\n\t\treturn false',G('TestDefaultRulesHandshakeOffUnknownAndSharedKeyStayReserved','./internal/m8'),'DRD_RESERVED_OFF'))
if "--case-sensitive-only" in sys.argv:cases=[c for c in cases if c[0]=="case-sensitive-keys"]
if "--reserved-only" in sys.argv:cases=[c for c in cases if c[0]=="reserved-controls-off"]
rows=[]
try:
 for name,requirement,file,old,new,cmd,marker in cases:
  path=root/file;original=path.read_text();assert original.count(old)==1,(name,original.count(old));mutant=original.replace(old,new,1)
  d=out/name;d.mkdir(exist_ok=True);(d/'mutation.json').write_text(json.dumps(dict(source=source,file=file,old=old,new=new,command=cmd,extra_probe_sha256=hashlib.sha256(probe_text.encode()).hexdigest()),indent=2)+'\n')
  try:
   for phase in ['baseline','mutant','restored']:
    path.write_text(mutant if phase=='mutant' else original)
    start=datetime.datetime.now(datetime.timezone.utc).isoformat();r=subprocess.run(cmd,cwd=root,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(d/(phase+'.log')).write_text(r.stdout)
    row=dict(name=name,requirement=requirement,phase=phase,source=source,rc=r.returncode,marker=marker,marker_seen=marker in r.stdout,fail_names=re.findall(r'^--- FAIL: (\S+)',r.stdout,re.M),compile_error='[build failed]'in r.stdout,start=start,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),raw_sha256=hashlib.sha256(r.stdout.encode()).hexdigest());rows.append(row);(out/'RESULTS.json').write_text(json.dumps(rows,indent=2)+'\n')
    assert (r.returncode==1 and row['marker_seen'] and row['fail_names'] and not row['compile_error']) if phase=='mutant' else (r.returncode==0 and '=== RUN' in r.stdout),row
  finally:path.write_text(original)
  print(name,'0/1/0 business assertion',flush=True)
finally:
 (out/'extra-probe.go.txt').write_text(probe_text);probe.unlink()
assert not subprocess.check_output(['git','status','--porcelain'],cwd=root)
print('TOTAL '+str(len(cases))+' Go mutation cases')
