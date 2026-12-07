#!/usr/bin/env python3
"""第一段隔离测试入口；红的业务保护判据保留 rc1，不包装成门通过。"""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("mode", choices=["measure", "red", "canonical", "strict", "controls"])
parser.add_argument("--output", type=Path, required=True)
parser.add_argument("--go-bin", type=Path, required=True)
parser.add_argument("--python-bin", type=Path, required=True)
parser.add_argument("--openspec", type=Path)
args = parser.parse_args()
if os.getuid() == 0:
    parser.error("Go/Hub probes must run as ordinary user")
args.output.mkdir(parents=True, exist_ok=True)
home = Path(tempfile.mkdtemp(prefix="hio-home-"))
# 使用允许列表；不继承真实席位 env、WP/DW、Feishu、DSN 或模型凭据。
env = {"PATH": f"{args.go_bin}:{args.python_bin}:/usr/local/bin:/usr/bin:/bin",
       "HOME": str(home), "WP_DB_PATH": str(home / "main.db"),
       "WP_ADDR": "127.0.0.1:0", "WP_INTERNAL_ADDR": "127.0.0.1:0",
       "TMPDIR": "/tmp", "TZ": "UTC", "LANG": "C.UTF-8",
       "GOTOOLCHAIN": "local", "OPENSPEC_TELEMETRY": "0"}
# 缓存仅供编译依赖；不是运行中 Hub 的状态目录。
for key, default in [("GOCACHE", "/home/USER_REDACTED/.cache/go-build"),
                     ("GOMODCACHE", "/home/USER_REDACTED/go/pkg/mod")]:
    env[key] = os.environ.get(key, default)
go = ["go", "test", "-tags=ingress_overflow_probe", "./internal/m8", "-count=1", "-v", "-timeout=90s"]
commands = {
    "measure": go + ["-run", "^TestIngress(OverflowBaseline|PathMeasurements)$"],
    "red": go + ["-run", "^TestIngressEventBurstPreservesBusiness$"],
    "controls": go + ["-run", "^TestSessionIngress(QueueBudgetAndRelease|OverflowClosesWithoutBlockingOrAck)$"],
    "canonical": ["sh", "scripts/run-build-tests.sh"],
    "strict": [str(args.openspec), "validate", "--all", "--strict"],
}
if args.mode == "strict" and args.openspec is None:
    parser.error("--openspec required for strict")
cmd = commands[args.mode]
source = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
meta = {"mode": args.mode, "command": cmd, "cwd": str(ROOT), "uid": os.getuid(),
        "start": datetime.datetime.now(datetime.timezone.utc).isoformat(), "source": source,
        "dirty": bool(subprocess.check_output(["git", "status", "--porcelain"], cwd=ROOT)),
        "isolation": {k:env[k] for k in ["HOME", "WP_DB_PATH", "WP_ADDR", "WP_INTERNAL_ADDR"]},
        "environment_policy": "allowlist; no SH_/DINGWEI_/DW_/production credentials",
        "probe_sha256": hashlib.sha256((ROOT / "internal/m8/ingress_overflow_probe_test.go").read_bytes()).hexdigest()}
try:
    with (args.output / (args.mode + ".log")).open("w") as log:
        result = subprocess.run(cmd, cwd=ROOT, env=env, stdout=log, stderr=subprocess.STDOUT, timeout=1200)
    meta["rc"] = result.returncode
except subprocess.TimeoutExpired:
    meta["rc"] = 124
finally:
    meta["end"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
    (args.output / (args.mode + ".json")).write_text(json.dumps(meta, indent=2) + "\n")
    shutil.rmtree(home)
print(json.dumps(meta))
raise SystemExit(meta["rc"])
