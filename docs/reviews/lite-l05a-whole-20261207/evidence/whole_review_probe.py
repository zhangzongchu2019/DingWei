import unittest
from test_lite_terminal import BoundKernelTests, RawKernelTests
from sessionhelper.lite_terminal import InputReceipt, LiteTerminalInput

class WholeProbe(unittest.TestCase):
    def test_raw_default_off(self):
        fixture = BoundKernelTests()
        adapter, _ = fixture.make()
        kernel = LiteTerminalInput(adapter)
        self.addCleanup(kernel.disconnect)
        epoch = fixture.ready(adapter, kernel)
        result = kernel.apply_human_input(epoch, 1, b'x', raw=True)
        self.assertEqual((result.state, adapter.child.parts), ('raw_mode_disabled', []),
                         'L05_WHOLE_RAW_DEFAULT_DISABLED')

    def test_unknown_does_not_offer_resend(self):
        dto = InputReceipt('original-epoch', 7, 'unknown', 2).c1_result()
        self.assertFalse(dto['manual_resend_allowed'], 'L05_WHOLE_UNKNOWN_NO_RESEND')
        self.assertEqual(dto['message'], '未知，请先查看终端；勿自动重发。')
        self.assertEqual((dto['epoch'],dto['input_seq'],dto['result']), ('original-epoch',7,'unknown'))

    def test_unacked_results_bound_admission(self):
        fixture = RawKernelTests()
        adapter, kernel, clock = fixture.make(capacity=2)
        self.addCleanup(fixture.doCleanups)
        epoch = fixture.ready(adapter, kernel)
        for seq in (1,2):
            self.assertEqual(kernel.apply_human_input(epoch,seq,b'x',raw=True).state,'applied')
        result = kernel.apply_human_input(epoch,3,b'z',raw=True)
        self.assertEqual((result.state,adapter.child.parts),('receipt_limit',[b'x',b'x']),
                         'L05_WHOLE_UNACKED_RESULTS_BOUND_ADMISSION')
        self.assertEqual(len(kernel.raw_results()),2)
