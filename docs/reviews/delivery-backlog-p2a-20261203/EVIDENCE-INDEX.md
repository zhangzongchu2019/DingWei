# Evidence index

最终SOURCE与可计入交件的结果以evidence/DELIVERY-SUMMARY.json为准：gates/accepted、accepted-browser、accepted-mutations。三个accepted前缀分别为完整门、双引擎矩阵、真实源码撤修。START/RUN记SOURCE、UTC、命令、隔离环境、dirty，INPUT.diff是实际输入变化；负例dirty有意为真。原始日志不删改。accepted/constructor的单项在并行边界门短暂空文件存在时标dirty，仅保留参考，不算干净门；最终构造器断言以干净PG整包中的同名格为准。

gates/baseline-window 是真实1d基线同类租约窗口的原格/延迟探针，非候选绿门。其余目录为开发、中间SOURCE、原失败与中止历史，不能累计成最终通过数；即使名为final或frozen也以RUN.source为准。FINAL-MUTATIONS.json属于17919中间SOURCE且保留首次编译红，当前矩阵为MUTATION-MATRIX-16aeae10d.json。

复算：私有Git取SOURCE；使用官方Go1.22.2、锁定Python、隔离WP/HOME/短TMPDIR，剥继承SH_*/DINGWEI_*，按各RUN.command执行。PG严格门使用隔离临时PG，浏览器须安装相应双引擎依赖；RUN内/tmp路径是本机工具位置，需替换为复核方自有等价工具。撤修可在独立工作树应用该目录INPUT.diff再按命令运行；恢复至SOURCE后再做下一把，不修改冻结工作树。兼容CLI通过git show原坐标读取旧脚本，须完整取得对应Git对象。

SHA256SUMS覆盖本目录除自身外全部文件（含原始.log）；在新检出目录运行sha256sum -c SHA256SUMS。无源码文件服务上传，无现网凭据/环境快照。日志只来自隔离测试；报告/证据的发布或部署不在本单。
