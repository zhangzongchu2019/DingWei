from pathlib import Path
import subprocess,json,datetime,shutil
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');S=Path('/data/ai-dev-data/c56-lite-l03-scratch/mutations-source4');S.mkdir(exist_ok=True)
env=json.loads((E/'env.json').read_text());env.update(PG_TEST_STRICT='1',GOMAXPROCS='4',GOFLAGS='-p=2');source=json.loads((E/'SOURCE.json').read_text())['SOURCE'];rows=[]
pg='internal/extconsole/sessions_pg.go';svc='internal/extconsole/service.go';auth='internal/m8/external_console_auth.go';login='internal/extconsole/login.go'
cases=[
 ('cross-seat',[(pg,'if snapshot.SeatID != target {','if false {')],'./internal/extconsole','^TestL03PGCrossSeatHasNoSnapshotOrWrite$','L03_CROSS_SEAT_NO_BODY_OR_WRITE'),
 ('auth-generation',[(pg,'if live.AuthGeneration != snapshot.AuthGeneration || live.AGGeneration != snapshot.AGGeneration {','if live.AGGeneration != snapshot.AGGeneration {')],'./internal/extconsole','^TestL03PGStaleSessionMatrix$/^auth-generation$','L03_STALE_SESSION_DENIED'),
 ('ag-generation',[(pg,'if live.AuthGeneration != snapshot.AuthGeneration || live.AGGeneration != snapshot.AGGeneration {','if live.AuthGeneration != snapshot.AuthGeneration {')],'./internal/extconsole','^TestL03PGGroupGenerationExpiryAndDissolution$/^session-generation$','L03_STALE_SESSION_DENIED'),
 ('session-revocation',[(pg,'if revoked.Valid || now.Before(start) ||','if now.Before(start) ||')],'./internal/extconsole','^TestL03PGStaleSessionMatrix$/^session-revoked$','L03_STALE_SESSION_DENIED'),
 ('seat-revocation',[(pg,'tokenRevoked.Valid || seatRevoked.Valid ||','tokenRevoked.Valid ||')],'./internal/extconsole','^TestL03PGStaleSessionMatrix$/^seat-revoked$','L03_STALE_SESSION_DENIED'),
 ('lock-deadline',[(pg,'if now.Before(start) || now.Before(snapshot.CreatedAt) || now.Before(live.checkedAt) || !now.Before(live.validUntil) || !now.Before(snapshot.ExpiresAt) {','if now.Before(start) || now.Before(snapshot.CreatedAt) || now.Before(live.checkedAt) || !now.Before(live.validUntil) {')],'./internal/extconsole','^TestL03PGLockWaitMustRecheckDeadline$','L03_LOCK_WAIT_EXACT_EXPIRY_DENIED'),
 ('cross-tenant',[(svc,'p.TenantKey == s.TenantKey && p.Subject != ""','true && p.Subject != ""'),(pg,'proof.TenantKey != p.TenantKey ||','false ||')],'./internal/extconsole','^TestL03PGCrossTenantLoginDenied$','L03_CROSS_TENANT_LOGIN_DENIED'),
 ('internal-principal-context',[(auth,'ctx := context.WithValue(r.Context(), externalConsoleContextKey{}, snapshot)','ctx := context.WithValue(r.Context(), externalConsoleContextKey{}, snapshot)\n\t\tctx = context.WithValue(ctx,consolePrincipalContextKey{},snapshot.PrincipalID)')],'./internal/m8','^TestL03ExternalGuardOldAndN3PG$','L03_NO_INTERNAL_PRINCIPAL_CREATED'),
 ('cookie-secure',[(login,'return &http.Cookie{Name: CookieName, Value: raw, Path: "/", Secure: true,','return &http.Cookie{Name: CookieName, Value: raw, Path: "/", Secure: false,')],'./internal/extconsole','^TestL03IndependentCookieAndHashOnly$','L03_EXTERNAL_COOKIE_FLAGS_AND_TTL'),
 ('browser-binding',[(login,'if !ok || value.browserHash != Hash(browser) {','if !ok || browser == "" {')],'./internal/extconsole','^TestL03CallbackWrongBrowserAndDuplicatesHaveZeroExchange$/^wrong-cookie$','L03_CALLBACK_BINDING_BEFORE_EXCHANGE')]
import tarfile
D=S.parent/'source-dependencies';D.mkdir(exist_ok=True)
if not (D/'third_party').exists():
 proc=subprocess.Popen(['git','archive',source,'third_party'],cwd=W,stdout=subprocess.PIPE)
 with tarfile.open(fileobj=proc.stdout,mode='r|')as archive:
  for member in archive:
   path=D/member.name;assert path.resolve().is_relative_to(D.resolve())and(member.isfile()or member.isdir())
   if member.isdir():path.mkdir(parents=True,exist_ok=True)
   else:
    path.parent.mkdir(parents=True,exist_ok=True)
    with archive.extractfile(member)as inp,path.open('wb')as out:shutil.copyfileobj(inp,out)
 assert proc.wait()==0
(E/'mutation-dependency-snapshot.json').write_text(json.dumps({'SOURCE':source,'dependency_tree':subprocess.check_output(['git','rev-parse',source+':third_party'],cwd=W,text=True).strip(),'method':'Git-only export of third_party; owned read-only-use copy shared by mutation symlinks; original worktree unchanged'},indent=2)+'\n')
files=subprocess.check_output(['git','ls-tree','-r','--name-only',source,'--','go.mod','go.sum','VERSION','internal','tools/pgtest','view-service'],cwd=W,text=True).splitlines()
for name,edits,package,test,oracle in cases:
 R=S/name;R.mkdir(exist_ok=False);(R/'third_party').symlink_to(D/'third_party',target_is_directory=True)
 for rel in files:
  path=R/rel;path.parent.mkdir(parents=True,exist_ok=True);path.write_bytes(subprocess.check_output(['git','show',source+':'+rel],cwd=W))
 for rel,before,after in edits:
  path=R/rel;text=path.read_text();assert text.count(before)==1,(name,rel,before);path.write_text(text.replace(before,after))
 cmd=['go','test','-json','-count=1','-timeout=3m',package,'-run',test];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with (E/('mutant-'+name+'.log')).open('w')as out:r=subprocess.run(cmd,cwd=R,env=env,stdout=out,stderr=subprocess.STDOUT)
 log=(E/('mutant-'+name+'.log')).read_text();events=[]
 for line in log.splitlines():
  try:events.append(json.loads(line))
  except ValueError:pass
 failures=[x.get('Test')for x in events if x.get('Action')=='fail'and x.get('Test')]
 red=r.returncode==1 and oracle in log and bool(failures)and'build failed'not in log
 row={'SOURCE':source,'name':name,'cmd':cmd,'rc':r.returncode,'oracle':oracle,'business_red':red,'failed_tests':failures,'edits':[{'file':a,'before':b,'after':c}for a,b,c in edits],'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()};rows.append(row);(E/('mutant-'+name+'.RUN.json')).write_text(json.dumps(row,indent=2)+'\n');print(name,red,flush=True);assert red,log[-2500:]
cmd=['go','test','-json','-count=1','-timeout=10m','./internal/extconsole','./internal/m8','./internal/store/migrate','-run','^TestL03'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
with (E/'mutation-restored.log').open('w')as out:r=subprocess.run(cmd,cwd=W,env=env,stdout=out,stderr=subprocess.STDOUT)
row={'SOURCE':source,'name':'restored-control','cmd':cmd,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()};rows.append(row);(E/'mutation-restored.RUN.json').write_text(json.dumps(row,indent=2)+'\n');(E/'mutation-results.json').write_text(json.dumps(rows,indent=2)+'\n');assert r.returncode==0,(E/'mutation-restored.log').read_text()[-2000:];print('RESTORED_CONTROL_RC0',flush=True)
