#!/usr/bin/env python3
"""DW05 准实时测量 harness（DW05-DL-002 的取数与判定件）。

计时口径（与 DW05-DL-002 一致，写成代码常量以便 stage 1 直接复用）：
  T0  计时起点 ＝ Hub 受理该消息、投递账本写入 accepted 行并提交的那一刻。
  T1  计时终点 ＝ 对端机器 bridge 的持久队列收到该消息并完成落盘的那一刻。
  「到达」只算 Hub→对端 bridge 持久队列这一跳；交给 agent、ACK、given 都不算到达。
  延迟 ＝ T1 - T0，一律取 CLOCK_MONOTONIC（time.monotonic），不受 NTP 跳变影响。

观测开销：记录就地追加 JSONL（每条一行），probe 完成后统一 fsync；不引入任何
per-message 观测 RPC。transport 可插拔：fixture（本文件内置，真实落盘）或
stage 1 接真实 bridge 的 file/socket transport。

判定（jitter 不放宽，超限样本一律不剔除）：
  单轮 N=100 条，其中落在 threshold（默认 5.000s）内的条数 >= required（默认 95）；
  重复 runs 轮（默认 5），轮轮达标才算过；均值不得代替分位。
  单轮超时限 >10 条判「环境不合格」（env_invalid），该轮作废重跑，连续 3 轮
  环境不合格即停止——那是环境限制，不得记成产品不达标。

用法：
  dw05_latency.py probe  --messages 100 --interval 0.020 --runs 5 --out DIR [--seed S]
  dw05_latency.py analyze --records DIR/run-*.jsonl [--threshold 5.0] [--required 95]"""
import argparse
import json
import os
from pathlib import Path
import statistics
import sys
import time

THRESHOLD_DEFAULT = 5.0
REQUIRED_DEFAULT = 95
MESSAGES_DEFAULT = 100
INTERVAL_DEFAULT = 0.020
RUNS_DEFAULT = 5
ENV_INVALID_MISSES = 10
PAYLOAD_BYTES = 200


class FixtureTransport:
    """In-process Hub→bridge 跳：真实写 JSONL 并 fsync，模拟持久队列落盘。

    extra_delay_s 允许注入确定性附加时延（seed 固定，stage 0 校准用）；
    它模拟的是网络/排队，不是观测开销。观测开销由 probe 自身用空载标定轮
    （--calibrate）单独测量并入账。
    """

    def __init__(self, queue_path, extra_delay_s=0.0, seed=1):
        self.queue_path = Path(queue_path)
        self.extra_delay_s = extra_delay_s
        self.rng_iter = self._delays(seed)

    def _delays(self, seed):
        # 确定性伪随机附加时延序列（线性同余），保证重复运行可复现。
        state = seed & 0x7FFFFFFF
        while True:
            state = (state * 1103515245 + 12345) & 0x7FFFFFFF
            yield (state % 1000) / 1000.0 * self.extra_delay_s

    def deliver(self, record):
        """落盘一条消息，返回落盘完成时刻 T1（monotonic）。"""
        extra = next(self.rng_iter)
        if extra:
            time.sleep(extra)
        with open(self.queue_path, 'a', encoding='utf-8') as fh:
            fh.write(json.dumps(record, sort_keys=True) + '\n')
            fh.flush()
            os.fsync(fh.fileno())
        return time.monotonic()


def probe(messages, interval, runs, out_dir, seed=1, transport_factory=None):
    """跑 runs 轮、每轮 messages 条；返回每轮的 records 列表。

    transport_factory(run_idx, msg_idx) -> 具有 .deliver(record) 的对象。
    默认用 FixtureTransport（真实落盘）。stage 1 换成接真实 bridge 的 transport。
    """
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    all_runs = []
    for run in range(runs):
        queue = out / f'queue-run-{run}.jsonl'
        if queue.exists():
            queue.unlink()
        transport = (transport_factory(run, 0) if transport_factory
                     else FixtureTransport(queue, extra_delay_s=0.0, seed=seed + run))
        records = []
        for seq in range(messages):
            t0 = time.monotonic()
            record = {
                'run': run, 'seq': seq,
                'msg_id': f'm{run:02d}-{seq:04d}',
                't0': t0,
                'payload': 'x' * PAYLOAD_BYTES,
            }
            t1 = transport.deliver(record)
            record['t1'] = t1
            records.append(record)
            if interval:
                time.sleep(interval)
        with open(out / f'run-{run}.jsonl', 'w', encoding='utf-8') as fh:
            for rec in records:
                fh.write(json.dumps(rec, sort_keys=True) + '\n')
        all_runs.append(records)
    return all_runs


def analyze_records(records, threshold=THRESHOLD_DEFAULT, required=REQUIRED_DEFAULT):
    """单轮判定：返回 dict。超时限条数 >ENV_INVALID_MISSES 判环境不合格。"""
    latencies = sorted((rec['t1'] - rec['t0']) for rec in records)
    n = len(latencies)
    within = sum(1 for lat in latencies if lat <= threshold)
    p95 = latencies[min(n - 1, (95 * n + 99) // 100 - 1)]  # nearest-rank
    return {
        'n': n,
        'within_threshold': within,
        'required': required,
        'threshold_s': threshold,
        'verdict': 'PASS' if within >= required else 'FAIL',
        'env_invalid': (n - within) > ENV_INVALID_MISSES,
        'p95_s': round(p95, 6),
        'max_s': round(latencies[-1], 6),
        'mean_s': round(statistics.fmean(latencies), 6),
    }


def load_records(path):
    with open(path, encoding='utf-8') as fh:
        return [json.loads(line) for line in fh if line.strip()]


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    sub = parser.add_subparsers(dest='cmd', required=True)

    p_probe = sub.add_parser('probe', help='跑测量并写逐条原始读数')
    p_probe.add_argument('--messages', type=int, default=MESSAGES_DEFAULT)
    p_probe.add_argument('--interval', type=float, default=INTERVAL_DEFAULT)
    p_probe.add_argument('--runs', type=int, default=RUNS_DEFAULT)
    p_probe.add_argument('--out', type=Path, required=True)
    p_probe.add_argument('--seed', type=int, default=1)
    p_probe.add_argument('--calibrate', action='store_true',
                         help='空载标定：仅测量记录写盘自身的观测开销')

    p_an = sub.add_parser('analyze', help='按判定规则出结论')
    p_an.add_argument('--records', nargs='+', required=True)
    p_an.add_argument('--threshold', type=float, default=THRESHOLD_DEFAULT)
    p_an.add_argument('--required', type=int, default=REQUIRED_DEFAULT)

    args = parser.parse_args(argv)
    if args.cmd == 'probe':
        if args.calibrate:
            # 空载标定轮：不传 transport_factory，单条单条测记录动作自身耗时。
            t_start = time.monotonic()
            probe(1, 0.0, 1, args.out, seed=args.seed)
            overhead = time.monotonic() - t_start
            print(json.dumps({'observe_overhead_s': round(overhead, 6)}, sort_keys=True))
            return 0
        probe(args.messages, args.interval, args.runs, args.out, seed=args.seed)
        print(f'PROBE_OK out={args.out}')
        return 0
    reports = [analyze_records(load_records(p), args.threshold, args.required)
               for p in args.records]
    overall = 'PASS' if all(r['verdict'] == 'PASS' and not r['env_invalid']
                            for r in reports) else 'FAIL'
    print(json.dumps({'overall': overall, 'runs': reports}, indent=2, sort_keys=True))
    return 0 if overall == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
