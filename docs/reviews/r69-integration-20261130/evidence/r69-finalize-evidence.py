import json, hashlib, gzip, os, subprocess, sys
EV='/home/is3/dw-r69-integration/docs/reviews/r69-integration-20261130/evidence'
def sha(p):
    h=hashlib.sha256()
    with open(p,'rb') as f:
        for chunk in iter(lambda: f.read(1<<20), b''): h.update(chunk)
    return h.hexdigest()
def runjson(d, label, cmd):
    p=os.path.join(EV,d)
    src=open(os.path.join(p,'source.txt')).read().strip()
    rc=open(os.path.join(p,'rc.txt')).read().strip().split('=')[1]
    meta={
      'command':cmd,'label':label,'uid':os.getuid(),'source':src,
      'start':open(os.path.join(p,'start.txt')).read().strip(),
      'end':open(os.path.join(p,'end.txt')).read().strip(),
      'rc':int(rc),
      'short_tmpdir':open(os.path.join(p,'tmpdir.txt')).read().strip().split('=',1)[1],
      'status_before':open(os.path.join(p,'status_before.txt')).read(),
      'status_after':open(os.path.join(p,'status_after.txt')).read(),
      'dirty':bool(open(os.path.join(p,'status_before.txt')).read().strip()),
      'environment':'env -i allowlist; PATH venv-first (qwen-staleack-venv py3.12.3, websockets 15.0.1); HOME=/tmp/r69-go-home (symlinked .cache/.embedded-postgres-go); GOMODCACHE/GOCACHE shared local; GOPROXY=goproxy.cn; DW_DESKTOP_INTEGRATION_PYTHON=venv python; PG strict=1 skip_ok=0; short TMPDIR; no inherited SH/DINGWEI or production credentials',
    }
    json.dump(meta,open(os.path.join(p,'RUN.json'),'w'),indent=1,ensure_ascii=False)
cmd=['go','test','-json','-count=1','-p','1','-timeout=120m','./internal/identity/...','./internal/extseat/...','./internal/m8','./cmd/workpulse','./internal/version']
for d,label in [('go-intermediate','go-pg-strict-integration-attempt2'),('go-main','go-pg-strict-main-attempt2')]:
    runjson(d,label,cmd)
print('RUN_JSON_OK')
