# kb-phase1-impl 上下文

基线 main 1d5941bc（㊿-补249 快进）；DEF-GUIDE-STAGING-001 修复 27efefd5 已并入（merge 94652d322，O-2 guide_staging 预存红解决）。实施计划 docs/design/kb-phase1-impl/PLAN.md 为批次/决策/请示权威；架构权威为冻结设计 openspec/changes/kb-phase1/（2e8f6561，不改写）；范围权威为 K4 清单（b5e31412 docs/reviews/kb-poc-k4-20261202/FORMAL-PHASE1-CHECKLIST.md，本席复核 PASS c2ff6982）。

## 代码位置（main 旧面与复用面）

- 旧面：internal/datad/kb.go（FSGrepProvider 全目录枚举后计分，无文档授权）；internal/datad/server.go:81-82（POST /v1/kb/query、/v1/kb/ingest）；server.go:120-130（void audit，fail-open）。B1 关闭/改造对象。
- 授权复用：internal/specread（AuthorizeRead 模式）；internal/m8/console_openspec_read.go:73/95/104（platformPrincipal＋no-store）。只复用不改行为。
- PoC 基座（b5e31412，B1 并入）：internal/kbpoc/{interfaces,local_git,generation,metadata,policy,provider,audit_datad,sandbox_policy}.go（LocalGitReader/ContentGate/GenerationBuilder 缝）；internal/kbpocdemo（隔离演示，不入生产）；tools/kb-poc/{run-k4-bundle,run-k2-pg,run-k3-browser,test-k*-mutations,k3-browser-regression}。
- O-1 坐标：tools/kb-poc/run-k4-bundle.py:85（--pg-cache 仅专用 pg 段）、:107（私有 HOME）、:138（canonical 段无缓存参数）。

## 环境与门

- Go 官方 1.22.2（/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin，bin/go SHA 0c400948…）；Python 隔离 venv（复核期 /tmp/qwen-defguide-venv，Py3.12.3，实施期重建）。
- openspec 1.16.0 钉版：/home/is3/.npm/_npx/2e6f94dbd680ce26/node_modules/.bin/openspec，OPENSPEC_TELEMETRY=0，Node v22.23.1。
- 门口径：env -i 剥继承 SH_/DINGWEI_、私有 HOME、短 TMPDIR、先 df；Go 整包 HUB_TEST_PG_STRICT=1 普通用户前台；浏览器双引擎；SKIP 逐名写原因；py_compile 用 PYTHONPYCACHEPREFIX 防 __pycache__ 入树。

## 依赖与前置（未关闭前不写成事实）

- C1/C2/C5→prodops、C4→组长/prodops、C6→SP3 owner（只读前置核，经组长转）；Git 可执行件/四 ref 体量/资源→datad 接手席＋prodops；分块已知答案→datad 接手席＋复核人。
- D-10 文件服务非源码收口：独立外部依赖，只引用交付坐标与启用状态。
- 镜像磁盘预算：prodops 核定（资源请求，非新服务）。预发/生产启用：D-5，另获授权；本 change 零新增凭据、零新增外部服务。
- KB-005 helper 两工具：D-7 裁定后另建变更另派（㊿-补163 少升级原则）；外部 mcpgw 不加 KB 工具。

## 边界

不改 helper（本单）、外部 mcpgw、PWA bootstrap、旧 renderer、冻结设计分支、他人分支；不部署。K3 O-2 止于浏览器存储 API 层、O-3 四个自然改写漏召回为沿用边界，一期不宣称补齐。PoC 门读数不折算为生产验收。
