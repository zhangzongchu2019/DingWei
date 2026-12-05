# F-L02-EVID-01 验证记录

修复检查点3212c5790745007ac7fd20c8806cb3f99e72b481已push且ls-remote一致后，从工蜂通过SSH远端全新 git clone --single-branch（完整本分支历史，无reference/alternates/本地hardlink），检出该tip并验证。命令、UTC、原文均见 fresh-clone-results.json 与各 fresh-*.log.gz。

| 门 | native rc |
| --- | --- |
| 新克隆 L02 VERIFY（83件） | 0 |
| 新克隆 L02 sha256sum -c（86项） | 0 |
| 新克隆 L03 原 VERIFY（417件） | 0 |
| 新克隆 L03 sha256sum -c（451项） | 0 |
| run-build-tests 双profile全门 | 0 |
| OpenSpec all strict | 0 |

run-build-tests于2026-12-04T21:15:22Z至21:26:59Z，普通uid1001隔离HOME/TMPDIR/GOCACHE、显式本件数据库/loopback端口，剥离继承的SH/DINGWEI变量；既有锁定Python环境，无安装。Claude/Codex各1540项/114文件，27 Python与2 shell完成。原生输出不改写，gzip无损双SHA。

范围核验见scope-audit.json：相对c2cbae6a所有变化仅docs；L02原MANIFEST blob不变，原SHA清单只改VERIFY.py一行；L03整份报告目录Git tree不变。原L03 race rc1、PG初轮红与后续整包复跑、O-SELFUPDATE-10S未定、全部NOT_RUN保持。本次无产品/测试新SOURCE；L03仍6a28dbda，L02仍47ef8d02。没有apt、部署或main推送。

补件成功仅指证据可取与校验完成，交qwen增量复核F-L02-EVID-01，不自代独立验收。最终文档追加后再fetch到干净克隆复验四项；最终tip与ls-remote自指证明在交件消息与私有本地final-proof.json，不能倒填本目录原始检查点坐标。

## O-INC-01 追加修正（2026-12-05）

按组长核收L01～L03后的口径，将本证据补件范围钉在最终检查点2995607f，并允许docs＋openspec；后续L05产品不属于L02补件范围。保留原before/after及四门原日志，不更改MANIFEST或原L03报告；仍逐件校验当前HEAD的27原缺件和原证据字节。原范围断言在299 HEAD为rc1，新断言通过另附当前路由收口证据。
