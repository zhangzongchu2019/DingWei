#!/usr/bin/env python3
"""在隔离工作树撤去 Prepare 错误门，双负测必须红；随后恢复必须绿。"""
import argparse, datetime, gzip, hashlib, json, os, pathlib, subprocess, tempfile
HERE = pathlib.Path(__file__).resolve().parent
ROOT = HERE.parents[3]
SOURCE = '7f4b7966bae639f8803b12e5193242af5fd9128b'
NEEDLE = 'if err = h.prepareFeishuReply(ctx, env, &outMessage, to.OpenID); err != nil {'
WITHDRAWN = 'if err = h.prepareFeishuReply(ctx, env, &outMessage, to.OpenID); false {'
COMMAND = ['go', 'test', './internal/m8', '-run', '^TestFR1PrepareFailureNoOutboundEnqueue$', '-count=1', '-v']

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--out', type=pathlib.Path, required=True)
    args = parser.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)
    wt = pathlib.Path(tempfile.mkdtemp(prefix='f1q3-wt-', dir='/tmp'))
    wt.rmdir()
    subprocess.run(['git', 'worktree', 'add', '--detach', str(wt), SOURCE], cwd=ROOT, check=True)
    env = {k:v for k,v in os.environ.items() if not k.startswith(('SH_', 'DW_', 'DINGWEI_', 'DATAD_'))}
    env.update(HUB_TEST_PG_STRICT='1', TZ='UTC')
    # Preserve Go caches before isolating HOME; no credentials are copied.
    for name, option in [('GOCACHE', 'GOCACHE'), ('GOMODCACHE', 'GOMODCACHE'), ('GOPATH', 'GOPATH')]:
        env[name] = subprocess.check_output(['go', 'env', option], text=True).strip()
    target = wt/'internal/m8/hub.go'
    original = target.read_text()
    assert original.count(NEEDLE) == 1
    rows = []
    try:
        for case in ('restored-before', 'Q3-withdrawn', 'restored-after'):
            env['HOME'] = tempfile.mkdtemp(prefix='f1q3-h-', dir='/tmp')
            env['TMPDIR'] = tempfile.mkdtemp(prefix='f1q3-t-', dir='/tmp')
            target.write_text(original.replace(NEEDLE, WITHDRAWN) if case == 'Q3-withdrawn' else original)
            utc = datetime.datetime.now(datetime.timezone.utc).isoformat()
            try:
                r = subprocess.run(COMMAND, cwd=wt, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            finally:
                target.write_text(original)
            data = r.stdout.encode()
            path = args.out/(case+'.log.gz')
            with gzip.GzipFile(filename=str(path), mode='wb', mtime=0) as f:
                f.write(data)
            red = [line.strip() for line in r.stdout.splitlines() if 'FR1-R1 prepare error crossed outbound Enqueue:' in line]
            rows.append(dict(case=case, source=SOURCE, command=COMMAND, utc_start=utc, rc=r.returncode, red=red, log=path.name, sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
            print(json.dumps(rows[-1]), flush=True)
            if case == 'Q3-withdrawn':
                assert r.returncode != 0 and len(red) == 2 and '[build failed]' not in r.stdout, 'not two business reds'
            else:
                assert r.returncode == 0, 'healthy/restored test failed'
        (args.out/'Q3.json').write_text(json.dumps(rows, ensure_ascii=False, indent=2)+'\n')
    finally:
        target.write_text(original)
        # Retain isolated worktree and all logs for independent review.
        print('restored worktree: '+str(wt))

if __name__ == '__main__':
    main()
