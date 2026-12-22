# Context

源码位于 tools/sessionhelper/sessionhelper/deepseekDriver.py、deepseek_profile.py 和 driver_adapter.py。依赖沿用 requirements-runtime.lock；Harness 钉 @deepseek-ai/dsh@0.3.0-rc.4，Node 24.22.3。

实例路径通过 SH_STATE_DIR、SH_CLI_CWD、DSH_HOME 指定。凭据仅存目标席位私有 DSH_HOME/.env，Git 中不含值。运行要求 Linux，配置 SH_MODE=driver、SH_DRIVER=deepseek-harness、SH_CLI=deepseek-harness，SH_CLI_CMD 为 dsh 可执行路径，SH_MODEL=deepseek-flash。

复核依据：helper-delivery-evidence、helper-ipc-endpoint、helper-control-commands。原生事件时间用于实时回执；缺少完整关联的历史 unknown 不推进 ACK。
