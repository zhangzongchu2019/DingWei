# PM 飞书接入：r69.1 新基线候选

本次依据 opus50tc2k.zzc「再提速」改令：核心闭环最优先、基 r69.1 SOURCE `34e85549f9ad21ab355a6ab445fe588c244fea5e`；先跑 m8/cmd PG strict、run-build-tests 与涉及 Console 浏览器，全量浏览器由复核阶段补。安全约束不减。不部署、不推main，不自行验收。

本轮处理改令时 UTC 2026-12-01T10:46Z，指定09:30Z已过。旧基候选 `f0e9e87b` 已09:18Z交出；不把它当作新基候选。本件单独给出新基坐标及重跑结果，不推断消息迟达原因。

## 坐标和范围

- 仓库 `ssh://git@git.code.tencent.com/wego-ai/dingwei.git`。
- 仍在原分支 `coder56solzzc/feishu-pm-access-20261201` 仅追加，不改写旧候选。
- 新产品/常驻测试 SOURCE `acc84f98cf1f871acfc36e48196573d6d8ef9a0f`，tree `25a92f0eb637bfd4c005e7bf6ee93ad1ccf343dc`，含指定34e85549及旧候选f0e9e87b两个父系。
- 两侧改动路径无重叠、merge无冲突；全部PM路径与旧候选blob一致，全部新基路径与34e85549 blob一致。原PM补丁与34→acc补丁字节完全相同，详见r691-evidence/MERGE-PROOF.json。仍在新锚重新跑门，不以等价证明代替新门。
- 版本沿用指定基线0.2.3.53，未另占版本位。迁移仍是原候选的PG加性0122六表，不另增迁移。

## 核心闭环及安全边界

已有实现包含本单核心闭环，也包含已完成的粘滞/多授权选择；本次不扩功能，只换基验证。

1. owner只为自己的active稳定Agent生成128bit随机、15分钟单次码，绑定生成者、Agent及已核验原生机器人app/tenant/epoch；只存哈希。PM在对应机器人私聊 `#联系绑定 码`（支持全角＃）直接认领，不要求平台账号。
2. 可信原生SDK/验签webhook提供独立身份及内容证明，非客户JSON自报；同租户、未过期/未使用、目标和owner仍有效才授权。不是开一个试点闸；全局默认开，WP_FEISHU_CONTACTS_ENABLED=0应急关闭。
3. PM普通消息进目标Agent，Agent reply-to-origin使用原持久delivery的精确PM与原grant；主动地址显示在owner联系人页。所有Agent非owner最终出口统一检查有效授权，不只校验最初目标；保留原合法owner/同编组规则。
4. owner撤销后新入/出站、尚未准入队列均拒；重认领不复活旧grant的内容，旧回程不能借后来新增owner/编组权。已经在外部网络中的请求不能召回，不伪称可撤回。
5. 邀请生成/认领/撤销和跨owner准入元数据审计与授权同事务，失败关闭；不写正文、明码或完整open_id。授权表按绑定身份保存PM；审计以摘要加 grant 关联可追溯 open_id，不以明文列存放。JSON Unicode转义码同样脱敏，普通引用不恢复原码。

界面进入 Console「Agent飞书联系人」选择自己的Agent/已验证机器人，生成码并私下转交使用说明；授权列表可查看精确主动地址并撤销。没有受信任机器人域时按旧原生域守卫拒绝，不放宽到未知租户。真实飞书租户端尚未验收，本机门使用真PG/Hub/WS/异步队列，飞书网络为替身。

## 门与证据

新锚独立干净工作树，官方Go1.22.2；allowlist环境、剥继承SH_/DINGWEI_，显式SOURCE/HOME/短TMP/隔离PG/DB/监听，跑门前df。最终所选门已实际结束，读数如下。

原始START/RUN/df/raw、具名SKIP、17刀及正向控制均放r691-evidence并附SHA256SUMS；原REPORT.md的850源码及历史失败保持历史口径，不冒充本次读数。全量浏览器按本改令交复核补，不记录成通过。

## 集成与回退

本分支可由发布/复核方按SOURCE从指定34基合入，作者不自行合并r69.1发布分支或部署。回退先关联系人准入并停止专用worker，再换回旧二进制；保留0122表、专用队列及admitted/unknown栅栏，不drop、不重发。旧普通writer不消费专用PG队列。无实际现网数据操作。

| 新锚门 | 实际读数 |
| --- | --- |
| m8-pg-strict | rc0；顶层1095 PASS，含子项1882 PASS/29 SKIP/0 FAIL；1包 |
| workpulse-pg-strict | rc0；顶层199 PASS，含子项326 PASS/8 SKIP/0 FAIL；1包 |
| run-build-tests | rc0；claude 1391=1379+12；codex 1391=1379+12；inventory 102；helper_profiles=2 python=27 shell=2 |
| 联系人Console浏览器 | rc0；Chromium141.0.7390.37＋WebKit26.6，生成/指令/自有目标/撤销/旧码清空/XSS |
| 相关浏览器 | Console、mobile、Feishu account、R14 sticky四套件均rc0（实际引擎见raw） |
| 撤修 | 正向PG/Hub与浏览器控制先绿，17/17红在业务断言，非编译/依赖红；source与driver_source均为acc84f98 |
| OpenSpec all strict | rc0；81 passed/0 failed；文档收尾另跑一次 |

具名SKIP及前邻原因见r691-evidence/m8-pg-strict-SKIPS.txt与workpulse-pg-strict-SKIPS.txt，不记成通过。本轮未出现失败，旧轮的失败按原来源保留。联系人真实PG/Hub/WS及异步入站流水线验证不等于真实飞书租户端已验收。

canonical-build：2026-12-01T10:48:35.173671+00:00 ～ 2026-12-01T10:58:39.688608+00:00，status_before=''，status_after=''。

m8-pg-strict：2026-12-01T10:48:35.228111+00:00 ～ 2026-12-01T10:58:55.531167+00:00，status_before='?? .esc.err\n'，status_after=''。

workpulse-pg-strict：2026-12-01T10:48:35.175222+00:00 ～ 2026-12-01T10:54:51.717353+00:00，status_before=''，status_after=''。

最终tip只在上述SOURCE后追加本换基报告/规格/原始证据，不改产品或常驻测试。精确tip、tree、ls-remote原行见交件信。全量浏览器明确交复核阶段补，本轮不将它写成已跑通过。
