# Context

基线main edb83a8345e4599caf938b65c36b38e453fdd9fd。读取agent-addressing、external-agent-parity、extseat-group-routing及其context，r62-live-consent-targets、external-mcp-target-reply在办规格，再读rulings997c7ea6。现有Hub owner短名前缀只扫同owner在线会话；跨owner精确full可持久送外部PG。现代helper出站目录只精确查alias，aliases只读前2项且单键覆盖不能表示歧义。PG/组授权位于identity与extseat；LIVE-TARGETS是OAuth选目标，不替代运行期组授权。

本变更新增位置、协议和依赖随实现写回；工具链Go1.22.2、Python锁依赖环境、OpenSpec1.16.0。原始诊断、容量/默认规则/其他冻结候选不修改。所有本地Hub/helper测试剥继承SH_/DINGWEI_，显式HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR，只有合成数据、loopback和临时PG，没有现网/真实LLM。

## 最终候选状态（2026-11-30）

SOURCE 75856790，19个产品文件冻结。全部要求的本机门已完成；m8三轮在默认10分钟包级watchdog后，同源只增总时限45m复跑rc0，所有1082个根名各执行三次。报告在 docs/reviews/ext-addr-resolve-20261130/REPORT.md；证据含真实失败、无效刀、五类有效刀及SHA256，全部私有Git交付。EXT-OUT-1按补223定因为缺地址补全，并入本单，未另修Hub缓存。其它冻结分支及部署均未涉及。阻塞无；下一步组长派独立复核，承办不自验收。

普通路由协商阻断返工：产品仅internal/m8/target_resolve.go前置连接协商守卫；新真回归internal/m8/target_optin_compat_test.go。edb基线工作树/tmp/wt-coder-target-optin-baseline-20261130只注入同一测试文件（dirty test-only哈希明确），不改基线产品。接令18:58:29，已告19时限不能完成三整门，继续按实际SOURCE跑门。无部署/环境开关变更。

冻结b086各门时在隔离工作树修订测试：agent_from_rewrite_test.go逐字恢复edb；新增target_optin_enabled_test.go（使用真实session_capabilities协商），三条相关专项绿。没有编辑首轮工作树的源码，不会将首轮门伪称修正测试后的门。
