run-build-tests round1（attempt2 C9）rc1＝环境误选：门脚本 PATH 用系统 python3（/usr/bin/python3），
缺 websockets/pexpect ⇒ helper 四件（test_desktop_endpoint／test_guide_staging／
test_ipc_socket_path_isolation／test_sessionhelper）导入失败，发现计数拒（两 profile 同形）。
本切片未触 helper；非产品回归。先例：DEDUP build-test-only-venv*／r62m-formal-run.sh
以 /opt/dingwei/sessionhelper-venv/bin 前置 PATH＋DW_DESKTOP_INTEGRATION_PYTHON。
round2 照先例重跑，以 round2 为权威。round1 前段（仓储边界／Go 双 profile 等）读数照常列账。
