# 具名未执行与跳过

现场 UX-LIVE-MAC-03：本机为Linux WPE WebKit26.6，无原macOS Safari执行位；截图白条未按像素复现，不判验收通过。未登录现网/未部署。

m8 PG strict整包rc0，含子用例PASS1849、SKIP29、FAIL0；未缺PG。以下为测试自己的显式条件，不把SKIP算PASS：

- `TestChangeEvidenceConsoleBrowser`：console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
- `TestMuxProductHTTP1EightSeats`：console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
- `TestConsolePlatformPayloadDump`：console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
- `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel`：console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude`：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex`：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit`：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected`：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm`：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected`：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm`：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread`：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist`：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread`：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist`：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLICancelAtomicBoundary/claude`：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLICancelAtomicBoundary/codex`：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude`：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex`：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestDeliveryACKActualCLILateWireTerminal`：delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- `TestFailureNoticeDriverTurnEndToEnd`：failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
- `TestGroupReplyMCP`：group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
- `TestHelperSelfUpdateEndToEnd/install_restart_confirm`：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory`：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason`：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- `TestHelper0232MixedVersionEndToEnd`：helper_update_e2e_test.go:55: explicit immutable release pins required
- `TestEnvelopeReadTimeoutEnvironmentChild`：hub_timeout_contract_test.go:50: subprocess probe only
- `TestSessionHistoryTwentyAgentPublishP99`：session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
- `TestSpecMCPEndToEnd`：spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses

未跑整个tools/run-browser-regressions.py全量；本单运行新增双引擎套件和完整相关PWA/MOBILE-2/composer/layout套件，清单在REPORT.md。两项runner自检rc0；没有将相关套件冒称全量runner。
