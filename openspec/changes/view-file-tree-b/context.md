# 实施上下文

基线1d5941bc690182d7c54250833e665229f9614cb5；分支k31t2075/view-file-tree-b-impl-20261203。当前无`internal/repotree`、`repo_grants`或外部lite Console会话。

读取位置：m8启动装配在`internal/m8/hub.go`，Console路由在`cmd/workpulse/console_routes.go`及全路由扫描，View反代在`internal/m8/terminal.go`，页面为`view-service/renderer-canary-sse.html`。Markdown共享件只经`md-render-core-sync.py`生成副本，不直接改生成段。

迁移使用`internal/store/migrate/migrations`；identity当前最大0122，候选0123，写前重核。旧`internal/store/migrations`不是本功能的账本。

测试门：`scripts/run-build-tests.sh`；相关repotree/store/migrate/specread/m8/cmd整包PG strict（HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0）；新浏览器套件登记`tools/run-browser-regressions.py`，Chromium与WebKit及不选格全量runner；每把撤修刀留正常绿、业务红、恢复绿。

本机没有openspec CLI时不自行安装，须如实记“本机无CLI，未跑”，不能用文本检查冒充strict通过。测试只用本地临时PG/bare仓/合成图片和测试key；不访问真实镜像、生产凭据或现网。

P1实现新增`cmd/repotree-sync`本地命令（仅解析配置并执行显式命令指定的同步，未对真实仓启动）；Hub开关为`DW_REPOTREE_ENABLED`，启用时另需`DW_REPOTREE_REGISTRY_FILE`、`DW_REPOTREE_CURSOR_KEY_FILE`及既有tenant配置。管理POST要求同源JSON、Fetch Metadata非cross-site且无query；外部AG授权同时核席位ag_code/ag_generation。最终相关Go门使用本机锁定`/opt/dingwei/sessionhelper-venv/bin/python3`，跨进程用例显式设置`DW_DESKTOP_INTEGRATION_PYTHON`，不接触在线实例。

P3基线为36fc4b5bfad2710f9dd0a3074115944b0e811243，分支`k31t2075/view-file-tree-b-p3-20261204`。P2已在父页生成无脚本srcdoc并隐藏子页copy-code；snippet可信原文/hash已在父页pc.snippets。管理API、grant/revoke/List及0123审计表已存在，P3管理页预计无新迁移。P3-01已裁甲：父页可信DOM提供snippet入口，iframe任何postMessage均忽略，仍不得恢复allow-scripts；详见design P3-01。计划见`docs/implementation/view-file-tree-b/P3-IMPLEMENTATION-PLAN.md`。
