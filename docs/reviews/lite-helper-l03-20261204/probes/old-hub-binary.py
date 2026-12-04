from pathlib import Path
import subprocess,json,tarfile,shutil,datetime,threading,hashlib
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');S=Path('/data/ai-dev-data/c56-lite-l03-scratch');env=json.loads((E/'env.json').read_text());old='4f836b667bb65dc1780a551565ea811c10b4d79c';source=json.loads((E/'SOURCE.json').read_text())['SOURCE'];R=S/'compat-source4-old';N=S/'compat-source4-new';start=datetime.datetime.now(datetime.timezone.utc).isoformat();cmds=[]
p=subprocess.Popen(['git','archive',old,'cmd/workpulse','view-service'],cwd=W,stdout=subprocess.PIPE)
with tarfile.open(fileobj=p.stdout,mode='r|')as a:
 for m in a:
  d=R/m.name;assert d.resolve().is_relative_to(R.resolve())and(m.isfile()or m.isdir())
  if m.isdir():d.mkdir(parents=True,exist_ok=True)
  else:
   d.parent.mkdir(parents=True,exist_ok=True)
   with a.extractfile(m)as inp,d.open('wb')as out:shutil.copyfileobj(inp,out)
assert p.wait()==0
code=(E/'compat-new-probe.go.txt').read_text().replace('"time";','"time";"strings";')
code=code.replace('before,err:=digest();', '''if _,err=f.Pool.Exec(ctx,f.Access,`UPDATE np_user SET type='platform_admin' WHERE user_id_lc='owner'`);err!=nil{return err};before,err:=digest();''')
code=code.replace('after,err:=digest();', '''hub:=exec.Command(os.Args[2],"bootstrap-admin","--user-id","probe","--short-name","probe");for _,v:=range os.Environ(){if !strings.HasPrefix(v,"SH_")&&!strings.HasPrefix(v,"DW_")&&!strings.HasPrefix(v,"DINGWEI_")&&!strings.HasPrefix(v,"DATAD_"){hub.Env=append(hub.Env,v)}};hub.Env=append(hub.Env,"DW_NEWPLAT_PG_DSN="+u.String());hubout,huberr:=hub.CombinedOutput();if huberr==nil||!strings.Contains(string(hubout),"management user already exists"){return errors.New("old Hub production entry guard failed")};userrow,e:=f.Pool.QueryRow(ctx,f.Access,`SELECT count(*) FROM np_user`);if e!=nil{return e};var userCount int;if e=userrow.Scan(&userCount);e!=nil||userCount!=1{return errors.New("old Hub changed user count")};after,err:=digest();''')
code=code.replace('"real_hub_startup":"NOT_RUN; compiled prior migration/repository component binary only"', '"actual_parent_hub_bootstrap_entry":"existing management user guard reached; no account created", "http_server_startup":"NOT_RUN"')
p=N/'cmd/l03-compat-hub-probe/main.go';p.parent.mkdir(parents=True,exist_ok=True);p.write_text(code);(E/'compat-new-hub-probe.go.txt').write_text(code)
for root,target,package in [(R,S/'compat-parent-hub','./cmd/workpulse'),(N,S/'compat-hub-probe','./cmd/l03-compat-hub-probe')]:
 cmd=['go','build','-o',str(target),package];cmds.append(cmd)
 with(E/(target.name+'-build.log')).open('w')as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT)
 assert r.returncode==0,target.name
pg=subprocess.Popen(['/tmp/hio-pgtest'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,env=env,text=True);dsn=''
try:
 for line in pg.stdout:
  k,_,v=line.strip().partition('=')
  if k=='DSN':dsn=v
  if k=='READY'and v=='1':break
 assert dsn
 threading.Thread(target=lambda:list(pg.stdout),daemon=True).start()
 cmd=[str(S/'compat-hub-probe'),str(S/'compat-old-probe'),str(S/'compat-parent-hub')];cmds.append(cmd);r=subprocess.run(cmd,input=json.dumps(dsn),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,env=env,text=True);(E/'old-hub-compat.log').write_text(r.stdout)
 row={'SOURCE':source,'parent_binary_source':old,'rc':r.returncode,'commands':cmds,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'probe_sha256':hashlib.sha256(code.encode()).hexdigest(),'scope':'actual full parent Hub binary bootstrap-admin production PG migration/checkschema/read path after0126; no HTTP server or external service; synthetic isolated PG only'};(E/'old-hub-compat.RUN.json').write_text(json.dumps(row,indent=2)+'\n');print(json.dumps(row),flush=True);assert r.returncode==0
finally:
 pg.stdin.close();pg.wait(timeout=60)
