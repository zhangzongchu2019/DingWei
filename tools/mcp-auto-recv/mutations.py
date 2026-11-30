#!/usr/bin/env python3
"""在一次性私有目录撤修；不改当前树、不调用真实模型/网关。"""
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

CUTS = [
 ('AR-S05-utf8', 'runner.py', 'max_excerpt_json_bytes = budget // max(1, len(items))', 'max_excerpt_json_bytes = 1000000', 'test_worker_input_byte_budget_preserves_all_unicode_deliveries'),
 ('AR-S01', 'install.py', "p['state'] = 'planned' if p['version'] in VERSIONS[p['client']] else 'unsupported_profile'", "p['state'] = 'planned'", 'test_S01_unknown_version_no_config_write'),
 ('AR-S02', 'secure.py', 'if private and stat.S_IMODE(st.st_mode) & 0o077:', 'if False:', 'test_S02_credential_permissions_symlink_origin_binding'),
 ('AR-S03', 'recv.py', "if not profile.get('trusted'):", 'if False:', 'test_S03_pending_trust_not_active'),
 ('AR-S04', 'runner.py', 'if not rows:', 'if False:', 'test_S04_empty_100_and_recv_empty_zero_model'),
 ('AR-S05', 'runner.py', "return row['phase']", "return 'ack_pending'", 'test_S05_save_ack_then_one_model_replay_new_generation'),
 ('AR-S06', 'runner.py', 'phase = j.save(m, now)', "phase = 'ack_pending'", 'test_S06_disk_failure_no_ack_no_model'),
 ('AR-S07', 'runner.py', "if j.records('unknown'):", 'if False:', 'test_S07_unknown_never_rerun'),
 ('AR-S08', 'runner.py', 'WAKE_LIMIT = 12', 'WAKE_LIMIT = 10000', 'test_S08_model_hourly_budget'),
 ('AR-S09', 'install.py', "text = Document(text).remove(owned['keys'], owned['value'])", 'text = Document(text).text', 'test_S09_changed_owned_hook_refuse_uninstall'),
 ('AR-S10-config', 'install.py', "4000 if profile['client'] == 'gemini' else 4", '4', 'test_S10_client_shapes_templates_explicit_support'),
]

def main():
    results = []
    source = Path(__file__).parent
    for ident, file, old, new, test in CUTS:
        with tempfile.TemporaryDirectory(prefix='recv-cut-') as tmp:
            folder = Path(tmp)
            for f in source.glob('*.py'):
                shutil.copy2(f, folder/f.name)
            path = folder/file
            original = path.read_text()
            if original.count(old) != 1:
                raise RuntimeError('cut match: '+ident)
            command = [sys.executable, '-B', '-m', 'unittest', 'test_recv.Cases.'+test]
            def run():
                shutil.rmtree(folder/'__pycache__', ignore_errors=True)
                return subprocess.run(command, cwd=folder, capture_output=True, text=True)
            base = run()
            path.write_text(original.replace(old, new))
            cut = run()
            path.write_text(original)
            restore = run()
            row = dict(id=ident, test=test, baseline=base.returncode, mutant=cut.returncode, restore=restore.returncode)
            # 必须是测试断言红，不把语法/导入错误当保护有效。
            row['assertion_red'] = 'FAIL:' in cut.stderr and 'AssertionError' in cut.stderr
            results.append(row)
            print(json.dumps(row), flush=True)
    return 0 if all(r['baseline']==0 and r['mutant']!=0 and r['restore']==0 and r['assertion_red'] for r in results) else 1

if __name__ == '__main__':
    sys.exit(main())
