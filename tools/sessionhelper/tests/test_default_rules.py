import base64
import concurrent.futures
import copy
import datetime as dt
import errno
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest import mock

from sessionhelper.default_rules import (DAY_MS, NAMES, RulesCache, RulesError,
    canonical, digest, strict_json, validate_manifest, validate_offer)

WALL = 1_800_000_000_000
MONO = 123_000_000_000
BOOT = "fixture-boot"

def offer(version="rules-test.1", variant=""):
    docs = {NAMES[0]: b"Full rules\n"+variant.encode(), NAMES[1]: b"Summary\n"+variant.encode()}
    manifest = dict(schema="default-rules/v1", version=version, source_commit="1"*40,
        files=[dict(name=name, bytes=len(docs[name]), sha256=digest(docs[name])) for name in NAMES])
    manifest["manifest_sha256"] = digest(canonical(manifest))
    return dict(manifest=manifest, files={k:base64.b64encode(v).decode() for k,v in docs.items()},
        activation_seq="1",cache_scope="a"*64,
        valid_until=dt.datetime.fromtimestamp((WALL+DAY_MS)/1000,dt.timezone.utc).isoformat().replace("+00:00","Z"))

class DefaultRulesSnapshotTests(unittest.TestCase):
    def test_cross_language_canonical_vector(self):
        value=offer()
        self.assertEqual(value["manifest"]["manifest_sha256"],"92fecd48d1dbe64b42cfbd695b6fcc2603c5fbd11fa1f6cff6ec3ffcddda7633")
        validate_manifest(value["manifest"])
        parsed,docs,_=validate_offer(value)
        self.assertEqual(docs[NAMES[0]],b"Full rules\n")

    def test_duplicate_unknown_bad_encoding_and_size_reject(self):
        for raw in (b'{"x":1,"x":2}',b'{"a":{"b":1,"b":2}}',b'{"v":NaN}',b'{"v":1.0}',b'{} {}',b'\xff',b'null'):
            with self.subTest(raw=raw),self.assertRaises(RulesError): strict_json(raw)
        for kind in ("body","case","length","extra","path","order","base64","bool-length","zero-seq","bad-time"):
            with self.subTest(kind=kind):
                value=offer()
                if kind=="body":value["files"][NAMES[0]]=base64.b64encode(b"tampered").decode()
                elif kind=="case":value["manifest"]["Schema"]=value["manifest"].pop("schema")
                elif kind=="length":value["manifest"]["files"][0]["bytes"]+=1
                elif kind=="extra":value["headers"]={"not-accepted":"private"}
                elif kind=="path":value["files"]["../private.md"]=value["files"].pop(NAMES[0])
                elif kind=="order":value["manifest"]["files"].reverse()
                elif kind=="base64":value["files"][NAMES[0]]+="\n"
                elif kind=="bool-length":value["manifest"]["files"][0]["bytes"]=True
                elif kind=="zero-seq":value["activation_seq"]="01"
                elif kind=="bad-time":value["valid_until"]="2027-01-01Z"
                with self.assertRaises(RulesError):validate_offer(value)

class DefaultRulesCacheTests(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory(prefix="rules-fixture-")
        self.addCleanup(self.tmp.cleanup)
        self.root=Path(self.tmp.name)/"rules"
        self.cache=RulesCache(str(self.root),"fixture-origin|fixture-principal|project:none")
        self.private=Path(self.tmp.name)/"AGENTS.md"
        self.private.write_bytes(b"PRIVATE INSTRUCTIONS MUST SURVIVE")

    def install(self,value=None):
        return self.cache.install(value or offer(),wall_ms=WALL,mono_ns=MONO,boot_id=BOOT)

    def load(self,age=0,**changes):
        args=dict(offline=True,wall_ms=WALL+age,mono_ns=MONO+age*1_000_000,boot_id=BOOT)
        args.update(changes)
        return self.cache.load(**args)

    def test_atomic_success_bytes_modes_and_private_files(self):
        value,path=self.install()
        self.assertEqual(self.load()[0],value)
        self.assertIn(b"Full rules\n",Path(path).read_bytes())
        self.assertEqual(Path(path).stat().st_mode&0o777,0o600)
        self.assertEqual(self.private.read_bytes(),b"PRIVATE INSTRUCTIONS MUST SURVIVE")

    def test_clock_and_exact_24_hour_boundary(self):
        self.install();self.load(DAY_MS)
        for kind,changes,code in (
            ("expired",dict(age=DAY_MS+1),"cache_expired"),
            ("rollback",dict(wall_ms=WALL-1),"clock_uncertain"),
            ("reboot",dict(boot_id="other-boot"),"clock_uncertain"),
            ("monotonic-reset",dict(mono_ns=MONO-1_000_000),"clock_uncertain"),
            ("wall-jump",dict(wall_ms=WALL+600_001),"clock_uncertain")):
            with self.subTest(kind=kind):
                age=changes.pop("age",0)
                with self.assertRaises(RulesError) as caught:self.load(age,**changes)
                self.assertEqual(caught.exception.code,code)

    def test_integrity_failure_does_not_change_last_good(self):
        original,_=self.install()
        bad=offer("rules-test.2","different")
        bad["files"][NAMES[1]]=base64.b64encode(b"mismatch").decode()
        with self.assertRaises(RulesError) as caught:self.install(bad)
        self.assertEqual(caught.exception.code,"integrity_failed")
        self.assertEqual(self.load()[0],original)

    def test_second_file_write_failure_preserves_whole_old_snapshot(self):
        original,_=self.install()
        write=self.cache._write
        def fail(parent,name,raw):
            if name==NAMES[1]:raise OSError(errno.ENOSPC,"synthetic disk full")
            return write(parent,name,raw)
        with mock.patch.object(self.cache,"_write",side_effect=fail):
            with self.assertRaises(RulesError) as caught:self.install(offer("rules-test.2","new"))
        self.assertEqual(caught.exception.code,"local_write_failed")
        self.assertEqual(self.load()[0],original)

    def test_every_cache_use_rehashes_bodies_and_derived_context(self):
        _,path=self.install()
        Path(path).write_bytes(b"DERIVED CONTEXT TAMPER")
        with self.assertRaises(RulesError) as caught:self.load()
        self.assertEqual(caught.exception.code,"integrity_failed")

    def test_cache_isolated_by_local_identity(self):
        self.install()
        other=RulesCache(str(self.root),"fixture-origin|another-principal|project:none")
        with self.assertRaises(RulesError) as caught:other.load(offline=False)
        self.assertEqual(caught.exception.code,"no_cache")

    def test_root_symlink_cannot_write_private_directory(self):
        outside=Path(self.tmp.name)/"private";outside.mkdir()
        self.root.symlink_to(outside,target_is_directory=True)
        with self.assertRaises(RulesError):self.install()
        self.assertEqual(list(outside.iterdir()),[])

    def test_body_symlink_and_hardlink_reject_without_private_rewrite(self):
        _,path=self.install();body=Path(path).parent/NAMES[0]
        body.unlink();body.symlink_to(self.private)
        with self.assertRaises(RulesError):self.load()
        body.unlink();os.link(self.private,body)
        with self.assertRaises(RulesError):self.load()
        self.assertEqual(self.private.read_bytes(),b"PRIVATE INSTRUCTIONS MUST SURVIVE")

    def test_concurrent_install_keeps_each_returned_pin_and_one_complete_pointer(self):
        values=[offer("rules-test."+str(i),"variant-"+str(i)) for i in range(1,5)]
        def worker(value):
            cache=RulesCache(str(self.root),"fixture-origin|fixture-principal|project:none")
            installed,path=cache.install(value,wall_ms=WALL,mono_ns=MONO,boot_id=BOOT)
            self.assertEqual(installed["manifest"]["version"],value["manifest"]["version"])
            self.assertIn(value["manifest"]["version"].encode(),Path(path).read_bytes())
            return installed
        with concurrent.futures.ThreadPoolExecutor(4) as executor:
            results=list(executor.map(worker,values))
        self.assertIn(self.load()[0],[v for v in results])


    def test_denial_persists_and_only_fresh_validated_install_can_recover(self):
        original,path=self.install();token=self.cache.denial_token()
        self.cache.mark_denied('revoked')
        with self.assertRaisesRegex(RulesError,'revoked'):self.load()
        with self.assertRaisesRegex(RulesError,'revoked'):
            self.cache.install(offer('new','new'),wall_ms=WALL,mono_ns=MONO,boot_id=BOOT,expected_denial=token)
        self.assertIn('Full rules',self.cache.verify_pin(original,path),'known denial preserves forensic old bytes without authorizing offline reuse')
        current=self.cache.denial_token()
        fresh,_=self.cache.install(offer('new','new'),wall_ms=WALL,mono_ns=MONO,boot_id=BOOT,expected_denial=current)
        self.assertEqual(self.load()[0],fresh);self.assertIsNone(self.cache.denial_token())

    def test_corrupt_denial_is_not_an_offline_cache_success(self):
        self.install();self.cache.mark_denied('auth_failed')
        marker=self.root/self.cache.binding/'denied.json';marker.write_bytes(b'{"schema":"default-rules/v1","reason":[],"token":"bad"}')
        with self.assertRaisesRegex(RulesError,'integrity_failed'):self.load()

if __name__=="__main__":unittest.main()
