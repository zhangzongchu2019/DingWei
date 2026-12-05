# VIEW-FILE-TREE-B-P1-R2 — 返工交件

- 实施：k31t2075
- 产品 tip：`e4f2d5def8391699c4e173e6ccb26b2acf705597`
- 基线：P1 冻结点 `71baa9b9bd79ea5c687d471b4742b96435cdd224`
- 复核输入：qwen `f3b07642f4ce6f6419de7a2b19ecec33b683e0db`
- 范围：仅 R1、R2 及其测试和本证据；未改设计、G9 套件或基锚，未做 O1。

## R1 — 注册表检查先于授权

`internal/repotree/service.go:start()` 现在先查 `s.sem[repoID]`：未注册直接 `ErrNotFound`，已注册才调用 `Authorize`。新增服务用例区分未注册＋无 grant（404 对应错误、Authorize 零调用）与已注册＋无 grant（403 对应错误、Authorize 一次）；HTTP 用例精确限定两种响应体为单一公开错误码。

撤修刀在独立 scratch worktree 恢复原“先 Authorize”次序：

- 刀前绿：rc0；
- 撤修红：rc1，红在 `TestUnregisteredRepositoryPrecedesAuthorization`，实际错误为 `repotree: forbidden`；
- 还原绿：rc0。

原始日志与恢复差分在 `raw/knife/`。

## R2 — 顶栏布局中性

`#repoTreeToggle` 改为既有顶栏内绝对定位并垂直居中，脱离文档流；未改 `renderer-cli-view-regression.js`，未重基 `7d3035c6`。

- Chrome 151：`renderer_cli_view` rc0，G1～G13 全绿；G9 的 PC 与窄屏基锚逐字节断言均 PASS。
- WebKit 17.4 的补充启动路由下，G9 同样全部 PASS；该补充运行的 G12 两项未绿，见下方“未闭合读数”。
- `repo_tree_panel`：Chrome 151 rc0，WebKit 17.4 rc0。

## 门读数

| 门 | 结果 |
| --- | --- |
| 六包 PG strict | rc0；1858 top-level PASS／24 具名 SKIP／0 FAIL |
| `go test -run '^$' ./...` | rc0 |
| `go test -race -count=1 ./internal/repotree` | rc0 |
| `go vet ./internal/repotree ./cmd/repotree-sync` | rc0 |
| gofmt / `git diff --check` | 均为空／rc0 |
| `scripts/run-build-tests.sh` | **rc1**，未伪称全绿；详见下文 |
| Chrome `renderer_cli_view` | rc0 |
| Chrome / WebKit `repo_tree_panel` | rc0 / rc0 |

### 标准 helper 门

Claude profile：1485 项，rc0。Codex profile：1485 项，rc1，两项失败：

1. `test_admission_committed_before_deadline_wins`；随后同树隔离重跑 rc0（`raw/backend/helper-admission-isolated.log`）。
2. `test_claude_stream_json_user_frame_boundary_counts_zero_one_two`；这是 P1 已获准带基线对照送审的 DEF-GUIDE 格，本返工未改 helper 或其测试。

标准门完整原文保留在 `raw/backend/run-build-tests.log`；本件不把它记作 rc0。

### 未闭合浏览器读数

- bundled Chromium v1124：`repo_tree_panel` rc0；`renderer_cli_view` 的 G9 全绿，但 G12 flood／late-order 均因 `lastSeq=-1` 收齐超时，rc2。Chrome 151 同套件全绿。
- 额外以不改套件文件的 preload 仅替换浏览器启动路由，在 WebKit v2035 跑了同一 `renderer_cli_view`：G9 全绿，G12 同样两项超时，rc2。preload、wrapper 与本地包哈希均在 `raw/browser/`。**因此本席不宣称该补充 WebKit 全套件绿，留 qwen 用其复核环境补跑。**

WebKit 使用既有 Playwright 1.45.3／v2035；未升级 Playwright、未做 root install-deps。缺少的宿主库以用户态 `apt-get download`＋`dpkg-deb -x` 解到 `/tmp/k31-wk-libs`，包哈希和 wrapper 已留证。

## 围栏

本件只是返工送审，不自验收；未部署、未合 main、未动现网。独立复核仍由 qwen 执行。
