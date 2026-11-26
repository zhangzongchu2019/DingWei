#!/usr/bin/env python3
"""Offline review artifact verification only; no Hub/helper/browser launch."""
from pathlib import Path
import hashlib,json,gzip,subprocess,re
HERE=Path(__file__).resolve().parent
SOURCE='147a1cfcde249bba2208d41a3f565f0ab95621ae'
BASE='bce1e1ee2eba1dfd9a003d5886ebab37a78f1956'
INPUT='a571e5c9df1ad4c1e71ff1fd9e23444fdbbcf99c'
def check(value,label):
    if not value:raise AssertionError(label)
def data(name):return json.loads((HERE/'evidence'/name).read_text())
manifest={}
for line in (HERE/'SHA256SUMS').read_text().splitlines():
    h,p=line.split('  ',1);manifest[p]=h
actual={str(p.relative_to(HERE)) for p in HERE.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
check(set(manifest)==actual,'complete evidence manifest')
for p,h in manifest.items():check(hashlib.sha256((HERE/p).read_bytes()).hexdigest()==h,p)
git=lambda *args:subprocess.check_output(['git',*args],cwd=HERE,text=True).strip()
check(git('rev-parse',SOURCE+'^{tree}')=='b3170ed68ddc3e60f1f0f8933f7fcbc02f220abc','source tree')
changes=git('diff','--name-only',SOURCE,'HEAD').splitlines()
check(all(x.startswith('docs/reviews/r67-integration-20261126/') or x in {'openspec/changes/view-idle-stream/tasks.md','openspec/changes/view-idle-stream/context.md'} for x in changes),'delivery is docs/openspec-only after source')
merge=git('rev-parse',SOURCE+'^');check(git('show','-s','--format=%P',merge).split()==[BASE,INPUT],'merge parents')
for label in ['build-official','go-full','browser-all','view-unit-final','openspec-final','check-coords-final','package','rolling-order']:
    m=data(label+'.json');check(m['head']==SOURCE and m['uid']==1001 and m['rc']==0,label)
    check(not m['dirty'],label+' clean source at start')
build=data('build-official.json');check(build['go_sha256']=='0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4','official Go hash')
check('/golang.org/toolchain@v0.0.1-go1.22.2.' in build['go_readlink'],'official Go origin')
check(build['env']['SOURCE_COMMIT']==SOURCE and build['env']['HUB_TEST_PG_STRICT']=='1' and build['env']['HUB_TEST_PG_SKIP_OK']=='0','build strict source env')
log=gzip.decompress((HERE/'evidence/build-official.log.gz').read_bytes()).decode()
check('BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in log,'complete canonical in official build')
counts=data('GO-COUNTS.json');check(counts['fail']==0 and counts['pass']>0,'all requested Go packages')
check(data('MIGRATIONS.json')['new_migrations']==0 and data('MIGRATIONS.json')['differences']==[],'zero SQL changes')
rows=data('ROLLING-ORDER.json')['rows'];check(len(rows)==4,'four rolling pairs')
for x in rows:
    bad=x['hub']=='r67' and x['view']=='r66'
    check(x['closed']==bad and x['business_forwarded']==(not bad) and x['actual_projection_calls']==1,'real cost-projection order result')
versions=data('VERSION-KNIVES.json');check([x['rc'] for x in versions]==[1,1,1,1,1,1,0],'six version negatives restore green')
art=json.loads((HERE/'ARTIFACTS.json').read_text());check(art['source']==SOURCE and not art['uploaded'] and not art['helper_installed'],'local artifact boundary')
check(set(art['artifacts'])=={'workpulse','fcs','file-service','nodeagent','helper-source'},'four binaries plus helper package')
for x in art['artifacts'].values():check(len(x['sha256'])==64 and x['bytes']>0,'artifact hash/size')
check(data('BINARY-VERIFY.json')['stdout'].strip()=='0.2.3.49 '+SOURCE,'binary self-reported version/source')
runtime=json.loads((HERE/'RUNTIME-FILES.json').read_text());check(runtime['view_restart_required'] and set(runtime['view_replace_files'])=={'view-service/view_service.py','view-service/renderer-canary-sse.html'},'View runtime replacement scope')
for x in runtime['entries']:
    check(hashlib.sha256(subprocess.check_output(['git','show',SOURCE+':'+x['path']],cwd=HERE)).hexdigest()==x['sha256'],'runtime '+x['path'])
receipt=(HERE/'evidence/browser-full.receipt.txt').read_text();check('aggregate_rc=0' in receipt,'full browser receipt')
passed=re.findall(r'^suite\.(.*?)\.rc=0$',receipt,re.M);check(len(passed)==74 and len(set(passed))==74,'all 74 registered suites')
wall=data('IDLE-WALL-READINGS.json');check(len(wall['summaries'])==4 and all(x['passed']==11 and x['failed']==0 and x['quick'] is False for x in wall['summaries']),'four real-clock idle legs')
print(f'VERIFY_OK files={len(manifest)} source={SOURCE}; local verification only')
