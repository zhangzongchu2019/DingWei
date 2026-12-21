import json
import os
import stat
import time
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch

from sessionhelper.kimiDriver import KimiProtocolDriver


class KimiDriverTest(unittest.TestCase):
    def test_tool_json_resume_and_idempotence(self):
        with TemporaryDirectory() as directory, patch.dict(os.environ, {"KIMI_API_KEY": "fixture-key"}):
            root = Path(directory)
            node = root / "node-fixture"
            node.write_text(
                "#!/usr/bin/env python3\n"
                "import json,sys,pathlib\n"
                "root=pathlib.Path(__file__).parent\n"
                "body=sys.stdin.read()\n"
                "with (root/'calls.jsonl').open('a') as out: out.write(json.dumps({'body':body,'args':sys.argv[1:]})+'\\n')\n"
                "print(json.dumps({'role':'assistant','tool_calls':[{'id':'call-1','type':'function','function':{'name':'Read','arguments':'{\\\"path\\\":\\\"/etc/hostname\\\"}'}}]}),flush=True)\n"
                "print(json.dumps({'role':'tool','tool_call_id':'call-1','content':'fixture-host'}),flush=True)\n"
                "print(json.dumps({'role':'assistant','content':'reply:'+body}),flush=True)\n"
                "print(json.dumps({'role':'meta','type':'session.resume_hint','session_id':'session-one'}),flush=True)\n"
            )
            node.chmod(node.stat().st_mode | stat.S_IXUSR)
            wrapper = root / "wrapper.mjs"
            wrapper.touch()
            cli = root / "kimi"
            cli.write_text("#!/bin/sh\n")
            cli.chmod(cli.stat().st_mode | stat.S_IXUSR)
            driver = KimiProtocolDriver(store_path=str(root / "ledger.db"), cwd=str(root),
                                        binary=str(cli), node=str(node), wrapper=str(wrapper),
                                        model="kimi-k3.1-pro", base_url="https://example.test/v1")
            driver.start()
            self.assertEqual(driver.deliver("one", "first").state, "processing")
            deadline = time.monotonic() + 5
            while driver.poll_receipt("one").state == "processing" and time.monotonic() < deadline:
                time.sleep(.02)
            self.assertEqual(driver.poll_receipt("one").state, "done")
            self.assertEqual(driver.deliver("one", "first").state, "done")
            while driver.deliver("two", "second").state == "queued" and time.monotonic() < deadline:
                time.sleep(.02)
            while driver.poll_receipt("two").state == "processing" and time.monotonic() < deadline:
                time.sleep(.02)
            self.assertEqual(driver.poll_receipt("two").state, "done")
            calls = [json.loads(line) for line in (root / "calls.jsonl").read_text().splitlines()]
            self.assertEqual(len(calls), 2)
            self.assertNotIn("first", calls[0]["args"])
            self.assertEqual(calls[1]["args"][-2:], ["--session", "session-one"])
            self.assertEqual([ev.data["input"] for ev in driver._events if ev.kind == "tool_call"],
                             [{"path": "/etc/hostname"}] * 2)
            self.assertEqual(len([ev for ev in driver._events if ev.kind == "tool_result"]), 2)
            driver.stop()
