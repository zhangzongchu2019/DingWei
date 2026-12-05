from pathlib import Path
import subprocess,hashlib,json,datetime,os
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-system-dependency-audit-20261204');D=Path('/etc/apt');sources=[D/'sources.list',D/'sources.list.d/ubuntu.sources'];records=[]
for p in sources:
 raw=p.read_bytes();assert b'/data/ai-dev-data/c56bc3' not in raw
 # These particular public Ubuntu/Tencent source files must not contain credential-bearing URLs.
 import re
 assert not re.search(rb'https?://[^/\s]+@',raw)
 out=E/(p.name+'.system-original');out.write_bytes(raw);st=p.stat();records.append({'path':str(p),'sha256':hashlib.sha256(raw).hexdigest(),'bytes':len(raw),'mtime_utc':datetime.datetime.fromtimestamp(st.st_mtime,datetime.timezone.utc).isoformat(),'before_first_install':st.st_mtime<datetime.datetime(2026,12,4,9,15,26,tzinfo=datetime.timezone.utc).timestamp()})
configs=[D/'apt.conf']+list((D/'apt.conf.d').glob('*'))+list((D/'sources.list.d').glob('*'));checks=[]
for p in configs:
 if p.is_file():
  raw=p.read_bytes();st=p.stat();checks.append({'path':str(p),'sha256':hashlib.sha256(raw).hexdigest(),'mtime_utc':datetime.datetime.fromtimestamp(st.st_mtime,datetime.timezone.utc).isoformat(),'contains_task_source_path':b'/data/ai-dev-data/c56bc3' in raw,'modified_after_install_start':st.st_mtime>=datetime.datetime(2026,12,4,9,15,26,tzinfo=datetime.timezone.utc).timestamp()})
r=subprocess.run(['apt-config','dump'],capture_output=True,text=True);assert r.returncode==0
selected='\n'.join(l for l in r.stdout.splitlines() if l.startswith(('Dir::Etc ','Dir::Etc::','Dir::State::lists ','Dir::Cache::archives ')))+'\n';(E/'effective-apt-directory-config.original').write_text(selected)
(E/'source-cleanup-audit.json').write_text(json.dumps({'observed_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'system_sources':records,'noncredential_config_file_metadata':checks,'task_source_absent':not Path('/data/ai-dev-data/c56bc3/apt/ubuntu.list').exists(),'entire_original_scratch_absent':not Path('/data/ai-dev-data/c56bc3').exists(),'persistent_config_mentions_task_path':any(x['contains_task_source_path']for x in checks),'APT_CONFIG_is_set_in_current_process':bool(os.environ.get('APT_CONFIG')),'prior_cleanup_proof':'helper-progress-close-r2-followup-20261204/evidence/scratch-cleanup-followup.json','qualification':'No source-content snapshot was taken before installation; unchanged conclusion uses old mtimes, explicit transaction-local apt source flags, unchanged source configs and no task path in persistent config. This is not a cryptographic before/after byte comparison.'},indent=2))
visible={};denied=0
for p in Path('/proc').glob('[0-9]*'):
 try:n=os.readlink(p/'ns/mnt');visible[n]=visible.get(n,0)+1
 except FileNotFoundError:continue
 except PermissionError:denied+=1
(E/'visibility-local-evidence.json').write_text(json.dumps({'observed_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'all_visible_process_mount_namespace_counts':visible,'permission_denied':denied,'dpkg_root':'container / overlay, not the /data/ai-dev-data bind mount','same_container_effect':'all processes using this root filesystem can observe installed packages','different_rootfs_effect':'these writes do not modify host /var/lib/dpkg or separate container root filesystems; sharing /data alone does not share /usr or dpkg','peer_probe':'requested read-only comparison from togpt60lunazzc.zzc; no cross-seat identity inferred from local PID namespace'},indent=2))
print('source files old mtime',all(x['before_first_install']for x in records),'persistent task config',any(x['contains_task_source_path']for x in checks),'scratch absent',not Path('/data/ai-dev-data/c56bc3').exists())
