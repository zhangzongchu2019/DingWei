#!/usr/bin/env python3
"""FR1-009/010: assert the implemented delta stays in Phase 1 A."""
import pathlib, re, subprocess
ROOT = pathlib.Path(__file__).resolve().parents[3]
BASE = '2c16b482f210a4a454032aff9353a113cf5510fc'
delta = subprocess.check_output(['git', 'diff', BASE, '--', 'internal', 'cmd', 'view-service', 'tools/sessionhelper'], cwd=ROOT, text=True)
# New, untracked implementation files are included before the first commit too.
extra = subprocess.check_output(['git', 'ls-files', '--others', '--exclude-standard', 'internal', 'cmd', 'view-service', 'tools/sessionhelper'], cwd=ROOT, text=True).splitlines()
added = '\n'.join(line[1:] for line in delta.splitlines() if line.startswith('+') and not line.startswith('+++'))
added += '\n' + '\n'.join((ROOT/p).read_text() for p in extra if p.endswith(('.go', '.sql', '.py', '.js', '.html')) and not p.endswith('_test.go'))
assert not re.search(r'(?i)(create\s+table\s+np_feishu_account_observation|union_id|reminder_enabled)', added), 'FR1-009: B account observation/permission escaped A scope'
assert not re.search(r'(?i)(/console/[^"\s]*(?:fr1/accounts|feishu-accounts|contact-observations)|fr1_(?:unbind|reminder|unsubscribe))', added), 'FR1-010: B view/unbind/reminder endpoint escaped A scope'
print('FR1-009 PASS: no B observation/schema or reminder permission added')
print('FR1-010 PASS: no B account view/unbind/reminder endpoint added')
