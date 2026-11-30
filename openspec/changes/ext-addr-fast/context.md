# Context

读取agent-addressing、external-agent-parity基线及external-mcp-target-reply在办件，基线main edb83a8345e4599caf938b65c36b38e453fdd9fd。Hub outbound_receipt.go目录只给agent_id/full_name/aliases，没有显示名；从外部公开全名派生short/AG是本单明确授权。旧helper Queue.submit精确查outbound_target，update_peer只用aliases前两项且单键覆盖；本单不改它。新增代码在tools/sessionhelper/sessionhelper/external_target_fast.py，接线outbound_recovery.py、outbound_queue.py，测试test_external_target_fast.py。Go/Hub/VERSION均不动。

测试用隔离HOME、短TMPDIR和显式WP地址/DB路径，剥继承SH_/DINGWEI_，只有合成目录/本机IPC/私有临时SQLite，不碰现网、不运行真实LLM。工具链锁定Python3.12.3环境，OpenSpec1.16.0。原完整版f2ed4478冻结，当前只交快速切片，19:30Z前候选，18:30Z若卡点先报。

固定SOURCE 3aaea08e 完整构建门rc0、两个profile各1381；strict74/0，撤修11次业务红。报告和原始证据见docs/reviews/ext-addr-fast-20261130。显示名当前Hub缺字段的限制、可选独立字段分支、版本槽位待发布负责人确认、升级包白名单均已写入报告。最终仅证据/状态提交，产品字节不变。
