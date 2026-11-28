# 相对 main 3ee430cf 的运行件与边界

Hub：internal/identity/group.go、communication.go、console_visibility.go、httpapi/httpapi.go、internal/m8/console_auth.go、internal/version/version.go。版本：VERSION、tools/sessionhelper/sessionhelper/__init__.py。

identity/identitytest与其余*_test.go、浏览器JS回归为测试合同，不是新增运行路径；tools/run-browser-regressions.py是回归调度。View service/renderer运行源码、SQL迁移相对main无变化。

相对旧daf8a6d1，唯一运行件差异internal/m8/console_auth.go（dissolved优先）；唯一非文档测试差异view-service/console-hide-dissolved-regression.js。版本8文件与旧集成逐blob相同；完整差异见STRUCTURE.json。
