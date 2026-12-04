"""离线复算A文案范围、门与撤修证据；不调用生产服务。"""
from pathlib import Path
import json,subprocess,hashlib,re
p=Path(__file__).resolve().parent;root=p.parents[2];e=p/'evidence'
for row in (p/'SHA256SUMS').read_text().splitlines():
 digest,name=row.split('  ',1);f=p/name;assert not f.is_symlink() and f.resolve().is_relative_to(p)
 assert hashlib.sha256(f.read_bytes()).hexdigest()==digest,name
scope=json.loads((e/'SCOPE.json').read_text());base=scope['base'];source=scope['source']
def show(obj):return subprocess.check_output(['git','show',obj],cwd=root)
assert subprocess.check_output(['git','rev-parse',source+'^'],cwd=root,text=True).strip()==base
f='internal/m8/console_feishu_contacts.go';new=show(source+':'+f)
assert new.replace('指定联系人'.encode(),'指定PM'.encode()).replace('该联系人与此'.encode(),'该 PM 与此'.encode())==show(base+':'+f)
changed=subprocess.check_output(['git','diff','--name-only',base,source,'--','.',':!openspec/**'],cwd=root,text=True).splitlines()
assert set(changed)=={f,'internal/m8/feishu_contact_ttl_test.go','view-service/feishu-contact-regression.js','view-service/console-feishu-contacts-panel-regression.js'}
assert not subprocess.check_output(['git','diff','--name-only',source,'HEAD','--','.',':!docs/**',':!openspec/**'],cwd=root)
for label in ['canonical','m8','browser-standalone-replay','browser-panel','openspec']:
 meta=json.loads((e/'gates/source'/label/'RUN.json').read_text());assert meta['rc']==0 and not meta['dirty'] and not meta['status_after'] and meta['source']==source,label
for label,assertion in [('before/standalone','FCR_CONTACT_COPY'),('before/panel','FCR_PANEL_CONTACT_COPY'),('mutation/status','FCR_CONTACT_GENERATE_STATUS'),('mutation/api-notice','FCR_CONSOLE_CONTACT_NOTICE')]:
 meta=json.loads((e/'gates'/label/'RUN.json').read_text());log=(e/'gates'/label/'raw.log').read_text();assert meta['rc']==1 and assertion in log,label
for label in ['browser-standalone-replay','browser-panel']:
 log=(e/'gates/source'/label/'raw.log').read_text();assert 'chromium' in log and 'webkit' in log
m8=(e/'gates/source/m8/raw.log').read_text();assert not re.search(r'^\s*--- FAIL:',m8,re.M) and '--- PASS: TestContactInviteConsoleOneHourAndRobotPG' in m8 and '--- PASS: TestGroupReplyMCP' in m8
assert '93 passed, 0 failed' in (e/'gates/source/openspec/raw.log').read_text()
print('CONTACT_ROLE_A_SCOPE_WORDING_ONLY_OK SOURCE_GATES_RC0 DUAL_ENGINE_BROWSERS_OK THREE_COPY_ORACLES_RED NO_AUTH_VERSION_HELPER_MIGRATION_CHANGES')
