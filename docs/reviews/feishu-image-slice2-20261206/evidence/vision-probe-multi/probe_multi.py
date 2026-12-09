import base64, hashlib, json, os, queue, subprocess, sys, threading, time, types, uuid

ROOT = "/home/is3/dw-feishu-s2impl"
sys.path.insert(0, os.path.join(ROOT, "tools/sessionhelper"))
from sessionhelper import feishu_media
from sessionhelper.claudeDriver import ClaudeProtocolDriver, CLAUDE_FRAME_BUDGET
from sessionhelper.codexDriver import CodexProtocolDriver
from sessionhelper.driver_adapter import DriverAdapter
from PIL import Image, ImageDraw, ImageFont

BASE = "/tmp/qw-s2-vision"
IMG = os.path.join(BASE, "img"); WORK = os.path.join(BASE, "work")
CHOME = os.path.join(BASE, "codex-home"); TMP = os.path.join(BASE, "tmp")
for d in (IMG, WORK, CHOME, TMP):
    os.makedirs(d, exist_ok=True)

CODEX_BIN = "/home/is3/.codex-qwen38maxkhovvob4/packages/app-server-daemon/releases/0.174.0-x86_64-unknown-linux-musl/bin/codex"
CLAUDE_BIN = "/usr/local/bin/claude"
PROMPT = ("Two images are attached in order. Read the marker string printed in each image. "
          "Output only the two marker strings separated by a comma in attachment order, nothing else. "
          "If no image is attached, output NOIMAGE.")

def own_key():
    for entry in open('/proc/1482995/environ', 'rb').read().split(b'\0'):
        if entry.startswith(b'QWEN_API_KEY='):
            return entry.split(b'=', 1)[1].decode()
    raise SystemExit('no own key')

def make_image(marker):
    img = Image.new('RGB', (640, 200), 'white')
    d = ImageDraw.Draw(img)
    try:
        f = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", 64)
    except Exception:
        f = ImageFont.load_default()
    d.text((40, 60), marker, fill='black', font=f)
    p = os.path.join(IMG, f"multi-{marker}.png")
    img.save(p)
    return p, hashlib.sha256(open(p, 'rb').read()).hexdigest(), os.path.getsize(p)

def make_records():
    markers, records = [], []
    for pos in (1, 2):
        marker = uuid.uuid4().hex[:8].upper()
        path, sha, size = make_image(marker)
        markers.append(marker)
        records.append({"position": pos, "asset_id": f"probe-asset-{marker}", "path": path,
                        "cache_root": IMG, "sha256": sha, "media_type": "image/png",
                        "size": size, "width": 640, "height": 200})
    return markers, records

def fit_measure(text, records):
    stub = types.SimpleNamespace(driver=types.SimpleNamespace(feishu_frame_budget=CLAUDE_FRAME_BUDGET))
    cmd = types.SimpleNamespace(text=text)
    failures = []
    fitted = DriverAdapter._fit_media_frame_prefix(stub, cmd, list(records), failures)
    used = 64 + 6 * len(text.encode("utf-8"))
    needs = [4 * ((int(r["size"]) + 2) // 3) + 128 for r in records]
    return {"budget": CLAUDE_FRAME_BUDGET, "text_used": used, "per_part_need": needs,
            "total_need": used + sum(needs), "fitted_positions": [r["position"] for r in fitted],
            "failures": failures}

def helper_frames(text, records):
    blocks, berr = ClaudeProtocolDriver._image_blocks(None, text, records)
    inputs, ierr = CodexProtocolDriver._local_image_inputs(None, records)
    return blocks, berr, inputs, ierr

class RPC:
    def __init__(self, key):
        env = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'HOME': CHOME, 'CODEX_HOME': CHOME,
               'QWEN_API_KEY': key, 'TMPDIR': TMP, 'PYTHONUTF8': '1',
               'SH_SESSION_NAME': f's2imgprobe-{os.getpid()}', 'OPENAI_LOG': 'error'}
        self.p = subprocess.Popen([CODEX_BIN, 'app-server', '--stdio'], cwd=WORK, env=env,
                                  stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                  text=True, bufsize=1)
        self.q = queue.Queue(); self.id = 0; self.lock = threading.Lock(); self.notes = []
        threading.Thread(target=self._read, daemon=True).start()
        threading.Thread(target=self._err, daemon=True).start()
    def _read(self):
        for line in self.p.stdout:
            line = line.strip()
            if not line: continue
            try: m = json.loads(line)
            except Exception: continue
            self.q.put(m)
    def _err(self):
        for line in self.p.stderr: pass
    def request(self, method, params, timeout=120):
        with self.lock:
            self.id += 1; i = self.id
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": i, "method": method, "params": params}) + "\n")
        self.p.stdin.flush()
        end = time.time() + timeout
        while time.time() < end:
            try: m = self.q.get(timeout=max(0.05, end - time.time()))
            except queue.Empty: break
            if m.get('id') == i:
                if 'error' in m: raise RuntimeError(f"{method} error: {m['error']}")
                return m.get('result', {})
            self.notes.append(m)
        raise TimeoutError(method)
    def notify(self, method, params=None):
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "method": method, "params": params or {}}) + "\n")
        self.p.stdin.flush()
    def drain(self, seconds):
        end = time.time() + seconds
        while time.time() < end:
            try: m = self.q.get(timeout=max(0.05, end - time.time()))
            except queue.Empty: break
            self.notes.append(m)
    def close(self):
        try: self.p.terminate(); self.p.wait(timeout=3)
        except Exception:
            try: self.p.kill()
            except Exception: pass

def codex_run(key, idx, with_images=True):
    markers, records = make_records()
    text = PROMPT
    fit = fit_measure(text, records)
    blocks, berr, inputs, ierr = helper_frames(text, records)
    out = {"idx": idx, "markers": markers, "with_images": with_images,
           "records_sha256": [r["sha256"] for r in records],
           "helper_fit": fit, "claude_blocks_err": berr, "codex_inputs_err": ierr,
           "claude_block_count": len(blocks or []), "codex_input_count": len(inputs or [])}
    rpc = RPC(key)
    try:
        rpc.request("initialize", {"clientInfo": {"name": "s2-vision-probe", "version": "0"},
                                   "capabilities": {"experimentalApi": True}}, timeout=20)
        rpc.notify("initialized")
        th = rpc.request("thread/start", {"cwd": WORK, "ephemeral": True, "approvalPolicy": "never",
                                          "sandbox": "read-only"}, timeout=30)
        tid = th["thread"]["id"]
        turn_input = [{"type": "text", "text": text}]
        if with_images:
            turn_input += inputs
        turn = rpc.request("turn/start", {"threadId": tid, "input": turn_input,
                                          "clientUserMessageId": uuid.uuid4().hex}, timeout=150)
        texts = []; completed = False; end = time.time() + 150
        rpc.drain(0.5)
        while time.time() < end and not completed:
            rpc.drain(1.0)
            for m in rpc.notes:
                meth = m.get('method')
                if meth == 'item/completed':
                    it = m.get('params', {}).get('item', {})
                    if it.get('type') == 'agentMessage':
                        texts.append(it.get('text', ''))
                if meth == 'turn/completed':
                    completed = True
                    turn_payload = m.get('params', {}).get('turn', {})
                    out["turn_status"] = turn_payload.get("status")
                    if turn_payload.get("error"):
                        out["turn_error"] = str(turn_payload.get("error"))[:300]
        joined = "\n".join(texts)
        out["turn_completed"] = completed
        out["agent_texts"] = texts
        out["model"] = turn.get('turn', {}).get('model') or th.get('thread', {}).get('model')
        if with_images:
            out["hit"] = all(mk in joined for mk in markers)
            out["order_correct"] = joined.find(markers[0]) < joined.find(markers[1]) if out["hit"] else False
        else:
            out["noimage_answer"] = "NOIMAGE" in joined
            out["leak"] = any(mk in joined for mk in markers)
    except Exception as e:
        out["error"] = repr(e)
        out["hit"] = False
    finally:
        rpc.close()
    return out

def claude_offline():
    markers, records = make_records()
    text = PROMPT
    fit = fit_measure(text, records)
    blocks, berr, inputs, ierr = helper_frames(text, records)
    out = {"markers": markers, "helper_fit": fit, "blocks_err": berr,
           "block_count": len(blocks or []),
           "block_media_types": [b["source"]["media_type"] for b in (blocks or [])],
           "block_data_sha256": [hashlib.sha256(base64.b64decode(b["source"]["data"])).hexdigest()
                                 for b in (blocks or [])],
           "expected_sha256": [r["sha256"] for r in records]}
    out["bytes_match"] = out["block_data_sha256"] == out["expected_sha256"]
    # integrity negative: tamper a scratch copy, real helper must refuse
    scratch = os.path.join(BASE, "scratch"); os.makedirs(scratch, exist_ok=True)
    tampered = []
    for r in records:
        data = bytearray(open(r["path"], "rb").read()); data[-1] ^= 0xFF
        p = os.path.join(scratch, os.path.basename(r["path"]))
        open(p, "wb").write(bytes(data))
        rr = dict(r); rr["path"] = p; rr["cache_root"] = scratch
        tampered.append(rr)
    _tb, terr = ClaudeProtocolDriver._image_blocks(None, text, tampered)
    out["tamper_refused"] = terr == "media_integrity_mismatch"
    # budget overflow negative: tiny budget, deterministic prefix, rest frame_budget
    stub = types.SimpleNamespace(driver=types.SimpleNamespace(feishu_frame_budget=2048))
    cmd = types.SimpleNamespace(text=text)
    failures = []
    fitted = DriverAdapter._fit_media_frame_prefix(stub, cmd, list(records), failures)
    out["overflow_fitted"] = [r["position"] for r in fitted]
    out["overflow_failures"] = failures
    return out

if __name__ == '__main__':
    key = own_key()
    ver = {}
    try:
        ver["claude"] = subprocess.run([CLAUDE_BIN, '--version'], capture_output=True, text=True, timeout=30).stdout.strip()
    except Exception as e:
        ver["claude"] = repr(e)
    try:
        ver["codex"] = subprocess.run([CODEX_BIN, '--version'], capture_output=True, text=True, timeout=30).stdout.strip()
    except Exception as e:
        ver["codex"] = repr(e)
    offline = claude_offline()
    runs = [codex_run(key, i, True) for i in range(2)]
    neg = codex_run(key, 99, False)
    summary = {"probe": "s2-multi-image", "versions": ver, "codex_bin": CODEX_BIN,
               "claude_live": "NOT_RUN own login state unavailable (no credentials in own HOME; slice1 lead ruling: Codex first, Claude seat arranged by lead)",
               "claude_helper_path_offline": offline,
               "codex_runs": runs, "codex_negative_control": neg,
               "codex_hits": sum(1 for r in runs if r.get("hit")), "n": len(runs)}
    open(os.path.join(BASE, 'multi-result.json'), 'w').write(json.dumps(summary, ensure_ascii=False, indent=2))
    print(json.dumps({"codex_hits": summary["codex_hits"], "n": summary["n"],
                      "neg_noimage": neg.get("noimage_answer"), "neg_leak": neg.get("leak"),
                      "offline_blocks": offline.get("block_count"), "offline_bytes_match": offline.get("bytes_match"),
                      "tamper_refused": offline.get("tamper_refused"),
                      "errors": [r.get("error") for r in runs if r.get("error")]}, ensure_ascii=False))
