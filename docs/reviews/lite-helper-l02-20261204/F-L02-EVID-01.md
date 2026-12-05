# F-L02-EVID-01 原件补齐

在实施分支 c2cbae6aa9ab74f945ed44826a6c4d398ac3f2a1 后只追加证据。L02 SOURCE47ef8d024718d43951719347dd021f4cb55cf167、L03 SOURCE6a28dbda97cf34c3a2333f0e03be37775c4452d9与全部产品/测试文件均不改。

逐件读回 L02 原工作树27份 .log，与既有83件 MANIFEST 的 stored/raw SHA和大小均相符；86项 SHA清单原日志摘要也匹配。缺件是 *.log 忽略造成，现逐件 git add -f。原件不压缩、不修改，MANIFEST逐字不变，不删清单。6浏览器、16mutant、4strict、1entry-contract-fix，具体路径/SHA见原清单。

L02 VERIFY 的原 post-source 断言比较运行时 HEAD，在 L03/main 合并后会错误把后续已授权产品改动当作 L02 证据增量。本次只将该范围固定到已交审L02检查点4f836b667bb65dc1780a551565ea811c10b4d79c，保留原SOURCE父差、门、profile、8刀业务红等断言，并检查该锚为HEAD祖先；增加83件 Git HEAD blob逐件与磁盘相等检查。SHA256SUMS仅更新 VERIFY.py 自身摘要，其余85行不变；不以本验证宣称后续 L03 产品通过。

L03同法自查：417件 MANIFEST 与451项 SHA清单全部在Git树，且内容匹配；原 VERIFY 不改。L03原race聚合rc1、原红、O-SELFUPDATE-10S未定与既有NOT_RUN均保持，证据校验成功不将产品红改绿。

本次验收从远端全新克隆（无 --reference/本地hardlink），检出补件提交，再跑L02 VERIFY及sha256sum -c、L03原VERIFY及sha256sum -c；具体克隆坐标、命令、UTC、原始输出见后续 F-L02-EVID-01-VALIDATION 目录。新克隆通过之前不报补齐成功。无新产品/测试、安装、真实凭据、部署或main推送。
