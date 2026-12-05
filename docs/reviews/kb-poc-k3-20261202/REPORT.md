# S-KB-POC-K3 候选交件

仓库 wego-ai/dingwei，原分支 coder56solzzc/kb-poc-k1-20261126 继续追加。基线 `ed4e516b403b2a5c1ba1edbbd0850916e2870a94`；被测 SOURCE `84cb8f192e49354d6e7c244e491b89ba4e741c27`。这是候选与作者门读数，**独立复核另派，不自验收**。只新增隔离演示、固定资料、测试和文档；不接现网 Console、不改 PWA/helper/既有文件，不部署、不改 main、不启动 K4。

## 1 先冻结再测

答案冻结提交 `b6bbf7f813b97eb09dcbd5f7a56328d701789548`（2026-12-02T15:37:53Z）先于首个 K3 查询；当时只有三份 JSON，没有 K3 检索实现。SOURCE 提交于15:43:06Z。输入位于 internal/kbpocdemo/fixtures/corpus.json、pins.json、answers.json；每题固定身份、原问题/原查询与完整 ref、commit、path、chunk。固定输入之后未改题、期望、原问题或 K2 engine。

四 ref 是**合成 Git 资料**，不是现网四 ref 的全文、真实账号或中文质量基准。每轮从同一 JSON 重建真实 Git 对象并逐个校验 commit，绝不把字符串路径当不可变证明。

| ref | 合成 commit |
|---|---|
| `main` | `34219cb54c93a717e89214c58bb7317258351e3e` |
| `preprod` | `f221a61ac1598a0113d0ffbdaff67f9761cd5e2f` |
| `review/opus50tc2k/rulings` | `4abfe9758818038db43ba46f37ccca59911455b8` |
| `tasks/v0.1-B` | `450540046cb18095a67be37e542a36ec8c220daf` |

## 2 二十题读数与失败样本

正例18题：14命中、4漏召回，**Top5=14/18=77.78%**；误报0，另2题正确排除。为避免分母混用：全部20题的命中数14（14/20=70%，两个排除题不算漏召回），分类正确16/20=80%。不把14个字面问题单独作为分母报100%。

本次所有返回命中的完整四元组均与冻结期望相等，见 Go 日志对照断言及 evidence/TWENTY-RESULT.json；该 JSON 按原始 K3_MEASURE 行提取，不把测试函数 PASS 换算成检索成功。

| ID | 身份 | 原样查询 | 结果 | 期望来源（完整 commit/chunk 在冻结 JSON） |
|---|---|---|---|---|
| K3-Q01 | alpha | 蓝鲸发布 | 命中 | main:docs/guide.md |
| K3-Q02 | alpha | 回退只切 | 命中 | main:docs/guide.md |
| K3-Q03 | alpha | 审计失败关闭 | 命中 | main:docs/guide.md |
| K3-Q04 | alpha | 松鼠预发 | 命中 | preprod:docs/design/preview.md |
| K3-Q05 | alpha | 迁移账本 | 命中 | preprod:docs/design/preview.md |
| K3-Q06 | alpha | 隔离沙箱 | 命中 | preprod:docs/design/preview.md |
| K3-Q07 | alpha | 银杏裁定 | 命中 | review/opus50tc2k/rulings:docs/rulings/decision.md |
| K3-Q08 | alpha | 授权发布者 | 命中 | review/opus50tc2k/rulings:docs/rulings/decision.md |
| K3-Q09 | alpha | 十像素 | 命中 | review/opus50tc2k/rulings:docs/rulings/decision.md |
| K3-Q10 | alpha | 雪豹任务 | 命中 | tasks/v0.1-B:runbooks/check.md |
| K3-Q11 | alpha | 原始日志 | 命中 | tasks/v0.1-B:runbooks/check.md |
| K3-Q12 | alpha | 业务断言 | 命中 | tasks/v0.1-B:runbooks/check.md |
| K3-Q13 | alpha | 海鸥报告 | 命中 | main:docs/reviews/demo/REPORT.md |
| K3-Q14 | beta | 私有金丝雀 | 命中 | main:docs/private.md |
| K3-Q15 | alpha | 如何撤回已上线版本？ | 漏召回 | main:docs/guide.md |
| K3-Q16 | alpha | 谁能登记规则新版本？ | 漏召回 | review/opus50tc2k/rulings:docs/rulings/decision.md |
| K3-Q17 | alpha | 图片边长门槛是多少？ | 漏召回 | review/opus50tc2k/rulings:docs/rulings/decision.md |
| K3-Q18 | alpha | 交付证明材料要带什么？ | 漏召回 | tasks/v0.1-B:runbooks/check.md |
| K3-Q19 | alpha | 原始探针 | 正确无命中 | 禁止命中 |
| K3-Q20 | alpha | 私有金丝雀 | 正确无命中 | 禁止命中 |

四个失败样本 K3-Q15～18 的问题是自然语言改写，期望答案确实在固定坐标，但整句并不是正文子串，因此当前 engine 返回0。这是真实漏召回；没有补关键词、改题或宣称语义检索。raw 专有探针没有命中，REPORT 结论有命中（D-11）；私有题 beta 正控有命中、alpha 负控无命中。

## 3 页面、授权与只读边界

新增 internal/kbpocdemo 与 tools/kb-poc/k3-demo；同一 Builder 的四个 K2 Provider 各自先形成授权候选再取 Top5，按原子串 score/稳定坐标全局截五。首次内部初始化加载完整已验证代际，与请求阶段的先授权候选不是一回事；不声称启动阶段从不读私有资料。

可信启动只调用一次 SandboxPolicy.Bind。HTTP 根据随机能力路径取得**已预绑定的测试 context**，不接受 principal/owner 参数映射权限；alpha/beta 是首页可切换的合成身份，不是生产认证。详情引用跨身份被 K2 拒绝。四 ref 的链接显示 `ref@commit:path#chunk`，真实详情逐次核权。

SSR html/template 对问题、片段、详情做上下文转义；有 CSP 但 XSS 刀断言检查 DOM/字面文字，不把 CSP 拦执行冒充已转义。GET/HEAD闭集，HEAD 不检索/写审计；GET 只写必要检索审计元数据，无 ingest、改 Git 或业务写接口。审计私有 JSONL+fsync，任一 writer 错误使整个演示关闭，不返回其它 ref 的部分正文。

所有响应（含拒绝、404）no-store。无 JS、SW、CacheStorage/localStorage/sessionStorage 写入，身份切换真实导航丢弃旧结果，旧引用不跨主体。浏览器专项检查这些存储为空；**没有直接取证浏览器磁盘/操作系统缓存**。查询和合成会话能力在本机 URL/浏览历史可见；不是可直接上线的真实身份产品。

## 4 门与具名 SKIP

全部最终门在普通 UID1001、官方 Go1.22.2、隔离 HOME/WP/短TMPDIR、允许清单环境执行，剥继承 SH/DINGWEI 与生产连接值。每门 START/RUN、df、命令和原始输出均在 evidence/gates/source。

| 门 | 结果 |
|---|---|
| scripts/run-build-tests.sh | rc0；helper两个profile各1368（各100文件），其它Python27文件316项，shell2；2026-12-02T15:43:12.577359+00:00 ～ 2026-12-02T15:53:08.728220+00:00；逐项读数见 evidence/CANONICAL-MARKERS.txt |
| kbpoc + kbpocdemo focused | rc0；顶层47通过+1跳过，子项40通过+0跳过；失败0 |
| kbpocdemo race | rc0，5个顶层和20个题目子项；无race报告 |
| 专用临时PG datad+kbpoc | 126通过/0失败/0跳过；owned postgres残留0，私有DSN/角色目录已清理 |
| Chromium 专项 | 7/7，0跳过，真实 K3 服务器/真实 K1-K2，非mock搜索 |
| WebKit26.6 专项 | 7/7，0跳过，无缺依赖项 |
| 三刀 | 各自仅对应业务断言红；每刀恢复绿 |
| 沙箱入口负例 | nonempty0700、symlink、permission0755 三项均监听前拒，内容未变 |
| OpenSpec1.16.0 all strict | rc0，74通过/0失败 |

唯一 SKIP 是无专用DSN的 focused 运行里 **TestK2AuditDedicatedPostgres**：沿用 K2 的有条件测试，不是 K3 跳过浏览器；随后专用PG门该用例及相关包126项全过。没有其它 SKIP；K4/真实用户/生产行为未在本单运行，不能当作“跳过后通过”。

初轮真实失败原文保留：evidence/early-setup/raw.log 的测试入口不保证 /tmp/0700，后来只改测试显式 mktemp，不弱化生产守卫；development/focused 是该次修正后的预探针，不作为最终 SOURCE 门。OpenSpec 首次因允许清单 PATH 没有 openspec 可执行文件，在工具启动前失败；原 START、空 raw 和 SETUP-FAILURE.json 保留，随后钉1.16.0绝对路径重跑通过。所有业务刀不依赖这些环境失败。

## 5 撤修矩阵

| 刀 | 基线 | 变异 | 唯一红断言 | 恢复 |
|---|---:|---:|---|---:|
| 去片段/详情 HTML 转义 |0|1|K3_XSS_ESCAPE|0|
| 去 no-store |0|1|K3_NO_STORE|0|
| 去只读方法守卫 |0|1|K3_READONLY|0|

Go overlay 临时编译隔离测试二进制，不改 SOURCE 文件；矩阵脚本 tools/kb-poc/test-k3-mutations.py，完整逐轮日志 evidence/mutations。每次真实浏览器启动/退出有 RESULT，owned 服务器退出，临时根清理。不是发版制品，也没有上传二进制。

## 6 复跑与交付核验

入口 tools/kb-poc/README-K3.md，新增专项双引擎登记在 run-k3-browser.py SUITES；本单只新增，因此**不修改旧全量 runner**（对照本次派单优先于仓库登记惯例）。没有重跑不相关的旧全量浏览器套件，也不把专项称作全量 runner。

源码清单与摘要 evidence/SOURCE-FILES.json；原有文件相对 ed4e516b 零修改。SOURCE之后只追加 docs/openspec 与新说明文档，不改受测代码。SHA256SUMS 覆盖全部 evidence 文件，.log 用 git add -f；运行 `python3 docs/reviews/kb-poc-k3-20261202/VERIFY.py` 校验证据、固定输入与Git仅新增范围。

已从远端全新 depth4 克隆核92个证据摘要与10个源码输入，记录在 FRESH-CLONE.json（深度含被测SOURCE及基线；非本地拷贝/共享objects）；正式交件信附最终 tip 与 ls-remote 原行。K2、原有生产代码与旧报告失败历史均未改写。待组长另派独立复核。
