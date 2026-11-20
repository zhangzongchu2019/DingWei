import pathlib,json,subprocess,gzip,hashlib,collections
D=pathlib.Path(__file__).resolve().parent;R=D.parents[2];E=D/'evidence'
def sha(b):return hashlib.sha256(b).hexdigest()
for line in (D/'SHA256SUMS').read_text().splitlines():
 h,p=line.split('  ',1);assert sha((R/p).read_bytes())==h,p
manifest=json.loads((E/'RAW-MANIFEST-FINAL.json').read_text())
def read_raw(name):
 x=next(x for x in manifest if x['original']==name)
 if 'parts' in x:return b''.join(gzip.decompress((E/p['file']).read_bytes()) for p in x['parts'])
 return gzip.decompress((E/x['file']).read_bytes())
for x in manifest:
 if 'parts' in x:
  for p in x['parts']:
   part=(E/p['file']).read_bytes();assert sha(part)==p['sha256'];part=gzip.decompress(part);assert len(part)==p['raw_bytes'] and sha(part)==p['raw_sha256']
 raw=read_raw(x['original']);assert len(raw)==x['raw_bytes'] and sha(raw)==x['raw_sha256']
c=json.loads(read_raw('FINAL-COMPLETE.json'));source=c['source']
assert source=='dba709f47bec9abe38dd583208f8f58d632eab51' and c['complete'] and c['stages']==19 and c['m8_green']>=3
assert subprocess.check_output(['git','rev-parse',source+'^{tree}'],cwd=R,text=True).strip()=='1b4d66ddd569446f411f6afbe0910c5a466d9869'
gates=json.loads((E/'FINAL-GATES.json').read_text());assert len(gates)==19
for g in gates:
 assert g['source']==source
 raw=read_raw('final-'+g['name']+'.log');assert sha(raw)==g['sha256']
 counts=collections.Counter();fails=[];interrupt=[]
 for line in raw.splitlines():
  try:j=json.loads(line)
  except:continue
  if not isinstance(j,dict):continue
  t=j.get('Test');a=j.get('Action');o=j.get('Output','')
  if t and a in ['pass','fail','skip']:
   counts[a+'_all']+=1
   if '/' not in t:counts[a+'_top']+=1
   if a=='fail':fails.append(t)
  if 'interrupted (9)' in o or 'SQLITE_INTERRUPT' in o:interrupt.append({'test':t,'output':o.rstrip()})
 assert dict(counts)==g['counts'] and fails==g['fail'] and interrupt==g['interrupt'],g['name']
 if not g['name'].startswith('m8-r'):assert g['rc']==0,g['name']
rounds=[g for g in gates if g['name'].startswith('m8-r')];assert [g['name'] for g in rounds]==['m8-r'+str(i) for i in range(1,6)]
assert sum(g['rc']==0 for g in rounds)==c['m8_green']
allowed={'TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent','TestSessionNameReconnectKeepsNameAndReleaseReuses','TestViewMentionRoute/a_peer_without_delivery_ack_v1_is_not_sent_to'}
for g in rounds:
 assert all(t in allowed or (t=='TestViewMentionRoute' and 'TestViewMentionRoute/a_peer_without_delivery_ack_v1_is_not_sent_to' in g['fail']) for t in g['fail'])
 assert all(x['test'] in allowed|{'TestViewMentionRoute'} for x in g['interrupt'])
 if g['rc']!=0:assert g['fail'] and g['interrupt']
canonical=read_raw('final-canonical.log')
assert b'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in canonical
receipt=read_raw('final-browser.receipt.txt').decode()
assert 'aggregate_rc=0' in receipt
suite_lines=[line for line in receipt.splitlines() if line.startswith('suite.') and '.rc=' in line];assert len(suite_lines)==57 and all(line.endswith('.rc=0') for line in suite_lines)
equal=json.loads((E/'MUTATION-SOURCE-EQUALITY.json').read_text());assert equal['full_gate_source']==source
for f in equal['equal_files']:
 for s in [equal['mutation_source'],source]:assert sha(subprocess.check_output(['git','show',s+':'+f['file']],cwd=R))==f['sha256']
assert subprocess.check_output(['git','diff','--name-only',equal['mutation_source'],source,'--','cmd','internal','go.mod','go.sum','VERSION'],cwd=R,text=True).splitlines()==equal['intentional_test_diff']==['cmd/workpulse/migrate_refuse_test.go']
for p,h in equal['equal_objects'].items():
 for s in [equal['mutation_source'],source]:assert subprocess.check_output(['git','rev-parse',s+':'+p],cwd=R,text=True).strip()==h
subprocess.run(['python3','docs/reviews/live-targets-checkpoint2/VERIFY.py'],cwd=R,check=True)
print('LIVE_TARGETS_FINAL_VERIFY_OK',source,'stages',len(gates),'m8_green',c['m8_green'],'reused_valid_mutations',28)
