# 技术决策

R68V2-001：保留两个指定输入各一个no-ff节点；原作者含40件改动，返工追加两件代码/测试与OpenSpec/证据。对照原r68逐文件比较，非文档差异只能是返工Console与其回归。

R68V2-002：按旧f38efec3批准的八文件版本同步，单提交不混入功能。新SOURCE a9b8023dfa06253d43dac7400aa3bfadcb8810ed为官方build与整门锚；后续仅本件文档/OpenSpec，最终strict独立覆盖。

R68V2-003：完整Go同时报告顶层及子项、逐条SKIP条件与双向集合；浏览器不选格、原始失败不覆盖，构建/包仅本地，四制品/包hash留证，不上传源码包或二进制。

验证证据决策（R68V2-003）：首轮Go与浏览器metadata为dirty=true但tracked diff为空且没有路径清单，原因不猜测。额外建立独立detached同SOURCE工作树，记录START及起止status完整重跑；保留首轮日志及单套诊断，不放宽断言、跳过、超时或计时参数。
