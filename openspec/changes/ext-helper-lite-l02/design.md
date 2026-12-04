# L02实现

L02-001/002：HTTP仅允许同issuer固定metadata/register/token路径，生产HTTPS；显式test-mode只允许numeric loopback HTTP。无代理、重定向或凭据转发，响应有界严格JSON。OAuth监听先绑定127.0.0.1随机端口，回调精确host/path、state/iss/code单值，PKCE S256和verifier仅内存，一次消费，回调页只固定文本。浏览器不调用token端点。

L02-003：owner锁在登录/DCR与令牌读取前取得，0600身份文件安全持久。只有owner构造带Authorization的传输；状态响应只固定公共字段。初始expiry为快照，不冒充服务端滑动期限。

L02-004/005：external分流早于内部enrollment，stdio复用既有shim JSON-RPC骨架，四通讯工具+lite_status；任意直连IPC也白名单校验，内部工具拒绝。owner自用Transport为L04留接口，运行broker默认未装配，不开放原始Wait/ACK绕过持久层。

L02-006：生成CLI环境仅含允许字段和本地socket/profile，移除bearer值及内部/身份配置；argv和MCP配置不带bearer。真实CLI/规则屏障留L04，不以假CLI测试声称真实运行闭环。

冻结SOURCE 47ef8d024718d43951719347dd021f4cb55cf167已完本地假OAuth与隔离门，完整读数和NOT_RUN见docs/reviews/lite-helper-l02-20261204/REPORT.md；不扩大为真实身份或L04收发完成。准备包wrapper显式用/bin/sh调用，不更改L01准备文件0644约定。
