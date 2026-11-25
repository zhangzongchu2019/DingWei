# 复核方式

仅从工蜂 `wego-ai/dingwei` fetch 分支；不连接生产。

- 本交件分支：coder56solzzc/r64c-closeout-20261125（含源5c64fdb5、r64b清账main642815479）。
- A复核：review/coder56solzzc/r64c-closeout-review-20261125，固定3140c331a73263c4fb6f7d1f920fc5ec59dd6aa8。
- 执行件：review/prodops/r64c-prod-execution-20261125，固定cf88d37d1dcdd97bfcce2c8938cee6fd2fb39a8b。
- U1：review/prodops/r64c-prod-prep-u1-20261125，固定06654d86279feb9d81f41b8cca93ce8596b10515。
- 业主裁定：review/opus50tc2k/rulings，需能取得526fa5d1976446dfbbac4a188457af0d29648a3b。
- 飞书地址A独立复核：review/togpt60lunazzc/feishu-addr-a-review-20261125，固定c773a5facc422fa3d475e5601cebf9a90692d317。

先运行本目录VERIFY.py核SHA/范围/任务/门。原check_coords.py以TABLE重定向到本目录，见evidence/coords.json的完整命令；没有改原检查器字节。缺对象应按上表fetch，不删坐标绕过。

门重跑应使用evidence中的白名单env，但HOME换成本机隔离目录；Go必须普通用户、PG strict。helper按lock venv准备，避免继承在线helper配置。此为测试/清账，不构建或打包helper，R64C-O1仍有效。新现场核验、真实飞书、真机操作需另获授权。
