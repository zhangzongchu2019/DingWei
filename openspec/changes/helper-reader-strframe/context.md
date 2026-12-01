# 上下文

基线 r69 03884457bd78c862f9bb0d32c87cee37f43338bf；执行分支 coder56solzzc/helper-reader-strframe-20261201。
产品：tools/sessionhelper/sessionhelper/claudeDriver.py 的 _read_loop、_handle_frame、_content_blocks。
常驻测试：tools/sessionhelper/tests/test_claude_reader_frames.py；登记 scripts/helper-test-files.txt，deploy/test_build_entrypoints.py 计数同步。
实测：tools/probe-helper-auto-compact.py 与 loopback provider；隔离临时 HOME/cwd/IPC/状态、剥继承 SH_/DINGWEI_，只访问 loopback provider，不读凭据，不碰在线 helper。
依赖：本机 Claude 2.1.215；官方 Go1.22.2；锁定 Python venv；OpenSpec1.16.0。
证据入口 docs/reviews/helper-reader-strframe-20261201/REPORT.md；首次未触发与夹具首轮失败如实保留，不能算作有效撤修。
