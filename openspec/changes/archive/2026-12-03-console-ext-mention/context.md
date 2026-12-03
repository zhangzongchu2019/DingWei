# Context
读取external-agent-parity与agent-addressing基线、edb83a83 Console表/renderer现有mentionSelect及view refresh父子校验。生产路径internal/m8/console_auth.go renderTempGroupWorkspace/selectTempGroup；renderer-canary-sse.html已有humanInput、mentionPicked、input草稿事件。测试新增view-service/console-ext-mention-regression.js，用Go生产Console fixture和真实renderer，不复制产品脚本。

环境为本机隔离HTTP、合成身份/目录、Playwright Chromium与WebKit，WebKit复用已审本地wrapper，不安装系统包。临时HOME/WP地址/DB/短TMPDIR并剥继承SH_/DINGWEI_；无现网访问、真实LLM、部署或业务POST。
