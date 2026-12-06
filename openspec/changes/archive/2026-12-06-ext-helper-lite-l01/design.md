# L01 安装信任实现

独立安装器由package_release从干净不可变Git对象渲染，内嵌公开发布根及package verifier/default_rules JSON函数/lite installer的同SOURCE代码；首次TOFU执行整个入口，不在验签前导入包内下载的代码。可选加固先在可信已有验证器中比较独立公告的入口摘要，匹配后才执行。

L01-001/002：默认TOFU文案双入口；已安装根只读选取，不接受同源新根替换。OpenSSL验证Ed25519，能力不足返回prerequisite_unavailable；坏签名返回signature_invalid，均不安装。

L01-003/004：签名canonical catalog后校验外层包SHA及原manifest、lite profile和平台/版本一致；安全私有目录与非符号链接文件，单实例安装锁，持久准备收据。此阶段不启动CLI/服务、不改current；完整更新激活留L07。

L01-005：renderer/package只读干净Git对象；lite附加私有路径排除；网络无代理/重定向/认证头，大小/时限上限，缺工具不补装。公开发布、真实根与Mac均分开NOT_RUN。
