from pathlib import Path
import subprocess,json,datetime,time,os
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204')
while not (E/'POST_PG_DONE').exists():time.sleep(5)
assert (E/'ALL_GATES_DONE').exists()
packages=['libgtk-4-1','libgraphene-1.0-0','libxslt1.1','libevent-2.1-7t64','libgstreamer-plugins-base1.0-0','libgstreamer-plugins-bad1.0-0','libgstreamer-gl1.0-0','libavif16','libharfbuzz-icu0','libwayland-server0','libmanette-0.2-0','libenchant-2-2','libsecret-1-0','libhyphen0','libgles2','libx264-164','libx264-dev','glib-networking']
opts=['-o','Acquire::Retries=0','-o','Acquire::http::Timeout=20','-o','Acquire::https::Timeout=20','-o','APT::Update::Error-Mode=any']
rows=[]
for name,cmd in [('webkit-apt-update',['sudo','-n','timeout','180s','apt-get','update',*opts]),('webkit-apt-plan-after-update',['apt-get','--simulate','install','--no-install-recommends','--no-upgrade',*packages])]:
 start=datetime.datetime.now(datetime.timezone.utc).isoformat();print('START',name,start,flush=True)
 with (E/(name+'.log')).open('w')as f:rc=subprocess.call(cmd,stdout=f,stderr=subprocess.STDOUT)
 rows.append({'name':name,'cmd':cmd,'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()})
 (E/'apt-update-plan-results.json').write_text(json.dumps(rows,indent=2)+'\n');print('END',name,rc,flush=True)
(E/'apt-requested-packages.json').write_text(json.dumps(packages,indent=2)+'\n')
(E/'APT_PLAN_DONE').write_text(datetime.datetime.now(datetime.timezone.utc).isoformat()+'\n')
