#!/usr/bin/env python3
"""Run the outbound helper suites as if asyncio.timeout did not exist (E-01).

Reproduces a Python 3.10 interpreter on any newer interpreter: deletes
asyncio.timeout and rebinds the helper modules to the compat fallback, exactly
what the import-time selection does on 3.10. Exit code is the unittest result.
"""
import asyncio
import sys
import unittest
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
sys.path[:0] = [str(ROOT / 'tools/sessionhelper'), str(ROOT / 'tools/sessionhelper/tests')]

from sessionhelper import asyncio_compat, desktop_pilot, outbound_receipt, session_heartbeat

# websockets selects its own timeout backport by sys.version_info at import
# time; import it before the deletion so the transport behaves as it does on a
# real 3.10 host (bundled backport), while the helper paths use the fallback.
import websockets.asyncio.client
import websockets.asyncio.server

loader = unittest.TestLoader()
suite = unittest.TestSuite(loader.loadTestsFromName(name) for name in (
    'test_outbound_receipt', 'test_outbound_queue', 'test_session_heartbeat',
    'test_asyncio_compat'))

if hasattr(asyncio, 'timeout'):
    del asyncio.timeout
for module in (outbound_receipt, session_heartbeat, desktop_pilot):
    mock.patch.object(module, 'asyncio_timeout', asyncio_compat.fallback_timeout).start()

result = unittest.TextTestRunner(verbosity=1).run(suite)
sys.exit(0 if result.wasSuccessful() else 1)
