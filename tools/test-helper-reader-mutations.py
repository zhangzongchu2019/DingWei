#!/usr/bin/env python3
"""Run three independent reader protection cuts in a disposable Git worktree."""
import argparse,json,os,subprocess,sys,tempfile
from pathlib import Path
p=argparse.ArgumentParser();p.add_argument('--out',required=True);a=p.parse_args()
root=Path(__file__).resolve().parents[1];out=Path(a.out).resolve();out.mkdir(parents=True,exist_ok=True)
source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
with tempfile.TemporaryDirectory(prefix='reader-cuts-') as tmp:
 wt=Path(tmp)/'source'
 subprocess.run(['git','worktree','add','--detach',str(wt),source],cwd=root,check=True,stdout=subprocess.DEVNULL)
 try:
  file=wt/'tools/sessionhelper/sessionhelper/claudeDriver.py';original=file.read_text()
  cuts=[('remove-frame-isolation',
   '                self._handle_frame(d)\n            except Exception as exc:',
   '            except Exception as exc:',
   'test_frame_exception_does_not_hide_next_result'),
   ('remove-user-string-tolerance',
    'for c in self._content_blocks(d.get("message")):',
    'for c in d.get("message", {}).get("content", []):',
    'test_user_string_is_valid_not_an_admission'),
   ('remove-assistant-string-tolerance',
    'for c in self._content_blocks(d.get("message")):',
    'for c in d.get("message", {}).get("content", []):',
    'test_assistant_string_text_is_preserved')]
  results=[]
  for name,before,after,test in cuts:
   if name=='remove-frame-isolation':
    assert original.count(before)==1
    changed=original.replace(before,after).replace('                continue\n        # stdout 结束', '                continue\n            self._handle_frame(d)\n        # stdout 结束')
   elif name=='remove-user-string-tolerance':
    assert original.count(before)==2
    changed=original.replace(before,after,1)
   else:
    assert original.count(before)==2
    pos=original.index('        if t == "assistant":')
    changed=original[:pos]+original[pos:].replace(before,after,1)
   file.write_text(changed)
   # Compile first; a syntax failure can never qualify as a valid red cut.
   compile(changed,str(file),'exec')
   env={k:v for k,v in os.environ.items() if not k.startswith(('SH_','DINGWEI_'))}
   env['PYTHONPATH']=str(wt/'tools/sessionhelper')+':'+str(wt/'tools/sessionhelper/tests')
   cmd=[sys.executable,'-m','unittest','test_claude_reader_frames.ClaudeReaderFramesTest.'+test,'-v']
   run=subprocess.run(cmd,cwd=wt,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
   (out/(name+'.log')).write_text(run.stdout)
   valid=run.returncode!=0 and 'AssertionError' in run.stdout and 'FAILED (failures=' in run.stdout
   results.append({'cut':name,'test':test,'rc':run.returncode,'business_red':valid})
   file.write_text(original)
  (out/'RESULTS.json').write_text(json.dumps({'source':source,'cuts':results},indent=2)+'\n')
  print(json.dumps(results))
  if not all(r['business_red'] for r in results):sys.exit(1)
 finally:subprocess.run(['git','worktree','remove','--force',str(wt)],cwd=root,check=True)
