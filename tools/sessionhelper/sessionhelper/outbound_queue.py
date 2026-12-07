"""Private ordinary-send responsibility journal; no model execution or secrets.

Unconfirmed bodies aren't evicted. Small accepted/rejected fences are retained;
capacity rejects new admissions rather than silently reopening request IDs.
"""
from __future__ import annotations
import contextlib
import hashlib
import hmac
import json
import os
import re
import sqlite3
import secrets
import time
import uuid
from . import __version__
from .send_dingwei import DEFAULT_CALLER_RETENTION, parse_caller_retention


class QueueRejected(Exception):
    def __init__(self, reason, retryable=False):
        self.reason, self.retryable = reason, retryable
        super().__init__(reason)


class QueueCommitUnknown(Exception):
    pass


class OutboundQueue:
    MAX_PENDING = 1024
    MAX_BYTES = 32 << 20
    MAX_RECORDS = 65536
    MAX_AUDIT = 8192
    MAX_ATTEMPTS = 64
    WINDOW = 24 * 3600

    def __init__(self, path, *, clock=time.time, retention=DEFAULT_CALLER_RETENTION):
        self.retention = parse_caller_retention(retention)
        self.path, self.clock = os.path.abspath(path), clock
        os.makedirs(os.path.dirname(self.path), mode=0o700, exist_ok=True)
        if os.path.lexists(self.path) and (os.path.islink(self.path) or not os.path.isfile(self.path)):
            raise ValueError('outbound queue requires a private regular file')
        fd = os.open(self.path, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
        os.fchmod(fd, 0o600); os.close(fd)
        with self.db() as db:
            db.executescript('''
            PRAGMA journal_mode=WAL;
            CREATE TABLE IF NOT EXISTS outbound_request(
              request_id TEXT PRIMARY KEY, sender_id TEXT NOT NULL, source_id TEXT NOT NULL UNIQUE,
              target_id TEXT NOT NULL, target TEXT NOT NULL, digest TEXT NOT NULL,
              body TEXT NOT NULL, meta TEXT NOT NULL, state TEXT NOT NULL DEFAULT 'local_queued',
              reason TEXT NOT NULL DEFAULT '', delivery_id TEXT NOT NULL DEFAULT '',
              created REAL NOT NULL, next_attempt REAL NOT NULL, attempts INTEGER NOT NULL DEFAULT 0,
              lease_owner TEXT NOT NULL DEFAULT '', lease_until REAL NOT NULL DEFAULT 0,
              ever_attempted INTEGER NOT NULL DEFAULT 0);
            CREATE INDEX IF NOT EXISTS outbound_pending ON outbound_request(state,sender_id,next_attempt,created);
            CREATE INDEX IF NOT EXISTS outbound_created ON outbound_request(created,request_id);
            CREATE TABLE IF NOT EXISTS outbound_event(seq INTEGER PRIMARY KEY AUTOINCREMENT,source_id TEXT NOT NULL,ts REAL NOT NULL,data TEXT NOT NULL);
            CREATE INDEX IF NOT EXISTS outbound_event_source ON outbound_event(source_id,seq);
            CREATE TABLE IF NOT EXISTS outbound_target(alias TEXT PRIMARY KEY, agent_id TEXT NOT NULL, full_name TEXT NOT NULL);
            CREATE TABLE IF NOT EXISTS outbound_target_candidate(alias TEXT NOT NULL, agent_id TEXT NOT NULL, full_name TEXT NOT NULL, PRIMARY KEY(alias,agent_id));
            CREATE TABLE IF NOT EXISTS outbound_peer(key TEXT PRIMARY KEY,value TEXT NOT NULL);
            CREATE TABLE IF NOT EXISTS outbound_external_request(
              request_id TEXT PRIMARY KEY, source_id TEXT NOT NULL UNIQUE,
              sender_address TEXT NOT NULL, digest TEXT NOT NULL, created REAL NOT NULL);
            CREATE TABLE IF NOT EXISTS outbound_external_result_v1(
              request_id TEXT PRIMARY KEY, source_id TEXT NOT NULL UNIQUE,
              authenticated_sender_id TEXT NOT NULL, owner_domain TEXT NOT NULL,
              request_digest TEXT NOT NULL,
              state TEXT NOT NULL CHECK(state IN ('unknown','external_sent','rejected')),
              external_message_id TEXT NOT NULL DEFAULT '', reason TEXT NOT NULL DEFAULT '',
              observed_at REAL NOT NULL,
              result_version INTEGER NOT NULL DEFAULT 1 CHECK(result_version=1),
              CHECK(state<>'external_sent' OR length(external_message_id)>0));


            ''')

            # A legacy helper can change sender_id while it knows only the old
            # unique-alias table. Re-upgrade must not use another sender's index.
            db.execute('BEGIN IMMEDIATE')
            sender=db.execute("SELECT value FROM outbound_peer WHERE key='sender_id'").fetchone()
            current_sender=sender[0] if sender else ''
            indexed=db.execute("SELECT value FROM outbound_peer WHERE key='candidate_sender_id'").fetchone()
            if indexed is None or indexed[0]!=current_sender:
                db.execute('DELETE FROM outbound_target_candidate')
                db.execute('INSERT OR IGNORE INTO outbound_target_candidate SELECT alias,agent_id,full_name FROM outbound_target')
                db.execute("INSERT OR REPLACE INTO outbound_peer VALUES('candidate_sender_id',?)",(current_sender,))
            db.commit()

    @contextlib.contextmanager
    def db(self):
        db = sqlite3.connect(self.path, timeout=2, isolation_level=None)
        db.row_factory = sqlite3.Row
        db.execute('PRAGMA synchronous=FULL')
        try: yield db
        finally: db.close()

    def update_peer(self, sender_id, targets):
        if not isinstance(sender_id, str) or not sender_id or len(sender_id) > 256:
            raise ValueError('invalid authenticated sender')
        with self.db() as db:
            db.execute('BEGIN IMMEDIATE')
            old=db.execute("SELECT value FROM outbound_peer WHERE key='sender_id'").fetchone()
            db.execute("INSERT OR REPLACE INTO outbound_peer VALUES('sender_id',?)", (sender_id,))
            db.execute("INSERT OR REPLACE INTO outbound_peer VALUES('candidate_sender_id',?)", (sender_id,))
            if old and old[0]!=sender_id:
                db.execute("UPDATE outbound_request SET state=CASE WHEN ever_attempted=1 THEN 'unknown' ELSE 'rejected' END,reason='sender_identity_changed',body=CASE WHEN ever_attempted=0 THEN '' ELSE body END,meta=CASE WHEN ever_attempted=0 THEN '{}' ELSE meta END WHERE sender_id!=? AND state IN ('local_queued','unknown')",(sender_id,))
            if targets is None and old and old[0]==sender_id:
                db.commit();return
            db.execute('DELETE FROM outbound_target')
            db.execute('DELETE FROM outbound_target_candidate')
            if targets is None:
                db.commit();return
            for target in targets[:1024]:
                if not isinstance(target, dict): continue
                aid, full = target.get('agent_id'), target.get('full_name')
                if not isinstance(aid, str) or not 0<len(aid)<=256 or not isinstance(full, str) or not 0<len(full)<=256: continue
                aliases = target.get('aliases', [])
                if not isinstance(aliases, list): continue
                for alias in [full, *aliases[:2]]:
                    if isinstance(alias, str) and 0 < len(alias) <= 256:
                        db.execute('INSERT OR REPLACE INTO outbound_target_candidate VALUES(?,?,?)', (alias.lower(), aid, full))
            db.execute('INSERT INTO outbound_target SELECT alias,min(agent_id),min(full_name) FROM outbound_target_candidate GROUP BY alias HAVING count(*)=1')
            db.commit()

    def has_request(self, request_id):
        with self.db() as db:
            return bool(db.execute('SELECT 1 FROM outbound_request WHERE request_id=?',(request_id,)).fetchone())

    def sender(self):
        with self.db() as db:
            r = db.execute("SELECT value FROM outbound_peer WHERE key='sender_id'").fetchone()
            return r[0] if r else ''

    @staticmethod
    def external_target(target):
        """Only explicit Feishu addresses, never fallback from an Agent miss.

        Supported: ou_/oc_ ID#owner_key#BotName. Other multi-part addresses,
        malformed external IDs and bare open IDs are static refusals.
        """
        if not isinstance(target, str) or not target or len(target)>512 or any(c.isspace() for c in target):
            raise QueueRejected('invalid_target')
        if any(c in target for c in ('/', '\\', ':', '@')) or target.startswith('#'):
            raise QueueRejected('outbound_recovery_unsupported')
        parts=target.split('#')
        if len(parts)==2 and not all(parts):raise QueueRejected('invalid_target')
        # A dotted Agent full name is a directory lookup, even when its short
        # name starts with ou_/oc_. This is classification, never a fallback
        # from a failed identity or permission check.
        if len(parts)<=2 and re.fullmatch(r'[A-Za-z0-9_][A-Za-z0-9_-]{0,127}\.[A-Za-z0-9_][A-Za-z0-9_-]{0,127}',parts[0]):
            return False
        external=parts[0].startswith(('ou_','oc_'))
        if external:
            if (len(parts)!=3 or not re.fullmatch(r'(?:ou|oc)_[A-Za-z0-9_-]+',parts[0])
                    or any(not re.fullmatch(r'[A-Za-z0-9_.-]{1,128}',part) for part in parts[1:])):
                raise QueueRejected('invalid_external_target')
            return True
        if len(parts)>2:
            raise QueueRejected('outbound_recovery_unsupported')
        return False

    @staticmethod
    def external_outcome(row):
        # A fence records only that a one-shot attempt may have happened. It is
        # neither a retained body nor a queue entry and never licenses replay.
        return {'request_id':row['request_id'],'source_message_id':row['source_id'],
                'phase':'unknown','accepted_by':'unknown','outcome':'unknown',
                'reason':'external_delivery_unconfirmed','status_ref':row['request_id'],'retryable':False}

    def reserve_external(self, request_id, target, body, meta, sender_address, *, connected):
        if not isinstance(request_id,str) or not re.fullmatch(r'[A-Za-z0-9_.:-]{1,128}',request_id):
            raise QueueRejected('invalid_request_id')
        if not isinstance(body,str) or not body.strip() or len(body.encode())>1<<20:
            raise QueueRejected('invalid_body')
        if not self.external_target(target):
            raise QueueRejected('outbound_recovery_unsupported')
        if not isinstance(meta,dict) or set(meta)-{'reply_to','in_reply_to','reply_policy','kind','ipc_body_amr_v1'}:
            raise QueueRejected('invalid_metadata')
        source=sender_address.split('#') if isinstance(sender_address,str) else []
        if len(source)!=2 or not all(source) or target.split('#')[1]!=source[1]:
            raise QueueRejected('permission_denied')
        metadata=json.dumps(meta,sort_keys=True,ensure_ascii=False,separators=(',',':'),allow_nan=False)
        digest=hashlib.sha256(json.dumps([target,body,json.loads(metadata)],ensure_ascii=False,sort_keys=True,separators=(',',':')).encode()).hexdigest()
        with self.db() as db:
            db.execute('BEGIN IMMEDIATE')
            # The ID namespace is shared: an old Agent unknown can never be
            # changed into an external send, even across process restarts.
            if db.execute('SELECT 1 FROM outbound_request WHERE request_id=?',(request_id,)).fetchone():
                raise QueueRejected('idempotency_conflict')
            old=db.execute('SELECT * FROM outbound_external_request WHERE request_id=?',(request_id,)).fetchone()
            if old:
                if old['sender_address']!=sender_address:raise QueueRejected('sender_identity_changed')
                if old['digest']!=digest:raise QueueRejected('idempotency_conflict')
                db.commit();return self.external_outcome(old),False
            if not connected:raise QueueRejected('external_transport_unavailable',True)
            total=db.execute('SELECT count(*) FROM outbound_external_request').fetchone()[0]
            total+=db.execute('SELECT count(*) FROM outbound_request WHERE created>=?',(self.clock()-self.retention,)).fetchone()[0]
            if total>=self.MAX_RECORDS:raise QueueRejected('local_queue_full',True)
            row={'request_id':request_id,'source_id':uuid.uuid4().hex,'sender_address':sender_address,'digest':digest,'created':self.clock()}
            db.execute('INSERT INTO outbound_external_request VALUES(?,?,?,?,?)',tuple(row.values()))
            try:db.commit()
            except sqlite3.Error:raise QueueCommitUnknown() from None
            return self.external_outcome(row),True

    def submit(self, request_id, target, body, meta, *, actor_id=None, accept_new=True, resolved_binding=None):
        try:
            return self._submit(request_id,target,body,meta,actor_id=actor_id,accept_new=accept_new,resolved_binding=resolved_binding)
        except (sqlite3.Error,OSError):
            # _submit promotes a failed COMMIT to QueueCommitUnknown. Earlier
            # failures are rolled back by closing the private transaction.
            raise QueueRejected('local_queue_unavailable',True) from None

    def _submit(self, request_id, target, body, meta, *, actor_id=None, accept_new=True, resolved_binding=None):
        if not isinstance(request_id, str) or not re.fullmatch(r'[A-Za-z0-9_.:-]{1,128}', request_id):
            raise QueueRejected('invalid_request_id')
        if not isinstance(body, str) or not body.strip() or len(body.encode()) > (1 << 20):
            raise QueueRejected('invalid_body')
        if not isinstance(target, str) or not target or len(target.encode('utf-8')) > 512 or any(ord(c)<32 or ord(c)==127 for c in target):
            raise QueueRejected('invalid_target')
        if target.startswith(('#','@')) or len(target.split('#',1)[0].split('.'))>2:
            raise QueueRejected('outbound_recovery_unsupported')
        if not isinstance(meta,dict) or set(meta)-{'reply_to','in_reply_to','reply_policy','kind','ipc_body_amr_v1'}:
            raise QueueRejected('invalid_metadata')
        metadata = json.dumps(meta or {}, sort_keys=True, ensure_ascii=False, separators=(',', ':'), allow_nan=False)
        digest = hashlib.sha256(json.dumps([target, body, json.loads(metadata)], ensure_ascii=False, sort_keys=True, separators=(',', ':')).encode()).hexdigest()
        now = self.clock()
        with self.db() as db:
            db.execute('BEGIN IMMEDIATE')
            if db.execute('SELECT 1 FROM outbound_external_request WHERE request_id=?',(request_id,)).fetchone():
                raise QueueRejected('idempotency_conflict')
            sender = db.execute("SELECT value FROM outbound_peer WHERE key='sender_id'").fetchone()
            if actor_id is not None and (not sender or sender[0]!=actor_id):
                raise QueueRejected('sender_identity_changed',True)
            old = db.execute('SELECT * FROM outbound_request WHERE request_id=?', (request_id,)).fetchone()
            if old:
                if not sender or old['sender_id']!=sender[0]:raise QueueRejected('sender_identity_changed')
                if old['digest'] != digest: raise QueueRejected('idempotency_conflict')
                return self.outcome(old)
            if not accept_new: raise QueueRejected('outbound_recovery_unsupported')
            if resolved_binding is None and any(c.isspace() for c in target):
                raise QueueRejected('invalid_target')
            # Names are only lookup inputs. The stable ID is pinned before any
            # body write, including an admission made while the WS is offline.
            alias = target.lower()
            bindings = db.execute('SELECT * FROM outbound_target_candidate WHERE alias=?', (alias,)).fetchall()
            if resolved_binding is None and len(bindings)>1:
                error=QueueRejected('target_ambiguous')
                error.candidates=[{'full_name':r['full_name']} for r in bindings[:32]]
                raise error
            binding = resolved_binding if resolved_binding is not None else (bindings[0] if bindings else None)
            if not sender or not binding: raise QueueRejected('target_identity_unavailable', True)
            count, size = db.execute("SELECT count(*),COALESCE(sum(length(CAST(body AS BLOB))+length(CAST(meta AS BLOB))),0) FROM outbound_request WHERE state IN ('local_queued','unknown')").fetchone()
            cutoff = now - self.retention
            db.execute("DELETE FROM outbound_request WHERE request_id IN (SELECT request_id FROM outbound_request WHERE created<? AND state IN ('hub_durable_queued','rejected') ORDER BY created,request_id LIMIT 256)", (cutoff,))
            total = db.execute('SELECT count(*) FROM outbound_request WHERE created>=?',(cutoff,)).fetchone()[0]
            total += db.execute('SELECT count(*) FROM outbound_external_request').fetchone()[0]
            if count >= self.MAX_PENDING or size + len(body.encode()) + len(metadata.encode()) > self.MAX_BYTES or total >= self.MAX_RECORDS:
                raise QueueRejected('local_queue_full', True)
            sid = uuid.uuid4().hex
            db.execute('INSERT INTO outbound_request(request_id,sender_id,source_id,target_id,target,digest,body,meta,created,next_attempt) VALUES(?,?,?,?,?,?,?,?,?,?)',
                       (request_id, sender[0], sid, binding['agent_id'], binding['full_name'], digest, body, metadata, now, now))
            row = db.execute('SELECT * FROM outbound_request WHERE request_id=?', (request_id,)).fetchone()
            try:db.commit()
            except sqlite3.Error:raise QueueCommitUnknown() from None
            return self.outcome(row)

    def status(self, request_id, *, actor_id=None, sender_address=None):
        with self.db() as db:
            external=db.execute('SELECT * FROM outbound_external_request WHERE request_id=?',(request_id,)).fetchone()
            if external:
                if sender_address is None:
                    return {'phase':'unknown','accepted_by':'unknown','outcome':'unknown','reason':'external_identity_unavailable','request_id':request_id,'status_ref':request_id,'retryable':False}
                if external['sender_address']!=sender_address:
                    return {'phase':'rejected','accepted_by':'none','outcome':'definitive_failure','reason':'sender_identity_changed','request_id':request_id,'retryable':False}
                return self.external_outcome(external)
            r=db.execute('SELECT * FROM outbound_request WHERE request_id=?',(request_id,)).fetchone()
            if r is None:
                # A concurrent IPC transaction may still be committing. Absence
                # here is not proof that the original request never took effect.
                return {'phase':'unknown','accepted_by':'unknown','outcome':'unknown','reason':'request_not_found','request_id':request_id,'status_ref':request_id,'retryable':False}
            sender=db.execute("SELECT value FROM outbound_peer WHERE key='sender_id'").fetchone()
            expected=actor_id if actor_id is not None else (sender[0] if sender else '')
            if r['sender_id']!=expected:
                return {'phase':'rejected','accepted_by':'none','outcome':'definitive_failure','reason':'sender_identity_changed','request_id':request_id,'retryable':False}
            result=self.outcome(r)
            result['recent_attempts']=[json.loads(e[0]) for e in db.execute('SELECT data FROM outbound_event WHERE source_id=? ORDER BY seq DESC LIMIT 4',(r['source_id'],))]
            oldest=db.execute('SELECT min(seq),min(ts) FROM outbound_event').fetchone()
            result['audit_retention']={'maximum_events':self.MAX_AUDIT,'oldest_sequence':oldest[0],'oldest_utc_epoch':oldest[1]}
            return result

    def record(self,db,row,phase,reason,delivery_id='',error_type=''):
        event={'source_message_id':row['source_id'],'sender_agent_id':row['sender_id'],'target_agent_id':row['target_id'],
               'attempt':row['attempts'],'phase':phase,'reason':reason,'delivery_id':delivery_id,'helper_version':__version__,'utc_epoch':self.clock()}
        if error_type and re.fullmatch(r'[A-Za-z_][A-Za-z0-9_]{0,63}',error_type):
            event['error_type']=error_type
        db.execute('INSERT INTO outbound_event(source_id,ts,data) VALUES(?,?,?)',(row['source_id'],self.clock(),json.dumps(event,sort_keys=True)))
        # Diagnostic retention is bounded; business bodies and idempotency
        # fences are separate and are never evicted with these events.
        db.execute('DELETE FROM outbound_event WHERE seq <= (SELECT COALESCE(max(seq),0)-? FROM outbound_event)',(self.MAX_AUDIT,))

    @staticmethod
    def outcome(row):
        phase = row['state']
        result = {'request_id': row['request_id'], 'source_message_id': row['source_id'], 'to': row['target'],
                  'phase': phase, 'accepted_by': 'hub' if phase == 'hub_durable_queued' else ('none' if phase == 'rejected' else 'local_helper'),
                  'outcome': 'accepted' if phase in ('local_queued', 'hub_durable_queued') else ('unknown' if phase == 'unknown' else 'definitive_failure'),
                  'reason': row['reason'], 'retryable': False, 'status_ref': row['request_id'], 'attempts':row['attempts']}
        if row['delivery_id']: result['delivery_id'] = row['delivery_id']
        if phase == 'unknown': result['accepted_by'] = 'unknown'
        return result

    def expire(self):
        now=self.clock()
        with self.db() as db:
            db.execute('BEGIN IMMEDIATE')
            rows=db.execute("SELECT request_id,source_id,sender_id,target_id,attempts,ever_attempted FROM outbound_request WHERE state IN ('local_queued','unknown') AND created<=? AND reason!='outbound_recovery_expired' AND lease_until<=? ORDER BY created,request_id LIMIT ?",(now-self.WINDOW,now,self.MAX_PENDING)).fetchall()
            for row in rows:
                phase='unknown' if row['ever_attempted'] else 'rejected'
                db.execute("UPDATE outbound_request SET body=CASE WHEN ever_attempted=0 THEN '' ELSE body END,meta=CASE WHEN ever_attempted=0 THEN '{}' ELSE meta END,state=?,reason='outbound_recovery_expired',lease_owner='',lease_until=0 WHERE request_id=?",(phase,row['request_id']))
                self.record(db,row,phase,'outbound_recovery_expired')
            db.commit()
            return len(rows)

    def claim(self, owner, sender_id):
        self.expire()
        now = self.clock()
        with self.db() as db:
            db.execute('BEGIN IMMEDIATE')
            # Never convert an attempted-but-unconfirmed intent into proof that
            # Hub didn't accept it. Keep its body and make the stop visible.
            row = db.execute("SELECT * FROM outbound_request WHERE sender_id=? AND state IN ('local_queued','unknown') AND created>? AND attempts<? AND next_attempt<=? AND lease_until<=? AND reason NOT IN ('outbound_recovery_unsupported','sender_identity_changed') ORDER BY created,request_id LIMIT 1", (sender_id, now - self.WINDOW, self.MAX_ATTEMPTS, now, now)).fetchone()
            if not row: db.commit(); return None
            db.execute("UPDATE outbound_request SET state='unknown',ever_attempted=1,attempts=attempts+1,lease_owner=?,lease_until=? WHERE request_id=?", (owner, now + 30, row['request_id']))
            result = dict(db.execute('SELECT * FROM outbound_request WHERE request_id=?', (row['request_id'],)).fetchone())
            self.record(db,result,'unknown','outbound_confirmation_pending')
            db.commit();return result

    def finish(self, request_id, owner, *, phase, reason='', delivery_id='', error_type=''):
        if phase not in ('hub_durable_queued', 'rejected', 'unknown', 'local_queued'): raise ValueError('invalid outbound phase')
        with self.db() as db:
            db.execute('BEGIN IMMEDIATE')
            row = db.execute('SELECT * FROM outbound_request WHERE request_id=? AND lease_owner=?', (request_id, owner)).fetchone()
            if not row: return False
            if phase in ('unknown', 'local_queued') and row['attempts'] >= self.MAX_ATTEMPTS:
                phase, reason = 'unknown', 'outbound_recovery_exhausted'
            delay = min(30, 2 ** min(5, row['attempts'] - 1) + secrets.randbelow(100)/100)
            db.execute("UPDATE outbound_request SET state=?,reason=?,delivery_id=?,lease_owner='',lease_until=0,next_attempt=?,body=CASE WHEN ? IN ('hub_durable_queued','rejected') THEN '' ELSE body END,meta=CASE WHEN ? IN ('hub_durable_queued','rejected') THEN '{}' ELSE meta END WHERE request_id=?", (phase, reason, delivery_id, self.clock() + delay, phase, phase, request_id))
            self.record(db,row,phase,reason,delivery_id,error_type)
            db.commit(); return True

    def unsupported_peer(self):
        with self.db() as db:
            db.execute('BEGIN IMMEDIATE')
            rows=db.execute("SELECT request_id,source_id,sender_id,target_id,attempts,ever_attempted FROM outbound_request WHERE state IN ('local_queued','unknown') AND reason!='outbound_recovery_unsupported' AND lease_until<=? ORDER BY created,request_id LIMIT ?",(self.clock(),self.MAX_PENDING)).fetchall()
            for row in rows:
                phase='unknown' if row['ever_attempted'] else 'rejected'
                db.execute("UPDATE outbound_request SET body=CASE WHEN ever_attempted=0 THEN '' ELSE body END,meta=CASE WHEN ever_attempted=0 THEN '{}' ELSE meta END,state=?,reason='outbound_recovery_unsupported' WHERE request_id=?",(phase,row['request_id']))
                self.record(db,row,phase,'outbound_recovery_unsupported')
            db.commit()

    def external_fence(self, request_id, sender_address):
        with self.db() as db:
            row = db.execute('SELECT * FROM outbound_external_request WHERE request_id=?', (request_id,)).fetchone()
            if row is None:
                return None
            if not sender_address or row['sender_address'] != sender_address:
                raise QueueRejected('sender_identity_changed')
            return dict(row)

    def record_external_result(self, request_id, sender_address, stable_sender, result=None):
        """Bind/settle a companion row; the legacy five-column fence is immutable.

        The caller must first verify WS/nonce/generation. Recheck the durable
        fence and stable actor here, before exposing any received success.
        """
        from .external_send import valid_message_id
        if (not isinstance(stable_sender, str) or not 0 < len(stable_sender) <= 256
                or not isinstance(sender_address, str) or len(sender_address.split('#')) != 2):
            raise QueueRejected('external_identity_unavailable')
        owner = sender_address.split('#')[1]
        with self.db() as db:
            db.execute('BEGIN IMMEDIATE')
            db.execute('DELETE FROM outbound_external_result_v1 WHERE observed_at<?',(self.clock()-30*86400,))
            fence = db.execute('SELECT * FROM outbound_external_request WHERE request_id=?', (request_id,)).fetchone()
            if fence is None or fence['sender_address'] != sender_address:
                raise QueueRejected('sender_identity_changed')
            prior = db.execute('SELECT * FROM outbound_external_result_v1 WHERE request_id=?', (request_id,)).fetchone()
            if prior and (prior['authenticated_sender_id'] != stable_sender or prior['owner_domain'] != owner
                          or prior['source_id'] != fence['source_id'] or not hmac.compare_digest(prior['request_digest'], fence['digest'])):
                raise QueueRejected('sender_identity_changed')
            if prior is None:
                db.execute('INSERT INTO outbound_external_result_v1(request_id,source_id,authenticated_sender_id,owner_domain,request_digest,state,observed_at) VALUES(?,?,?,?,?,?,?)',
                           (request_id,fence['source_id'],stable_sender,owner,fence['digest'],'unknown',self.clock()))
            if result is not None:
                if not isinstance(result, dict):
                    raise QueueRejected('external_confirmation_invalid')
                state, reason, message_id = result.get('state'), result.get('reason', ''), ''
                if state not in ('preparing', 'queued', 'sending', 'unknown', 'rejected', 'external_sent'):
                    raise QueueRejected('external_confirmation_invalid')
                if state == 'external_sent':
                    message_id = result.get('external_message_id')
                    if result.get('durable') is not True or not valid_message_id(message_id):
                        raise QueueRejected('external_confirmation_invalid')
                    reason = 'external_api_accepted'
                elif state in ('preparing', 'queued', 'sending'):
                    state, reason = 'unknown', 'external_delivery_pending'
                if not isinstance(reason, str) or (reason and re.fullmatch(r'[a-z_]{1,64}', reason) is None):
                    reason = 'external_result_unknown'
                if prior is not None and prior['state'] == 'external_sent':
                    if state == 'external_sent' and prior['external_message_id'] != message_id:
                        raise QueueRejected('idempotency_conflict')
                    # A timeout/miss/rejection cannot undo an already stored fact.
                elif prior is None or prior['state'] != 'rejected':
                    db.execute('UPDATE outbound_external_result_v1 SET observed_at=CASE WHEN state<>? OR external_message_id<>? THEN ? ELSE observed_at END,state=?,external_message_id=?,reason=? WHERE request_id=?',
                               (state,message_id,self.clock(),state,message_id,reason,request_id))
            current = db.execute('SELECT * FROM outbound_external_result_v1 WHERE request_id=?', (request_id,)).fetchone()
            try:
                db.commit()
            except sqlite3.Error:
                raise QueueCommitUnknown() from None
            outcome = self.external_outcome(fence)
            if current['state'] == 'external_sent':
                outcome.update(phase='external_sent',accepted_by='feishu_api',outcome='accepted',
                               reason='external_api_accepted',external_message_id=current['external_message_id'],confirmation='api_accepted',confirmation_text='飞书平台 API 已接受；不代表真人已读。')
            elif current['state'] == 'rejected':
                outcome.update(phase='rejected',accepted_by='none',outcome='definitive_failure',reason=current['reason'])
            elif current['reason']:
                outcome['reason'] = current['reason']
            if outcome['outcome']=='unknown':
                outcome['next_action']='query_status_only'
                outcome['confirmation_text']=('Hub已持久接管，飞书结果待查询。' if outcome['reason']=='external_delivery_pending' else '结果未知，可用原请求号查询；请勿自动重发。')
            return outcome

    def read_external_result(self,request_id,sender_address,stable_sender):
        with self.db() as db:
            db.execute('DELETE FROM outbound_external_result_v1 WHERE observed_at<?',(self.clock()-30*86400,))
            fence=db.execute('SELECT * FROM outbound_external_request WHERE request_id=?',(request_id,)).fetchone()
            prior=db.execute('SELECT * FROM outbound_external_result_v1 WHERE request_id=?',(request_id,)).fetchone()
            if fence is None or prior is None:return None
            if (fence['sender_address']!=sender_address or prior['authenticated_sender_id']!=stable_sender
                    or prior['owner_domain']!=sender_address.split('#')[-1]
                    or prior['source_id']!=fence['source_id'] or not hmac.compare_digest(prior['request_digest'],fence['digest'])):
                raise QueueRejected('sender_identity_changed')
            outcome=self.external_outcome(fence)
            if prior['state']=='external_sent':
                outcome.update(phase='external_sent',accepted_by='feishu_api',outcome='accepted',reason='external_api_accepted',
                               external_message_id=prior['external_message_id'],confirmation='api_accepted',confirmation_text='飞书平台 API 已接受；不代表真人已读。')
            elif prior['state']=='rejected':
                outcome.update(phase='rejected',accepted_by='none',outcome='definitive_failure',reason=prior['reason'])
            elif prior['reason']:outcome['reason']=prior['reason']
            return outcome
