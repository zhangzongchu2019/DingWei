"""核作者证据完整性及保护判据；不替代独立复核。"""
from pathlib import Path
import hashlib,json,subprocess,re
p=Path(__file__).resolve().parent;root=p.parents[2]
def git(*args):return subprocess.check_output(['git',*args],cwd=root)
for line in (p/'SHA256SUMS').read_text().splitlines():
 h,n=line.split('  ',1);assert hashlib.sha256((p/n).read_bytes()).hexdigest()==h,n
for line in (p/'DRAFT-SHA256SUMS').read_text().splitlines():
 h,n=line.split('  ',1);assert hashlib.sha256((root/n).read_bytes()).hexdigest()==h,n
new=(root/'view-service/renderer-canary-sse.html').read_bytes()
assert new==git('show','965fdd5d9:view-service/renderer-canary-sse.html'),'final product bytes changed after tested source'
assert hashlib.sha256(new).hexdigest()=='b180987efb7cb1d3ec747b372ff6f374e724950c335033b77949b9c4361e6e58'
base=git('show','81b52f2f:tools/run-browser-regressions.py').decode();runner=(root/'tools/run-browser-regressions.py').read_text();line='    ("renderer_composer_bottom", "node", ROOT / "view-service/renderer-composer-bottom-regression.js"),\n'
line2='    ("renderer_initial_history", "node", ROOT / "view-service/renderer-initial-history-regression.js"),\n'
line3='    ("renderer_history_gap", "node", ROOT / "view-service/renderer-history-gap-regression.js"),\n'
assert runner.replace(line,'').replace(line2,'').replace(line3,'')==base,'existing suites/runner behavior must be unchanged'
assert git('diff','81b52f2f','--','view-service/console-mobile-regression.js')==b''
old_r15=git('show','81b52f2f:view-service/r15-session-history-browser-regression.js').decode();new_r15=(root/'view-service/r15-session-history-browser-regression.js').read_text()
changed_assert="assert.deepStrictEqual(seenCursors.slice(startRequests),['latest','101'],'short-page paging must use one exclusive cursor request');"
for a in old_r15.splitlines():
 if 'assert.'in a and changed_assert not in a:assert a in new_r15,a
assert "['latest','501','401','301','201','101']" in new_r15
for name in ['renderer-timeline-order-regression.js','renderer-epoch-order-regression.js']:
 old=git('show','81b52f2f:view-service/'+name).decode();current=(root/'view-service'/name).read_text()
 for line in old.splitlines():
  if 'assert.'in line:assert line.strip() in current,line
 assert 'keepManualHistoryScenario' in current
cohorts=json.loads((p/'evidence/SOURCE-COHORTS.json').read_text())
assert set(git('diff','--name-only',cohorts['go_helper_source'],cohorts['browser_source']).decode().splitlines())=={'view-service/renderer-timeline-order-regression.js','view-service/renderer-epoch-order-regression.js'}
for f in git('diff','--name-only','81b52f2f','HEAD').decode().splitlines():
 assert f in ['view-service/renderer-canary-sse.html','view-service/renderer-composer-bottom-regression.js','view-service/renderer-initial-history-regression.js','view-service/renderer-history-gap-regression.js','view-service/renderer-timeline-order-regression.js','view-service/renderer-epoch-order-regression.js','view-service/r15-session-history-browser-regression.js','tools/run-browser-regressions.py'] or f.startswith(('docs/reviews/r64a-composer-float-20261124/','openspec/changes/composer-bottom-fix/')),f
for engine in ['chromium','webkit']:
 for kind,expected in [('r63',0),('before',3),('after',0),('mutant',3),('bootstrap-mutant',12)]:
  d=json.loads((p/f'evidence/final-layout/{engine}-{kind}/RESULT.json').read_text());assert len(d['rows'])==12 and d['failed']==expected,(engine,kind)
  bad=[r for r in d['rows'] if not r['pass']]
  if kind in ['before','mutant']:
   assert {r['name'] for r in bad}=={f'{w}-short-embedded'for w in [1280,1440,393]}
   assert all('composer input bottom must meet viewport' in r['error'] for r in bad)
  if kind=='bootstrap-mutant':assert all('initial history MUST load actively' in r['error'] for r in bad)
  if kind in ['after','r63']:
   assert all(abs(r['inputBottomGapExcludingPadding'])<=2 for r in d['rows'])
   for r in d['rows']:
    n=r['historyNetwork'];assert n[0]['status']==200 and 'before='not in n[0]['url']
    assert len(n)==1,'layout isolates initial page; sparse fill/paging is tested separately'
history_jobs=json.loads((p/'evidence/final-history/SUMMARY.json').read_text());assert len(history_jobs)==26
for job in history_jobs:
 assert job['rc']==job['expected'] and job.get('business_red') is not False,job['name']
for engine in ['chromium','webkit']:
 d=json.loads((p/f'evidence/final-history/{engine}-positive/RESULT.json').read_text());assert len(d['results'])==7 and all(r['pass'] for r in d['results'])
gaps=json.loads((p/'evidence/final-gaps/SUMMARY.json').read_text());assert len(gaps)==8
for job in gaps:assert job['rc']==job['expected'] and job.get('business_red') is not False
for engine in ['chromium','webkit']:
 for kind,counts in [('r63',[1,100,5,2]),('before',[1,100,5,2]),('after',[1,1,1,2])]:
  d=json.loads((p/f'evidence/final-gaps/{engine}-{kind}/RESULT.json').read_text());assert [len(r['notices']) for r in d['rows']]==counts and all(r['pass'] for r in d['rows'])
for r in json.loads((p/'evidence/PNG-SHA256-DIMENSIONS.json').read_text()):
 b=(p/'evidence'/r['file']).read_bytes();assert b[:8]==b'\x89PNG\r\n\x1a\n';w,h=int.from_bytes(b[16:20],'big'),int.from_bytes(b[20:24],'big');assert w>=64 and h>=64 and (w,h)==(r['width'],r['height']);assert hashlib.sha256(b).hexdigest()==r['sha256']
g=json.loads((p/'evidence/GATES.json').read_text());assert g['helper'][0]['rc']==0 and all(r['rc']==0 for r in g['go']) and g['browser_final'][0]['rc']==0 and all(r['rc']==0 for r in g['webkit']) and g['openspec']['rc']==0
receipt=(p/'evidence/browser.receipt').read_text();rcs=re.findall(r'^suite\.(.+)\.rc=(\d+)$',receipt,re.M);assert len(rcs)==62 and all(rc=='0' for _,rc in rcs) and 'aggregate_rc=0'in receipt
assert 'commit_sha='+cohorts['browser_source'] in receipt
source=json.loads((p/'evidence/SOURCE.json').read_text())
for r in source.values():assert git('rev-parse',r['commit']+'^{tree}').decode().strip()==r['tree']
print('VERIFY_OK single_product_file=1 browser_suites=62 positive_cases_per_engine=12 grid_negative=3 bootstrap_negative=12 png_dimensions_sha=OK independent_review=pending')
