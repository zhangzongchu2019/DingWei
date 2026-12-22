"""在隔离状态目录验证真实 Harness 续接和原生事件，不向队友发送消息。"""
import argparse
import json
from pathlib import Path
import time

from sessionhelper.deepseekDriver import DeepSeekHarnessDriver
from sessionhelper.deepseek_profile import write_profile

parser=argparse.ArgumentParser()
parser.add_argument('--state',required=True)
parser.add_argument('--dsh',required=True)
parser.add_argument('--ipc',default='')
args=parser.parse_args()
state=Path(args.state)
if (state/'ledger.sqlite').exists():
    raise SystemExit('Use a fresh smoke state directory')
overlay=write_profile(state,ipc_sock=args.ipc)
driver=DeepSeekHarnessDriver(store_path=str(state/'ledger.sqlite'),cwd=str(Path.cwd()),
                            cmd=[args.dsh],timeout=120,patch_path=overlay)
try:
    for ident,prompt,expected in [
        ('first','Remember the token TIMER_DSH_NATIVE_742. Reply exactly READY. Do not use tools.','READY'),
        ('resume','What token did I ask you to remember? Reply with only that token. Do not use tools.','TIMER_DSH_NATIVE_742')]:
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
finally:
    driver.stop()
