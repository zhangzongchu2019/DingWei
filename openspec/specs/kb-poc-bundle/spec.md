# kb-poc-bundle Specification

## Purpose
本能力约束知识库 PoC 的 K4 单命令整包：新空／已有／恢复三路复算持久化沙箱与固定输入、身份重测与失败关闭、保留保护矩阵与清理证据。由 kb-poc-k4 变更归档形成；正式一期接线清单为其派生输入，真实部署与容量验收归 KB 一期 B6。

## Requirements

### Requirement: 演示整包必须复算持久化沙箱与固定输入
隔离整包 MUST 保留原20题、四ref固定commit及身份策略；新空沙箱、已有索引重开及可信恢复后的坐标和分类 MUST 一致，不得更改输入掩盖漏召回。

#### Scenario: 已有沙箱重跑
- **GIVEN** 新空沙箱已完成合成四ref索引与20题测量
- **WHEN** 关闭后用新Provider重开该索引
- **THEN** 20题坐标/命中/漏召回/误报及身份矩阵一致，原索引与Git源不变

#### Scenario: 失败不得静默回退
- **WHEN** CURRENT损坏或发布提交点失败
- **THEN** 损坏索引拒绝，失败旧代标suspect且不服务；同一可信源重建或恢复已核合成快照后结果恢复一致

### Requirement: 整包必须保留保护矩阵与清理证据
整包 MUST 复跑ref/raw/Meta/deploy/先过滤/统一拒绝六类刀及K1～K3增补刀，精确锚移除后业务红、恢复绿；MUST 保留双引擎、完整canonical、相关Go/PG与清理读数。

#### Scenario: 实际演示进程在失败后收尾
- **GIVEN** 真实原K3演示只监听loopback且已回报就绪
- **WHEN** 正常结束或就绪后注入控制器失败
- **THEN** 仅停止本次持有的进程，确认已退出，删除本次自有sandbox，不影响已有源码及其它实例

#### Scenario: 正式一期仍需另行接线与复核
- **WHEN** 交付隔离PoC整包
- **THEN** 列出FSGrep关闭或改造、真实四ref、真实授权映射、正式Console与部署配置及各自工作量，不把PoC自测称作上线授权或独立PASS
