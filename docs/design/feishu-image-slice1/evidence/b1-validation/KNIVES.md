# B1 验证核心撤修刀（internal/inboundimage，官方 Go 1.22.2）

基线：go test ./internal/inboundimage/ -count=1 全绿；go vet rc0；go build rc0。

| 刀 | 改动 | 目标用例 | 结果 |
|---|---|---|---|
| K2 尺寸下限 | Validate 中 cfg.Width/Height < MinSide 改为 < 1 | TestValidateDimensionFloor | rc1（9x9/9x10/10x9/1x1 放行被断言拒）|
| K-format 格式门 | switch case 加入 image/webp | TestValidateFormatRefusals | rc1（可检测 WebP 头被放行，断言 ErrFormat 红）|
| K-parse 额外字段 | ParseImageContent 删除 len(obj)!=1 拒绝 | TestParseImageContentRefusals | rc1（extra_field/post_shape 放行被断言拒）|

每刀单独施加、跑对应用例确认红、还原后整包复绿。WebP 测试样本用 30 字节可被 http.DetectContentType 识别为 image/webp 的真实头（短于 16 字节的 RIFF 会被判 octet-stream，刀无效——已修正样本使格式刀真红）。
