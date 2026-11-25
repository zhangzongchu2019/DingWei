from pathlib import Path
import json
root=Path('/tmp/wt-coder-r65-integration-20261125');d=root/'docs/reviews/r65-integration-20261125/probes';source=root/'internal/m8/ext_target_fix_test.go';s=source.read_text()
def replace(a,b,n=1):
 global s
 assert s.count(a)==n,(a,s.count(a));s=s.replace(a,b)
replace('[]string{"0.2.3.41", "current"}','[]string{"0.2.3.41", "0.2.3.44", "0.2.3.45", "current"}')
replace('if version == "0.2.3.41" {','if version != "current" {')
replace('exportExternalTargetOldHelper(t, home)','exportExternalTargetOldHelper(t, home, version)')
replace('func exportExternalTargetOldHelper(t *testing.T, home string) string {','func exportExternalTargetOldHelper(t *testing.T, home, version string) string {')
replace('const ref = "4a349ee59a1d8d7b8b9c562c462bded2f8b0f192"','ref := map[string]string{"0.2.3.41":"4a349ee59a1d8d7b8b9c562c462bded2f8b0f192", "0.2.3.44":"81b52f2fb157d4f76a69bdecb5cf23532981f2b9", "0.2.3.45":"434e151837100ff262ccfa994677940f6bafb2da"}[version]\n\tif ref == "" { t.Fatal("unrecognized frozen helper version") }')
replace("if cfg['version']=='0.2.3.41':\n assert __version__=='0.2.3.41',__version__", "assert __version__==('0.2.3.47' if cfg['version']=='current' else cfg['version']),__version__")
replace("kwargs['timeout']=.1 if cfg['version']=='0.2.3.41' else 3", "kwargs['timeout']=.1 if cfg['version']!='current' else 3")
replace("cfg['version']=='0.2.3.41' or broker.external.ready(ws)", "cfg['version']!='current' or broker.external.ready(ws)")
replace("{'version':cfg['version'],'phase':result['phase']", "{'version':cfg['version'],'actual_helper_version':__version__,'phase':result['phase']")
replace('seats.IssueToken(ctx, principal, \"ou\", targetFullName)', 'seats.IssueToken(ctx, principal, \"compat\", targetFullName)')
p=d/'four-helpers-ext-target.go.txt';p.write_text(s)
(d/'four-helpers-overlay.json').write_text(json.dumps({'Replace':{str(source):str(p)}},indent=2)+'\n')
