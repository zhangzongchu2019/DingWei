import http.client
from pathlib import Path
import tempfile
import time
import unittest
import urllib.request
from urllib.parse import urlsplit
from _lite_oauth_fixture import Provider, FAKE_BEARER
from sessionhelper.lite_config import LiteConfig, LiteError
from sessionhelper.lite_identity import IdentityOwner
from sessionhelper.lite_oauth import OAuthFlow

class LiteOAuthTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory(prefix='lo-',dir='/tmp');self.addCleanup(self.temp.cleanup);self.home=Path(self.temp.name)

    def test_public_dcr_pkce_roundtrip_and_callback_once_business(self):
        with Provider()as p,IdentityOwner(p.config(self.home))as owner,OAuthFlow(owner)as flow:
            url=flow.begin();callback=p.callback(url)
            with urllib.request.urlopen(callback)as response:
                body=response.read();self.assertEqual(response.status,200);self.assertNotIn(FAKE_BEARER.encode(),body)
            finished=True
            try:flow.finish()
            except LiteError:finished=False
            self.assertTrue(finished,'L02_CODE_S256_MUST_COMPLETE')
            self.assertEqual(owner.bearer(),FAKE_BEARER,'L02_CODE_S256_MUST_COMPLETE')
            self.assertEqual(len(p.exchanges),1);self.assertNotIn('client_secret',p.registrations[0])
            with self.assertRaises(urllib.error.HTTPError)as error:urllib.request.urlopen(callback)
            self.assertEqual(error.exception.code,409)
            with self.assertRaises(LiteError):flow.finish()
            self.assertEqual(len(p.exchanges),1)
            for path in self.home.rglob('*'):
                if path.is_file():self.assertNotIn(flow._verifier.encode(),path.read_bytes())

    def test_wrong_state_business(self):self._reject_callback(state='wrong')
    def test_wrong_issuer_business(self):self._reject_callback(iss='http://127.0.0.1:1')
    def _reject_callback(self,**change):
        with Provider()as p,IdentityOwner(p.config(self.home))as owner,OAuthFlow(owner)as flow:
            url=flow.begin();target=urlsplit(p.callback(url,**change))
            accepted=flow._callback(target.path+'?'+target.query,[flow.callback_host])
            self.assertEqual(accepted,400,'L02_UNBOUND_CALLBACK_MUST_NOT_ACCEPT')
            self.assertEqual(p.exchanges,[]);self.assertFalse((owner.config.state_dir/'token.json').exists())

    def test_wrong_host_path_duplicate_unicode_and_extra_fields_rejected(self):
        with Provider()as p,IdentityOwner(p.config(self.home))as owner,OAuthFlow(owner)as flow:
            target=urlsplit(p.callback(flow.begin()));valid=target.path+'?'+target.query
            for path,hosts in [(valid,['localhost:'+str(flow._server.server_port)]),(valid,[flow.callback_host]*2),(valid.replace(flow.callback_path,'/other'),[flow.callback_host]),(valid+'&state=x',[flow.callback_host]),(valid+'&unexpected=x',[flow.callback_host]),(valid.replace('state=','state=%C3%A9'),[flow.callback_host])]:
                self.assertEqual(flow._callback(path,hosts),400)
            self.assertEqual(flow._callback(valid,[flow.callback_host]),200);flow.finish()

    def test_cancel_timeout_and_post_never_exchange(self):
        with Provider()as p,IdentityOwner(p.config(self.home))as owner:
            with OAuthFlow(owner)as flow:
                target=urlsplit(p.callback(flow.begin(),error='access_denied'));query=target.query
                # Error callback has no code.
                query='&'.join(x for x in query.split('&')if not x.startswith('code='))
                self.assertEqual(flow._callback(target.path+'?'+query,[flow.callback_host]),200)
                with self.assertRaisesRegex(LiteError,'oauth_cancelled'):flow.finish()
            with OAuthFlow(owner)as flow:
                url=flow.begin();flow._deadline=time.monotonic()-1;target=urlsplit(p.callback(url))
                self.assertEqual(flow._callback(target.path+'?'+target.query,[flow.callback_host]),410)
                with self.assertRaisesRegex(LiteError,'oauth_timeout'):flow.finish()
            self.assertEqual(p.exchanges,[])

    def test_foreign_metadata_no_dcr_or_code_leak(self):
        with Provider()as p,IdentityOwner(p.config(self.home))as owner,OAuthFlow(owner)as flow:
            p.metadata_change={'token_endpoint':'https://other.invalid/oauth/token'}
            with self.assertRaisesRegex(LiteError,'authorization_metadata_invalid'):flow.begin()
            self.assertEqual(p.registrations,[]);self.assertEqual(p.exchanges,[])

    def test_loopback_exception_is_explicit_and_numeric_only(self):
        for value,test in [('http://127.0.0.1:9',False),('http://localhost:9',True),('http://127.0.0.1.evil.invalid',True),('http://10.0.4.2',True),('https://x.invalid/path',False),('https://user@x.invalid',False),('https://x.invalid?x',False)]:
            with self.subTest(value=value),self.assertRaises(LiteError):LiteConfig(value,self.home,test)

if __name__=='__main__':unittest.main()
