# P2d-a 浏览器读数

- `console-receiver-chromium.log`：rc0，10 PASS／0 FAIL；覆盖提示、4 小时告警、unknown 不显示零、过期、身份变化、只读无 POST。
- `console-receiver-webkit.log`：rc2，启动前宿主缺库，标记 **ENV NOT_RUN**，没有执行用例；未安装 root 依赖。
- `renderer-delivery-chromium.log` 与 `-rerun.log`：候选均 rc2，在前 10 格 PASS 后，既有 unknown snapshot 重投确认等待超时。
- `renderer-delivery-chromium-baseline36ec.log`：同环境基线产品 `36ec8c3a` 同一行、同一等待、同样前 10 格后超时。故归既有观察，不归因本件；本件不改 renderer／View 文件，不能将此格写成 PASS。
- 引擎版本、路径与 WebKit runner SHA 见 `ENVIRONMENT.txt`。
