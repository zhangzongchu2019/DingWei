from pathlib import Path
import subprocess,json,datetime,shutil
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l01-20261204');S=Path('/data/ai-dev-data/c56-lite-l01-scratch/mutations-source2');S.mkdir(exist_ok=True);env=json.loads((E/'env.json').read_text());rows=[]
files=['tools/sessionhelper/'+x for x in ['bootstrap.py','package_release.py','requirements-runtime.lock','install-lite.sh','sessionhelper/__init__.py','sessionhelper/default_rules.py','sessionhelper/lite_install.py','update_launcher/guard.py','update_launcher/launcher_main.py','update_launcher/mcp_forwarder.py','tests/_lite_test_fixture.py','tests/test_lite_install.py','tests/test_lite_package.py']]+['docs/lite/RELEASE-TRUST.md']
core='tools/sessionhelper/sessionhelper/lite_install.py';shell='tools/sessionhelper/install-lite.sh';pack='tools/sessionhelper/package_release.py'
cases=[('package-sha',[(core,'if digest(blob) != catalog["sha256"]:','if False:')],'test_lite_install.LiteInstallTests.test_outer_digest_gate_business','L01_BAD_PACKAGE_MUST_NOT_EXECUTE'),
 ('pinned-root',[(core,'key = owned_read(trust / "root.pub", 256, 0o444)','key = bootstrap_root')],'test_lite_install.LiteInstallTests.test_pinned_root_rejects_replacement_business','L01_PINNED_ROOT_MUST_NOT_CHANGE'),
 ('tofu-disclosure',[(core,'print(TOFU_NOTICE + "；" + HARDENING_NOTICE, file=sys.stderr)','print(HARDENING_NOTICE, file=sys.stderr)'),(shell,"printf '%s\\n' '首次安装信任下载源，若下载源已失陷则首次安装不设防' >&2",': # disclosure removed')],'test_lite_install.LiteInstallTests.test_entry_and_release_page_disclose_tofu_business','L01_BOTH_ENTRIES_MUST_DISCLOSE_TOFU'),
 ('hardened-digest',[(core,'if not SHA.fullmatch(expected_sha) or digest(raw) != expected_sha:','if False:')],'test_lite_install.LiteInstallTests.test_hardened_digest_mismatch_never_executes_business','L01_HARDENED_BAD_DIGEST_EXECUTIONS_ZERO'),
 ('unsafe-root',[(core,'if not stat.S_ISDIR(info.st_mode) or info.st_uid != os.getuid() or stat.S_IMODE(info.st_mode) != 0o700:','if False:')],'test_lite_install.LiteInstallTests.test_install_root_symlink_cannot_write_outside_business','L01_UNSAFE_ROOT_MUST_NOT_WRITE'),
 ('private-package-path',[(pack,"return any(re.fullmatch(r'(?:\\.ssh|\\.aws|\\.codex|\\.claude|trust|state|env|env\\.json|'","return False and any(re.fullmatch(r'(?:\\.ssh|\\.aws|\\.codex|\\.claude|trust|state|env|env\\.json|'")],'test_lite_package.LitePackageTests.test_private_path_never_enters_package_business','L01_PRIVATE_PATHS_MUST_NOT_ENTER_PACKAGE')]
for name,edits,test,oracle in cases:
 R=S/name;R.mkdir(exist_ok=False)
 for rel in files:
  p=R/rel;p.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(W/rel,p)
 for rel,old,new in edits:
  p=R/rel;s=p.read_text();assert s.count(old)==1,(name,rel,old);p.write_text(s.replace(old,new))
 ee=env.copy();ee['PYTHONPATH']=str(R/'tools/sessionhelper')+':'+str(R/'tools/sessionhelper/tests');cmd=['python3','-m','unittest','-v',test];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with (E/('mutant-source2-'+name+'.log')).open('w')as out:r=subprocess.run(cmd,cwd=R,env=ee,stdout=out,stderr=subprocess.STDOUT)
 log=(E/('mutant-source2-'+name+'.log')).read_text();assert r.returncode==1 and oracle in log and 'FAILED (failures=1)'in log,(name,r.returncode,log[-1600:])
 row={'name':name,'cmd':cmd,'cwd':str(R),'rc':r.returncode,'oracle':oracle,'edits':[{'file':x,'before':y,'after':z}for x,y,z in edits],'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()};rows.append(row);(E/('mutant-source2-'+name+'.RUN.json')).write_text(json.dumps(row,ensure_ascii=False,indent=2)+'\n');print(name,'BUSINESS_RED',oracle,flush=True)
cmd=['python3','-m','unittest','-v','test_lite_install','test_lite_package'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
with (E/'focused-final2.log').open('w')as out:r=subprocess.run(cmd,cwd=W,env=env,stdout=out,stderr=subprocess.STDOUT)
row={'name':'restored-control','cmd':cmd,'cwd':str(W),'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()};assert r.returncode==0,(E/'focused-final2.log').read_text()[-2000:];rows.append(row);(E/'focused-final2.RUN.json').write_text(json.dumps(row,indent=2)+'\n');(E/'mutation-final-results.json').write_text(json.dumps(rows,ensure_ascii=False,indent=2)+'\n');print('RESTORED_RC0')
