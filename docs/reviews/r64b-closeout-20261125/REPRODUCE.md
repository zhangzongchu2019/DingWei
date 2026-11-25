# 独立复核

在新取B分支后，先按EVIDENCE-REFS.json从工蜂fetch五条独立报告/rulings ref，再核固定commit可cat-file。它们不是本分支祖先，不能误以为只fetch本分支就一定具有所有复核报告对象；不要用源码文件/聊天附件补传。旧5e7bd343报告与62a集成报告均为本分支祖先。

然后运行python3 docs/reviews/r64b-closeout-20261125/VERIFY.py及CHECK_COORDS.py；后者实际导入并调用原docs/reviews/openspec-tasks-reconcile/check_coords.py（仅替换TABLE路径），再对每条任务核固定62a原文和当前/归档正文，另核㊿-补169精确存在。

机器门命令与白名单环境见evidence/ENV-B.json与B-*.json：隔离HOME、lock venv、短TMPDIR、普通UID1001、PG strict=1/skip_ok=0、TZ=UTC、OPENSPEC_TELEMETRY=0。使用相同环境运行完整scripts/run-build-tests.sh、八包go test -json -count=1 -p1（具体清单B-go.json）、OpenSpec1.16.0 validate --all --strict --no-interactive。原始.log用git add -f入库；大日志gzip原样压缩，非截断；SHA覆盖实际Git文件。

本分支只做方案甲1～3；第4～7 main快进/镜像/下一版集成/rulings由组长执行。A独立复核报告另在review/coder56solzzc/r64b-closeout-review-20261125，53f9cdd74b73ff13d8628ece58fb887823cd57aa。真实现场待办不能用本次文档归档或既有通用发布GO替代。
