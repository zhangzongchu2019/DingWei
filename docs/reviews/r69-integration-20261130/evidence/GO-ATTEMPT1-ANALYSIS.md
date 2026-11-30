# Go PG strict 首跑（attempt1）三红分因

集成树首跑 go-intermediate-attempt1：GO_RC=1，16964 事件行。三处失败：

1. internal/m8 TestExternalTargetOldAndNewHelperPG（0.2.3.41／current 两子项）：
   ext_target_fix_test.go:121 EXT_TARGET_HELPER_ROUNDTRIP exit status 1 ModuleNotFoundError: No module named 'websockets'。
   定因：runner env -i 的 PATH 只有 go/usr/bin，python3 落到系统解释器（无 websockets）。属本席 runner 环境缺项，非产品问题。
   修正：PATH 前置 /tmp/qwen-staleack-venv/bin（websockets 15.0.1 实核在位）。
2. cmd/workpulse TestExternalRealMCPHelperHubNativeQueryRoundTrip：
   external_send_roundtrip_test.go:32 DW_DESKTOP_INTEGRATION_PYTHON required。
   定因：runner 未设该变量（r68 环境口径含 explicit synthetic test paths）。属 runner 环境缺项。
   修正：DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-staleack-venv/bin/python3。
3. internal/version TestExternalHelperPathsAndLockRemainBounded：
   helper_0233_test.go:169 out-of-scope helper blob changed tools/sessionhelper/tests/test_ack_outbox.py。
   定因：真实候选范围问题。B 范围 allowlist（helper_0233_test.go）不含 tests/test_ack_outbox.py 与 tests/test_connection_claim_cancellation.py；item4 fc22a00f 改这两件。
   隔离实核（AUDIT-ISOLATION.txt）：fix 分支单跑即红；main 80c6e75d 同测绿。allowlist 在 fix 基线 3ee430cf 与 main 逐字相同 ⇒ 非 r68 演进引入，候选自身携带。
   处置：报组长候裁定（预告信 request_id bb3984e9d48543f3b4424f96ae119922）；裁定前不改该文件。

main 基线首跑 go-main-attempt1 于环境缺陷证实后主动中止（INTERRUPTED.txt），部分日志留档、不作门读数。
两树以修正环境完整重跑：go-intermediate／go-main（attempt2）。首跑原日志全部保留，不抹不改。
