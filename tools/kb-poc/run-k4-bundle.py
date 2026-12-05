#!/usr/bin/env python3
"""Git-delivered isolated PoC bundle; no source archives, live services or deploy."""
import argparse
import datetime
import json
import os
from pathlib import Path
import selectors
import shutil
import subprocess
import sys
import tempfile
import urllib.request

ROOT = Path(__file__).resolve().parents[2]


def stamp():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()


def sh_quote(value):
    return "'" + str(value).replace("'", "'\\''") + "'"


def pgtest_wrapper(private, pgtool, pg_cache):
    """O-1(kb-phase1 B1):内嵌 PG 与专用 pg 段同源使用 --pg-cache。

    pgtest 工具缺省缓存根落在私有 HOME(离线宿主无已下载二进制),故生成 PGTEST_BIN
    包装器,把 -cache-root 固定为与 run-k2-pg.py 相同的缓存;无需人工符号链接。
    """
    wrapper = private / "pgtest-cache-wrapper.sh"
    wrapper.write_text("#!/bin/sh\nexec " + sh_quote(pgtool) +
                       " -cache-root " + sh_quote(pg_cache) + ' "$@"\n')
    wrapper.chmod(0o700)
    return wrapper


def cleanup_smoke(out, env, private):
    """Real owned server, successful run and failure after readiness, always reap."""
    binary = private / "demo"
    subprocess.run(["go", "build", "-o", str(binary), "./tools/kb-poc/k3-demo"],
                   cwd=ROOT, env=env, check=True)
    rows = []
    for failure in (False, True):
        sandbox = private / ("failed" if failure else "normal")
        sandbox.mkdir(mode=0o700)
        row = {"injected_failure": failure, "sandbox": str(sandbox)}
        proc = None
        try:
            with (out / ("failed-stderr.log" if failure else "normal-stderr.log")).open("w") as err:
                proc = subprocess.Popen([str(binary), "--sandbox", str(sandbox)],
                                        cwd=private, env=env, stdin=subprocess.DEVNULL,
                                        stdout=subprocess.PIPE, stderr=err, text=True,
                                        start_new_session=True)
                row["pid"] = proc.pid
                with selectors.DefaultSelector() as selector:
                    selector.register(proc.stdout, selectors.EVENT_READ)
                    if not selector.select(15):
                        raise RuntimeError("owned demo readiness timeout")
                    ready = json.loads(proc.stdout.readline())
                if not ready["url"].startswith("http://127.0.0.1:"):
                    raise RuntimeError("non-loopback fixture URL")
                with urllib.request.urlopen(ready["url"], timeout=5) as response:
                    assert response.status == 200
                    assert response.headers["Cache-Control"] == "no-store"
                    response.read(1 << 20)
                row["get_status"] = 200
                if failure:
                    raise RuntimeError("K4_EXPECTED_FAILURE_AFTER_READY")
        except RuntimeError as exc:
            if not failure or str(exc) != "K4_EXPECTED_FAILURE_AFTER_READY":
                row["unexpected_error"] = type(exc).__name__
                raise
            row["expected_failure_observed"] = True
        finally:
            if proc is not None:
                if proc.poll() is None:
                    proc.terminate()
                    try:
                        proc.wait(timeout=5)
                    except subprocess.TimeoutExpired:
                        proc.kill()
                        proc.wait(timeout=5)
                        row["forced_kill"] = True
                row["server_rc"] = proc.returncode
                row["owned_process_exited"] = proc.poll() is not None
                if proc.stdout is not None:
                    proc.stdout.close()
            shutil.rmtree(sandbox)
            row["sandbox_removed"] = not sandbox.exists()
            rows.append(row)
            (out / "CLEANUP.json").write_text(json.dumps(rows, indent=2) + "\n")
        assert row["server_rc"] == 0 and row["owned_process_exited"] and row["sandbox_removed"]
    return rows


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--out", required=True, type=Path)
    p.add_argument("--pgtool", required=True, type=Path)
    p.add_argument("--pg-cache", required=True, type=Path)
    p.add_argument("--openspec", default="openspec")
    args = p.parse_args()
    if os.geteuid() == 0:
        raise SystemExit("ordinary non-root UID required for Go and isolated services")
    out = args.out.resolve()
    if out == ROOT or ROOT in out.parents:
        raise SystemExit("evidence must be outside the source checkout")
    out.mkdir(mode=0o700, parents=True, exist_ok=True)
    if any(out.iterdir()):
        raise SystemExit("new empty evidence directory required")
    before = subprocess.check_output(["git", "status", "--porcelain"], cwd=ROOT, text=True)
    if before:
        raise SystemExit("clean committed source required")
    source = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    private = Path(tempfile.mkdtemp(prefix="kb4-full-", dir="/tmp"))
    (private / "home").mkdir(mode=0o700)
    (private / "tmp").mkdir(mode=0o700)
    env = {key: os.environ[key] for key in
           ("PATH", "GOCACHE", "GOMODCACHE", "GOPATH", "NODE_PATH",
            "PLAYWRIGHT_BROWSERS_PATH", "PW_WEBKIT_EXECUTABLE", "GIO_EXTRA_MODULES")
           if key in os.environ}
    env.update(HOME=str(private / "home"), TMPDIR=str(private / "tmp"),
               WP_DB_PATH=str(private / "unused.db"), WP_ADDR="127.0.0.1:0",
               WP_INTERNAL_ADDR="127.0.0.1:0", GOTOOLCHAIN="local",
               GOPROXY="off", GOSUMDB="off", GOFLAGS="-mod=readonly", GOMAXPROCS="2",
               LANG="C.UTF-8", TZ="UTC", OPENSPEC_TELEMETRY="0",
               SOURCE=source, SOURCE_COMMIT=source, HUB_TEST_PG_STRICT="1",
               HUB_TEST_PG_SKIP_OK="0",
               PYTHONPATH=os.pathsep.join(str(ROOT / x) for x in
                                         ("tools/sessionhelper", "tools/sessionhelper/tests", "view-service")))
    env["PATH"] = str(Path(sys.executable).parent) + os.pathsep + env.get("PATH", "/usr/bin:/bin")
    for key in ("DW_DESKTOP_INTEGRATION_PYTHON", "DW_HELPER_TEST_PYTHON", "DW_SPEC_E2E_PYTHON"):
        env[key] = sys.executable
    pgtool = args.pgtool.resolve()
    pg_cache = args.pg_cache.resolve()
    wrapper = pgtest_wrapper(private, pgtool, pg_cache)
    env["PGTEST_BIN"] = str(wrapper)
    result = {"source": source, "start": stamp(), "uid": os.getuid(), "stages": [],
              "environment": "allowlist; private HOME/WP/short TMPDIR; no inherited SH/DINGWEI or production credentials",
              "private": str(private),
              "pg_cache": str(pg_cache), "pgtest_bin_wrapper": str(wrapper),
              "embedded_pg_cache": "PGTEST_BIN wrapper pins -cache-root to --pg-cache for canonical and Go stages (O-1)"}
    rc = 1
    try:
        (out / "df-before.txt").write_text(subprocess.check_output(["df", "-h", str(ROOT), "/tmp"], text=True))
        (out / "GO-VERSION.txt").write_text(subprocess.check_output(["go", "version"], env=env, text=True))
        cleanup_smoke(out, env, private)
        stages = [
            ("go", ["go", "test", "-count=1", "-v", "./internal/kbpoc", "./internal/kbpocdemo"]),
            ("k1-demo", [sys.executable, "tools/kb-poc/run-sandbox.py", "--out", str(out / "k1-demo")]),
            ("policy-cuts", [sys.executable, "tools/kb-poc/test-policy-mutations.py"]),
            ("k1-cuts", [sys.executable, "tools/kb-poc/test-k1-mutations.py", "--out", str(out / "k1-cuts")]),
            ("k2-cuts", [sys.executable, "tools/kb-poc/test-k2-mutations.py", "--out", str(out / "k2-cuts")]),
            ("browser", [sys.executable, "tools/kb-poc/run-k3-browser.py", "--out", str(out / "browser")]),
            ("k3-cuts", [sys.executable, "tools/kb-poc/test-k3-mutations.py", "--out", str(out / "k3-cuts")]),
            ("pg", [sys.executable, "tools/kb-poc/run-k2-pg.py", "--pgtool", str(args.pgtool.resolve()),
                    "--pg-cache", str(args.pg_cache.resolve()), "--out", str(out / "pg")]),
            ("openspec", [args.openspec, "validate", "--all", "--strict"]),
            ("canonical", ["sh", "scripts/run-build-tests.sh"]),
        ]
        for name, command in stages:
            row = {"name": name, "command": command, "start": stamp()}
            with (out / (name + ".log")).open("w") as log:
                run = subprocess.run(command, cwd=ROOT, env=env, stdout=log, stderr=subprocess.STDOUT)
            row.update(rc=run.returncode, end=stamp())
            result["stages"].append(row)
            (out / "RESULT.json").write_text(json.dumps(result, indent=2) + "\n")
            print(json.dumps(row), flush=True)
            if run.returncode:
                rc = run.returncode
                break
        else:
            rc = 0
    finally:
        shutil.rmtree(private)
        result.update(rc=rc, end=stamp(), private_removed=not private.exists(),
                      status_after=subprocess.check_output(["git", "status", "--porcelain"], cwd=ROOT, text=True))
        if result["status_after"] != before:
            result["source_changed"] = True
            rc = 1
            result["rc"] = rc
        (out / "RESULT.json").write_text(json.dumps(result, indent=2) + "\n")
    return rc


if __name__ == "__main__":
    raise SystemExit(main())
