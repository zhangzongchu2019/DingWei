import os,sys,json,subprocess,time,datetime,pathlib,shutil,hashlib
label=sys.argv[1];root=pathlib.Path(sys.argv[2]);g=pathlib.Path('/tmp/r67-integration-gates');g.mkdir(mode=0o700,exist_ok=True)
e=json.load(open('/tmp/feishu-addr-b-checkpoint-gates/ENV.json'));home=g/(label+'-home');home.mkdir(mode=0o700,exist_ok=True);e['HOME']=str(home);e['PYTHONPATH']=str(root/'tools/sessionhelper');e['TZ']='UTC';e['HUB_TEST_PG_STRICT']='1';e['HUB_TEST_PG_SKIP_OK']='0'
official=pathlib.Path('/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin');e['PATH']=str(official)+':'+e['PATH'];e['GOTOOLCHAIN']='local'

if label.startswith('browser'):
 e['PW_WEBKIT_EXECUTABLE']='/tmp/coder-view-idle-h2-tls/webkit266-tls-run.sh'
 e['NODE_PATH']='/tmp/coder-view-idle-h2-tls/node_modules'
cmd=sys.argv[3:];start=time.time();utc=lambda:datetime.datetime.now(datetime.timezone.utc).isoformat();head=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
meta={'label':label,'command':cmd,'cwd':str(root),'uid':os.getuid(),'start_utc':utc(),'env':e,'head':head,'dirty':bool(subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True))}
if label.startswith('build'):
 e['SOURCE_COMMIT']=head;p=pathlib.Path(shutil.which('go',path=e['PATH'])).resolve();assert str(p).startswith('/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.')
 assert hashlib.sha256(p.read_bytes()).hexdigest()=='0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4'
 meta['go_readlink']=str(p);meta['go_sha256']=hashlib.sha256(p.read_bytes()).hexdigest();meta['go_version']=subprocess.check_output([str(p),'version'],env=e,cwd=root,text=True).strip();(g/'TOOLCHAIN.txt').write_text('SOURCE_COMMIT='+head+'\nGO_READLINK='+str(p)+'\nGO_SHA256='+meta['go_sha256']+'\nGO_VERSION='+meta['go_version']+'\nUID='+str(os.getuid())+'\n')
with open(g/(label+'.log'),'w') as out:r=subprocess.run(cmd,cwd=root,env=e,stdout=out,stderr=subprocess.STDOUT)
meta.update(rc=r.returncode,end_utc=utc(),elapsed_s=time.time()-start);(g/(label+'.json')).write_text(json.dumps(meta,indent=2)+'\n');print(json.dumps({'label':label,'rc':r.returncode,'elapsed_s':meta['elapsed_s']}));sys.exit(r.returncode)
