"""Immutable source export and private-state boundaries for the lite profile."""
from pathlib import Path
import unittest
from _lite_test_fixture import Fixture,ROOT,package

class LitePackageTests(unittest.TestCase):
    def setUp(self):self.f=Fixture(self)

    def test_lite_profile_preserves_internal_default_and_is_deterministic(self):
        f=self.f;other=f.root/'identical.tgz';package.build(f.repo,f.source,other,profile='lite')
        self.assertEqual(other.read_bytes(),f.artifact.read_bytes())
        manifest,files=package.verify(other);self.assertEqual(manifest['profile'],'lite')
        self.assertNotIn('profile',package.verify(getattr(self, 'internal')())[0])
        self.assertTrue(all('test' not in Path(n).parts and '.ssh' not in Path(n).parts for n in files))

    def internal(self):
        f=self.f;out=f.root/'internal.tgz';package.build(f.repo,f.source,out);return out

    def test_private_path_never_enters_package_business(self):
        f=self.f;p=f.base/'sessionhelper/.ssh/identity.py';p.parent.mkdir();p.write_text('PUBLIC_SYNTHETIC_MARKER = True\n');f.commit();out=f.root/'private.tgz'
        try:package.build(f.repo,f.source,out,profile='lite')
        except package.PackageError:pass
        self.assertFalse(out.exists(),'L01_PRIVATE_PATHS_MUST_NOT_ENTER_PACKAGE')

    def test_tracked_env_keys_and_ignored_private_paths_rejected(self):
        f=self.f
        for i,name in enumerate(['env.json','id_ed25519','state/value.json','.codex/auth.json']):
            with self.subTest(name=name):
                p=f.base/name;p.parent.mkdir(parents=True,exist_ok=True);p.write_text('SYNTHETIC_NOT_A_CREDENTIAL');f.commit()
                with self.assertRaisesRegex(package.PackageError,'forbidden_private_state'):package.build(f.repo,f.source,f.root/('blocked'+str(i)),profile='lite')
                p.unlink();f.commit()
        (f.repo/'.gitignore').write_text('tools/sessionhelper/.ssh/\n');f.commit();p=f.base/'.ssh/public-test';p.parent.mkdir();p.write_text('not a real key')
        with self.assertRaisesRegex(package.PackageError,'forbidden_private_state'):package.build(f.repo,f.source,f.root/'ignored',profile='lite')

    def test_renderer_is_deterministic_embeds_only_public_root_and_same_source(self):
        f=self.f;first=f.render();second=f.root/'second.sh';package.render_lite_installer(f.repo,f.source,f.pub_a,second)
        self.assertEqual(first.read_bytes(),second.read_bytes());self.assertNotIn(f.key_a.read_bytes(),first.read_bytes())
        self.assertNotIn(b'\nraise SystemExit("installer_template_requires_release_rendering")\n',first.read_bytes())

    def test_dirty_source_and_non_ed25519_root_fail_before_output(self):
        f=self.f;(f.repo/'untracked').write_text('x')
        with self.assertRaisesRegex(package.PackageError,'source_not_clean'):f.render()
        (f.repo/'untracked').unlink()
        with self.assertRaisesRegex(package.PackageError,'public_root_invalid'):f.render(root=b'not a key')

if __name__=='__main__':unittest.main()
