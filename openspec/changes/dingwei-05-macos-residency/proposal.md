# Proposal

## Why

三家系统共用一条安装基线，但 macOS 有自己的几处坑：备份会带走 token 目录，用户级常驻在登录之前不会运行，权限位不能指望调用方的 umask。这份变更把它们写成专条。

## What Changes

- token 保管两条一起做：钥匙串，加上把 token 目录排除出备份。
- LaunchAgent 是基线，LaunchDaemon 是需要管理员的另一步。
- 权限位显式设定并回读，不符即拒。
- 出站支持代理；证书链被替换时拒绝，不降级。
- Windows 侧「拉起」与「保活」是两条判据。

## Capabilities

### New Capabilities

- `dw05-install-residency`：macOS 与 Windows 的安装、常驻与 token 保管专条

## Impact

- 安装件在 `deploy/dw05-bridge/macos/`。
- 核安装说明与真机记录的判据由私有侧承，见 `docs/criteria-private-side.md`。
