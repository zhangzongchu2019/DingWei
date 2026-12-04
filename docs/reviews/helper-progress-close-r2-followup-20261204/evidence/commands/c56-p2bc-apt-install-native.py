from pathlib import Path
import json,subprocess,datetime,time
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204')
while not (E/'INBOX_EXPIRY_DONE').exists():time.sleep(3)
rows=json.loads((E/'apt-official-results.json').read_text());assert all(j['rc']==0 for j in rows)
plan=(E/'webkit-apt-official-plan.log').read_text();assert not any(x.startswith('Remv ')for x in plan.splitlines())
opts=json.loads((E/'apt-isolated-options.json').read_text());pkgs=json.loads((E/'apt-requested-packages.json').read_text())
(E/'dpkg-before.txt').write_bytes(subprocess.check_output(['dpkg-query','-W','-f=${Package}\t${Version}\n']))
cmd=['sudo','-n','env','DEBIAN_FRONTEND=noninteractive','NEEDRESTART_MODE=l','apt-get',*opts,'-o','Dpkg::Options::=--force-confold','install','-y','--no-install-recommends','--no-upgrade',*pkgs]
start=datetime.datetime.now(datetime.timezone.utc).isoformat();print('START install',start,flush=True)
with (E/'webkit-apt-install.log').open('w')as f:rc=subprocess.call(cmd,stdout=f,stderr=subprocess.STDOUT)
(E/'webkit-apt-install.RUN.json').write_text(json.dumps({'cmd':cmd,'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'reviewed_plan':'51 new dependency packages, 5 graphics/libevent dependency upgrades, zero removals; temporary signed official HTTPS source only; no system source edits'},indent=2)+'\n');print('END install',rc,flush=True)
(E/'dpkg-after.txt').write_bytes(subprocess.check_output(['dpkg-query','-W','-f=${Package}\t${Version}\n']))
raise SystemExit(subprocess.call(['python3','-u','/tmp/c56-p2bc-native-webkit.py']))
