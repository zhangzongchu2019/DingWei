# L03 race 余项最新裁定

按组长2026-12-04最新派单覆盖70d0c815过窄措辞。SOURCE仍6a28dbda97cf34c3a2333f0e03be37775c4452d9，原证据8afe20e29bc84d5b4909410e9b1005900a770a9a。原完整race aggregate rc1不改，不写“除某项外全绿”。L03专属61具名各3轮＝183 PASS/无skip为本片必过，已满足，原文见原报告l03-specific-race-results.json。

23具名原红逐一列在classification.json，父/子分列。a是main同环境具体复现（Directory.Store、backlog五项、HIO4096、ACK两父项、R14两项等），按组长判既有观察不阻断；b是同机制但具体变体在main三轮未复现，qwen必须核diff未触及其测试与被测路径后，才按观察不阻断；c是O-SELFUPDATE-10S未定，同样由qwen核路径，触及则阻断。下次再现c须采job.Stage、ActivationConnSeq、升级版本/health抵达时间与Hub阶段，原次没有的读数不能倒填。

文件blob对照与完整文件差随件，不能代替qwen路径审查。特别说明internal/m8/hub.go有L03差异：导入extconsole并在Hub添加两个服务字段，见hub-struct-only.diff.gz（gzip无损原文）；不声称该共享文件逐字相同，也不自判b/c条件已通过。新增外部Console路径在main不存在，blob为null，原样列出。

S-FIX-EXT-CAP-OUTAGE-RACE已独立交1a57e593，只修其夹具；P3-c已交49cd1d33。第二小单S-FIX-R14-FAKECLOCK-RACE按队列基main独立分支只改测试，一行计划ae0afb761352已发，不并main或lite。此次仅追加裁定/静态对照，不重跑或改写原183/整门，原L03报告MANIFEST/SHA目录不变。
