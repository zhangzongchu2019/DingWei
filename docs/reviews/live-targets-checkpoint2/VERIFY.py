import pathlib,json,subprocess,gzip,hashlib
D=pathlib.Path(__file__).resolve().parent;R=D.parents[2];E=D/'evidence'
for l in (D/'SHA256SUMS').read_text().splitlines():
 sha,p=l.split('  ',1);assert hashlib.sha256((R/p).read_bytes()).hexdigest()==sha,p
for item in json.loads((E/'RAW-MANIFEST.json').read_text()):
 raw=gzip.decompress((E/item['file']).read_bytes());assert len(raw)==item['raw_bytes'] and hashlib.sha256(raw).hexdigest()==item['raw_sha256']
s=json.loads((E/'SUMMARY.json').read_text());assert not s['full_release_gates_complete'];source=s['source']
assert subprocess.check_output(['git','rev-parse',source+'^{tree}'],cwd=R,text=True).strip()==s['tree']
for g in s['final_gates']:assert g['source']==source and g['rc']==0
cuts=json.loads((E/'checkpoint2-mutations.json').read_text());records=json.loads((E/'checkpoint2-mutation-gates.json').read_text());assert len(cuts)==22
for m in cuts:
 blob=subprocess.check_output(['git','show',source+':'+m['file']],cwd=R);assert hashlib.sha256(blob).hexdigest()==m['original_sha256']==m['restored_sha256']
 b=next(x for x in records if x['name']==m['name']+'-build');n=next(x for x in records if x['name']==m['name']);r=next(x for x in records if x['name']==m['name']+'-restored')
 assert b['rc']==0 and n['rc']!=0 and n['fail'] and not n['invalid_failure'] and r['rc']==0
 for rec in [b,n,r]:assert hashlib.sha256(gzip.decompress((E/(rec['name']+'.jsonl.gz')).read_bytes())).hexdigest()==rec['sha256']
assert [r['rc'] for r in json.loads((E/'checkpoint2-browser-mutations.json').read_text())]==[1,1,1,0]
print('LIVE_TARGETS_CHECKPOINT2_VERIFY_OK source='+source+' valid_mutations=25 full_release_gates_pending')

source2=json.loads((E/'checkpoint2t-env.json').read_text())['SOURCE_COMMIT']
for g in json.loads((E/'SUPPLEMENT-GATES.json').read_text()):assert g['source']==source2 and g['rc']==0
cuts2=json.loads((E/'checkpoint2t-mutations.json').read_text());records2=json.loads((E/'checkpoint2t-mutation-gates.json').read_text());assert len(cuts2)==25
for m in cuts2:
 blob=subprocess.check_output(['git','show',source2+':'+m['file']],cwd=R);assert hashlib.sha256(blob).hexdigest()==m['original_sha256']==m['restored_sha256']
 b=next(x for x in records2 if x['name']==m['name']+'-build');n=next(x for x in records2 if x['name']==m['name']);r=next(x for x in records2 if x['name']==m['name']+'-restored');assert b['rc']==0 and n['rc']!=0 and n['fail'] and not n['invalid_failure'] and r['rc']==0
 for rec in [b,n,r]:assert hashlib.sha256(gzip.decompress((E/(rec['name']+'.jsonl.gz')).read_bytes())).hexdigest()==rec['sha256']
quality=json.loads((E/'checkpoint2t-quality.json').read_text());assert [r['rc'] for r in quality]==[1,1,1,0,0,0,0]
print('LIVE_TARGETS_CHECKPOINT2_SUPPLEMENT_OK source='+source2+' valid_mutations=28 final_release_gates_pending')
