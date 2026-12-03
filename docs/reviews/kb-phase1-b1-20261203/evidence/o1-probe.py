import importlib.util, json, os, pathlib, subprocess, sys, tempfile
ROOT = pathlib.Path("/home/is3/dw-kb-phase1")
spec = importlib.util.spec_from_file_location("rk4", ROOT / "tools/kb-poc/run-k4-bundle.py")
rk4 = importlib.util.module_from_spec(spec); spec.loader.exec_module(rk4)
tmp = pathlib.Path(tempfile.mkdtemp(prefix="qwen-b1-o1-"))
os.chmod(tmp, 0o700)
record = tmp / "argv.json"
fake = tmp / "fake-pgtest"
fake.write_text("#!/bin/sh\npython3 -c 'import json,sys;open(sys.argv[1],\"w\").write(json.dumps(sys.argv[2:]))' " + rk4.sh_quote(record) + ' "$@"\n')
fake.chmod(0o700)
cache = tmp / "cache dir with space"
cache.mkdir()
wrapper = rk4.pgtest_wrapper(tmp, fake, cache)
assert wrapper.stat().st_mode & 0o777 == 0o700, "wrapper must be 0700"
subprocess.run([str(wrapper), "-db", "probe", "-runtime", str(tmp / "rt")], check=True)
argv = json.loads(record.read_text())
assert argv[:2] == ["-cache-root", str(cache)], argv
assert argv[2:] == ["-db", "probe", "-runtime", str(tmp / "rt")], argv
print("PROBE_GREEN: -cache-root pinned to --pg-cache; passthrough intact; space-path quoted")
# knife: pre-fix wrapper without -cache-root (default cache root would hit fresh private HOME)
bad = tmp / "bad-wrapper.sh"
bad.write_text("#!/bin/sh\nexec " + rk4.sh_quote(fake) + ' "$@"\n')
bad.chmod(0o700)
subprocess.run([str(bad), "-db", "probe"], check=True)
argv2 = json.loads(record.read_text())
if argv2[:2] == ["-cache-root", str(cache)]:
    print("KNIFE_UNEXPECTED_GREEN"); sys.exit(1)
print("KNIFE_RED: without -cache-root the tool gets no shared cache (argv=%s)" % json.dumps(argv2))
