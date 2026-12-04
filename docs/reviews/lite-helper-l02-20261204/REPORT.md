# lite L02 OAuth、唯一owner与external隔离检查点

状态：本片实现与本席测试门完成，交组长指派独立复核；不自作产品验收PASS。L01父`9cac76835a5430a2ac5e752487389c2114082776`已核收，qwen独立复核待回，意见只追加。分支`coder56solzzc/lite-helper-impl-20261204`，SOURCE **`47ef8d024718d43951719347dd021f4cb55cf167`**，tree `cb6d919722e62ba60d1288c1bfb8867ed515fb26`；之后仅docs/OpenSpec写回。冻结设计33775b52与8片核准计划为依据。main当前仍1d5941bc，不含r71结项29657998，未merge旧main；后续在实施分支追加merge。

## 实现与边界

- 固定现有四scope、issuer与/mcp resource，使用既有metadata、public DCR none、code/S256，端点同源且固定，无代理/重定向；不新增Hub接口或SQL。原有HTTP基础上独立lite客户端，只用本地假提供者实际验证。
- owner锁先于DCR与身份读取；身份0600、目录0700，拒符号链接/多硬链/错owner/错mode；verifier只存内存。令牌初始expiry不冒充服务端15天滑动租约，公共状态not_verified，未声称在线续期。文件权限不是同UID恶意进程隔离。
- numeric loopback随机端口与精确随机Host/path，state/iss/code单值匹配、一次消费、取消/期限；浏览器只见challenge/code/state，token交换只在owner。HTTP与IPC有大小和超时边界；错误固定码，不回显异常或远端body。
- external在内部配对及各desktop hook之前分流，默认internal保留。复用stdio shim骨架，shim与IPC分别白名单，只开四通讯工具+lite_status；子环境采用允许清单，MCP配置无bearer/令牌文件参数，反射bearer响应被拒。
- **L04尚未装配：运行broker处理器为空，四通讯工具均component_not_ready，不启动CLI，不直接消费Hub Wait/ACK，不绕过落盘/received/FIFO/规则屏障。** 测试注入固定本地假transport只证实Authorization归owner，不构成真实收发完成。
- lite包加run-lite.sh，固定external并选factory；L01最小夹具同步，internal包默认不输出该wrapper。准备文件仍0644，安装后用`/bin/sh <明确版本>/run-lite.sh`调用；不改current，不走内部更新入口。原__main__保持；失败返回码只在external分流SystemExit传播，version最先无环境读取，config.execution_profile只选非凭据profile，身份子环境走env_snapshot单入口。库存111→114并明确要求三新套件；双引擎browser两槽已注册，无新override变量。文件清单见evidence/SOURCE.json；使用说明docs/lite/IDENTITY.md。

## 门与原始读数

| 门 | 原始结果 |
| --- | --- |
| 完整 `bash scripts/run-build-tests.sh` | SOURCE `47ef8d024718d43951719347dd021f4cb55cf167`，rc0，2026-12-04T13:37:31.753084+00:00 至 2026-12-04T13:49:18.008441+00:00；claude/codex各1540/1540，114文件；后续Python/shell全门见canonical.log.gz，无只跑Go替代 |
| OpenSpec pinned1.16.0 strict all | rc0，94 passed/0 failed；strict.log及RUN.json |
| L01+L02定向恢复对照 | 43项rc0；focused-restored.log及RUN.json |
| Chrome实际导航 | 5项rc0：正常、错state、错issuer、取消、错路径；正常后重复回调409；浏览器token请求0、非loopback请求0 |
| WebKit实际导航 | 同5项rc0，实际WebKit26.6；不安装依赖 |
| 实际SOURCE包 | lite profile，89个payload文件，manifest/source/tree/私有路径核对；隔离HOME里`/bin/sh run-lite.sh`状态/MCP配置/version各rc0，无bearer输出；仅合成身份，不接真实服务 |

第一轮定向43项rc1原样保留focused-first.log：明确拒绝虽返回1，但旧__main__调用忽略返回值导致进程rc0，测试在assertNotEqual(rc,0)红；曾改为SystemExit(main())定位后，最终SOURCE保持原__main__并在external分流SystemExit传播，后续43/0及完整双profile绿。首轮未提交工作区读数，不冒充冻结SOURCE。冻结前browser-first与focused-second/prefreeze也保留，最终读数有SOURCE/UTC/命令/干净状态单独记录。首个完整门28cd9fb3 rc1（source1-canonical.log.gz）：两profile各1540，均4红，原version/hook/local-profile入口不读enrollment测试及env单入口测试失败；原有四项测试未改，追加修复47ef8d02后12项相关定向rc0，再完整重跑通过。第一次strict与build仓储闸临时文件重叠而status_after非空（strict-overlapping-gate），rc0原样保留，闸完后干净状态重跑strict0；不冒充源码变更。

## 撤修刀

独立副本从同SOURCE的Git跟踪文件生成；不修改在跑完整门的工作树。刀的逐字改动、命令、UTC与具名断言见mutation-results.json及各RUN/log；8把均rc1，且为FAILED(failures=1)，无启动/导入错误充数；恢复SOURCE43项rc0。

| 刀 | 具名断言 | 结果 |
| --- | --- | --- |
| owner-lock | `L02_SECOND_OWNER_MUST_STOP_BEFORE_DCR` | rc1，单个具名业务断言红 |
| state-binding | `L02_UNBOUND_CALLBACK_MUST_NOT_ACCEPT` | rc1，单个具名业务断言红 |
| issuer-binding | `L02_UNBOUND_CALLBACK_MUST_NOT_ACCEPT` | rc1，单个具名业务断言红 |
| pkce | `L02_CODE_S256_MUST_COMPLETE` | rc1，单个具名业务断言红 |
| identity-mode | `L02_IDENTITY_MUST_BE_PRIVATE` | rc1，单个具名业务断言红 |
| child-bearer | `L02_CHILD_MUST_NEVER_RECEIVE_BEARER` | rc1，单个具名业务断言红 |
| shim-whitelist | `L02_SHIM_INTERNAL_CALLS_ZERO` | rc1，单个具名业务断言红 |
| ipc-whitelist | `L02_IPC_INTERNAL_SIDE_EFFECTS_ZERO` | rc1，单个具名业务断言红 |

child-bearer刀同时撤环境值过滤和最终反射保护，验证二者都失守时测试阻断；其合成字符串是固定公开测试值，不是实际席位凭据。两层工具刀分别走shim spy及越过shim直连UDS，副作用必须为0。

## NOT_RUN 与后续

真实飞书/OAuth/公开服务、新凭据、真实CLI启动、会话表/PG迁移(L03)、持久化收件/ACK与规则屏障(L04)、资源工具(L06)、完整升级/激活/健康回退(L07)、全量浏览器runner及收口(L08)、真实Mac均NOT_RUN；Windows不支持。无服务端/SQL改动，本片不跑PG整包，不以已有build夹具称新功能PG验收。未装系统或Python包、未部署、未并main。L03写迁移前另报号并等确认，0126尚未占用。L01 qwen反馈只追加修复。

## 复核方式与证据

`python3 docs/reviews/lite-helper-l02-20261204/VERIFY.py`及`(cd docs/reviews/lite-helper-l02-20261204 && sha256sum -c SHA256SUMS)`。gzip只为存储，MANIFEST同时核存储与解压原文SHA/字节数；env.json不入库。证据传递仅本Git分支。门前df原文分门记录；scratch在交结论push+ls-remote一致后才删，本在办工作树、证据、共享缓存保留。

文档收口后再次OpenSpec strict all rc0（94/0），见final-docs-strict；--version无环境读取的公共信息例外已写入L02-004，未知profile正常操作仍拒绝。

## 推送后本片盘位收口

首个检查点 `31eeacf884e69db6d279b65ce0f0087b068ded95` 已push且ls-remote一致后，本席仅删除L02 scratch `/data/ai-dev-data/c56-lite-l02-scratch`，668982390字节，进程cwd占用0；在办worktree保留。按本片口径（worktree+scratch）占用由1851645101降至1182664265字节（证据目录另保留）；不将此局部口径冒称全席所有历史文件用量。清前/清后df原文与删除清单在evidence/scratch-cleanup.json。

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1030012837888 281856819200  79% /
overlay        1373754650624 1030012837888 281856819200  79% /
/dev/vda3       474918653952  223535788032 231961427968  50% /data/ai-dev-data
```
