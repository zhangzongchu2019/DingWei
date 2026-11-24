#!/usr/bin/env python3
"""Verify recorded artifacts, never substitute for independent review/live authorization."""
import hashlib,json,pathlib
HERE=pathlib.Path(__file__).resolve().parent;ROOT=HERE.parents[2]
for line in (HERE/'SHA256SUMS').read_text().splitlines():
 sha,path=line.split('  ',1);assert hashlib.sha256((HERE/path).read_bytes()).hexdigest()==sha,'evidence drift '+path
source=json.loads((HERE/'evidence/SOURCE.json').read_text())
for path,sha in source['source_sha256'].items():assert hashlib.sha256((ROOT/path).read_bytes()).hexdigest()==sha,'source drift '+path
g=json.loads((HERE/'evidence/GATES.json').read_text());assert source['source_commit']==g['source']==g['go']['source']==g['helper']['source']
assert g['helper']['rc']==g['browser']['rc']==g['openspec']['failed']==0
assert len(g['go']['packages'])==13
for name,p in g['go']['packages'].items():
 if name=='version':assert p['rc']==1 and p['failed']==['TestR60ReleasePins']
 else:assert p['rc']==0 and not p['failed'],name
m=json.loads((HERE/'evidence/MUTATIONS.json').read_text());assert len(m)==21 and all(x['effective'] and x['rc']!=0 and x['source']==g['source'] for x in m)
assert {x['requirement'] for x in m}=={'FR1-009','FR1-010'} and g['restored']['rc']==0
for row in m:assert hashlib.sha256((HERE/'evidence/mutations'/row['log']).read_bytes()).hexdigest()==row['sha256']
assert all(not x['removed_test_functions'] for x in json.loads((HERE/'evidence/TEST_CHANGE_AUDIT.json').read_text()))
print('VERIFY_OK B FR1-009/010 mutations21/21 restored0; version=KNOWN_BASELINE_RED live=SKIP')
