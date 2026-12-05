from pathlib import Path
import importlib.util, json, sys
root = Path('/tmp/k31-p1-def-guide-scratch-5435ecb0')
script = root / 'scripts/run-helper-build-tests.py'
spec = importlib.util.spec_from_file_location('helper_build_gate', script)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
files = module.inventory(root)
print(f'SCRATCH_ROOT={root}', flush=True)
print(f'HELPER_INVENTORY_OK files={len(files)}', flush=True)
print('RUNNING_COMPLETE_PROFILE=codex', flush=True)
report, log = module.run_profile(root, 'codex', files)
print(log, end='', flush=True)
print('HELPER_GATE_RESULT ' + json.dumps(report, sort_keys=True), flush=True)
raise SystemExit(report['rc'])
