## Why

业主使用 iPhone 16 Safari 时，会话页状态栏及重复标题挤占正文，输入不可用时仍显得可操作，菜单抽屉也无法可靠关闭。本变更依照逐条裁定收紧窄屏展示，保留所有必要触控与异常反馈，同时让桌面端历史分页自动进行，降低阅读中断。

需求来源：[㊿-补149及三条补充](https://git.code.tencent.com/wego-ai/dingwei/blob/77ae0151e81319098770ffb0433541f5534e1a6b/docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md)，冻结裁定 review/opus50tc2k/rulings 77ae0151e813；组长 S-MOBILE-2 十项派单。

## What Changes

- 窄屏异常状态、系统主题、输入禁用、间距、可视高度与顶栏精简。
- 嵌入页去重复标题，历史改自动上滑分页并保留辅助技术入口。
- 抽屉宽度与关闭路径独立第一提交。

## Capabilities

### New Capabilities
- `mobile-session-console`: 手机会话页与控制台精简。

### Modified Capabilities
- 无服务端协议变化。

## Impact

Console HTML、View HTML 和浏览器回归；不做 PWA、不改 VERSION、不部署。

## 待确认假设

无新增产品假设。PC 像素约束与明确要求 PC 系统主题存在文字张力，按具体条款执行并在报告单列行为变化，已发起澄清。

## 待 PM 决策

无新增决策。
