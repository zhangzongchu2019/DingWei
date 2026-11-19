import pathlib,json,subprocess,hashlib,datetime
A=pathlib.Path(__file__).parent;R=pathlib.Path.cwd();env=json.loads((A/'checkpoint2-mutation-env.json').read_text());records=json.loads((A/'checkpoint2-mutation-gates.json').read_text());cuts=json.loads((A/'checkpoint2-mutations.json').read_text())
def run(name,args):
 cmd=['go','test','-json','-count=1','-p','1','-timeout','5m']+args
 with (A/(name+'.jsonl')).open('w') as out:r=subprocess.run(cmd,env=env,stdout=out,stderr=subprocess.STDOUT)
 raw=(A/(name+'.jsonl')).read_bytes();events=[]
 for line in raw.splitlines():
  try:events.append(json.loads(line))
  except:pass
 fails=[x.get('Test') for x in events if x.get('Action')=='fail' and x.get('Test')]
 bad=any(x in raw for x in [b'[build failed]',b'panic:',b'undefined:',b'syntax error',b'test timed out'])
 rec={'name':name,'command':cmd,'rc':r.returncode,'fail':fails,'invalid_failure':bad,'sha256':hashlib.sha256(raw).hexdigest(),'utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'source':env['SOURCE_COMMIT']};records.append(rec);(A/'checkpoint2-mutation-gates.json').write_text(json.dumps(records,indent=2));return rec
cases=[
 ('C2-M01-http-role','internal/identity/httpapi/consent_targets.go','u.Type != identity.UserPlatformAdmin','false','./internal/identity/httpapi/','TestLiveTargetsHumanAdminBoundaryBeforePolicyProjection',''),
 ('C2-M02-http-bearer','internal/identity/httpapi/consent_targets.go','len(r.Header.Values("Authorization")) != 0','false','./internal/identity/httpapi/','TestLiveTargetsHumanAdminBoundaryBeforePolicyProjection',''),
 ('C2-M03-http-tenant','internal/identity/httpapi/consent_targets.go','r.PathValue("tenant") != a.ConsentTenant','false','./internal/identity/httpapi/','TestLiveTargetsHTTPTrustedTenantOriginCASAndFixedErrors',''),
 ('C2-M04-tx-admin','internal/consenttargets/store.go','if err := admin(ctx, tx, actor); err != nil {','if err := error(nil); err != nil {','./internal/consenttargets/','TestLiveTargetsRoleRecheckAndAuditFailClosed',''),
 ('C2-M05-tenant-read','internal/consenttargets/store.go','WHERE m.tenant_key=$1 ORDER BY m.position','WHERE $1::text IS NOT NULL ORDER BY m.position','./internal/consenttargets/','TestLiveTargetsTenantIsolationRevisionAndEmptyState',''),
 ('C2-M06-cap','internal/consenttargets/store.go','const MaxTargets = 64','const MaxTargets = 65','./internal/consenttargets/','TestLiveTargetsCapacityConstantAndAtomicRejection',''),
 ('C2-M07-seed','internal/consenttargets/store.go','if old.Initialized {','if false && old.Initialized {','./internal/consenttargets/','TestLiveTargetsSeedAtomicIdempotentAndDoesNotOverwriteAdmin',''),
 ('C2-M08-audit','internal/consenttargets/store.go','func audit(ctx context.Context, tx repo.Tx, actor, tenant, op, target string, old, next int64, reason string, at time.Time) error {','func audit(ctx context.Context, tx repo.Tx, actor, tenant, op, target string, old, next int64, reason string, at time.Time) error {\n if op == "replace" { return nil }','./internal/consenttargets/','TestLiveTargetsRoleRecheckAndAuditFailClosed',''),
 ('C2-M09-selection-revision','internal/feishulogin/live_targets.go','if !samePolicy(a.Request.Policy, p) {','if false {','./internal/feishulogin/','TestLiveTargetsStaleSelectionRequiresNewConsent','func (h *Handler) selectLiveTarget'),
 ('C2-M10-issue-fresh','internal/feishulogin/handler.go','if err := h.checkLiveIssue(ctx, attempt); err != nil {','if err := error(nil); err != nil {','./internal/feishulogin/','TestLiveTargetsFreshIssuanceCheckIsIndependentOfSelection',''),
 ('C2-M11-final-hook','internal/extseat/service.go','return s.ConsentGuard(ctx, tx, p, targetID)','return nil','./internal/extseat/','TestLiveTargetsRealSeatIssuanceTransactionAndRestorePG',''),
 ('C2-M12-guard-revision','internal/consenttargets/issuance.go','if revision != b.Revision || initialized != b.Initialized {','if false {','./internal/consenttargets/','TestLiveTargetsIssuanceBindingAndEmptyManualBoundariesPG',''),
 ('C2-M13-stable-target','internal/consenttargets/issuance.go','if b.TargetID != targetID {','if false {','./internal/consenttargets/','TestLiveTargetsIssuanceBindingAndEmptyManualBoundariesPG',''),
 ('C2-M14-metadata-role','internal/m8/newplat_console.go','h.consoleConsentTenant != "" && u.State == identity.UserActive && u.Type == identity.UserPlatformAdmin','h.consoleConsentTenant != "" && u.State == identity.UserActive','./internal/m8/','TestLiveTargetsConsoleMetadataRequiresCurrentPlatformAdmin',''),
 ('C2-M15-read-admin','internal/consenttargets/admin.go','if err := admin(ctx, tx, actor); err != nil {','if err := error(nil); err != nil {','./internal/consenttargets/','TestLiveTargetsAdminReadRechecksCurrentRolePG',''),
]
cases=[('C2-M16-principal-tenant', 'internal/consenttargets/issuance.go', ' || b.Tenant != principalTenant', '', './internal/consenttargets/', 'TestLiveTargetsIssuanceBindingAndEmptyManualBoundariesPG', ''), ('C2-M17-member', 'internal/consenttargets/issuance.go', 'if !found {', 'if false {', './internal/consenttargets/', 'TestLiveTargetsIssuanceBindingAndEmptyManualBoundariesPG', ''), ('C2-M18-manual-identity', 'internal/feishulogin/live_targets.go', 'if id != a.Request.Policy.TargetID || a.Request.Automatic {', 'if id == "" || a.Request.Automatic {', './internal/feishulogin/', 'TestLiveTargetsConnectRevisionAndSameNameReplacementFailClosed', ''), ('C2-M19-read-fault', 'internal/feishulogin/live_targets.go', 'if err != nil {', 'if err != nil && false {', './internal/feishulogin/', 'TestLiveTargetsTransactionConflictRefreshesInsteadOfIssuing', 'func (h *Handler) readLive'), ('C2-M20-production-live', 'cmd/workpulse/r53_extseat.go', 'LiveTargets: policies', 'LiveTargets: nil', './cmd/workpulse/', 'TestLiveTargetsProductionWiringPG', '')]
for name,file,old,new,pkg,test,scope in cases:
 path=R/file;original=path.read_bytes();text=original.decode();start=text.index(scope) if scope else 0;end=text.find('\nfunc ',start+5) if scope else -1;end=len(text) if end<0 else end;part=text[start:end];assert part.count(old)==1,(name,part.count(old));changed=text[:start]+part.replace(old,new)+text[end:]
 try:
  path.write_text(changed)
  build=run(name+'-build',[pkg,'-run','^$']);assert build['rc']==0,(name,'compile not valid')
  negative=run(name,[pkg,'-run','^'+test+'$']);assert negative['rc']!=0 and negative['fail'] and not negative['invalid_failure'],(name,'not a valid business red')
 finally:path.write_bytes(original)
 restored=run(name+'-restored',[pkg,'-run','^'+test+'$']);assert restored['rc']==0,(name,'restoration baseline not green')
 cut={'name':name,'file':file,'old':old,'new':new,'scope':scope,'test':test,'original_sha256':hashlib.sha256(original).hexdigest(),'restored_sha256':hashlib.sha256(path.read_bytes()).hexdigest()};cuts.append(cut);(A/'checkpoint2-mutations.json').write_text(json.dumps(cuts,indent=2));print(name,'BUSINESS_RED_RESTORED_GREEN',flush=True)
print('CHECKPOINT2_MUTATIONS_OK',len(cuts),flush=True)
