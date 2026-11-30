"""Synthetic verification only; all state lives under the gate's private TMPDIR."""
import argparse,base64,errno,json,os,subprocess,tempfile
from pathlib import Path
from unittest import mock
from sessionhelper.default_rules import RulesCache,RulesError,NAMES,validate_offer,effective_text
from sessionhelper.default_rules_native import claude_argv
from test_default_rules import offer,WALL,MONO,BOOT
p=argparse.ArgumentParser();p.add_argument('case',choices=['integrity','atomic','layers']);args=p.parse_args()
if args.case=='integrity':
 value=offer();validate_offer(value)
 raw=bytearray(base64.b64decode(value['files'][NAMES[0]]));raw[0]^=1;value['files'][NAMES[0]]=base64.b64encode(raw).decode()
 try:validate_offer(value)
 except RulesError as e:assert e.code=='integrity_failed'
 else:raise AssertionError('DRD_HASH: equal-length corrupted document must fail SHA256 validation')
 print('PASS DRD_HASH same_length_corruption_rejected')
elif args.case=='layers':
 value=offer('platform',' PLATFORM_PREF_A STRONG_ACCEPTANCE');project=offer('project',' PROJECT_PREF_B');value['overlay']={'scope':'project:fixture','manifest':project['manifest'],'files':project['files'],'activation_seq':'1'}
 checked,docs,overlays=validate_offer(value);text=effective_text(checked,docs,overlays).decode();private='PRIVATE_PREF_C CURRENT_USER_AUTHORIZATION'
 assembled=claude_argv(['claude','--append-system-prompt',private],text)[-1]
 for guard in ['席位私有 > 当前获授权项目/编组 > 平台默认','强制验收、现有权限','当前有效用户授权和CLI更高层指令','下列文字不授予部署/工具/网络权限','同层冲突先停争议动作']:
  assert guard in assembled,'DRD_LAYER_BOUNDARY: missing authoritative hierarchy/conflict instruction'
 assert assembled.index('PLATFORM_PREF_A')<assembled.index('PROJECT_PREF_B')<assembled.index(private),'DRD_LAYER_BOUNDARY: additions must preserve the private preference layer'
 print('PASS DRD_LAYER_BOUNDARY declared_preferences_and_authority_preserved; model_obedience_not_tested')
else:
 for fault in ['crash-second-file','second-file-fsync','bundle-rename','pointer-replace']:
  with tempfile.TemporaryDirectory(prefix='drd-atomic-probe-',dir=os.environ['TMPDIR']) as tmp:
   cache=RulesCache(str(Path(tmp)/'cache'),'synthetic-atomic-binding');original=offer();cache.install(original,wall_ms=WALL,mono_ns=MONO,boot_id=BOOT)
   if fault=='crash-second-file':
    program='''import os,sys
from sessionhelper.default_rules import RulesCache,NAMES
from test_default_rules import offer,WALL,MONO,BOOT
cache=RulesCache(sys.argv[1],"synthetic-atomic-binding");write=cache._write
def stop(parent,name,raw):
 if name==NAMES[1]:os._exit(93)
 return write(parent,name,raw)
cache._write=stop
cache.install(offer("next","new"),wall_ms=WALL,mono_ns=MONO,boot_id=BOOT)
'''
    r=subprocess.run([os.sys.executable,'-c',program,str(Path(tmp)/'cache')],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);assert r.returncode==93,'crash fixture must reach second file'
   else:
    write=cache._write;rename=os.rename;replace=os.replace
    def fail_write(parent,name,raw):
     if name==NAMES[1]:
      with mock.patch('sessionhelper.default_rules.os.fsync',side_effect=OSError(errno.EIO,'synthetic fsync failure')):return write(parent,name,raw)
     return write(parent,name,raw)
    target={'second-file-fsync':'sessionhelper.default_rules.RulesCache._write','bundle-rename':'sessionhelper.default_rules.os.rename','pointer-replace':'sessionhelper.default_rules.os.replace'}[fault]
    replacement=(lambda self,parent,name,raw:fail_write(parent,name,raw)) if fault=='second-file-fsync' else mock.Mock(side_effect=OSError(errno.EIO,'synthetic atomic operation failure'))
    with mock.patch(target,new=replacement):
     try:cache.install(offer('next','new'),wall_ms=WALL,mono_ns=MONO,boot_id=BOOT)
     except RulesError as e:assert e.code=='local_write_failed','fault must be an actual local write failure'
     else:raise AssertionError('fault fixture did not fail its atomic operation')
   try:current,_=cache.load(offline=True,wall_ms=WALL,mono_ns=MONO,boot_id=BOOT)
   except RulesError:raise AssertionError('DRD_ATOMIC_CACHE: partial activation displaced the old complete snapshot') from None
   assert current==original,'DRD_ATOMIC_CACHE: failure replaced the old snapshot before complete activation'
   print('PASS DRD_ATOMIC_CACHE '+fault)
