# PG strict 具名 SKIP

共 37 项（含子用例），不计通过；实际 PG 连接与数据库业务测试已运行。原文见同目录 gates/final/pg-full/raw.log。

| 用例 | 原因 |
|---|---|
| TestR64AArchiveChild | delivery_archive_readonly_test.go:158: standalone CLI subprocess helper |
| TestDCRAdditiveMigrationOldBinaryAndForward | mcpgw_dcr_rollback_test.go:34: requires independently built frozen 4a349ee5 executable via DW_DCR_OLD_BINARY |
| TestNPSessionPG8To9AndR50BinaryCompatibility | np_session_migration_binary_test.go:26: set independently built current and certified R50 binary paths |
| TestR31OldBinarySchemaReadCompatibility | r31_rollback_compat_test.go:23: requires independently built R30 binary via R31_R30_BINARY |
| TestHLCFaultProcessMatrix | shutdown_fault_process_test.go:94: isolated fault/watchdog runner tests/hlc/fault_matrix.py |
| TestHLCBindFailure | shutdown_fault_process_test.go:329: isolated startup failure runner |
| TestHLCLoadMatrix | shutdown_load_test.go:563: isolated actual-process matrix: tests/hlc/process_matrix.py |
| TestHLCS007Full | shutdown_mixed_fault_process_test.go:164: isolated full mixed fault: tests/hlc/s007_full.py |
| TestConsoleTaskLegacyDODMigrationPendingProductionCount | console_task_lineage_test.go:135: K17 covers new writes only; legacy acceptance_json rows containing "DOD" await the production count before any 0049 migration decision |
| TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling | console_task_lineage_test.go:139: future K7: enforce at the start gate using console_spec_task_acceptance, never acceptance_json; creation remains allowed with zero links until that timing is sealed |
| TestFeishuStickyOldHubMigrationRollbackCompatibility | feishu_sticky_compat_test.go:116: R14_OLD_HUB_BINARY not supplied; exact-r48 compatibility fixture is run by the R14 evidence gate |
| TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy | task_dispatch_compat_test.go:196: exact-r48 binary not provided; supplied by the isolated R10 compatibility evidence gate |
| TestR10RestartChildAuthority | task_dispatch_restart_test.go:22: subprocess-only probe, exercised by TestR10SeparateProcessRestartPreservesAuthorityAndUnknownNotice |
| TestChangeEvidenceConsoleBrowser | console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration |
| TestMuxProductHTTP1EightSeats | console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration |
| TestConsolePlatformPayloadDump | console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT) |
| TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel | console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically |
| TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLICancelAtomicBoundary/claude | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLICancelAtomicBoundary/codex | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestDeliveryACKActualCLILateWireTerminal | 实际 CLI/Hub 专项未提供 DW_ACK_V2_E2E_PYTHON；用例原文为 INCONCLUSIVE，不以合成/整包 PG 代替该原生验收。 |
| TestFailureNoticeDriverTurnEndToEnd | failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime |
| TestHelper0232MixedVersionEndToEnd | helper_update_e2e_test.go:55: explicit immutable release pins required |
| TestEnvelopeReadTimeoutEnvironmentChild | hub_timeout_contract_test.go:50: subprocess probe only |
| TestSessionHistoryTwentyAgentPublishP99 | session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate |
