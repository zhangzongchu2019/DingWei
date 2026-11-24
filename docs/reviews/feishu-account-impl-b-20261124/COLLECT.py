#!/usr/bin/env python3
"""Only completed immutable-source receipts may be collected as final evidence."""
import datetime,gzip,hashlib,json,os,pathlib,re,shutil,subprocess
HERE=pathlib.Path(__file__).resolve().parent;ROOT=HERE.parents[2];RUN=pathlib.Path('/tmp/fb-gates');OUT=HERE/'evidence'
BASE='dad976f71216e4bb88eac2a31de1149369fb395d';SOURCE='6ff8ce6767839b533af68562b2b7ee2e52857d57'
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT)
def archive(name,path):
 data=path.read_bytes();plain=gzip.decompress(data) if path.suffix=='.gz' else data
 for k,v in os.environ.items():
  if re.search('(SECRET|PASSWORD|TOKEN|API_KEY)',k) and len(v)>=12:assert v.encode() not in plain,'redact '+name
 if path.suffix=='.gz':(OUT/name).write_bytes(data)
 else:
  with gzip.GzipFile(filename=str(OUT/(name+'.gz')),mode='wb',mtime=0) as f:f.write(data)
def go_summary(path):
 packages={};skips=[];logs={}
 for line in path.read_text().splitlines():
  try:o=json.loads(line)
  except ValueError:continue
  name=o['Package'].rsplit('/',1)[-1];p=packages.setdefault(name,dict(rc=None,passed=0,skipped=0,failed=[]));key=(name,o.get('Test'))
  if o['Action']=='output':logs.setdefault(key,[]).append(o.get('Output','').strip())
  if o.get('Test'):
   if o['Action']=='pass':p['passed']+=1
   if o['Action']=='fail':p['failed'].append(o['Test'])
   if o['Action']=='skip':p['skipped']+=1;skips.append(dict(package=name,test=o['Test'],reason=[x for x in logs.get(key,[]) if x and not x.startswith(('=== RUN','--- SKIP'))][-3:]))
  elif o['Action'] in ('pass','fail'):p['rc']=int(o['Action']=='fail')
 return packages,skips

def main():
 OUT.mkdir(exist_ok=True)
 go=json.loads((RUN/'go-reviewed-full.json').read_text());helper=json.loads((RUN/'helper-delivery-full.json').read_text());browser=json.loads((RUN/'browser-full.json').read_text())
 assert go['source']==helper['source']==SOURCE and go['rc']==1 and helper['rc']==browser['rc']==0
 packages,skips=go_summary(RUN/'go-reviewed-full.log')
 assert len(packages)==13 and all(p['rc'] is not None for p in packages.values())
 assert packages['version']['failed']==['TestR60ReleasePins']
 assert all(p['rc']==0 and not p['failed'] for n,p in packages.items() if n!='version')
 text=(RUN/'helper-delivery-full.log').read_text();assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in text
 profiles=[json.loads(s.split('HELPER_GATE_RESULT ',1)[1]) for s in text.splitlines() if s.startswith('HELPER_GATE_RESULT ')]
 assert len(profiles)==2 and all(p['rc']==0 and p['expected']==p['actual']==1299 and p['files']==97 for p in profiles)
 receipt=dict(l.split('=',1) for l in (RUN/'browser-receipt.txt').read_text().splitlines() if '=' in l)
 suites={k[6:-3]:int(v) for k,v in receipt.items() if k.startswith('suite.') and k.endswith('.rc')}
 assert len(suites)==60 and all(v==0 for v in suites.values())
 # Browser suites/runner and all application production files are identical.
 bsrc=receipt['commit_sha'];diff=git('diff','--name-only',bsrc,SOURCE).decode().splitlines()
 assert all(p.endswith('_test.go') for p in diff),diff
 runtime=git('diff','--name-only',bsrc,SOURCE,'--','view-service','tools/run-browser-regressions.py','cmd/workpulse','internal/m8','internal/feishu','internal/model','internal/bus','internal/extwire','internal/identity','internal/feishulogin','internal/mcpgw').decode().splitlines()
 assert not runtime,runtime
 mutations=json.loads((RUN/'mutations-delivery/MUTATIONS.json').read_text());restored=json.loads((RUN/'mutations-delivery/RESTORED.json').read_text())
 assert len(mutations)==21 and all(m['source']==SOURCE and m['effective'] and m['rc']!=0 for m in mutations) and restored['rc']==0 and restored['source']==SOURCE
 strict=(RUN/'openspec.log').read_text();m=re.search(r'Totals: (\d+) passed, (\d+) failed',strict);assert m and m[2]=='0'
 paths=git('diff','--name-only',BASE,SOURCE,'--','cmd','internal','tools','view-service').decode().splitlines()
 source=dict(repository='wego-ai/dingwei',baseline=BASE,source_commit=SOURCE,source_tree=git('rev-parse',SOURCE+'^{tree}').decode().strip(),uid=os.getuid(),go_binary_source='Ubuntu package; tests only, no release artifacts',source_sha256={p:hashlib.sha256(git('show',SOURCE+':'+p)).hexdigest() for p in paths})
 (OUT/'SOURCE.json').write_text(json.dumps(source,ensure_ascii=False,indent=2)+'\n')
 audit=[]
 for path in paths:
  if not path.endswith('_test.go'):continue
  d=git('diff','--unified=3',BASE,SOURCE,'--',path).decode();audit.append(dict(path=path,new_file='new file mode' in d,removed_test_functions=re.findall(r'^-func (Test\w+)',d,re.M),diff=d))
 assert all(not r['removed_test_functions'] for r in audit)
 (OUT/'TEST_CHANGE_AUDIT.json').write_text(json.dumps(audit,ensure_ascii=False,indent=2)+'\n')
 go['packages']=packages;helper['profiles']=profiles;browser['suites']=suites;browser['engine_lines']=re.findall(r'^ENGINE=.*$',(RUN/'browser-full.log').read_text(),re.M)
 gates=dict(source=SOURCE,utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),go=go,helper=helper,browser=browser,openspec=dict(passed=int(m[1]),failed=0),mutations=dict(total=21,business_red=21),restored=restored,live=dict(status='SKIP',cases=['FB-LIVE-01 real bot register/login union','FB-LIVE-02 real MCP OAuth observation','FB-LIVE-03 owner actual N3 list'],reason='no leader authorized real Feishu/production window'))
 (OUT/'GATES.json').write_text(json.dumps(gates,ensure_ascii=False,indent=2)+'\n');(OUT/'SKIPS.json').write_text(json.dumps(skips,ensure_ascii=False,indent=2)+'\n')
 (OUT/'BROWSER_SOURCE_EQUIVALENCE.json').write_text(json.dumps(dict(receipt_source=bsrc,delivery_source=SOURCE,changed_paths=diff,production_browser_diff=runtime),indent=2)+'\n')
 for name,path in [('go-reviewed.log',RUN/'go-reviewed-full.log'),('helper.log',RUN/'helper-delivery-full.log'),('browser.log',RUN/'browser-full.log'),('openspec.log',RUN/'openspec.log'),('restored.log',RUN/'mutations-delivery/RESTORED.log'),('browser-env-missing.log',RUN/'browser-env-missing.log')]:archive(name,path)
 shutil.copyfile(RUN/'browser-receipt.txt',OUT/'browser-receipt.txt');shutil.copyfile(RUN/'occupancy.json',OUT/'OCCUPANCY.json');shutil.copyfile(RUN/'mutations-delivery/MUTATIONS.json',OUT/'MUTATIONS.json')
 (OUT/'mutations').mkdir(exist_ok=True)
 for p in (RUN/'mutations-delivery').glob('*.log.gz'):shutil.copyfile(p,OUT/'mutations'/p.name)
 # Baseline version evidence is immutable from A; source remains byte-identical.
 old='internal/version/helper_0233_test.go';assert git('show',BASE+':'+old)==git('show',SOURCE+':'+old)
 shutil.copyfile(ROOT/'docs/reviews/feishu-reply-route-impl-a-20261123/evidence/baseline-version.log.gz',OUT/'baseline-version.log.gz')
 (OUT/'BASELINE_VERSION.json').write_text(json.dumps(dict(baseline='2c16b482f210a4a454032aff9353a113cf5510fc',rc=1,source_test_unchanged_from_A=True,test='TestR60ReleasePins'),indent=2)+'\n')
 print('COLLECT_OK source='+SOURCE+' helper=0 browser=60/0 mutations=21/21; version=BASELINE_RED')
if __name__=='__main__':main()
