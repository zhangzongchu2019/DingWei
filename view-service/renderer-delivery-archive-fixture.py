#!/usr/bin/env python3
"""S-C5-ARCHIVE 浏览器工装：按 Hub 逐事件序号语义发 SSE（id「<纪元>-<seq>」、after、ring 回放）。

事件形状与 Hub 真实投影逐字对齐：input_posted＝inputObservationEvent（terminal.go），
delivery_update＝deliveryUpdateEvent（terminal.go）；归档改写事件＝rewriteArchivedDeliveryReplay
（internal/m8/delivery_archive.go）的终态 archived 投影。

MODE：
  unknown           A/B 两笔 input_posted＋model_admission_unknown 更新，保持连接（基线：两件都在 unknown 明细）
  archived-replay   首连只发 input A（seq1）即断；重连（after=1）回放窗内 A 的更新已被 Hub 改写为 archived（同 seq2）
  archived-refresh  所有连接整份回放 archived ring（归档后刷新页面）
"""
import json, os, sys, time, threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

RENDERER = os.environ.get('RENDERER', os.path.join(os.path.dirname(os.path.abspath(__file__)), 'renderer-canary-sse.html'))
MODE = os.environ.get('MODE', 'unknown')
READONLY = os.environ.get('READONLY', '1') == '1'
TS_BASE = 1763000000000
DLV_A = 'dw-dlv_' + 'a' * 32
DLV_B = 'dw-dlv_' + 'b' * 32

LOCK = threading.Lock()
STATE = {'epoch': 'a1b2c3d4', 'connections': 0, 'afters': []}


def ts(seq):
    return TS_BASE + seq * 1000


def iso(seq):
    return time.strftime('%Y-%m-%dT%H:%M:%S', time.gmtime(ts(seq) / 1000)) + 'Z'


def input_posted(seq, dlv, msg, text):
    return {'schema_version': 'delivery.v2', 'kind': 'input_posted', 'message_id': msg,
            'delivery_id': dlv, 'stage': 'hub_received', 'payload': text,
            'source': {'kind': 'human', 'display_name': 'zzc', 'trust_decision': 'trusted'},
            'delivery': {'role': 'primary'}, 'copy_kind': '', 'cancellable': False,
            'updated_at': iso(seq), 'cursor': f'{seq:06d}', 'ts': ts(seq)}


def unknown_update(seq, dlv, msg):
    return {'schema_version': 'delivery.v2', 'kind': 'delivery_update', 'message_id': msg,
            'observed_delivery_id': dlv, 'delivery_stage': 'helper_received',
            'reason': 'model_admission_unknown', 'cancellable': False, 'interruptible': False,
            'updated_at': iso(seq), 'cursor': f'{seq:06d}', 'ts': ts(seq)}


def archived_update(seq, dlv, msg):
    return {'schema_version': 'delivery.v2', 'kind': 'delivery_update', 'message_id': msg,
            'observed_delivery_id': dlv, 'delivery_stage': 'archived', 'delivery_status': 'archived',
            'reason': 'archived_pre_upgrade', 'cancellable': False, 'interruptible': False,
            'updated_at': iso(seq), 'cursor': f'{seq:06d}', 'ts': ts(seq)}


def ring(archived):
    return [(1, input_posted(1, DLV_A, 'msg-a', '问题A')),
            (2, archived_update(2, DLV_A, 'msg-a') if archived else unknown_update(2, DLV_A, 'msg-a')),
            (3, input_posted(3, DLV_B, 'msg-b', '问题B')),
            (4, unknown_update(4, DLV_B, 'msg-b'))]


def select(epoch, events, after):
    if not after:
        return events, ''
    try:
        ae, aseq = after.split('-', 1)
        aseq = int(aseq)
    except ValueError:
        return events, ''
    if ae != epoch:
        return events, 'epoch_changed'
    return [(s, e) for s, e in events if s > aseq], ''


class H(BaseHTTPRequestHandler):
    protocol_version = 'HTTP/1.1'

    def log_message(self, *a):
        pass

    def _send(self, code, ctype, body):
        self.send_response(code)
        self.send_header('Content-Type', ctype)
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def _frame(self, seq, ev, epoch):
        self.wfile.write(f'id: {epoch}-{seq}\n'.encode() + b'data: ' + json.dumps(ev, ensure_ascii=False).encode() + b'\n\n')
        self.wfile.flush()

    def _close(self):
        self.close_connection = True
        try:
            self.wfile.flush()
            self.connection.shutdown(1)
        except Exception:
            pass

    def do_GET(self):
        u = urlparse(self.path)
        p = u.path
        if p in ('/', '/renderer'):
            return self._send(200, 'text/html; charset=utf-8', open(RENDERER, 'rb').read())
        if p.endswith('/status'):
            return self._send(200, 'application/json', json.dumps({
                'session': 'archive-smoke', 'state': 'running', 'readonly': READONLY, 'can_write': not READONLY,
                'auth_mode': 'legacy', 'owner': 'zzc', 'model': 'm', 'cost_total': 0, 'cost_last': 0, 'turns': 1}).encode())
        if p.endswith('/tasks'):
            return self._send(200, 'application/json', b'{}')
        if p.endswith('/history'):
            return self._send(404, 'text/plain', b'no history')
        if p.endswith('/probe'):
            with LOCK:
                return self._send(200, 'application/json', json.dumps({
                    'event_connections': STATE['connections'], 'afters': STATE['afters'], 'epoch': STATE['epoch']}).encode())
        if not p.endswith('/events'):
            return self._send(404, 'text/plain', b'nope')
        after = parse_qs(u.query).get('after', [''])[0]
        with LOCK:
            STATE['connections'] += 1
            n = STATE['connections']
            STATE['afters'].append(after)
            epoch = STATE['epoch']
        archived = MODE == 'archived-refresh' or (MODE == 'archived-replay' and n >= 2)
        events = ring(archived)
        self.send_response(200)
        self.send_header('Content-Type', 'text/event-stream')
        self.send_header('Cache-Control', 'no-cache')
        self.send_header('Connection', 'keep-alive')
        self.end_headers()
        self.wfile.flush()
        try:
            replay, gap = select(epoch, events, after)
            if MODE == 'archived-replay' and n == 1:
                replay = [(s, e) for s, e in replay if s < 2]
            if gap:
                self.wfile.write(f'event: replay_gap\ndata: {{"reason":"{gap}","epoch":"{epoch}"}}\n\n'.encode())
                self.wfile.flush()
            for s, e in replay:
                self._frame(s, e, epoch)
            if MODE == 'archived-replay' and n == 1:
                return self._close()
            time.sleep(30)
        except (BrokenPipeError, ConnectionResetError):
            pass

    def do_POST(self):
        n = int(self.headers.get('Content-Length') or 0)
        self.rfile.read(n)
        self._send(200, 'application/json', b'{"ok":true}')


if __name__ == '__main__':
    port = int(sys.argv[1]) if len(sys.argv) > 1 else 19403
    print('mode', MODE, flush=True)
    ThreadingHTTPServer(('127.0.0.1', port), H).serve_forever()
