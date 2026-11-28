import subprocess, os, tempfile, sys, time
W="/home/is3/dw-gcaa"; E="/tmp/gcaa-evidence"
PY="/tmp/qwen-fout-venv/bin/python3"
ROOT=W
def env_for(profile, tmp):
    env={k:v for k,v in os.environ.items()
         if not k.startswith(('SH_','DW_','DINGWEI_','DATAD_'))
         and k not in ('CODEX_HOME','CLAUDE_CONFIG_DIR','XDG_CONFIG_HOME','XDG_STATE_HOME','XDG_DATA_HOME','XDG_CACHE_HOME')}
    env.update(HOME=tmp, CODEX_HOME=tmp+'/codex', CLAUDE_CONFIG_DIR=tmp+'/claude',
               HELPER_TEST_DRIVER=profile, XDG_CONFIG_HOME=tmp+'/config', XDG_STATE_HOME=tmp+'/state',
               XDG_DATA_HOME=tmp+'/data', XDG_CACHE_HOME=tmp+'/cache',
               SH_DRIVER=profile, SH_PROVISION_NO_EXIT='1',
               SH_MCP_IPC_SOCK=tmp+'/ipc.sock', DINGWEI_MCP_IPC_SOCK=tmp+'/ipc.sock',
               PYTHONPATH=os.pathsep.join([ROOT+'/tools/sessionhelper',ROOT+'/tools/sessionhelper/tests',ROOT+'/view-service']),
               PATH="/tmp/qwen-fout-venv/bin:/usr/local/bin:/usr/bin:/bin", TMPDIR="/tmp", TZ="UTC", LANG="C.UTF-8")
    return env
CASES=[
 ("codex","test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two"),
 ("claude","test_update_release_core.GuardTests.test_actual_hung_candidate_deadline_is_independent"),
]
N=3
results=[]
for profile,name in CASES:
    for i in range(N):
        with tempfile.TemporaryDirectory(prefix='iso-',dir='/tmp') as tmp:
            env=env_for(profile,tmp)
            log=os.path.join(E,f"isolate-{profile}-{name.split('.')[0]}-{i+1}.log")
            t=time.time()
            with open(log,"w") as f:
                rc=subprocess.call([PY,"-m","unittest","-v",name],cwd=ROOT,env=env,stdout=f,stderr=subprocess.STDOUT)
            dt=time.time()-t
            results.append((profile,name,i+1,rc,round(dt,1)))
            print(f"{profile} {name.split('.')[0]} run{i+1} rc={rc} dt={dt:.1f}s",flush=True)
with open(os.path.join(E,"isolate-summary.txt"),"w") as f:
    for profile,name,i,rc,dt in results:
        f.write(f"{profile}\t{name}\trun{i}\trc={rc}\tdt={dt}s\n")
print("ISOLATE_DONE",flush=True)
