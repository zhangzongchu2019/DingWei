import importlib.util
import json
import os
from pathlib import Path
import sqlite3
import sys
import socket
import tempfile
import threading
import unittest
from unittest.mock import patch

spec=importlib.util.spec_from_file_location('scheduler',Path(__file__).parents[1]/'scheduler.py')
s=importlib.util.module_from_spec(spec);spec.loader.exec_module(s)


class FakeSender:
    def __init__(self,outcome='accepted'):
        self.calls=[];self.outcome=outcome
    def invoke(self,row,status=False):
        self.calls.append((row['request_id'],row['target'],status))
        return {'request_id':row['request_id'],'outcome':self.outcome,'phase':'hub_durable_queued','accepted_by':'hub'}


class Tests(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.root=Path(self.tmp.name);self.now=s.instant('2026-12-22T10:00:00Z')
        self.config={'version':1,'scheduler_id':'timer-main','sender':'timer.zzc','timezone':'America/Los_Angeles',
          'transport':{'python':sys.executable,'send_script':'/tmp/send.py','socket':'/tmp/timer.sock'},'tasks':[]}
        self.db=s.Scheduler(self.root/'state.sqlite');self.addCleanup(lambda:self.db.close())
        self.sender=FakeSender()
    def task(self,ident='a',target='alpha.zzc'):
        t={'id':ident,'enabled':True,'target':target,'message':'请检查任务进度。',
           'schedule':{'type':'interval','seconds':60,'anchor':s.iso(self.now+10)}}
        self.config['tasks'].append(t);return t
    def run_at(self,delta):self.db.tick(self.config,self.now+delta,self.sender)
    def test_independent_agents_and_restart_no_duplicate(self):
        self.task();self.task('b','beta.zzc');self.run_at(0);self.run_at(10)
        self.assertEqual({x[1] for x in self.sender.calls},{'alpha.zzc','beta.zzc'})
        self.assertEqual(len({x[0] for x in self.sender.calls}),2)
        self.db.close();self.db=s.Scheduler(self.root/'state.sqlite');self.run_at(11)
        self.assertEqual(len(self.sender.calls),2)
        self.assertTrue(all(x['state']=='accepted' for x in self.db.status()))
    def test_unknown_checks_original_request_never_resends(self):
        self.task();self.run_at(0);self.sender.outcome='unknown';self.run_at(10)
        original=self.sender.calls[0][0]
        self.run_at(40);self.run_at(70)
        self.assertTrue(all(rid==original for rid,_,_ in self.sender.calls))
        self.assertEqual(sum(not status for _,_,status in self.sender.calls),1)
        self.assertIn('skipped',{x['state'] for x in self.db.status()})
    def test_crash_after_submit_only_queries(self):
        self.task();self.run_at(0);self.run_at(10)
        self.db.db.execute("UPDATE runs SET state='submitting'")
        self.db.close();self.db=s.Scheduler(self.root/'state.sqlite');self.run_at(11)
        self.assertEqual([x[2] for x in self.sender.calls],[False,True])
        self.assertEqual(self.db.status()[0]['state'],'accepted')
    def test_overdue_skipped_and_initial_start_does_not_backfill(self):
        task=self.task();task['misfire_grace_seconds']=5
        self.run_at(0);self.run_at(200)
        self.assertEqual(self.sender.calls,[])
        self.assertEqual(self.db.status()[0]['state'],'skipped')
        task['id']='new';self.run_at(210)
        self.assertEqual(self.sender.calls,[])
    def test_disabled_tasks_are_not_sent(self):
        task=self.task();self.run_at(0);task['enabled']=False;self.run_at(10)
        self.assertEqual(self.sender.calls,[])
        self.assertEqual(self.db.db.execute('SELECT count(*) FROM tasks').fetchone()[0],0)
    def test_one_time_runs_once(self):
        task=self.task();task['schedule']={'type':'once','at':s.iso(self.now+10)}
        self.run_at(0);self.run_at(10);self.run_at(10000)
        self.assertEqual(len(self.sender.calls),1)
    def test_daily_dst_missing_skips_and_repeat_only_once(self):
        task=self.task();task['schedule']={'type':'daily','times':['02:30']}
        self.assertEqual(s.iso(s.next_at(task,self.config,s.instant('2026-03-08T08:00:00Z'))),'2026-03-09T09:30:00Z')
        task['schedule']['times']=['01:30']
        first=s.next_at(task,self.config,s.instant('2026-11-01T07:00:00Z'))
        self.assertEqual(s.iso(first),'2026-11-01T08:30:00Z')
        self.assertEqual(s.iso(s.next_at(task,self.config,first)),'2026-11-02T09:30:00Z')
    def test_configuration_validation(self):
        self.task();s.validate(self.config)
        self.config['tasks'][0]['schedule']['anchor']='2026-12-22T10:00:00'
        with self.assertRaises(ValueError):s.validate(self.config)
        self.config['tasks'][0]['schedule']={'type':'daily','times':['25:00']}
        with self.assertRaises(ValueError):s.validate(self.config)
    def test_two_daemons_cannot_share_database(self):
        with s.owner(self.root/'state.sqlite'):
            with self.assertRaises(BlockingIOError):
                with s.owner(self.root/'state.sqlite'):pass
    def test_malformed_config_fields_fail_validation_cleanly(self):
        self.task()
        for field,value in [('transport',None),('schedule',[]),('anchor',123)]:
            config=json.loads(json.dumps(self.config))
            if field=='transport':config[field]=value
            elif field=='schedule':config['tasks'][0][field]=value
            else:config['tasks'][0]['schedule'][field]=value
            with self.subTest(field=field),self.assertRaises(ValueError):s.validate(config)
    def test_unknown_does_not_block_other_agent(self):
        self.task();self.task('b','beta.zzc');self.run_at(0)
        class Mixed(FakeSender):
            def invoke(self,row,status=False):
                self.outcome='unknown' if row['task_id']=='a' else 'accepted'
                return super().invoke(row,status)
        self.sender=Mixed();self.run_at(10);self.run_at(70)
        self.assertEqual(sum(target=='beta.zzc' and not status for _,target,status in self.sender.calls),2)
    def test_recovered_pending_unknown_blocks_next_pending(self):
        self.task();self.run_at(0)
        self.db.tick(self.config,self.now+10,self.sender,stopping=lambda:True)
        self.assertEqual(self.sender.calls,[])
        self.sender.outcome='unknown';self.run_at(70)
        self.assertEqual(len(self.sender.calls),1)
        self.assertEqual({r['state'] for r in self.db.status()},{'unknown','skipped'})
    def test_stop_during_send_prevents_remaining_submissions(self):
        self.task();self.task('b','beta.zzc');self.run_at(0)
        self.db.tick(self.config,self.now+10,self.sender,stopping=lambda:bool(self.sender.calls))
        self.assertEqual(len(self.sender.calls),1)
        self.assertEqual({r['state'] for r in self.db.status()},{'accepted','pending'})
    def test_actual_subprocess_json_request_and_body(self):
        script=self.root/'send.py'
        script.write_text("import sys,json\nfrom pathlib import Path\na=sys.argv;rid=a[a.index('--request-id')+1]\nbody=Path(a[a.index('--file')+1]).read_text()\nassert body=='secret body'\nprint(json.dumps({'request_id':rid,'outcome':'accepted','phase':'local_queued','accepted_by':'local_helper','source_message_id':'a'*32}))\n")
        self.config['transport']['send_script']=str(script)
        row={'request_id':'timer_test','body':'secret body','target':'alpha.zzc'}
        result=s.Sender(self.config).invoke(row)
        self.assertEqual(result['outcome'],'accepted')
        script.write_text("print('{\"outcome\":\"accepted\",\"request_id\":\"wrong\"}')")
        self.assertEqual(s.Sender(self.config).invoke(row)['outcome'],'unknown')
    def test_real_send_script_uses_fixture_socket(self):
        endpoint=str(self.root/'ipc.sock')
        server=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM)
        server.bind(endpoint);server.listen();server.settimeout(5)
        self.addCleanup(server.close)
        received=[]
        def serve():
            connection,_=server.accept()
            with connection:
                data=b''
                while b'\n' not in data:data+=connection.recv(4096)
                request=json.loads(data);received.append(request)
                out={'outcome':'accepted','phase':'hub_durable_queued','accepted_by':'hub',
                     'request_id':request['request_id'],'source_message_id':'a'*32,'delivery_id':'dw-dlv_'+'b'*32}
                connection.sendall((json.dumps({'ok':True,'outcome':out})+'\n').encode())
        worker=threading.Thread(target=serve,daemon=True);worker.start()
        self.config['transport'].update(socket=endpoint,send_script=str(Path(__file__).resolve().parents[3]/'tools/sessionhelper/sessionhelper/send_dingwei.py'))
        with patch.dict(os.environ,HOME=str(self.root)):
            out=s.Sender(self.config).invoke({'request_id':'timer_fixture','target':'alpha.zzc','body':'fixture only'})
        worker.join(5)
        self.assertEqual(out['outcome'],'accepted')
        self.assertEqual(received[0]['to'],'alpha.zzc')
        self.assertEqual(received[0]['body'],'fixture only')
        self.assertEqual(received[0]['request_id'],'timer_fixture')

if __name__=='__main__':unittest.main()
