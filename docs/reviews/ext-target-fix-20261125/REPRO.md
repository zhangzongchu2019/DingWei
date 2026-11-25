# 复跑

工蜂fetch本分支后按SOURCE.json核精确base/source/tree。只在自己的隔离worktree运行，UID1001；不要起现网helper或读现网配置。Git历史必须含冻结r61 4a349ee59a1d8d7b8b9c562c462bded2f8b0f192（它是本分支祖先）。

ENV-TEMPLATE.json只列受控门的白名单/本机路径，无凭据。复核机须用自己的HOME、短TMPDIR、官方go1.22.2与lock venv路径，设置TZ=UTC、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0；不继承SH_*/DINGWEI_*。先按requirements-runtime.lock准备venv。WebKit按现有回归套件接口PW_WEBKIT_EXECUTABLE接真26.6，缺环境报rc3，不能写成业务PASS。

主要命令（原样完整命令与环境见evidence/*.json）：

- bash scripts/run-build-tests.sh（两个profile、不得选格）
- go test -json -count=1 ./cmd/workpulse ./internal/changeflow ./internal/coordinatereview ./internal/specconfirm ./internal/specread ./internal/taskdispatch ./internal/store ./internal/m8 ./internal/version ./internal/extseat ./internal/identity ./internal/extshared
- python3 tools/run-browser-regressions.py --receipt /tmp/own-browser.receipt（全量，不选格）
- openspec validate --all --strict；python3 docs/reviews/openspec-tasks-reconcile/check_coords.py
- python3 -m unittest discover -s tools/sessionhelper/tests -p test_outbound_receipt.py -v（PYTHONPATH=tools/sessionhelper，真3.10和3.12各跑）

撤修：另开干净、可丢弃的detached worktree至SOURCE.json.source。运行probes/MUTATIONS.py --root 该目录 --env 自己的白名单JSON --output 私有证据目录 --python310 真3.10 --python312 真3.12。每个目标必须恰好1处、缺目标报错，红句与恢复rc写matrix.json；不得在正式或冻结分支跑改写刀。

本包VERIFY.py只重算已有Git/hash/门/矩阵证据，不替代独立实跑。继承的B包VERIFY.py只适用于其冻结d8b83ee4；本件会合法增加非docs改动，不能在本件HEAD运行旧B VERIFY再要求其跨范围通过。
