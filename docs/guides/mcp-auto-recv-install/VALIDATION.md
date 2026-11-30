# 验证记录与交接

本件是待独立复核的安装器实现，未在生产安装、注册调度任务或用真实授权收发。默认hook；定时模板须本人启用并注册，专用摘要程序须本人验证无工具权限。未测客户端/OS不计PASS。

## 本轮步骤

- [x] T-01 对照冻结设计十条AR-S判据，确认只新增tools与docs/guides。
- [x] T-02 用户级检测、结构化配置事务、manifest恢复、独立PKCE和受控凭据落点。
- [x] T-03 hook元数据提示、Stop递归/去重、单Agent锁、私有SQLite收件/ACK/摘要状态机。
- [x] T-04 cron/systemd-user/launchd模板、60秒/8条/12次限额、退避、unknown停批、owned卸载。
- [x] T-05 本机隔离正反与撤修、配置格式、脱敏自检；完整仓库门rc0、helper双1368/1368、strict70/0、三项静态门rc0，见results.json。
- [ ] T-06 首台macOS及真实授权/客户端事件/无工具模型程序验证，由机器本人按清单执行。
- [ ] T-07 别席独立复核及发布授权；本席不自验收或公开发布。

## 可重放门

`python3 tools/mcp-auto-recv/test_recv.py`：29项独立用例通过。含真实安装runtime子进程＋本地HTTP假网关＋假摘要可执行程序，100次空check与recv空的模型调用0，保存后ACK，重投/新gen仅一次摘要，ACK响应丢失、旧租约409重领、磁盘失败、容量、模型未知/重启、401/429/限额、配置CAS/owned卸载、JSONC注释、自定义hook、OAuth PKCE与回调、版本/身份/重定向/凭据权限。

`python3 tools/mcp-auto-recv/mutations.py`：11刀，每刀基线0、撤修1（正式断言红）、恢复0。对应版本限定、凭据权限、trust状态、空检门、同ID去重、保存优先ACK、unknown栅栏、每小时预算、owned节点保护、Gemini超时毫秒。AR-S11刀只证明配置单位，不替代真实矩阵。

完整 `scripts/run-build-tests.sh` 与 OpenSpec strict 为本仓规定门；完整输出由交件者保存并报最终退出码，不能把上述新增包测试替代仓库门。OpenSpec保持原规格不新增/改写，本单范围限定tools与docs/guides，实施进度仅在本新建文档回写。

脱敏：对全部新增文本运行与仓库发布器相同的 scan_text 和 hard-rule scan_file（dw123-nontrusted模式、无例外豁免），要求残留0。没有把实际IP/席位/账户/凭据放进产品代码、指南或测试。测试回环地址通过内核命名常量取得，只有回环语义，没有隐藏内网地址；默认公网示例dw123.ai可配置。

## 客户端与OS矩阵

|格|状态|证据与界限|
|---|---|---|
|Linux临时HOME安装、恢复、卸载|PASS（隔离）|实际安装runtime/假CLI版本/假网关/假摘要程序；不触在线helper|
|Codex CLI 0.172.0|配置识别/格式PASS，真实hook/模型SKIP|本机实际CLI只调用version/help；未启动真实模型或改真实配置|
|Claude Code 2.1.215|配置识别/格式PASS，真实hook/模型SKIP|实际CLI只调用version/help；可选无工具wrapper仅参数合同校验|
|Gemini CLI 0.70/0.71|配置格式PASS，真实CLI SKIP|本机PATH中无gemini；旧模板历史结果不外推|
|OpenCode V1 1.19.6|配置格式PASS，真实CLI SKIP|本机PATH中无opencode；V2拒装，非声称兼容|
|macOS M1首台/桌面26.1103.60933|SKIP，须实测|硬件、桌面home/hook、外部唤起、Keychain、锁屏/登出均未实测|
|cron/systemd-user/launchd|生成格式PASS，系统激活SKIP|不在当前用户注册定时服务；模板生成不当运行证明|
|Windows|unsupported_profile|不把POSIX权限当Windows ACL|
|真实OAuth与公共client登记|SKIP|只有本机假metadata/PKCE/回调测试；须管理员登记独立公共client与本人授权|

## 设计选择与限制

Python 3.10+标准库，缺解释器不自动装包；服务端self缺失时只允许本人明确人工核对绑定。配置支持标准用户目录，非标准home/profile明确另核，不猜Desktop与CLI共享目录。用户级scheduler模板生成后由本人加载；接收器不升权。摘要worker为固定文件hash、stdin数据、独立私有cwd；通用程序必须本人核查无工具权限。附可选Claude wrapper但不把其未实跑状态当四款无人值守通过。无原生事务模型幂等，unknown必须人工对账；去重墓碑达到500需本人维护，不能自动遗忘。授权停止后不静默恢复；重新授权与本地停批需本人对账。服务端收到ACK后本机journal责任与丢机残余风险已在指南列明。

交接记录：本轮实现与隔离门完成后按Git坐标交审；下一步等独立复核和首台本人实测，不把本轮门当生产发布GO。原文档设计分支不改写，网关/helper/版本/既有配置无改动。

最终门：完整canonical rc0，helper两profile各1368/1368（100文件），Python27文件与shell2门齐；strict70/0，最终三项静态门全0。canonical期间既有受测源码与基线逐字等同；新目录由29项隔离测试与11刀单独覆盖。机器可读结果见results.json，原始日志在交件席本地私有测试目录保存，独立复核可按仓内命令重放。

UTF-8补充：曾复现8条有效长度ID与emoji摘录编码为36509字节，超过32000门；现按JSON/UTF-8预算逐条缩小摘录，保留全批ID和各条真实摘录，JSON完整。新增正式负测及独立UTF-8撤修刀，不用字符数冒充字节预算。
