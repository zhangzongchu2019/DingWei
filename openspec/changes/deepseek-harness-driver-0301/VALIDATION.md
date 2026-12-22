# 验证记录

## 源码与范围

- 基线：175f291a35579f7ebc039f853792050c2c9157c7，sessionHelper 0.3.0.1。
- 驱动运行代码：b7965c063059d364976510a4fca4c278cab25bcf。
- 分支：timer/deepseek-harness-0301-20261222。
- 依赖：Python requirements-runtime.lock；Harness 0.3.0-rc.4；Node 24.22.3。

## 已完成验证

- 17项驱动专项通过：持久会话续接、工具参数/结果、失败与未知、幂等、原生时间、独占、进程组回收、持久inbox、事件积压、无效终态禁止兜底。
- 4项环境入口检查通过；运行环境读取使用env_get/env_snapshot。
- 真实Harness两轮续接通过，第二轮复述第一轮测试token；两个回合均取得原生结束时间。
- 真实Harness第三轮调用DingWei MCP，经shim到隔离Unix IPC并返回固定标记，工具输入和输出JSON均非空。没有向实际队友发测试消息。
- 独立复核确认旧原生时间、无效终态不能推进processed；拒绝证据后持久unknown阻止后续投递。
- DH-001至DH-006六组变异及两组ACK边界变异，原版通过、撤去保护后对应断言失败。
- 本地真实Hub/HTTP/helper/IPC/MCP集成脚本单独运行通过。
- OpenSpec strict通过。

## 构建门

初次完整门在最后Go模块下载阶段失败，默认腾讯镜像解析至不可达地址；此前双profile各1714项均通过。使用官方GOPROXY下载且保持go.sum校验后，最后集成脚本通过。整套脚本以官方GOPROXY重跑后rc=0；独立复核完整门也rc=0（2026-12-22T09:04:36Z）。双profile各1714/1714，最终BUILD_TESTS_OK helper_profiles=2 python=27 shell=2。

命令：

```sh
PATH=/data/ai-dev-data/timer-helper-0301-venv/bin:$PATH \
  PYTHONNOUSERSITE=1 OPENSPEC_TELEMETRY=0 GOPROXY=https://proxy.golang.org \
  scripts/run-build-tests.sh
```

原始证据保存在工作区外的timer-verification-20261222及timer-dsh-*-20261222.log；不包含线上密钥。实际入网仍需业主批准新的配对申请；未恢复的历史调度信息由业主重建。

## 启动状态

目标helper已启动，state=running、restarts=0，等待业主批准新的配对注册。旧源容器保持停止。真实线上收发尚未验收，不把隔离冒烟视为线上验收。
