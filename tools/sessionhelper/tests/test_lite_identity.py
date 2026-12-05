import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch
from _lite_oauth_fixture import Provider, FAKE_BEARER, ROOT
from sessionhelper.lite_config import LiteConfig, LiteError, SCOPE_TEXT
from sessionhelper.lite_identity import IdentityOwner
from sessionhelper.lite_oauth import OAuthFlow

def token():return dict(access_token=FAKE_BEARER,token_type='Bearer',expires_in=10,scope=SCOPE_TEXT)

class LiteIdentityTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory(prefix='li-',dir='/tmp');self.addCleanup(self.temp.cleanup)
        self.home=Path(self.temp.name);self.config=LiteConfig('https://example.invalid',self.home)

    def test_second_owner_has_zero_dcr_business(self):
        with Provider()as p,IdentityOwner(p.config(self.home))as first:
            accepted=False
            try:
                with IdentityOwner(p.config(self.home))as second,OAuthFlow(second)as flow:
                    flow.begin();accepted=True
            except LiteError:pass
            self.assertFalse(accepted,'L02_SECOND_OWNER_MUST_STOP_BEFORE_DCR')
            self.assertEqual(p.registrations,[],'L02_SECOND_OWNER_MUST_STOP_BEFORE_DCR')
            first.save(token());self.assertEqual(first.bearer(),FAKE_BEARER)

    def test_owner_required_before_identity_access(self):
        owner=IdentityOwner(self.config)
        for operation in (owner.load,lambda:owner.save(token()),owner.bearer,lambda:OAuthFlow(owner)):
            with self.assertRaisesRegex(LiteError,'owner_lock_required'):operation()

    def test_identity_mode_business(self):
        with IdentityOwner(self.config)as owner:
            owner.save(token());path=self.config.state_dir/'token.json'
            self.assertEqual(stat.S_IMODE(path.stat().st_mode),0o600,'L02_IDENTITY_MUST_BE_PRIVATE')
            self.assertEqual(stat.S_IMODE(path.parent.stat().st_mode),0o700)
            path.chmod(0o644)
            with self.assertRaises(LiteError):owner.load()

    def test_child_environment_and_config_no_bearer_business(self):
        with IdentityOwner(self.config)as owner:
            owner.save(token())
            env=owner.child_environment({'PATH':os.environ['PATH'],'HOME':str(self.home),'SH_SECRET':FAKE_BEARER,'DINGWEI_TOKEN':FAKE_BEARER,'LANG':FAKE_BEARER})
            config=owner.mcp_config(sys.executable)
            self.assertNotIn(FAKE_BEARER,json.dumps([env,config]),'L02_CHILD_MUST_NEVER_RECEIVE_BEARER')
            result=subprocess.run([sys.executable,'-I','-c','import os,json;print(json.dumps(dict(os.environ)))'],env=env,capture_output=True,text=True,timeout=5)
            self.assertEqual(result.returncode,0);self.assertNotIn(FAKE_BEARER,result.stdout)
            self.assertNotIn('SH_SECRET',result.stdout);self.assertEqual(config['env']['SH_PROFILE'],'external')
            self.assertNotIn('token.json',json.dumps(config));self.assertNotIn('access_token',repr(owner))

    def test_symlink_file_and_lock_rejected(self):
        with IdentityOwner(self.config)as owner:
            owner.save(token());path=self.config.state_dir/'token.json';other=self.home/'elsewhere';path.rename(other);path.symlink_to(other)
            with self.assertRaises(LiteError):owner.load()
            with self.assertRaises((ValueError,OSError)):owner.save(token())
        lock=self.config.state_dir/'owner.lock';lock.unlink();lock.symlink_to(other)
        with self.assertRaises(OSError):
            with IdentityOwner(self.config):pass

    def test_saved_expiry_is_not_authority_for_sliding_hub_lease(self):
        with IdentityOwner(self.config)as owner:
            with patch('sessionhelper.lite_identity.time.time',return_value=100):owner.save(token())
        with patch('sessionhelper.lite_identity.time.time',return_value=999999),IdentityOwner(self.config)as owner:
            owner.load();self.assertEqual(owner.bearer(),FAKE_BEARER)
            self.assertEqual(owner.public_status()['authorization_status'],'not_verified')
            self.assertFalse(owner.public_status()['cli_started'])

    def test_issuer_resource_scope_and_refresh_fields_fail_closed(self):
        with IdentityOwner(self.config)as owner:
            for change in [dict(scope='send_message'),dict(expires_in=True),dict(refresh_token='not-supported')]:
                with self.assertRaises(LiteError):owner.save(dict(token(),**change))
            owner.save(token());path=self.config.state_dir/'token.json';value=json.loads(path.read_text());value['issuer']='https://other.invalid';path.write_text(json.dumps(value))
            with self.assertRaises(LiteError):owner.load()

if __name__=='__main__':unittest.main()
