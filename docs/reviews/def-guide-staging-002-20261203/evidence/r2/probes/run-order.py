import os, sys, subprocess, tempfile, time, json, datetime
from pathlib import Path
out = Path('/tmp/qwen-dg002-r2/order-hooked'); out.mkdir(parents=True, exist_ok=True)
PY = '/tmp/qwen-defguide-venv/bin/python'
aff = sorted(os.sched_getaffinity(0)); cpu = aff[-1]; cpu2 = aff[-2]
baseenv = {'PATH': '/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin', 'LANG': 'C.UTF-8', 'TZ': 'UTC'}
periodic = "import os,time;os.sched_setaffinity(0,{" + str(cpu) + "});x=1\nwhile True:\n end=time.monotonic()+.005\n while time.monotonic()<end:x=(x*1664525+1013904223)&0xffffffff\n time.sleep(.001)"
spinner = "import os;os.sched_setaffinity(0,{" + str(cpu2) + "});x=1\nwhile True:x=(x*1664525+1013904223)&0xffffffff"
workers = []
meta = dict(cpu=cpu, second_core=cpu2, rows=[])
try:
    for i in range(24): workers.append(subprocess.Popen([PY,'-c',periodic],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,start_new_session=True))
    for i in range(40): workers.append(subprocess.Popen([PY,'-c',spinner],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,start_new_session=True))
    time.sleep(.3)
    for i in range(5):
        d = out/str(i+1); d.mkdir(exist_ok=True)
        home = tempfile.mkdtemp(prefix='dg2o.')
        env = dict(baseenv, HOME=home, TMPDIR=home, WP_DB_PATH=home+'/db', WP_ADDR='127.0.0.1:0', WP_INTERNAL_ADDR='127.0.0.1:0', PYTHONPYCACHEPREFIX='/tmp/qwen-dg002-r2/pycache', SH_DRIVER='codex')
        cmd = [PY, '/tmp/qwen-dg002-r2/guide002-case-v4.py', '/home/is3/dw-defguide002', 'fixed', str(cpu)]
        with (d/'raw.log').open('w') as f:
            r = subprocess.run(cmd, env=env, cwd='/home/is3/dw-defguide002', stdout=f, stderr=subprocess.STDOUT, timeout=20)
        raw = (d/'raw.log').read_text()
        row = dict(round=i+1, rc=r.returncode, order_observed='"before_deliver_return": true' in raw)
        meta['rows'].append(row); (d/'RUN.json').write_text(json.dumps(row)+'\n'); print(json.dumps(row), flush=True)
finally:
    for p in workers: p.terminate()
    for p in workers:
        try: p.wait(timeout=3)
        except subprocess.TimeoutExpired: p.kill(); p.wait()
    meta['all_own_load_children_stopped'] = all(p.poll() is not None for p in workers)
    (out/'ORDER-MATRIX.json').write_text(json.dumps(meta, indent=2)+'\n')
    print('ORDER_DONE', flush=True)
