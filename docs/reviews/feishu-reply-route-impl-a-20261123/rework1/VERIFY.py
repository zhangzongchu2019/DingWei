#!/usr/bin/env python3
"""核 REWORK-1 源码与门证据；不替代 qwen 独立复跑。"""
import hashlib,json,pathlib,subprocess,sys
HERE=pathlib.Path(__file__).resolve().parent
ROOT=HERE.parents[3]
source=json.loads((HERE/'SOURCE.json').read_text())
for path,want in source['source_sha256'].items():
    assert hashlib.sha256((ROOT/path).read_bytes()).hexdigest()==want,'source drift: '+path
for line in (HERE.parent/'SHA256SUMS').read_text().splitlines():
    want,path=line.split('  ',1)
    assert hashlib.sha256((HERE.parent/path).read_bytes()).hexdigest()==want,'evidence drift: '+path
g=json.loads((HERE/'GATES.json').read_text());q=json.loads((HERE/'Q3.json').read_text())
assert source['source_commit']==g['source']==g['go']['source']==g['helper']['source']
assert g['go']['rc']==g['helper']['rc']==0 and g['openspec']['failed']==0
assert set(g['go']['packages'])=={'m8','store','feishu','feishureply'}
assert all(p['rc']==0 and not p['failed'] for p in g['go']['packages'].values())
assert [x['rc'] for x in q]==[0,1,0] and len(q[1]['red'])==2
assert all(x['source']==g['source'] for x in q)
assert all(x['rc']==0 and x['actual']==x['expected']==1299 for x in g['helper']['profiles'])
for row in q:assert hashlib.sha256((HERE/row['log']).read_bytes()).hexdigest()==row['sha256']
subprocess.run([sys.executable,str(HERE.parent/'SCOPE_VERIFY.py')],cwd=ROOT,check=True)
print('REWORK1_VERIFY_OK four_packages=0 helper=0 Q3=0,1,0 live=SKIP')
