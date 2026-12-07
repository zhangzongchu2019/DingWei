"""A malformed native frame must not consume the reader's lifetime."""
import json
import os
from pathlib import Path
import sys
import tempfile
import time
import threading
import unittest
from unittest.mock import patch
from sessionhelper.claudeDriver import ClaudeProtocolDriver, _TurnState

FIXTURE = r'''
import json,sys,time
from pathlib import Path
frames=json.load(open(sys.argv[1]))
for line in sys.stdin:
    for frame in frames:
        print(json.dumps(frame),flush=True)
        if isinstance(frame,dict) and frame.get("isReplay"):
            while not Path(sys.argv[2]).exists():time.sleep(.005)
'''


class ClaudeReaderFramesTest(unittest.TestCase):
    def run_frames(self, frames):
        with tempfile.TemporaryDirectory(prefix='claude-frame-') as tmp:
            root = Path(tmp)
            fixture = root/'fixture.py'; fixture.write_text(FIXTURE)
            path = root/'frames.json'
            path.write_text(json.dumps([
                {'type':'user','isReplay':True,'message':{'content':[]}},
                *frames,
                {'type':'result','subtype':'success','is_error':False},
            ]))
            env = {'PATH': os.defpath, 'HOME': tmp,
                   'SH_MCP_IPC_SOCK': str(root/'ipc.sock')}
            with patch.dict(os.environ, env, clear=True):
                driver = ClaudeProtocolDriver(cmd=[sys.executable,str(fixture),str(path),str(root/'release')],
                    cwd=tmp,env=env,store_path=str(root/'ledger.db'))
                driver.start()
                try:
                    receipt = driver.deliver('fixture-delivery','ordinary input')
                    self.assertEqual(receipt.state,'accepted')
                    (root/'release').touch()
                    until=time.monotonic()+3
                    while time.monotonic()<until:
                        if driver._store.get('fixture-delivery').state=='done': break
                        time.sleep(.01)
                    self.assertEqual(driver._store.get('fixture-delivery').state,'done',
                        'real following result must complete delivery despite preceding frame')
                    self.assertTrue(driver._reader_thread.is_alive(),
                        'reader must remain alive after protocol frame')
                    return list(driver._history),driver._frame_errors
                finally:
                    driver.stop()
                    for pipe in (driver._proc.stdin, driver._proc.stdout, driver._proc.stderr):
                        if pipe is not None:pipe.close()

    def test_user_string_is_valid_not_an_admission(self):
        events, errors = self.run_frames([{'type':'user','message':{'content':'native summary'}}])
        self.assertEqual(errors,0,'native user string must be tolerated, not rejected')
        self.assertEqual([e.kind for e in events],['state_change'])

    def test_assistant_string_text_is_preserved(self):
        events, errors = self.run_frames([{'type':'assistant','message':{'content':'native text'}}])
        self.assertEqual(errors,0)
        self.assertEqual([e.text for e in events if e.kind=='assistant_text'],['native text'])

    def test_dict_and_mixed_lists(self):
        frames=[{'type':'user','message':{'content':{'type':'tool_result','tool_use_id':'a'}}},
            {'type':'user','message':{'content':['summary',None,3,[],{'type':'tool_result','tool_use_id':[]}]}},
            {'type':'assistant','message':{'content':{'type':'text','text':'dict text'}}},
            {'type':'assistant','message':{'content':[None,False,4,[], 'list text',
                {'type':'text','text':{}},{'type':'text','text':'block text'},
                {'type':'tool_use','id':[],'name':'fixture','input':{}}]}}]
        events,errors=self.run_frames(frames)
        self.assertEqual(errors,0)
        self.assertEqual([e.text for e in events if e.kind=='assistant_text'],
            ['dict text','list text','block text'])
        self.assertEqual(sum(e.kind=='tool_call' for e in events),1)

    def test_frame_exception_does_not_hide_next_result(self):
        # Known handler access fails on this shape; containment is independent
        # from normalization of valid user/assistant content.
        with self.assertLogs('claude-driver',level='WARNING') as logs:
            events,errors=self.run_frames([{'type':'stream_event','event':7}])
        self.assertEqual(errors,1)
        self.assertEqual(sum(e.data.get('change')=='turn_completed' for e in events),1)
        self.assertIn('error_type=AttributeError',' '.join(logs.output))
        self.assertNotIn('"event"',' '.join(logs.output))

    def test_unknown_shapes_then_result(self):
        events,errors=self.run_frames([None,[],7,{'type':'user','message':None},
            {'type':'assistant','message':{'content':44}}, {'type':'future_frame'}])
        self.assertEqual(errors,0)
        self.assertEqual([e.kind for e in events],['state_change'])

    def test_user_summary_does_not_create_ack(self):
        with tempfile.TemporaryDirectory() as tmp:
            driver=ClaudeProtocolDriver(store_path=str(Path(tmp)/'ledger.db'))
            active=_TurnState('d','t',threading.Event(),threading.Event())
            driver._active=active
            driver._handle_frame({'type':'user','message':{'content':'not an ACK'}})
            self.assertFalse(active.accepted.is_set())
            self.assertFalse(active.terminal_seen.is_set())
            self.assertIsNone(active.admitted_at)
            self.assertEqual(driver._history,[])

if __name__=='__main__':unittest.main(verbosity=2)
