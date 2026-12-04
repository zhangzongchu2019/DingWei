import os, sys, subprocess, tempfile, time, json, hashlib, datetime
from pathlib import Path
out = Path('/tmp/qwen-dg002-r2/controlled'); out.mkdir(parents=True, exist_ok=True)
PY = '/tmp/qwen-defguide-venv/bin/python'
aff = sorted(os.sched_getaffinity(0)); cpu = aff[-1]; cpu2 = aff[-2]
roots = {'baseplain': '/tmp/qwen-dg002-base', 'fixedplain': '/home/is3/dw-defguide002',
         'Aplain': '/home/is3/dw-defguide002', 'Bplain': '/home/is3/dw-defguide002',
         'Cplain': '/home/is3/dw-defguide002'}
cases = {'baseplain': '/tmp/qwen-dg002-r2/guide002-case-v4.py', 'fixedplain': '/tmp/qwen-dg002-r2/guide002-case-v4.py',
         'Aplain': '/tmp/qwen-dg002-r2/guide002-case-v4.py', 'Bplain': '/tmp/qwen-dg002-r2/guide002-case-v4.py',
         'Cplain': '/tmp/qwen-dg002-r2/guide002-case-c.py'}
baseenv = {'PATH': '/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin', 'LANG': 'C.UTF-8', 'TZ': 'UTC'}
meta = dict(cpu=cpu, second_core=cpu2, workers=24, second_core_workers=40, uid=os.getuid(),
            start=datetime.datetime.now(datetime.timezone.utc).isoformat(),
            policy='only child test and self-created load PIDs pinned; no other process affinity/priority changed',
            load_pattern='24 periodic 5ms-compute/1ms-sleep on test CPU + 40 spinners on second CPU (coder56 controlled-final pattern)',
            rows=[])
workers = []
periodic = "import os,time;os.sched_setaffinity(0,{" + str(cpu) + "});x=1\nwhile True:\n end=time.monotonic()+.005\n while time.monotonic()<end:x=(x*1664525+1013904223)&0xffffffff\n time.sleep(.001)"
spinner = "import os;os.sched_setaffinity(0,{" + str(cpu2) + "});x=1\nwhile True:x=(x*1664525+1013904223)&0xffffffff"
try:
    for i in range(24):
        workers.append(subprocess.Popen([PY, '-c', periodic], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, start_new_session=True))
    for i in range(40):
        workers.append(subprocess.Popen([PY, '-c', spinner], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, start_new_session=True))
    meta['worker_pids'] = [p.pid for p in workers]
    time.sleep(.3)
    plan = [('baseplain', 60, 'stop_at_first_red'), ('fixedplain', 20, 'all_green'),
            ('Aplain', 40, 'stop_at_first_red'), ('Bplain', 5, 'stop_at_first_red'),
            ('Cplain', 40, 'stop_at_first_red')]
    for mode, count, policy in plan:
        greens = 0; round_no = 0; attempts = 0
        while greens < count if policy == 'all_green' else round_no < count:
            attempts += 1
            if policy == 'all_green' and attempts > count + 10:
                print('TOO_MANY_TIMEOUTS ' + mode, flush=True); break
            round_no += 1
            d = out / mode / str(round_no); d.mkdir(parents=True, exist_ok=True)
            home = tempfile.mkdtemp(prefix='dg2.')
            env = dict(baseenv, HOME=home, TMPDIR=home, WP_DB_PATH=home + '/db', WP_ADDR='127.0.0.1:0',
                       WP_INTERNAL_ADDR='127.0.0.1:0', PYTHONPYCACHEPREFIX=str(out / 'pycache'), SH_DRIVER='codex')
            cmd = [PY, cases[mode], roots[mode], mode, str(cpu)]
            start = time.time(); timeout = False
            try:
                with (d / 'raw.log').open('w') as f:
                    r = subprocess.run(cmd, env=env, cwd=roots[mode], stdout=f, stderr=subprocess.STDOUT, timeout=20)
                rc = r.returncode
            except subprocess.TimeoutExpired:
                rc = None; timeout = True
            raw = (d / 'raw.log').read_text()
            business_red = ('AssertionError' in raw and ('timed out waiting for adapter boundary' in raw or 'GUIDE_CONSUMED_AFTER_NATIVE_ADMISSION' in raw))
            row = dict(mode=mode, round=round_no, rc=rc, timeout=timeout, elapsed=time.time() - start,
                       loadavg=os.getloadavg(), business_red=business_red,
                       recovery_missing_kill='FakeProc' in raw and 'kill' in raw and 'quarantined' in raw,
                       command=cmd, input_blob_sha256=hashlib.sha256((Path(roots[mode]) / 'tools/sessionhelper/tests/test_guide_staging.py').read_bytes()).hexdigest())
            meta['rows'].append(row); (d / 'RUN.json').write_text(json.dumps(row, indent=2) + '\n')
            print(json.dumps(row), flush=True)
            if timeout:
                round_no -= 1  # timeout is not a round: retry without counting
                continue
            if policy == 'all_green':
                if business_red or rc != 0:
                    print('FIXEDPLAIN_NOT_GREEN stop', flush=True); break
                greens += 1
            elif business_red:
                break
        meta.setdefault('summary', {})[mode] = dict(rounds=round_no, greens=greens, policy=policy)
finally:
    for p in workers: p.terminate()
    for p in workers:
        try: p.wait(timeout=3)
        except subprocess.TimeoutExpired: p.kill(); p.wait()
    meta['end'] = datetime.datetime.now(datetime.timezone.utc).isoformat()
    meta['all_own_load_children_stopped'] = all(p.poll() is not None for p in workers)
    (out / 'LOAD-MATRIX.json').write_text(json.dumps(meta, indent=2) + '\n')
    print('MATRIX_DONE ' + json.dumps(meta.get('summary', {})), flush=True)
