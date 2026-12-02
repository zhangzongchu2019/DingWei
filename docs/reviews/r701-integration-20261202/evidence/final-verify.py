from pathlib import Path
import subprocess,json,hashlib,gzip
w=Path(__file__).resolve().parents[4];r=w/'docs/reviews/r701-integration-20261202';src='b8f440c39ef91dd6362839ec9bcbf96afa8fca80'
def git(*args):return subprocess.check_output(['git',*args],cwd=w,text=True).strip()
assert not git('status','--porcelain')
assert git('merge-base',src,'HEAD')==src
for name in git('diff','--name-only',src,'HEAD').splitlines():assert name.startswith(('docs/','openspec/')),name
summary=json.loads((r/'evidence/GATE-SUMMARY.json').read_text())
for k in ['source/build','source/helper-package','source/pg-full','source/browser-full','source/openspec','targeted/group-reply-locked-python','targeted/allowlist-and-version']:
 x=summary[k];assert x['rc']==0 and x['source']==src and not x['dirty'] and x['status_after']=='',k
b=summary['source/browser-full'];assert b['browser_suite_count']==92 and b['browser_rc_counts']=={'0':92} and 'commit_sha='+src in b['browser_receipt']
pg=summary['source/pg-full'];assert pg['counts']['packages']['pass']==2 and pg['counts']['packages']['fail']==0 and not pg['failed_tests']
raw=gzip.decompress((r/'evidence/gates/source/pg-full/raw.log.gz').read_bytes()).decode();ev=[json.loads(l) for l in raw.splitlines() if l.startswith('{')];assert any(x.get('Action')=='pass' and x.get('Test')=='TestGroupReplyMCP' for x in ev);assert not any(x.get('Action') in ('fail','skip') and x.get('Test')=='TestGroupReplyMCP' for x in ev)
for row in json.loads((r/'RAW-INDEX.json').read_text()):
 p=r/row['gzip_path'];raw=gzip.decompress(p.read_bytes());assert len(raw)==row['bytes'] and hashlib.sha256(raw).hexdigest()==row['sha256'];assert hashlib.sha256(p.read_bytes()).hexdigest()==row['gzip_sha256']
for line in (r/'SHA256SUMS').read_text().splitlines():
 h,name=line.split('  ',1);assert hashlib.sha256((r/name).read_bytes()).hexdigest()==h,name
 blob=subprocess.check_output(['git','show','HEAD:'+str((r/name).relative_to(w))],cwd=w);assert hashlib.sha256(blob).hexdigest()==h,(name,'Git object missing/different')
m=json.loads((r/'evidence/MUTATIONS.json').read_text());assert len(m)==2 and all(x['rc']==1 for x in m)
print(json.dumps(dict(result='PASS',source=src,tip=git('rev-parse','HEAD'),tree=git('rev-parse','HEAD^{tree}'),browser_suites=92,pg_counts=pg['counts'],raw_logs=len(json.loads((r/'RAW-INDEX.json').read_text())),source_tail_docs_only=True),indent=2))
