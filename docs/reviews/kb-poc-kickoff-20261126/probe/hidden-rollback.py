from pathlib import Path
import sys,json,subprocess,tempfile
root=Path(sys.argv[1]).resolve();source=root/'internal/kbpoc/policy.go';s=source.read_text();old='strings.HasPrefix(s, ".")';assert s.count(old)==1
with tempfile.TemporaryDirectory(prefix='kb-hidden-cut-') as d:
 d=Path(d);m=d/'policy.go';m.write_text(s.replace(old,'strings.HasPrefix(s, ".env")',1));o=d/'overlay.json';o.write_text(json.dumps({'Replace':{str(source):str(m)}}));r=subprocess.run(['go','test',f'-overlay={o}','-count=1','-run','^TestSensitivePathsBeforeEvidence$','.'],cwd=source.parent,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 print('HIDDEN_ROLLBACK_RC='+str(r.returncode));print(r.stdout);assert r.returncode==1 and 'sensitive path admitted: openspec/.aws/README.md' in r.stdout
r=subprocess.run(['go','test','-count=1','-run','^TestSensitivePathsBeforeEvidence$','.'],cwd=source.parent);assert r.returncode==0
print('HIDDEN_ROLLBACK_OK red=1 restored=0')
