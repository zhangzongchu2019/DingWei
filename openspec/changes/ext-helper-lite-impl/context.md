# S-LITE-HELPER-IMPL 上下文

派单来源为2026-12-04 opus50tc2k.zzc 的S-LITE-HELPER-IMPL，回执631c6b80ff4f。首先4小时内只交切片计划；复核方由组长另派，不自行验收。

输入顺序：现有extseat-dedup、extseat-lifetime、helper-inject-safety主规格context/spec；agent-http-mcp-gateway与default-rules-dist在办变更；冻结设计45be96c5/定稿33775b52；本席设计复核bb967d5f；本次派单的㊿-补246/248④覆盖旧文pending默认值。完整坐标见docs/implementation/ext-helper-lite/INPUTS.json。

代码基线29657998，起始origin/main为1d5941bc，尚未含r71；main结项快进后追加merge。本分支coder56solzzc/lite-helper-impl-20261204；本席单执行者coder56solzzc，提交身份按工作区现行规则逐命令指定。

baseline复用位置、拟新增文件、门和预算见docs/implementation/ext-helper-lite/SLICING-PLAN.md。Gateway generic REST当前只POST四工具；默认规则Provider/MCP辅助工具已有，GET辅助REST待接线；外部Console独立会话与C1终端待实现。Delivery不出S，按D去重，行generation自然重领不抬；received不回退。P2f未核接口列外部依赖，不另造字段或借新AG授权。

环境：普通dev、既有Go1.22.2/Node22/锁定Python工具，凭据/env不入Git；大门临时目录和Go缓存为本席/data专用，短UDS临时目录沿既有canonical脚本。系统包安装、真实密钥/账号/外部服务先停报；本次只文档，无SQL/版本/产品或部署。

2026-12-04 L01开工追加：计划b88b31ac核准、R8复核68cce0cd已交；本片实现细节与OpenSSL前置门见ext-helper-lite-l01。此前“只文档”是首交阶段；当前允许L01产品文件，不涉及SQL/版本/部署。锁实际含websockets/pexpect/ptyprocess/certifi，无Ed25519库；不加隐式cryptography依赖。main仍1d，尚待r71结项快进。
