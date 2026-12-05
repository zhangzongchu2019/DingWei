#!/usr/bin/env python3
import json, sys
from pathlib import Path

out = {}
for arg in sys.argv[1:]:
    path = Path(arg)
    tests = {}
    package = None
    package_action = None
    for line in path.read_text().splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        package = event.get('Package', package)
        name = event.get('Test')
        action = event.get('Action')
        if name:
            tests[name] = action
        elif action in ('pass', 'fail', 'skip'):
            package_action = action
    def names(action, top_only=False):
        return sorted(name for name, got in tests.items()
                      if got == action and (not top_only or '/' not in name))
    out[path.name] = {
        'package': package,
        'package_action': package_action,
        'top_level': {a: len(names(a, True)) for a in ('pass', 'fail', 'skip')},
        'all_tests_and_subtests': {a: len(names(a)) for a in ('pass', 'fail', 'skip')},
        'failed': names('fail'),
        'skipped': names('skip'),
    }
print(json.dumps(out, ensure_ascii=False, indent=2) + '\n', end='')
