# DEF-GUIDE-STAGING-001 候选

范围：基 r70.1 SOURCE b8f440c39ef91dd6362839ec9bcbf96afa8fca80；分支 coder56solzzc/def-guide-staging-20261203。仅修真实驱动测试夹具，产品、协议、迁移、版本位均不改。下一版集成与独立复核另派，未部署。

## 定因

结论是**测试夹具的协议绑定缺陷**，不是已证明的产品缺陷，也不是单纯 2 秒太短。tools/sessionhelper/tests/test_guide_staging.py 的 make_driver_helper 替换 _build_driver 返回真实 Claude 对象，却继承外层 codex profile。driver_adapter.py:35 的 _which 仍为 codex。正常产品工厂 :145 按 which 构造驱动，本次未发现正常构造路径中存在这种错配。

本地低负载直接跑原单例可以通过；写帧调用延迟跨过 _bounded_deliver :718 的 done.wait(0.02) 后，:745 对 Claude 调 local_receipt 失败，暂取无 turn 的 processing 收据；_admit_from_receipt :1037 接着按 codex 分支对 Claude store 调 get_by_envelope，异常被投递外层捕获并释放 guide claim。于是业务断言一直等不到 consumed，最后报 2 秒超时。快返回的 deliver 自带 turn，绕过错误回退分支，解释了负载敏感性。

诊断记录的实际类是 sessionhelper.claudeDriver.ClaudeProtocolDriver / sessionhelper.claudeDriver._DeliveryStore。本单例直接调用 process_inbound_message，诊断中的 lifecycle 行为 null，故 never_sent 那段条件未进入；本次稳定复现定位在有界投递轮询及 admission 回退，不把未执行的分支写作本例根因。先前 OpenCode 缺接口是线索，不能代替本例类型测量；没有给各驱动补伪接口，更没有把查不到接口当作 never_sent 或准许重发。

## 修复与回归

真实 Codex/Claude 夹具各自显式指定 adapter profile；外层双 profile 和全部测试保持不变。首帧 flush 由 terminal_seen 屏障协调，再人为延迟 80ms，跨过既有 20ms 轮询；验证无独立 guide 回合、首次业务带 guide、原 2 秒内消费、第二次业务不再带 guide。没有真实 CLI 或在线实例。

原 2 秒界未变。本次失败即使等待更久也不会恢复，因为错误分支已失败并释放 claim；因此无依据把它改成更大的超时。80ms 是可复算的调度顺序夹具，不宣称是生产延迟上限或性能基准。

修前同条件：codex 3/3 业务红，claude 3/3 绿。修后 codex 连续20/20、claude 连续20/20绿。撤掉 Claude 夹具 profile 绑定，在同条件 codex 下红于 GUIDE_CONSUMED_AFTER_NATIVE_ADMISSION；恢复1/1绿。原始失败、早期不加足够写帧延迟仍绿的探索与诊断日志均保留。

## 整门


|轮|启动—结束 UTC|整门|helper（每 profile）|其余|源码|
|---|---|---|---|---|---|
|1|2026-12-02T17:41:04.884216+00:00—2026-12-02T17:51:30.783684+00:00|rc0|1485/1485，109文件|Python 319/27文件；shell 2；SKIP0|b8f440c39ef9，dirty=True|
|2|2026-12-02T17:51:31.616663+00:00—2026-12-02T18:01:19.261634+00:00|rc0|1485/1485，109文件|Python 319/27文件；shell 2；SKIP0|c73fcac75a8a，dirty=False|
|3|2026-12-02T18:01:19.393923+00:00—2026-12-02T18:11:08.622672+00:00|rc0|1485/1485，109文件|Python 319/27文件；shell 2；SKIP0|c73fcac75a8a，dirty=False|

第一轮在修复工作树、提交前启动，INPUT.diff 与 untracked OpenSpec 哈希原样保留；该轮测试文件字节与 SOURCE c73fcac75a8a6a545b0036425b062dbd4c1499ba 一致，产品文件均未改。第一轮不是干净检出；不能把其基坐标 b8f440c3 写成“原版全绿”。后两轮明确在干净 SOURCE 上运行，前后状态为空。此处只用保留补丁证明第一轮的实际输入，不伪改历史 receipt。详见 FIRST-RUN-SOURCE-PROVENANCE.json。未修改构建 runner、清单或产品守卫；所有门均使用 allowlist 环境、普通 UID1001、隔离 HOME/WP/短 TMPDIR，剥掉继承 SH_/DINGWEI_。官方 Go1.22.2 与锁定 Python，仅必要的既有工具路径；跑门前 df 落文件。

## 证据与交接

修前夹具来自 git show b8f440c3 的原文件，仅加首帧屏障和 80ms 人为延迟；复现脚本会打印生成输入 SHA256。没有改源码后伪称基线红。撤修使用内存中的测试模块替换，不改受测树。每轮错误与业务断言分别记录。

OpenSpec strict 93/0。原始 .log 强制加入 Git，SHA256SUMS 与 VERIFY.py 可在新克隆复算。证据不作为独立复核 PASS；候选交件后由组长派复核。K4 依指令排在本单交件后，只在原知识库隔离分支新增。

## 可复跑

在完整 Git 克隆中检出本候选 tip（测试源码与 SOURCE c73fcac75a8a6a545b0036425b062dbd4c1499ba 一致），使用锁定 Python 与隔离 HOME/TMPDIR、剥掉继承席位环境，在仓库根设置 PYTHONPATH=tools/sessionhelper:tools/sessionhelper/tests 后执行 `python3 docs/reviews/def-guide-staging-20261203/evidence/def-guide-check.py fixed codex 20`。交件后的证据提交不改变测试 SOURCE。mode=baseline 会从不可变 b8f440c3 取原测试并只加入相同的首帧屏障/80ms延迟；mode=mutant 仅撤掉 Claude 绑定。baseline codex 和 mutant codex 的验证器 rc0 表示它确认单元测试业务红，不是把单元测试红换算为绿；各轮单元读数在 MATRIX/ROUND 行。整门则原命令 `sh scripts/run-build-tests.sh`，两 profile 不拆分、不选格。

本地环境记录见 evidence/def-guide-run.py（历史调用器含本机固定工作树路径，不是通用安装脚本）。SHA 校验 `python3 docs/reviews/def-guide-staging-20261203/VERIFY.py`。独立复核尚未给出结论。

补充：git diff --check 对原始 INPUT.diff 的空上下文行报尾空格。该文件是原样证据，不作去空格改写；排除该证据目录后，真实测试／OpenSpec／报告改动的 whitespace 检查为零。此警告不作为测试失败或业务红，也未用它冒充撤修结果。
