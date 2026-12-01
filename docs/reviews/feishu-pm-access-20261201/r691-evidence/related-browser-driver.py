import subprocess,sys
scripts=['view-service/console-browser-regression.js','view-service/console-mobile-regression.js','view-service/feishu-account-regression.js','view-service/r14-sticky-browser-regression.js']
failed=[]
for path in scripts:
 print('RELATED_BROWSER_START '+path,flush=True)
 rc=subprocess.run(['node',path]).returncode
 print('RELATED_BROWSER_RESULT '+path+' rc='+str(rc),flush=True)
 if rc:failed.append(path)
print('RELATED_BROWSER_TOTAL suites='+str(len(scripts))+' failed='+str(len(failed)),flush=True)
sys.exit(2 if failed else 0)
