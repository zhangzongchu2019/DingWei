# Hub-only 版本边界（已按最小测试例外落实）

本文保留首轮→四文件→第5文件的诊断时间线；当前状态以REPORT.md和末节为准。

授权：㊿-补172，r64c仅A、Hub-only、不升helper；根VERSION/Hub须自报0.2.3.46，tools/sessionhelper相对main零差异。因此helper仍为0.2.3.45。单独改VERSION而保留Go常量会使Hub自报错误；当前未推版本提交已同步根文件与Go常量，未动helper与页面/注释。

额外internal/version整包实际两条红：TestR60ReleasePins与TestHelperVersionMatchesGoVersion；两者原本均假定root/Go/helper三处同号。这是本次Hub-only版本拆分与旧同号测试契约的冲突，非A正文功能故障，但不能隐去，也不能当八包已绿而声称该包绿。

已向组长回报问询b2e936f234c14415a891973eeae0ae74，补充位置9abdfdc2c8c6485185bbaa5b0b8c1e43；建议只在本次授权的root/Go .46与helper .45精确版本对设正式断言，保留锁哈希与同步关系保护，不扩大为允许任意helper版本。未获裁定前不改上述两测试。后续SOURCE_COMMIT以最终确定的版本源码锚为准，首轮构建若锚变则仅留历史，不冒认最终制品。


## 最终裁定及落实

本席通过dw_inbox读取最终裁定dw-dlv_633326a525a81058277d58306fea3505及路径更正dw-dlv_32d4d435a983a5955c1db86b4c502891，信封from均为opus50tc2k#u_zhangzongchu。最终允许恰好两个helper测试（均在tests子目录）与两个internal/version测试；helper其它每个blob须等于434e1518，保留lock、原CLI退出码/输出/无凭据环境读取、清单逐文件负测。

源码6eba0c0bdc54f2be28690131a8e39108a72a8f62已落地：根/Go .46、显式bundledHelperVersion .45、helper不高于Go；注释说明Hub-only可落后、下次带helper发布恢复同号。新增TestHubOnlyHelperProductBlobsUnchanged读取Git基线与当前磁盘hash-object，排除仅授权两测试，检查路径集合与每个blob，dirty一字节同样红。4刀各rc1且红在业务断言，恢复版本整包rc0。

首轮两个profile的3条Python同号红、Go版本包2条红、官方build在canonical门rc1均保留；不能用最终修后结果抹掉首轮。没有环境变量覆盖期望、没有helper产品/lock改动、没有helper新制品。


## 第5个例外与开放项

组长dw-dlv_dbc04d27f1d7728cdab1a18f05b3478b明确允许第5个测试文件 tests/pilot-project-context/local_context_roundtrip.py：根显式.46、真实MCP serverInfo.version显式随版helper .45，其余全部退出码/stderr/工具/Hub schema/投影断言保留。该探针改前PC_REAL_MCP_VERSION_DRIFT、改后实跑rc0，两份原始日志与命令都保留；最终SOURCE_COMMIT=21952da1ea9401c0ff8697dda4a2870953170fe9。source6eba到21952只有此Python探针一件变化，4把版本刀所涉测试/产品字节未变，另做真实MCP错helper版本负测（正向0、错版红、恢复0）。

R64C-O1：r64c树上禁止打helper包，会把.45代码标成.46；下次带helper的发布恢复同号时一并解除。scripts/verify-sessionhelper-source.py、verify-sessionhelper-frozen.py、record-sessionhelper-macos-build.py读根VERSION，本单均不调用、不改，不出helper新件。
