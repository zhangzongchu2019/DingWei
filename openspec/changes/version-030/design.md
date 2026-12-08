# S-VERSION-030 设计

## 来源与边界

基线为 r72 SOURCE a73d2715c010f4ae8b0df18314b7e9773056bfa1，执行组长 S-VERSION-030 六项裁定。只修改实现、测试与本变更规格，不推 main、不部署、不修改现网 env。

## WS 显式兼容表

| Hub | helper | 结果 | 依据 |
|---|---|---|---|
| 0.3.x.x | 0.3.x.x | 接受 | 同 A/B 原规则 |
| 0.3.x.x | 0.2.3.x | 接受 | 本次滚动升级特例 |
| 0.3.x.x | 0.2.1.x／0.2.4.x | 拒绝 | 不在特例，按原 A/B 规则 |
| 0.2.3.x | 0.3.x.x | 接受 | 滚动回退特例 |
| 0.2.3.x | 0.2.x.x | 接受 | 同 A/B 原规则 |
| 其他 | 其他 | 原规则 | A/B 相同才接受，C/D 可漂移 |

未上报、非法四段和 Hub 自身非法版本仍 fail closed；warn／enforce 只决定告警或拒绝，不改变兼容表。不得把该表改成数值大小门。

旧 WS 门对 0.2.3.x 内没有 C/D 下限，故特例接受全部 D 位。Console 自动升级资格仍独立要求严格四段且数值不低于 0.2.3.1；两者不得混用。

## helper 侧与现网默认

只读检索 tools/sessionhelper/sessionhelper 与 tests，未发现 helper 对 Hub 版本执行同类 A/B 拒绝门，故无需新增 helper 侧兼容代码。Go 默认与 cmd/workpulse 有效配置均为 WP_VERSION_ENFORCE=warn；deploy/ 没有该变量的 enforce 覆盖。现网实际 env 由组长另向 prodops 核，本变更不冒称已读取现网。

## 升版与回归

仅更新裁定清单八处当前版本钉值，lastReleased 改为 0.2.3.57；一次性历史工具、历史发布夹具与最低功能提示不批量改写。页面继续由服务端注入版本，不写 0.3.0.0 字面量。

回归必须覆盖 0.2.3.57→0.3.0.0 的目录排序、真实 Hub offer、真实 helper 归档安装、Console JS 默认项与 eligibility，以及 enforce 下旧 helper 真实握手。兼容表另测 0.3 helper→0.2.3.57 Hub 的回退方向。删除每个新增保护或恢复 minor=2 限定必须红在 VERSION030 具名断言。
