# 复跑

在B分支独立检出，先fetch A复核ref（review/qwen38mvb4/r67-closeout-review-20261127）、r67发布/集成（09952ed5、147a1cfc）、r66结项（bce1e1ee）及TABLE引用的历史证据ref（源只走Git，不用文件服务），确保git cat-file可取。运行本目录check_coords.py（逐字等于docs/reviews/openspec-tasks-reconcile/check_coords.py，cmp可核）与原全局入口；openspec validate --all --strict --no-interactive；8包Go PG strict（./internal/m8 ./cmd/workpulse ./internal/changeflow ./internal/coordinatereview ./internal/specconfirm ./internal/specread ./internal/taskdispatch ./internal/store，-count=1 -p 1）；完整scripts/run-build-tests.sh。规范环境完整命令/白名单见evidence/*.json；官方Go位置/readlink/SHA与隔离HOME、剥继承env、锁venv、短TMPDIR、TZ=UTC、HUB_TEST_PG_STRICT=1/HUB_TEST_PG_SKIP_OK=0按本机准备并记录来源，不复用在线helper凭据或HOME。

证据缺失就补fetch相应精确commit/ref，不改表/解析器绕过；PG缺服务则先补测试环境，不设skip_ok跳过。本轮没有归档eligible项，因此不执行archive；不能为得到归档名单而先勾业务未完成项。按runbook执行第1～3步不授权main、镜像、部署或生产读取。SHA256SUMS覆盖本目录全部文件（目录相对路径）。
