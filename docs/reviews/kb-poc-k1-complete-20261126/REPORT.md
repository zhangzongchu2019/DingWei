# S-KB-POC K1 续做：T-06～08 实现与自测

K1 沙箱实现已完成，交组长安排独立复核；**不是独立验收 PASS，也不是 K2～K4 或知识库一期上线**。T-09 保留未勾，r67 返工继续优先。无部署、无生产访问、无版本/依赖/既有包变更。

## 坐标与范围

仓库 `wego-ai/dingwei`，分支 `coder56solzzc/kb-poc-k1-20261126`；基线 `bce1e1ee2eba1dfd9a003d5886ebab37a78f1956`，开工核收 `fc567f50e7b7c88298b0fe2338cf1ff9083720cd`。完整门源 `e05deaae6279983864fb644591d354652b1291c2`；本报告/证据提交仅文档，最终 tip 以交件信及远端原行为准。

| 提交 | 内容 |
|---|---|
| 1ca8794f3 | reader、内容/Meta/锚、完整原子代际产品 |
| a9da1f78c | 正式测试、合成/清单/专用PG/撤修工具 |
| 61b8e96a7 | PG准备测试改用既有repo受控池和显式fixture组织/主体，不增仓储门预算 |
| bfc83e229 | 分块构造中限额与分文档有界JSON序列化产品 |
| 0e5d1bae8 | 两项资源保护正式测试及撤修刀 |
| e05deaae6 | 契约、D-K1-01、任务状态与独立复核交接 |

相对基线全部为新增文件；续做只改此前本分支新增的包/文档。`evidence/source-scope.log` 列完整清单。原冻结设计 `2e8f6561` 和已有 datad/Hub/helper/Console/依赖/版本/门基线不改。新产品不接 datad、HTTP、KBProvider 或在线 IPC。PG仅为原 datad 回归搭专用临时实例，不是给 K1 增加数据库后端。

## 实现判据

| 任务 | 具体行为与正式测试 |
|---|---|
| T-06 reader | 0700 `/tmp` 私有沙箱，独立本机 bare 克隆，准备克隆无 alternates/硬链接，reader拒配置include/symlink；可信准备者固定四ref完整commit。命令禁止网络、hooks、checkout/filter；源seal变化即拒，commit/tree/blob逐级校验。路径、普通mode、真实tree entry、大小、可信Meta均先于正文读取。`TestReader*`、四ref矩阵、新tip完整重建测试覆盖；实际清单用相同reader。 |
| T-07 内容与Meta | UTF-8、秘密形状/高熵筛查；强 owner企业及域/type/visibility/active/源commit与时间/至少一锚，不推断owner或public。code/artifact绑定本tree的完整锚；external必须非敏感URL与观察时间且不抓取；deploy失败关闭。MANIFEST仅title/summary/status/commit投影，不跟raw/URL。分块保留UTF-8正文、标题上下文、来源和摘要；拒收只有闭集3字段。`TestContentAndMetadataFailClosed`、`TestChunksAndManifestAreBounded` 等覆盖。 |
| T-08 代际 | 各ref单独完整代，tip/policy变化不混commit；旧代先suspect，完整新文件fsync/rename后原子CURRENT；失败/超限不空覆盖。真实SIGKILL、并发读取观察指针、故障注入、原策略失效、重复构建、满限额均正式测试。仅本地受信检查API，不面向查询用户。 |

D-K1-01已按组长裁定纳入 main/preprod 的 docs/runbooks Markdown，tasks仍仅根runbooks；rulings不能沿用此别名。无其他目录扩权。目录准入策略升 `kb-poc-path-v2`，旧策略代读取标suspect，重建方可active。

默认预算：树20万项、候选1万/ref、文件2MiB、正文128MiB/ref、块2万、块16KiB、标题512B、60s/ref；单轮CLI180s，存储16代/512MiB。分块中即限制数量，JSON按文档写入有界缓冲；超限拒而不截断。满额失败关闭，PoC不自动GC旧代或发布前崩溃留下的不可见孤代，它们计入容量。512MiB是磁盘索引限额，非OS RSS限制；极限负载、真实知识库保留/容量策略未证明。

## 规范环境门

UID1001，剥继承环境、私有HOME/短TMPDIR、lock venv、TZ=UTC、PG strict=1/skip_ok=0。Go官方1.22.2路径/二进制哈希见TOOLCHAIN.txt，无发布构建件。完整门在同源独立detached检出运行，避免helper正式负测临时改版本文件与其它专项门互扰。

| 门 | 读数 |
|---|---|
| 完整 scripts/run-build-tests.sh | rc0，590.676s；claude/codex各1368/1368，inventory=100；Python27、shell2，BUILD_TESTS_OK |
| K1相关Go + race | rc0，44 PASS / 0 FAIL / 0 SKIP（含子用例）；CLI包无Go测试文件，由合成与真实清单实际构建/执行覆盖 |
| datad 整包专用PG | rc0，63 PASS / 0 FAIL / 0 SKIP；另准备测试1 PASS。PostgreSQL18.3，仅随机loopback端口的dingwei_test_kb_k1；三角色实际ACL/assignment/GC用例已跑，不沿用开工12项PG SKIP |
| OpenSpec 1.16.0 strict | rc0，71/0 |
| check_coords | rc0，377 checked / 0 missing |
| 原7刀 + 新15刀 | 各刀rc1，红在登记的业务断言，恢复rc0；不是编译失败或环境红 |
| 目标串不存在 | rc1，真实case循环在替换前明确报错，无空转；辅助自测也rc1 |

PG准备只在显式私有DSN文件指定的loopback专用库中执行原datad SchemaDDL及原授权SQL。repo连接池使用明确的合成fixture身份，不冒充用户权限/租户隔离验证。关闭记录、PG版本、STOPPED=1、pgtool rc0、无残留自有master PID和私有目录删除记录见专用PG证据；私有DSN、密码、PG原始运行目录一律不入Git。

真实kill：`before_generation_rename` PID2764372；`before_pointer_rename` PID2764519；实际Process.Kill/Wait后旧完整代suspect、CURRENT可读、恢复重建绿。日志见k1-final.log。正常运行的子进程入口测试仅是子程序入口，不拿它的空运行PASS冒充崩溃验证。

## 撤修矩阵

原7刀：ref/raw/三件证据/tasks/mode/敏感路径/规范路径，各rc1；保留原全部负测。新15刀逐条真实红句与替换次数见 `evidence/knives-source-final/RESULTS.json`，分别为分块限额、序列化限额、docs/runbooks ref边界、读前路径、读前大小、entry绑定、克隆seal、内容、发布处内容gate、Meta必填、deploy拒、锚绑定、总预算、失败栅栏、CURRENT原子性。变异用Go overlay，不改产品文件；恢复全包rc0。

另有被排除的预跑：tree hash独立校验撤刀仍绿，因为Git本身在ls-tree读取损坏的loose tree时先以hash mismatch拒绝；不把它计入有效刀。正式损坏树测试仍保留为防御验证。第一轮该刀曾因未使用变量而编译红、另一个entry替身曾是不可取OID，均未计业务红；改为真实其它blob后entry刀业务红。初轮完整门因测试直接建库句柄5→7真实红，现经repo池修正且门基线零改；原失败日志入attempts。最终独立源完整门替代所有dirty/中途改源预跑，不混报。

## 真实清单与合成全链路

真实仓库采样固定开工四ref快照（不是“最新主线”）：pins完整坐标见SOURCE-PINS.json；各自tree亦入JSON。独立浅克隆只从本机Git取对象，pack链接数均1、无alternates，结束删除。Git对象包复制会包含被排除对象的压缩字节，**零正文读取**指reader未发任何cat-file blob/未将这些正文解码索引，不是声称磁盘未读任何pack字节。

| ref | tree项 | 准入候选 | 声明字节 | 最大blob字节 |
|---|---:|---:|---:|---:|
| main | 29574 | 872 | 6509318 | 372834 |
| preprod | 1204 | 53 | 1454944 | 372834 |
| rulings | 2368 | 112 | 2172324 | 435108 |
| tasks | 8437 | 1200 | 13784807 | 1124319 |

正文读取0、索引未创建，约0.383s、峰值89240KiB（runtime及Git子进程，克隆/编译另计）。四ref合计23921393B候选，当前样本均在每文件/文件数/正文预算内，但不证明真实资料内容/Meta准入会通过。

真实资料没有获批的SP3 owner/域/type映射，本单不伪造。完整正向演示使用显式合成企业/owner/type/可见性，20题有确定答案与不可变来源锚，四ref分别发布23/23/22/1文档；69次准入正文读取，约0.324s、峰值18140KiB。JSON包含原始来源tree/commit；20题是**候选锚复算20/20，不是搜索召回率**，K2查询/K3中文检索/真实授权映射仍未做。资源值只代表这些样本，不把小fixture测量外推成生产容量。

## 必须保留的边界与交接

- 内容筛查保守但不识别全部语义秘密，真实资料还需可信内容审定；注册Meta表不是认证系统。K2不得把本机LoadCurrent当用户授权接口，也不得沿用旧无授权query/ingest作捷径。
- 发布前失败正常保留旧suspect；CURRENT rename后目录fsync若报错，可能已可见完整新代，应重新读指针对账，绝不删除被CURRENT引用的文件。若连suspect指针都无法写入，操作报错，不能声称磁盘已成功标记。进程SIGKILL并非真实断电测试；内核fsync不受Go context强制抢占。
- 准备器通过独立file协议浅取对象及pack链接数1证明本次无对象硬链接；reader的来源边界依赖可信私有沙箱准备者，不是面向同UID恶意文件系统写手的隔离容器。
- 无服务注册/后台定时器、无真实HOME/在线helper IPC、无生产数据库/对象存储访问。仅本机临时fixture/只读Git与专用测试PG；无制品上传、部署、main推送。
- T-06～08为本次实现和自测；原T-08里的“独立复核”移成T-09，要求保留且未勾，交组长另派。K2～K4与生产接入均需新授权。r67返工一到即暂停。
