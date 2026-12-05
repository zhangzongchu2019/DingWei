from pathlib import Path
import ast,json,re
E=Path(__file__).resolve().parent
R=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204')
receipt=json.loads((E/'canonical-build-delivery-source.RUN.json').read_text())
log=(E/'canonical-build-delivery-source.log').read_text()
assert receipt['SOURCE']=='366910b3e16e3b881b8ed8c0a8171f2dc2d447df'
assert receipt['rc']==0,receipt
profiles=[json.loads(x) for x in re.findall(r'^HELPER_GATE_RESULT (.+)$',log,re.M)]
assert len(profiles)==2 and {p['profile']for p in profiles}=={'claude','codex'}
assert all(p['rc']==0 and p['actual']==p['expected']==1565 and p['files']==115 and p['groups']==[1553,12] for p in profiles),profiles
assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in log
nodes=ast.parse((R/'tools/sessionhelper/tests/test_lite_terminal.py').read_text())
names=[f.name for c in nodes.body if isinstance(c,ast.ClassDef) for f in c.body if isinstance(f,ast.FunctionDef) and f.name.startswith('test_')]
assert len(names)==25
for name in names:
 assert len(re.findall(r'^'+re.escape(name)+r' \(test_lite_terminal\.',log,re.M))==2,name
mutations=json.loads((E/'delivery-mutations.json').read_text());assert len(mutations)==7 and all(m['rc']==1 and m['business_red'] for m in mutations)
summary={'SOURCE':receipt['SOURCE'],'canonical_rc':receipt['rc'],'start':receipt['start'],'end':receipt['end'],'profiles':profiles,'new_kernel_tests':names,'new_kernel_executions':50,'named_business_mutants':mutations,'scope':'partial passive L05a only; raw hold timeout pending; no full C1 or real CLI acceptance'}
(E/'FINAL-SUMMARY.json').write_text(json.dumps(summary,indent=2)+'\n')
print(json.dumps({'rc':receipt['rc'],'profiles':profiles,'kernel_exec':50,'valid_mutants':len(mutations)}))
