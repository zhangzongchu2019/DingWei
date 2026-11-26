## Why

业主转交 macOS Safari 现网截图，显示桌面安装提示持续占位、更新按钮静默失效和输入区绘制异常，另有把登录码当成 Agent 消息发送的误用。此变更按 S-CONSOLE-SAFARI-UX-20261126 令修复前端状态与指引并补双引擎回归，避免以 Linux WebKit 的局部成功冒充 macOS 像素问题已复现，不改登录授权和部署状态。

来源：组长 opus50tc2k 派单 S-CONSOLE-SAFARI-UX-20261126；源锚4eda905871962a5fc0c8de277d08dbfe884ab9b8。

## What Changes

可关闭且记住安装指引，桌面默认隐藏；waiting/controller变化同步更新按钮，无waiting提示并由用户同意刷新，拒绝/超时显示原因；规范textarea字体/原生外观/行高/横向滚动；两登录页明确UnifiedRobot。Agent正文拦截仅出方案。

## Impact

涉及PWA client、Console登录及元数据页、renderer和注册浏览器回归；不改SW缓存/准入守卫、helper、迁移、版本。不部署、不推main。

## 待确认假设

WPE WebKit与macOS Safari原生控件绘制不同，现场白条的精确像素根因须Mac复测；Linux上能核字体与几何，不据截图推断DOM高度。

## 待 PM 决策

Agent页只对完整登录指令做本地发送前确认的方案留后续，本单不实现。
