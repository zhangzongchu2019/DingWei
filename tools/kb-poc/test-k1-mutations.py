#!/usr/bin/env python3
"""Every overlay must replace >=1 exact target and fail a named business assertion."""
import argparse,json,pathlib,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parents[2]
CASES=[
 ('chunk-allocation','metadata.go',[('if len(chunks) >= DefaultBudget().MaxChunks {','if false {')],'TestChunkAndSerializationAllocationBounds','chunk allocation exceeded ceiling'),
 ('serialization-bound','generation.go',[('limit: int(limit)','limit: 1 << 30')],'TestChunkAndSerializationAllocationBounds','serialized store bound ignored'),
 ('docs-runbooks-domain','policy.go',[('(ref == RefMain || ref == RefPreprod)','(true)')],'TestCanonicalGitPath','docs/runbooks expanded to unapproved ref'),
 ('reader-before-body','local_git.go', [('if ok, _ := CheckPath(s.Ref, entry.Path, entry.Mode); !ok {','if false {')], 'TestReaderRejectsBeforeBody','excluded path caused a blob read'),
 ('reader-size-before-body','local_git.go',[('entry.Size > max {','false {')],'TestReaderObjectBindingAndBounds','pre-read size limit was bypassed'),
 ('reader-entry-binding','local_git.go',[('if !ok || known != entry {','if false && (!ok || known != entry) {')],'TestReaderObjectBindingAndBounds','forged entry accepted'),
 ('reader-seal','local_git.go',[('if r.seal != "" {','if false {')],'TestReaderRejectsMutatedClone','mutable clone accepted after seal'),
 ('content','metadata.go',[('if !contentSafe(b) {','if false {')],'TestContentAndMetadataFailClosed','content gate admitted secret-shaped fixture'),
 ('content-at-publication','metadata.go',[('err != nil || rejection.RuleID != ""','err != nil || (false && rejection.RuleID != "")')],'TestGenerationDoesNotBypassContent','generation published rejected content'),
 ('metadata-required','metadata.go',[('if !stableKey.MatchString(m.OwnerKey) || g.owners[m.OwnerKey] != g.enterprise || g.ownerDomains[m.OwnerKey] != m.DomainLevel || !g.types[m.Type] || !stableKey.MatchString(m.Type) || m.Version != s.Commit || !m.UpdatedAt.Equal(s.UpdatedAt) || m.State != "active" || len(m.Anchors) == 0 || len(m.Anchors) > 16 {','if false {')],'TestContentAndMetadataFailClosed','invalid metadata admitted: owner'),
 ('deploy-anchor','metadata.go',[('case "code", "artifact":','case "code", "artifact", "deploy":')],'TestContentAndMetadataFailClosed','invalid metadata admitted: deploy'),
 ('anchor-binding','metadata.go',[('a.Ref != s.Ref','false')],'TestContentAndMetadataFailClosed','invalid metadata admitted: anchor-ref'),
 ('total-budget','generation.go',[('entry.Size > b.budget.MaxTotalBytes-gen.Stats.Bytes','false')],'TestMissingGateAndBudgetsKeepOld','build limit ignored: bytes'),
 ('failure-fence','generation.go',[('if b.checkpoint("before_pointer_rename") != nil {','if b.checkpoint("before_pointer_rename") != nil && false {')],'TestAtomicGenerationAndFailure','injected publication failure ignored'),
 ('atomic-pointer','generation.go',[('os.CreateTemp(b.root, ".state-")','os.OpenFile(filepath.Join(b.root, "CURRENT.json"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)'),('defer os.Remove(p)','defer func(){if filepath.Base(p)!="CURRENT.json"{os.Remove(p)}}()')],'TestStatePointerNeverExposesTruncation','non-atomic pointer exposed truncation or partial generation'),
]
def main():
 p=argparse.ArgumentParser();p.add_argument('--out',required=True,type=pathlib.Path);p.add_argument('--selftest-missing-target',action='store_true');a=p.parse_args();a.out.mkdir(parents=True,exist_ok=True)
 if a.selftest_missing_target:
  original=(ROOT/'internal/kbpoc/local_git.go').read_text();assert original.count('DELIBERATELY_MISSING_MUTATION_TARGET')==0;raise RuntimeError('mutation target count must equal 1; refused no-op')
 results=[]
 for name,file,cuts,test,red in CASES:
  original=(ROOT/'internal/kbpoc'/file).read_text();changed=original
  for old,new in cuts:
   if changed.count(old)!=1:raise RuntimeError(name+': mutation target count must equal 1')
   changed=changed.replace(old,new,1)
  with tempfile.TemporaryDirectory(prefix='kbk1-cut-') as tmp:
   tmp=pathlib.Path(tmp);f=tmp/file;f.write_text(changed);overlay=tmp/'overlay.json';overlay.write_text(json.dumps({'Replace':{str(ROOT/'internal/kbpoc'/file):str(f)}}))
   run=subprocess.run(['go','test','-count=1','-overlay='+str(overlay),'-run','^'+test+'$','./internal/kbpoc'],cwd=ROOT,capture_output=True,text=True)
  text=run.stdout+run.stderr;(a.out/(name+'.log')).write_text(text);row={'name':name,'rc':run.returncode,'test':test,'red':red,'replacement_count':len(cuts)};results.append(row);print(json.dumps(row),flush=True)
  (a.out/'RESULTS.json').write_text(json.dumps(results,indent=2)+'\n')
  if run.returncode!=1 or red not in text:raise RuntimeError(name+': missing intended business red')
 restore=subprocess.run(['go','test','-count=1','./internal/kbpoc'],cwd=ROOT,capture_output=True,text=True);(a.out/'restore.log').write_text(restore.stdout+restore.stderr);assert restore.returncode==0;print('K1_MUTATIONS_OK',len(results))
if __name__=='__main__':main()
