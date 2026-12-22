#!/usr/bin/env python3
"""按席位持久调度消息；通过本席 send.py 发送，不创建额外 Hub 会话。"""
from __future__ import annotations
import argparse
from contextlib import contextmanager
from datetime import datetime, timedelta, timezone
import fcntl
import hashlib
import json
import math
import os
from pathlib import Path
import re
import signal
import sqlite3
import subprocess
import sys
import time
from zoneinfo import ZoneInfo

UTC = timezone.utc
NAME = re.compile(r'^[A-Za-z0-9_.-]{1,80}$')


def instant(value):
    if not isinstance(value, str):
        raise ValueError('时间必须为 ISO 8601 字符串')
    parsed = datetime.fromisoformat(value.replace('Z', '+00:00'))
    if parsed.tzinfo is None:
        raise ValueError('时间必须包含 UTC 偏移或 Z')
    return parsed.timestamp()


def iso(value):
    return datetime.fromtimestamp(value, UTC).isoformat().replace('+00:00', 'Z') if value is not None else None


def number(value, minimum, maximum):
    if type(value) not in (int, float) or not math.isfinite(value) or not minimum <= value <= maximum:
        raise ValueError(f'数值必须在 {minimum} 到 {maximum} 之间')
    return value


def validate(config):
    if not isinstance(config, dict):
        raise ValueError('配置必须是 JSON 对象')
    if config.get('version') != 1 or not NAME.fullmatch(config.get('scheduler_id', '')):
        raise ValueError('需要 version=1 和稳定的 scheduler_id')
    if not NAME.fullmatch(config.get('sender', '')):
        raise ValueError('sender 必须是完整席位名')
    ZoneInfo(config.get('timezone', 'America/Los_Angeles'))
    transport = config.get('transport', {})
    if not isinstance(transport, dict):
        raise ValueError('transport 必须是对象')
    for key in ('python', 'send_script', 'socket'):
        if not isinstance(transport.get(key), str) or not Path(transport[key]).is_absolute():
            raise ValueError('transport.' + key + ' 必须是绝对路径')
    tasks = config.get('tasks')
    if not isinstance(tasks, list) or len(tasks) > 10000:
        raise ValueError('tasks 必须是列表且不超过10000项')
    seen = set()
    for task in tasks:
        if not isinstance(task, dict):
            raise ValueError('任务必须是 JSON 对象')
        ident = task.get('id', '')
        if not NAME.fullmatch(ident) or ident in seen:
            raise ValueError('任务 id 重复或不合法')
        seen.add(ident)
        if type(task.get('enabled')) is not bool:
            raise ValueError(ident + ': enabled 必须显式填写 true/false')
        if not NAME.fullmatch(task.get('target', '')):
            raise ValueError(ident + ': target 不合法')
        if not isinstance(task.get('message'), str) or not 0 < len(task['message'].encode()) <= 900000:
            raise ValueError(ident + ': message 为空或过长')
        number(task.get('misfire_grace_seconds', 120), 0, 86400)
        zone = ZoneInfo(task.get('timezone', config.get('timezone', 'America/Los_Angeles')))
        schedule = task.get('schedule', {})
        if not isinstance(schedule, dict):
            raise ValueError(ident + ': schedule 必须是对象')
        kind = schedule.get('type')
        if kind == 'interval':
            number(schedule.get('seconds'), 1, 366 * 86400)
            instant(schedule['anchor'])
        elif kind == 'once':
            instant(schedule['at'])
        elif kind == 'daily':
            times = schedule.get('times')
            if (not isinstance(times, list) or not times or len(times) > 1440
                    or len(times) != len(set(times))
                    or any(not isinstance(t, str) or not re.fullmatch(r'(?:[01]\d|2[0-3]):[0-5]\d', t) for t in times)):
                raise ValueError(ident + ': daily.times 需要唯一 HH:MM 列表')
        else:
            raise ValueError(ident + ': schedule.type 仅支持 interval/daily/once')
    return config


def load(path):
    return validate(json.loads(Path(path).read_text()))


def next_at(task, config, after):
    """严格大于 after；夏令时不存在的时刻跳过，重复时刻只选第一次。"""
    schedule = task['schedule']
    if schedule['type'] == 'once':
        at = instant(schedule['at'])
        return at if at > after else None
    if schedule['type'] == 'interval':
        anchor = instant(schedule['anchor']); seconds = schedule['seconds']
        return anchor + max(0, math.floor((after - anchor) / seconds) + 1) * seconds
    zone = ZoneInfo(task.get('timezone', config.get('timezone', 'America/Los_Angeles')))
    day = datetime.fromtimestamp(after, zone).date()
    for offset in range(370):
        candidates = []
        for clock in schedule['times']:
            hour, minute = map(int, clock.split(':'))
            local = datetime.combine(day + timedelta(days=offset), datetime.min.time()).replace(
                hour=hour, minute=minute, tzinfo=zone, fold=0)
            at = local.timestamp()
            roundtrip = datetime.fromtimestamp(at, zone)
            if roundtrip.replace(tzinfo=None) == local.replace(tzinfo=None) and at > after:
                candidates.append(at)
        if candidates:
            return min(candidates)
    raise ValueError('一年内没有有效调度时刻')


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, ensure_ascii=False).encode()).hexdigest()


@contextmanager
def owner(path):
    path = Path(path); path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
    fd = os.open(str(path) + '.lock', os.O_CREAT | os.O_RDWR, 0o600)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        yield
    finally:
        os.close(fd)


class Sender:
    def __init__(self, config):
        self.transport = config['transport']

    def invoke(self, run, status=False):
        command = [self.transport['python'], self.transport['send_script']]
        env = dict(os.environ, SH_MCP_IPC_SOCK=self.transport['socket'], DINGWEI_MCP_IPC_SOCK=self.transport['socket'])
        if status:
            command += ['--status', run['request_id']]
            body = None
        else:
            # /dev/stdin 避免正文进入 ps 参数及临时文件。
            command += [run['target'], '--request-id', run['request_id'], '--file', '/dev/stdin']
            body = run['body']
        try:
            result = subprocess.run(command, input=body, text=True, capture_output=True,
                                    env=env, timeout=15, check=False)
            values = [json.loads(line) for line in result.stdout.splitlines() if line.startswith('{')]
            out = values[-1] if values else {}
        except (OSError, subprocess.TimeoutExpired, ValueError):
            out = {}
        # 不依据退出码或 "sent" 文本推断对端送达；严格核对 caller request_id。
        if not isinstance(out, dict) or out.get('request_id') != run['request_id']:
            return {'outcome': 'unknown', 'reason': 'unconfirmed_response'}
        if out.get('outcome') not in ('accepted', 'unknown', 'definitive_failure'):
            return {'outcome': 'unknown', 'reason': 'unconfirmed_response'}
        if out['outcome'] == 'accepted':
            if ((out.get('phase'), out.get('accepted_by')) not in
                    (('local_queued','local_helper'),('hub_durable_queued','hub'))
                    or not re.fullmatch(r'[0-9a-f]{32}', str(out.get('source_message_id','')))
                    or (out.get('accepted_by')=='hub' and not re.fullmatch(
                        r'dw-dlv_[0-9a-f]{32}', str(out.get('delivery_id',''))))):
                return {'outcome':'unknown','reason':'unconfirmed_response'}
        return out


class Scheduler:
    def __init__(self, path):
        path = Path(path); path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
        fd = os.open(path, os.O_CREAT | os.O_RDWR, 0o600); os.fchmod(fd, 0o600); os.close(fd)
        self.db = sqlite3.connect(path, isolation_level=None)
        self.db.row_factory = sqlite3.Row
        self.db.execute('PRAGMA journal_mode=WAL'); self.db.execute('PRAGMA synchronous=FULL')
        self.db.executescript('''
          CREATE TABLE IF NOT EXISTS tasks(id TEXT PRIMARY KEY, fingerprint TEXT NOT NULL, next_due REAL);
          CREATE TABLE IF NOT EXISTS runs(request_id TEXT PRIMARY KEY, task_id TEXT NOT NULL,
            scheduled_at REAL NOT NULL, state TEXT NOT NULL, target TEXT NOT NULL, body TEXT NOT NULL,
            attempted_at REAL, next_check REAL, detail TEXT NOT NULL DEFAULT '', created_at REAL NOT NULL);
          CREATE INDEX IF NOT EXISTS run_state ON runs(state,next_check);
        ''')
        self.db.execute("UPDATE runs SET state='unknown',detail='restart_during_submission',next_check=0 WHERE state='submitting'")

    def close(self):
        self.db.close()

    def sync(self, config, now):
        active = {t['id']: t for t in config['tasks'] if t['enabled']}
        self.db.execute('BEGIN IMMEDIATE')
        try:
            for row in self.db.execute('SELECT * FROM tasks').fetchall():
                task = active.get(row['id'])
                fingerprint = digest([config['scheduler_id'], config['sender'], config.get('timezone'), task])
                if task is None or fingerprint != row['fingerprint']:
                    self.db.execute('DELETE FROM tasks WHERE id=?', (row['id'],))
                    self.db.execute("UPDATE runs SET state='cancelled',detail='task_removed_disabled_or_changed' WHERE task_id=? AND state='pending'", (row['id'],))
            for ident, task in active.items():
                self.db.execute('INSERT OR IGNORE INTO tasks VALUES (?,?,?)',
                    (ident, digest([config['scheduler_id'], config['sender'], config.get('timezone'), task]), next_at(task, config, now - .000001)))
            self.db.execute('COMMIT')
        except BaseException:
            self.db.execute('ROLLBACK'); raise
        return active

    def tick(self, config, now=None, sender=None, stopping=lambda: False):
        realtime = now is None
        now = time.time() if now is None else now
        active = self.sync(config, now)
        sender = sender or Sender(config)
        self.db.execute('BEGIN IMMEDIATE')
        try:
            for row in self.db.execute('SELECT * FROM tasks WHERE next_due<=? ORDER BY next_due,id', (now,)).fetchall():
                task = active[row['id']]; at = row['next_due']
                rid = 'timer_' + digest([config['scheduler_id'], config['sender'], task['id'], iso(at)])[:40]
                overdue = now - at > task.get('misfire_grace_seconds', 120)
                unresolved = self.db.execute("SELECT 1 FROM runs WHERE task_id=? AND state IN ('submitting','unknown')", (task['id'],)).fetchone()
                state = 'skipped' if overdue or unresolved else 'pending'
                reason = 'misfire_no_backfill' if overdue else 'prior_outcome_unknown' if unresolved else ''
                body = '【' + config['sender'] + '→' + task['target'] + '】\n' + task['message']
                self.db.execute('INSERT OR IGNORE INTO runs(request_id,task_id,scheduled_at,state,target,body,detail,created_at) VALUES (?,?,?,?,?,?,?,?)',
                                (rid,task['id'],at,state,task['target'],body,reason,now))
                self.db.execute('UPDATE tasks SET next_due=? WHERE id=?', (next_at(task,config,now if overdue else at),task['id']))
            self.db.execute('COMMIT')
        except BaseException:
            self.db.execute('ROLLBACK'); raise
        # unknown 只查状态；重启后也不重新发送原消息。
        for row in self.db.execute("SELECT * FROM runs WHERE state='unknown' AND next_check<=? ORDER BY next_check,scheduled_at LIMIT 1", (now,)).fetchall():
            if stopping(): return
            if now - row['attempted_at'] > 86400:
                self.db.execute("UPDATE runs SET next_check=NULL,detail='manual_reconcile_required' WHERE request_id=?", (row['request_id'],))
                continue
            self.finish(row, sender.invoke(row, status=True), now)
        for row in self.db.execute("SELECT * FROM runs WHERE state='pending' ORDER BY scheduled_at,task_id LIMIT 100", ()).fetchall():
            if stopping(): return
            if realtime: now=time.time()
            task = active.get(row['task_id'])
            if not task or now - row['scheduled_at'] > task.get('misfire_grace_seconds', 120):
                self.db.execute("UPDATE runs SET state='skipped',detail='expired_before_send' WHERE request_id=?", (row['request_id'],)); continue
            self.db.execute('BEGIN IMMEDIATE')
            try:
                unresolved=self.db.execute("SELECT 1 FROM runs WHERE task_id=? AND state IN ('submitting','unknown') AND request_id<>?",(row['task_id'],row['request_id'])).fetchone()
                if unresolved:
                    self.db.execute("UPDATE runs SET state='skipped',detail='prior_outcome_unknown' WHERE request_id=?",(row['request_id'],))
                else:
                    self.db.execute("UPDATE runs SET state='submitting',attempted_at=?,next_check=? WHERE request_id=?", (now,now+30,row['request_id']))
                self.db.execute('COMMIT')
            except BaseException:
                self.db.execute('ROLLBACK');raise
            if unresolved: continue
            self.finish(row, sender.invoke(row), now)

    def finish(self, run, out, now):
        state = {'accepted':'accepted','definitive_failure':'rejected'}.get(out.get('outcome'), 'unknown')
        # 仅保存协议摘要，避免错误响应、正文或凭据进入普通日志。
        detail = json.dumps({k:out[k] for k in ('phase','accepted_by','reason') if k in out}, ensure_ascii=False)
        self.db.execute('UPDATE runs SET state=?,detail=?,next_check=? WHERE request_id=?',
                        (state,detail,now+30 if state=='unknown' else None,run['request_id']))
        print(json.dumps({'task':run['task_id'],'request_id':run['request_id'],'state':state},ensure_ascii=False),flush=True)

    def status(self, limit=50):
        return [dict(row) for row in self.db.execute('SELECT request_id,task_id,scheduled_at,state,attempted_at,detail FROM runs ORDER BY created_at DESC LIMIT ?', (limit,))]


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--config', required=True)
    parser.add_argument('--db', default=str(Path.home()/'.local/state/timer-scheduler/state.sqlite'))
    parser.add_argument('command', choices=['validate','plan','status','run'])
    parser.add_argument('--once', action='store_true', help='run只扫描一轮')
    args = parser.parse_args(argv)
    if args.command in ('validate','plan'):
        config=load(args.config)
        if args.command=='validate': print('配置有效；tasks='+str(len(config['tasks'])))
        else:
            now=time.time()
            print(json.dumps([{'id':t['id'],'target':t['target'],'enabled':t['enabled'],
                 'next_utc':iso(next_at(t,config,now)) if t['enabled'] else None} for t in config['tasks']],ensure_ascii=False,indent=2))
        return
    if args.command=='status':
        if not Path(args.db).exists(): print('[]'); return
        db=sqlite3.connect('file:'+str(Path(args.db).resolve())+'?mode=ro',uri=True);db.row_factory=sqlite3.Row
        print(json.dumps([dict(r) for r in db.execute('SELECT request_id,task_id,scheduled_at,state,detail FROM runs ORDER BY created_at DESC LIMIT 50')],ensure_ascii=False,indent=2));db.close();return
    with owner(args.db):
        scheduler=Scheduler(args.db)
        stop=False
        def stopping(*_):
            nonlocal stop
            stop=True
        signal.signal(signal.SIGTERM,stopping);signal.signal(signal.SIGINT,stopping)
        previous_error=None
        try:
            while not stop:
                try:
                    config=load(args.config)
                except (OSError,ValueError,KeyError,TypeError) as exc:
                    error=type(exc).__name__
                    if previous_error!=error: print('配置无效，暂停调度：'+error,file=sys.stderr,flush=True)
                    previous_error=error
                    if args.once: return 2
                else:
                    previous_error=None
                    scheduler.tick(config, stopping=lambda: stop)
                if args.once: break
                time.sleep(1)
        finally: scheduler.close()
    return 0


if __name__=='__main__':
    try: sys.exit(main())
    except (OSError,ValueError,KeyError,TypeError) as exc:
        print('启动失败：'+type(exc).__name__,file=sys.stderr);sys.exit(2)
