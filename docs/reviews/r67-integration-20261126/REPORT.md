# S-R67-INTEGRATION 交件

本版只集成 View 空闲流修复，未部署、未推 main、未上传制品、未升级席位。macOS Safari 26.5.2 现场根因/修后效果仍待授权窗口，不以本机 WebKit 26.6 代验。

## 源码与合并

- 基 `bce1e1ee2eba1dfd9a003d5886ebab37a78f1956`；冻结输入 `a571e5c9df1ad4c1e71ff1fd9e23444fdbbcf99c`。
- no-ff merge `0eb8954859f2d6302842cb280715d2124de8c92c`，两父依次为上述 base/input，ort 无冲突。未并 FED/KB 或其他候选。
- 独立版本提交暨 **SOURCE_COMMIT `147a1cfcde249bba2208d41a3f565f0ab95621ae`**，tree `b3170ed68ddc3e60f1f0f8933f7fcbc02f220abc`。root/Go/helper 三者 0.2.3.49；八个文件只改版本真值与既有测试钉值/lastReleased，退出码、CLI、lock保护、历史锚审计均保留。页面源码未写版本号。
- 占号前记录2077个远端ref名；扫描885个可取头，近期/发布相关117引用（116唯一头）全取，未发现0.2.3.49；其余1161历史未取树不声称已逐树核过。见VERSION-OCCUPANCY.json。
- 三件运行源码与原测试源6885d03f、输入a571逐blob一致。6885之后四个测试提交仅改runner与idle脚本（MERGE-SCOPE.json列完整哈希），本次交集成复核方补审，未冒称它们已由qwen独立核过。

## 运行件与顺序（必须进发布计划）

RUNTIME-FILES.json列SHA/字节数。Hub变更为internal/m8/terminal.go（编入workpulse）；View需同时替换 **view_service.py与renderer-canary-sse.html，并重启View进程**，不是r66的仅页面替换。VERSION为部署健康版本元数据；服务用户/文件owner/mode与凭据配置沿用已批runbook，实际现场核另属ops。

**正向：View先于Hub，或同一受控窗口。回退：先回Hub再回View，或同窗。** 在进入下一步前确认实际活动进程已加载目标源码，不能以文件落盘代替进程生效。同窗也不能仅指时间相近：必须确保活动旧View不再消费新Hub的流，匹配两端生效后再开放。

qwen O-1（active mux成本投影路径）已通过离线四组合实测复核：使用Git的旧/新 `_serve_events`真实方法体、真实私有SQLite CostProjection，上游HTTP边界为固定帧夹具：

| Hub / View | 读数 |
|---|---|
| 旧 / 旧 | 注释ping与有序业务帧透传，不关流 |
| 旧 / 新 | 注释ping与有序业务帧透传，不关流，可先更View |
| 新 / 旧 | 具名heartbeat无业务id，旧成本投影拒绝，关流且后续业务不转发 |
| 新 / 新 | 控制帧不进成本投影，有序业务仍经真实投影，透传不关流 |

原文ROLLING-ORDER.json与probe/rolling-order.py。Hub每30秒产生具名心跳由实际Go正式用例另核；此四组合不是现网切换或等待30秒实录。旧Hub＋新renderer混合窗口内，旧注释不会唤起JS，90秒后可能主动重连，after游标保留；不要长时间停留在混合态。先换Hub会在首个heartbeat（至多30秒）触发旧View关流，故禁止该顺序；回退先旧Hub可先停止该不兼容帧。

## 门、SKIP与环境

以GATES.json及各原始日志为准。规范白名单环境，UID1001、隔离HOME、lock venv、短TMPDIR、TZ=UTC、HUB_TEST_PG_STRICT=1/skip_ok=0。正式build.sh中原样运行完整run-build-tests，没有跳helper门。浏览器不选格，包含H1/H2、Chromium/WebKit四条idle腿，natural-idle真实180秒、half-open真实90秒，不用quick代替墙钟。

Go具体PASS/FAIL/SKIP逐名在GO-COUNTS.json和SKIPS.json；Go首轮rc0但门前快照dirty=true、具体瞬时路径未留存，因此不用作最终洁净证明；保留原文并在canonical结束后完整重跑。View单元首轮同样dirty=true，最终已从干净源重跑。浏览器原有T-166等已知备注如实单列。flood的业务判据通过不等于所有观察值达标：本轮agents轮询最大间隔6295ms/5575ms、longtask最大3168ms/3258ms，仍按原套件READING非阻断口径记录，原文见evidence/FLOOD-READINGS.txt。未执行macOS现场Safari实测、真实nginx断点确认、生产切换/回退；均无授权，不写成通过。

迁移：相对r66 main全部123个SQL文件路径/blob相同，0新增；这是Git全量静态核验，不冒称执行了现网SQL或数据库回滚，相关Go包PG strict另有实跑。

磁盘：初次完整检出因空间不足失败并由Git清理；第二次仅不物化144个历史>1MiB非源码日志/图片，全部源码/当前测试/第三方源码完整，Git对象未删。随后移除本席已交M2的干净可重建源检出，保留Git对象、报告、日志、测试DB，释放约1GB；未动他席工作区或线上文件。SPARSE-CHECKOUT.json列准确路径。浏览器首轮误用旧WebKit非TLS环境，本席SIGINT停止自己的独立进程组、逐PID确认无残留，改候选件已验证的私有TLS模块/包装器后从头跑全量，首轮不计通过。helper打包首轮缺本地输出目录而rc1，创建私有目录后原命令rc0；两次日志均保留，不算产品缺陷。

## 官方构建与本地包

TOOLCHAIN.txt先写官方go1.22.2的readlink、SHA与SOURCE。只走 `SOURCE_COMMIT=<上述源码锚> ./build.sh`；不用Ubuntu/Debian补丁Go作为发版预期。构建出的workpulse version仅运行安全元数据子命令，原文见BINARY-VERSION.txt。

四件二进制与helper-source包的SHA和字节数在ARTIFACTS.json；helper包经package_release.verify校验来源/清单/排除规则，只存在本席私有临时目录，不上传、不安装。View两运行文件SHA在RUNTIME-FILES.json。

## 后续

独立复核须补审上述四个HTTP2测试提交及实际集成门；View/Hub切回顺序属强制前置。Mac现场观察仍未完成，view-idle-stream T-04保持未勾；不归档、不以集成门代替业务验收。

## 最终实测读数

- 官方build.sh rc0，592.610秒；内含完整canonical，两profile各1368/1368、inventory100，Python27文件与shell2全部执行。
- 三包整包PG strict rc0：2183 PASS/0 FAIL/37 SKIP（含子测试；逐包/顶层数见evidence/GO-COUNTS.json）。
  - github.com/zhangzongchu2019/dingwei/cmd/workpulse: 326 PASS/0 FAIL/8 SKIP，顶层PASS 199。
  - github.com/zhangzongchu2019/dingwei/internal/m8: 1850 PASS/0 FAIL/29 SKIP，顶层PASS 1068。
  - github.com/zhangzongchu2019/dingwei/internal/version: 7 PASS/0 FAIL/0 SKIP，顶层PASS 7。
- View全量单元 161 例rc0；全量浏览器 74/74、aggregate_rc0；四idle腿各11/0，quick=false；实际闲置与恢复时长见evidence/IDLE-WALL-READINGS.json。
- 源码OpenSpec strict 70/0；check_coords 377核到/0缺。迁移新增0。交接文字的strict/坐标另复核并保留docs检查日志。
- 六把版本/锁负测均业务rc1、恢复rc0；四种切回组合按预期，无把不兼容格冒充正向绿。

| 本地构建件 | SHA256 |
|---|---|
| workpulse | 5f6ad357ab0642eefb1c30f8cdb9c7a1b59ddaa79122f3b9dde18c7fabcbe393 |
| fcs | b869988f60b26f2784b8a3b4126a7b90ee6c21290e94453f7d4180aa96d14089 |
| file-service | 4b03716ea29db6dff68584b7d8414cac3c7db1815c5962ebcde30b8d0a9e6deb |
| nodeagent | 569ce5baa72d30cfa99baf7dc3fb1532d8272926e7e5268710b20fd741d6e390 |
| helper-source | f5d0656f949c68e40c9dbfd685105a062ac2edd782434b7bfed1d4a8b47e5fd1 |

除根目录四份机器文件外，原始读数均在evidence/；大日志以确定性gzip保存，未删红轮或环境中断记录。SOURCE固定上述版本提交，最终交件tip只多docs/openspec交接，不用于重新注入构建。

交接文字复核：strict 70/0、check_coords 377核到/0缺。此两次dirty=true仅为本报告与上述两件OpenSpec交接，未与运行源码门混用，路径见evidence/DOCS-VALIDATION.json。
