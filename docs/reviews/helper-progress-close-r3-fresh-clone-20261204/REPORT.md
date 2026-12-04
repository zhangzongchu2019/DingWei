# P2BC-R3 F-P2BC-R2-02 全新克隆与分支证据自查

仓库wego-ai/dingwei，分支coder56solzzc/delivery-backlog-p2bc-20261203。本封所查3b618c59是历史检查点；两libsecret原件已于ac40b729纳入，71880a9b已push核远端。本轮继续追加证据，产品/测试SOURCE仍36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db，不改产品/测试、原件、原清单条目或旧native读数。

## 缺件闭合

原目录 docs/reviews/helper-progress-close-r2-followup-20261204/evidence/system-dependencies/ 两原件SHA：

- libsecret-1-0.package-index.stanza：27f8437cf7f9295b358523b046a672e86cd952803bd64a05d8d85dd4081ee2b7。
- libsecret-common.package-index.stanza：9a96ad8b95f47f6149f3ea13a2e715faabceaf75d252815e7e59ccb39bf6e074。

与原登记一致并已在Git。MANIFEST272件逐字不改。本轮发现原R2 VERIFY会把后续R3/main产品增量当作旧SOURCE后范围，因此只将该范围固定到当时已交审807c3e795f8a960a653f5f6a90ebcade78e8ae62，核该锚是HEAD祖先，保留其余全部原断言；增加272件当前HEAD blob与磁盘相等检查。SHA256SUMS只更新VERIFY.py自身摘要，不删条目，不把新产品混作旧门通过。

## 全新克隆原文门

从远端SSH git clone --single-branch完整克隆到本件私有目录，无reference、alternates或本地hardlink；实测补件锚6dca6b2e98851acb674e969f32049ed0706b90b0。原R2 verifier引用togpt60独立证据174723f2e5a4da0dc9f272425cc46e514904e821，此提交不是本分支祖先，首次直接运行因缺该Git对象rc1/128；原文保留。显式 `git fetch origin 174723f2e5a4da0dc9f272425cc46e514904e821` 取其Git证据后原断言通过，未从本机对象库借对象。该fetch是复现前置，不安装系统依赖。

- 原R2 followup VERIFY（272 artifacts、依赖审计/peer可见性）：rc0。
- 原R3 VERIFY（54 artifacts、F4/F6）：rc0。
- index-followup VERIFY与main-merge VERIFY：各rc0。
- 本件历轮9个目录SHA256SUMS共2422项：全部rc0。
- 本轮OpenSpec all/strict：rc0。

命令、UTC、rc与原始输出见fresh-results.json及日志；两文件在新克隆逐件摘要再次匹配。最终文档追加后再fetch该最终tip并复验，不倒填原检查点坐标。

## 全分支日志/stanza自查及额外旧报告链

全工作树现存原始 .log/.stanza 共7220件，逐项与git ls-files及hash-object/index blob相等，缺件0；全列表all-raw-log-stanza-Git-blobs.json.gz。本件相关清单也检查.log.gz，见9目录SHA原文。这一范围不冒称全仓所有历史第三方清单的相对路径约定均一致。

额外发现初始delivery-backlog-p2bc-20261203目录REPORT.md在68280b6f由详细785报告替换为新范围索引，但SHA仍指5719旧报告，故该目录首次sha rc1仅REPORT.md一项。已从不可变5719f3bc0acb92f7fe9d3a17fcb6108f7ae7a889取回准确原文，SHA恰2869c80e...，存REPORT-5719f3bc-CHECKSUM-ORIGINAL.md并新增其原摘要条目；REPORT.md登记为当前索引正文SHA6f2f1516...。原旧哈希有准确原件可复核，不删除/抹去证据，不改报告正文。原失败、当前/旧提交与完整SHA记录见historical-report-checksum-chain.json；该目录现598项全绿。其余8目录原本匹配。

原SOURCE36ec的build、相关PG整包与原R3全96读数仍见17f17f9e/3b618c59，保持原SOURCE和NOT_RUN限制；本轮纯证据未重跑产品门，不把证据校验当新源码全量runner通过。无apt/系统变更、部署、main推送。最终核远端后只删本件clone scratch，保留证据与共享缓存/他席件。
