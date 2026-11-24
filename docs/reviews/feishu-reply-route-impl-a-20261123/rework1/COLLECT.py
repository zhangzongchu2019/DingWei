#!/usr/bin/env python3
"""收集已完成的 REWORK-1 门；任何未结束或失败的最终门均拒绝记为通过。"""
import datetime, gzip, hashlib, json, os, pathlib, re, subprocess
HERE=pathlib.Path(__file__).resolve().parent
ROOT=HERE.parents[3]
RUN=pathlib.Path('/tmp/fr1-r1')
SOURCE='7f4b7966bae639f8803b12e5193242af5fd9128b'

def read(name):
    return json.loads((RUN/name).read_text())

def main():
    go=read('go.json');helper=read('helper-locked.json')
    assert go['source']==helper['source']==SOURCE and go['rc']==helper['rc']==0
    packages={};skips=[];outputs={}
    for line in (RUN/'go.log').read_text().splitlines():
        try:o=json.loads(line)
        except ValueError:continue
        key=(o['Package'],o.get('Test'));name=o['Package'].rsplit('/',1)[-1]
        p=packages.setdefault(name,dict(rc=None,passed=0,skipped=0,failed=[]))
        if o['Action']=='output':outputs.setdefault(key,[]).append(o.get('Output','').strip())
        if o.get('Test'):
            if o['Action']=='pass':p['passed']+=1
            if o['Action']=='fail':p['failed'].append(o['Test'])
            if o['Action']=='skip':
                p['skipped']+=1
                skips.append(dict(package=name,test=o['Test'],reason=[x for x in outputs.get(key,[]) if x and not x.startswith(('=== RUN','--- SKIP'))][-3:]))
        elif o['Action'] in ('pass','fail'):p['rc']=int(o['Action']=='fail')
    assert set(packages)=={'m8','store','feishu','feishureply'} and all(p['rc']==0 and not p['failed'] for p in packages.values())
    text=(RUN/'helper-locked.log').read_text()
    assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in text
    profiles=[json.loads(line.split('HELPER_GATE_RESULT ',1)[1]) for line in text.splitlines() if line.startswith('HELPER_GATE_RESULT ')]
    assert len(profiles)==2 and all(p['rc']==0 and p['actual']==p['expected']==1299 for p in profiles)
    q3=read('q3-repeat/Q3.json')
    assert [x['rc'] for x in q3]==[0,1,0] and len(q3[1]['red'])==2
    strict=(RUN/'openspec.log').read_text();m=re.search(r'Totals: (\d+) passed, (\d+) failed',strict);assert m and m[2]=='0'
    source=dict(source_commit=SOURCE,source_tree=subprocess.check_output(['git','rev-parse',SOURCE+'^{tree}'],cwd=ROOT,text=True).strip(),source_sha256={})
    original=json.loads((HERE.parent/'evidence/SOURCE.json').read_text())
    for path in original['source_sha256']:
        data=subprocess.check_output(['git','show',SOURCE+':'+path],cwd=ROOT)
        assert (ROOT/path).read_bytes()==data
        source['source_sha256'][path]=hashlib.sha256(data).hexdigest()
    (HERE/'SOURCE.json').write_text(json.dumps(source,indent=2)+'\n')
    go['packages']=packages;helper['profiles']=profiles
    gates=dict(source=SOURCE,utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),go=go,helper=helper,q3=q3,openspec=dict(passed=int(m[1]),failed=0),live='SKIP: unchanged; no real Feishu authorization')
    (HERE/'GATES.json').write_text(json.dumps(gates,ensure_ascii=False,indent=2)+'\n')
    (HERE/'SKIPS.json').write_text(json.dumps(skips,ensure_ascii=False,indent=2)+'\n')
    paths=[RUN/name for name in ('go.log','helper-locked.log','helper.log','openspec.log')]+list((RUN/'q3-repeat').glob('*.log.gz'))
    for path in paths:
        data=path.read_bytes()
        plain=gzip.decompress(data) if path.suffix=='.gz' else data
        for key,value in os.environ.items():
            if re.search('(SECRET|PASSWORD|TOKEN|API_KEY)',key) and len(value)>=12:
                assert value.encode() not in plain,'redact before collection: '+path.name
        if path.suffix=='.gz':(HERE/path.name).write_bytes(data)
        else:
            with gzip.GzipFile(filename=str(HERE/(path.name+'.gz')),mode='wb',mtime=0) as f:f.write(data)
    (HERE/'Q3.json').write_text(json.dumps(q3,ensure_ascii=False,indent=2)+'\n')
    print('COLLECT_REWORK1_OK',json.dumps(packages))

if __name__=='__main__':main()
