import unittest
from test_lite_terminal import RawKernelTests

class RawAProbe(unittest.TestCase):
    make = RawKernelTests.make
    ready = RawKernelTests.ready
    held = RawKernelTests.held

    def test_deadline_returns_each_key_at_two_seconds(self):
        adapter, kernel, clock = self.make()
        epoch, tx = self.held(adapter, kernel)
        kernel.apply_human_input(epoch, 1, b'old\r', raw=True)
        clock.advance(2)
        actual = [(r.epoch,r.input_seq,r.state) for r in kernel.raw_results()]
        self.assertEqual(actual, [(epoch,1,'not_applied')], 'L05_RAW_HARD_2S_EACH_SEQ_RETURNED')
        self.assertEqual(adapter.child.parts, [])

    def test_expired_enter_is_not_written_by_timeout_or_late_finish(self):
        adapter, kernel, clock = self.make()
        epoch, tx = self.held(adapter, kernel)
        kernel.apply_human_input(epoch, 1, b'old\r', raw=True)
        clock.advance(2)
        adapter.injection_safety.finish(tx, True)
        kernel.flush_raw_input()
        kernel.apply_human_input(epoch, 1, b'old\r', raw=True)
        self.assertEqual(adapter.child.parts, [], 'L05_RAW_EXPIRED_ENTER_NEVER_REPLAYED')
