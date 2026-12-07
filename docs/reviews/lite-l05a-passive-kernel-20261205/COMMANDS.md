# 复跑坐标与边界

SOURCE `366910b3e16e3b881b8ed8c0a8171f2dc2d447df`；父 `1f0f9be3b9433e78852f841bdcb96b54ac9580be`。切到独立干净检出，使用本机已有工具；不安装系统包、不连接真实CLI。测试环境剥离SH_/DW_/DINGWEI_/DATAD_与线上HOME，给专用HOME/TMPDIR/GOCACHE/WP_DB_PATH，GOMAXPROCS=2。

```sh
PYTHONPATH=tools/sessionhelper python3 -m unittest discover -s tools/sessionhelper/tests -p test_lite_terminal.py -v
bash scripts/run-build-tests.sh
openspec validate --all --strict
```

`run-mutations-delivery.py` 为七刀的精确替换与断言映射，原脚本路径常量须改为本机独立检出和证据目录；不得对在办源码原地打刀。源码每刀恢复后才做下一刀，最终恢复定向25项。canonical入口包括完整115文件inventory、claude/codex两profile与依赖测试；不能只跑新用例替代。

历史 `kernel-focused-first` 缺PYTHONPATH导致模块发现失败rc1，未到业务断言；保留原文。两个预冻结run标注父HEAD且status dirty，不冒充SOURCE干净门。冻结后恢复23项、七刀、strict及canonical均钉SOURCE。

回执RUN.json内rc才是子进程返回码，外层日志包装器退出0不代表门通过。MANIFEST/SHA256SUMS覆盖所有归档件，gz保留解压原始SHA。环境env.json、在线状态和待决通信正文不入库。

## 无私有环境文件的撤修复跑

先用Git独立克隆并checkout上列SOURCE，输出目录放检出之外。下列命令在另一个证据tip检出中执行，第一参数指向SOURCE检出。使用本机已有且符合helper依赖的Python，不安装包：

```sh
python3 docs/reviews/lite-l05a-passive-kernel-20261205/REPRO-MUTATIONS.py /path/to/disposable-source-checkout /path/to/empty-output /path/to/existing-python
```

脚本应从证据tip取得，在单独SOURCE检出上运行；只允许干净且精确SOURCE，七刀自动恢复，末尾25项恢复全绿。其环境为显式允许清单和临时HOME，不依赖env.json或线上凭据；它是可移植复跑入口，历史原门仍以evidence内RUN/log为准。
