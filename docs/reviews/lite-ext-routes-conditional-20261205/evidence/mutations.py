from pathlib import Path
import subprocess,sys,json
E=Path(__file__).resolve().parent;W=Path('/data/ai-dev-data/c56-lite-l05-scratch/mutation')
reg='internal/m8/external_console_auth.go';wire='cmd/workpulse/r53_extseat.go'
guard='if h.ExternalConsole == nil || h.ExternalConsoleLogin == nil {\n\t\treturn\n\t}\n\th.ExternalConsoleLogin.Register(mux)'
full='TestLiteExt|TestL03ExternalRoutesRequireBoth'
def call(name,args):
 subprocess.run([sys.executable,str(E/'run.py'),name,'mutation',*args],check=True)
 return json.loads((E/(name+'.RUN.json')).read_text())['rc']
assert not subprocess.check_output(['git','status','--porcelain'],cwd=W)
assert call('knives-positive',['go','test','-json','-p=1','-count=1','-run',full,'./cmd/workpulse','./internal/m8'])==0
cuts=[]
cuts.append(('unconditional-registration',reg,guard,'if h.ExternalConsoleLogin != nil { h.ExternalConsoleLogin.Register(mux) }','TestLiteExtDefaultOffMatchesMainRouteTable','./cmd/workpulse','LITE_EXT_DEFAULT_OFF_MAIN_ROUTE_TABLE'))
cuts.append(('remove-service-ready-gate',reg,guard,guard.replace('h.ExternalConsole == nil || ',''),'TestL03ExternalRoutesRequireBothComponents','./internal/m8','LITE_EXT_PARTIAL_ASSEMBLY_ROUTES_ZERO'))
cuts.append(('remove-login-ready-gate',reg,guard,guard.replace(' || h.ExternalConsoleLogin == nil',''),'TestL03ExternalRoutesRequireBothComponents','./internal/m8','LITE_EXT_PARTIAL_ASSEMBLY_ROUTES_ZERO'))
for n,pattern,handler in [('page','GET /console/ext/{seatID}','HandleExternalConsolePage'),('session','GET /api/console/ext/{seatID}/session','HandleExternalConsoleSession'),('logout','POST /api/console/ext/{seatID}/logout','HandleExternalConsoleLogout')]:
 needle='\tmux.HandleFunc("'+pattern+'", h.RequireExternalConsolePrincipal(h.'+handler+'))'
 cuts.append(('omit-enabled-'+n,reg,needle,'\t// registration cut','TestLiteExtRoutesRequireSuccessfulAssemblyPG/.*/enabled$','./cmd/workpulse','LITE_EXT_ENABLED_ROUTE_PRESENT'))
needle='h.ExternalConsole.Resolve(r.Context(), raw, r.PathValue("seatID"))'
cuts.append(('cross-seat-guard-uses-own-seat',reg,needle,'h.ExternalConsole.Resolve(r.Context(), raw, "seat-a")','TestLiteExtRoutesRequireSuccessfulAssemblyPG/.*/enabled$','./cmd/workpulse','LITE_EXT_ENABLED_CROSS_SEAT_DENIED'))
summary=[]
for name,rel,needle,replacement,filter,pkg,marker in cuts:
 p=W/rel;raw=p.read_bytes();s=raw.decode();assert s.count(needle)==1,(name,s.count(needle));p.write_text(s.replace(needle,replacement));(E/(name+'.diff')).write_bytes(subprocess.check_output(['git','diff','--',rel],cwd=W))
 try:
  rc=call('knife-'+name,['go','test','-json','-p=1','-count=1','-run',filter,pkg]);log=(E/('knife-'+name+'.log')).read_text();valid=rc==1 and marker in log and 'panic:'not in log and '[build failed]'not in log
  summary.append(dict(name=name,native_rc=rc,marker=marker,business_red=valid));assert valid,(name,rc)
 finally:p.write_bytes(raw)
# Move the exact successful component publication before all worker admission,
# then just before the final seat-worker admission. The latter is a separate
# final-decision knife: the earlier sealed tempgroup fixture cannot detect it.
for name,anchor,filter in [('publish-before-all-admissions','\t\td.hub.ExternalSeats = seats','TestLiteExtRoutesRequireSuccessfulAssemblyPG/.*/late-'),('publish-before-final-seat-admission','\t\tdone := func() {}','TestLiteExtRoutesRequireSuccessfulAssemblyPG/.*/late-seat-worker-refusal')]:
 p=W/wire;raw=p.read_bytes();s=raw.decode();pair='\t\td.hub.ExternalConsole = externalConsoleService\n\t\td.hub.ExternalConsoleLogin = externalConsoleLogin\n';assert s.count(pair)==1 and s.count(anchor)==1;s=s.replace(pair,'');s=s.replace(anchor,pair+anchor);p.write_text(s);(E/(name+'.diff')).write_bytes(subprocess.check_output(['git','diff','--',wire],cwd=W))
 try:
  rc=call('knife-'+name,['go','test','-json','-p=1','-count=1','-run',filter,'./cmd/workpulse']);log=(E/('knife-'+name+'.log')).read_text();valid=rc==1 and 'LITE_EXT_FAILED_ASSEMBLY_ROUTES_ZERO'in log and 'panic:'not in log and '[build failed]'not in log;summary.append(dict(name=name,native_rc=rc,marker='LITE_EXT_FAILED_ASSEMBLY_ROUTES_ZERO',business_red=valid));assert valid,(name,rc)
 finally:p.write_bytes(raw)
assert not subprocess.check_output(['git','status','--porcelain'],cwd=W)
assert call('knives-restored',['go','test','-json','-p=1','-count=1','-run',full,'./cmd/workpulse','./internal/m8'])==0
(E/'mutations-summary.json').write_text(json.dumps(summary,indent=2)+'\n');print('ALL',len(summary),'BUSINESS_RED_RESTORED',flush=True)
