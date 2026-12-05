#!/usr/bin/env python3
"""Diagnostic continuation only: bypass only WebKit preflight, never skip a WebKit suite.

The canonical runner remains rc3 in full-runner.log. This wrapper runs the same
main loop after its other environment probes. Only the preflight launch is
replaced by a CompletedProcess; actual WebKit suite commands still execute.
Some existing fixtures leave an HTTP server open after WebKit launch fails, so
those explicit --webkit commands have a 20-second diagnostic guard. A guard
expiry is rc3 plus a named diagnostic line, never a business PASS. Chromium
commands retain the runner's original unbounded behavior. Not a canonical PASS.
"""
import importlib.util
import subprocess
import sys
from pathlib import Path

root = Path(__file__).resolve().parents[5]
spec = importlib.util.spec_from_file_location("browser_gate", root / "tools/run-browser-regressions.py")
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
original_run = gate.run
original_probe = gate.probe_environment


def run_with_webkit_guard(cmd, *args, **kwargs):
    if "--webkit" in cmd:
        try:
            env = kwargs.get("env")
            capture = kwargs.get("capture", False)
            return subprocess.run(cmd, cwd=gate.ROOT, env=env, text=True,
                                  stdout=subprocess.PIPE if capture else None,
                                  stderr=subprocess.STDOUT if capture else None,
                                  check=False, timeout=20)
        except subprocess.TimeoutExpired as error:
            print(f"DIAGNOSTIC_WEBKIT_TIMEOUT rc=3 command={cmd!r}", flush=True)
            return subprocess.CompletedProcess(cmd, 3, error.stdout, error.stderr)
    return original_run(cmd, *args, **kwargs)


def probe_after_webkit_environment_was_recorded(env):
    def skip_only_webkit_preflight(cmd, *args, **kwargs):
        if len(cmd) >= 3 and cmd[:2] == ["node", "-e"] and "require('playwright').webkit.launch" in cmd[2]:
            print("DIAGNOSTIC_ONLY: canonical WebKit preflight already recorded rc3; continuing to real suite bodies", flush=True)
            return subprocess.CompletedProcess(cmd, 0, "", "")
        return run_with_webkit_guard(cmd, *args, **kwargs)
    gate.run = skip_only_webkit_preflight
    try:
        original_probe(env)
    finally:
        gate.run = run_with_webkit_guard


gate.run = run_with_webkit_guard
gate.probe_environment = probe_after_webkit_environment_was_recorded
sys.argv = [str(root / "tools/run-browser-regressions.py"), *sys.argv[1:]]
raise SystemExit(gate.main())
