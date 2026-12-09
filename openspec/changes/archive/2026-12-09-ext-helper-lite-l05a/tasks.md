# L05a 任务

- [x] T-01 固定冻结设计和父检查点，区分独立内核与未完成C1/raw超时。 【r73结项证据：docs/reviews/lite-l05a-whole-20261207/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-02 有界摘要账本、同seq一次声明、unknown/epoch/连续确认。 【r73结项证据：docs/reviews/lite-l05a-whole-20261207/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-03 绑定实际共享锁/协调器，原投递路径并发/模态/迟到active负例。 【r73结项证据：docs/reviews/lite-l05a-whole-20261207/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-04 本地控制去重/事件适配，raw默认关（裁定A扩展见T-06）。 【r73结项证据：docs/reviews/lite-l05a-whole-20261207/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-05 双profile、具名撤修/恢复、canonical/strict与证据交审。 【r73结项证据：docs/reviews/lite-l05a-whole-20261207/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-06 按裁定A实现4096字节/2s硬截止、逐seq三结果/C1固定文案、原5s交错与撤修，新SOURCE全门读数见末尾交接记录。 【r73结项证据：docs/reviews/lite-l05a-whole-20261207/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## 交接记录

2026-12-05 coder56solzzc，父1f0f9be3：L05独立计划获组长核准，路由检查点已交且不随r72、r73起；本片开始被动内核。完成：需求先行与边界记录；阻塞：raw超时问题7a19未答，真实C1/CLI/首次注入仍等L04/P2f；下一步：本地库与假CLI的共享锁/原协调器实测，不接生产运行。

2026-12-05 coder56solzzc：完成被动内核与23项定向用例（含原CLIAdapter.inject_text）；首轮因PYTHONPATH缺失未启动业务测试rc1原样保留，补齐路径rc0。T-05撤修与双profile门待跑；T-06 raw裁定未到，整片不判完成。

2026-12-05 coder56solzzc：审查补充原协调器被外部connect轮换epoch的负例，修前具名断言红；connected增加原epoch一致性检查，配零字节负例。原SOURCE门保留，不替代新SOURCE重跑。raw裁定仍未到。

2026-12-05 coder56solzzc：初轮canonical原生rc1，红在deploy入口合同固定114文件而新inventory为115；同步合同至115，不改漏件负例算法。同旧计数版本的第二轮停止并保留中止原文，后续新SOURCE完整重跑。

2026-12-05 coder56solzzc，SOURCE366910b3e16e3b881b8ed8c0a8171f2dc2d447df：局部检查点完成25项×双profile、七刀具名红/恢复绿、canonical原生rc0（两profile各1565）、strict94/0；旧计数门rc1和中间停止rc143原样保留。证据docs/reviews/lite-l05a-passive-kernel-20261205，待独立复核。T-06未完成，整片L05a仍待raw裁定7a19；完整C1/真实CLI/WAN/首次注入继续BLOCKED。下一步：证据全新克隆严格核后只清本件scratch，继续独立L05b，不新增部署/系统包授权。

2026-12-06 coder56solzzc：收到raw裁定A，问题7a19解除；需求006～008及追加设计附注先行。边界保持被动库，无C1/真实CLI接线；开始实现/新门，原8fa局部证据原样保留。

2026-12-06 coder56solzzc：raw-A被动实现与41项定向预检rc0；保留两轮原红（小容量结果查询32默认limit大于capacity返回空，修正；随后背压测试补先确认结果槽再判stale_seq的前提，物理字节断言不放宽）。17项build入口合同预检rc0、strict94/0；下一步冻结新SOURCE，全双profile门和具名撤修。

2026-12-06 coder56solzzc，SOURCEd1b45325ced511132447e5c83dff33cf4fad7e79：完成裁定A的独立raw内核，canonical原生rc0/两profile各1581、41项各跑一次、strict94/0；九刀具名业务红、恢复43绿、可移植复跑0。原预检红与字节码干扰红完整保留，缓存隔离后核Git源码同字节。证据docs/reviews/lite-l05a-raw-timeout-a-20261206；T06实施门完成，待别席复核；实际C1/View接线、CLI/WAN/首次注入仍BLOCKED，继续L05b独立框架。

2026-12-07 coder56solzzc，门SOURCEe10a7dbbfb1ff52b021a06af5cf18084efa4c742（已核raw-A六个核心/绑定文件与d1b45325逐字节同）：完成T01～T06整片覆盖梳理（8需求/15场景/41现有测试）与统一交审，详见docs/reviews/lite-l05a-whole-20261207。原18:50Z交件逾期与补报20:30Z原样记录；本轮完整run-build-tests原生rc0/双profile各1581，定向各46绿，19次撤修具名红/恢复46绿，OpenSpec strict95/0；未改写旧红。阻塞：真实C1/CLI/WAN/首次注入仍等L04/P2f，非本片交付。下一步：交k31独立整片复核，随后REVIEW-VERSION-030；不得将作者自测判为独立PASS。

## r73 结项清账（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa（产品 SOURCE 091a9cc682f9a1da3856c4cde427aae5b55cf795），上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。现网正式 PASS：ruling ㊿-补273 @ 3133a7fc24893b3294178917d88e37d2865ebc83（双件 READY 2026-12-09T20:42:59Z，0.3.0.0）。完成：逐条核对全部任务已勾，补齐可 git cat-file 读取的证据坐标；L05a 整片随 r73 发布（件3 764fd05b，SOURCE e10a7dbb），k31 产品／安全独立复核 PASS 33e3f117；真实 C1/CLI/WAN/首次注入仍 BLOCKED（属 L04/P2f，非本片），伞变更 ext-helper-lite-impl 保持开放。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
