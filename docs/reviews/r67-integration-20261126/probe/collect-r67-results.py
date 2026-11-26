from pathlib import Path
import json,re,collections
p=Path('/tmp/r67-integration-gates')
# Run only after final Go and browser wrappers return; avoids partial counts.
for name in ['build-official','go-full','browser-all','view-unit-final','openspec-final','check-coords-final','package']:
    m=json.loads((p/(name+'.json')).read_text());assert m['rc']==0,(name,m['rc'])
go=[];outputs=collections.defaultdict(list)
for line in (p/'go-full.log').read_text().splitlines():
    try:x=json.loads(line)
    except ValueError:continue
    if x.get('Test'):
        if x['Action']=='output':outputs[(x['Package'],x['Test'])].append(x['Output'])
        if x['Action'] in ('pass','fail','skip'):go.append(x)
counts=dict(collections.Counter(x['Action'] for x in go));counts={k:counts.get(k,0) for k in ['pass','fail','skip']}
packages={}
for package in sorted({x['Package'] for x in go}):
    rows=[x for x in go if x['Package']==package];n=collections.Counter(x['Action'] for x in rows);packages[package]={k:n.get(k,0) for k in ['pass','fail','skip']};packages[package]['top_level_pass']=sum(x['Action']=='pass' and '/' not in x['Test'] for x in rows)
(p/'GO-COUNTS.json').write_text(json.dumps({**counts,'packages':packages,'counting':'Go test JSON terminal events with Test, includes subtests'},indent=2)+'\n')
skips=[{'package':x['Package'],'test':x['Test'],'reason_output':''.join(outputs[(x['Package'],x['Test'])])} for x in go if x['Action']=='skip']
(p/'SKIPS.json').write_text(json.dumps({'go':skips,'not_run':[{'name':'macOS15.7.7 Safari26.5.2 field verification','reason':'no approved real-device window; Linux WebKit26.6 does not substitute'},{'name':'actual production nginx fault isolation and switch/rollback','reason':'no production operations authorization'}]},ensure_ascii=False,indent=2)+'\n')
profiles=[]
for line in (p/'build-official.log').read_text().splitlines():
    if line.startswith('HELPER_GATE_RESULT '):profiles.append(json.loads(line.split(' ',1)[1]))
assert len(profiles)==2 and all(x['actual']==x['expected']==1368 and x['rc']==0 for x in profiles)
text=(p/'browser-all.log').read_text();suite=None;idle=[];summaries=[];known=[]
for line in text.splitlines():
    if line.startswith('=== browser suite:'):suite=line.split(':',1)[1].strip(' =')
    if (suite or '').startswith('renderer_idle_stream') and line.startswith(('PASS natural-idle ','PASS half-open ')):
        event=json.loads(line.split(' ',2)[2]);idle.append({'suite':suite,'case':event['name'],'elapsed_ms':event['elapsed_ms'],'wire':event['wire'],'post_count':event['posts'],'event_requests':len(event['requests']),'after':[x.get('after') for x in event['requests']],'h2_request_count':len(event['h2_requests'])})
    if line.startswith('{"engine"'):
        try:v=json.loads(line)
        except ValueError:continue
        if 'renderer_idle_stream' in (suite or ''):summaries.append({'suite':suite,**v})
    if '[KNOWN-DEFECT' in line or 'KNOWN-DEFECT T-' in line:known.append(line)
assert len(summaries)==4 and all(x['passed']==11 and x['failed']==0 and x['quick'] is False for x in summaries),summaries
assert len(idle)==8 and all(x['elapsed_ms']>=180000 for x in idle if x['case']=='natural-idle'),idle
(p/'IDLE-WALL-READINGS.json').write_text(json.dumps({'summaries':summaries,'cases':idle},indent=2)+'\n')
(p/'BROWSER-KNOWN-NOTES.json').write_text(json.dumps(known,ensure_ascii=False,indent=2)+'\n')
receipt=(p/'browser-full.receipt.txt').read_text();assert 'aggregate_rc=0' in receipt;passed=re.findall(r'^suite\.(.*?)\.rc=0$',receipt,re.M)
strict=(p/'openspec-final.log').read_text();m=re.search(r'Totals: (\d+) passed, (\d+) failed',strict);assert m
coords=(p/'check-coords-final.log').read_text();c=re.search(r'SUMMARY checked=(\d+) missing=(\d+)',coords);assert c
view=(p/'view-unit-final.log').read_text();v=re.search(r'Ran (\d+) tests',view);assert v and '\nOK' in view
result={'source':'147a1cfcde249bba2208d41a3f565f0ab95621ae','build_rc':0,'build_elapsed_s':json.loads((p/'build-official.json').read_text())['elapsed_s'],'canonical_profiles':profiles,'go':counts,'browser_suites':len(passed),'browser_rc':0,'idle_wall_legs':4,'view_unit':int(v[1]),'openspec_pass':int(m[1]),'openspec_fail':int(m[2]),'coords_checked':int(c[1]),'coords_missing':int(c[2]),'new_migrations':0}
(p/'GATES.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,ensure_ascii=False))
