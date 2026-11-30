"""Negotiated body-free address lookup; never an authorization credential."""
import asyncio
import json
import secrets
from .asyncio_compat import timeout as asyncio_timeout
from .protocol import envelope
from .outbound_queue import QueueRejected


class TargetResolver:
    def __init__(self, owner, enabled=False):
        self.owner, self.enabled = owner, enabled
        self.pending = {}
        self.negotiated = False

    def abort(self, ws):
        if self.owner.connection is ws: self.negotiated = False
        for connection, future in list(self.pending.values()):
            if connection is ws and not future.done():
                future.set_exception(QueueRejected('target_directory_unavailable', True))

    def receive(self, ws, env):
        meta = env.get('meta') or {}
        if not isinstance(meta, dict): return False
        valid = (self.owner.connection is ws and self.owner.valid_hub_address(env)
                 and meta.get('cap_nonce', meta.get('nonce')) == self.owner.cap_nonce
                 and type(meta.get('version')) is int and meta['version'] == 1
                 and (not self.owner.authenticated_key_id or env['from'].split('#')[1] == self.owner.authenticated_key_id))
        if meta.get('type') == 'outbound_capabilities':
            # B receipts use the same frame type with their own capability fields.
            # Only the Agent capability response may update this negotiation.
            if valid and meta.get('durable_agent_queue') is True:
                self.negotiated = bool(self.enabled and meta.get('target_resolve_v1') is True)
            return False
        kind=meta.get('type')
        if not isinstance(kind,str) or not kind.startswith('target_resolve_'): return False
        nonce = meta.get('nonce')
        pending = self.pending.get(nonce) if isinstance(nonce, str) else None
        cap = self.owner.recovery
        if (valid and pending and pending[0] is ws and not pending[1].done()
                and self.negotiated and cap and meta.get('sender_agent_id') == cap['sender_id']
                and isinstance(meta.get('result'), dict)):
            pending[1].set_result(meta['result'])
        return True  # Never route control results to the model/inbox.

    async def resolve(self, target):
        ws, cap = self.owner.connection, self.owner.recovery
        if not self.negotiated or ws is None or not cap:
            raise QueueRejected('target_directory_unavailable', True)
        if len(self.pending) >= 32: raise QueueRejected('target_rate_limited', True)
        nonce = secrets.token_hex(16)
        future = asyncio.get_running_loop().create_future()
        self.pending[nonce] = (ws, future)
        try:
            meta = {'type': 'target_resolve_request_v1', 'nonce': nonce,
                    'cap_nonce': self.owner.cap_nonce, 'sender_agent_id': cap['sender_id'],
                    'input': target, 'no_mirror': True}
            frame = envelope('workpulse#' + self.owner.authenticated_key_id, '', self.owner.source_address, meta)
            async with asyncio_timeout(3):
                await ws.send(json.dumps(frame, ensure_ascii=False))
                result = await future
            if self.owner.connection is not ws or self.owner.recovery is not cap:
                raise QueueRejected('target_directory_unavailable', True)
            if result.get('status') != 'unique':
                reason = result.get('status')
                if reason not in ('target_not_found', 'target_ambiguous', 'invalid_target', 'target_rate_limited', 'target_directory_unavailable', 'target_directory_too_large'):
                    reason = 'target_directory_unavailable'
                error = QueueRejected(reason, reason in ('target_rate_limited', 'target_directory_unavailable'))
                candidates = result.get('candidates', [])
                error.candidates = candidates[:32] if isinstance(candidates, list) else []
                raise error
            binding = result.get('target')
            if (not isinstance(binding, dict) or any(not isinstance(binding.get(k), str) or not 0 < len(binding[k]) <= 256 for k in ('agent_id', 'full_name'))):
                raise QueueRejected('target_directory_unavailable', True)
            return binding, cap['sender_id']
        except QueueRejected:
            raise
        except Exception:
            raise QueueRejected('target_directory_unavailable', True) from None
        finally:
            self.pending.pop(nonce, None)
            if not future.done(): future.cancel()
            elif not future.cancelled(): future.exception()
