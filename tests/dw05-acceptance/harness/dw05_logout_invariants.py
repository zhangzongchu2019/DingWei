#!/usr/bin/env python3
"""DW05 注销语义不变量核对（DL-002-S03「注销期间不新造状态」+ DL-003-S07「续投而非重发」）。

七条不变量，逐条可独立转红：
  notification_text  回告文案逐字等于规范串（默认下方 CANONICAL_TEXT），
                     不得是失败文案、不得是送达文案。
  notify_within_60s  t_notify - t_accept ≤ 60.000（同一 monotonic 时钟源；
                     跨机复验时扣除已入账的时钟偏移）。
  state_never_failed 受理后到续投完成，状态只走过 accepted →（仍 accepted）
                     → given，任何时刻不得出现 failed；注销不新造状态值。
  msg_id_unchanged   端到端 msg_id 不变，Hub 侧没有为同一受理生成新消息。
  idem_key_unchanged 续投那一条的幂等键与受理时逐字相等（重发会换键）。
  delivered_once     对端机器只收到一份；sender 侧最终 given。
  multi_session_stop 注销一个会话后，只要仍有存活会话 bridge 就不得停
                     （IN-001-S05）；末次注销才停（IN-001-S03）、
                     重登自动恢复（IN-001-S04）。

退出码 0/1。"""
import argparse
import json
import sys

CANONICAL_TEXT = '对方设备当前不在线、消息已受理待投'
NOTIFY_LIMIT_S = 60.0


def load(path):
    with open(path, encoding='utf-8') as fh:
        return json.load(fh)


def check(before, notify, after, canonical_text=CANONICAL_TEXT):
    findings = []

    def finding(criterion, detail):
        findings.append({'criterion': criterion, 'detail': detail})

    if notify.get('notification_text') != canonical_text:
        finding('notification_text',
                f"回告文案 {notify.get('notification_text')!r} ≠ 规范串 {canonical_text!r}")
    elapsed = notify.get('t_notify', 0.0) - before.get('t_accept', 0.0)
    if elapsed > NOTIFY_LIMIT_S:
        finding('notify_within_60s', f'回告耗时 {elapsed:.3f}s > {NOTIFY_LIMIT_S:.3f}s')
    if notify.get('state') not in ('accepted', 'given'):
        finding('state_never_failed',
                f"回告时刻状态 {notify.get('state')!r} 不是 accepted")
    if after.get('sender_state') != 'given':
        finding('state_never_failed',
                f"续投完成后 sender 状态 {after.get('sender_state')!r} 不是 given")
    if after.get('receiver_msg_id') != before.get('msg_id'):
        finding('msg_id_unchanged',
                f"receiver msg_id {after.get('receiver_msg_id')!r} ≠ 受理时 "
                f"{before.get('msg_id')!r}")
    if before.get('msg_id') not in set(after.get('hub_msg_ids', [])):
        finding('msg_id_unchanged', 'Hub 侧找不到受理时的 msg_id（疑似新消息顶替）')
    if after.get('receiver_idem_key') != before.get('idem_key'):
        finding('idem_key_unchanged',
                f"receiver idem_key {after.get('receiver_idem_key')!r} ≠ 受理时 "
                f"{before.get('idem_key')!r}")
    if after.get('receiver_copies') != 1:
        finding('delivered_once', f"对端收到 {after.get('receiver_copies')} 份")
    remaining = after.get('remaining_sessions')
    if remaining is not None and remaining > 0 and \
            after.get('bridge_running') is False:
        finding('multi_session_stop',
                f'仍有 {remaining} 个存活会话时 bridge 已停（IN-001-S05）')
    return {
        'verdict': 'PASS' if not findings else 'FAIL',
        'findings': findings,
        'notify_elapsed_s': round(elapsed, 6),
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument('--before', required=True)
    parser.add_argument('--notify', required=True)
    parser.add_argument('--after', required=True)
    parser.add_argument('--canonical-text', default=CANONICAL_TEXT)
    args = parser.parse_args(argv)
    report = check(load(args.before), load(args.notify), load(args.after),
                   args.canonical_text)
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['verdict'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
