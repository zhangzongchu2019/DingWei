#!/usr/bin/env python3
"""Local browser-test bridge to the real coordinator; no helper/Hub networking."""
import json
import sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent / 'sessionhelper'))
from sessionhelper.injection_safety import InjectionCoordinator, InjectionHeld
c = InjectionCoordinator()
c.connect()
for line in sys.stdin:
    req = json.loads(line)
    action = req['action']
    if action == 'begin':
        tx = c.begin(timeout=.01)
        result = {'transaction': tx, 'authorized': c.authorized(tx)}
    elif action == 'activity':
        result = {'received': c.receive({'stage': 'view_state', 'epoch': c.epoch,
            'active': req['active'], 'version': req['version']}),
            'authorized': c.authorized(c.current['id'])}
    elif action == 'claim':
        try:
            c.claim(c.current['id'])
            result = {'held': False}
        except InjectionHeld:
            result = {'held': True}
        c.finish(c.current['id'], False)
    else:
        raise RuntimeError('unknown fixture action')
    print(json.dumps(result), flush=True)
