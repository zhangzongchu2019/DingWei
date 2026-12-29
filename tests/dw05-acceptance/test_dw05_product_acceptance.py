#!/usr/bin/env python3
"""统一门里的**产品验收调用**：把 `DW05-AD-002-S16` 的产品侧状态真正消费掉。"""
import copy
import hashlib
import hmac
import json
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE / 'harness'))
sys.path.insert(0, str(HERE))
import skips                                           # noqa: E402

import dw05_declared as declared                       # noqa: E402
import dw05_product_acceptance as acceptance           # noqa: E402

REPO = Path(declared.product_repo_root())


class ProductAcceptanceTests(unittest.TestCase):
    def test_cli_runs_and_prints_a_consumable_line(self):
        out = subprocess.run(
            [sys.executable, '-B',
             str(HERE / 'harness' / 'dw05_product_acceptance.py'),
             '--require', declared.PRODUCT_VERIFIED],
            capture_output=True, text=True,
            env=dict(os.environ, PYTHONDONTWRITEBYTECODE='1'))
        self.assertIn('PRODUCT_ACCEPTANCE status=', out.stdout,
                      f'[DW05-MUT-K84] 产品验收调用没吐出可消费的那一行: {out}')
        self.assertNotEqual(
            out.returncode, 0,
            f'[DW05-MUT-K84] 128 字节门槛尚未实测，--require verified MUST NOT '
            f'返回 0: {out.stdout}')
        self.assertIn('byte_budget', out.stdout,
                      f'[DW05-MUT-K84] 没点名尚未实测的那条门槛: {out.stdout}')

    def test_gate_can_be_made_to_require_verified(self):
        rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED)
        hard = os.environ.get('DW05_REQUIRE_PRODUCT_VERIFIED') == '1'
        if hard:
            self.assertEqual(
                rc, 0,
                f'[DW05-MUT-K99] 已要求产品达到 verified，但实际是 '
                f'{rep["status"]}（未实测门槛 {rep["not_observed"]}，'
                f'前置缺失 {len(rep["prereq"])} 条）；'
                f'状态上限＝{rep["status_ceiling"]}，{rep["ceiling_reason"]}')
        else:
            self.assertNotEqual(
                rc, 0,
                f'[DW05-MUT-K99] 产品侧尚未达到 verified 时 MUST NOT 返回 0: '
                f'{rep["status"]}')
            self.assertTrue(
                rep['not_observed'] or rep['prereq'],
                '[DW05-MUT-K99] 既没有未实测门槛也没有前置缺失，那就该能 verified')

    def test_exit_code_maps_the_three_statuses(self):
        cfg = declared.load_product_log_config()
        line = self._real_line(cfg)
        bound = copy.deepcopy(cfg)
        bound['product_verification'].update(
            status=declared.PRODUCT_PARTIAL,
            raw_sample_sha256=hashlib.sha256(line.encode()).hexdigest())

        rc, rep = acceptance.acceptance(declared.PRODUCT_PARTIAL, bound, line)
        self.assertEqual((rc, rep['status']), (0, declared.PRODUCT_PARTIAL),
                         f'[DW05-MUT-K85] 达到要求的档位却没返回 0: {rep}')

        rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED, bound, line)
        self.assertEqual((rc, rep['status']), (2, declared.PRODUCT_PARTIAL),
                         f'[DW05-MUT-K85] 低于要求的档位 MUST 返回 2: {rep}')

        broken = copy.deepcopy(bound)
        broken['product_verification']['raw_sample_sha256'] = '0' * 64
        rc, rep = acceptance.acceptance(declared.PRODUCT_UNVERIFIED, broken,
                                        line)
        self.assertEqual((rc, rep['status']), (1, declared.PRODUCT_FAILED),
                         f'[DW05-MUT-K85] 产品侧有真红 MUST 返回 1: {rep}')

        rc, rep = acceptance.acceptance(declared.PRODUCT_PARTIAL, cfg, None)
        self.assertEqual((rc, rep['status']), (2, declared.PRODUCT_UNVERIFIED),
                         f'[DW05-MUT-K85] 没样本时 MUST 是未验证且返回 2: {rep}')
        # 🔴 前置缺失不是达标：哪怕只要求最低那一档，也 MUST NOT 返回 0。
        rc, rep = acceptance.acceptance(declared.PRODUCT_UNVERIFIED, cfg, None)
        self.assertEqual(rc, 2,
                         f'[DW05-MUT-K85] 前置缺失却按达标返回 0: {rep}')

    def test_this_consumer_is_registered_in_the_unified_gate(self):
        gate_path = REPO / 'scripts' / 'dw05' / 'run-gate.sh'
        if not gate_path.exists():                # 隔离目录里没有仓里的脚本
            self.skipTest(
                'test_this_consumer_is_registered_in_the_unified_gate：'
                f'跳过条件＝取不到 {gate_path}（判据件被拷到仓外跑时如此）；'
                '设 DW05_REPO_ROOT 指向仓根即可照跑')
        gate = gate_path.read_text(encoding='utf-8')
        self.assertIn('tests/dw05-acceptance/test_dw05_product_acceptance.py',
                      gate,
                      '[DW05-MUT-K86] 产品验收调用没登记进 run-gate.sh')

    def test_thresholds_are_structured_not_a_prose_hint(self):
        cfg = declared.load_product_log_config()
        self.assertIn('thresholds', cfg,
                      '[DW05-MUT-K87] 留档里没有结构化的门槛状态')
        for key in ('preview_threshold', 'byte_budget'):
            blk = cfg['thresholds'][key]
            self.assertIn(blk['status'], (declared.THRESHOLD_OBSERVED,
                                          declared.THRESHOLD_NOT_OBSERVED))
            self.assertTrue(blk.get('evidence'),
                            f'[DW05-MUT-K87] 门槛 {key} 没写读数来源')
        stripped = copy.deepcopy(cfg)
        stripped.pop('thresholds')
        self.assertTrue(
            any('thresholds' in f
                for f in declared.validate_product_log_config(stripped)),
            '[DW05-MUT-K87] 把门槛那一栏整个删掉竟然不红')
        self.assertEqual(cfg['thresholds']['byte_budget']['status'],
                         declared.THRESHOLD_NOT_OBSERVED,
                         '[DW05-MUT-K87] 128 字节边界尚未实测，状态要照实写')
        flipped = copy.deepcopy(cfg)
        flipped['thresholds']['byte_budget']['status'] = \
            declared.THRESHOLD_OBSERVED
        found = declared.validate_product_log_config(flipped)
        self.assertTrue(any('没给边界读数' in f for f in found),
                        f'[DW05-MUT-K87] 只改状态位竟然没红: {found}')
        self.assertTrue(any('没钉住取到这条边界' in f for f in found),
                        f'[DW05-MUT-K87] 没要求钉住那份样本的摘要: {found}')

    def test_only_flipping_the_status_bit_cannot_reach_rc_zero(self):
        cfg = declared.load_product_log_config()
        line = self._real_line(cfg)
        c = copy.deepcopy(cfg)
        c['thresholds']['byte_budget']['status'] = declared.THRESHOLD_OBSERVED
        c['thresholds']['preview_threshold']['status'] = \
            declared.THRESHOLD_OBSERVED
        c['product_verification'].update(
            status=declared.PRODUCT_VERIFIED,
            raw_sample_sha256=hashlib.sha256(line.encode()).hexdigest())
        rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED, c, line)
        self.assertEqual((rc, rep['status']), (1, declared.PRODUCT_FAILED),
                         f'[DW05-MUT-K96] 只改状态位竟然拿到了 rc={rc}: {rep}')
        self.assertTrue(any('没给边界读数' in f for f in rep['findings']),
                        f'[DW05-MUT-K96] 没报状态位缺实际读数: {rep["findings"]}')

    def test_nonexistent_commit_cannot_reach_rc_zero(self):
        # 🔴 绕法二：把两处 SHA 同改成**不存在的对象**，源码核不了却仍 rc=0。
        cfg = declared.load_product_log_config()
        line = self._real_line(cfg)
        c = copy.deepcopy(cfg)
        c['source']['commit'] = 'b' * 40
        c['product_verification'].update(
            status=declared.PRODUCT_VERIFIED,
            sample_commit='b' * 40,
            raw_sample_sha256=hashlib.sha256(line.encode()).hexdigest())
        rc, rep = acceptance.acceptance(declared.PRODUCT_UNVERIFIED, c, line)
        self.assertTrue(any('取不到产品源码' in f for f in rep['prereq']),
                        f'[DW05-MUT-K97] 没报取不到产品源码: {rep["prereq"]}')
        self.assertNotEqual(rep['status'], declared.PRODUCT_VERIFIED,
                            f'[DW05-MUT-K97] 源码核不了却判了已验证: {rep}')
        self.assertNotEqual(
            rc, 0, f'[DW05-MUT-K97] 源码前置缺失却仍 rc=0: {rep}')

    def test_truncated_or_empty_field_sample_is_rejected(self):
        # 逐字段拒绝**残缺样本**：空值与未闭合的引号都不许当产品读数。
        cfg = declared.load_product_log_config()
        pre = cfg['log_exit']['field_prefix']
        found = declared.check_sample_batch(
            self._real_line(cfg) + f' {pre}peer_project=""', cfg)
        self.assertTrue(any('的值是空的' in f for f in found),
                        f'[DW05-MUT-K98] 空值字段没被拒: {found}')
        found = declared.check_sample_batch(
            f'{pre}intent="abcdef' + cfg['markers']['truncated'], cfg)
        self.assertTrue(found, '[DW05-MUT-K98] 残缺那一行没被拒')

    def test_unmarked_declared_field_in_a_real_line_is_red(self):
        cfg = declared.load_product_log_config()
        line = self._real_line(cfg) + ' declared.peer_project="' + 'x' * 140 + '"'
        found = declared.check_sample_batch(line, cfg)
        self.assertTrue(any('认不出脱敏标记' in f for f in found),
                        f'[DW05-MUT-K88] 未标记的自述字段被跳过了: {found}')
        self.assertTrue(any('超过留档预算' in f for f in found),
                        f'[DW05-MUT-K88] 超预算的那条没报: {found}')

    def test_handmade_bare_fields_are_not_product_readings(self):
        cfg = declared.load_product_log_config()
        m_tr = cfg['markers']['truncated']
        bare = f'intent="abcdef{m_tr}" thread_ref="{cfg["markers"]["masked"]}"'
        found = declared.check_sample_batch(bare, cfg)
        self.assertTrue(any('没有一个带' in f for f in found),
                        f'[DW05-MUT-K89] 裸字段竟被当成产品读数: {found}')
        c = copy.deepcopy(cfg)
        c['product_verification'].update(
            status=declared.PRODUCT_PARTIAL,
            raw_sample_sha256=hashlib.sha256(bare.encode()).hexdigest())
        rep = declared.product_verification_report(c, sample=bare)
        self.assertEqual(rep['status'], declared.PRODUCT_FAILED,
                         f'[DW05-MUT-K89] 自填摘要的裸字段还是过了: {rep}')

    def test_artifact_is_checked_against_product_source(self):
        # 双边同改提交坐标、或改掉留档预算：绑定只证局部一致，要拿**产品源码**核。
        cfg = declared.load_product_log_config()
        bad, prereq = declared.check_artifact_against_product_source(cfg)
        self.assertEqual((bad, prereq), ([], []),
                         f'[DW05-MUT-K90] 仓内留档与产品源码对不上: {bad}{prereq}')
        moved = copy.deepcopy(cfg)
        moved['field_max_bytes'] = 96
        bad, _ = declared.check_artifact_against_product_source(moved)
        self.assertTrue(any('产品常量' in f for f in bad),
                        f'[DW05-MUT-K90] 改掉留档预算竟然没被产品源码逮住: {bad}')
        faked = copy.deepcopy(cfg)
        faked['source']['commit'] = 'a' * 40
        bad, prereq = declared.check_artifact_against_product_source(faked)
        self.assertTrue(any('取不到产品源码' in f for f in prereq),
                        f'[DW05-MUT-K90] 编一个提交坐标竟然没被逮住: {prereq}')

    @staticmethod
    def _capture(inputs, output_sha256, entry='Node.AdmissionLogLine',
                 attest_key=None):
        """造一条自洽的捕获记录：输入、原始输出摘要、来源绑成一条。"""
        cap = {'entry': entry, 'method': '真实出口捕获',
               'inputs': inputs, 'output_sha256': output_sha256}
        cap['record_sha256'] = declared.capture_record_digest(cap)
        if attest_key is not None:
            payload = '|'.join([cap['entry'], cap['method'],
                                json.dumps(inputs, ensure_ascii=False,
                                           sort_keys=True),
                                output_sha256])
            cap['attestation'] = {
                'type': declared.ATTEST_EXTERNAL,
                'signature': hmac.new(attest_key.encode(), payload.encode(),
                                      'sha256').hexdigest()}
        return cap

    def _observed_cfg(self, line, cp_inputs=None, bytes_edge=None,
                      capture_entry='Node.AdmissionLogLine',
                      attest_key=None):
        """判什么见断言。"""
        cfg = copy.deepcopy(declared.load_product_log_config())
        digest = hashlib.sha256(line.encode()).hexdigest()
        cap, mult = cfg['preview_max_codepoints'], cfg['preview_multiple']
        inputs = (cp_inputs if cp_inputs is not None
                  else [cap * mult, cap * mult + 1])
        cfg['thresholds']['preview_threshold'].update(
            status=declared.THRESHOLD_OBSERVED,
            boundary_codepoints=cap * mult + 1,
            boundary_inputs=inputs,
            boundary_sample_sha256=digest,
            capture=self._capture(inputs, digest, entry=capture_entry,
                                  attest_key=attest_key))
        cfg['thresholds']['byte_budget'].update(
            status=declared.THRESHOLD_OBSERVED,
            boundary_bytes=(bytes_edge if bytes_edge is not None
                            else cfg['field_max_bytes']),
            boundary_inputs=None,
            boundary_sample_sha256=digest,
            capture=self._capture(None, digest, entry=capture_entry,
                                  attest_key=attest_key))
        cfg['product_verification'].update(status=declared.PRODUCT_VERIFIED,
                                           raw_sample_sha256=digest)
        return cfg

    def test_real_output_with_wrong_boundary_inputs_is_rejected(self):
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        cfg = self._observed_cfg(line, cp_inputs=[1, 30])
        found = declared.validate_product_log_config(cfg)
        self.assertTrue(any('boundary_inputs' in f for f in found),
                        f'[DW05-MUT-K114] 1／30 那种输入没被拒: {found}')
        rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED, cfg, line)
        self.assertEqual((rc, rep['status']), (1, declared.PRODUCT_FAILED),
                         f'[DW05-MUT-K114] 输入不受控却仍达标: {rep}')

    def test_synthetic_line_cannot_reach_verified(self):
        cfg0 = declared.load_product_log_config()
        ex = cfg0['log_exit']
        pre, fp = ex['field_prefix'], ex['fingerprint_prefix']
        m_tr, m_ma = cfg0['markers']['truncated'], cfg0['markers']['masked']
        pad = 'y' * (cfg0['field_max_bytes']
                     - len((m_ma + fp + 'deadbeef').encode()))
        synthetic = (f'{pre}intent="abcdef{m_tr}{fp}1a2b3c4d" '
                     f'{pre}thread_ref="{pad}{m_ma}{fp}deadbeef"')
        cfg = self._observed_cfg(synthetic)
        rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED, cfg,
                                        synthetic)
        self.assertEqual((rc, rep['status']), (1, declared.PRODUCT_FAILED),
                         f'[DW05-MUT-K115] 纯合成片段竟然达标了: {rep}')
        self.assertTrue(
            any('合成片段 MUST NOT 当产品读数' in f for f in rep['findings']),
            f'[DW05-MUT-K115] 没报它缺信封字段: {rep["findings"]}')

    def test_capture_provenance_must_point_at_a_product_entry(self):
        # 采集来源要指向**真实产品入口**：乱写一个符号、或压根不写，都判红。
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        cfg = self._observed_cfg(line)
        cfg['thresholds']['preview_threshold']['capture'] = {
            'entry': 'SomeHelper.fabricate', 'method': '手搭'}
        found = declared.validate_product_log_config(cfg)
        self.assertTrue(any('采集来源 MUST 指向真实产品入口' in f
                            for f in found),
                        f'[DW05-MUT-K116] 乱写的采集入口没被拒: {found}')
        cfg['thresholds']['preview_threshold']['capture'] = None
        found = declared.validate_product_log_config(cfg)
        self.assertTrue(any('没留**采集来源**' in f for f in found),
                        f'[DW05-MUT-K116] 不写采集来源也过了: {found}')

    def test_capture_without_the_original_output_digest_is_rejected(self):
        """捕获记录**不钉原始输出摘要**，MUST 在配置这一层就判红。"""
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        cfg = self._observed_cfg(line)
        blk = cfg['thresholds']['preview_threshold']
        cap = dict(blk['capture'], output_sha256='')
        cap['record_sha256'] = declared.capture_record_digest(cap)
        blk['capture'] = cap
        found = declared.validate_product_log_config(cfg)
        self.assertTrue(
            any('没钉**原始输出**的摘要' in f for f in found),
            f'[DW05-MUT-K141] 捕获记录没钉原始输出摘要也过了: {found}')

    def test_report_folds_in_the_capture_self_digest_check(self):
        """捕获记录的**自摘要**对不上时，报告里 MUST 看得见这条红。

        🔴 边界照实写：这条红**有两处责任位点**——配置层 `:841` 与报告层 `:1869`。
        报告把配置层的红全数折进来，所以撤掉报告层那一处时本条仍绿，刀
        `K142` 按**已声明的冗余保护**记（签认时按配置层那一处核）。
        """
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        cfg = self._observed_cfg(line)
        blk = cfg['thresholds']['preview_threshold']
        blk['capture'] = dict(blk['capture'], record_sha256='00' * 32)
        rep = declared.product_verification_report(cfg, sample=line)
        self.assertTrue(
            any('捕获记录自摘要对不上' in f for f in rep['findings']),
            f'[DW05-MUT-K142] 自摘要对不上没在报告里露头: {rep["findings"]}')

    def test_capture_record_binds_inputs_output_and_source(self):
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        cfg = self._observed_cfg(line, cp_inputs=[1, 30])
        found = declared.validate_product_log_config(cfg)
        self.assertTrue(any('MUST NOT 冒领这条门槛' in f for f in found),
                        f'[DW05-MUT-K117] 1／30 的捕获记录没被拒: {found}')
        rc, rep = acceptance.acceptance(declared.PRODUCT_PARTIAL, cfg, line)
        self.assertEqual((rc, rep['status']), (1, declared.PRODUCT_FAILED),
                         f'[DW05-MUT-K117] 冒领门槛却仍达标: {rep}')
        # 捕获记录自摘要被改一个字，同样顶翻
        tampered = copy.deepcopy(self._observed_cfg(line))
        tampered['thresholds']['preview_threshold']['capture'][
            'record_sha256'] = '0' * 64
        found = declared.validate_product_log_config(tampered)
        self.assertTrue(any('捕获记录自摘要对不上' in f for f in found),
                        f'[DW05-MUT-K117] 捕获记录被改却没顶翻: {found}')

    def test_synthetic_128_byte_field_cannot_witness_the_budget(self):
        cfg0 = declared.load_product_log_config()
        ex = cfg0['log_exit']
        pre, fp = ex['field_prefix'], ex['fingerprint_prefix']
        m_ma = cfg0['markers']['masked']
        pad = 'y' * (cfg0['field_max_bytes']
                     - len((m_ma + fp + 'deadbeef').encode()))
        fat = f'{pre}peer_project="{pad}{m_ma}{fp}deadbeef"'
        real = self._real_line(cfg0)

        two_lines = real + '\n' + fat
        cfg = self._observed_cfg(two_lines)
        ok = declared.validated_records(two_lines, cfg0)
        self.assertEqual(
            [r['field'] for r in ok], ['intent', 'thread_ref'],
            f'[DW05-MUT-K118] 无信封那一行竟然进了统计: '
            f'{[r["field"] for r in ok]}')
        rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED, cfg,
                                        two_lines)
        self.assertEqual((rc, rep['status']), (1, declared.PRODUCT_FAILED),
                         f'[DW05-MUT-K118] 另起一行的合成字段仍达标: {rep}')
        self.assertTrue(
            any('边界 MUST 真的被顶到' in f for f in rep['findings']),
            f'[DW05-MUT-K118] 没报边界没被顶到: {rep["findings"]}')

        appended = real + ' ' + fat
        cfg2 = self._observed_cfg(real)        # 捕获记录钉的是**原行**的摘要
        rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED, cfg2,
                                        appended)
        self.assertEqual((rc, rep['status']), (1, declared.PRODUCT_FAILED),
                         f'[DW05-MUT-K118] 追加到原行后仍达标: {rep}')
        self.assertTrue(
            any('出自**同一次**可复核的捕获' in f for f in rep['findings']),
            f'[DW05-MUT-K118] 没报捕获记录对不上: {rep["findings"]}')

    def test_boundary_stats_only_use_validated_records(self):
        # 「只从过了校验的结果算边界」：残缺字段与无信封行都不参与统计。
        cfg0 = declared.load_product_log_config()
        pre = cfg0['log_exit']['field_prefix']
        text = (self._real_line(cfg0) + '\n'
                + f'{pre}intent="" ' + self._real_line(cfg0))
        ok = declared.validated_records(text, cfg0)
        self.assertEqual(len(ok), 2,
                         f'[DW05-MUT-K119] 带空值字段的那一行没被排除: '
                         f'{[(r["field"], r["value"]) for r in ok]}')
        self.assertEqual(len(declared.parse_product_log_lines(text, cfg0)), 4,
                         '[DW05-MUT-K119] 这个构造本该解析出四条')

    def test_self_digest_alone_is_not_a_source_proof(self):
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        cfg = self._observed_cfg(line)            # 不带 attestation
        rep = declared.product_verification_report(cfg, sample=line)
        self.assertNotEqual(rep['status'], declared.PRODUCT_VERIFIED,
                            f'[DW05-MUT-K123] 只有自摘要也判了已验证: {rep}')
        self.assertTrue(
            any('自证材料的自洽不构成来源证明' in n
                for n in rep['attestation_notes']),
            f'[DW05-MUT-K123] 没写明自摘要不作数: {rep["attestation_notes"]}')
        self.assertFalse(
            any('来源证明' in f for f in rep['findings']),
            f'[DW05-MUT-K123] 采集证明掺进了 findings（会影响状态）: '
            f'{rep["findings"]}')

    def test_attestation_never_changes_the_status(self):
        key = 'test-capture-key'
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        bare = self._observed_cfg(line)
        signed = self._observed_cfg(line, attest_key=key)
        old_key = os.environ.get(declared.CAPTURE_KEY_ENV)
        os.environ[declared.CAPTURE_KEY_ENV] = key
        try:
            a = declared.product_verification_report(bare, sample=line)
            b = declared.product_verification_report(signed, sample=line)
        finally:
            if old_key is None:
                os.environ.pop(declared.CAPTURE_KEY_ENV, None)
            else:
                os.environ[declared.CAPTURE_KEY_ENV] = old_key
        self.assertEqual(
            (a['status'], sorted(a['findings'])),
            (b['status'], sorted(b['findings'])),
            f'[DW05-MUT-K136] 给了采集材料之后状态或红点变了：'
            f'{a["status"]}／{b["status"]}')
        self.assertNotEqual(a['attestation_notes'], b['attestation_notes'],
                            '[DW05-MUT-K136] 那一栏压根没记下材料的差别')

    def test_three_tampering_constructions_are_rejected(self):
        key = 'test-capture-key'
        cfg0 = declared.load_product_log_config()
        real = self._real_line(cfg0)
        ex = cfg0['log_exit']
        pre, fp = ex['field_prefix'], ex['fingerprint_prefix']
        m_ma = cfg0['markers']['masked']
        pad = 'y' * (cfg0['field_max_bytes']
                     - len((m_ma + fp + 'deadbeef').encode()))
        fat = f'{pre}peer_project="{pad}{m_ma}{fp}deadbeef"'
        cases = (
            ('改登记后重算摘要', real,
             self._observed_cfg(real, cp_inputs=[1, 30], attest_key=key)),
            ('追加合成字段', real + ' ' + fat,
             self._observed_cfg(real + ' ' + fat, attest_key=key)),
            ('复制真实信封另起一行', real + '\n' + real,
             self._observed_cfg(real + '\n' + real, attest_key=key)),
        )
        env = dict(os.environ)
        env[declared.CAPTURE_KEY_ENV] = key
        old = os.environ.get(declared.CAPTURE_KEY_ENV)
        os.environ[declared.CAPTURE_KEY_ENV] = key
        try:
            for label, text, cfg in cases:
                with self.subTest(case=label):
                    rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED,
                                                    cfg, text)
                    self.assertNotEqual(
                        rc, 0,
                        f'[DW05-MUT-K124] {label} 竟然达标了: {rep}')
                    self.assertEqual(
                        rep['status'], declared.PRODUCT_FAILED,
                        f'[DW05-MUT-K124] {label} 的状态不是 failed: {rep}')
        finally:
            if old is None:
                os.environ.pop(declared.CAPTURE_KEY_ENV, None)
            else:
                os.environ[declared.CAPTURE_KEY_ENV] = old

    def test_legitimate_escaped_previews_are_not_rejected(self):
        # 🔴 反向误判：真实 12／13 输入的合法预览**含双引号**时被拒；**含等号**时
        # 把转义后的长度 7 当成原始码点。现在按产品语法**解码之后**再量码点。
        cfg0 = declared.load_product_log_config()
        for raw, label in ((r'ab\"cde', '含双引号'), (r'abc\=de', '含等号')):
            with self.subTest(case=label):
                line = self._real_line(cfg0, preview=raw)
                recs = declared.parse_product_log_lines(line, cfg0)
                self.assertEqual(
                    len(recs), 2,
                    f'[DW05-MUT-K125] {label} 的合法行没解析全: {recs}')
                self.assertEqual(
                    declared.check_sample_batch(line, cfg0), [],
                    f'[DW05-MUT-K125] {label} 的合法预览被逐字段校验误拒')
                probed = declared.probe_effective_config_from_log(recs,
                                                                 cfg=cfg0)
                self.assertEqual(
                    probed['preview_max_codepoints'],
                    cfg0['preview_max_codepoints'],
                    f'[DW05-MUT-K125] {label} 的预览码点量错了（转义当成原文）: '
                    f'{probed}')
                self.assertEqual(
                    len(declared.validated_records(line, cfg0)), 2,
                    f'[DW05-MUT-K125] {label} 的合法行没进已校验集合')

    def test_probe_and_judgement_consume_the_same_records(self):
        cfg0 = declared.load_product_log_config()
        ex = cfg0['log_exit']
        pre, fp = ex['field_prefix'], ex['fingerprint_prefix']
        m_ma = cfg0['markers']['masked']
        pad = 'y' * (cfg0['field_max_bytes']
                     - len((m_ma + fp + 'deadbeef').encode()))
        text = (self._real_line(cfg0) + '\n'
                + f'{pre}peer_project="{pad}{m_ma}{fp}deadbeef"')
        rep = declared.product_verification_report(
            self._observed_cfg(text), sample=text)
        self.assertEqual(rep['binding']['probed_from'], 'validated_records',
                         '[DW05-MUT-K126] 探测没写明取自已校验结果')
        self.assertIsNotNone(
            rep['binding']['probed'],
            f'[DW05-MUT-K126] 已校验结果里探不出生效配置: {rep["binding"]}')
        self.assertEqual(
            rep['binding']['probed']['field_max_bytes'],
            max(len(r['value'].encode())
                for r in declared.validated_records(text, cfg0)),
            f'[DW05-MUT-K126] 探测报告里的字段宽度不是取自已校验结果: '
            f'{rep["binding"]["probed"]}')
        self.assertLess(
            rep['binding']['probed']['field_max_bytes'],
            cfg0['field_max_bytes'],
            f'[DW05-MUT-K126] 无信封的合成字段仍被计进探测报告: '
            f'{rep["binding"]["probed"]}')

    def test_verified_is_unreachable_in_this_change(self):
        key = 'test-capture-key'
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        cfg = self._observed_cfg(line, attest_key=key)
        old = os.environ.get(declared.CAPTURE_KEY_ENV)
        os.environ[declared.CAPTURE_KEY_ENV] = key
        try:
            rep = declared.product_verification_report(cfg, sample=line)
            self.assertNotEqual(
                rep['status'], declared.PRODUCT_VERIFIED,
                f'[DW05-MUT-K129] 给齐重放与签名之后竟然到了 verified: {rep}')
            self.assertIn(rep['status'],
                          (declared.PRODUCT_PARTIAL, declared.PRODUCT_FAILED),
                          f'[DW05-MUT-K129] 状态超出了本变更的封顶: {rep}')
            rc, acc = acceptance.acceptance(declared.PRODUCT_VERIFIED, cfg,
                                            line)
            self.assertNotEqual(
                rc, 0,
                f'[DW05-MUT-K129] 要求 verified 时没有判「未达标」: {acc}')
            self.assertEqual(acc['status_ceiling'],
                             declared.PRODUCT_STATUS_CEILING)
            self.assertIn('后续变更', acc['ceiling_reason'],
                          '[DW05-MUT-K129] 没写明 verified 留给后续变更')
        finally:
            if old is None:
                os.environ.pop(declared.CAPTURE_KEY_ENV, None)
            else:
                os.environ[declared.CAPTURE_KEY_ENV] = old

    def test_extra_whitespace_before_fingerprint_is_rejected(self):
        # 🔴 误收其一：遮蔽标记与指纹之间的**额外空白**被校验忽略却计进预算。
        cfg = declared.load_product_log_config()
        ex = cfg['log_exit']
        pre, fp = ex['field_prefix'], ex['fingerprint_prefix']
        m_ma = cfg['markers']['masked']
        pad = ' ' * 60
        line = (self._real_line(cfg) + f' {pre}peer_project="{m_ma}{pad}{fp}'
                f'deadbeef"')
        found = declared.check_sample_batch(line, cfg)
        self.assertTrue(
            any('额外空白' in f for f in found),
            f'[DW05-MUT-K130] 标记与指纹之间的额外空白没被拒: {found}')
        self.assertTrue(
            all(r['field'] != 'peer_project'
                for r in declared.validated_records(line, cfg)),
            '[DW05-MUT-K130] 那个字段仍进了已校验集合（于是会计进预算）')

    def test_padded_masked_field_is_rejected_by_shape(self):
        # 🔴 只有**完整形状**那一条能逮住的构造：填充 ＋ 遮蔽标记 ＋ 合法指纹，
        # 挂在一条**真实信封**的行上，指纹长度与分隔符都合规。
        cfg = declared.load_product_log_config()
        ex = cfg['log_exit']
        pre, fp = ex['field_prefix'], ex['fingerprint_prefix']
        m_ma = cfg['markers']['masked']
        pad = 'y' * (cfg['field_max_bytes']
                     - len((m_ma + fp + 'deadbeef').encode()))
        line = (self._real_line(cfg)
                + f' {pre}peer_project="{pad}{m_ma}{fp}deadbeef"')
        found = declared.check_sample_batch(line, cfg)
        self.assertTrue(
            any('标记前面还有' in f for f in found),
            f'[DW05-MUT-K128] 填充＋标记＋指纹那种形状没被逐字段形状校验逮住: '
            f'{found}')
        self.assertTrue(
            all(r['field'] != 'peer_project'
                for r in declared.validated_records(line, cfg)),
            '[DW05-MUT-K128] 它仍进了已校验集合（于是会见证字节预算）')

    def test_missing_fingerprint_on_one_field_is_rejected(self):
        # 🔴 误收其二：别的字段有指纹时，**缺指纹的那个字段**仍能通过。
        cfg = declared.load_product_log_config()
        ex = cfg['log_exit']
        pre = ex['field_prefix']
        m_ma = cfg['markers']['masked']
        line = self._real_line(cfg) + f' {pre}peer_project="{m_ma}"'
        found = declared.check_sample_batch(line, cfg)
        self.assertTrue(any('缺指纹段' in f for f in found),
                        f'[DW05-MUT-K131] 缺指纹的字段没被拒: {found}')

    def test_wide_escapes_and_line_separator_are_not_rejected(self):
        # 🔴 误拒两种：预览含 U+E0001（产品按 %04x 打成五位）时解码位数不符；
        # 预览含 U+2028 时被 splitlines() 拆行。两种都是**合法**预览。
        cfg = declared.load_product_log_config()
        cap = cfg['preview_max_codepoints']
        wide = r'\ue0001' + 'abcde'            # 解码后恰好 6 个码点
        line = self._real_line(cfg, preview=wide)
        self.assertEqual(
            declared.check_sample_batch(line, cfg), [],
            '[DW05-MUT-K132] 含 U+E0001 的合法预览被误拒')
        probed = declared.probe_effective_config_from_log(
            declared.parse_product_log_lines(line, cfg), cfg=cfg)
        self.assertEqual(probed['preview_max_codepoints'], cap,
                         f'[DW05-MUT-K132] 宽码点转义解错了位数: {probed}')
        sep = 'ab\u2028cd'                     # U+2028 原样出现在行里
        line2 = self._real_line(cfg, preview=sep)
        self.assertEqual(len(declared.product_lines(line2)), 1,
                         '[DW05-MUT-K133] 含 U+2028 的那一行被拆开了')
        self.assertEqual(
            declared.check_sample_batch(line2, cfg), [],
            '[DW05-MUT-K133] 含 U+2028 的合法预览被误拒')
        self.assertEqual(len(declared.validated_records(line2, cfg)), 2,
                         '[DW05-MUT-K133] 那一行没进已校验集合')

    def test_replaced_note_points_at_the_real_previous_round(self):
        skips.skip_if_allowed(self, 'SK-01', 'SK-02')
        here = Path(__file__).resolve().parent / 'mutations'
        note = json.loads(
            (here / 'REPLACED-NOTE.json').read_text(encoding='utf-8'))
        status = json.loads(
            (here / 'RUN-STATUS.json').read_text(encoding='utf-8'))
        skips.skip_if_allowed(self, 'SK-03')
        self.assertEqual(note.get('this_run_id'), status.get('run_id'),
                         f'[DW05-MUT-K134] 归档说明不是本轮写的: {note}')
        self.assertTrue(
            note.get('replaced_run_id'),
            f'[DW05-MUT-K134] 没记下真实的上一轮身份（先立新轮就会变成 null）: '
            f'{note}')
        self.assertNotEqual(
            note.get('replaced_status'), 'in_progress',
            f'[DW05-MUT-K134] 记下的是被自己覆写后的 in_progress: {note}')
        self.assertEqual(note.get('replaced_run_id'),
                         status.get('previous_run_id'),
                         f'[DW05-MUT-K134] 归档说明与状态里的上一轮对不上: {note}')
        self.assertIn('未提交的轮次取不回', note.get('not_retrievable', ''),
                      f'[DW05-MUT-K134] 没照实写明未提交的轮次取不回: {note}')

    def _fake_product_source(self):
        """把「留档对产品源码」那一条换成替身，用于隔离别的判据。"""
        import contextlib

        @contextlib.contextmanager
        def _patched():
            real = declared.check_artifact_against_product_source
            declared.check_artifact_against_product_source = \
                lambda cfg=None, repo=None: ([], [])
            try:
                yield
            finally:
                declared.check_artifact_against_product_source = real
        return _patched()

    def test_status_ceiling_is_asserted_not_just_the_exit_code(self):
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        ok_recs = declared.validated_records(line, cfg0)
        self.assertTrue(
            ok_recs,
            '[DW05-MUT-K129] 这一行本该解析出已校验记录（解析被改坏了？）')
        widest = max((len(r['value'].encode()) for r in ok_recs), default=0)
        cfg = self._observed_cfg(line, bytes_edge=widest)
        cfg['field_max_bytes'] = widest          # 让预算那一侧也见证得到
        # 留档自己写 partial：封顶就是这一档，写 verified 反而是「超出封顶」。
        cfg['product_verification']['status'] = declared.PRODUCT_PARTIAL
        with self._fake_product_source():
            rep = declared.product_verification_report(cfg, sample=line)
        self.assertEqual(
            rep['findings'], [],
            f'[DW05-MUT-K129] 隔离替身下两项证据检查本该全过: {rep["findings"]}')
        self.assertEqual(rep['not_observed'], [],
                         f'[DW05-MUT-K129] 两项门槛本该都算已实测: {rep}')
        self.assertEqual(
            rep['status'], declared.PRODUCT_PARTIAL,
            f'[DW05-MUT-K129] 状态没有封顶在 partial（旧的 verified 升级路径'
            f'被恢复了？）: {rep["status"]}')
        self.assertEqual(rep['status_ceiling'], declared.PRODUCT_STATUS_CEILING)
        self.assertIn('后续变更', rep['ceiling_reason'])

    def test_per_field_budget_alone_is_red_on_a_47_byte_field(self):
        import copy as _c
        cfg = _c.deepcopy(declared.load_product_log_config())
        ex = cfg['log_exit']
        pre, fp = ex['field_prefix'], ex['fingerprint_prefix']
        m_tr = cfg['markers']['truncated']
        preview = '\U0001f600' * cfg['preview_max_codepoints']
        value = f'{preview}{m_tr}{fp}1a2b3c4d'
        self.assertEqual(len(value.encode()), 47,
                         f'[DW05-MUT-K69] 这个字段本该宽 47 字节，实为 '
                         f'{len(value.encode())}')
        cfg['field_max_bytes'] = 46
        line = self._real_line(cfg) + f' {pre}peer_project="{value}"'
        found = [f for f in declared.check_sample_batch(line, cfg)
                 if 'peer_project' in f]
        self.assertEqual(
            len(found), 1,
            f'[DW05-MUT-K69] 该字段本该只报一条（预算）: {found}')
        self.assertIn('超过留档预算', found[0],
                      f'[DW05-MUT-K69] 报的不是预算那一条: {found[0]}')

    def test_zero_width_space_followed_by_a_letter_is_not_swallowed(self):
        cfg = declared.load_product_log_config()
        preview = r'\u200b' + 'abcde'            # 解码后恰好 6 个码点
        line = self._real_line(cfg, preview=preview)
        self.assertEqual(declared.check_sample_batch(line, cfg), [],
                         '[DW05-MUT-K137] 含 U+200B 的合法预览被误拒')
        probed = declared.probe_effective_config_from_log(
            declared.parse_product_log_lines(line, cfg), cfg=cfg)
        self.assertEqual(
            probed['preview_max_codepoints'], cfg['preview_max_codepoints'],
            f'[DW05-MUT-K137] 把紧跟的字母吞进了转义: {probed}')
        self.assertEqual(
            declared.decode_product_escapes(preview), '\u200babcde',
            '[DW05-MUT-K137] 解码结果不对')

    def test_illegal_attestation_shape_is_a_named_failure(self):
        cfg0 = declared.load_product_log_config()
        line = self._real_line(cfg0)
        bad = self._observed_cfg(line)
        for key in ('preview_threshold', 'byte_budget'):
            bad['thresholds'][key]['capture']['attestation'] = 'yes'
        clean = self._observed_cfg(line)
        rep_bad = declared.product_verification_report(bad, sample=line)
        rep_ok = declared.product_verification_report(clean, sample=line)
        self.assertTrue(
            any('形态不合法' in n for n in rep_bad['attestation_notes']),
            f'[DW05-MUT-K138] 非法形态没有按具名失败记下: '
            f'{rep_bad["attestation_notes"]}')
        self.assertEqual(
            (rep_bad['status'], sorted(rep_bad['findings'])),
            (rep_ok['status'], sorted(rep_ok['findings'])),
            f'[DW05-MUT-K138] 非法形态影响了状态或红点: '
            f'{rep_bad["status"]}／{rep_ok["status"]}')

    def test_every_committed_patch_applies_cleanly(self):
        patches = sorted((HERE / 'mutations' / 'patches').glob('*.patch'))
        self.assertTrue(patches, '[DW05-MUT-K95] 一份原始补丁都没有')
        if not (REPO / '.git').exists():
            self.skipTest(
                'test_every_committed_patch_applies_cleanly：跳过条件＝取不到'
                f'{REPO}/.git（判据件被拷到仓外跑时如此）；设 DW05_REPO_ROOT 即可照跑')
        bad = []
        for patch in patches:
            out = subprocess.run(
                ['git', '-C', str(REPO), 'apply', '--check', str(patch)],
                capture_output=True, text=True)
            if out.returncode != 0:
                bad.append((patch.name, out.stderr.strip()[:160]))
        self.assertEqual(bad, [],
                         f'[DW05-MUT-K95] 这些补丁打不到固定头上: {bad}')

    def test_self_filled_thresholds_cannot_reach_verified(self):
        cfg = declared.load_product_log_config()
        line = self._real_line(cfg)
        digest = hashlib.sha256(line.encode()).hexdigest()
        for cp, by, label in ((13, 41, '填 13 与 41'), (1, 1, '填 1 与 1')):
            with self.subTest(case=label):
                c = copy.deepcopy(cfg)
                c['thresholds']['preview_threshold'].update(
                    status=declared.THRESHOLD_OBSERVED,
                    boundary_codepoints=cp, boundary_sample_sha256=digest)
                c['thresholds']['byte_budget'].update(
                    status=declared.THRESHOLD_OBSERVED,
                    boundary_bytes=by, boundary_sample_sha256=digest)
                c['product_verification'].update(
                    status=declared.PRODUCT_VERIFIED,
                    raw_sample_sha256=digest)
                rc, rep = acceptance.acceptance(declared.PRODUCT_VERIFIED, c,
                                                line)
                self.assertEqual(
                    (rc, rep['status']), (1, declared.PRODUCT_FAILED),
                    f'[DW05-MUT-K107] {label} 竟然拿到了 rc={rc}／'
                    f'{rep["status"]}: {rep["findings"]}')
                self.assertTrue(
                    any('MUST 与生效配置对上' in f for f in rep['findings']),
                    f'[DW05-MUT-K107] {label} 被拒的理由不是「与生效配置对不上」: '
                    f'{rep["findings"]}')

    def test_byte_budget_cannot_be_witnessed_by_a_41_byte_field(self):
        # 强制单项也不能被 41 字节的配置通过：边界要等于生效预算（128），
        # 而且那份样本真的要有字段顶到 128。
        cfg = declared.load_product_log_config()
        line = self._real_line(cfg)
        digest = hashlib.sha256(line.encode()).hexdigest()
        c = copy.deepcopy(cfg)
        c['thresholds']['byte_budget'].update(
            status=declared.THRESHOLD_OBSERVED,
            boundary_bytes=cfg['field_max_bytes'],
            boundary_sample_sha256=digest)
        c['product_verification'].update(status=declared.PRODUCT_PARTIAL,
                                         raw_sample_sha256=digest)
        rep = declared.product_verification_report(c, sample=line)
        self.assertEqual(rep['status'], declared.PRODUCT_FAILED,
                         f'[DW05-MUT-K108] 41 字节的样本竟然见证了 128 的边界: '
                         f'{rep}')
        self.assertTrue(
            any('边界 MUST 真的被顶到' in f for f in rep['findings']),
            f'[DW05-MUT-K108] 没报边界没被顶到: {rep["findings"]}')

    def test_duplicate_declared_field_in_one_line_is_rejected(self):
        # 逐字段拒绝**重复值**：同一行里同名自述字段出现两次。
        cfg = declared.load_product_log_config()
        pre = cfg['log_exit']['field_prefix']
        m_ma = cfg['markers']['masked']
        fp = cfg['log_exit']['fingerprint_prefix']
        line = (self._real_line(cfg)
                + f' {pre}intent="{m_ma}{fp}deadbeef"')
        found = declared.check_sample_batch(line, cfg)
        self.assertTrue(any('出现多于一次' in f for f in found),
                        f'[DW05-MUT-K109] 同一行里重复的自述字段没被拒: {found}')

    @staticmethod
    def _real_line(cfg, preview='abcdef'):
        """照 pipeline.Node.AdmissionLogLine 的**完整**形状拼一行。"""
        ex = cfg['log_exit']
        return (f'level=info event={ex["event"]} sender="ou_a…" '
                f'recipient="ou_b…" device="dev-a" msg_id="m-1" '
                f'generation=3 accepted=true may_enqueue=true '
                f'enqueued=true may_handoff=false '
                f'{ex["field_prefix"]}intent="{preview}'
                f'{cfg["markers"]["truncated"]}{ex["fingerprint_prefix"]}'
                f'1a2b3c4d" '
                f'{ex["field_prefix"]}thread_ref="{cfg["markers"]["masked"]}'
                f'{ex["fingerprint_prefix"]}0f0f0f0f"')


if __name__ == '__main__':
    unittest.main()
