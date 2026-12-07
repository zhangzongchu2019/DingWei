#!/usr/bin/env python3
"""Metadata-only sample of four pinned commits; temporary independent local clone."""
import argparse,datetime,hashlib,json,os,pathlib,shutil,subprocess,tempfile,time
ROOT=pathlib.Path(__file__).resolve().parents[2]
REFS=['main','preprod','INTERNAL_REVIEW_REFERENCE_REMOVED','tasks/v0.1-B']
def main():
 p=argparse.ArgumentParser();p.add_argument('--source-git',required=True,type=pathlib.Path);p.add_argument('--pins',required=True,type=pathlib.Path);p.add_argument('--out',required=True,type=pathlib.Path);a=p.parse_args()
 pins=json.loads(a.pins.read_text());assert set(pins)==set(REFS) and all(len(v)==40 and set(v)<=set('0123456789abcdef') for v in pins.values())
 source=a.source_git.resolve(strict=True);assert source.is_dir();a.out.mkdir(parents=True,exist_ok=True)
 sandbox=pathlib.Path(tempfile.mkdtemp(prefix='kb-local-inventory-'));os.chmod(sandbox,0o700)
 env={'PATH':os.environ.get('PATH','/usr/bin:/bin'),'HOME':str(sandbox),'XDG_CONFIG_HOME':str(sandbox),'GIT_CONFIG_GLOBAL':'/dev/null','GIT_CONFIG_NOSYSTEM':'1','GIT_OPTIONAL_LOCKS':'0','GIT_TERMINAL_PROMPT':'0','GOTOOLCHAIN':'local','TZ':'UTC','LANG':'C.UTF-8','GOMAXPROCS':'2'}
 for k in ('GOCACHE','GOMODCACHE','GOPATH'):
  if os.environ.get(k):env[k]=os.environ[k]
 result={'uid':os.getuid(),'start_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'pins':pins,'source_git':str(source),'inventory_only':True,'trusted_real_document_meta_supplied':False}
 def git(*args):return subprocess.check_output(['/usr/bin/git','-c','core.hooksPath=/dev/null',*args],env=env,cwd=sandbox,stderr=subprocess.DEVNULL)
 try:
  bare=sandbox/'reader.git';git('init','--bare','--template=',str(bare))
  git('--git-dir='+str(bare),'fetch','--depth=1','--no-tags','--no-write-fetch-head','file://'+str(source),*[pins[r]+':refs/heads/'+r for r in REFS])
  (bare/'config').write_text('[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = true\n')
  assert not (bare/'objects/info/alternates').exists();links=[f.stat().st_nlink for f in (bare/'objects/pack').iterdir() if f.is_file()];assert links and all(n==1 for n in links)
  cfg=sandbox/'config.json';cfg.write_text(json.dumps({'sandbox':str(sandbox),'bare':str(bare),'repository_id':'example-org/dingwei','enterprise':'kb-sandbox','pins':pins,'metadata':{}}));os.chmod(cfg,0o600)
  binary=sandbox/'inventory-probe';build=subprocess.run(['go','build','-o',str(binary),'./tools/kb-poc/cmd'],cwd=ROOT,env=env,capture_output=True,text=True);assert build.returncode==0,build.stderr
  started=time.monotonic()
  with (sandbox/'stdout').open('w') as out,(sandbox/'stderr').open('w') as err:
   run=subprocess.Popen([str(binary),'-inventory-only','-config',str(cfg)],cwd=sandbox,env=env,stdout=out,stderr=err);_,status,usage=os.wait4(run.pid,0);run.returncode=os.waitstatus_to_exitcode(status)
  stdout=(sandbox/'stdout').read_text();stderr=(sandbox/'stderr').read_text();(a.out/'inventory.log').write_text(stdout+stderr)
  rows=[json.loads(l) for l in stdout.splitlines()];assert run.returncode==0 and len(rows)==4 and all(r['blob_reads']==0 and r['outcome']=='inventory-only' for r in rows),stdout+stderr
  result.update(rc=run.returncode,refs=rows,elapsed_s=time.monotonic()-started,max_rss_kib=usage.ru_maxrss,pack_link_counts=links,no_alternates=True,blob_reads=0,no_index_created=not (sandbox/'index').exists(),source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip())
 finally:
  shutil.rmtree(sandbox);result.update(sandbox_removed=not sandbox.exists(),end_utc=datetime.datetime.now(datetime.timezone.utc).isoformat());(a.out/'inventory-summary.json').write_text(json.dumps(result,indent=2)+'\n')
 print(json.dumps(result));return 0
if __name__=='__main__':raise SystemExit(main())
