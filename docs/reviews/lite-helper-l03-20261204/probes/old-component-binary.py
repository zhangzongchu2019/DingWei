from pathlib import Path
import subprocess,json,tarfile,shutil,datetime,hashlib,threading
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');S=Path('/data/ai-dev-data/c56-lite-l03-scratch');env=json.loads((E/'env.json').read_text());source=json.loads((E/'SOURCE.json').read_text())['SOURCE'];old='4f836b667bb65dc1780a551565ea811c10b4d79c';roots=[]
for label,ref in [('old',old),('new',source)]:
 R=S/('compat-source4-'+label);R.mkdir(exist_ok=False);roots.append(R)
 assert subprocess.check_output(['git','rev-parse',ref+':third_party'],cwd=W)==subprocess.check_output(['git','rev-parse',source+':third_party'],cwd=W)
 (R/'third_party').symlink_to(S/'source-dependencies/third_party',target_is_directory=True)
 proc=subprocess.Popen(['git','archive',ref,'go.mod','go.sum','VERSION','internal'],cwd=W,stdout=subprocess.PIPE)
 with tarfile.open(fileobj=proc.stdout,mode='r|')as archive:
  for m in archive:
   p=R/m.name;assert p.resolve().is_relative_to(R.resolve())and(m.isfile()or m.isdir())
   if m.isdir():p.mkdir(parents=True,exist_ok=True)
   else:
    p.parent.mkdir(parents=True,exist_ok=True)
    with archive.extractfile(m)as inp,p.open('wb')as out:shutil.copyfileobj(inp,out)
 assert proc.wait()==0
oldcode='''package main
import("context";"encoding/json";"os";"github.com/zhangzongchu2019/dingwei/internal/repo";"github.com/zhangzongchu2019/dingwei/internal/store/migrate")
func run()error{ctx:=context.Background();var dsn string;if err:=json.NewDecoder(os.Stdin).Decode(&dsn);err!=nil{return err};p,err:=repo.OpenPG(ctx,dsn);if err!=nil{return err};defer p.Close();r,err:=migrate.Migrate(ctx,p,migrate.HubDomains());if err!=nil{return err};a,_:=repo.NewAccessCtx("team","old-binary-compat-probe");row,err:=p.QueryRow(ctx,a,`SELECT (SELECT count(*) FROM np_user),(SELECT count(*) FROM np_agent),(SELECT count(*) FROM schema_migrations)`);if err!=nil{return err};var users,agents,ledger int;if err=row.Scan(&users,&agents,&ledger);err!=nil{return err};return json.NewEncoder(os.Stdout).Encode(map[string]int{"applied":len(r.Applied),"skipped":len(r.Skipped),"users":users,"agents":agents,"ledger":ledger})}
func main(){if run()!=nil{os.Stderr.WriteString("OLD_BINARY_COMPAT_PROBE_FAILED\\n");os.Exit(1)}}
'''
newcode='''package main
import("bytes";"context";"encoding/json";"errors";"net/url";"os";"os/exec";"time";"github.com/zhangzongchu2019/dingwei/internal/extconsole/testkit")
func run()error{ctx:=context.Background();var dsn string;if err:=json.NewDecoder(os.Stdin).Decode(&dsn);err!=nil{return err};clock:=func()time.Time{return time.Date(2026,12,4,0,0,0,0,time.UTC)};f,err:=testkit.New(ctx,dsn,clock);if err!=nil{return err};defer f.Close();if _,_,err=f.Service.Issue(ctx,f.Proof,"seat-a");err!=nil{return err};var schema string;row,err:=f.Pool.QueryRow(ctx,f.Access,`SELECT current_schema()`);if err!=nil{return err};if err=row.Scan(&schema);err!=nil{return err};u,err:=url.Parse(dsn);if err!=nil{return err};q:=u.Query();q.Set("search_path",schema);u.RawQuery=q.Encode();probeDSN,_:=json.Marshal(u.String());digest:=func()(string,error){row,e:=f.Pool.QueryRow(ctx,f.Access,`SELECT string_agg(version||':'||digest||':'||applied_at::text,',' ORDER BY version) FROM schema_migrations`);if e!=nil{return "",e};var value string;e=row.Scan(&value);return value,e};before,err:=digest();if err!=nil{return err};cmd:=exec.Command(os.Args[1]);cmd.Stdin=bytes.NewReader(probeDSN);out,err:=cmd.Output();if err!=nil{return errors.New("old binary execution failed")};var old map[string]int;if err=json.Unmarshal(out,&old);err!=nil{return err};if old["applied"]!=0||old["skipped"]!=25||old["users"]!=1||old["agents"]!=2||old["ledger"]!=26{return errors.New("old read assertions failed")};after,err:=digest();if err!=nil||after!=before{return errors.New("ledger altered")};row,err=f.Pool.QueryRow(ctx,f.Access,`SELECT count(*) FROM np_extconsole_session WHERE revoked_at IS NULL`);if err!=nil{return err};var sessions int;if err=row.Scan(&sessions);err!=nil||sessions!=1{return errors.New("session altered")};return json.NewEncoder(os.Stdout).Encode(map[string]any{"assertion":"L03_ACTUAL_PARENT_COMPONENT_BINARY_READS_ADDITIVE_SCHEMA","old":old,"new_session_rows":sessions,"all_ledger_rows_unchanged":true,"real_hub_startup":"NOT_RUN; compiled prior migration/repository component binary only"})}
func main(){if run()!=nil{os.Stderr.WriteString("NEW_BINARY_COMPAT_PROBE_FAILED\\n");os.Exit(1)}}
'''
commands=[];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
for R,label,code in zip(roots,['old','new'],[oldcode,newcode]):
 p=R/'cmd/l03-compat-probe/main.go';p.parent.mkdir(parents=True);p.write_text(code);(E/('compat-'+label+'-probe.go.txt')).write_text(code)
 cmd=['go','build','-o',str(S/('compat-'+label+'-probe')),'./cmd/l03-compat-probe'];commands.append(cmd)
 with (E/('compat-'+label+'-build.log')).open('w')as out:r=subprocess.run(cmd,cwd=R,env=env,stdout=out,stderr=subprocess.STDOUT)
 assert r.returncode==0,(label,'build failed, see log')
pg=subprocess.Popen(['/tmp/hio-pgtest'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,env=env,text=True);dsn=''
try:
 for line in pg.stdout:
  k,_,v=line.strip().partition('=')
  if k=='DSN':dsn=v
  if k=='READY'and v=='1':break
 assert dsn
 drain=threading.Thread(target=lambda:list(pg.stdout),daemon=True);drain.start()
 cmd=[str(S/'compat-new-probe'),str(S/'compat-old-probe')];commands.append(cmd)
 r=subprocess.run(cmd,input=json.dumps(dsn),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,env=env,text=True);(E/'old-binary-compat.log').write_text(r.stdout)
 row={'SOURCE':source,'parent_binary_source':old,'rc':r.returncode,'commands':commands,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'scope':'actual compiled parent repository/migration component binary on isolated synthetic PG after0126; not full Hub startup','probe_sha256':{label:hashlib.sha256(code.encode()).hexdigest()for label,code in [('old',oldcode),('new',newcode)]}}
 (E/'old-binary-compat.RUN.json').write_text(json.dumps(row,indent=2)+'\n');print(json.dumps(row),flush=True);assert r.returncode==0
finally:
 pg.stdin.close();pg.wait(timeout=60)
