# P3-b 复算命令

固定 SOURCE `91a8787094b704d331ee16678a893998458a0651`。

```bash
export NODE_PATH=/tmp/k31-playwright/node_modules
export PW_CHANNEL=chrome
export PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh

# 正常格：Chromium 不带 --webkit，WebKit 带 --webkit。
node view-service/repo-tree-preview-regression.js
node view-service/repo-tree-preview-regression.js --webkit
node view-service/repo-tree-admin-regression.js
node view-service/repo-tree-admin-regression.js --webkit

# 每引擎逐刀运行；正常产品应 rc!=0 且红在 REPORT 的具名业务断言。
for k in pixel-budget byte-budget count-budget duplicate-image image-concurrency \
  frame-lifecycle preview-abort late-response closed-set-image danger-scheme \
  html-escape script-execution rel-noopener auto-popup; do
  node view-service/repo-tree-preview-regression.js --knife="$k"
  node view-service/repo-tree-preview-regression.js --webkit --knife="$k"
done
for k in xss confirm-required failure-success principal-generation input-closed-set; do
  node view-service/repo-tree-admin-regression.js --knife="$k"
  node view-service/repo-tree-admin-regression.js --webkit --knife="$k"
done

# 相邻回归；各另跑 --webkit。
node view-service/repo-tree-copy-regression.js
node view-service/repo-tree-panel-regression.js
node view-service/renderer-cli-view-regression.js

python3 -m unittest view-service/test_md_render_core.py
node view-service/md-render-core-parity.js
python3 tools/run-browser-regressions.py --selftest-env-coverage
python3 tools/run-browser-regressions.py --selftest-pwa-engine-routing

go test ./internal/m8 -run TestRepoTree -count=1
go test ./cmd/workpulse -run TestRepoTreeAdminPageProductionRouteRequiresPlatformAdmin -count=1

OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive
```

WebKit 使用用户态 wrapper，不安装 root 依赖。HTTPS 弹窗由 Playwright route 返回本地夹具，未访问外网；管理页 HTTP 服务也是本机临时夹具。
