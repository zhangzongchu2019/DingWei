# S-R63-HELPER-RELEASE-ORDER 交件

UTC：2026-11-20T01:01:46.638494+00:00

完成：数字目录排序、默认最新且刷新保留选择、行级同版／旧版禁用、核心新作业版本门及可见错误码。基线main `03b248ba2a940ab4137da3ecb035b221c92bf7a0`；产品 `60bd764e8c4b3ab087c5e7ef3db8a6cefcca6de9`；独立测试提交 `6d9a3330`，最终测试锚 `12c3a1b20ceaeb5ff6c82d7accd75b8ba26951b5`。VERSION、数据库迁移、依赖未改。结果为作者门通过待独立复核，不是自验收或部署。

## 实现与范围

- `internal/m8/console_helper_updates.go`：目录四段十进制数值降序，数值相同按SHA升序；9/41不按字典序，重复版本包都保留；接口字段不变。已登记但不可比较的版本排在可比较版本后，同用SHA稳定排序。
- `internal/m8/helper_update.go`：版本段去前导零后比较长度及字典序，避免整数溢出；在线取当前连接自报版本，离线读既有endpoint版本。在原身份／属主校验之后、job创建之前，目标不高于已知当前版本返回固定 `version_not_new`，无新job／offered审计；当前未知沿用旧条件。历史作业不追溯修改；并非在resume时撤销既有作业。
- `internal/m8/console_helper_updates.js`：依Hub有序目录首选最新；原刷新保留已选值逻辑不变；按所选包即时重绘，按钮和勾选均禁用并显示「已是该版本或更新」，无效已选行从批量集合移出；调用前再次筛选。页面源未写版本号字面量。
- 测试沿用已有身份／鉴权夹具与Chromium升级面板脚本，不添加新API／迁移／配置／发布动作。旧升级生命周期五处首连同版夹具改成旧版，升级后目标版重连、失败词表、授权和阶段断言都保留。其他产品改动不顺手并入。

## 需求与测试、五刀

HRO-001：TestHelperReleaseOrderDecimalComparison 与 CatalogNewestAndDuplicatePackages（9/41、3双包、前导零、任意长数值、未知值）；M1改回SHA排序，业务红，编译0、还原绿。

HRO-002：现有 console-helper-update-regression 15格（本地真实Chromium、HTTP全拦截，不代表实际容器升级），含新默认最新、同版／旧版按钮及勾选禁用、切选择即时重算、批量清理、刷新保留选择。M2去禁用、M5去刷新保留均AssertionError红，非脚本加载错误，还原绿。全页重开／过时响应／未知原因隐去等既有格保留。

HRO-003/004：TestHelperReleaseOrderRejectsWithoutJobOrOffer 在线／离线各覆盖旧版、同版、新版，断言拒绝无job与offered审计，HTTP映射可见version_not_new；UnknownKeepsOfflineBehavior覆盖空／无效当前版本。M3删服务端门、M4折叠错误码各编译0、业务断言红、还原绿。5刀每刀只改一个保护，SHA逐字节还原；详见round2/MUTATIONS.json、GATES.json与差异原文。

## 最终冻结测试锚的完整门

所有读数固定 `12c3a1b20ceaeb5ff6c82d7accd75b8ba26951b5`，普通用户dev、独立HOME与真实短TMPDIR、剥继承SH/DINGWEI，Go门串行；锁定Go1.22.2、Python3.12.3、OpenSpec1.16.0，PG严格模式。原始命令、UTC、rc与SHA在GATES.json。复跑者在自己的隔离白名单环境执行其中命令；归档脚本里的env.json仅为私有本机输入，按纪律不交换该文件。

| 门 | rc | 实际读数 | SKIP |
|---|---:|---|---:|
| canonical | 0 | 两profile各1290＋9；inventory97；BUILD_TESTS_OK | 见原始日志 |
| cmd/workpulse PG strict | 0 | 177顶层／285含子PASS，0FAIL | 7 |
| m8 PG strict | 0 | 1005顶层／1693含子PASS，0FAIL，0 interrupted，0 40P01 | 29 |
| 浏览器全量runner | 0 | 56／56 suite，aggregate_rc=0 | 0 suite |
| OpenSpec strict | 0 | 52 passed／0 failed | 0 |


canonical 的两个profile各1290＋9格、inventory97、BUILD_TESTS_OK；隔离PG证据server_version_num=180003。pg-workpulse是整包，包含TestR53WiringPG及DCR关态GET/POST404，不再只跑cmd子集。m8全包按Z-3处理，最终日志的interrupted与40P01行数见后述汇总；无名单外失败才完成。浏览器全量runner receipt逐suite归档，aggregate_rc=0；不是只用面板15格代替全量。OpenSpec strict以原始输出为准。

SKIP逐名与原测试条件在evidence/SKIPS.json，并有全部原始输出；未供旧binary／压力矩阵等不写成已覆盖。本片未测现网真实点击、未更新目录、未向在线席发探针。

## 首轮失败与夹具修正（不拼接通过）

探索轮旧生命周期测试先因新规则拒绝同版而红，随后调整首连夹具。6d9a3330的canonical、cmd/workpulse整包PGstrict已rc0，但新空版本子格的catalog登记报already registered；该失败不在Z-3名单，停止自己的长门，m8为部分失败不是PASS。此前更换fixture SHA未触及根因，未据一次定向绿掩去整包再现。

确定性隔离SQLite探针 TestReviewHROSQLiteHashFilenameAlias 证明：可写OpenSQLite以未转义路径拼接file URI，字面fixture井号one.db与fixture井号two.db落到同一actual fixture。Go1.22.2的TempDir保留井号，空t.Run自动生成井号00，从而跨运行误读遗留库。仅把本片子格显式命名empty／invalid，产品store/sqlite.go与基线零差异；不改store、不放宽门、不以该形态扩Z-3名单。诊断源码及日志Git留档，实际私有DB和env不入件。旧中止记录及日志位于exploratory，与最终round2严格分开。

最终新测试锚重新跑所有5刀与完整门；先前两轮的完成或部分日志都不计作新锚通过。既有SQLite可写路径转义问题已报组长作单列线索，本片不擅自修复。

## 回退与交接

回退本片代码即可恢复旧排序／旧准入，不涉及schema、已登记目录或历史job。完成：本片实现、单独测试、变异、指定完整门与原始证据；阻塞：无已知本片阻断，待组长指定独立复核。N-6下一冻结锚优先。下一步：独立复核；未推main、未部署、不出发布件、不上传制品。
