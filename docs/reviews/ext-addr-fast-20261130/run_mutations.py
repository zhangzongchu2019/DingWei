"""Run each acceptance deletion against private helper copies, never live helper."""
from pathlib import Path
import json,os,shutil,subprocess,sys,tempfile
ROOT=Path(__file__).resolve().parents[3]
OUT=Path(sys.argv[1]);OUT.mkdir(parents=True,exist_ok=True)
MODULE='tools/sessionhelper/sessionhelper/external_target_fast.py'
RECOVERY='tools/sessionhelper/sessionhelper/outbound_recovery.py'
QUEUE='tools/sessionhelper/sessionhelper/outbound_queue.py'
legacy="return await asyncio.to_thread(self.queue.submit,request_id,to,body,meta,actor_id=cap['sender_id'] if cap else None,accept_new=accept_new)"
cases=[
 ('full',MODULE,'forms=[full,name]','forms=[name]','ExternalFastResolveTest.test_four_forms_unique','FAST_FOUR_'),
 ('short',MODULE,'forms=[full,name]','forms=[full]','ExternalFastResolveTest.test_four_forms_unique','FAST_FOUR_'),
 ('ag',MODULE,'forms.append(code)','pass','ExternalFastResolveTest.test_four_forms_unique','FAST_FOUR_'),
 ('display',MODULE,'if isinstance(display,str) and display:','if False and isinstance(display,str) and display:','ExternalFastResolveTest.test_four_forms_unique','FAST_FOUR_'),
 ('unique',MODULE,'if len(choices)!=1:','if False and len(choices)!=1:','ExternalFastResolveTest.test_same_short_and_same_display_ambiguous','FAST_AMBIGUOUS'),
 ('scope',MODULE,'for target in targets:',"for target in targets+[{'agent_id':'unauthorized','full_name':'hidden_AG99.exaaaaaaaaaaaaaa','display_name':'无权同名'}]:",'ExternalFastResolveTest.test_outside_directory_never_matches','FAST_SCOPE_OUTSIDE'),
 ('external-only',MODULE,'_EXTERNAL.fullmatch(full) if isinstance(full, str) else None',"(_EXTERNAL.fullmatch(full) or re.fullmatch(r'([a-z0-9]+)()\\.([a-z0-9]+)',full)) if isinstance(full,str) else None",'ExternalFastResolveTest.test_internal_directory_entry_is_not_external_candidate','FAST_EXTERNAL_ONLY'),
 ('exact',MODULE,'value.lower()==form.lower()','form.lower().startswith(value.lower())','ExternalFastResolveTest.test_missing_display_is_not_found_and_no_prefix_or_substring','FAST_NO_FUZZY_OR_MISSING_DISPLAY'),
 ('old-full',RECOVERY,legacy,"(_ for _ in ()).throw(QueueRejected('target_identity_unavailable',True))",'ExternalFastQueueTest.test_full_offline_and_internal_old_paths_unchanged','FAST_LEGACY_PATH'),
 ('internal',RECOVERY,legacy,"(_ for _ in ()).throw(QueueRejected('target_identity_unavailable',True))",'ExternalFastQueueTest.test_known_internal_alias_wins_without_new_internal_matching','FAST_INTERNAL_UNCHANGED'),
 ('no-alias-write',QUEUE,"if not sender or not binding: raise QueueRejected('target_identity_unavailable', True)","if not sender or not binding: raise QueueRejected('target_identity_unavailable', True)\n            if resolved_binding is not None: db.execute('INSERT OR REPLACE INTO outbound_target VALUES(?,?,?)',(alias,binding['agent_id'],binding['full_name']))",'ExternalFastQueueTest.test_four_forms_pin_and_echo_without_alias_table_writes','FAST_ALIAS_TABLE_UNCHANGED'),
]
results=[]
for name,file,old,new,test,marker in cases:
 with tempfile.TemporaryDirectory(prefix='fast-cut.') as temp:
  tmp=Path(temp);shutil.copytree(ROOT/'tools/sessionhelper/sessionhelper',tmp/'sessionhelper',ignore=shutil.ignore_patterns('__pycache__','*.pyc'))
  text=(ROOT/file).read_text();assert old in text,(name,'missing mutation anchor')
  changed=text.replace(old,new,1);(tmp/'sessionhelper'/Path(file).name).write_text(changed)
  (OUT/(name+'.mutation.txt')).write_text(changed)
  env=dict(os.environ);env['PYTHONPATH']=str(tmp)+':'+str(ROOT/'tools/sessionhelper/tests')
  run=subprocess.run(['python3','-m','unittest','test_external_target_fast.'+test],cwd=ROOT,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
  (OUT/(name+'.raw.log')).write_text(run.stdout)
  valid=run.returncode!=0 and 'AssertionError' in run.stdout and marker in run.stdout and 'SyntaxError' not in run.stdout
  result={'name':name,'rc':run.returncode,'valid_business_red':valid,'test':test,'marker':marker};results.append(result);print(json.dumps(result),flush=True)
  (OUT/'RESULT.json').write_text(json.dumps(results,ensure_ascii=False,indent=2)+'\n')
  if not valid:raise SystemExit(1)
