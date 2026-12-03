#!/usr/bin/env python3
"""Check task conservation, archive eligibility, and immutable source scope."""
import hashlib,json,re,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[3]
OUT=Path(__file__).resolve().parent
BASE='acc84f98cf1f871acfc36e48196573d6d8ef9a0f'
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT,text=True)
def main():
 audit=json.loads((OUT/'TASK-AUDIT.json').read_text());manifest=json.loads((OUT/'ARCHIVE.json').read_text());arch={x['change']:x['archive_path'] for x in manifest['archived']};count=done=newdone=0
 for e in audit:
  n=e['change'];orig=git('show',BASE+':openspec/changes/'+n+'/tasks.md');assert hashlib.sha256(orig.encode()).hexdigest()==e['original_sha256'],n
  before=[(m[1].lower()=='x',m[2]) for line in orig.splitlines() if (m:=re.match(r'^\s*- \[([ xX])\] (.*)',line))]
  assert before==[(i['before_completed'],i['text']) for i in e['items'] if i['before_completed'] is not None],n
  p=ROOT/(arch[n] if n in arch else 'openspec/changes/'+n)/'tasks.md'
  after=[(m[1].lower()=='x',m[2]) for line in p.read_text().splitlines() if (m:=re.match(r'^\s*- \[([ xX])\] (.*)',line))]
  assert after==[(i['completed'],i['final_text']) for i in e['items']],n
  assert (n in arch)==all(i['completed'] for i in e['items']),n
  for i in e['items']:
   assert not(i['before_completed'] is True and not i['completed']),n
   count+=1;done+=i['completed'];newdone+=i['newly_completed']
 assert (len(audit),count,done,newdone,len(arch))==(30,267,229,5,7)
 assert not next(i for e in audit if e['change']=='feishu-pm-access' for i in e['items'] if i['task']=='T-05')['completed']
 for p in git('diff','--name-only',BASE,'HEAD').splitlines():assert p.startswith(('docs/','openspec/')),p
 for p in git('diff','--name-only').splitlines():assert p.startswith(('docs/','openspec/')),p
 subprocess.check_call(['git','merge-base','--is-ancestor',BASE,'HEAD'],cwd=ROOT)
 print(json.dumps({'changes':30,'tasks':count,'completed':done,'pending':count-done,'new_completed':newdone,'archives':7,'retained':23,'deleted_original_tasks':0,'unchecked_original_completed_tasks':0,'non_docs_openspec_changes':0,'result':'PASS'},ensure_ascii=False))
if __name__=='__main__':main()
