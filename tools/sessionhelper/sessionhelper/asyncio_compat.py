"""asyncio.timeout compatibility for the declared Python 3.9+ runtime (E-01).

asyncio.timeout only exists on 3.11+. On older interpreters ``timeout`` is a
single-shot backport with async-timeout-4.x semantics: expiry cancels the
current task and ``__aexit__`` turns that cancellation into
``asyncio.TimeoutError``. Rescheduling is not supported; every helper call
site uses a fixed delay. The fallback is always defined so tests can exercise
it on any interpreter.
"""
import asyncio
import sys


class _FallbackTimeout:
    __slots__ = ('_delay', '_handle', '_expired', '_task')

    def __init__(self, delay):
        self._delay = delay
        self._handle = None
        self._expired = False
        self._task = None

    async def __aenter__(self):
        if self._delay is not None:
            self._task = asyncio.current_task()
            self._handle = asyncio.get_running_loop().call_later(self._delay, self._expire)
        return self

    def _expire(self):
        self._expired = True
        if self._task is not None and not self._task.done():
            self._task.cancel()

    async def __aexit__(self, exc_type, exc_val, exc_tb):
        if self._handle is not None:
            self._handle.cancel()
            self._handle = None
        if self._expired and exc_type is asyncio.CancelledError:
            raise asyncio.TimeoutError from exc_val
        return False


def fallback_timeout(delay):
    return _FallbackTimeout(delay)


if sys.version_info >= (3, 11):
    timeout = asyncio.timeout
else:
    timeout = fallback_timeout
