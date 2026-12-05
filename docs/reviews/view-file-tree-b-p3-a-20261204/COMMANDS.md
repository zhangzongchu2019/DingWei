# P3-a 复算命令

固定 SOURCE `57d739bd90c16a10503fc43dc3c3b2fed70467b7`。Playwright 1.45.3；Chromium 使用 `PW_CHANNEL=chrome`，WebKit 使用 build 2035 的用户态 wrapper。

```bash
NODE_PATH=/tmp/k31-playwright/node_modules PW_CHANNEL=chrome \
  node view-service/repo-tree-copy-regression.js
NODE_PATH=/tmp/k31-playwright/node_modules \
PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  node view-service/repo-tree-copy-regression.js --webkit

# 每引擎逐刀运行；预期 rc!=0，且红在下表具名业务断言。
for k in closed-set confirm-required pending-overwrite hash-check permission-success close-clear iframe-listener; do
  node view-service/repo-tree-copy-regression.js --knife="$k"   # Chromium 同上环境
  node view-service/repo-tree-copy-regression.js --webkit --knife="$k"  # WebKit 同上环境
done

NODE_PATH=/tmp/k31-playwright/node_modules PW_CHANNEL=chrome \
  node view-service/repo-tree-preview-regression.js
NODE_PATH=/tmp/k31-playwright/node_modules PW_CHANNEL=chrome \
  node view-service/repo-tree-panel-regression.js
NODE_PATH=/tmp/k31-playwright/node_modules PW_CHANNEL=chrome \
CLI_VIEW_SHOT_DIR=/tmp/k31-p3-cli-shots \
  node view-service/renderer-cli-view-regression.js
# 上述 preview/panel 另以 --webkit 和 wrapper 各跑一次。
```

WebKit 权限夹具显式授予 `clipboard-read`（该引擎不接受 `clipboard-write` 权限名），Chromium 显式授予 `clipboard-read` 与 `clipboard-write`；剪贴板 sink 是可计数／可拒绝的夹具，权限拒绝格与成功格分开。
