import os,sys,json,subprocess,time,datetime,pathlib
label=sys.argv[1];root=pathlib.Path('/tmp/wt-coder-view-idle-stream-20261126');g=pathlib.Path('/tmp/view-idle-gates');g.mkdir(mode=0o700,exist_ok=True)
e=json.load(open('/tmp/feishu-addr-b-checkpoint-gates/ENV.json'));home=g/(label+'-home');home.mkdir(mode=0o700,exist_ok=True);e['HOME']=str(home);e['PYTHONPATH']=str(root/'tools/sessionhelper');e['PW_WEBKIT_EXECUTABLE']='/tmp/coder-view-idle-h2-tls/webkit266-tls-run.sh'
e['NODE_PATH']='/tmp/coder-view-idle-h2-tls/node_modules';cmd=sys.argv[2:];start=time.time();utc=lambda:datetime.datetime.now(datetime.timezone.utc).isoformat();m={'label':label,'command':cmd,'cwd':str(root),'uid':os.getuid(),'start_utc':utc(),'env':e,'head':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()}
with open(g/(label+'.log'),'w') as out:r=subprocess.run(cmd,cwd=root,env=e,stdout=out,stderr=subprocess.STDOUT)
m.update(rc=r.returncode,end_utc=utc(),elapsed_s=time.time()-start);(g/(label+'.json')).write_text(json.dumps(m,indent=2)+'\n');print(json.dumps({'label':label,'rc':r.returncode,'elapsed_s':m['elapsed_s']}));sys.exit(r.returncode)
