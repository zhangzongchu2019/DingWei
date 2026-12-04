from pathlib import Path
import os,json,signal,time,datetime
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');roots=[Path('/data/ai-dev-data/c56-lite-l03-scratch'),Path('/tmp/c56l03')]
assert len(list(E.glob('race-shard-*.RUN.json')))==16 and(E/'race-main-m8-shard3.RUN.json').exists()
def under(p):return any(p==r or r in p.parents for r in roots)
rows=[]
for p in Path('/proc').iterdir():
 if not p.name.isdigit():continue
 try:
  status=dict(x.split(':',1)for x in(p/'status').read_text().splitlines()if':'in x)
  args=[os.fsdecode(x)for x in(p/'cmdline').read_bytes().split(b'\0')if x]
  if not args or Path(args[0]).name!='postgres'or'-D'not in args:continue
  data=Path(args[args.index('-D')+1]).resolve(strict=True)
  if not under(data):continue
  assert int(status['Uid'].split()[0])==os.getuid()and int(status['PPid'].strip())==1,(p.name,'not orphan owned pg')
  start=(p/'stat').read_text().split()[21];cwd=(p/'cwd').resolve(strict=True);assert under(cwd)
  # Recheck process identity immediately before TERM; never use stale PID alone.
  assert(p/'stat').read_text().split()[21]==start
  os.kill(int(p.name),signal.SIGTERM)
  rows.append({'pid':int(p.name),'data_dir':str(data),'cwd':str(cwd),'owner_uid':os.getuid(),'ppid':1,'signal':'TERM','start_ticks':start})
 except(FileNotFoundError,ProcessLookupError,PermissionError):continue
end=time.monotonic()+15
while time.monotonic()<end:
 alive=[]
 for r in rows:
  p=Path('/proc')/str(r['pid'])
  try:
   status=(p/'stat').read_text().split()
   if status[21]==r['start_ticks']and status[2]!='Z':alive.append(r['pid'])
  except FileNotFoundError:pass
 if not alive:break
 time.sleep(.2)
assert not alive,alive
(E/'owned-orphan-pg-stop.json').write_text(json.dumps({'time':datetime.datetime.now(datetime.timezone.utc).isoformat(),'method':'only uid-owned PPID1 postgres -D under task S/T after all gates; soft TERM; no shared server touched','stopped':rows,'remaining':alive},indent=2)+'\n');print(json.dumps({'stopped_count':len(rows),'remaining':alive}))
