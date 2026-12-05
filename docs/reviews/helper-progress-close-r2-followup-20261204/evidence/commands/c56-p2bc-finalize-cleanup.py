from pathlib import Path
import subprocess,json,time,datetime,shutil,hashlib,re
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204');R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203');D=R/'docs/reviews/helper-progress-close-r2-followup-20261204'
while not(E/'occupancy-after-final-cleanup.RUN.json').exists():time.sleep(5)
cleanup=json.loads((E/'scratch-cleanup-followup.json').read_text());assert cleanup['all_paths_absent']
assert subprocess.check_output(['git','status','--porcelain'],cwd=R)==b''
def wide(name):
 rows={}
 for line in(E/name).read_text().splitlines():
  m=re.fullmatch(r'(\d+)\s+(/.*)',line)
  if m:rows[m[2]]=int(m[1])
 assert set(rows)=={'/tmp','/data/ai-dev-data','/home/dev'},rows
 return rows
before=wide('occupancy-before-final-cleanup.txt');after=wide('occupancy-after-final-cleanup.txt');b=sum(before.values());a=sum(after.values())
summary={'before_bytes':before,'after_bytes':after,'before_total':b,'after_total':a,'scope':'container-visible /tmp + /data/ai-dev-data + /home/dev; not exclusive seat allocation, non-atomic du','owned_deleted_allocated_before':2533199872,'after_du':json.loads((E/'occupancy-after-final-cleanup.RUN.json').read_text())}
(E/'occupancy-comparison.json').write_text(json.dumps(summary,indent=2)+'\n')
p=D/'REPORT.md';s=p.read_text();s+='\n## 清理尾记录（产品SOURCE仍为cb36）\n\n首份证据`'+cleanup['first_pushed_tip']+'`推送并于09:31:57Z核ls-remote精确一致后，09:31:57Z–09:31:58Z已删除本件`/tmp/cb3pg`、`/tmp/cb3pgr`、`/data/ai-dev-data/c56bc3`及`/tmp/wt-c56-p2bc-baseline-1d-20261204`，四路径均不存在。37份ignored文件逐个确认为本次Python字节码后清除，基线status及实时远端..HEAD均空；删除前确认无本件活跃运行进程。root只用于删本件apt缓存子目录；已安装宿主库保留，未清共享缓存或触及原源码/证据、冻结件、他席件。\n\n本席容器可见占用读数：**'+f'{b/1e9:.3f}GB → {a/1e9:.3f}GB'+'**。统计不是本席独占配额、不是原子快照，不能将期间所有变化归因本席；本件已删范围的分项allocated合计约2.533GB另存cleanup-plan。后读数原文：\n\n```text\n'+(E/'occupancy-after-final-cleanup.txt').read_text()+'```\n\n清理后df：/tmp所在文件系统294216421376、/data/ai-dev-data所在文件系统233286184960字节可用，均高于150GB/200GB阈值。清理及SSH失败/成功原文、精确首次远端证明均随尾证据保存；首两次失败未触发删除，第三次推送与核远端成功才清理。当前结论仍为build0、96套browser rc2/95绿，指定五格全0；没有用清理尾提交改写测试结果。\n\nVERIFY需本仓库固定SOURCE、main1d、上游r71 3b及复核174对象，可按本文仓库/ref坐标通过Git独立获取。\n';p.write_text(s)
p=R/'openspec/changes/p2bc-pwa-toolbar-fix/tasks.md';s=p.read_text().replace('- [ ] T-05','- [x] T-05');s+='\n'+datetime.datetime.now(datetime.timezone.utc).isoformat()+' coder56solzzc：首份证据推送并ls-remote核6c41552d后已仅清四个本件路径，约2.533GB；占用前后原文与非独占口径附报告。两项PWA宿主缺库按原文保留NOT_RUN，补库后标准WebKit均0；三项本件UI回归修复且全量中均0。额外过期时序观察及projection-null诊断未关闭，整门仍rc2/95绿，不自验PASS。下一步：提交清理尾证据并核远端，交组长/k31增量复审。\n';p.write_text(s)
V=E/'validation-home';assert not V.exists();(V/'home').mkdir(parents=True,mode=0o700)
env={k:v.replace('/data/ai-dev-data/c56bc3',str(V))for k,v in json.loads((E/'env.json').read_text()).items()};env.update({'HOME':str(V/'home'),'TMPDIR':'/tmp'})
cmd=['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec','validate','--all','--strict','--no-interactive'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
try:
 with(E/'strict-cleanup-tail.log').open('w')as f:rc=subprocess.call(cmd,cwd=R,env=env,stdout=f,stderr=subprocess.STDOUT)
finally:shutil.rmtree(V)
(E/'strict-cleanup-tail.RUN.json').write_text(json.dumps({'cmd':cmd,'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'scope':'cleanup report/task documentation, unchanged cb36 product; temporary validator HOME removed'},indent=2)+'\n');assert rc==0
for path in cleanup['deleted']:assert not Path(path).exists()and not Path(path).is_symlink()
shutil.copyfile('/tmp/c56-p2bc-cleanup-after-push.py',E/'commands/c56-p2bc-cleanup-after-push.py')
shutil.copyfile('/tmp/c56-p2bc-finalize-cleanup.py',E/'commands/c56-p2bc-finalize-cleanup.py')
subprocess.check_call(['python3','/tmp/c56-p2bc-package-evidence.py'])
subprocess.check_call(['python3',str(D/'VERIFY.py')]);subprocess.check_call(['git','diff','--check'],cwd=R)
(D/'SHA256SUMS').write_text(''.join(hashlib.sha256(p.read_bytes()).hexdigest()+'  '+str(p.relative_to(D))+'\n'for p in sorted(D.rglob('*'))if p.is_file()and p.name!='SHA256SUMS'))
subprocess.check_call(['git','add','--',str(D.relative_to(R)),'openspec/changes/p2bc-pwa-toolbar-fix/tasks.md'],cwd=R)
subprocess.check_call(['git','-c','user.name=coder56solzzc','-c','user.email=coder56solzzc@dingwei.local','commit','-m','docs(p2bc): record verified scratch cleanup and occupancy'],cwd=R,stdout=subprocess.DEVNULL)
tip=subprocess.check_output(['git','rev-parse','HEAD'],cwd=R,text=True).strip();branch='refs/heads/coder56solzzc/delivery-backlog-p2bc-20261203';ssh='core.sshCommand=ssh -o BatchMode=yes -o ConnectTimeout=15 -o ConnectionAttempts=1 -o ControlMaster=no -o Compression=yes -o IPQoS=none -o ServerAliveInterval=15 -o ServerAliveCountMax=8'
print('FINAL_TIP_LOCAL',tip,flush=True)
cmd=['timeout','180s','git','-c',ssh,'push','origin','HEAD:'+branch];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
with(E/'final-evidence-push.log').open('w')as f:rc=subprocess.call(cmd,cwd=R,stdout=f,stderr=subprocess.STDOUT)
(E/'final-evidence-push.RUN.json').write_text(json.dumps({'cmd':cmd,'rc':rc,'tip':tip,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()},indent=2)+'\n')
q=subprocess.run(['timeout','40s','git','-c',ssh,'ls-remote','--heads','origin',branch],cwd=R,stdout=subprocess.PIPE,stderr=subprocess.PIPE);assert rc==0 and q.returncode==0 and q.stdout.decode().split()[0]==tip
j={'tip':tip,'tree':subprocess.check_output(['git','rev-parse','HEAD^{tree}'],cwd=R,text=True).strip(),'source':'cb36fa3d89ab70fa9f92674e371dcb1e6da17a72','verified_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'push_rc':rc,'ls_remote_rc':q.returncode,'ls_remote':q.stdout.decode(),'status':subprocess.check_output(['git','status','--porcelain'],cwd=R,text=True).strip(),'before_total':b,'after_total':a,'suite_count':96,'browser_rc':2,'build_rc':0};assert j['status']=='';(E/'FINAL_REMOTE_PROOF.json').write_text(json.dumps(j,indent=2)+'\n');print(json.dumps(j,indent=2),flush=True)
