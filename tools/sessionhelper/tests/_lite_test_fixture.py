"""Synthetic Git release and publicly known test material; never production keys."""
import base64
import datetime as dt
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
from unittest.mock import patch
import package_release as package
from sessionhelper import lite_install as lite

ROOT = Path(__file__).resolve().parents[1]

class Fixture:
    def __init__(self, case):
        lite.verifier_tool()
        self.tmp = tempfile.TemporaryDirectory(prefix='lite-l01-fixture-')
        case.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.home = self.root / 'home'; self.home.mkdir(mode=0o700)
        self.repo = self.root / 'repo'; self.repo.mkdir()
        self.base = self.repo / 'tools/sessionhelper'
        (self.base / 'sessionhelper').mkdir(parents=True)
        (self.base / 'update_launcher').mkdir()
        self.marker = self.root / 'package-executed'
        (self.base / 'sessionhelper/__init__.py').write_text('__version__ = "0.2.3.1"\n')
        (self.base / 'sessionhelper/__main__.py').write_text(
            'from pathlib import Path;Path(' + repr(str(self.marker)) + ').write_text("test only")\n')
        for name in ('bootstrap.py', 'package_release.py', 'requirements-runtime.lock', 'install-lite.sh', 'run-lite.sh',
                     'sessionhelper/default_rules.py', 'sessionhelper/lite_install.py',
                     'update_launcher/guard.py', 'update_launcher/launcher_main.py', 'update_launcher/mcp_forwarder.py'):
            shutil.copyfile(ROOT / name, self.base / name)
        self.git('init', '-q'); self.commit()
        # RFC8032 vector 2 seed. Public test-only material, not a credential.
        self.key_a, self.pub_a = self.test_key('a', bytes.fromhex('4ccd089b28ff96da9db6c346ec114e0f5b8a319f35aba624da8cf6ed4fb8a6fb'))
        self.key_b, self.pub_b = self.test_key('b', bytes.fromhex('9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60'))
        self.artifact = self.root / 'release.tgz'
        self.release = package.build(self.repo, self.source, self.artifact, profile='lite')
        now = dt.datetime.now(dt.timezone.utc)
        self.catalog = dict(format='dingwei-lite-catalog/v1', version='0.2.3.1', platform='linux',
                            url='https://example.invalid/public/lite/package.tgz',
                            sha256=self.release['sha256'], min_version='0.2.3.1', sequence=1,
                            issued_at=(now-dt.timedelta(minutes=1)).isoformat().replace('+00:00','Z'),
                            valid_until=(now+dt.timedelta(days=1)).isoformat().replace('+00:00','Z'),
                            source_commit=self.source)

    def git(self,*args):
        return subprocess.check_output(['git','-C',str(self.repo),'-c','user.name=coder56solzzc',
                                       '-c','user.email=coder56solzzc@dingwei.local',*args],stderr=subprocess.DEVNULL).decode().strip()

    def commit(self):
        self.git('add','.'); self.git('commit','-qm','synthetic lite fixture'); self.source=self.git('rev-parse','HEAD'); return self.source

    def test_key(self,name,seed):
        key=self.root/(name+'.test-der');lite.create_file(key,bytes.fromhex('302e020100300506032b657004220420')+seed)
        public=subprocess.check_output(['openssl','pkey','-inform','DER','-in',str(key),'-pubout'],stderr=subprocess.DEVNULL)
        return key,public

    def sign(self,catalog=None,key=None):
        raw=lite.canonical(self.catalog if catalog is None else catalog); path=self.root/'sign-input';path.write_bytes(raw)
        sig=subprocess.check_output(['openssl','pkeyutl','-sign','-inkey',str(key or self.key_a),'-keyform','DER','-rawin','-in',str(path)],stderr=subprocess.DEVNULL)
        return raw,sig

    def prepare(self,root=None,catalog=None,signature=None,artifact=None):
        raw,sig=self.sign(catalog)
        with patch.dict(sys.modules,{'helper_update_package':package}):
            return lite.prepare(self.home,root or self.pub_a,raw,signature if signature is not None else sig,artifact or self.artifact,platform='linux')

    def render(self,root=None):
        out=self.root/'installer.sh'; package.render_lite_installer(self.repo,self.source,root or self.pub_a,out);return out
