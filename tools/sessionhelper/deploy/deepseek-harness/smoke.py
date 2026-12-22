"""在隔离状态目录验证真实 Harness 续接和原生事件，不向队友发送消息。"""
import argparse
import json
from pathlib import Path
import socket
import tempfile
import threading
import time

from sessionhelper.deepseekDriver import DeepSeekHarnessDriver
from sessionhelper.deepseek_profile import write_profile

parser=argparse.ArgumentParser()
parser.add_argument('--state',required=True)
parser.add_argument('--dsh',required=True)
parser.add_argument('--ipc',default='')
parser.add_argument('--fixture-ipc',action='store_true')
args=parser.parse_args()
state=Path(args.state)
if (state/'ledger.sqlite').exists():
    raise SystemExit('Use a fresh smoke state directory')
fixture = tempfile.TemporaryDirectory(prefix='dsh-ipc-') if args.fixture_ipc else None
requests = []
server = None
if fixture:
    args.ipc = str(Path(fixture.name)/'ipc.sock')
    server = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    server.bind(args.ipc); server.listen(); server.settimeout(150)
    def serve():
        try:
            connection, _ = server.accept()
            with connection:
                data = b''
                while b'\n' not in data:
                    data += connection.recv(4096)
                    if len(data)>65536: raise ValueError('fixture_request_too_large')
                request = json.loads(data)
                requests.append(request)
                ok = request.get('type')=='delivery_status_v1'
                connection.sendall((json.dumps({'ok':ok,'outcome':{'marker':'IPC_FIXTURE_OK'}})+'\n').encode())
        except (OSError, ValueError):
            pass
    threading.Thread(target=serve,daemon=True).start()
overlay=write_profile(state,ipc_sock=args.ipc)
driver=DeepSeekHarnessDriver(store_path=str(state/'ledger.sqlite'),cwd=str(Path.cwd()),
                            cmd=[args.dsh],timeout=120,patch_path=overlay)
try:
    cases = [
        ('first','Remember the token TIMER_DSH_NATIVE_742. Reply exactly READY. Do not use tools.','READY'),
        ('resume','What token did I ask you to remember? Reply with only that token. Do not use tools.','TIMER_DSH_NATIVE_742')]
    if fixture:
        cases.append(('mcp','Call only the DingWei dw_delivery_status tool with delivery_id dw-dlv_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa. This is an isolated local test fixture. Reply with only its marker value. Do not use shell or send messages.','IPC_FIXTURE_OK'))
    for ident,prompt,expected in cases:
        driver.deliver(ident,prompt)
        deadline=time.monotonic()+130
        seen={}
        while time.monotonic()<deadline:
            for event in driver.events():
                if event.delivery_id==ident: seen[event.cursor]=event
            receipt=driver.poll_receipt(ident)
            if receipt.state in ('done','failed','unknown'): break
            time.sleep(.1)
        text=''.join(e.text for e in seen.values() if e.kind=='assistant_text')
        ok=receipt.state=='done' and text.strip()==expected
        print(json.dumps({'case':ident,'state':receipt.state,'detail':receipt.detail,'answer_match':ok,
                          'native_terminal':driver.native_terminal_time(ident) is not None}),flush=True)
        if not ok: raise SystemExit(1)
        if ident=='mcp':
            tool_events=[e for e in seen.values() if e.kind=='tool_call']
            passed=bool(requests and any(e.data.get('input') for e in tool_events)
                        and any(e.data.get('result') for e in tool_events))
            print(json.dumps({'ipc_request_received':bool(requests),'tool_json_complete':passed}),flush=True)
            if not passed: raise SystemExit(1)
finally:
    driver.stop()
    if server: server.close()
    if fixture: fixture.cleanup()
