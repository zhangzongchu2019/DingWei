import subprocess,re,json,os,datetime,hashlib
from pathlib import Path
root=Path('/tmp/wt-coder56-p2bc-mutations-20261203')
out=Path('/tmp/delivery-backlog-p2bc-evidence-20261203/accepted-mutations-extra');out.mkdir(parents=True,exist_ok=True)
source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
def body(text,name):
 m=re.search(r'^func '+re.escape(name)+r'\(.*?^}\n',text,re.S|re.M)
 if not m: raise ValueError(name)
 return m.group()
def baseline_func(path,name):
 new=(root/path).read_text();old=subprocess.check_output(['git','show','70a8baf4:'+path],cwd=root,text=True)
 return new.replace(body(new,name),body(old,name),1)
cases=[
 ('owned-no-replay','internal/store/sqlite.go',lambda p:(root/p).read_text().replace(" AND (COALESCE(ack_protocol,0)<>2 OR (state IN ('queued','sent') AND delivered_at IS NULL AND injected_at IS NULL))", "",1),'./internal/store','^TestDeliveryPersistenceNeverReplaysV2OwnedOrUnknown$','DBP_'),
 ('old-dead','internal/store/sqlite.go',lambda p:(root/p).read_text().replace("WHERE id=? AND state IN ('queued','sent','capability_pending')", "WHERE id=?",1),'./internal/store','^TestDeliveryPersistenceOldDeadOnlyInventoryNoResurrection$','DBP_'),
]
# Same allowlist environment and isolated test settings as the source gate.
r=Path('/tmp/delivery-backlog-p2bc-run.py').read_text();r=r[:r.index("meta={'command'")]
# use a small explicit isolated process per cut, no live helper or credentials.
results=[]
for label,path,mutate,pkg,pattern,assertion in cases:
 original=(root/path).read_bytes();cut=out/label;cut.mkdir(exist_ok=True)
 try:
  changed=mutate(path)
  if changed.encode()==original: raise RuntimeError('mutation did not change source')
  (root/path).write_text(changed)
  (cut/'INPUT.diff').write_bytes(subprocess.check_output(['git','diff'],cwd=root))
  # Generate a private runner by adapting the tested source-gate orchestrator.
  runner=Path('/tmp/p2bc-cut-runner.py');script=Path('/tmp/delivery-backlog-p2bc-run.py').read_text().replace('/tmp/wt-coder56-delivery-backlog-p2bc-20261203',str(root));runner.write_text(script)
  cmd=['python3',str(runner),'accepted-mutations',label,'go','test',pkg,'-run',pattern,'-count=1','-timeout=5m','-json']
  rc=subprocess.run(cmd).returncode
  raw=Path('/tmp/delivery-backlog-p2bc-evidence-20261203/gates/accepted-mutations')/label/'raw.log'
  text=raw.read_text()
  named_fail=any(json.loads(l).get('Action')=='fail' and json.loads(l).get('Test') for l in text.splitlines() if l.startswith('{'))
  valid=rc!=0 and named_fail and assertion in text and '[build failed]' not in text
  row=dict(label=label,rc=rc,business_red=bool(valid),pattern=pattern,assertion=assertion,source=source)
  results.append(row);print(json.dumps(row),flush=True)
 finally:(root/path).write_bytes(original)
 (out/'RESULTS.json').write_text(json.dumps(results,indent=2)+'\n')
