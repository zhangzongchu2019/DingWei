#!/usr/bin/env python3
"""隔离工作树执行 B 的业务负态；编译或环境失败不得计有效撤修。"""
import argparse,datetime,gzip,hashlib,json,os,pathlib,re,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parents[3]
A='internal/feishuaccount/account.go';P='internal/feishuaccount/pg.go';H='internal/m8/feishu_account.go';I='internal/identity/onboarding.go'
def once(s,a,b):
 assert s.count(a)==1,(a,s.count(a));return s.replace(a,b,1)
def edit(path,a,b):return path,lambda s:once(s,a,b)
def go(pkg,pattern):return ['go','test',pkg,'-run',pattern,'-count=1','-v']
def callback(which):
 def f(s):
  a='o.OnFeishuAuthenticated(ctx, u.UserIDLC(), sender)';assert s.count(a)==2
  start=s.index(a) if which==0 else s.rindex(a)
  return s[:start]+'_ = sender'+s[start+len(a):]
 return f
CASES=[
 ('M09_register','FR1-009',[(I,callback(0))],go('./internal/identity','^TestFBOnlySuccessful')),
 ('M09_login','FR1-009',[(I,callback(1))],go('./internal/identity','^TestFBOnlySuccessful')),
 ('M09_wiring','FR1-009',[edit('cmd/workpulse/newplat.go','ob.OnFeishuAuthenticated = hub.ObserveFeishuAuthentication','// account observer disconnected')],go('./cmd/workpulse','^TestFBProductionAuthenticationWiring$')),
 ('M09_verified_proof','FR1-009',[edit(H,'p == nil || !p.Verified ||','p == nil ||')],go('./internal/m8','^TestFBTrustedAuthenticationProof$')),
 ('M09_bot_domain','FR1-009',[edit('cmd/workpulse/feishu_account.go','!ok || s.App != p.App || s.Tenant != p.Tenant || s.Epoch != p.Epoch || c.CheckDomain == nil','!ok || c.CheckDomain == nil')],go('./cmd/workpulse','^TestFBConfigurationDomainProof$')),
 ('M09_pg_authority','FR1-009',[edit(P,'if !allowed {','if false {')],go('./internal/feishuaccount','^TestFBObservationPG$')),
 ('M09_union_conflict','FR1-009',[edit(P,"WHERE o.union_id='' OR excluded.union_id='' OR o.union_id=excluded.union_id","WHERE true")],go('./internal/feishuaccount','^TestFBObservationPG$')),
 ('M09_expiry','FR1-009',[edit(P,'WHERE o.owner_lc=$1 AND o.last_seen_at>$2 AND o.last_seen_at<=$3','WHERE o.owner_lc=$1 AND (o.last_seen_at>$2 OR o.last_seen_at<=$3) AND o.last_seen_at<=$3')],go('./internal/feishuaccount','^TestFBObservationPG$')),
 ('M09_cleanup_budget','FR1-009',[edit(P,'limit -= int(n)','limit -= 0*int(n)')],go('./internal/feishuaccount','^TestFBObservationPG$')),
 ('M09_log_privacy','FR1-009',[edit(A,'s.report(result)','_ = result;s.report(err.Error())')],go('./internal/feishuaccount','^TestFBPrivacyFailureAndMask$')),
 ('M09_transient','FR1-009',[edit('internal/model/model.go','FeishuAccount *FeishuAccountProof `json:"-"`','FeishuAccount *FeishuAccountProof `json:"feishu_account"`')],go('./internal/bus','^TestFBAccountProofNotPersistedAndBounded$')),
 ('M09_token_schema','FR1-009',[('internal/store/migrate/migrations/0119_feishu_account_observation.sql',lambda s:s+'\nALTER TABLE np_feishu_account_observation ADD COLUMN upstream_access_token text NOT NULL DEFAULT \'synthetic-token-canary\';\n')],go('./internal/feishuaccount','^TestFBPGDomainAndPrivacy$')),
 ('M09_oauth_hook','FR1-009',[edit('internal/extwire/issuer.go','a.ObserveAccount(ctx, seat.OwnerLC, seat.AgentID, req.Principal)','_ = ctx')],go('./internal/extwire','^TestFBObserveOnlyCompleteOAuthIssuance$')),
 ('M09_cleanup_off','FR1-009',[edit(A,'func (s *Service) maintainTicks(ctx context.Context, ticks <-chan time.Time) {','func (s *Service) maintainTicks(ctx context.Context, ticks <-chan time.Time) {\nif !s.Enabled{return}')],go('./internal/feishuaccount','^TestFBMaintenanceIndependentOfCapture$')),
 ('M10_sql_owner','FR1-010',[edit(P,'WHERE o.owner_lc=$1 AND o.last_seen_at','WHERE ($1::text IS NOT NULL) AND o.last_seen_at')],go('./internal/feishuaccount','^TestFBObservationPG$')),
 ('M10_api_owner','FR1-010',[edit(H,'return u.UserIDLC(), true','return r.URL.Query().Get("owner_lc"), true')],go('./internal/m8','^TestFBAccountN3OnlyMaskedRead$')),
 ('M10_method','FR1-010',[edit(H,'if r.Method != "GET" {','if false {')],go('./internal/m8','^TestFBAccountN3OnlyMaskedRead$')),
 ('M10_no_store','FR1-010',[edit(H,'"no-store, private"','"public, max-age=3600"')],go('./internal/m8','^TestFBAccountN3OnlyMaskedRead$')),
 ('M10_cors','FR1-010',[edit(H,'w.Header().Set("Vary", "Cookie")','w.Header().Set("Vary", "Cookie");w.Header().Set("Access-Control-Allow-Origin","*")')],go('./internal/m8','^TestFBAccountN3OnlyMaskedRead$')),
 ('M10_revoked','FR1-010',[edit(P,"s.revoked_at IS NULL AND a.state='active'","a.state='active'")],go('./internal/feishuaccount','^TestFBObservationPG$')),
]
def mask(s):
 a=s.index('func Mask(');b=s.index('func (s *Service) List(',a)
 return s[:a]+'func Mask(v string) string { return v }\n'+s[b:]
CASES.append(('M10_mask','FR1-010',[(A,mask)],go('./internal/m8','^TestFBAccountN3OnlyMaskedRead$')))
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--revision',default='HEAD');ap.add_argument('--out',type=pathlib.Path,required=True);ap.add_argument('--only',nargs='+',choices=[c[0] for c in CASES]);args=ap.parse_args()
 rev=subprocess.check_output(['git','rev-parse',args.revision],cwd=ROOT,text=True).strip()
 wt=pathlib.Path(tempfile.mkdtemp(prefix='fb-mwt-',dir='/tmp'));wt.rmdir();subprocess.run(['git','worktree','add','--detach',str(wt),rev],cwd=ROOT,check=True,stdout=subprocess.DEVNULL)
 args.out.mkdir(parents=True,exist_ok=True);env={k:v for k,v in os.environ.items() if not k.startswith(('SH_','DW_','DINGWEI_','DATAD_'))};env.update(HUB_TEST_PG_STRICT='1',TZ='UTC')
 for name in ('GOCACHE','GOPATH','GOMODCACHE'):env[name]=subprocess.check_output(['go','env',name],text=True).strip()
 rows=[]
 for name,fr,edits,cmd in CASES:
  if args.only and name not in args.only:continue
  originals={p:(wt/p).read_text() for p,_ in edits}
  env['HOME']=tempfile.mkdtemp(prefix='fbmh-',dir='/tmp');env['TMPDIR']=tempfile.mkdtemp(prefix='fbmt-',dir='/tmp')
  try:
   for path,mutator in edits:(wt/path).write_text(mutator((wt/path).read_text()))
   utc=datetime.datetime.now(datetime.timezone.utc).isoformat();r=subprocess.run(cmd,cwd=wt,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=180)
   effective=r.returncode!=0 and '[build failed]' not in r.stdout and '--- FAIL:' in r.stdout and 'panic:' not in r.stdout
   log=args.out/(name+'.log.gz')
   with gzip.GzipFile(filename=str(log),mode='wb',mtime=0) as f:f.write(r.stdout.encode())
   red=next((l.strip() for l in r.stdout.splitlines() if re.search(r'\.go:\d+:',l)),'')
   row=dict(name=name,requirement=fr,source=rev,command=cmd,utc_start=utc,rc=r.returncode,effective=effective,red=red,log=log.name,sha256=hashlib.sha256(log.read_bytes()).hexdigest());rows.append(row);print(json.dumps(row,ensure_ascii=False),flush=True)
   (args.out/'MUTATIONS.json').write_text(json.dumps(rows,ensure_ascii=False,indent=2)+'\n')
  finally:
   for path,s in originals.items():(wt/path).write_text(s)
 if any(not r['effective'] for r in rows):raise SystemExit(1)
 cmd=['go','test','./cmd/workpulse','./internal/m8','./internal/feishuaccount','./internal/bus','./internal/extwire','./internal/identity','./internal/feishu','-run','^TestFB','-count=1','-v']
 with (args.out/'RESTORED.log').open('w') as f:r=subprocess.run(cmd,cwd=wt,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=180)
 (args.out/'RESTORED.json').write_text(json.dumps(dict(source=rev,rc=r.returncode,command=cmd),indent=2)+'\n');print('RESTORED_RC='+str(r.returncode),flush=True)
 raise SystemExit(r.returncode)
if __name__=='__main__':main()
