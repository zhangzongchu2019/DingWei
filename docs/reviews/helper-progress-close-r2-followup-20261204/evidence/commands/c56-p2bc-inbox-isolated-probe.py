from pathlib import Path
import json,subprocess,time,datetime
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204');S=Path('/data/ai-dev-data/c56bc3');R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203');B=Path('/tmp/wt-c56-p2bc-baseline-1d-20261204')
while not (E/'INBOX_PAIRED_DONE').exists():time.sleep(5)
env=json.loads((E/'env.json').read_text());rows=[]
for name,root in [('candidate',R),('main1d',B)]:
 text=(root/'view-service/inbox-lag-regression.js').read_text()
 text=text.replace("path.join(__dirname,'renderer-canary-sse.html')",json.dumps(str(root/'view-service/renderer-canary-sse.html')))
 if name=='main1d':
  assert text.count("await strip.waitFor({state:'visible'});")==1
  text=text.replace("await strip.waitFor({state:'visible'});","await strip.waitFor({state:width>=768?'visible':'attached'});")
 assertion="assert.equal(await strip.textContent(),'排队采样已过期');"
 assert text.count(assertion)==1
 diagnostic="try {"+assertion+"} catch(error) { console.error('EXPIRY_FAILURE_STATE',JSON.stringify(await page.evaluate(()=>({state:inboxLagState.state,record:inboxLagState.record,last:inboxLagState.last,agent:stats.agentID,now:performance.now(),hidden:document.hidden,resourcePending:!!resourcePending,inboxLagPending:!!inboxLagPending,closed:viewRefreshClosed})))); throw error; }"
 text=text.replace(assertion,diagnostic)
 probe=S/('inbox-'+name+'-expiry-probe.js');probe.write_text(text);(E/probe.name).write_text(text)
for n in range(1,4):
 for name,root in [('candidate',R),('main1d',B)]:
  probe=S/('inbox-'+name+'-expiry-probe.js');cmd=['node','--require','/tmp/c56-p2bc-inbox-preload.cjs',str(probe)];label='inbox-expiry-'+name+'-'+str(n)
  start=datetime.datetime.now(datetime.timezone.utc).isoformat();print('START',label,start,flush=True)
  with (E/(label+'.log')).open('w')as f:rc=subprocess.call(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT)
  rows.append({'label':label,'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'cmd':cmd,'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'probe_scope':'Same expiry assertion and fixture; main mobile wait uses attached to reach hidden 390px status. Candidate assertions unchanged. Diagnostics only on expiry failure.'});(E/'inbox-expiry-results.json').write_text(json.dumps(rows,indent=2)+'\n');print('END',label,rc,flush=True)
(E/'INBOX_EXPIRY_DONE').write_text(datetime.datetime.now(datetime.timezone.utc).isoformat()+'\n')
