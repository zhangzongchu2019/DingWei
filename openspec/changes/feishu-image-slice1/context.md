# 来源、基线与依赖

## 已读取的固定输入

- 产品基线 main 1d5941bc690182d7c54250833e665229f9614cb5；代码行号均指此提交。
- 冻结设计 a8db63c8（coder56solzzc/feishu-inbound-image-design-20261202，docs/design/feishu-inbound-image/DESIGN.md）。
- 复核 b3194642（review/togpt60lunazzc/feishu-image-design-review-20261202，含首片收窄建议）。
- 裁定 ㊿-补245（业主 P1、三工作日）、㊿-补255 a4ffbe04（D2～D4 建议 A）。
- 派单 dw-dlv_f41bdf65c0c7ff493f1776df58230200。

## 代码位置

- 校验核心 internal/inboundimage/image.go（ParseImageContent/Validate/Manifest/AssetSHA）。
- 私有存储 internal/fileservice/feishu_media.go（FeishuMediaHandler store/read、DeleteExpiredFeishuMedia）。
- 取图器 internal/feishu/resourcedownload.go（ResourceDownloader.DownloadImage）。
- 绑定表 internal/identity/feishu_inbound_media.go/.sql、internal/store/migrate/migrations/0125_feishu_inbound_media.sql。
- 入站主链 internal/feishu/feishu.go（OnP2MessageReceiveV1/messageFromEvent/normalizeContent）、internal/worker/schedule_worker.go（extractText）、internal/m8/hub.go（Dispatch/routeToSession）。

## 环境

- 官方 Go 1.22.2；PG strict 用 pgtest 隔离临时库、剥继承 SH_/DINGWEI_、隔离 HOME、短 TMPDIR。
- 看图实测：codex 0.173.0 app-server（本席 is3 登录态）；claude 2.1.215 本席 Not logged in。

## 依赖

- 飞书 SDK larksuite/oapi-sdk-go/v3@v3.9.7（MessageResource.Get 先缓冲 RawBody，须有界读取）。
- 迁移号 0125（下一可用，组长登记）。
