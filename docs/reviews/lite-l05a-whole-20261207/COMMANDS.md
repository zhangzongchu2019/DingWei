# 复现命令

仓库 `ssh://git@git.code.tencent.com/wego-ai/dingwei.git`，分支 `coder56solzzc/lite-helper-impl-20261204`。门源码 `e10a7dbbfb1ff52b021a06af5cf18084efa4c742`；只在自己的隔离检出运行，先记录 `df -h /tmp /data`。不得在在办树直接跑撤修。

完整构建门使用官方 Go1.22.2 与已有锁定venv（Python3.12.3），新建专用HOME/TMPDIR/GOCACHE，用`env -i`的等价白名单环境启动 `bash scripts/run-build-tests.sh`。保留PATH、LANG、TZ和显式GOTOOLCHAIN=local、GOMAXPROCS=2、GOMODCACHE、PGTEST_BIN、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0；不继承在线SH_、DINGWEI_或WP_配置。具体工具SHA与实际命令、时刻、UID、退出码在TOOLCHAIN.json和各RUN.json，不复制任何凭据或env值文件。

两个profile的定向测试：显式设置SH_DRIVER=claude或codex，PYTHONPATH依次指向本证据evidence、SOURCE/tools/sessionhelper、SOURCE/tools/sessionhelper/tests，运行锁定venv的Python：

```sh
python3 -m unittest -v test_lite_terminal raw_a_review_probe.RawAProbe whole_review_probe.WholeProbe
```

可移植十九刀（参数中的Python必须是已经具备helper前置依赖的锁定venv解释器；不得为此安装系统包）：

```sh
python3 docs/reviews/lite-l05a-whole-20261207/REPRO-MUTANTS.py /absolute/clean-SOURCE-checkout /absolute/new-empty-output /absolute/existing-locked-venv/bin/python3
```

脚本先验干净SOURCE，逐刀还原并验证具名AssertionError，最终复跑46项并核Git status空；PYTHONDONTWRITEBYTECODE与独立空缓存避免同尺寸修改命中旧pyc。输出放检出外，不覆盖已有证据。

OpenSpec1.16.0、Node>=22.12，OPENSPEC_TELEMETRY=0：`openspec validate --all --strict`。

最终交件tip全新SSH克隆中（可稀疏检出本目录及L05a tasks/context；Git对象需能读取SOURCE与raw-A祖先）：

```sh
python3 docs/reviews/lite-l05a-whole-20261207/VERIFY.py --git-head
cd docs/reviews/lite-l05a-whole-20261207
sha256sum --strict -c SHA256SUMS
```

MANIFEST既验压缩文件SHA也验解压原文SHA；SHA256SUMS包含MANIFEST本身。清单不覆盖自身以避免循环。所有gzip固定mtime=0；保留原始日志字节和失败读数，不将解释器ImportError或刀位不匹配计为业务红。
