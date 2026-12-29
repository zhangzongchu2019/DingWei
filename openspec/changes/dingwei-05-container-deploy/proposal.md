# Proposal

## Why

镜像里有什么、数据落在哪、权限是多少、备份能不能恢复、入口会不会漏，这五件事如果只写在说明里，就只能靠人记得。这份变更把它们写成制件，并给每一条配一把会让它转红的刀。

## What Changes

- 镜像用 distroless 静态底，最终层只有一个可执行件。
- 落点与权限写进机读清单，按绝对值判，不依赖 umask。
- 宿主侧只在回环发布端口；限额落在容器侧。
- 备份走 SQLite 在线接口，好坏由独立校验器判，演练必须真的恢复。
- 入口是独立的 nginx include 片段，只放行两条路径。
- 同源会话有四条补偿，授权不得只凭 Cookie。

## Capabilities

### New Capabilities

- `dw05-container-deploy`：容器制件、落点、常驻、备份、入口与上线前核查

## Impact

- 制件在 `deploy/dw05/`，脚本在 `scripts/dw05/`，判据在 `deploy/dw05/checks/`。
- 部署手册与核查单不在本仓，核它们的判据见 `docs/criteria-private-side.md`。
