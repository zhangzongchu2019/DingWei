# SOURCE复跑

独立检出SOURCE d1b45325ced511132447e5c83dff33cf4fad7e79；使用已有Go1.22.2/Python3.12.3和钉定OpenSpec1.16.0，不安装包。环境剥离线上SH_/DW_/DINGWEI_/DATAD_，给独立HOME/TMPDIR/GOCACHE/假WP_DB_PATH，GOMAXPROCS=2。

```sh
PYTHONPATH=tools/sessionhelper python3 -m unittest discover -s tools/sessionhelper/tests -p test_lite_terminal.py -v
bash scripts/run-build-tests.sh
openspec validate --all --strict
```

公开独立探针在evidence/raw_a_review_probe.py，按SOURCE导入同一假CLI工厂；不会启动CLI。可移植九刀入口REPRO-MUTANTS.py从证据tip取，在单独干净且精确SOURCE检出上运行，输出目录放检出之外；用已有依赖齐备Python：

```sh
python3 docs/reviews/lite-l05a-raw-timeout-a-20261206/REPRO-MUTANTS.py /path/disposable-source /path/empty-output /path/existing-python
```

内部使用临时HOME和显式允许清单，清空SH/DINGWEI变量；独立空PYTHONPYCACHEPREFIX且禁止写字节码，避免同尺寸刀恢复后加载旧.pyc。仅接收九个具名业务AssertionError，最后恢复43项rc0和status空。每次大门前df原文归档。RUN.json的rc才是子进程返回码，包装器退出0无验收意义。历史预检RUN标父HEAD+dirty，不冒充冻结SOURCE。

实际C1/浏览器接线在本片范围外。查看结果固定DTO调用InputReceipt.c1_result，pending态不得伪装最终结果。
