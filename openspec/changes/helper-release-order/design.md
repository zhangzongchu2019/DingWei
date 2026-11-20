## 设计

四段数字版本以各段去前导零后的长度与字典序比较，避免整数溢出与字符串9/41误排。合法版本先于无法比较的目录项；相等或不可比较使用SHA升序确保确定性，JSON字段不变。共享Go比较函数供目录与IssueHelperUpdate使用；页面按同一四段数字规则比较，不写具体版本号。

IssueHelperUpdate保留原鉴权与能力门，在createHelperUpdateJob之前读已认证连接版本；离线时读已有endpoint版本。当前与目标均可比较且目标不新则version_not_new拒绝，不写job/offered。当前未知维持旧行为，后续helper版本保护不移除。Console将固定错误码映射中文提示。

页面依Hub有序目录首次选第一项；刷新保留仍在目录的既有选择。selected SHA对应版本驱动行的按钮、复选框与批量集合；改变选择立即重绘，禁用行移出已选集合；事件发起时再过滤，Hub仍是最终边界。旧作业阶段显示继续保留，同时展示已是该版本或更新。

## 回退与边界

只回退本片代码，不动持久catalog/job，不新增schema。已发出的历史job不追溯取消；未知版本沿用旧行为。没有部署授权。

## S-R63-HELPER-REASON-TEXT 增量

依据组长 2026-11-20T02:5xZ 派单，在冻结5313b8c7之上追加 HRO-004。保留现有原因码和未知回退，仅补中文步骤与检查建议。download_failed 只说明未能完成下载，提示排查代理、DNS、文件服务，不把尚未核实的网络原因写成已确认根因。

Go 测试通过 go/parser 读取 helperUpdateReasonKnown 的 case 字面量，提取 JS reasons 的键与非空中文文本，逐项要求覆盖；空串代表没有原因不渲染，Console 既有资格/API专用键允许作为超集保留。真实 Chromium 套新增 download_failed 行显示断言，沿用未知与原型键格。删下载失败映射的一刀同时要求 Go 与浏览器格业务红，恢复后转绿。无协议、持久化或发布版本改动。
