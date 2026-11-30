import json, sys, collections
def parse(path):
    res = {}
    pkg_res = {}
    for line in open(path):
        line = line.strip()
        if not line or not line.startswith('{'):
            continue
        try:
            ev = json.loads(line)
        except Exception:
            continue
        act = ev.get('Action'); pkg = ev.get('Package'); test = ev.get('Test')
        if act not in ('pass','fail','skip'):
            continue
        if test is None:
            pkg_res[pkg] = act
            continue
        key = pkg + '::' + test
        if act in ('pass','fail','skip'):
            res[key] = act
    return res, pkg_res
def counts(res):
    c = collections.Counter(res.values())
    top = collections.Counter(v for k,v in res.items() if '/' not in k.split('::',1)[1])
    return c, top
def skips(res):
    return sorted(k for k,v in res.items() if v=='skip')
if __name__ == '__main__':
    out = {}
    for label, path in [('integration', sys.argv[1]), ('main', sys.argv[2])]:
        res, pkg = parse(path)
        c, top = counts(res)
        out[label] = {'all': dict(c), 'top': dict(top), 'skips': skips(res),
                      'pkg_fail': sorted(p for p,a in pkg.items() if a=='fail')}
        print(label, 'all=', dict(c), 'top=', dict(top), 'pkg_fail=', out[label]['pkg_fail'])
    a = set(out['integration']['skips']); b = set(out['main']['skips'])
    print('SKIP_ONLY_INTEGRATION:', sorted(a-b))
    print('SKIP_ONLY_MAIN:', sorted(b-a))
    print('SKIP_DIFF_COUNT:', len(a-b)+len(b-a))
    json.dump(out, open(sys.argv[3],'w'), indent=1, ensure_ascii=False)
