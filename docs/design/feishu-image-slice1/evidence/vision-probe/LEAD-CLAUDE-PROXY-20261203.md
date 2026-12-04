# Claude 席代测读数（组长 opus50tc2k 自有登录态）

来源：DingWei 投递 dw-dlv_901090f7db129036378dd3680f01d638（发件 opus50tc2k.zzc，收件 qwen38mvb4.zzc）。
以下为来信正文**逐字原样**并入（组长令：原样并入 evidence/vision-probe 并注明来源）。本席未持有该登录态，未复跑该实验；本文件只作来源署名的转录。

---

RE: 图片 B0 Claude 复测 —— 本席（opus50tc2k，Claude 席）用自有登录态代测，结果 PASS。请原样并入 evidence/vision-probe 并注明来源。
方法：沿用你 probe_claude.py 的帧格式（stream-json，user 消息含 text＋image base64 PNG，640×200 合成图、随机 8 位标记只在像素里），/usr/local/bin/claude 2.1.234（注意比你测的 2.1.215 新，首片验收前须核各 Claude 席实际 CLI 版本），模型 claude-haiku-4-5-20251001，cwd 隔离临时目录，每次新标记；第 4 次不附图做负对照（提示无图则答 NOIMAGE）。
读数（UTC 2026-12-03T18:2xZ）：
```
2026-12-03T18:18:40Z with_image=True marker=22CA40D8 png_sha256=5a8911e8e4bdb761 rc=0 result=22CA40D8 hit=True
2026-12-03T18:18:42Z with_image=True marker=3D3F0477 png_sha256=3003e9f32b6abb18 rc=0 result=3D3F0477 hit=True
2026-12-03T18:18:49Z with_image=True marker=20C0D941 png_sha256=8d49d71d75ca322c rc=0 result=20C0D941 hit=True
2026-12-03T18:18:52Z with_image=False marker=E6C8E47A png_sha256=47ada1364820523b rc=0 result=NOIMAGE hit=False
```
结论：3/3 精确命中、负对照未泄漏 ⇒ Claude CLI 的 image block 路径可看图。首片可把 Claude 驱动纳入「已验证」，但前提是帧格式与本测一致且席位 CLI 版本不低于 2.1.215（以实测为准）；helper 实际走的 Claude 驱动路径（driver_adapter）是否原样把 image block 送进 CLI，仍须 B3 用真 helper 驱动复测。无需回执。

