# 实施验收与完整门计划

下列均为待实施，不是本设计阶段已跑绿。每项正式正向、负向及撤修刀必须报原句、rc、测试名、命令、source commit、UTC；撤修目标替换次数≥1且恢复绿，不能空转。刀只在隔离副本，不推受审分支。

| 固定需求 | 必须过的正反例 | 撤修必红点 |
|---|---|---|
| FRB-001 能力 | 新旧双向、cap独立Agent目录、nonce/WS换代、代理不假确认 | 接受伪cap或把custody ID当msg_id |
| FRB-002 身份与K | 跨sender/owner/同名重建/撤权/伪From、同source跨sender各独立job；伪相同client摘要但改Body、跨语言JSON边界向量 | 查询越权或全局source覆盖 |
| FRB-003 准入 | 并发同K相同/冲突、preparing crash、PGPrepare明确失败/提交不明、SQLite原子入队失败；AMR不重复 | 删Prepare返回守卫或journal/queue原子性 |
| FRB-004 单次物理 | 超时、API收但断包、Fail/租约/RecoverProcessing/重启/双worker；SDK dial/token/bodylost HTTP计数；无外部二次API | 删sending持久CAS或unknown禁止重发 |
| FRB-005 真结果 | 空ID拒确认、API→commit→receipt顺序、Ack失败、FR1 PG完成失败、B commit失败仅写重试、cachedFR1补证 | 提前receipt或API重复补偿 |
| FRB-006 helper | 本地fence事务、pending先注册、早到回执、迟到/错nonce/旧WS/control不入模型、PY310 ACTIVE_UNLOCK/LOCK_EXIT/嵌套cancel现有用例 | 忽略generation或吞CancelledError |
| FRB-007 查询与CLI | 断线重认证、重启、IPC丢回执、--status仅查；CLI rc0/1/2严格与MCP一致；超时不捏造Hub接受 | query触发Send或checked_outcome放宽成sent布尔 |
| FRB-008 容量/迁移 | 五列老helper回退、旁表恢复、旧unknown不自动绑定、fence满额原ID还可查；新/升级/失败/重复迁移 | 改旧表列数或满额淘汰unknown |
| FRB-009 运维 | native与代理域、正文/open_id/union_id/token canary禁泄漏断言、旧Hub回退隔离Bjob、双快照残余风险；FR1/HMAC/AMR/A头不退 | 旧Claim重新取到Bjob或日志含密钥/正文 |
| FRB-010 测量 | 每故障点独立N/U/API次数，正常≥10000样本、窗口分位/上界；零重复API | 故障分母混算、删关键故障样本仍报达标 |

## 门计划与证据

- UID1001，env allowlist：隔离HOME、短TMPDIR、TZ=UTC、lock venv前置、Go官方工具链readlink核、HUB_TEST_PG_STRICT=1/HUB_TEST_PG_SKIP_OK=0；不继承SH_*/DINGWEI_*或线上DB路径。
- 完整 `sh scripts/run-build-tests.sh` 双profile；inventory/entrypoints合并清单与逐文件缺项负测保持，不只跑个别Python文件。Python真3.10与3.12跑外发/状态/生命周期；3.9只有已明确支持时另列，不能假装其真解释器已跑。
- 八包 `cmd/workpulse internal/changeflow internal/coordinatereview internal/specconfirm internal/specread internal/taskdispatch internal/store internal/m8` 整包PG strict，另 `internal/version internal/feishu internal/feishureply internal/bus` 全包；报pass/fail/skip逐名及理由。D-B01先获核才能修helper-freeze门，不把其必红标既有忽略。
- 全量 tools/run-browser-regressions.py 不选格：规范Chromium与真WebKit正式腿；PWA+renderer热修、MOBILE-2、未知条目、本人账号页保持。必须区分runner正式WebKit套件与硬替引擎的诊断兼容格，不把“只跑正式两腿”冒称所有旧格都原生双引擎绿。新增UI才加注册格，无UI不凭空改页面。
- OpenSpec1.16.0 validate --all --strict 0失败；check_coords 0缺；任务只勾实际已完成。
- 新库／r64b及r64c账本升级／重复启动／Hub及helper回退临时库实测，oldwriter不能复活Bjob；迁移号实施前重核。
- 每条保护至少一刀，重点删journal CAS、接受queued当sent、query重投、错nonce接受、身份同名替代、API后先receipt、改fence列数、旧worker回退重放。全部刀恢复后绿。
- 真飞书 FB-B-LIVE-01（原生API接受与持久结果）、02（重连status）、03（同ID无重复）：本阶段及未获授权前均具名SKIP，理由=组长另定真实发送窗口；不向业主地址试信。新版helper三席安装/升级均SKIP=正式件稳定且另获令；不是实现已验收。
- 不在本设计构建/上传制品、不抬版本。实现阶段结束报告精确tip/tree/lsremote、所有门原始.log强制纳入Git并SHA256SUMS、故障窗口与unknown比例后交独立复核。

## 删除面计划

原Agent outbox恢复与reason/internal_error+error_type、Python3.10 timeout后果层生命周期、锁撤权与generation守卫、原业务meta/AMR、FR1 PG守卫/回放/权限、逐文件负测及锁哈希断言全部保留。新增外发成功形状只用于显式协商的B；不泛化accepted/sent布尔。若D-B01调整旧Hub-only测试，必须逐行登记改/删/增断言并给新负测，不以文件移走隐藏删除。
