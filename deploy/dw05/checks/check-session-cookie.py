#!/usr/bin/env python3
"""判据：同源削弱的三条 Cookie 侧补偿（DW05-CT-006-S01/S02/S03）。

判的对象可以是两种之一，判据完全一样：
  · 契约文件 deploy/dw05/expected-set-cookie.txt（上线前判「打算怎么发」）
  · 现场抓到的真实响应头（上线后判「实际发了什么」）

用法：
  check-session-cookie.py [--header-file F] [--prod-names F] [--samesite-none-exception F]
  check-session-cookie.py --self-test"""
import argparse
import os
import pathlib
import re
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[3]
DEFAULT_HEADERS = ROOT / "deploy/dw05/expected-set-cookie.txt"
DEFAULT_PROD_NAMES = ROOT / "deploy/dw05/existing-cookie-names.example.txt"
REQUIRED_PREFIX = "dw05_"
REQUIRED_PATH_PREFIX = "/dw05/"


class Report:
    def __init__(self):
        self.rc = 0

    def ok(self, aid, msg):
        print(f"OK {aid} {msg}")

    def bad(self, aid, msg):
        print(f"FAIL {aid} {msg}", file=sys.stderr)
        self.rc = 1


def parse_set_cookies(text):
    cookies = []
    for raw in text.splitlines():
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        if not line.lower().startswith("set-cookie:"):
            raise ValueError(f"不是 Set-Cookie 行：{line}")
        value = line.split(":", 1)[1].strip()
        parts = [p.strip() for p in value.split(";") if p.strip()]
        name, _, _ = parts[0].partition("=")
        attrs = {}
        for part in parts[1:]:
            k, _, v = part.partition("=")
            attrs[k.strip().lower()] = v.strip()
        cookies.append((name.strip(), attrs, value))
    return cookies


def load_prod_names(path):
    names = set()
    for raw in pathlib.Path(path).read_text(encoding="utf-8").splitlines():
        line = raw.split("#", 1)[0].strip()
        if line:
            names.add(line)
    return names


def run_checks(header_file, prod_names_file, exception_file):
    rep = Report()
    text = pathlib.Path(header_file).read_text(encoding="utf-8")
    try:
        cookies = parse_set_cookies(text)
    except ValueError as exc:
        rep.bad("DW05-CT-006-S01", f"响应头解析失败：{exc}")
        return rep.rc
    if not cookies:
        rep.bad("DW05-CT-006-S01", f"{header_file} 里一条 Set-Cookie 都没有：判据需要至少一条被测对象")
        return rep.rc
    prod_names = load_prod_names(prod_names_file) if os.path.exists(prod_names_file) else set()
    print(f"cookie_count={len(cookies)}")
    print(f"prod_cookie_names={sorted(prod_names)}")

    exception_text = ""
    if exception_file and os.path.exists(exception_file):
        exception_text = pathlib.Path(exception_file).read_text(encoding="utf-8")

    for name, attrs, value in cookies:
        print(f"cookie={name} attrs={sorted(attrs.items())}")

        if not name.startswith(REQUIRED_PREFIX):
            rep.bad("DW05-CT-006-S01", f"Cookie 名 {name} 没有 {REQUIRED_PREFIX} 前缀：同源之下必须一眼看出是 0.5 的")
        elif name in prod_names:
            rep.bad("DW05-CT-006-S01", f"Cookie 名 {name} 与旧版在用的名字相同：同源同名会互相覆盖")
        elif any(p.endswith("-") and name.startswith(p) for p in prod_names):
            rep.bad("DW05-CT-006-S01", f"Cookie 名 {name} 落在旧版某一族动态名的前缀下：同样会互相覆盖")
        else:
            rep.ok("DW05-CT-006-S01", f"{name} 带 {REQUIRED_PREFIX} 前缀且不与旧版任何 Cookie 同名")

        # ---- S02 Path 限死 /dw05/（写成 / 即红；更窄的子路径允许）
        path = attrs.get("path")
        if path is None:
            rep.bad("DW05-CT-006-S02", f"{name} 没有 Path 属性：缺省会按当前目录推导，等于把作用域交给偶然")
        elif path == "/":
            rep.bad("DW05-CT-006-S02", f"{name} 的 Path=/：会被发往旧版 console 的每一个路径，同源削弱的补偿当场失效")
        elif not path.startswith(REQUIRED_PATH_PREFIX):
            rep.bad("DW05-CT-006-S02", f"{name} 的 Path={path} 不在 {REQUIRED_PATH_PREFIX} 之下")
        else:
            rep.ok("DW05-CT-006-S02", f"{name} 的 Path={path}（限死在 {REQUIRED_PATH_PREFIX} 之下）")

        # ---- S03 SameSite 收紧；None 必须同时 Secure 且单独说明
        samesite = attrs.get("samesite", "").lower()
        secure = "secure" in attrs
        httponly = "httponly" in attrs
        if samesite in ("lax", "strict"):
            rep.ok("DW05-CT-006-S03", f"{name} 的 SameSite={attrs.get('samesite')}")
        elif samesite == "none":
            if not secure:
                rep.bad("DW05-CT-006-S03", f"{name} 的 SameSite=None 却没有 Secure：这是明令不允许的组合")
            elif name not in exception_text:
                rep.bad(
                    "DW05-CT-006-S03",
                    f"{name} 的 SameSite=None 没有单独说明：若回跳那一步确实需要 None，"
                    f"必须在 {exception_file} 里按名写明理由与影响面",
                )
            else:
                rep.ok("DW05-CT-006-S03", f"{name} 的 SameSite=None 且 Secure，并在 {exception_file} 里按名说明")
        else:
            rep.bad("DW05-CT-006-S03", f"{name} 的 SameSite={attrs.get('samesite') or '缺省'}：至少要 Lax")
        if secure:
            rep.ok("DW05-CT-006-S03", f"{name} 带 Secure")
        else:
            rep.bad("DW05-CT-006-S03", f"{name} 没有 Secure：入口是 HTTPS，Cookie 不得允许走明文")
        if httponly:
            rep.ok("DW05-CT-006-S03", f"{name} 带 HttpOnly")
        else:
            rep.bad("DW05-CT-006-S03", f"{name} 没有 HttpOnly：同源之下旧版 console 的 XSS 会直接读到它")

    if rep.rc == 0:
        print("ALL_OK check-session-cookie")
    return rep.rc


def self_test():
    failures = 0
    base = DEFAULT_HEADERS.read_text(encoding="utf-8")
    cases = [
        ("cookie-path-root", "DW05-CT-006-S02", base.replace("Path=/dw05/;", "Path=/;", 1)),
        ("cookie-name-collides-with-prod", "DW05-CT-006-S01", base.replace("dw05_session=", "legacy_session=", 1)),
        ("cookie-name-collides-with-legacy", "DW05-CT-006-S01",
         base.replace("dw05_session=", "dw_extconsole_legacy_login=", 1)),
        ("cookie-name-under-host-prefix-family", "DW05-CT-006-S01",
         base.replace("dw05_session=", "__Host-legacy-oauth-abcdef0123456789abcd=", 1)),
        ("cookie-name-without-prefix", "DW05-CT-006-S01", base.replace("dw05_session=", "session=", 1)),
        ("samesite-none-without-reason", "DW05-CT-006-S03", base.replace("SameSite=Lax", "SameSite=None", 1)),
        ("samesite-dropped", "DW05-CT-006-S03", base.replace("; SameSite=Lax", "", 1)),
        ("httponly-dropped", "DW05-CT-006-S03", base.replace("; HttpOnly", "", 1)),
        ("secure-dropped", "DW05-CT-006-S03", base.replace("; Secure", "", 1)),
    ]
    with tempfile.TemporaryDirectory() as tmp:
        tmpdir = pathlib.Path(tmp)
        green = tmpdir / "green.txt"
        green.write_text(base, encoding="utf-8")
        proc = subprocess.run(
            [sys.executable, __file__, "--header-file", str(green)],
            capture_output=True, text=True,
        )
        if proc.returncode == 0:
            print("SELFTEST_OK case=contract-shape")
        else:
            print(proc.stdout + proc.stderr, file=sys.stderr)
            print("SELFTEST_FAIL case=contract-shape 期望绿", file=sys.stderr)
            failures += 1
        for name, want, content in cases:
            path = tmpdir / f"{name}.txt"
            path.write_text(content, encoding="utf-8")
            proc = subprocess.run(
                [sys.executable, __file__, "--header-file", str(path)],
                capture_output=True, text=True,
            )
            reds = [l for l in proc.stderr.splitlines() if l.startswith("FAIL")]
            if proc.returncode != 0 and any(l.startswith(f"FAIL {want}") for l in reds):
                print(next(l for l in reds if l.startswith(f"FAIL {want}")))
                print(f"SELFTEST_OK mutation={name} red_on={want} effect=red rc={proc.returncode}")
            else:
                print(f"SELFTEST_FAIL mutation={name} 期望红在 {want}，实际：{reds}", file=sys.stderr)
                failures += 1
        # SameSite=None 配上按名写明的说明文件之后应转绿。
        exc = tmpdir / "exception.md"
        exc.write_text("dw05_session 在飞书回跳那一步需要 SameSite=None，已同时 Secure。\n", encoding="utf-8")
        none_file = tmpdir / "samesite-none-with-reason.txt"
        none_file.write_text(base.replace("SameSite=Lax", "SameSite=None", 1), encoding="utf-8")
        proc = subprocess.run(
            [sys.executable, __file__, "--header-file", str(none_file),
             "--samesite-none-exception", str(exc)],
            capture_output=True, text=True,
        )
        if proc.returncode == 0:
            print("SELFTEST_OK case=samesite-none-with-named-reason")
        else:
            print(f"SELFTEST_FAIL case=samesite-none-with-named-reason 期望绿：{proc.stderr}", file=sys.stderr)
            failures += 1
    return failures


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--header-file", default=str(DEFAULT_HEADERS))
    parser.add_argument("--prod-names", default=str(DEFAULT_PROD_NAMES))
    parser.add_argument("--samesite-none-exception", default=str(ROOT / "deploy/dw05/samesite-none-exception.md"))
    parser.add_argument("--self-test", action="store_true")
    args = parser.parse_args()
    if args.self_test:
        sys.exit(self_test())
    sys.exit(run_checks(args.header_file, args.prod_names, args.samesite_none_exception))


if __name__ == "__main__":
    main()
