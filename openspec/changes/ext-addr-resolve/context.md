# Context

基线main edb83a8345e4599caf938b65c36b38e453fdd9fd。读取agent-addressing、external-agent-parity、extseat-group-routing及其context，r62-live-consent-targets、external-mcp-target-reply在办规格，再读rulings997c7ea6。现有Hub owner短名前缀只扫同owner在线会话；跨owner精确full可持久送外部PG。现代helper出站目录只精确查alias，aliases只读前2项且单键覆盖不能表示歧义。PG/组授权位于identity与extseat；LIVE-TARGETS是OAuth选目标，不替代运行期组授权。

本变更新增位置、协议和依赖随实现写回；工具链Go1.22.2、Python锁依赖环境、OpenSpec1.16.0。原始诊断、容量/默认规则/其他冻结候选不修改。所有本地Hub/helper测试剥继承SH_/DINGWEI_，显式HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR，只有合成数据、loopback和临时PG，没有现网/真实LLM。

## 当前实现与下一步
2026-11-30：identity权威解析、Hub共享路由与协商、helper稳定ID及多候选索引已实现；正在跑真实PG/WS矩阵和五类业务撤修。未触碰现网、其他冻结分支或main。下一步固定SOURCE跑全部门，报告真实失败、SKIP与兼容读数，独立复核另派。
