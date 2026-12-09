# lite-readonly-view Specification

## Purpose
外部 lite 本人只读页面框架：复用 L03 每请求本人守卫（RequireExternalConsolePrincipal 现核），内嵌固定 hash-CSP 可信脚本与被动显示模型，默认显示未连接、真实帧源未接通；不新增路由、输入入口或 terminal_view bearer，不接生产帧或输入。真实 C1／CLI／WAN 依赖 L04／P2f，尚未完成，本片不得标记完整 C1 可用。

## Requirements

### Requirement: L05B-001 本人只读页面

外部页面 MUST 复用L03每请求本人守卫，不新增路由、输入入口或terminal_view bearer。默认显示未连接，真实帧源未接通；本片不得标记完整C1可用。

#### Scenario: 本人与跨席
- WHEN 本人cookie访问本人页或他席页
- THEN 本人得到只读框架，他席在读取内容前被拒；外部cookie不获内部权限。

### Requirement: L05B-002 固定脚本与安全文本

页面 MUST 只执行与编译内嵌字节一致的hash-CSP脚本；席位名、帧文本、状态均用自动转义或textContent，不能以HTML、URL、终端控制链接或跨窗消息执行。框架不得启动网络帧通道或输入写入。

#### Scenario: 恶意显示内容
- WHEN 名称或合成帧包含script、img/onerror、链接及ANSI正文
- THEN 仅呈现文本，脚本执行与自动外链次数均为零；CSP不得允许unsafe-inline或unsafe-eval。

### Requirement: L05B-003 本地帧边界

被动模型 MUST 固定构造时seat_id，只接受当前已绑定epoch的安全整数递增seq；重复与旧epoch/他席帧均不改变内容。每帧UTF-8最多32768字节；历史最多1MiB及1000事件。序号缺口需清除不完整显示并明确history_gap，收到当前epoch完整snapshot后才恢复；此参数不是生产协议授权。

#### Scenario: 旧帧与缺口
- WHEN 重复帧、他席帧、旧epoch、超限或序号跳跃到达
- THEN 无越席或重放显示；超限明确拒绝，缺口保持提示直到完整snapshot，存储不超界。

### Requirement: L05B-004 断线与重新绑定

模型 MUST 在断线时清除旧显示及事件，拒后续帧；重连要求新epoch并先收到snapshot。页面未接真实帧源时保持未连接提示，不将本地模拟当真实在线。

#### Scenario: 断线迟到与重连
- WHEN 已显示内容后断线，旧帧迟到，再以新epoch连接
- THEN 旧内容不残留，迟到帧拒绝，新snapshot前不显示旧画面；没有自动输入或重放。
