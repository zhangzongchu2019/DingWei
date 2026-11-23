"""asyncio.timeout compatibility for the declared Python 3.10+ runtime (E-01).

The helper floor is 3.10: 3.9 fails at import on module-level PEP 604 unions, so
3.10 is the only interpreter that actually selects the fallback below.

asyncio.timeout only exists on 3.11+. On older interpreters ``timeout`` is a
single-shot backport: expiry cancels the current task and ``__aexit__`` turns
that cancellation into ``asyncio.TimeoutError``. Rescheduling is not supported;
every helper call site uses a fixed delay. The fallback is always defined so
tests can exercise it on any interpreter.

Cancellation ownership on 3.10 (no Task.uncancel / Task.cancelling):
3.11 tells "my deadline cancelled the task" apart from "someone else cancelled
the task" with the per-task cancellation counter. 3.9/3.10 lack that counter,
so the fallback combines two CPython-stable discriminators instead:

* ``Task._must_cancel`` (present on CPython 3.9/3.10, the only interpreters that
  select the fallback) is True when a cancellation is already pending delivery
  to a task that has no fut_waiter. If it is set when our timer fires, an
  external or outer-deadline cancel already owns the pending cancellation; we
  must not overwrite its message, so we record that we did not originate it.
* each manager cancels with a unique private token as the cancel message. The
  CancelledError that finally reaches ``__aexit__`` carries the message of the
  cancel that won; only when that message is our own token did our deadline
  actually produce the cancellation we convert.

Together these keep an external CancelledError propagating as CancelledError
(R1) while still surfacing a deadline whose cancellation was absorbed by an
inner timeout or by business code (R2).
"""
import asyncio
import sys

_ENTERED = 1
_EXPIRING = 2
_EXITED = 3


class _FallbackTimeout:
    __slots__ = ('_delay', '_handle', '_task', '_state', '_token', '_originated')

    def __init__(self, delay):
        self._delay = delay
        self._handle = None
        self._task = None
        self._state = _ENTERED
        self._token = object()
        self._originated = False

    async def __aenter__(self):
        if self._delay is not None:
            self._task = asyncio.current_task()
            self._handle = asyncio.get_running_loop().call_later(self._delay, self._expire)
        return self

    def _expire(self):
        if self._state != _ENTERED:
            return
        self._state = _EXPIRING
        task = self._task
        if task is None or task.done():
            return
        if getattr(task, '_must_cancel', False):
            self._originated = False
            return
        self._originated = True
        task.cancel(self._token)

    async def __aexit__(self, exc_type, exc_val, exc_tb):
        if self._handle is not None:
            self._handle.cancel()
            self._handle = None
        if self._state == _EXPIRING:
            self._state = _EXITED
            if exc_type is asyncio.CancelledError:
                if (self._originated and exc_val is not None
                        and exc_val.args and exc_val.args[0] is self._token):
                    raise asyncio.TimeoutError from exc_val
                return False
            if exc_type is None and self._originated:
                raise asyncio.TimeoutError
        return False


def fallback_timeout(delay):
    return _FallbackTimeout(delay)


if sys.version_info >= (3, 11):
    timeout = asyncio.timeout
else:
    timeout = fallback_timeout
