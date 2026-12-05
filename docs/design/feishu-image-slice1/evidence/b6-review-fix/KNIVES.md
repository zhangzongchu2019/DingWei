# B6 自加刀（两把，字节级快照恢复，不用 git checkout）

## K-B6-LEAK（红在具名业务断言）
- 目标：internal/m8/feishu_inbound_image.go:435 描述符构造。
- 替换（count==1 断言）：`ManifestSHA: cur.ManifestSHA, AssetID: cur.AssetSHA,` → `ManifestSHA: cur.ManifestSHA, AssetID: cur.FileID,`
- 运行：run-knife-leak.sh（先红后恢复绿，单测 TestFeishuImageSlice1EnvelopeIDMatchesTextConvention，PG strict）。
- 读数 knifeE.log：RED rc1，红在 `IMAGE_ENVELOPE_EXPOSES_SENSITIVE_FIELD "0928bdef…"`（FileID 摘要）；RESTORE rc0。

## K-B6-ID（结构性依赖证据；红在 waitState 超时，如实记录）
- 目标：internal/m8/feishu_inbound_image.go:497。
- 替换（count==1 断言）：`ID: cur.MessageID, FeishuMsgID: cur.MessageID,` → `ID: "opaque_" + cur.MessageID, FeishuMsgID: cur.MessageID,`
- 运行：run-knife-id.sh（单测同上）。
- 读数 knife.log：rc1，红在 `condition not met before timeout (10s): binding state dispatched` —— feishuImageExistingDelivery 按 cur.MessageID==SourceMessageID 回查（feishu_inbound_image.go:468-480），改 ID 即绑定无法 dispatched。证明原始 MessageID 约定被图片路径结构性依赖，不透明化须平台级另单（O-FEISHU-MSGID-IN-ENVELOPE）。
- 恢复：cp 快照回原路径；focused 全套复绿见 focus.log（TestFeishuImageSlice1* rc0）。

## 环境
run-focus.sh／run-gates.sh 内 env -i 剥继承 SH_／DINGWEI_，PG strict（HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、PGTEST_BIN 共享缓存包装器）、短 TMPDIR、GOMAXPROCS=2、官方 Go 1.22.2（/usr/bin/go）。
