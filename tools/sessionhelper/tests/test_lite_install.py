"""L01 actual signature, archive, filesystem and standalone-entry business tests."""
import datetime as dt
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import unittest
from unittest.mock import patch,MagicMock
from _lite_test_fixture import Fixture,ROOT,package,lite

class LiteInstallTests(unittest.TestCase):
    def setUp(self):
        self.f=Fixture(self)

    def test_valid_prepares_private_version_and_fixed_root_without_running(self):
        f=self.f;receipt=f.prepare();root=f.home/'.dingwei-lite'
        self.assertEqual(receipt['status'],'prepared');self.assertTrue((root/'0.2.3.1/LITE-PREPARED.json').is_file())
        self.assertEqual(stat.S_IMODE((root/'trust').stat().st_mode),0o700)
        self.assertEqual(stat.S_IMODE((root/'trust/root.pub').stat().st_mode),0o444)
        self.assertEqual((root/'trust/root.pub').read_bytes(),f.pub_a)
        self.assertFalse(f.marker.exists());self.assertFalse((root/'current').exists())

    def test_outer_digest_gate_business(self):
        f=self.f;raw=bytearray(f.artifact.read_bytes());raw[4]^=1;f.artifact.write_bytes(raw)
        # Inner tar/manifest is unchanged: only the signed outer SHA can reject this.
        package.verify(f.artifact)
        try:f.prepare()
        except lite.InstallError:pass
        self.assertFalse((f.home/'.dingwei-lite/0.2.3.1').exists(),'L01_BAD_PACKAGE_MUST_NOT_EXECUTE')
        self.assertFalse(f.marker.exists(),'L01_BAD_PACKAGE_MUST_NOT_EXECUTE')

    def test_pinned_root_rejects_replacement_business(self):
        f=self.f;f.prepare();pin=(f.home/'.dingwei-lite/trust/root.pub').read_bytes()
        (f.base/'sessionhelper/__init__.py').write_text('__version__ = "0.2.3.2"\n');f.commit()
        second=f.root/'second.tgz';release=package.build(f.repo,f.source,second,profile='lite')
        catalog=dict(f.catalog,version='0.2.3.2',sequence=2,sha256=release['sha256'],source_commit=f.source)
        raw,sig=f.sign(catalog,key=f.key_b)
        with patch.dict(sys.modules,{'helper_update_package':package}):
            try:lite.prepare(f.home,f.pub_b,raw,sig,second,platform='linux')
            except lite.InstallError:pass
        self.assertFalse((f.home/'.dingwei-lite/0.2.3.2').exists(),'L01_PINNED_ROOT_MUST_NOT_CHANGE')
        self.assertEqual((f.home/'.dingwei-lite/trust/root.pub').read_bytes(),pin,'L01_PINNED_ROOT_MUST_NOT_CHANGE')

    def test_hardened_digest_mismatch_never_executes_business(self):
        f=self.f;entry=f.root/'candidate.sh';marker=f.root/'hardened-executed'
        entry.write_text('printf x > '+str(marker)+'\n')
        try:lite.verify_and_execute(entry,'0'*64)
        except lite.InstallError:pass
        self.assertFalse(marker.exists(),'L01_HARDENED_BAD_DIGEST_EXECUTIONS_ZERO')
        self.assertEqual(lite.verify_and_execute(entry,lite.digest(entry.read_bytes())),0)
        self.assertTrue(marker.exists())

    def test_entry_and_release_page_disclose_tofu_business(self):
        f=self.f;entry=f.render();env={'PATH':os.environ['PATH'],'HOME':str(f.home),'LC_ALL':'C.UTF-8'}
        proc=subprocess.run(['/bin/sh',str(entry),'--help'],env=env,capture_output=True,text=True,timeout=15)
        self.assertEqual(proc.returncode,0,proc.stderr)
        # Literal independently frozen oracle, not an implementation constant.
        notice='首次安装信任下载源，若下载源已失陷则首次安装不设防'
        page=(ROOT.parents[1]/'docs/lite/RELEASE-TRUST.md').read_text()
        self.assertTrue(notice in proc.stderr and notice in page,'L01_BOTH_ENTRIES_MUST_DISCLOSE_TOFU')
        self.assertIn('独立可信公告',proc.stderr);self.assertIn('独立可信公告',page)

    def test_rendered_installer_is_standalone_and_installs_verified_files(self):
        f=self.f;entry=f.render();raw,sig=f.sign();c=f.root/'catalog.json';s=f.root/'catalog.sig';c.write_bytes(raw);s.write_bytes(sig)
        # Run away from repository with no PYTHONPATH; no download code is imported.
        env={'PATH':os.environ['PATH'],'HOME':str(f.home),'LC_ALL':'C.UTF-8'}
        proc=subprocess.run(['/bin/sh',str(entry),'--catalog',str(c),'--signature',str(s),'--package',str(f.artifact)],cwd=f.home,env=env,capture_output=True,text=True,timeout=20)
        self.assertEqual(proc.returncode,0,proc.stderr);self.assertEqual(json.loads(proc.stdout)['status'],'prepared')
        self.assertFalse(f.marker.exists());self.assertFalse((f.home/'.dingwei-lite/current').exists())

    def test_bad_signature_never_prepares(self):
        with self.assertRaisesRegex(lite.InstallError,'signature_invalid'):self.f.prepare(signature=b'\0'*64)
        self.assertFalse((self.f.home/'.dingwei-lite/trust').exists())

    def test_duplicate_keys_rejected_before_signature_acceptance(self):
        f=self.f;raw,sig=f.sign();duplicate=raw[:-1]+b',"sequence":1}'
        with self.assertRaisesRegex(lite.InstallError,'catalog_invalid'):
            lite.validate_catalog(duplicate,sig,f.pub_a,lite.verifier_tool(),'linux',dt.datetime.now(dt.timezone.utc).timestamp())

    def test_noncanonical_transport_json_uses_same_canonical_signature(self):
        f=self.f;raw,sig=f.sign();pretty=json.dumps(f.catalog,indent=2).encode()
        catalog=lite.validate_catalog(pretty,sig,f.pub_a,lite.verifier_tool(),'linux',dt.datetime.now(dt.timezone.utc).timestamp())
        self.assertEqual(catalog,f.catalog)

    def test_expired_future_wrong_platform_and_wrong_schema_rejected(self):
        f=self.f;now=dt.datetime.now(dt.timezone.utc)
        for change in [dict(valid_until=(now-dt.timedelta(seconds=1)).isoformat().replace('+00:00','Z')),
                       dict(issued_at=(now+dt.timedelta(hours=1)).isoformat().replace('+00:00','Z')),
                       dict(platform='darwin'),dict(sequence=True),dict(format='other'),dict(url=42)]:
            with self.subTest(change=list(change)):
                with self.assertRaises(lite.InstallError):f.prepare(catalog=dict(f.catalog,**change))
        self.assertFalse((f.home/'.dingwei-lite/0.2.3.1').exists())

    def test_internal_profile_package_cannot_be_installed_as_lite(self):
        f=self.f;artifact=f.root/'internal.tgz';r=package.build(f.repo,f.source,artifact)
        with self.assertRaisesRegex(lite.InstallError,'package_catalog_mismatch'):
            f.prepare(catalog=dict(f.catalog,sha256=r['sha256']),artifact=artifact)

    def test_install_root_symlink_cannot_write_outside_business(self):
        f=self.f;outside=f.root/'outside';outside.mkdir(mode=0o700);(f.home/'.dingwei-lite').symlink_to(outside,target_is_directory=True)
        try:f.prepare()
        except (lite.InstallError,OSError):pass
        self.assertFalse((outside/'0.2.3.1').exists(),'L01_UNSAFE_ROOT_MUST_NOT_WRITE')

    def test_insecure_root_and_trust_link_and_partial_trust_fail_closed(self):
        f=self.f;root=f.home/'.dingwei-lite';root.mkdir(mode=0o755);root.chmod(0o755)
        with self.assertRaises(lite.InstallError):f.prepare()
        root.chmod(0o700);trust=root/'trust';trust.mkdir(mode=0o700)
        with self.assertRaises((lite.InstallError,OSError)):f.prepare()
        real=f.root/'public-root';real.write_bytes(f.pub_a);real.chmod(0o444);(trust/'root.pub').symlink_to(real)
        with self.assertRaises((lite.InstallError,OSError)):f.prepare()
        self.assertFalse((root/'0.2.3.1').exists())

    def test_existing_version_is_preserved(self):
        f=self.f;f.prepare();receipt=(f.home/'.dingwei-lite/0.2.3.1/LITE-PREPARED.json').read_bytes()
        with self.assertRaisesRegex(lite.InstallError,'version_already_prepared'):f.prepare()
        self.assertEqual((f.home/'.dingwei-lite/0.2.3.1/LITE-PREPARED.json').read_bytes(),receipt)

    def test_artifact_symlink_and_install_lock_contention_rejected(self):
        import fcntl
        f=self.f;link=f.root/'package-link';link.symlink_to(f.artifact)
        with self.assertRaises(OSError):f.prepare(artifact=link)
        root=f.home/'.dingwei-lite'
        with (root/'install.lock').open('r+')as lock:
            fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
            with self.assertRaisesRegex(lite.InstallError,'installation_busy'):f.prepare()

    def test_missing_tool_and_unsupported_tool_do_not_install(self):
        f=self.f
        with patch.object(lite.shutil,'which',return_value=None):
            with self.assertRaisesRegex(lite.InstallError,'prerequisite_unavailable'):f.prepare()
        with patch.object(lite,'openssl_verify',return_value=False):
            with self.assertRaisesRegex(lite.InstallError,'prerequisite_unavailable'):f.prepare()
        self.assertFalse((f.home/'.dingwei-lite').exists())

    def test_download_transport_rejects_unsafe_urls_and_redirect(self):
        for url in ['http://example.invalid/x','https://u:p@example.invalid/x','https://example.invalid/x?token=x','https://example.invalid/x#x',' https://example.invalid/x']:
            with self.assertRaises(lite.InstallError):lite.download(url,64)
        with self.assertRaisesRegex(lite.InstallError,'redirect_denied'):lite.NoRedirect().redirect_request(None,None)

    def test_download_has_no_proxy_auth_or_cookie_and_bounds_bytes(self):
        f=self.f;response=MagicMock();response.status=200;response.read.side_effect=[b'12345',b''];opener=MagicMock();opener.open.return_value.__enter__.return_value=response
        with patch.object(lite.urllib.request,'build_opener',return_value=opener)as factory:
            with self.assertRaisesRegex(lite.InstallError,'download_limit'):lite.download('https://example.invalid/x',4)
            handlers=factory.call_args.args;self.assertEqual(handlers[0].proxies,{})
            req=opener.open.call_args.args[0];self.assertEqual(set(dict(req.header_items())),{'User-agent'})

    def test_download_checks_deadline_even_after_empty_final_read(self):
        response=MagicMock();response.status=200;response.read.return_value=b'';opener=MagicMock();opener.open.return_value.__enter__.return_value=response
        with patch.object(lite.urllib.request,'build_opener',return_value=opener), patch.object(lite.time,'monotonic',side_effect=[0,1,61]):
            with self.assertRaisesRegex(lite.InstallError,'download_limit'):lite.download('https://example.invalid/x',64)

if __name__=='__main__':unittest.main()
