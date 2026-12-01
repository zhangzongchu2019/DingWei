# selfhost发信socket配置与本席发现

## Why
自部署helper的IPC socket不在容器默认目录，安装后的send.py却只读SH变量并硬回落/run路径。helper原上传初始化只导出另一别名且受上传策略条件限制，导致它拉起的CLI第一次发信无法连本席。需要统一实际配置并为丢失变量提供严格本席发现，保持原可靠回执和授权边界。

需求来源：S-SELFHOST-SEND-SOCK-20261201，组长00:4xZ派单、业主转lgx现场；不直接操作现场。

## What Changes
- 创建CLI适配器前导出同一实际socket到两个变量，tmux显式带入。
- helper写私有发现记录；缺socket变量的send.py只选进程祖先身份匹配的唯一记录，其他记录不猜。
- 真实helper/CLI/send.py双布局回归、业务撤修与完整两profile构建。

## Impact
只改helper代码和测试/OpenSpec，不改Hub、版本、授权、回执状态或可靠投递策略；目标r70，不部署、不推main。

## 待确认假设
现场私有start-helper-with-proxy.py没有取得，启动脚本路径和实际socket按派单输入记事实来源；不冒称已审现场脚本或机器。

## 待 PM 决策
无新增范围裁定。本件不替外部shell猜席位；无祖先绑定时提示显式变量。旧CLI非helper后代或已有tmux孤立会话需通过已有授权流程重启/显式配置，不自动改现场。
