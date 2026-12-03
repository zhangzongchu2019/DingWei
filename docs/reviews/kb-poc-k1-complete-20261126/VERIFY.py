#!/usr/bin/env python3
"""Recompute evidence, source scope and business-red claims; not independent review."""
import hashlib,json,pathlib,re,subprocess
HERE=pathlib.Path(__file__).resolve().parent
ROOT=next(p for p in HERE.parents if (p/'go.mod').is_file())
SOURCE='e05deaae6279983864fb644591d354652b1291c2'
BASE='bce1e1ee2eba1dfd9a003d5886ebab37a78f1956'
def git(*a):return subprocess.check_output(['git',*a],cwd=ROOT,text=True).strip()
def read(name):return json.loads((HERE/'evidence'/name).read_text())
def main():
 count=0
 for line in (HERE/'SHA256SUMS').read_text().splitlines():
  digest,rel=line.split('  ',1);path=HERE/rel
  assert path.is_relative_to(HERE) and hashlib.sha256(path.read_bytes()).hexdigest()==digest,rel;count+=1
 assert count>50
 assert git('merge-base','--is-ancestor',SOURCE,'HEAD')==''
 assert not git('diff',SOURCE,'HEAD','--',':(exclude)docs/**',':(exclude)openspec/**')
 scope=git('diff','--name-status',BASE,SOURCE).splitlines();assert scope and all(x.startswith('A\t') for x in scope)
 assert all(x.startswith('A\t') for x in git('diff','--name-status',BASE,'HEAD').splitlines())
 for label in ('canonical-source-final','k1-final','dedicated-pg-source-final','knives-source-final','path-knives-final','synthetic-final','inventory-final','openspec-final','coords-final','source-scope'):
  row=read(label+'.json');assert row['source']==SOURCE and row['rc']==0 and row['uid']==1001 and row['dirty'] is False,label
 canonical=(HERE/'evidence/canonical-source-final.log').read_text();assert 'HELPER_INVENTORY_OK files=100' in canonical and 'BUILD_TESTS_OK' in canonical
 reports=[json.loads(line.split('HELPER_GATE_RESULT ',1)[1]) for line in canonical.splitlines() if line.startswith('HELPER_GATE_RESULT ')]
 assert {r['profile'] for r in reports}=={'claude','codex'} and len(reports)==2 and all(r['rc']==0 and r['files']==100 and r['actual']==r['expected']==1368 for r in reports)
 assert '"skip_ok": 0' in canonical or 'skip_ok=0' in canonical or 'HUB_TEST_PG_SKIP_OK' in json.dumps(read('canonical-source-final.json'))
 rows=read('knives-source-final/RESULTS.json');assert len(rows)==15 and len({x['name'] for x in rows})==15
 for x in rows:
  assert x['rc']==1 and x['replacement_count']>=1 and x['red'] in (HERE/'evidence/knives-source-final'/(x['name']+'.log')).read_text(),x
 old=(HERE/'evidence/path-knives-final.log').read_text();records=json.loads(old.split('MUTATIONS_OK ',1)[1]);assert len(records)==7 and all(x['rc']==1 for x in records)
 no_op=read('missing-target-production-loop.json');assert no_op['rc']==1 and no_op['executed_real_case_loop'] and no_op['assertion'] in (HERE/'evidence/missing-target-production-loop.log').read_text()
 assert read('K1-COUNTS.json')['counts_including_subtests']=={'pass':44,'fail':0,'skip':0}
 pg=read('dedicated-pg-source-final/RESULT.json');assert pg['source']==SOURCE and pg['dirty'] is False and pg['counts']=={'pass':63,'fail':0,'skip':0} and pg['setup_rc']==pg['rc']==pg['pgtool_rc']==0 and pg['private_root_removed'] and not pg['remaining_owned_postgres_pids']
 assert 'STOPPED=1' in pg['protocol_without_dsn']
 inv=read('inventory-final/inventory-summary.json');assert inv['source']==SOURCE and inv['rc']==0 and inv['inventory_only'] and not inv['trusted_real_document_meta_supplied'] and inv['no_index_created'] and inv['blob_reads']==0 and inv['sandbox_removed'] and inv['no_alternates'] and all(x==1 for x in inv['pack_link_counts'])
 pins=read('SOURCE-PINS.json');assert {r['ref']:r['commit'] for r in inv['refs']}==pins and all(r['blob_reads']==0 for r in inv['refs'])
 syn=read('synthetic-final/synthetic-summary.json');assert syn['source']==SOURCE and syn['rc']==0 and syn['questions']==20 and syn['sandbox_removed'] and all(r['outcome']=='published' for r in syn['refs'])
 qs=read('synthetic-final/candidate-questions-20.json');assert len(qs)==20 and all(q['verified_candidate_not_search_result'] and q['chunks'] for q in qs)
 assert '71 passed, 0 failed' in (HERE/'evidence/openspec-final.log').read_text()
 assert 'checked=377 missing=0' in (HERE/'evidence/coords-final.log').read_text()
 assert '- [ ] T-09' in (ROOT/'openspec/changes/kb-poc-k1/tasks.md').read_text()
 print(json.dumps({'VERIFY':'OK','files':count,'source':SOURCE,'new_knives':15,'old_knives':7,'independent_acceptance_claimed':False}))
if __name__=='__main__':main()
