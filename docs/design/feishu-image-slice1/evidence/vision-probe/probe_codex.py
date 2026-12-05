import json, os, subprocess, threading, time, uuid, sys, queue, hashlib
from PIL import Image, ImageDraw, ImageFont

BIN="/home/is3/.codex-qwen38maxkhovvob4/packages/app-server-daemon/releases/0.173.0-x86_64-unknown-linux-musl/bin/codex"
HOME="/tmp/qwen-imgprobe/codex-home"
WORK="/tmp/qwen-imgprobe/work"
IMGDIR="/tmp/qwen-imgprobe/img"

# read my own seat key from my own app-server proc env (never printed)
def own_key():
    for e in open('/proc/730301/environ','rb').read().split(b'\0'):
        if e.startswith(b'QWEN_API_KEY='):
            return e.split(b'=',1)[1].decode()
    raise SystemExit('no own key')
KEY=own_key()

def make_image(marker):
    img=Image.new('RGB',(640,200),'white')
    d=ImageDraw.Draw(img)
    try:
        f=ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",64)
        fs=ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",24)
    except Exception:
        f=ImageFont.load_default(); fs=f
    d.text((40,60),marker,fill='black',font=f)
    d.text((40,150),"reference grid 7x3 sample",fill='gray',font=fs)
    p=os.path.join(IMGDIR,f"marker-{marker}.png")
    img.save(p)
    return p, hashlib.sha256(open(p,'rb').read()).hexdigest()

class RPC:
    def __init__(self):
        env={'PATH':'/usr/local/bin:/usr/bin:/bin','HOME':HOME,'CODEX_HOME':HOME,
             'QWEN_API_KEY':KEY,'TMPDIR':'/tmp/qwen-imgprobe/tmp','PYTHONUTF8':'1',
             'SH_SESSION_NAME':f'imgprobe-{os.getpid()}','OPENAI_LOG':'error'}
        self.p=subprocess.Popen([BIN,'app-server','--stdio'],cwd=WORK,env=env,
            stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,bufsize=1)
        self.q=queue.Queue(); self.id=0; self.lock=threading.Lock()
        self.notes=[]
        threading.Thread(target=self._read,daemon=True).start()
        threading.Thread(target=self._err,daemon=True).start()
    def _read(self):
        for line in self.p.stdout:
            line=line.strip()
            if not line: continue
            try: m=json.loads(line)
            except Exception: continue
            self.q.put(m)
    def _err(self):
        for line in self.p.stderr:
            pass
    def request(self,method,params,timeout=120):
        with self.lock:
            self.id+=1; i=self.id
        self.p.stdin.write(json.dumps({"jsonrpc":"2.0","id":i,"method":method,"params":params})+"\n")
        self.p.stdin.flush()
        end=time.time()+timeout
        while time.time()<end:
            try: m=self.q.get(timeout=end-time.time())
            except queue.Empty: break
            if m.get('id')==i:
                if 'error' in m: raise RuntimeError(f"{method} error: {m['error']}")
                return m.get('result',{})
            else:
                self.notes.append(m)
        raise TimeoutError(method)
    def notify(self,method,params=None):
        self.p.stdin.write(json.dumps({"jsonrpc":"2.0","method":method,"params":params or {}})+"\n")
        self.p.stdin.flush()
    def drain(self,seconds):
        end=time.time()+seconds
        while time.time()<end:
            try: m=self.q.get(timeout=max(0.05,end-time.time()))
            except queue.Empty: break
            self.notes.append(m)
    def close(self):
        try: self.p.terminate(); self.p.wait(timeout=3)
        except Exception:
            try: self.p.kill()
            except Exception: pass

def run_once(idx):
    marker=uuid.uuid4().hex[:8].upper()
    path,sha=make_image(marker)
    rpc=RPC()
    out={"idx":idx,"marker":marker,"image_sha256":sha,"image":path,"size":[640,200]}
    try:
        rpc.request("initialize",{"clientInfo":{"name":"img-vision-probe","version":"0"},"capabilities":{"experimentalApi":True}},timeout=20)
        rpc.notify("initialized")
        th=rpc.request("thread/start",{"cwd":WORK,"ephemeral":True,"approvalPolicy":"never","sandbox":"read-only"},timeout=30)
        tid=th["thread"]["id"]
        prompt="Read the marker string printed in the attached image. Output only that exact marker string, nothing else."
        turn=rpc.request("turn/start",{"threadId":tid,"input":[{"type":"text","text":prompt},{"type":"localImage","path":path}],"clientUserMessageId":uuid.uuid4().hex},timeout=150)
        # collect until turn/completed
        texts=[]; completed=False; end=time.time()+150
        rpc.drain(0.5)
        while time.time()<end and not completed:
            rpc.drain(1.0)
            for m in rpc.notes:
                meth=m.get('method')
                if meth=='item/completed':
                    it=m.get('params',{}).get('item',{})
                    if it.get('type')=='agentMessage':
                        texts.append(it.get('text',''))
                if meth=='turn/completed':
                    completed=True
        out["turn_completed"]=completed
        out["agent_texts"]=texts
        joined="\n".join(texts)
        out["hit"]=marker in joined
        out["model"]=turn.get('turn',{}).get('model') or th.get('thread',{}).get('model')
    except Exception as e:
        out["error"]=repr(e)
        out["hit"]=False
    finally:
        rpc.close()
    return out

if __name__=='__main__':
    n=int(sys.argv[1]) if len(sys.argv)>1 else 3
    res=[run_once(i) for i in range(n)]
    # negative control: text-only, no image
    marker=uuid.uuid4().hex[:8].upper()
    rpc=RPC(); neg={"marker":marker}
    try:
        rpc.request("initialize",{"clientInfo":{"name":"img-vision-probe","version":"0"},"capabilities":{"experimentalApi":True}},timeout=20)
        rpc.notify("initialized")
        th=rpc.request("thread/start",{"cwd":WORK,"ephemeral":True,"approvalPolicy":"never","sandbox":"read-only"},timeout=30)
        tid=th["thread"]["id"]
        rpc.request("turn/start",{"threadId":tid,"input":[{"type":"text","text":"Read the marker string printed in the attached image. Output only that exact marker string, nothing else."}],"clientUserMessageId":uuid.uuid4().hex},timeout=120)
        texts=[]; completed=False; end=time.time()+120; rpc.drain(0.5)
        while time.time()<end and not completed:
            rpc.drain(1.0)
            for m in rpc.notes:
                if m.get('method')=='item/completed' and m.get('params',{}).get('item',{}).get('type')=='agentMessage':
                    texts.append(m['params']['item'].get('text',''))
                if m.get('method')=='turn/completed': completed=True
        neg["agent_texts"]=texts; neg["leak"]=marker in "\n".join(texts); neg["completed"]=completed
    except Exception as e:
        neg["error"]=repr(e); neg["leak"]=False
    finally:
        rpc.close()
    summary={"driver":"codex","bin":BIN,"runs":res,"negative_control":neg,
             "hits":sum(1 for r in res if r.get("hit")),"n":n}
    open('/tmp/qwen-imgprobe/codex-result.json','w').write(json.dumps(summary,ensure_ascii=False,indent=2))
    print(json.dumps({"hits":summary["hits"],"n":n,"neg_leak":neg.get("leak"),
                      "errors":[r.get("error") for r in res if r.get("error")],
                      "sample_texts":[ (r.get("agent_texts") or [""])[-1][:120] for r in res]},ensure_ascii=False))
