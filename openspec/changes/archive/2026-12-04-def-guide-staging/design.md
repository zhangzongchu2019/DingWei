# 定因与最小修复

DriverAdapter 按 SH_DRIVER 决定适配协议，而 _build_driver 在真实边界夹具中被替换。Claude 对象在 codex profile 下被当作 Codex：_bounded_deliver 的 20ms 轮询试取 local_receipt，Claude 没有该接口后得到无 turn 的 processing 收据，_admit_from_receipt 接着误取 get_by_envelope，产生 AttributeError。快速返回 deliver 时自带 turn 的收据绕过了错误分支，故低负载可绿。诊断实际类型为 sessionhelper.claudeDriver._DeliveryStore。

修复在夹具构造适配器期间显式选择对应真实驱动；FakeProtocolDriver 的 profile 继承行为保留。首帧 flush 等待测试线程放行 terminal_seen，再延迟 80ms，跨过既有 20ms 轮询，检验 guide 必须在原 2s 期限内被消费且第二个业务帧不重复携带 guide。无真实 CLI、网络或在线 helper。

不增加账本伪接口、不把 AttributeError 视为未发送、不放宽时限或串行化构建双 profile。产品工厂本来按相同的 which 构造驱动；本例错误组合来自测试替换。其他输入渠道若能形成错配应另案处理，本次未证明存在。
