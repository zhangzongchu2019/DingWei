#!/usr/bin/env python3
"""在Go overlay中撤K2保护；从不修改受测源树或生产状态。"""
import argparse,json,os,pathlib,re,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parents[2]
CUTS=[
 ('KBK2-003-snippet','provider.go','start := utf8.RuneCountInString(lower[:at]) - 100','start := 0',1,'TestK2SnippetKeepsLateUnicodeMatch','bounded snippet lost late Unicode query match'),
 ('KBK2-002-selector','provider.go','if permitted(a, entry.meta) {','if permitted(a, entry.meta) || !permitted(a, entry.meta) {',1,'TestK2AuthorizedBeforeBodyAndScoring','unauthorized source reached engine enumeration'),
 ('KBK2-003-meta','provider.go','!stableKey.MatchString(m.OwnerKey) || ','',1,'TestK2CatalogRejectsMissingOrCrossGenerationMeta','nonuniform hidden/notfound error'),
 ('KBK2-004-binding','provider.go','return s.Kind == kind && s.Binding == accessFingerprint(a) && s.Generation == p.catalog.generation && s.Scope == p.scope()','return s.Kind == kind',1,'TestK2CursorBindsQueryPrincipalScopePolicy','nonuniform hidden/notfound error'),
 ('KBK2-004-generation','provider.go','if p.catalog.generation != id {','if p.catalog.generation != id && false {',2,'TestK2GenerationChangeRejectsOldCatalogAndReferences','nonuniform hidden/notfound error'),
 ('KBK2-005-audit','provider.go','if event.QueryID == "" || event.At.IsZero() || p.audit.AppendKnowledgeAudit(ctx, event) != nil {\n\t\treturn ErrHidden\n\t}','if event.QueryID == "" || event.At.IsZero() || p.audit.AppendKnowledgeAudit(ctx, event) != nil {\n\t\treturn nil\n\t}',1,'TestK2AuditFailureClosedAndPolicyRace','nonuniform hidden/notfound error'),
 ('KBK2-005-denied-audit','provider.go','if queryID == "" {','if true {',1,'TestK2UniformDenialAndNoDefaultPrincipal','denied request missing audit'),
 ('KBK2-006-uniform','provider.go','errors.New("NOT_FOUND_OR_HIDDEN")','errors.New("private_backend_detail")',1,'TestK2UniformDenialAndNoDefaultPrincipal','nonuniform hidden/notfound error'),
 ('KBK2-007-ingest','provider.go','func (p *Provider) Ingest(context.Context, datad.KBDoc) error { return ErrHidden }','func (p *Provider) Ingest(context.Context, datad.KBDoc) error { return nil }',1,'TestK2NoLegacyQueryOrIngestBypass','nonuniform hidden/notfound error'),
]
def main():
 p=argparse.ArgumentParser();p.add_argument('--out',required=True,type=pathlib.Path);a=p.parse_args();a.out.mkdir(parents=True,exist_ok=True)
 reports=[]
 for label,file,old,new,count,test,assertion in CUTS:
  path=ROOT/'internal/kbpoc'/file;text=path.read_text();assert text.count(old)==count,(label,'anchor count')
  with tempfile.TemporaryDirectory(prefix='k2-cut-') as tmp:
   tmp=pathlib.Path(tmp);replacement=tmp/file;replacement.write_text(text.replace(old,new));overlay=tmp/'overlay.json';overlay.write_text(json.dumps({'Replace':{str(path):str(replacement)}}))
   base=['go','test','-count=1','-v','-run','^'+test+'$','./internal/kbpoc']
   logs=[]
   for phase,cmd in [('baseline',base),('mutant',base[:2]+['-overlay='+str(overlay)]+base[2:]),('restore',base)]:
    r=subprocess.run(cmd,cwd=ROOT,capture_output=True,text=True);log=r.stdout+r.stderr;(a.out/(label+'-'+phase+'.log')).write_text(log)
    logs.append((r.returncode,log))
   row={'id':label,'test':test,'baseline':logs[0][0],'mutant':logs[1][0],'restore':logs[2][0],'assertion_red':assertion in logs[1][1] and ('--- FAIL: '+test) in logs[1][1]}
   reports.append(row);print(json.dumps(row),flush=True)
 (a.out/'RESULT.json').write_text(json.dumps(reports,indent=2)+'\n')
 return 0 if all(r['baseline']==0 and r['mutant']!=0 and r['restore']==0 and r['assertion_red'] for r in reports) else 1
if __name__=='__main__':raise SystemExit(main())
