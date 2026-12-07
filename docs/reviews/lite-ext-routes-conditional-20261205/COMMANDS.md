# 独立复跑入口

固定SOURCE b790d6d6b4a729a72d18a2037fb4d5b6332eaf28；以普通用户、隔离HOME/TMPDIR/GOCACHE、清除在线helper凭据变量后，设置GOMAXPROCS=2及PG strict按下列无筛选包命令执行。官方工具链坐标见ENVIRONMENT.json。不要复用原作者生产HOME或私有env。

```text
pg-full-changed-and-dependents: ["go", "test", "-json", "-p=1", "-count=1", "-timeout=50m", "./cmd/workpulse", "./internal/admin", "./internal/m8", "./view-service/console-hosted-page-fixture", "./view-service/console-pwa-handler-fixture", "./view-service/lite-external-console-fixture", "./internal/extconsole", "./internal/store"]
related-race-count3: ["go", "test", "-race", "-json", "-p=1", "-count=3", "-timeout=30m", "-run", "TestLiteExt|TestL03|TestR53WiringPG", "./cmd/workpulse", "./internal/m8", "./internal/extconsole"]
canonical: ["bash", "scripts/run-build-tests.sh"]
strict: ["/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec", "validate", "--all", "--strict", "--no-interactive"]
same-probes-before: ["go", "test", "-json", "-p=1", "-count=1", "-run", "TestLiteExt|TestL03ExternalRoutesRequireBoth", "./cmd/workpulse", "./internal/m8"]
knives-positive: ["go", "test", "-json", "-p=1", "-count=1", "-run", "TestLiteExt|TestL03ExternalRoutesRequireBoth", "./cmd/workpulse", "./internal/m8"]
knives-restored: ["go", "test", "-json", "-p=1", "-count=1", "-run", "TestLiteExt|TestL03ExternalRoutesRequireBoth", "./cmd/workpulse", "./internal/m8"]
browser-chromium: ["node", "view-service/lite-external-console-regression.js"]
browser-webkit: ["node", "view-service/lite-external-console-regression.js", "--webkit"]
o-inc01-source: ["python3", "docs/reviews/lite-helper-l02-20261204/F-L02-EVID-01-VALIDATION/VERIFY.py"]
```

原探针仅按before-probe-overlay.json的同字节三文件覆盖父299，不改其产品；刀按mutations.py逐项在独立副本运行，须恢复源码。原始Go包SKIP/无测试文件包及原文见gate-summary.json。
