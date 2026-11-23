# S-FEISHU-REPLY-ROUTE-IMPL-A REWORK-1

状态：R1 正式负测及 Q3 必红已补；最终整包读数见 GATES.json。本文仅为作者自测交件，qwen 增量验收另行进行。

## 坐标与删改

- 原受审 tip：f5b977aa50a5b05eb877c5ccffb7cce7ae5e8ee4；qwen 复核 b2f98bec532a84f851213aa16f16db54575d0d2a，唯一阻断 R1。
- O-1 产品提交：e2bace850cfdbcee9eb63a38a30e3824af150d64；仅 pg.go import crypto/hmac，并将 sameIntent 的 `a.HMAC == b.HMAC` 改为 `hmac.Equal([]byte(a.HMAC), []byte(b.HMAC))`。其它元组字段、KeyVersion 和业务路径不变。
- R1 测试提交：7f4b7966bae639f8803b12e5193242af5fd9128b；此为本轮产品／测试锚，tree 503578243d77827d0d27c595759a51a252f8abee。后续交件提交仅 docs／OpenSpec。
- 未删除原测试、断言、错误返回或日志。fr1HubJournal 增加错误／提交状态注入和调用计数；未注错时保持原 Prepare 行为。diff 中旧字段行的删除来自 gofmt 对齐。新增队列计数替身将每次 Enqueue 委托真实 bus.DBQueue／SQLite。
- 原分支只追加；不 rebase、不改迁移号／版本号，不碰 r64a 冻结分支、不推 main、不部署、不出构建件。

## R1：设计 §5.2 第 2 格

正式用例 `internal/m8/feishu_reply_route_test.go:525` TestFR1PrepareFailureNoOutboundEnqueue：

| 子格 | 注入 | 断言 |
|---|---|---|
| PG-prepare-explicit-failure | Prepare 返回空 Intent＋指定错误，prepared 记录为0 | routeToFeishu 透传同一错误；Prepare 确被调用一次；Enqueue 调用为0；真实 SQLite 出站 Dequeue 为空 |
| PG-prepare-commit-unknown | Prepare 在替身记录已提交 Intent 后，返回非空 Intent＋指定错误，prepared 记录为1 | 同样要求错误透传、零 Enqueue、SQLite 出站为空，不能因错误带已提交 Intent 而继续入队 |

每格随后仅清除故障，走相同入口、可信 AMR 原发送身份、最终正文构造和真实出站队列，须成功写一条带 FR1IntentID 的原 source ID 消息，避免「入口未命中所以负测虚绿」。PG 故障由 journal 测试替身注入，SQLite 队列是真实实现；不冒称人为断开了真实 PG 提交连接。SQLite guard latch 的正常前置写入不在「出站队列零新增」断言范围内。

Q3 只撤 `hub.go` 中 `prepareFeishuReply` 返回错误后的 return 门（条件改为 false，仍真实调用 Prepare）；不替换产品调用路径、不直接调用内部测试函数。未撤门前 rc0；撤门 rc1，两个子格均红在：

`FR1-R1 prepare error crossed outbound Enqueue: calls=1`

恢复后 rc0。每格的错误调用都会落到真实 Enqueue，因此不能以「marker 为空所以未算 FR1」逃过判据。Q3.json 附 0／1／0、执行 UTC、红句、日志 SHA；编译失败不计业务红。Q3.py 可在独立 worktree 复跑：

```sh
python3 docs/reviews/feishu-reply-route-impl-a-20261123/rework1/Q3.py --out /tmp/fr1-r1-independent
```

## O-1／O-2／O-3

O-1 已按上述单独产品提交处理；真实 PG 的 frozen-intent 冲突／同 source 幂等既有用例在本轮 feishureply 整包重跑。

O-2 仅登记后续：空正文 Prepare Text 为空，而 writer 的 messageText 可能回落原 content，导致 HMAC 冲突并隔离。现为失败关闭的可用性损失，本轮不改规范化、不新增隐式发送路径；后续需统一双方空文本规范及覆盖空文本撤修用例。

O-3 仅文档：runbook 新增「PG 不可达时的可用性代价」，明确 newplat 中 PG 不可达会暂停全部飞书出口，含 FR1 未启用／从未启用的普通消息；关闭开关不绕过权威检查。不能以删 fence／latch 或重造 unknown 为普通消息恢复吞吐。

## 门、证据及边界

Go：UID1001，隔离 HOME，新短 TMPDIR，HUB_TEST_PG_STRICT=1；完整四包 `go test -p 1 ./internal/m8 ./internal/store ./internal/feishu ./internal/feishureply -count=1 -json`。不是选 TestFR1 的局部测试。逐包 pass／skip 与 UTC 在 GATES.json，逐名 SKIP 在 SKIPS.json，原始 Go JSON 在 go.log.gz。

完整 `scripts/run-build-tests.sh` 使用锁定 Python3.12.3，隔离 HOME，剥继承 SH_／DW_／DINGWEI_／DATAD_；双 profile／Python27／shell2及真实 HTTP/IPC/PG 尾门需整体 rc0。第一轮误用 /usr/bin/python3，止于 helper 用例发现失败（四文件未收集），未执行到业务验收；helper.log.gz 单列原始失败，不与锁定解释器完整绿门混报。

OpenSpec strict 读数在 GATES.json／openspec.log.gz；本轮只改一处 PG HMAC 比较、补 Go 测试与文档，页面、helper、浏览器脚本未改。首轮全量浏览器59/0仍作原交件证据，本轮未重跑浏览器。internal/version 既有基线红项未改，本单未宣称它转绿。

真实飞书 FR1-LIVE-01／02／03 仍 SKIP，等待组长另批窗口。B／M1／群聊／helper reply 范围不变。复核脚本核证据与源码哈希，不代替 qwen 独立执行。

## 最终读数

| 门 | 结果 |
|---|---|
| m8 整包 PG strict | rc0；1713 pass／45 skip |
| store 整包 PG strict | rc0；706 pass／5 skip |
| feishu 整包 PG strict | rc0；23 pass／1 skip |
| feishureply 整包 PG strict | rc0；18 pass／0 skip |
| Q3 原门／撤门／恢复 | rc0／1／0；撤门两格均红在零 Enqueue 判据 |
| 完整 run-build-tests | rc0；双 profile 各1299/1299，Python27／shell2及真实 HTTP/IPC/PG 尾门完成 |
| OpenSpec strict | 58 passed／0 failed |

Go 执行窗口为 2026-11-23T23:09:08.967556Z～23:16:24.297575Z；PASS／SKIP 为含子测试的 Go 事件数。三次 Q3 可复跑工具起始 UTC 分别为 2026-11-23T23:10:58.219595+00:00、2026-11-23T23:11:18.642121+00:00、2026-11-23T23:11:32.178652+00:00。真实飞书未执行；本轮门绿仅供 qwen 增量复核，不能作现网 GO。

完整 helper 执行 UTC 2026-11-23T23:10:05.320033+00:00～2026-11-23T23:19:06.229758+00:00，rc0；首轮系统 Python 的发现失败独立留档，不作为最终门。
