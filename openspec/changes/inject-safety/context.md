# Context
main edb83a8345e4599caf938b65c36b38e453fdd9fd。cli.py inject_text/write_terminal_input/start_tmux/_read_loop；app.py持久FIFO/terminal/session_event；Hub terminal.go/view_input_v2.go；View view_service.py及renderer-canary-sse.html。当前防抖0.8秒、启动block_patterns仅PTY生效，tmux人工草稿串行提交已被qwen09699d6a实证。复用原有View写授权及WS，不修改凭据和权限，不部署。测试临时HOME/WP与独立TMUX_TMPDIR，真CLI只接隔离loopback模型替身或停在模态，不使用生产账号/会话。

返工入口：InjectionCoordinator.view_active/view_version与begin快路径；Hub injection_safety.go的sendInjectionViewState；renderer register active；cli.input_safety_reason共用180ms单调预算。验证tools/verify-inject-safety-latency.py基线edb83a83配对，tools/verify-inject-safety-mutations.py保留旧9刀并新增3刀；真实CLI仍用既有verify-inject-safety-real-cli.py。

最新返工入口docs/reviews/inject-safety-20261201/REWORK.md，最终源码2a3c1650，原始门/80套receipt/配对样本/12刀矩阵见rework-evidence。额外真CLI启动一格证据不足，不计PASS。无部署，原冻结件保持不动。

复核9b834bae追加：injection_safety.py receive撤销未claim快事务、claim首字节CAS；cli.py在bounded探针后claim。test_inject_safety新增迟到通知/探针并发/两种提交顺序/旧提示用例；renderer-inject-safety-regression.js故意不等register完成，经tools/verify-inject-safety-activity-bridge.py驱动真实coordinator验证撤销。bridge仅本机标准输入输出夹具，不是会联网的helper，不新增浏览器suite，复用已登记双引擎套件。
