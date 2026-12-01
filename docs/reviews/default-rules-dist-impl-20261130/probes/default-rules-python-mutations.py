from pathlib import Path
import sys
import subprocess,os,json,hashlib,datetime
root=Path('/tmp/wt-coder-drd-python-mutations-20261130');out=Path('/tmp/default-rules-dist-gates/'+('python-protocol-mutations' if '--protocol-only' in sys.argv else 'python-mutations'));out.mkdir(exist_ok=True)
source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip();env=dict(os.environ);env['PYTHONDONTWRITEBYTECODE']='1';env['PYTHONPATH']=':'.join(str(root/p) for p in ['tools/sessionhelper','tools/sessionhelper/tests','view-service'])
U=lambda case:['python3','-m','unittest',case,'-v']
base='tools/sessionhelper/sessionhelper/'
cache=base+'default_rules.py';client=base+'default_rules_client.py';native=base+'default_rules_native.py'
header='with self._locked() as binding:\n                denied = self._denial(binding)\n                token = denied["token"] if denied else None'
early='with self._locked() as binding:\n                self._write(binding, ".premature-pointer", canonical(pointer))\n                os.replace(".premature-pointer", "last-good.json", src_dir_fd=binding, dst_dir_fd=binding)\n                denied = self._denial(binding)\n                token = denied["token"] if denied else None'
cases=[
 ('document-sha','DRD-003/009',cache,'if len(raw) != entry["bytes"] or digest(raw) != entry["sha256"]:','if len(raw) != entry["bytes"]:',['python3','/tmp/default-rules-verification-probes.py','integrity'],'DRD_HASH'),
 ('premature-activation','DRD-003',cache,header,early,['python3','/tmp/default-rules-verification-probes.py','atomic'],'DRD_ATOMIC_CACHE'),
 ('deny-token-generation','DRD-003',cache,'if expected_denial is not _UNSPECIFIED_DENIAL and token != expected_denial:','if False and expected_denial is not _UNSPECIFIED_DENIAL and token != expected_denial:',U('test_default_rules.DefaultRulesCacheTests.test_denial_persists_and_only_fresh_validated_install_can_recover'),'test_denial_persists_and_only_fresh_validated_install_can_recover'),
 ('persisted-denial','DRD-003',cache,'if denied:\n                        raise RulesError(denied["reason"])','if False and denied:\n                        raise RulesError(denied["reason"])',U('test_default_rules_client.DefaultRulesClientTests.test_known_denial_cannot_be_downgraded_to_offline_cache'),'test_known_denial_cannot_be_downgraded_to_offline_cache'),
 ('codex-restart-boundary','DRD-004',native,'# start, not a healthy transport\'s ongoing input.\n                        self.blocked()','# start, not a healthy transport\'s ongoing input.\n                        check_thread()\n                        return',U('test_default_rules_native.DefaultRulesNativeTests.test_codex_new_transport_with_old_thread_is_not_an_implicit_resume'),'DRD_D7_RESTART'),
 ('private-claude-append','DRD-004',native,'combined=defaults+("\\n\\n席位原有追加指令（保留）：\\n"+private[0] if private else "")','combined=defaults',['python3','/tmp/default-rules-native-loader-proof.py','claude'],'native candidate omitted marker category: private_append'),
 ('private-codex-developer','DRD-004',native,'("\\n\\n原有效 developer 指令（保留）：\\n"+original if original else "")','("" if original else "")',['python3','/tmp/default-rules-native-loader-proof.py','codex'],'native candidate omitted marker category: private_developer'),
 ('runtime-hot-pin','DRD-008',client,'self.pending_seq=newest["activation_seq"]','self.pending_seq=newest["activation_seq"];self.pin=copy.deepcopy(newest)',U('test_default_rules_client.DefaultRulesClientTests.test_monitor_update_only_reports_pending_without_native_or_cache_install'),'DRD_RUNTIME_PIN'),
 ('layer-authority-boundary','DRD-007',cache,'result = [prefix, "Platform version="','result = ["", "Platform version="',['python3','/tmp/default-rules-verification-probes.py','layers'],'DRD_LAYER_BOUNDARY'),
]
cases.extend([
 ('authenticated-control-source','DRD-002',client,'if env.get("from")!=self.source or env.get("to")!=self.self_addr:','if False and (env.get("from")!=self.source or env.get("to")!=self.self_addr):',U('test_default_rules_client.DefaultRulesClientTests.test_nonce_source_connection_and_duplicate_keys_are_bound'),'expected a control rejection'),
 ('old-hub-capability','DRD-002/008',client,'if headers.get(HEADER)!=SCHEMA or not self.source:raise RulesError("adapter_unsupported")','if False and (headers.get(HEADER)!=SCHEMA or not self.source):raise RulesError("adapter_unsupported")',U('test_default_rules_client.DefaultRulesClientTests.test_no_cache_and_unsupported_peer_block'),'test_no_cache_and_unsupported_peer_block'),
 ('native-pre-spawn-barrier','DRD-003/004',native,'text=self.client.acquire_sync()','text="UNVERIFIED_SYNTHETIC_DEFAULTS"',U('test_default_rules_native.DefaultRulesNativeTests.test_claude_real_start_has_barrier_before_process_and_keeps_original_for_respawn'),'test_claude_real_start_has_barrier_before_process_and_keeps_original_for_respawn'),
])
if '--protocol-only' in sys.argv:cases=[c for c in cases if c[0] in {'authenticated-control-source','old-hub-capability','native-pre-spawn-barrier'}]
rows=[]
for name,req,file,old,new,cmd,marker in cases:
 path=root/file;original=path.read_text();assert original.count(old)==1,(name,original.count(old));mutant=original.replace(old,new,1);d=out/name;d.mkdir(exist_ok=True);(d/'mutation.json').write_text(json.dumps(dict(source=source,file=file,old=old,new=new,command=cmd),indent=2)+'\n')
 try:
  for phase in ['baseline','mutant','restored']:
   path.write_text(mutant if phase=='mutant' else original);start=datetime.datetime.now(datetime.timezone.utc).isoformat();r=subprocess.run(cmd,cwd=root,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(d/(phase+'.log')).write_text(r.stdout)
   row=dict(name=name,requirement=req,phase=phase,source=source,rc=r.returncode,marker=marker,marker_seen=marker in r.stdout,assertion='AssertionError'in r.stdout,setup_error=('ImportError:'in r.stdout or 'SyntaxError:'in r.stdout or 'AttributeError:'in r.stdout),start=start,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),raw_sha256=hashlib.sha256(r.stdout.encode()).hexdigest());rows.append(row);(out/'RESULTS.json').write_text(json.dumps(rows,indent=2)+'\n')
   assert (r.returncode==1 and row['marker_seen'] and row['assertion'] and not row['setup_error']) if phase=='mutant' else r.returncode==0,row
 finally:path.write_text(original)
 print(name,'0/1/0 business assertion',flush=True)
assert not subprocess.check_output(['git','status','--porcelain'],cwd=root)
print('TOTAL '+str(len(cases))+' Python/native mutation cases')
