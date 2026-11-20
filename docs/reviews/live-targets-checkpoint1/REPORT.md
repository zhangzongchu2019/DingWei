# LIVE-TARGETS 检查点一

状态：**PG／契约／审计／seed 定向验证通过；尚非全件 PASS**。UTC 2026-11-19。分支 `coder56solzzc/live-targets-impl`，基 `5248e813a11443f1f0a2948508337fd1e6ee5eec`。固定检查源 `54ce66d6c`（完整值见 evidence/environment.json，可 git cat-file）；产品提交 f5f9f0d30／6c9c9c07b，测试独立提交 3c82c126a／cd6656ed9／f0074b047／54ce66d6c。已导入冻结设计 89a8c15f，不改写其历史。

## 已完成

- 新增 PG 0117，只有 policy/member/audit 三表与相应约束/索引/审计 trigger；不改已有迁移、VERSION、go.mod/go.sum，不写 dedup/DCR 表。基线号段到 0114；main e07ad81e 独立只读核仍无 0117；0115/0116 按组长保留。
- 每租户固定 64 个稳定 Agent ID，Go 常量及 PG 64 个唯一槽双约束，超限固定 consent_targets_full 与中文提示，拒绝而不截断。
- 租户缺失、显式空集合分离；CAS 修订与名单/逐目标增删审计原子提交；PG 事务重核 active platform_admin，拒绝保留固定类别安全审计。审计失败不提交名单；正常应用面不能 UPDATE/DELETE/TRUNCATE 审计。
- 可信启动 seed 全批事务、稳定身份验证、幂等、不覆盖任何已有策略（包括管理员空集合）；拒重复租户键/null/尾随JSON/超限，坏项不造成半批初始化。Read/Replace 不读取 env。
- 当前身份被撤销/暂停、属主停用或同名新 ID 不会继承旧稳定 ID 授权。该层返回 unavailable，后续申请人页面必须过滤，不能直接公开管理投影。

## 亲跑读数

- policy3：8 顶层 ×3＝24 PASS，0 FAIL／0 SKIP。
- migration3：31 顶层 ×3＝93 PASS，含子项 138 PASS，0 FAIL／0 SKIP。含旧账本 digest 不重放、并发迁移、0117 隔离PG实际施加。
- 最终六刀：M1 去平台管理员类型；M2 去事务角色复核；M3 去租户读过滤；M4 seed 覆盖已有策略；M5 跳过成功变更审计；M6 上限改65。全部编译后业务断言红，无 panic／编译错；逐刀字节 SHA 还原，原对应格绿。old/new 编辑点与命令在 checkpoint1-mutations.json／checkpoint1-gates.py。
- OpenSpec --all --strict：51 passed／0 failed。
- 源文件还原后 git diff 产品为空。当前没有跑或声称通过 canonical、m8 五轮、全浏览器或全件 race；它们在管理面/OAuth 接入后固定合后源执行。

## 首轮失败披露

初源 cd6656ed9、第二源 f0074b047 的策略三遍均绿；迁移三遍各 rc1：新增三表/一条迁移后，作者漏更新旧测试固定表数/账本终态计数。分别补齐对应明确名单、表差额与并发计数；未删断言、未 FAIL→SKIP。initial-*／second-* 原始日志和结果完整保留。最终源 54ce66d6c 全新重跑两个包三遍均绿，未拼接早期轮次。

## 下一段与安全边界

管理 API/平台管理页、每次 page open PG 读取、选择/签发修订绑定及重选尚未接入；本检查点不改变运行中的 OAuth 路由，也不宣称部署后实时名单已生效。API 以人类 cookie／拒 bearer／当前平台管理员为入口，tenant 路径须匹配服务端可信配置，非调用者任造 scope；HTTP 与 PG 两层各有独立删保护格。

签发前新鲜度必须进入 extseat 现有 PG 签发事务（只读本片策略，不写 dedup 表），与管理更新串行；不能只在事务外查一次再签发。显式空名单不阻无目标路径，未初始化保留手工路径，GROUPS/副本/抄送权限不扩大。回退需先同步静态配置或关闭自动授权，保留 0117 和审计。

检查点二期限 2026-11-22T06:00Z，全件 2026-11-23T12:00Z。独立复核 qwen；不推 main、不部署、不出发布件。
