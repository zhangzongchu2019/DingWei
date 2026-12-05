# 重放与证据解释

在本分支运行 `python3 docs/reviews/kb-poc-kickoff-20261126/VERIFY.py`，只做离线Git对象、diff、SHA与门读数检查，不启动服务或读取任何线上资源。

执行语义门用普通UID、锁定venv、隔离HOME/短TMPDIR/TZ=UTC和白名单环境：

- `bash scripts/run-build-tests.sh` 完整门；不是只运行helper或Go。
- `go test -json -count=1 ./internal/kbpoc ./internal/datad`。datad的12格需要专用隔离PG及三角色DSN；本次未设置，具名SKIP。不要为重放把生产DSN填进去。
- `python3 tools/kb-poc/test-policy-mutations.py`；它只用临时Go overlay，锚计数不等于1即报错；七刀都业务红，恢复原包绿。不会修改源码。
- OpenSpec1.16.0/Node≥22.12：`openspec validate --all --strict`。

本次精确源是f0f8655d7a23fec07e2c0b3e462c9e01f2534e25；原始命令/环境/起止UTC在evidence四份最终门JSON。`probe/run-gate.py`保存本机白名单执行器，私有路径 `/tmp/feishu-addr-b-checkpoint-gates/ENV.json` 只是本机无凭据模板；异机按JSON重建对应工具路径，不读取/沿用在线helper环境。DW_DESKTOP_INTEGRATION_PYTHON是明确的测试Python路径，不是线上配置。

其余focused/开发阶段日志只作过程记录；最终源门以go-final-verified、mutations-final、strict-final、hidden-rollback-final和canonical-final为准。测试缓存可复用，HOME隔离；这里没有发版build或产品启动。Go包新pure gate没有I/O，不能据此宣称Git clone/完整K1已验证。

Git tree只读采样使用NUL分隔路径做计数，evidence/source-audit.json不含文档正文或秘密。它不等于实际可索引候选数/字节/中文召回。正式K1另交本机只读克隆、内容gate/Meta/锚与原子代际后，才能再跑对应完整K1验收。

源码/日志仅在Git托管交换，不转文件服务；不接现网、不升级helper、不推main。r67令到先停本单并保存真实门状态，不把中断标绿。

原go-final的rc0日志保留，但其dirty标记为true，不作最终源证明；go-final-verified在独立清洁detached检出同一f0f8655d7提交上实跑，作为最终相关Go读数。其它完整canonical及overlay门不因此重跑。
