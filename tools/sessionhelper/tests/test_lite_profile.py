import json
import os
from pathlib import Path
import socket
import subprocess
import sys
import tempfile
import unittest
from types import SimpleNamespace
from _lite_oauth_fixture import Provider, FAKE_BEARER, ROOT
from test_lite_identity import token
from sessionhelper.lite_config import SCOPES
from sessionhelper.lite_identity import IdentityOwner
from sessionhelper.lite_ipc import LocalBroker
from sessionhelper.lite_transport import ExternalTransport
from sessionhelper import lite_shim

class LiteProfileTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory(prefix='lp-',dir='/tmp');self.addCleanup(self.temp.cleanup);self.home=Path(self.temp.name)
    def ipc(self,path,value):
        with socket.socket(socket.AF_UNIX)as client:
            client.settimeout(3);client.connect(str(path));client.sendall(json.dumps(value).encode()+b'\n')
            return json.loads(client.makefile('rb').readline())['outcome']

    def test_direct_ipc_internal_operation_has_zero_effect_business(self):
        calls=[]
        with Provider()as p,IdentityOwner(p.config(self.home))as owner:
            owner.save(token())
            with LocalBroker(owner,lambda name,args:calls.append(name)or{'ok':True})as broker:
                for value in [dict(type='spec_read',name='list_online'),dict(type='lite_tool_v1',name='heartbeat_report'),dict(type='lite_tool_v1',name='send_message',arguments={'to':'a','body':'b','client_message_id':'c','host_cmd':'bad'}),dict(type='lite_tool_v1',name=[]),dict(type='host_exec',command='bad')]:
                    self.assertIn(self.ipc(owner.config.socket_path,value).get('error'),('operation_not_allowed','invalid_arguments'),'L02_IPC_INTERNAL_SIDE_EFFECTS_ZERO')
                self.assertEqual(calls,[],'L02_IPC_INTERNAL_SIDE_EFFECTS_ZERO')

    def test_shim_rejects_internal_before_ipc_business(self):
        calls=[]
        def response(**kw):return SimpleNamespace(**kw)
        req=SimpleNamespace(id=1,method='tools/call',params={'name':'heartbeat_report','arguments':{}})
        result=lite_shim.dispatch(req,response,lambda *a,**kw:calls.append(a)or{})
        self.assertTrue(result.result['isError'],'L02_SHIM_INTERNAL_CALLS_ZERO');self.assertEqual(calls,[],'L02_SHIM_INTERNAL_CALLS_ZERO')

    def test_real_stdio_five_tools_and_l04_not_ready(self):
        with Provider()as p,IdentityOwner(p.config(self.home))as owner:
            owner.save(token())
            with LocalBroker(owner):
                config=owner.mcp_config(sys.executable);env=owner.child_environment({'PATH':os.environ['PATH'],'HOME':str(self.home)})
                messages=[dict(jsonrpc='2.0',id=1,method='tools/list',params={}),dict(jsonrpc='2.0',id=2,method='tools/call',params={'name':'list_online','arguments':{}}),dict(jsonrpc='2.0',id=3,method='tools/call',params={'name':'heartbeat_report','arguments':{}})]
                result=subprocess.run([config['command'],*config['args']],input=''.join(json.dumps(x)+'\n'for x in messages),env=env,capture_output=True,text=True,timeout=10)
                self.assertEqual(result.returncode,0,result.stderr)
                replies=[json.loads(x)for x in result.stdout.splitlines()];self.assertEqual(set(x['name']for x in replies[0]['result']['tools']),set(SCOPES)|{'lite_status'})
                self.assertIn('component_not_ready',json.dumps(replies[1]));self.assertTrue(replies[2]['result']['isError'])
                self.assertNotIn(FAKE_BEARER,result.stdout+result.stderr);self.assertEqual(p.calls,[])

    def test_owner_transport_only_and_reflection_blocked(self):
        with Provider()as p,IdentityOwner(p.config(self.home))as owner:
            owner.save(token());transport=ExternalTransport(owner)
            with LocalBroker(owner,transport.call):
                request=dict(type='lite_tool_v1',name='list_online',arguments={})
                self.assertTrue(self.ipc(owner.config.socket_path,request)['ok']);self.assertEqual(p.calls[0][1],'Bearer '+FAKE_BEARER)
                p.reflect=True;result=self.ipc(owner.config.socket_path,request)
                self.assertEqual(result['error'],'credential_in_response');self.assertNotIn(FAKE_BEARER,json.dumps(result))

    def test_external_entry_never_internal_setup_or_hooks(self):
        env={'PATH':os.environ['PATH'],'HOME':str(self.home),'PYTHONPATH':str(ROOT),'SH_PROFILE':'external'}
        for args in [['--status'],['--desktop-stop-hook'],['--setup']]:
            result=subprocess.run([sys.executable,'-m','sessionhelper',*args],env=env,cwd=self.home,capture_output=True,text=True,timeout=10)
            self.assertNotEqual(result.returncode,0);self.assertNotIn('SH_SECRET',result.stdout+result.stderr);self.assertFalse((self.home/'.dingwei').exists())
        env['SH_PROFILE']='unsupported'
        result=subprocess.run([sys.executable,'-m','sessionhelper','--version'],env=env,capture_output=True,text=True,timeout=5)
        self.assertNotEqual(result.returncode,0)

if __name__=='__main__':unittest.main()
