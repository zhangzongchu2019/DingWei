from pathlib import Path
import collections,gzip,hashlib,json,re,subprocess
D=Path(__file__).resolve().parent;W=D.parents[2];E=D/'evidence'
def git(*a):return subprocess.check_output(['git',*a],cwd=W)
def sha(b):return hashlib.sha256(b).hexdigest()
def raw(name):
 p=E/name
 return p.read_bytes()if p.exists()else gzip.decompress((E/(name+'.gz')).read_bytes())
def load(name):return json.loads(raw(name))
manifest=json.loads((D/'MANIFEST.json').read_text())
for r in manifest:
 b=(D/r['path']).read_bytes();assert len(b)==r['stored_bytes']and sha(b)==r['stored_sha256'],r['path'];a=gzip.decompress(b)if r['gzip']else b;assert len(a)==r['raw_bytes']and sha(a)==r['raw_sha256'],r['path']
 assert git('show','HEAD:'+str((D/r['path']).relative_to(W)))==b,r['path']
for line in(D/'SHA256SUMS').read_text().splitlines():
 h,p=line.split('  ',1);assert sha((D/p).read_bytes())==h,p
s=load('SOURCE.json');source=s['SOURCE'];base=s['base'];expected={'internal/m8/feishu_sticky_test.go','internal/m8/feishu_sticky_lane_test.go','internal/m8/feishu_reply_route_test.go','internal/m8/feishu_return_address_test.go'}
assert git('show','-s','--format=%P',source).decode().strip()==base
assert git('rev-parse',source+'^{tree}').decode().strip()==s['tree']
assert set(git('diff','--name-only',base,source).decode().splitlines())==expected
for p in git('diff','--name-only',source,'HEAD').decode().splitlines():assert p.startswith(('docs/','openspec/')),p
old_assert_count=0
for r in s['files']:
 p=r['file'];old=git('show',base+':'+p).decode();new=git('show',source+':'+p).decode()
 def assertions(t):return collections.Counter(re.sub(r'\s+','',l.replace('r.now()','r.now'))for l in t.splitlines()if re.search(r'\br14Assert\(|\bt\.(?:Fatal|Fatalf|Error|Errorf)\(',l))
 a,b=assertions(old),assertions(new);assert not a-b;old_assert_count+=sum(a.values())
 assert git('rev-parse',source+':'+p).decode().strip()==r['SOURCE_blob']
assert old_assert_count==177
summaries={}
for label in ['baseline-r14-race','fixed-r14-race','mutant-unsafe-clock','mutant-frozen-clock']:
 meta=load(label+'.RUN.json');rows=[json.loads(l)for l in raw(label+'.log').splitlines()if l.startswith(b'{')];runs=collections.Counter(j['Test']for j in rows if j.get('Action')=='run'and'Test'in j);ends=collections.Counter(j['Test']for j in rows if j.get('Action')in ['pass','fail','skip']and'Test'in j);assert runs==ends and set(runs.values())=={3};terminal=[j['Action']for j in rows if j.get('Action')in ['pass','fail']and'Test'not in j];assert terminal==['pass'if meta['rc']==0 else'fail']
 assert meta['SOURCE']==(base if label=='baseline-r14-race'else source)
 assert '-race'in meta['cmd']and'-count=3'in meta['cmd']
 outcomes=collections.Counter(j['Action']for j in rows if j.get('Action')in ['pass','fail','skip']and'Test'in j)
 summaries[label]={'top':{t for t in runs if'/'not in t},'outcomes':dict(outcomes),'rc':meta['rc']}
 if label in ['baseline-r14-race','fixed-r14-race']:assert meta['status_after']==''and meta['cmd'][-1]=='^TestR14'
b,f=summaries['baseline-r14-race'],summaries['fixed-r14-race'];assert b['rc']==1 and b['outcomes']=={'pass':193,'fail':2};assert f['rc']==0 and f['outcomes']=={'pass':198};assert len(b['top'])==40 and len(f['top'])==41 and f['top']-b['top']=={'TestR14FixtureClockConcurrentSnapshots'}and not b['top']-f['top']
assert b'WARNING: DATA RACE'in raw('baseline-r14-race.log')
assert summaries['mutant-unsafe-clock']['rc']==1 and summaries['mutant-unsafe-clock']['outcomes']=={'fail':1,'pass':2}
assert b'WARNING: DATA RACE'in raw('mutant-unsafe-clock.log')
assert summaries['mutant-frozen-clock']['outcomes']=={'fail':3}and summaries['mutant-frozen-clock']['rc']==1
assert b'R14_FAKE_CLOCK_ADVANCE_AND_ROLLBACK_VISIBLE'in raw('mutant-frozen-clock.log')
for label in ['mutant-unsafe-clock','mutant-frozen-clock']:assert b'build failed'not in raw(label+'.log')
c=load('canonical.RUN.json');assert c['SOURCE']==source and c['rc']==0 and c['status_after']==''
profiles=[json.loads(l.split('HELPER_GATE_RESULT ',1)[1])for l in raw('canonical.log').decode().splitlines()if l.startswith('HELPER_GATE_RESULT ')];assert len(profiles)==2 and {x['profile']for x in profiles}=={'claude','codex'}and all(x['rc']==0 and x['actual']==x['expected']==1497 and x['files']==109 and x['actual_SH_DRIVER']==x['profile']for x in profiles)
assert b'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2'in raw('canonical.log')
for label in ['strict','docs-strict']:assert load(label+'.RUN.json')['rc']==0
assert load('run-environment.json')['uid']==1001
if (E/'cleanup.json').exists():
 j=load('cleanup.json');assert j['all_absent']and j['cwd_occupants']==[]
print('VERIFY_OK',len(manifest),'artifacts; SOURCE4tests;177 original assertion lines; baseline race1/fixed198PASS;2 valid knives;canonical+strict0')
