# Hub 回退前 systemd 检查

本清单仅补充获批发布/回退执行单，不授予停服、重启、reset或配置修改权限。r65预发复现了候选件失败/重启过快后旧件受StartLimit限制的情况；原文可取工蜂 `aae24654a64825cb051daa2f0a1510971d93fe38:docs/reviews/prodops-r65-staging-a-20261125/raw/step4-recover-old-after-rate-limit.log` 与 `RESULT.md`。

1. 按执行单保存失败unit的 `systemctl status`、`systemctl show`（ActiveState/SubState/Result/NRestarts/ExecMainStatus及StartLimit字段）、journal、原receipt/ALERT与UTC；先定位失败原因，不能靠循环start覆盖证据。
2. 核获批的旧release/exe SHA、current指针、服务用户版本、env/凭据和数据库回退兼容条件；先停候选并证实无遗留写者。B启用后的回退必须先执行 [B隔离规则](FEISHU-EXTERNAL-RESULT-B.md)，reset不解除sending栅栏、不重投unknown。
3. 在已授权回退/服务恢复窗口内、启动旧Hub之前，对执行单中唯一已批准Hub unit执行 `systemctl reset-failed <Hub unit>`，记录命令、UTC、rc及状态读回。即使服务仍失败也不得擅改StartLimitIntervalSec/StartLimitBurst、扩展unit或重复尝试。若reset失败先STOP报组长；预发U1曾见clean stop后 `Unit not loaded`，只有依获批执行单独立读回证实无失败态/无残留进程且MainPID0，才可明确记该步不适用，不能把任意reset错误当成功。
4. 再按执行单启动精确旧件并读回进程/exe/version、active/ready、两入口路由、账本及B隔离、会话/巡检；reset成功不等于旧件启动/业务恢复。异常即按获批边界STOP/上报，保留完整失败与重试链。

此次结项只改文档，不执行上述任何系统命令，不触现网。


回退/恢复旧release导致MainPID变化后，下一轮切换仍须按 [发布单S1进程钉值规则](HUB-RELEASE-ORDER.template.md) 重取所有进程基准，核OPENING_HUB_PID、manifest与配对预检，并附相对冻结候选完整diff。reset-failed只清systemd失败态，不恢复旧PID、不自动授权下一轮切换，不得用停前PID或放宽守卫顶替读回。r66的422876→738946（仍旧r65）与切后747123（新r66）是三个不同基准。

## 回退安全门：按切点区分切前存量与切后新增（R67-O2）

自动回退前的非终态安全门须按ID集与切点分组：切前历史存量（含发往长回合席位、delivered/injected等待对方回合的正常在途件）是基线，不得计为切后回归；切后新增admission_unknown、新增非终态或状态退化才是回退阻断项。r67现口径把切前历史非终态42/43条全部计入门内，使自动回退必拒（restore_failed:rollback_outbound_intent_nonterminal），只能SafetyHold交人工裁定；「同一N条」字面口径不严谨，应按ID集比较（切前集合保持＋切后新增集合为空），不按计数。放宽口径时不得把正常在途计入回归，也不得忽略切后新增unknown。r67实证与裁定五：㊿-补195 @ 14f803377ac4fa9f91f53997a2bf0a39356868b4；只读对账docs/reviews/prodops-r67-prod-20261126/RULING3-READONLY.md（BACKUP_COUNT 43、切前仅1条正常推进、切后admission_unknown 0）。本段只补清单检查，不授予回退或现网权限。
