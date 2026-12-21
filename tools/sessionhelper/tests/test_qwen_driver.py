import json
import stat
import time
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from sessionhelper.qwenDriver import QwenProtocolDriver


def test_qwen_headless_delivery_is_idempotent_and_resumes_exact_session(tmp_path):
    binary = tmp_path / "qwen-fixture"
    binary.write_text(
        "#!/usr/bin/env python3\n"
        "import json,sys,pathlib\n"
        "root=pathlib.Path(__file__).parent\n"
        "body=sys.stdin.read()\n"
        "with (root/'calls.jsonl').open('a') as out: out.write(json.dumps({'body':body,'args':sys.argv[1:]})+'\\n')\n"
        "print(json.dumps({'type':'system','session_id':'session-one'}),flush=True)\n"
        "print(json.dumps({'type':'assistant','session_id':'session-one','message':{'content':[{'type':'text','text':'reply:'+body}]}}),flush=True)\n"
        "print(json.dumps({'type':'assistant','session_id':'session-one','message':{'content':[{'type':'tool_use','id':'call-1','name':'read_file','input':{'file_path':'sample.txt'}}]}}),flush=True)\n"
        "print(json.dumps({'type':'user','session_id':'session-one','message':{'content':[{'type':'tool_result','tool_use_id':'call-1','is_error':False,'content':'sample contents'}]}}),flush=True)\n"
        "print(json.dumps({'type':'result','session_id':'session-one','terminal_reason':'completed','is_error':False}),flush=True)\n"
    )
    binary.chmod(binary.stat().st_mode | stat.S_IXUSR)
    store = str(tmp_path / "ledger.sqlite3")
    driver = QwenProtocolDriver(store_path=store, cwd=str(tmp_path), binary=str(binary), model="qwen4-max")
    driver.start()
    first = driver.deliver("envelope-1", "secret body")
    assert first.state == "processing" and first.source == "pipe"
    deadline = time.monotonic() + 5
    while driver.poll_receipt("envelope-1").state == "processing" and time.monotonic() < deadline:
        time.sleep(.02)
    assert driver.poll_receipt("envelope-1").state == "done"
    assert driver.deliver("envelope-1", "secret body").state == "done"
    second = driver.deliver("envelope-2", "follow up")
    while second.state == "queued" and time.monotonic() < deadline:
        time.sleep(.02)
        second = driver.deliver("envelope-2", "follow up")
    assert second.state == "processing"
    while driver.poll_receipt("envelope-2").state == "processing" and time.monotonic() < deadline:
        time.sleep(.02)
    assert driver.poll_receipt("envelope-2").state == "done"
    calls = [json.loads(line) for line in (tmp_path / "calls.jsonl").read_text().splitlines()]
    assert len(calls) == 2
    assert "secret body" not in calls[0]["args"]
    assert calls[1]["args"][-2:] == ["--resume", "session-one"]
    assert [event.text for event in driver._events if event.kind == "assistant_text"] == ["reply:secret body", "reply:follow up"]
    tool_events = [event for event in driver._events if event.kind == "tool_call"]
    assert tool_events[0].data["name"] == "read_file"
    assert tool_events[0].data["input"] == {"file_path": "sample.txt"}
    result_events = [event for event in driver._events if event.kind == "tool_result"]
    assert result_events[0].data["tool_use_id"] == "call-1"
    assert result_events[0].data["content"] == "sample contents"
    assert len(tool_events) == len(result_events) == 2
    driver.stop()
    restarted = QwenProtocolDriver(store_path=store, cwd=str(tmp_path), binary=str(binary))
    restarted.start()
    assert restarted.deliver("envelope-1", "secret body").state == "done"
    assert len((tmp_path / "calls.jsonl").read_text().splitlines()) == 2
    restarted.stop()


class QwenDriverTest(unittest.TestCase):
    def test_delivery_resume_and_idempotence(self):
        with TemporaryDirectory() as directory:
            test_qwen_headless_delivery_is_idempotent_and_resumes_exact_session(Path(directory))
