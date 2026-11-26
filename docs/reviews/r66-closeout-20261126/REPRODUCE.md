# 复跑

在冻结B分支独立检出，先fetch A报告、r66源/集成、以及TABLE里引用的历史证据ref（源只走Git，不用文件服务），确保git cat-file可取。运行 `python3 docs/reviews/r66-closeout-20261126/VERIFY.py` 与两个check_coords入口。规范环境完整命令/白名单见 evidence/go-all.json、helper-all.json、strict-delivery.json、coords-final.json；锁venv/官方Go位置需按本机准备并记录来源，不复用在线helper凭据或HOME。

证据缺失就补fetch相应精确commit/ref，不改表/解析器绕过；PG缺服务则先补测试环境，不设skip_ok跳过。按runbook执行第1～3步不授权main、镜像、部署或生产读取。SHA256SUMS包括原始日志/摘要/核验脚本。当前没有归档eligible项，因此不执行archive；不能为得到归档名单而先勾业务未完成项。
