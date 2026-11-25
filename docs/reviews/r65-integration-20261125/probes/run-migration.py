import json,os,pathlib,subprocess,time
root=pathlib.Path('/tmp/wt-coder-r65-integration-20261125');g=pathlib.Path('/tmp/r65-integration-gates');home=g/'migration-home';home.mkdir(mode=0o700,exist_ok=True);out=g/'migration';out.mkdir(exist_ok=True)
e=json.load(open('/tmp/feishu-addr-b-checkpoint-gates/ENV.json'));e.update(HOME=str(home),B_C_WORKTREE='/tmp/wt-coder-r65-migration-base-20261125',B_CANDIDATE_WORKTREE=str(root),B_MIGRATION_EVIDENCE=str(out),GOFLAGS='-overlay='+str(root/'docs/reviews/r65-integration-20261125/probes/migration-overlay.json'))
cmd=['go','test','-count=1','-v','./docs/reviews/feishu-addr-b-20261125/probes/migration-test','-run','^TestBRealMigrationFreshUpgradeRepeatAndFrozenCRollback$','-timeout=10m'];start=time.time()
with (g/'migration.log').open('w') as f:r=subprocess.run(cmd,cwd=root,env=e,stdout=f,stderr=subprocess.STDOUT)
(g/'migration.json').write_text(json.dumps({'command':cmd,'rc':r.returncode,'uid':os.getuid(),'env':e,'elapsed_s':time.time()-start},indent=2)+'\n');print('migration rc',r.returncode);raise SystemExit(r.returncode)
