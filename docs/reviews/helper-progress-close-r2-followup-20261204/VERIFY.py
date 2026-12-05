from pathlib import Path
import hashlib,json,gzip,re,subprocess
D=Path(__file__).resolve().parent;R=D.parents[2];E=D/'evidence'
SOURCE='cb36fa3d89ab70fa9f92674e371dcb1e6da17a72'
OLD='5c1c9cc6b69fc14fa307ec290664842548d93898'
MAIN='1d5941bc690182d7c54250833e665229f9614cb5'
UPSTREAM='3b8bd09f33403c02d8b4ca41b31465daddf8903f'
def git(*args):return subprocess.check_output(['git',*args],cwd=R)
def sha(b):return hashlib.sha256(b).hexdigest()
def read(name):
 p=E/name
 return p.read_bytes()if p.exists()else gzip.decompress((E/(name+'.gz')).read_bytes())
manifest=json.loads((D/'MANIFEST.json').read_text())
for item in manifest:
 p=D/item['path'];assert D in p.resolve().parents
 b=p.read_bytes();assert sha(b)==item['sha256'] and len(b)==item['size'],p
 original=gzip.decompress(b)if item['gzip']else b
 assert sha(original)==item['original_sha256'] and len(original)==item['original_size'],p
changed=git('diff','--name-only',OLD,SOURCE).decode().splitlines()
assert [p for p in changed if not p.startswith(('docs/','openspec/'))]==['internal/m8/console_pwa.go','internal/m8/console_pwa_test.go']
for p in ['internal/m8/console_pwa.go','internal/m8/console_pwa_test.go']:
 assert git('rev-parse',SOURCE+':'+p)==git('rev-parse',UPSTREAM+':'+p),p
for p in ['view-service/console-safari-ux-regression.js','view-service/console-pwa-layout-regression.js']:
 assert git('rev-parse',OLD+':'+p)==git('rev-parse',MAIN+':'+p),p
# Historical R2 publication boundary; later R3/main code is a separate SOURCE.
checkpoint='807c3e795f8a960a653f5f6a90ebcade78e8ae62'
subprocess.run(['git','merge-base','--is-ancestor',checkpoint,'HEAD'],cwd=R,check=True)
for p in git('diff','--name-only',SOURCE,checkpoint).decode().splitlines():
 assert p.startswith(('docs/','openspec/')),p
for item in manifest:
 p=D/item['path'];assert git('show','HEAD:'+str(p.relative_to(R)))==p.read_bytes(),p
oldreceipt=read('old5c-full.receipt').decode();oldrc={n:int(rc)for n,rc in re.findall(r'^suite\.(.*?)\.rc=(-?\d+)$',oldreceipt,re.M)}
assert len(oldrc)==96 and oldrc['console_safari_ux_chromium']==1 and oldrc['console_safari_ux_webkit']==1 and oldrc['console_pwa_layout']==2
assert oldrc['console_pwa_webkit']==oldrc['console_pwa_real_webkit']==0
base=json.loads(read('baseline-results.json'));assert len(base)==3 and all(j['source']==MAIN and j['rc']==0 and j['status_after']==''for j in base)
assert b'PWA_REAL_CONSOLE_CONTROLS_IN_TOOLBAR'in read('pwa-protection-old-red.log')
assert json.loads(read('pwa-protection-old-red.RUN.json'))['rc']==1
receipt=read('browser-full-new-source.receipt').decode();rcs={n:int(rc)for n,rc in re.findall(r'^suite\.(.*?)\.rc=(-?\d+)$',receipt,re.M)}
names=re.findall(r'^=== browser suite: (.*?) ===',read('browser-full-new-source.log').decode(),re.M)
assert list(rcs)==names==list(oldrc) and len(names)==96
assert {n:v for n,v in rcs.items()if v}=={'inbox_lag_chromium':1}
assert 'commit_sha='+SOURCE in receipt
for name in ['build-new-source','pg-three-packages','browser-full-new-source']:
 j=json.loads(read(name+'.RUN.json'));assert j['source']==SOURCE and j['status_after']==''
assert json.loads(read('build-new-source.RUN.json'))['rc']==0
assert json.loads(read('pg-three-packages.RUN.json'))['rc']==1
for j in json.loads(read('post-pg-results.json')):
 assert j['source']in [SOURCE,MAIN] and j['status_after']==''
pairs=json.loads(read('pg-path-paired-summary.json'))
assert [j['three_subtest_outcomes']for j in pairs]==[['fail']*3,['fail']*3,['pass']*3,['pass']*3]
assert json.loads(read('post-pg-results.json'))[-1]['label']=='pg-recheck-internal-m8' and json.loads(read('post-pg-results.json'))[-1]['rc']==0
for j in json.loads(read('native-webkit-results.json')):
 assert j['source']==SOURCE and j['rc']==0 and j['custom_executable_override']is False and j['custom_library_override']is False
peer='174723f2e5a4da0dc9f272425cc46e514904e821'
for name in ['webkit-environment.json','console-pwa-webkit.startup.stderr','console-pwa-real-webkit.startup.stderr']:
 assert read('reviewer-webkit-original/'+name)==git('show',peer+':docs/reviews/helper-progress-close-20261204/evidence/'+name)
summary=json.loads(read('FINAL-RESULTS.json'))
assert summary['source']==SOURCE and summary['suite_rcs']==rcs
assert summary['browser_rc']==json.loads(read('browser-full-new-source.RUN.json'))['rc']
assert 'aggregate_rc='+str(summary['browser_rc'])in receipt
print('VERIFY_OK',len(manifest),'artifacts; 96-suite execution, exact upstream blobs, main baseline, original failures, native environment and source scope match')

# System dependency audit: no new install, exact historical57 delta and current signature provenance.
A=E/'system-dependencies'
register=json.loads((A/'packages-full-source-register.json').read_text());assert len(register)==57
assert sum(x['before'] is None for x in register)==52 and sum(x['before'] is not None for x in register)==5
assert all(x['source_url'].startswith('https://archive.ubuntu.com/ubuntu/pool/') for x in register)
assert json.loads((A/'dpkg-delta-crosscheck.json').read_text())['exact_match']
sp=json.loads((A/'signed-index-proof.json').read_text());assert all(v==['F6ECB3762474EDA9D21B7022871920D1991BC93C']for v in sp['fingerprints'].values())
sc=json.loads((A/'source-cleanup-audit.json').read_text());assert sc['task_source_absent'] and not sc['persistent_config_mentions_task_path']
assert all(x['before_first_install']for x in sc['system_sources'])
print('DEPENDENCY_AUDIT_OK container overlay root,52new5updated,exact URLs,current signed metadata,temporary source absent; peer visibility not invented')

cleanup=json.loads((A/'audit-scratch-cleanup.json').read_text());assert cleanup['all_absent'] and cleanup['dpkg_status_same_during_publication_and_cleanup'] and not cleanup['cwd_occupied']

peer_visibility=json.loads((A/'peer-visibility-comparison.json').read_text())
assert peer_visibility['peer']['upper_snapshot']==132 and peer_visibility['local_existing_evidence']['upper_snapshot']==126
assert peer_visibility['peer']['mount_namespace']!=peer_visibility['local_existing_evidence']['mount_namespace']
assert peer_visibility['peer']['packages']['libevent-core-2.1-7t64']=='2.1.12-stable-9ubuntu2'
assert not peer_visibility['system_changes_this_followup']
print('PEER_VISIBILITY_OK inspected togpt60 root differs; no all-seat or new browser claim')
