#!/usr/bin/env python3
"""Run in an independent clean SOURCE checkout, using existing Python tools."""
from pathlib import Path
import json
import os
import subprocess
import sys
import tempfile

SOURCE = 'e10a7dbbfb1ff52b021a06af5cf18084efa4c742'
D = Path(__file__).resolve().parent


def main():
    root, out = Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve()
    python = sys.argv[3] if len(sys.argv) > 3 else sys.executable
    assert root != out and root not in out.parents
    assert subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip() == SOURCE
    assert not subprocess.check_output(['git', 'status', '--porcelain'], cwd=root, text=True)
    out.mkdir(parents=True, exist_ok=True)
    assert not any(out.iterdir()), 'immutable nonempty output'
    module = root/'tools/sessionhelper/sessionhelper/lite_terminal.py'
    original = module.read_bytes()
    cases = json.loads((D/'evidence/MUTANT-CASES.json').read_text())
    with tempfile.TemporaryDirectory(prefix='repro-home-', dir=out) as home:
        env = {k:v for k,v in os.environ.items() if k in ('PATH','LANG','LC_ALL','TZ','TERM')}
        env.update(HOME=home, TMPDIR=home, GOMAXPROCS='2', WP_DB_PATH=home+'/fake.db',
                   PYTHONDONTWRITEBYTECODE='1', PYTHONPYCACHEPREFIX=home+'/empty-bytecode',
                   PYTHONPATH=os.pathsep.join([str(D/'evidence'), str(root/'tools/sessionhelper'),
                                              str(root/'tools/sessionhelper/tests')]))
        def run(label, tests):
            result = subprocess.run([python, '-m', 'unittest', '-v']+tests, cwd=root, env=env,
                                    stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=40)
            (out/(label+'.log')).write_bytes(result.stdout)
            return result.returncode, result.stdout.decode(errors='replace')
        assert run('independent-baseline', ['raw_a_review_probe.RawAProbe','whole_review_probe.WholeProbe'])[0] == 0
        results = []
        try:
            for name, replacements, test, marker in cases:
                mutated = original.decode()
                for old, new, count in replacements:
                    assert mutated.count(old) == count, name
                    mutated = mutated.replace(old, new)
                module.write_text(mutated)
                rc, log = run(name, [test])
                valid = rc == 1 and marker in log and 'AssertionError' in log and 'FAILED (errors=' not in log
                results.append({'name':name, 'rc':rc, 'marker':marker, 'business_red':valid})
                module.write_bytes(original)
                assert valid, name
        finally:
            module.write_bytes(original)
            (out/'MUTANTS.json').write_text(json.dumps(results, indent=2)+'\n')
        rc, log = run('restored', ['test_lite_terminal', 'raw_a_review_probe.RawAProbe','whole_review_probe.WholeProbe'])
        assert rc == 0 and 'Ran 46 tests' in log
    assert not subprocess.check_output(['git', 'status', '--porcelain'], cwd=root, text=True)
    print('REPRO_OK named_business_red=19 restored_pass=46')


if __name__ == '__main__':
    main()
