#!/usr/bin/env python3
"""Instrument only an existing test shim; production worker/store are unmodified."""
import json,pathlib,subprocess,sys
root=pathlib.Path.cwd();out=pathlib.Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
source=subprocess.check_output(['git','rev-parse','HEAD'],text=True).strip()
rel='cmd/workpulse/external_send_test.go'
s=subprocess.check_output(['git','show',source+':'+rel],text=True)
def replace(a,b):
 global s
 if s.count(a)!=1:raise ValueError('timing shim target count='+str(s.count(a)))
 s=s.replace(a,b,1)
replace('Calls int\n\tFail  bool','Calls int\n Returned time.Time\n\tFail  bool')
replace('return "om_native_api", nil','g.Returned=time.Now()\n return "om_native_api", nil')
replace('Failures, Calls int','Failures, Calls int\n SuccessAt time.Time')
replace('if r.Calls <= r.Failures {\n\t\treturn externalsend.ErrUnavailable\n\t}\n\treturn r.ExternalSendRepository.CompleteExternalSend(ctx, job, attempt, id, ms)','if r.Calls <= r.Failures {return externalsend.ErrUnavailable}\n err:=r.ExternalSendRepository.CompleteExternalSend(ctx, job, attempt, id, ms)\n if err==nil{r.SuccessAt=time.Now()}\n return err')
needle='''if e != nil || g.Calls != 1 || repo.Calls != 3 || r.State != externalsend.Sent {'''
replace(needle,'''t.Logf("B_RETRY_WINDOW api_calls=%d result_calls=%d forced_write_failures=%d window_ns=%d",g.Calls,repo.Calls,repo.Failures,repo.SuccessAt.Sub(g.Returned).Nanoseconds())
 '''+needle)
file=out/'timed_external_send_test.go';file.write_text(s)
overlay=out/'overlay.json';overlay.write_text(json.dumps({'Replace':{str(root/rel):str(file.resolve())}},indent=2)+'\n')
e=json.load(open('/tmp/feishu-addr-b-checkpoint-gates/ENV.json'))
cmd=['go','test','-overlay='+str(overlay.resolve()),'./cmd/workpulse','-run','^TestExternalWorkerAmbiguousCASNeverCallsAPIAndTransientFactRetriesOnlyStorage$/two_FULL','-count=100','-v','-timeout=3m']
with open(out/'run.log','w') as f:r=subprocess.run(cmd,env=e,stdout=f,stderr=subprocess.STDOUT)
(out/'metadata.json').write_text(json.dumps({'source':source,'production_replaced':False,'replaced_only_test_file':rel,'command':cmd,'rc':r.returncode},indent=2)+'\n');print('retry timing rc',r.returncode);sys.exit(r.returncode)
