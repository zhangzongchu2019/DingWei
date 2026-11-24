## Tasks

- [x] T-01 正式化冻结 PWA-001～007 增量规格，核对路由/认证/响应头基线与代码位置
- [x] T-02 编写可追溯图标生成脚本，生成四尺寸图稿并登记命令、SHA、尺寸及品牌待确认标记
- [x] T-03 实现 manifest、图标、SW、离线页、受认证 `/console/` 路由、登录/Console 提示与登出清理
- [x] T-04 增加 Go 路由、响应头、精确白名单、认证失败和错误路由回归
- [ ] T-05 增加 PWA Chromium/WebKit 浏览器场景，含 393px、A/B CacheStorage canary、更新与离线
- [x] T-06 至少八把撤修刀，逐刀确认业务断言红与恢复绿
- [ ] T-07 完整 runner、Go cmd/workpulse 与 m8 PG strict、OpenSpec strict 门及具名 SKIP 收口
- [x] T-08 记录 iOS/Android 真机安装格为人工验收 SKIP；报告需求对照表、门读数、刀矩阵与逐名 SKIP
- [ ] T-09 更新本文件交接记录，普通推送作者分支并核 ls-remote，交独立复核

## 交接记录

2026-11-24 togpt60lunazzc：PWA-001～007 实现，OpenSpec strict 61/0；Go strict 门已收结果（见交件 REPORT 与证据）。PWA Chromium canary 与 8 刀通过。完整浏览器 runner 的 Chromium 探针通过，但 WebKit 启动预检 rc3，宿主缺动态库；本地保留 WebKit 用例和具名 SKIP。组长已指定 coder56 在其环境补跑全部 PWA WebKit 格作为复核的一部分。故 T-05 WebKit 与 T-07 全浏览器门尚待该补跑，不报全门 PASS。T-08 已按具名人工 SKIP 登记；图标品牌待业主确认。未部署、不推 main。

## REWORK-1 (2026-11-24)

- [x] R1 exact same-origin `/console` legacy message alias; keep `/console/` worker scope.
- [x] R2 top-level frame safety aggregation, dirty/pending-write coverage, and red/restore knife.
- [x] R3 fixed PWA controls and six layout cases at 1280×900/393×900, both PWA-only and with temporary renderer hotfix blob `b180987e…`.
- [x] R4 preserve `fmt.Fprintf(w, \`` fixture extraction and serve PWA routes in offstate fixture.
- [x] R5 runner registers Chromium and WebKit PWA legs; routing selftest proves WebKit business red affects aggregate.
- [x] Local Go strict, OpenSpec strict, and full browser runner collected; 62/64 browser suites rc=0, two WebKit PWA legs rc=3 due named host-library absence. Coder56 supplementary WebKit review remains pending.
- [x] O1 WebKit retired-worker side-app CacheStorage loss documented as engine boundary; S006 WebKit cell directs real-device recheck.

Commits: product `50526914`; tests `8438344b`; rework report and raw gate evidence are under `docs/reviews/togpt60lunazzc-pwa-impl-20261124/`.
