#!/usr/bin/env python3
"""Machine-check the final P2d-b checkpoint readings; never infer PASS from logs alone."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
BASE = ROOT / 'docs/reviews/delivery-backlog-p2d-20261204'
GATES = BASE / 'evidence/gates'
EXPECTED_RC0 = [
    'p2db-helper-withdraw-final.rc',
    'p2db-inventory-contract-final.rc',
    'p2db-m8-targeted.rc',
    'p2db-targeted-race-count3.rc',
    'p2db-pg-strict-store-final.rc',
    'p2db-pg-strict-m8-final.rc',
    'p2db-mutations-driver.rc',
    'p2db-openspec-all-strict-final.rc',
    'p2db-run-build-tests-final2.rc',
]
for name in EXPECTED_RC0:
    value = (GATES / name).read_text().strip()
    assert value == '0', (name, value)
for name in ('p2db-pg-strict-store-final-summary.json', 'p2db-pg-strict-m8-final-summary.json'):
    summary = json.loads((GATES / name).read_text())
    assert len(summary) == 1
    reading = next(iter(summary.values()))
    assert reading['package_action'] == 'pass', (name, reading['package_action'])
    assert reading['top_level']['fail'] == 0 and reading['all_tests_and_subtests']['fail'] == 0
    assert reading['failed'] == []
results = json.loads((BASE / 'evidence/mutations/results.json').read_text())
assert results['source'] == 'b2e93aa6cf2f9d87d01360e9363ecfc2c32d871a'
assert len(results['results']) == 9 and all(x['accepted'] and x['rc'] != 0 and x['marker_found'] for x in results['results'])
source = json.loads((BASE / 'SOURCE-P2D-B.json').read_text())
assert source['source'] == '5c68b1491f75c73da0bb5714e8875de6e89c4b56'
assert source['sqlite_migration'].endswith('0086_delivery_withdraw.sql') and not source['pg_migration_added']
assert '待填' not in (BASE / 'P2D-B.md').read_text()
print('P2DB_VERIFY_OK rc0_gates=9 pg_packages=2 mutations=9 source=5c68b1491')
