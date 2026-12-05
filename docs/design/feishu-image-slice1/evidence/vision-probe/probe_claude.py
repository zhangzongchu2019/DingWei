import json,os,subprocess,threading,time,uuid,queue,hashlib,base64
from PIL import Image,ImageDraw,ImageFont
BIN="/usr/local/bin/claude"; HOME="/tmp/qwen-imgprobe/claude-home"; WORK="/tmp/qwen-imgprobe/work"
marker=uuid.uuid4().hex[:8].upper()
img=Image.new('RGB',(640,200),'white'); d=ImageDraw.Draw(img)
try: f=ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",64)
except Exception: f=ImageFont.load_default()
d.text((40,60),marker,fill='black',font=f)
p=f"/tmp/qwen-imgprobe/img/claude-{marker}.png"; img.save(p)
b64=base64.b64encode(open(p,'rb').read()).decode()
env={'PATH':'/usr/local/bin:/usr/bin:/bin','HOME':HOME,'TMPDIR':'/tmp/qwen-imgprobe/tmp','PYTHONUTF8':'1'}
out={"driver":"claude","bin":BIN,"marker":marker,"image_sha256":hashlib.sha256(open(p,'rb').read()).hexdigest()}
try:
    proc=subprocess.Popen([BIN,'-p','--input-format','stream-json','--output-format','stream-json','--verbose','--replay-user-messages'],
        cwd=WORK,env=env,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,bufsize=1)
    frame={"type":"user","message":{"role":"user","content":[
        {"type":"text","text":"Read the marker string printed in the attached image. Output only that exact marker string, nothing else."},
        {"type":"image","source":{"type":"base64","media_type":"image/png","data":b64}}]}}
    proc.stdin.write(json.dumps(frame)+"\n"); proc.stdin.flush()
    lines=[]; end=time.time()+90
    def rd():
        for line in proc.stdout: lines.append(line.rstrip())
    t=threading.Thread(target=rd,daemon=True); t.start()
    err=[]
    def re_():
        for line in proc.stderr: err.append(line.rstrip())
    threading.Thread(target=re_,daemon=True).start()
    while time.time()<end and proc.poll() is None:
        time.sleep(0.5)
        if any('"type":"result"' in l for l in lines): break
    try: proc.terminate(); proc.wait(timeout=3)
    except Exception:
        try: proc.kill()
        except Exception: pass
    out["stdout"]=lines[:40]; out["stderr"]=err[:20]; out["rc"]=proc.returncode
    texts=[]
    for l in lines:
        try: m=json.loads(l)
        except Exception: continue
        if m.get('type')=='result': out["result"]=m.get('result') or m.get('subtype'); texts.append(str(m.get('result','')))
        if m.get('type')=='assistant':
            for c in m.get('message',{}).get('content',[]):
                if c.get('type')=='text': texts.append(c.get('text',''))
    out["hit"]=marker in "\n".join(texts)
except Exception as e:
    out["error"]=repr(e); out["hit"]=False
open('/tmp/qwen-imgprobe/claude-result.json','w').write(json.dumps(out,ensure_ascii=False,indent=2))
print(json.dumps({"hit":out.get("hit"),"rc":out.get("rc"),"error":out.get("error"),
                  "result":out.get("result"),"stderr":(out.get("stderr") or [])[:3],
                  "stdout_head":(out.get("stdout") or [])[:3]},ensure_ascii=False)[:600])
