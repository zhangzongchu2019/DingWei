#!/usr/bin/env python3
"""KB B4 additive browser registry: both engines required, missing engine is rc3, not skip.
The frozen global runner (tools/run-browser-regressions.py) and PWA are NOT edited.
Caller supplies NODE_PATH (playwright) and PW_WEBKIT_EXECUTABLE (reviewed local wrapper)."""
import argparse, json, pathlib, subprocess
ROOT = pathlib.Path(__file__).resolve().parents[2]
SUITES = (('kb_b4_chromium', ()), ('kb_b4_webkit', ('--webkit',)))
def main():
    p = argparse.ArgumentParser(); p.add_argument('--out', required=True, type=pathlib.Path)
    a = p.parse_args(); a.out.mkdir(parents=True, exist_ok=True); rows = []
    for name, extra in SUITES:
        target = a.out / name; target.mkdir(exist_ok=True)
        with (target / 'raw.log').open('w') as f:
            r = subprocess.run(['node', str(ROOT / 'view-service/console-kb-read-browser-regression.js'), *extra, '--evidence=' + str(target.resolve())], cwd=ROOT, stdout=f, stderr=subprocess.STDOUT)
        rows.append({'suite': name, 'rc': r.returncode, 'status': 'PASS' if r.returncode == 0 else ('ENVIRONMENT' if r.returncode == 3 else 'FAIL')})
    (a.out / 'RESULT.json').write_text(json.dumps(rows, indent=2) + '\n'); print(json.dumps(rows))
    if all(x['rc'] == 0 for x in rows): return 0
    if any(x['rc'] == 3 for x in rows): return 3
    return 1
if __name__ == '__main__': raise SystemExit(main())
