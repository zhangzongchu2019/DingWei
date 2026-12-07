# L05a raw-key 裁定 A 实施检查点

SOURCE `d1b45325ced511132447e5c83dff33cf4fad7e79`，父 `8fa1255613804bd97bb42713c3a48e20d25c837c`；实施分支 `coder56solzzc/lite-helper-impl-20261204`。本片补齐此前T-06等待的raw超时分支，自测交件待独立复核，不自验收。

裁定来源：opus50tc2k→coder56solzzc《L05a raw-key持有超时裁定：A（回你22:05Z）》，对应此前7a19问题。追加 `docs/design/ext-helper-lite/L05-RAW-TIMEOUT-ADDENDUM.md`，冻结33775b52原文未改；L05A-005修订与006～008给出逐项合同。

## 行为

raw默认关闭。显式开启仍须已就绪绑定、首个活动快照、同一原协调器与物理写锁；原CLIAdapter.inject_text/InjectionCoordinator/app/launch未改，未接运行入口、无新HTTP/WS或授权面。

- 单批未写缓冲最多4096字节，首个键建立单调钟2s截止，后到键不续期。独立定时器在原prepare 5s或写者阻塞时仍可逐seq结算；物理提交前再验截止。
- 到期：尚未声明写的键逐原epoch/input_seq为not_applied，原文清除、拒新键；已声明进入写调用而未确认者为unknown。晚成功不覆盖已报unknown；全部不自动重放Enter。
- 原claim的首字节提交边界沿用到raw：一旦声明调用物理写者，就不能承诺零字节，故未知不降格为未应用。实际I/O在condition之外、共享write_lock之内；超时处理不等物理锁。
- 结果预留槽之后才接纳输入；未确认结果保留，不淘汰。槽满receipt_limit是未接纳错误，不占seq、不写。最终结果显式ack；重连保留旧epoch最终结果，旧原文不送新写者。
- 用户显式恢复只接新seq，原not_applied seq仍返回旧结果。unknown阻断恢复，提示先查看终端并新绑定。applied_seq不跨过未应用或未知；逐seq结果单独确认。DOM/raw模式也进入摘要，同seq换模式拒绝。

固定C1结果DTO只接受三种最终状态；held/writing为本地中间态，转换会拒绝，不假冒完成：

| result | View固定文案 | 手动重发入口 |
|---|---|---|
| applied | 已应用。 | 否 |
| not_applied | 未应用，可由你决定重发。 | 是，由用户决定用新seq重发 |
| unknown | 未知，请先查看终端；勿自动重发。 | 否 |

DTO不包含正文/异常原文。本片验证固定DTO与文案；实际View消费这些DTO属于L05b/c，真实C1传输仍等L04/P2f，不把本地映射当已上线UI。

## 同一假单调钟与原5s prepare

使用实际CLIAdapter.inject_text和实际InjectionCoordinator.begin（默认timeout=5），只把协调器单调钟与raw调度器放在同一假钟，物理CLI为假写者：

| 假钟 | 行为与断言 |
|---|---|
| 0 | 原begin已算好5s截止并等待；raw键持有，不写 |
| 1.999 | 尚无最终结果 |
| 2 | raw逐seq未应用、原文清除，原begin仍等待 |
| 4.999 | grant正常完成原投递，仅D与Enter；flush不写过期raw |

另测原投递实际持有物理写锁时，raw接纳不阻塞、到期定时器仍可结算；未过期正常finish后由驱动flush按序写，字节不交错。未来C1驱动在finish或有界轮询调用非阻塞flush；超时定时器只有结算职责，绝不泵写。

## 门与撤修

冻结SOURCE完整canonical原生rc0（2026-12-05T23:59:47Z～12-06T00:11:18Z）：claude/codex各1,581项（1,569＋12），inventory115文件；Python27与shell2均完成。41项内核各profile一次，共82次。SUMMARY逐名核执行数量、profile结果、BUILD_TESTS_OK与原生rc，同时成立才判门通过。冻结SOURCE OpenSpec strict rc0，94/94。

41项内核定向预检rc0；源上2项独立公开探针rc0。隔离字节码缓存后九刀每刀native rc1、命中具名业务AssertionError，恢复内核41＋独立探针2＝43 PASS、rc0：

| 刀 | 具名业务断言 |
|---|---|
| 2s放宽3s | L05_RAW_HARD_2S_EACH_SEQ_RETURNED |
| 超时回调自动重放原键 | L05_RAW_EXPIRED_ENTER_NEVER_REPLAYED |
| 未确认写改未应用 | L05_RAW_STARTED_TIMEOUT_IS_UNKNOWN |
| 晚成功覆盖未知 | L05_RAW_LATE_SUCCESS_CANNOT_REWRITE_UNKNOWN |
| 4KiB放宽8KiB | L05_RAW_MAX_4096_BYTES |
| 允许unknown重新声明 | L05_UNKNOWN_ENTER_NO_REPLAY |
| 声明不核正文摘要 | L05_SEQ_BODY_IMMUTABLE |
| 去独立定时器 | L05_RAW_TIMER_EXPIRES_WITHOUT_POLL |
| DOM/raw同seq串模式 | L05_RAW_MODE_CHANGE_NOT_AUTHORITY |

可移植九刀脚本另行实跑rc0、恢复43项绿，其独立原文也归档。九刀前有公开探针基线；每刀后恢复源码字节，末尾Git status空。放宽上限刀使用无索引前提的独立探针，直接比较逐seq结果闭集，不以IndexError充业务红。

## 原红保留

- 首轮40项rc1：结果查询默认limit32大于测试capacity2错误返回空；修成按capacity截断。
- 次轮41项rc1：背压场景结果槽仍满，却预期旧seq先报stale；补显式ack释放槽的前提，先验证槽满receipt_limit，再验证stale_seq，物理字节断言不放宽。
- 首次43项恢复rc1：同尺寸模式刀导致旧.pyc命中；Git源码字节已恢复。新轮以PYTHONDONTWRITEBYTECODE=1及独立空PYTHONPYCACHEPREFIX重跑九刀/43，全部符合预期。旧记录原样归档，不冒充产品绿。

## NOT_RUN 与边界

本增量仅Python被动内核/测试、规格和设计附注，无Go/SQL/迁移变化。PG strict/Go整包NOT_RUN；相关helper依赖及原协调器/CLI用例由完整双profile门覆盖。实际View浏览器/C1/真实CLI/WAN/首次注入仍NOT_RUN或BLOCKED L04/P2f；未装系统包、未部署、未并main、未改scope/凭据。

MANIFEST/SHA256SUMS覆盖全部归档件及.gz解压原文SHA。只在指定证据tip运行VERIFY --git-head做Git树与SOURCE范围检查；交件前独立新克隆严格核，再按status/远端..HEAD/cwd清理本席scratch。旧8fa局部报告及其原始证据不改写。

远端首个证据tip `b4b44334abadfc5b5fc8c307ac4ab8b81efdfc75` 独立新SSH稀疏克隆：VERIFY118件rc0，严格SHA119项rc0，SOURCE范围零产品差，status空，原文FRESH-FIRST.json。最终文书同步本地状态闭集/已结算淘汰条件及T06完成描述，仅新证据目录和L05a tasks/context/design说明变化；源码/测试未变。最终tip另做独立新克隆严格核后报。
