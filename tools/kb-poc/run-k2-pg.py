#!/usr/bin/env python3
"""K2 dedicated ephemeral datad/provider PG gate. Credentials stay in a private /tmp tree."""
import argparse,datetime,hashlib,json,os,pathlib,queue,shutil,subprocess,tempfile,threading,time
ROOT=pathlib.Path(__file__).resolve().parents[2]
def main():
 p=argparse.ArgumentParser();p.add_argument('--pgtool',required=True,type=pathlib.Path);p.add_argument('--pg-cache',required=True,type=pathlib.Path);p.add_argument('--out',required=True,type=pathlib.Path);a=p.parse_args();a.out.mkdir(parents=True,exist_ok=True)
 private=pathlib.Path(tempfile.mkdtemp(prefix='kb-pg-'));os.chmod(private,0o700)
 env={'PATH':os.environ.get('PATH','/usr/bin:/bin'),'HOME':str(private),'TMPDIR':str(private),'TZ':'UTC','LANG':'C.UTF-8','GOTOOLCHAIN':'local','GOMAXPROCS':'2','HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0'}
 for k in ('GOCACHE','GOMODCACHE','GOPATH'):
  if os.environ.get(k):env[k]=os.environ[k]
 protocol=[];q=queue.Queue();dsn=None;log=(private/'pg-private.log').open('w');proc=None
 result={'uid':os.getuid(),'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),'dirty':bool(subprocess.check_output(['git','status','--porcelain'],cwd=ROOT,text=True)),'pgtool_sha256':hashlib.sha256(a.pgtool.read_bytes()).hexdigest(),'start_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'database':'dingwei_test_kb_k2','stale_cleanup_disabled':True}
 def owned_postgres():
  found=[]
  for p in pathlib.Path('/proc').iterdir():
   if not p.name.isdecimal():continue
   try:
    cmd=(p/'cmdline').read_bytes().split(b'\0')
    if cmd and pathlib.Path(os.fsdecode(cmd[0])).name=='postgres' and any(str(private).encode() in part for part in cmd):found.append(int(p.name))
   except (OSError,ValueError):pass
  return found
 try:
  proc=subprocess.Popen([str(a.pgtool.resolve()),'-db','dingwei_test_kb_k2','-cache-root',str(a.pg_cache.resolve()),'-runtime',str(private/'runtime'),'-stale-cutoff','0'],cwd=private,env=env,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=log,text=True,bufsize=1);result['pgtool_pid']=proc.pid
  def read():
   for line in proc.stdout:
    k,_,v=line.strip().partition('=')
    if k=='DSN':q.put((k,v))
    elif k in ('READY','STOPPED','CLEANED','PORT','RUNTIME'):protocol.append(line.strip());q.put((k,v))
   q.put(('EOF',''))
  threading.Thread(target=read,daemon=True).start();until=time.monotonic()+60
  while time.monotonic()<until:
   k,v=q.get(timeout=max(.1,until-time.monotonic()))
   if k=='DSN':dsn=v
   if k=='READY' and v=='1':break
   if k=='EOF':raise RuntimeError('ephemeral PostgreSQL unavailable; private log not collected')
  else:raise RuntimeError('ephemeral PostgreSQL startup timeout')
  assert dsn
  file=private/'setup-private.json';file.write_text(json.dumps({'dsn':dsn}));os.chmod(file,0o600);env['KB_POC_PG_SETUP_FILE']=str(file)
  with (a.out/'setup.log').open('w') as out:run=subprocess.run(['go','test','-count=1','-v','./tools/kb-poc/k2pgfixture'],cwd=ROOT,env=env,stdout=out,stderr=subprocess.STDOUT)
  result['setup_rc']=run.returncode;assert run.returncode==0,'dedicated role setup failed'
  roles=json.loads((private/'roles-private.json').read_text());env.update(DATAD_TEST_PG_DSN=roles['datad_user'],DATAD_TEST_PG_ASSIGN_DSN=roles['datad_assign'],DATAD_TEST_PG_GC_DSN=roles['datad_assign_gc'],DATAD_TEST_PG_SETUP_DSN=roles['setup']);env.pop('KB_POC_PG_SETUP_FILE')
  with (a.out/'datad.log').open('w') as out:run=subprocess.run(['go','test','-json','-count=1','./internal/datad','./internal/kbpoc'],cwd=ROOT,env=env,stdout=out,stderr=subprocess.STDOUT)
  result['rc']=run.returncode;counts={'pass':0,'fail':0,'skip':0}
  for line in (a.out/'datad.log').read_text().splitlines():
   row=json.loads(line)
   if row.get('Test') and row.get('Action') in counts:counts[row['Action']]+=1
  result['counts']=counts
 finally:
  if proc:
   proc.stdin.close()
   try:proc.wait(timeout=30)
   except subprocess.TimeoutExpired:result['stop_timeout']=True
   result['pgtool_rc']=proc.returncode
  log.close();time.sleep(.1);left=owned_postgres();result['remaining_owned_postgres_pids']=left
  # No raw PostgreSQL log or private DSN file is exported.
  safe=[]
  for line in (private/'pg-private.log').read_text().splitlines():
   if any(x in line for x in ('starting PostgreSQL','database system is ready to accept connections','database system is shut down')):safe.append(line)
  (a.out/'lifecycle.txt').write_text('\n'.join(safe)+'\n')
  if not left and (not proc or proc.returncode is not None):shutil.rmtree(private)
  result.update(protocol_without_dsn=protocol,private_root_removed=not private.exists(),end_utc=datetime.datetime.now(datetime.timezone.utc).isoformat());(a.out/'RESULT.json').write_text(json.dumps(result,indent=2)+'\n')
 assert result.get('rc')==0 and result.get('pgtool_rc')==0 and result['private_root_removed'] and not result['remaining_owned_postgres_pids'], 'PG gate or cleanup failed'
 print(json.dumps(result));return 0
if __name__=='__main__':raise SystemExit(main())
