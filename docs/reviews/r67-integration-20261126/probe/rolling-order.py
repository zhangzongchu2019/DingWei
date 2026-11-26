"""Execute actual old/new _serve_events bodies with real cost projection, offline only."""
import ast, io, json, pathlib, subprocess, sys, tempfile, datetime, types
from unittest import mock
ROOT=pathlib.Path(__file__).resolve().parents[2] if False else pathlib.Path('/tmp/wt-coder-r67-integration-20261126')
sys.path.insert(0,str(ROOT/'view-service'))
import view_service as vs
BASE='bce1e1ee2eba1dfd9a003d5886ebab37a78f1956'
old=subprocess.check_output(['git','show',BASE+':view-service/view_service.py'],cwd=ROOT,text=True)
cls=next(n for n in ast.parse(old).body if isinstance(n,ast.ClassDef) and n.name=='_Handler')
method=next(n for n in cls.body if isinstance(n,ast.FunctionDef) and n.name=='_serve_events')
ns=dict(vs.__dict__);exec(compile(ast.fix_missing_locations(ast.Module(body=[method],type_ignores=[])),'<git-r66-_serve_events>','exec'),ns)
oldmethod=types.FunctionType(ns['_serve_events'].__code__, vs.__dict__, '_serve_events')
rows=[]
for hub in ['r66','r67']:
 for view,fn in [('r66',oldmethod),('r67',vs._Handler._serve_events)]:
  prefix=b': ping\n\n' if hub=='r66' else b': ping\nevent: heartbeat\ndata: {}\n\n'
  business=b'id: ab12-1\ndata: {"kind":"assistant_text","text":"SYNTHETIC_ORDER_BODY"}\n\n'
  handler=object.__new__(vs._Handler);handler.path='/events';handler.headers={'X-DW-Session':'synthetic.owner'};handler.wfile=io.BytesIO();handler.close_connection=False
  handler.send_response=mock.Mock();handler.send_header=mock.Mock();handler.end_headers=mock.Mock()
  upstream=mock.Mock(status=200);upstream.readline.side_effect=(prefix+business).splitlines(keepends=True)+[b'']
  conn=mock.Mock();conn.getresponse.return_value=upstream
  with tempfile.TemporaryDirectory(prefix='r67-order-') as t, mock.patch.object(vs,'COST_ACCOUNTING_MODE','active'):
   projection=vs.CostProjection(str(pathlib.Path(t)/'cost.sqlite'))
   actual_apply=projection.apply; projection_errors=[]
   def tracked_apply(*args,**kwargs):
    try:return actual_apply(*args,**kwargs)
    except Exception as exc:
     projection_errors.append({'type':type(exc).__name__,'reason':str(exc)})
     raise
   with mock.patch.object(vs,'_ensure_ready'),mock.patch.object(vs._Handler,'_mux_subject',return_value={'agent_id':'synthetic','full_name':'synthetic.owner'}),mock.patch.object(vs,'_cost_projection',return_value=projection),mock.patch.object(vs.http.client,'HTTPConnection',return_value=conn),mock.patch.object(projection,'apply',side_effect=tracked_apply) as apply:
    fn(handler)
   body=handler.wfile.getvalue();bad=hub=='r67' and view=='r66'
   assert handler.close_connection==bad,(hub,view,body)
   assert (b'SYNTHETIC_ORDER_BODY' in body)==(not bad),(hub,view,body)
   if not bad:assert body==prefix+business and not projection_errors
   else:assert projection_errors==[{'type':'ValueError','reason':'unsequenced projection'}]
   rows.append({'hub':hub,'view':view,'closed':handler.close_connection,'business_forwarded':b'SYNTHETIC_ORDER_BODY' in body,'bytes':len(body),'actual_projection_calls':apply.call_count,'projection_errors':projection_errors,'expected_compatibility':not bad})
result={'utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),'baseline':BASE,'method':'actual old/new method bodies; mocked HTTP upstream boundary; real private SQLite CostProjection; no production connection; no 30s sleep','rows':rows,'pass':True}
print(json.dumps(result,indent=2))
(ROOT.parent/'r67-integration-gates/ROLLING-ORDER.json').write_text(json.dumps(result,indent=2)+'\n')
