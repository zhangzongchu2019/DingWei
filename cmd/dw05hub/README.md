# cmd/dw05hub：0.5 Hub 的入口包

容器制件在 `deploy/dw05/`，条文在能力 `dw05-container-deploy`。`deploy/dw05/build-hub.sh` 在这个包不是可执行 main 包时硬失败 rc=3，不拿别的 cmd 充数。

## 七条接口要求

1. **入口包路径 `./cmd/dw05hub`，产物名 `dw05hub`，必须是 `package main`。** 最终层只拷这一个可执行件，判据要求恰好一个（`DW05-CT-001-S01`）。
2. **支持 `-version`，输出里含注入的 40 位 commit。** 构建层靠它自证来源（`DW05-CT-001-S02`）。这一步不得连库、不得要求配置齐备。
3. **版本常量取 `internal/version.Commit`。** 只注入 commit，不注入构建时间，否则同一份源码每次产出不同二进制。
4. **监听地址取 `DW05_HUB_ADDR`，库路径取 `DW05_DB_PATH`，状态目录取 `DW05_STATE_DIR`。** 镜像默认值是 `0.0.0.0:8905`、`/data/db/hub.db`、`/data/state`。容器内监听 `0.0.0.0` 是要求的形状：容器有自己的网络命名空间，宿主侧只在回环发布。「不得有 0.0.0.0 监听」判的是宿主那一侧（`DW05-CT-003-S01`、`S02`）。
5. **不读任何 TLS 证书文件。** TLS 在 nginx 终止。有了证书路径这个配置项，私钥就会跟进镜像。
6. **上游看到的是完整的 `/dw05/` 前缀。** `proxy_pass` 后面不带 URI，原始路径原样转来：Hub 收到的是 `/dw05/login/...` 与 `/dw05/device/...`。要写 `http.HandleFunc("/dw05/login/", …)`，写成 `/login/` 会让整条入口 404，而且没有静态判据能提前发现。前缀留在上游，Cookie 的 `Path=/dw05/` 才圈得住。
7. **首次建库时三件库文件必须是 0600。** 见下一节。

### ⑦ 首次建库时 `hub.db` 及其 `-wal`、`-shm` 必须是 0600

`hub.db`、`hub.db-wal`、`hub.db-shm` 三件的 mode 必须是 0600，按绝对值判，不依赖 umask。容器主进程常见的 Umask 是 0022，SQLite 的 `-wal` 与 `-shm` 又跟主库同 mode，主库一旦是 0644，另两件也是。

事后 `chmod` 只让当下合规，换一台机器或重建库还会复发。所以要在建库之前收紧：进程启动即 `syscall.Umask(0o077)`，或建库那一步显式给 0600。单元侧的 `UMask=` 只作用于 docker 客户端，管不到容器里的进程。

## 另外两条约定

- 会话 Cookie 的形状是判据（`DW05-CT-006`），契约在 `deploy/dw05/expected-set-cookie.txt`。
- 授权判定不得只凭 Cookie（`DW05-CT-006-S04`）：只带 Cookie 必须被拒，只带令牌必须放行，两条都要取。

## 核法

```bash
SOURCE_COMMIT=$(git rev-parse HEAD) deploy/dw05/build-hub.sh /tmp/out
/tmp/out/dw05hub -version
sh deploy/dw05/checks/run-all-checks.sh --self-test
```
