from pathlib import Path
import ast,json,re
E=Path(__file__).resolve().parent
R=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204')
receipt=json.loads((E/'canonical-source.RUN.json').read_text());log=(E/'canonical-source.log').read_text()
assert receipt['SOURCE']=='d1b45325ced511132447e5c83dff33cf4fad7e79' and receipt['rc']==0,receipt
profiles=[json.loads(s) for s in re.findall(r'^HELPER_GATE_RESULT (.+)$',log,re.M)]
assert len(profiles)==2 and {p['profile'] for p in profiles}=={'claude','codex'}
assert all(p['actual']==p['expected']==1581 and p['groups']==[1569,12] and p['rc']==0 and p['files']==115 for p in profiles)
assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in log
nodes=ast.parse((R/'tools/sessionhelper/tests/test_lite_terminal.py').read_text())
names=[f.name for c in nodes.body if isinstance(c,ast.ClassDef) for f in c.body if isinstance(f,ast.FunctionDef) and f.name.startswith('test_')]
assert len(names)==41
for name in names:assert len(re.findall(r'^'+re.escape(name)+r' \(test_lite_terminal\.',log,re.M))==2,name
mutants=json.loads((E/'MUTANTS-NOPYC.json').read_text());assert len(mutants)==9 and all(m['rc']==1 and m['business_red'] for m in mutants)
assert json.loads((E/'restored-all-nopyc-source.RUN.json').read_text())['rc']==0
assert json.loads((E/'portable-repro.RUN.json').read_text())['rc']==0
summary={'SOURCE':receipt['SOURCE'],'canonical_rc':0,'start':receipt['start'],'end':receipt['end'],'profiles':profiles,'kernel_named_tests':names,'kernel_executions':82,'mutants':mutants,'restored_pass':43,'portable_repro_rc':0,'scope':'passive input kernel only; actual C1/View wiring, realCLI/WAN/firstinject blocked'}
(E/'SUMMARY.json').write_text(json.dumps(summary,indent=2)+'\n');print(json.dumps({'canonical_rc':0,'profiles':profiles,'named_mutants':9,'restored':43,'kernel_executions':82}))
