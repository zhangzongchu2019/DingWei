from pathlib import Path
import json,collections
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204')
def events(name):
 out=[]
 for l in(E/(name+'.log')).read_text().splitlines():
  try:out.append(json.loads(l))
  except ValueError:pass
 return out
def counts(es,name):
 return dict(collections.Counter(x['Action']for x in es if x.get('Test')==name and x.get('Action')in('run','pass','fail','skip')))
def prefix(name):
 if name.startswith('TestReceiverBacklog'):return 'race-backlog-all'
 return {'TestExternalCapabilitySurvivesDirectoryOutageWithoutLegacyFallback':'race-existing-fixture','TestBlockerAcrossRealHTTPHelperIPCMCP':'race-timeouts','TestR14PendingMaintenanceJoinsLifetime':'race-r14','TestR14S008ActualAgentLateReplyDoesNotRenew':'race-r14-late-reply','TestR14S019CommitFailureVisibleAndBlocked':'race-r14-commit-failure','TestLateAdmissionAndProcessedConfirmationsSupersedeUnknownProjection':'race-late-admission','TestHIO4096EventsBusinessAndACKStayConnected':'race-hio4096','TestHelperSelfUpdateEndToEnd':'race-update'}.get(name)
source=json.loads((E/'SOURCE.json').read_text())['SOURCE'];es=events('race-three');failnames=sorted({x['Test']for x in es if x.get('Action')=='fail'and'Test'in x});rows=[]
for n in failnames:
 root=n.split('/')[0];p=prefix(root);comparison={}
 for side in (('candidate','main')if p else()):
  name=p+'-'+side+(''if p=='race-existing-fixture'else'-count3');r=json.loads((E/(name+'.RUN.json')).read_text());actual=events(name);comparison[side]={'file':name+'.log','SOURCE':r['SOURCE'],'rc':r['rc'],'exact_case_events':counts(actual,n),'root_events':counts(actual,root)}
 m=comparison.get('main',{}).get('exact_case_events',{});classification='baseline_reproduced'if m.get('fail',0)>0 else 'exact_case_not_reproduced_in_main_count3'
 note='Original candidate full-shard failure retained; comparison is not a waiver.'
 for cohort_name in ('race-main-r14-fake-clock-cohort','race-main-view-retry-cohort'):
  cr=json.loads((E/(cohort_name+'.RUN.json')).read_text());assert cr['exact_three']
  if root not in cr['matched_existing_tests']:continue
  ce=counts(events(cohort_name),n);comparison[cohort_name]={'file':cohort_name+'.log','SOURCE':cr['SOURCE'],'rc':cr['rc'],'exact_case_events':ce,'all_matched_old_top_tests_exact_three':True}
  if ce.get('fail',0)>0:classification='baseline_reproduced_in_existing_fixture_cohort'
 assert comparison,(n,'missing comparison')
 if root.startswith('TestR14')and classification=='exact_case_not_reproduced_in_main_count3':
  output=''.join(x.get('Output','')for x in es if (x.get('Test','')or'').split('/')[0]==root)
  assert 'WARNING: DATA RACE'in output and'feishu_sticky_test.go:106'in output,(n,'unreviewed R14 failure mechanism')
  identity=json.loads((E/'race-r14-and-update-code-identity.json').read_text());assert all(x['equal']for x in identity['files']if x['file']in('internal/m8/feishu_sticky_test.go','internal/m8/session_diag.go','internal/m8/console_auth.go'))
  classification='existing_shared_fake_clock_fixture_mechanism_exact_case_not_reproduced_in_baseline_count3'
  note+=' Shared unmodified fake-clock fixture mechanism independently reproduced in baseline R14 cases; this exact case not reproduced by main count3. No claim of exact-case baseline red.'
 if root=='TestHelperSelfUpdateEndToEnd':
  r=json.loads((E/'race-main-m8-shard3.RUN.json').read_text());assert r['exact_three'];full=events('race-main-m8-shard3');cohort=counts(full,n);comparison['main_old_case_cohort']={'file':'race-main-m8-shard3.log','SOURCE':r['SOURCE'],'rc':r['rc'],'exact_case_events':cohort,'all_matched_old_top_tests_exact_three':True,'candidate_only_absent':r['candidate_only_tests_absent_in_main']}
  if cohort.get('fail',0)>0:classification='baseline_reproduced_in_equivalent_old_case_cohort'
  elif classification!='baseline_reproduced':classification='unresolved_original_timeout_not_reproduced_in_targeted_or_main_old_case_cohort'
 rows.append({'test':n,'candidate_original_events':counts(es,n),'classification':classification,'comparisons':comparison,'note':note})
(E/'race-observation-matrix.json').write_text(json.dumps({'SOURCE':source,'candidate_original_aggregate_rc':1,'no_PASS_claim':True,'observations':rows},indent=2)+'\n')
print(json.dumps({x['test']:x['classification']for x in rows},indent=2))
