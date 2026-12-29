#!/usr/bin/env python3
"""DW05-AD-002-S16 产品侧验收的**调用口**：把产品验收状态消费掉，不只是报出来。

本件把三档状态映射成**退出码**，由统一门经
`tests/dw05-acceptance/test_dw05_product_acceptance.py` 调起：

    status=failed      → 退出码 1（产品侧有真红）
    status 低于 --require → 退出码 2（没达到要求的档位，MUST NOT 当绿）
    status 达到 --require → 退出码 0

用法：
    python3 tests/dw05-acceptance/harness/dw05_product_acceptance.py \
        [--require verified|partial|unverified] [--json]"""
import argparse
import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import dw05_declared as declared                      # noqa: E402

RANK = {declared.PRODUCT_UNVERIFIED: 0,
        declared.PRODUCT_PARTIAL: 1,
        declared.PRODUCT_VERIFIED: 2}
CEILING = declared.PRODUCT_STATUS_CEILING
CEILING_WHY = ('verified 需要**验收侧独立控制配置与重放入口**（固定授权模式、'
               '绑定运行参数与结果、隔离重放进程与密钥），本变更内不可达，'
               '留给后续变更；attestation 那两条路只记材料、不升级状态')


def acceptance(require=declared.PRODUCT_VERIFIED, product=None, sample=...):
    """跑一次产品侧验收并把状态消费成 (退出码, 报告)。"""
    rep = declared.product_verification_report(product, sample=sample)
    status = rep['status']
    if status == declared.PRODUCT_FAILED:
        rc = 1
    elif rep.get('prereq'):
        rc = 2
    elif RANK.get(status, -1) < RANK.get(require, 2):
        rc = 2
    else:
        rc = 0
    if require == declared.PRODUCT_VERIFIED and rc == 0:
        rc = 2                                   # 顶不到的那一档，一律未达标
    rep = dict(rep, require=require, exit_code=rc, status_ceiling=CEILING,
               ceiling_reason=CEILING_WHY)
    return rc, rep


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument('--require', default=declared.PRODUCT_VERIFIED,
                    choices=sorted(RANK))
    ap.add_argument('--json', action='store_true')
    args = ap.parse_args(argv)
    rc, rep = acceptance(args.require)
    if args.json:
        print(json.dumps(rep, indent=2, sort_keys=True, ensure_ascii=False))
    else:
        print(f"PRODUCT_ACCEPTANCE status={rep['status']} "
              f"require={rep['require']} not_observed={rep['not_observed']} "
              f"findings={len(rep['findings'])} prereq={len(rep['prereq'])} "
              f"exit_code={rc} status_ceiling={rep['status_ceiling']}")
        print(f"  * 状态上限：{rep['status_ceiling']}；{rep['ceiling_reason']}")
        for note in rep.get('attestation_notes') or []:
            print(f'  ~ 采集证明（只留档、不参与升级）：{note}')
        for line in list(rep['findings']) + list(rep['prereq']):
            print(f'  - {line}')
    return rc


if __name__ == '__main__':
    sys.exit(main())
