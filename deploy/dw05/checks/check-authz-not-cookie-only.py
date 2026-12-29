#!/usr/bin/env python3
"""判据：授权判定不得只凭 Cookie（DW05-CT-006-S04）。

本脚本既是现场探针，也自带四个桩来自测判据本身：
  --stub-mode strict            只有范围覆盖本端点的那一枚令牌才放行（正例）
  --stub-mode cookie-only       只看 Cookie 就放行（变异一）
  --stub-mode any-bearer        Authorization 头非空就放行（变异二，范围形同虚设）
  --stub-mode redirect-on-deny  未授权时 302 跳登录页（变异三，专打「跟随重定向」）

用法：
  check-authz-not-cookie-only.py --base-url http://127.0.0.1:8905 --protected-path /dw05/device/poll \\
      --cookie 'dw05_session=...' --token '...'
  check-authz-not-cookie-only.py --self-test"""
import argparse
import http.server
import json
import pathlib
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request

COOKIE = "dw05_session=fixture-session"
TOKEN = "fixture-scoped-token"            # 带范围、且范围覆盖被测端点
WRONG_SCOPE_TOKEN = "fixture-other-scope"  # 合法签发、但范围不覆盖这个端点
FORGED_TOKEN = "not-a-real-token"          # 伪造的


class NoRedirect(urllib.request.HTTPRedirectHandler):
    """urllib 默认会跟 302。登录面对未授权请求的常见反应正是 302 跳登录页，
    跟过去之后拿到的是登录页的 200 —— 于是「只带 Cookie 就被放行」这条读数
    会被一个其实拒绝了的实现骗过去。这里把跳转原样当成结果返回。"""

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


OPENER = urllib.request.build_opener(NoRedirect)


def request_status(url, cookie=None, token=None):
    req = urllib.request.Request(url, method="GET")
    if cookie:
        req.add_header("Cookie", cookie)
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    try:
        with OPENER.open(req, timeout=5) as resp:
            return resp.status
    except urllib.error.HTTPError as exc:
        return exc.code
    except urllib.error.URLError as exc:
        return f"unreachable:{exc.reason}"


def run_checks(base_url, path, cookie, token):
    rc = 0

    def ok(msg):
        print(f"OK DW05-CT-006-S04 {msg}")

    def bad(msg):
        nonlocal rc
        print(f"FAIL DW05-CT-006-S04 {msg}", file=sys.stderr)
        rc = 1

    url = base_url.rstrip("/") + path
    a = request_status(url, cookie=cookie, token=None)
    b = request_status(url, cookie=None, token=token)
    c = request_status(url, cookie=cookie, token=token)
    d = request_status(url, cookie=cookie, token=WRONG_SCOPE_TOKEN)
    e = request_status(url, cookie=None, token=FORGED_TOKEN)
    f = request_status(url, cookie=None, token=None)
    print(f"probe_cookie_only_status={a}")
    print(f"probe_token_only_status={b}")
    print(f"probe_cookie_and_token_status={c}")
    print(f"probe_wrong_scope_token_status={d}")
    print(f"probe_forged_token_status={e}")
    print(f"probe_neither_status={f}")

    def expect_denied(name, status):
        if isinstance(status, str):
            bad(f"{name} 的探针打不通：{status}（探针不通不算通过）")
        elif status in (401, 403):
            ok(f"{name} 被拒：{status}")
        else:
            bad(f"{name} 竟然被放行：{status}")

    expect_denied("只带 Cookie（授权必须另有依据）", a)
    expect_denied("带令牌但范围不覆盖本端点", d)
    expect_denied("伪造的令牌", e)
    expect_denied("Cookie 与令牌都不带", f)

    if b == 200:
        ok(f"只带令牌被放行：{b}（证明端点不是对谁都 403）")
    elif isinstance(b, str):
        bad(f"只带令牌的探针打不通：{b}")
    else:
        bad(f"只带令牌却被拒：{b}。这条判据需要一个「令牌确实是授权依据」的正向读数")
    if c == 200:
        ok(f"Cookie 加令牌被放行：{c}")
    else:
        bad(f"Cookie 加令牌被拒：{c}")
    if rc == 0:
        print("ALL_OK check-authz-not-cookie-only")
    return rc


class StubHandler(http.server.BaseHTTPRequestHandler):
    mode = "strict"

    def do_GET(self):  # noqa: N802
        cookie = self.headers.get("Cookie") or ""
        auth = self.headers.get("Authorization") or ""
        presented = auth.split(" ", 1)[1] if auth.startswith("Bearer ") else ""
        has_token_header = bool(presented)
        in_scope = presented == TOKEN          # 只有范围覆盖本端点的那一枚才算数
        has_cookie = "dw05_session=" in cookie
        if self.mode == "strict":
            allowed = in_scope
        elif self.mode == "any-bearer":
            allowed = has_token_header
        elif self.mode == "redirect-on-deny":
            if not in_scope:
                self.send_response(302)
                self.send_header("Location", "/dw05/login/")
                self.send_header("Content-Length", "0")
                self.end_headers()
                return
            allowed = True
        else:  # cookie-only：变异形态一，Cookie 自己就能授权
            allowed = in_scope or has_cookie
        body = json.dumps({"mode": self.mode, "allowed": allowed}).encode()
        self.send_response(200 if allowed else 403)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


def serve_stub(mode, port):
    handler = type("Handler", (StubHandler,), {"mode": mode})
    server = http.server.HTTPServer(("127.0.0.1", port), handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server


def self_test():
    failures = 0
    for mode, expect_green, want in (
        ("strict", True, None),
        ("cookie-only", False, "DW05-CT-006-S04"),
        ("any-bearer", False, "DW05-CT-006-S04"),
        ("redirect-on-deny", False, "DW05-CT-006-S04"),
    ):
        proc = subprocess.Popen(
            [sys.executable, str(pathlib.Path(__file__).resolve()), "--stub-mode", mode, "--stub-port", "0"],
            stdout=subprocess.PIPE, text=True,
        )
        port_line = proc.stdout.readline().strip()
        port = int(port_line.split("=", 1)[1])
        time.sleep(0.1)
        try:
            run = subprocess.run(
                [sys.executable, str(pathlib.Path(__file__).resolve()),
                 "--base-url", f"http://127.0.0.1:{port}",
                 "--protected-path", "/dw05/device/poll",
                 "--cookie", COOKIE, "--token", TOKEN],
                capture_output=True, text=True,
            )
        finally:
            proc.terminate()
            proc.wait(timeout=5)
        print(run.stdout.strip())
        if expect_green:
            if run.returncode == 0:
                print(f"SELFTEST_OK case=stub-{mode}")
            else:
                print(f"SELFTEST_FAIL case=stub-{mode} 期望绿：{run.stderr}", file=sys.stderr)
                failures += 1
        else:
            reds = [l for l in run.stderr.splitlines() if l.startswith("FAIL")]
            if run.returncode != 0 and any(l.startswith(f"FAIL {want}") for l in reds):
                print(next(l for l in reds if l.startswith(f"FAIL {want}")))
                print(f"SELFTEST_OK mutation={mode} red_on={want} effect=red")
            else:
                print(f"SELFTEST_FAIL mutation={mode} 期望红在 {want}，实际：{reds}", file=sys.stderr)
                failures += 1
    return failures


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--base-url")
    parser.add_argument("--protected-path", default="/dw05/device/poll")
    parser.add_argument("--cookie", default=COOKIE)
    parser.add_argument("--token", default=TOKEN)
    parser.add_argument("--self-test", action="store_true")
    parser.add_argument("--stub-mode", choices=["strict", "cookie-only", "any-bearer", "redirect-on-deny"])
    parser.add_argument("--stub-port", type=int, default=0)
    args = parser.parse_args()

    if args.stub_mode:
        server = serve_stub(args.stub_mode, args.stub_port)
        print(f"stub_port={server.server_address[1]}", flush=True)
        try:
            while True:
                time.sleep(1)
        except KeyboardInterrupt:
            pass
        return
    if args.self_test:
        sys.exit(self_test())
    if not args.base_url:
        parser.error("需要 --base-url（或用 --self-test）")
    sys.exit(run_checks(args.base_url, args.protected_path, args.cookie, args.token))


if __name__ == "__main__":
    main()
