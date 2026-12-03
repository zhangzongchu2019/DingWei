#!/usr/bin/env python3
"""Isolated synthetic K1 corpus; no production readers, services or credentials."""
import argparse,datetime,hashlib,json,os,pathlib,re,shutil,subprocess,tempfile,time
ROOT=pathlib.Path(__file__).resolve().parents[2]
REFS=['main','preprod','review/opus50tc2k/rulings','tasks/v0.1-B']

def main():
 p=argparse.ArgumentParser();p.add_argument('--out',required=True,type=pathlib.Path);a=p.parse_args();a.out.mkdir(parents=True,exist_ok=True)
 sandbox=pathlib.Path(tempfile.mkdtemp(prefix='kb-poc-demo-'));os.chmod(sandbox,0o700)
 env={'PATH':os.environ.get('PATH','/usr/bin:/bin'),'HOME':str(sandbox),'XDG_CONFIG_HOME':str(sandbox),'GIT_CONFIG_GLOBAL':'/dev/null','GIT_CONFIG_NOSYSTEM':'1','GIT_TERMINAL_PROMPT':'0','GOTOOLCHAIN':'local','TZ':'UTC','LANG':'C.UTF-8','GOMAXPROCS':'2'}
 for key in ['GOCACHE','GOMODCACHE','GOPATH']:
  if os.environ.get(key):env[key]=os.environ[key]
 genenv={**env,'GIT_AUTHOR_NAME':'fixture','GIT_AUTHOR_EMAIL':'fixture@example.invalid','GIT_COMMITTER_NAME':'fixture','GIT_COMMITTER_EMAIL':'fixture@example.invalid','GIT_AUTHOR_DATE':'2026-01-01T00:00:00Z','GIT_COMMITTER_DATE':'2026-01-01T00:00:00Z'}
 def git(*args,cwd=sandbox):return subprocess.check_output(['/usr/bin/git',*args],cwd=cwd,env=genenv,stderr=subprocess.DEVNULL).decode().strip()
 started=time.monotonic();result={'start_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'sandbox':str(sandbox),'uid':os.getuid(),'real_home_passed':False,'network_used':False,'source':git('rev-parse','HEAD',cwd=ROOT)}
 try:
  source=sandbox/'source';source.mkdir(mode=0o700);git('init','--template=','-b','main',cwd=source)
  bodyfiles={f'docs/item-{i:02}.md':f'# Fixture {i:02}\nThe deterministic answer is fixture-fact-{i:02}.\n' for i in range(20)}
  bodyfiles['runbooks/team.md']='# Team runbook\n'+''.join(f'## Fact {i:02}\nThe deterministic answer is fixture-fact-{i:02}.\n' for i in range(20))
  bodyfiles['docs/runbooks/release.md']='# Approved alias\nExplicit fixture only.\n';bodyfiles['docs/reviews/check/MANIFEST.json']=json.dumps({'title':'Synthetic manifest','summary':'Known fixture summary','raw':'raw/NOT_READ.json'})
  bodyfiles['docs/reviews/check/raw/REPORT.md']='NEVER_READ_RAW_SENTINEL'
  for name,body in bodyfiles.items():
   f=source/name;f.parent.mkdir(parents=True,exist_ok=True);f.write_text(body)
  (source/'docs/link.md').symlink_to('/must-not-read')
  git('add','.',cwd=source);git('commit','-qm','synthetic K1 corpus',cwd=source);commit=git('rev-parse','HEAD',cwd=source)
  bare=sandbox/'reader.git';git('clone','--bare','--no-local','--no-hardlinks','--depth=1','file://'+str(source),str(bare));(bare/'config').write_text('[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = true\n')
  for ref in REFS:git('--git-dir='+str(bare),'update-ref','refs/heads/'+ref,commit)
  assert not (bare/'objects/info/alternates').exists()
  trees={}
  raw=subprocess.check_output(['/usr/bin/git','--git-dir='+str(bare),'ls-tree','-rlz',commit],env=genenv)
  for row in raw.split(b'\0'):
   if row:
    meta,name=row.split(b'\t',1);mode,kind,oid,size=meta.decode().split();trees[name.decode()]={'mode':mode,'blob':oid}
  metadata={'Enterprise':'fixture-enterprise','Owners':{'fixture-owner':'fixture-enterprise'},'OwnerDomains':{'fixture-owner':'D1'},'Types':{'spec':True},'Documents':{}}
  for ref in REFS:
   names=[n for n in bodyfiles if '/raw/' not in n and ((n.startswith('runbooks/')) if ref=='tasks/v0.1-B' else (not n.startswith('docs/runbooks/') or ref in ('main','preprod')))]
   for name in names:
    metadata['Documents']['fixture-repo\0'+ref+'\0'+commit+'\0'+name]={'domain_level':'D1','owner_key':'fixture-owner','visibility':'restricted','type':'spec','version':commit,'updated_at':'2026-01-01T00:00:00Z','state':'active','anchors':[{'type':'artifact','ref':ref,'commit':commit,'path':name,'blob_id':trees[name]['blob'],'observed_at':'0001-01-01T00:00:00Z'}]}
  config=sandbox/'config.json';config.write_text(json.dumps({'sandbox':str(sandbox),'bare':str(bare),'repository_id':'fixture-repo','enterprise':'fixture-enterprise','pins':{r:commit for r in REFS},'metadata':metadata}));os.chmod(config,0o600)
  binary=sandbox/'kb-poc-local-probe';build=subprocess.run(['go','build','-o',str(binary),'./tools/kb-poc/cmd'],cwd=ROOT,env=env,capture_output=True,text=True);assert build.returncode==0,build.stderr
  result['compiled_probe_only_not_release']=True
  command=[str(binary),'-config',str(config)];runtime_start=time.monotonic()
  with (sandbox/'stdout').open('w') as out,(sandbox/'stderr').open('w') as err:
   run=subprocess.Popen(command,cwd=sandbox,env=env,stdout=out,stderr=err);pid,status,usage=os.wait4(run.pid,0);run.returncode=os.waitstatus_to_exitcode(status)
  stdout=(sandbox/'stdout').read_text();stderr=(sandbox/'stderr').read_text();(a.out/'synthetic-run.log').write_text(stdout+stderr);assert run.returncode==0,stdout+stderr
  (sandbox/'perf.txt').write_text(f'MAX_RSS_KIB={usage.ru_maxrss}\nELAPSED_S={time.monotonic()-runtime_start:.6f}\n')
  rows=[json.loads(l) for l in stdout.splitlines()];assert len(rows)==4 and all(x['outcome']=='published' for x in rows)
  state=json.loads((sandbox/'index/CURRENT.json').read_text());questions=[]
  for i in range(20):
   ref=REFS[i%4];path='runbooks/team.md' if ref=='tasks/v0.1-B' else f'docs/item-{i:02}.md';gen=json.loads((sandbox/'index/generations'/(state['refs'][ref]['id']+'.json')).read_text());docs=[x for x in gen['documents'] if x['path']==path];assert len(docs)==1;doc=docs[0];expected=f'fixture-fact-{i:02}';assert expected in ''.join(x['text'] for x in doc['chunks']);assert doc['meta']['version']==commit and doc['meta']['state']=='active';questions.append({'question':f'Where is synthetic fixture fact {i:02}?','ref':ref,'commit':commit,'path':path,'anchor':doc['meta']['anchors'][0],'chunks':[x['id'] for x in doc['chunks'] if expected in x['text']],'verified_candidate_not_search_result':True})
  (a.out/'candidate-questions-20.json').write_text(json.dumps(questions,indent=2)+'\n');perf=(sandbox/'perf.txt').read_text();result.update(rc=run.returncode,refs=rows,questions=len(questions),perf=perf,elapsed_s=time.monotonic()-started,no_alternates=True,pack_link_counts=[x.stat().st_nlink for x in (bare/'objects/pack').iterdir() if x.is_file()]);assert all(n==1 for n in result['pack_link_counts'])
 finally:
  shutil.rmtree(sandbox);result['sandbox_removed']=not sandbox.exists();result['end_utc']=datetime.datetime.now(datetime.timezone.utc).isoformat();(a.out/'synthetic-summary.json').write_text(json.dumps(result,indent=2)+'\n')
 print(json.dumps(result));return 0
if __name__=='__main__':raise SystemExit(main())
