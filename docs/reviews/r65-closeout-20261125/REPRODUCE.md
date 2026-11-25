# 复核方法

当前分支以5439ddb112c65e38668d389c7df8f00d6193797f为父系，不改产品、测试、版本、迁移或发布制品；只改docs/OpenSpec。

1. 独立fetch两个交付ref与报告引用完整SHA，核非docs/openspec差异0。
2. 当前目录SHA256SUMS全核；运行VERIFY.py离线核任务集合与门原文。
3. 以OpenSpec1.16.0/Node22+且OPENSPEC_TELEMETRY=0运行 openspec validate --all --strict --no-interactive。
4. 原checker不改，runpy将其TABLE变量明确设为本目录TABLE.md；另跑全局原checker；两者必须missing0。
5. UID1001，白名单env（无继承SH_/DINGWEI_/凭据）、隔离HOME、lock venv、短TMPDIR=/tmp、TZ=UTC、GOMAXPROCS=2、PG strict1/skip_ok0。完整canonical命令 bash scripts/run-build-tests.sh；九Go整包 go test -json -count=1 -p=1 -timeout=90m ./cmd/workpulse ./internal/changeflow ./internal/coordinatereview ./internal/specconfirm ./internal/specread ./internal/taskdispatch ./internal/store ./internal/m8 ./internal/version。
6. CHANGES.json逐项列明不归档原因；TASK-AUDIT.json保存202条原任务全文/原行/状态/原hash/证据层次。没有全部已勾项，不调用archive、不改主spec Purpose/context。本次不跑第4～7步，不推main。

规范env与逐门命令/UTC/rc在evidence/*.json。完整原始门log压缩保留，不以摘要代替原文。门只在临时隔离库/PG test schema跑；无新现网探测、无真实飞书、无helper升级。
