# lite L01 安装、TOFU与固定根实施检查点

状态：**L01代码与本席门已完成，待组长指派独立复核；不自报产品验收PASS。** 父计划b88b31ac已核准，R8插队68cce0cd已交。实施分支`coder56solzzc/lite-helper-impl-20261204`，本片SOURCE `9d1b1e6fd651f06ec1e21de4ec51fc499d7cb2e8`，tree `d44854bf1b7546ba878d88c5868047ae15453f59`；之后仅文档证据。基线r71冻结29657998；main重核仍1d5941bc，未含296，尚未merge旧main，结项快进后按令追加merge。

## 已实现

- 独立安装入口由package_release从干净不可变Git对象渲染：同SOURCE的包验证器、既有canonical/strict_json和lite_install代码连同公开根嵌入，不先执行未验证包内代码。默认TOFU边界在实际入口输出和发布信任Markdown双处明示，附独立公告摘要加固说明；已可信验证器核摘要后执行字节快照，避免核后换文件。
- 使用已安装OpenSSL Ed25519，通过公开RFC8032向量检查能力；不依赖本机偶然存在的cryptography，不改运行依赖锁。缺Python3.9+/工具/算法支持就明确退出，不补装系统包或Python依赖。真实密钥custody未建立；测试只用公开RFC向量固定种子，无真实新凭据。
- 已安装根只读`trust/root.pub`（0444，trust0700），后续候选携B根仍按已固定A根验证。catalog严格JSON拒重复键、canonical签名、期限不超过14天、平台/版本/source/profile核对及外层包SHA；原包manifest/允许清单继续复用。下载无代理/重定向/凭据，同源HTTPS、大小和每资源60s截止，EOF也验截止。
- 私有安装目录、非符号链接文件、独占锁与包快照；额外拒绝lite私有路径，包括可被广义Python允许清单误收的`.ssh/identity.py`。只准备`~/.dingwei-lite/<version>/`及准备收据，**不执行包代码、不启动CLI/服务、不改current**。完整激活/健康回退和跨启动最高sequence/双钟策略仍由L07实现，收据中的sequence不等于已经完成防重放闭环。

代码清单见evidence/SOURCE.json；主要入口tools/sessionhelper/install-lite.sh、sessionhelper/lite_install.py、package_release.py；文档docs/lite/INSTALL.md与RELEASE-TRUST.md。配套更新deploy/test_build_entrypoints.py库存精确钉值109→111，并要求两套L01文件存在，逐项缺文件/缺清单项/重复项负测原样保留。没有Go、SQL、浏览器脚本/HTML、app/config/shim/运行身份通道、VERSION改动；L02～L08均未开写。

## 实际门

| 门 | SOURCE/结果 |
| --- | --- |
| 完整bash scripts/run-build-tests.sh | `9d1b1e6fd651f06ec1e21de4ec51fc499d7cb2e8`，rc0，2026-12-04T12:44:57.290228+00:00 至 2026-12-04T12:56:36.058223+00:00；claude/codex各1521/1521，库存111；后续27 Python＋2 shell完整，含原有本地Hub/PG联通夹具，不冒充新功能PG整包 |
| 实际SOURCE离线导出 | 同SOURCE，81个payload文件（tar含manifest共82项），摘要/manifest/私有路径rc0；公开RFC测试根渲染入口独立help及隔离HOME准备均rc0，current不存在；仅本地测试签名，未执行包代码或上传制品 |
| 最终正常定向 | 同SOURCE，24项rc0，覆盖真实OpenSSL/归档/私有HOME/独立渲染入口及六刀恢复；无包内marker执行、无current |
| 原有安装/升级定向组合 | 早期focused-fixed rc0，69项；之后加截止用例并在冻结SOURCE完整门包含，不将此早期69项冒称最终SOURCE专项读数 |
| OpenSpec strict | 最终rc0，93/0；完整原文见strict-final.RUN/log |
| 范围/校验 | MUTATION-SCOPE对6刀7个锚点逐字比对，只有具名改动；MANIFEST原文/压缩SHA与SHA256SUMS可独立复算 |

首轮完整canonical在e0ace9a1上rc1：双profile各1521已过，随后deploy/test_build_entrypoints.py旧109精确计数与实际111不符。这是本片新增库存漏同步的测试配套遗漏，不豁免为环境或既有红；已追加修复为111并显式要求L01两文件，SOURCE改为9d1b1e6f后重新完整跑门。原canonical-first日志及RUN保留。

另首轮focused-first rc1是一处测试误判：渲染器内嵌的源码字面量含模板字符串，被过宽NotIn断言误当成仍执行模板。已限定为实际独立模板分支，独立渲染入口的执行测试及最终24项通过。原rc1与完整输出保留，未改写成绿。canonical的具名跳过原行如有列于SKIPPED.json；不隐藏SKIP。

## 撤修刀（同冻结SOURCE）

| 撤销保护 | 实际rc/具名业务断言 |
| --- | --- |
| 外层包SHA门；只改gzip头、内层manifest仍自洽 | rc1，L01_BAD_PACKAGE_MUST_NOT_EXECUTE |
| 已装根改读后续入口提供的根 | rc1，L01_PINNED_ROOT_MUST_NOT_CHANGE |
| 删入口TOFU两处实际输出（shell＋Python，非仅删一个冗余文案） | rc1，L01_BOTH_ENTRIES_MUST_DISCLOSE_TOFU |
| 删加固摘要先验 | rc1，L01_HARDENED_BAD_DIGEST_EXECUTIONS_ZERO |
| 删私有安装目录检查，根为链接 | rc1，L01_UNSAFE_ROOT_MUST_NOT_WRITE |
| 删lite私有路径保护，使允许清单可能收`.ssh/identity.py` | rc1，L01_PRIVATE_PATHS_MUST_NOT_ENTER_PACKAGE |

六刀仅在本席临时副本改动，均FAILED(failures=1)且包含上述业务名，无启动/语法错误充数。恢复原SOURCE后24项rc0。所有命令、UTC、精确锚点与原始日志在mutant-source2-*.RUN/log及mutation-final-results.json；对应静态逐字证明在MUTATION-SCOPE.json。

## NOT_RUN与交接

- Mac原生安装/launchd、Windows原生（v1不支持）；真实发布签名custody、公网目录/真实分发、已上线发布页、真实用户安装均NOT_RUN。Markdown信任页是发布原件，不冒充已部署页面。
- L02 OAuth/唯一持令牌、真实飞书/新凭据；L03会话/迁移；L04 P2f授权接口；L05终端/View；L07服务/current激活、健康回退、最高sequence/双钟/根轮换，均NOT_RUN。0126未占号、无SQL开写。接口缺口、新凭据/服务/系统包仍先停报。
- 无浏览器页面/脚本或Hub/SQL变更，本片浏览器双引擎/全runner、Go整包/race/专项PG不适用而NOT_RUN；本片双profile完整canonical已跑。后续触及对应面按切片门执行。

推送后核ls-remote，复核方由组长另派。源码/撤修只经Git，未上传测试包、私钥、env或真实状态。门前df见df-before-canonical；本件/data scratch在交件核远端后删除，保留实施工作树，不清共享缓存或证据。本报告是安装准备检查点，不是上线授权。

## 门后本席临时件清理

首次检查点推送且ls-remote核对 `35f2bdce8bcb58a6df3747e2d028fbe016c28d34` 后，仅删除本件scratch `646406265` bytes→0；无进程cwd或残留测试Git仓。实施工作树、证据、共享cache/venv/工具链及他席件均保留。前后df原文与清单见evidence/CLEANUP.json。本片仍待独立复核，不作产品自验收。
