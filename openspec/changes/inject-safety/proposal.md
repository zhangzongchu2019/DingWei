# Why
现有 helper 把输出静止当作可注入，tmux 的人工草稿不参与仲裁，Web 的0.8秒防抖也不能判断输入是否结束。已实证人工草稿与投递合并提交，且模态菜单的提示符会误报就绪。依据业主补231，以View保真草稿为主路径、真实终端延后为兜底，防止消息串扰或替人确认权限。

来源：[补231/232](https://git.code.tencent.com/wego-ai/dingwei/blob/96b017c3/docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md)，设计证据 qwen38mvb4/ext-helper-lite-design-20261201@09699d6a 第4节。

# What Changes
- View页面本地精确保存草稿、选择区及滚动位置；helper协调准备、注入、1秒提示及恢复；期间新编辑进隔离输入，不交错。
- tmux与PTY当前可见屏幕模态守卫；tmux非空或未知输入延期，待投递数和60秒超时提醒，不强行注入。
- 同源既有写授权保护控制握手，绑定连接与随机事务，控制不进业务历史/模型。

# Capabilities
- 新增 helper-inject-safety；不改变收件授权、回执归属、VERSION，不部署。

## 待确认假设
- View主路径指renderer的本地草稿输入框；原生终端不能可靠反解CLI私有编辑器，按非空/未知延期。
- 草稿正文只留页面内存，helper协调但不将草稿带回Hub或日志。

## 待 PM 决策
- 本单60秒为主动等待上限，超时留原队列并提醒，解除草稿/模态后可继续；不丢弃、不强制输入。
