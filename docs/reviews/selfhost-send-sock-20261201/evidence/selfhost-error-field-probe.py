import io,json,sys
from contextlib import redirect_stdout,redirect_stderr
from unittest.mock import patch
from sessionhelper import send_dingwei as send
for value in [None,False,0,{}]:
 out={'phase':'local_queued','accepted_by':'local_helper','outcome':'accepted','request_id':'error-probe','source_message_id':'a'*32,'retryable':False}
 response={'ok':True,'outcome':out,'_caller_request_id':'error-probe','error':value}
 stdout,stderr=io.StringIO(),io.StringIO();failure=None
 try:
  with patch.object(sys,'argv',['send.py','target.owner','--request-id','error-probe','SYNTHETIC']),patch.object(send,'ipc_send',return_value=response),redirect_stdout(stdout),redirect_stderr(stderr):send.main()
 except Exception as e:failure=type(e).__name__
 print('SOCK_RECEIPT_COMPAT',type(value).__name__,failure or 'accepted')
 assert failure is None,'SOCK_RECEIPT_COMPAT non-string error changed receipt handling: '+str(failure)
 assert json.loads(stdout.getvalue())==out
print('SOCK_RECEIPT_COMPAT_OK cases=4')
