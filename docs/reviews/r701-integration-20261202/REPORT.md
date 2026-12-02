# R70.1 集成候选交件

作者：coder56solzzc；本件为自测候选，独立复核及发布由组长另派。

## 坐标与范围

- 分支：`coder56solzzc/r701-integration-20261202`；SOURCE：`b8f440c39ef91dd6362839ec9bcbf96afa8fca80`；tree：`b57096c2d97798d9d07368ea2712ea082344c129`；版本 0.2.3.55。
- 基线：`74bd0fbf08bdbfb7a8ab0f4f8d5832af772a52ec`。仅依序 no-ff 合入确认码 TTL 1h `f61384274e3f3d43cbdc02c8a12996c08a37a076`（qwen PASS `47478b0cecaa87f7f3d9dc4e65ba836724ba26b1`）与 DEF-R691B-001 `7b9bc84a497184ae33ac7e35d88f2b5067cd2486`（togpt60 PASS `a7b4323ee38975489c7feb537650675b409dd8d1`）。两个 merge 均无冲突，完整 parents 见 evidence/MERGES.json。复核 ref 分别为 `review/qwen38mvb4/contact-code-ttl-1h-review-20261202`、`review/togpt60/def-r691b-001-20261201`；仓库 `ssh://git@git.code.tencent.com/wego-ai/dingwei.git`。
- 孤立审计提交 `a5405bd401f15ae491e4c943a6cb975a7cbb5d53` 只改 helper_0233_test.go，只新增 tests/test_delivery_status.py 路径并引 a7b4323e。独立版本提交 `f44b398321c16d080f731d7c6e84bd8ce941e7a4` 改标准八文件，lastReleased 为 0.2.3.54；不改锁文件。
- 明确排除显示名 c8046371、注销命令 0dd4b352。没有改 main、prodops 脚本或现网。
- TTL 使用 identity.ContactInviteTTL 共用 60 分钟常量，61 分钟拒绝，一次性不变。每 owner 20 上限仍计全部尚未到期码（含已用码，跨 Agent/bot）；旧码保留已存 Expires，不追溯延长。
- DEF 只修兼容 MCP send 的受理回执转换；query_status 只补 inbox_lag，不覆盖状态。其余 88 个 SessionHelper 方法 AST 与 r70 相同；已审产品 blob 一致性见 evidence/SOURCE.json。
- SQL、迁移、go.mod/go.sum 无改动；沿用 PG 25、应用 SQLite 84、history 2。没有新增配置键，默认规则继续保持关闭。

## 完整门

所有正常门均为同一 SOURCE 的干净工作树；显式 SOURCE_COMMIT；普通 UID1001、官方 Go1.22.2、锁定 Python，剥继承 SH_／DINGWEI_，显式隔离 HOME、WP_DB_PATH／ADDR／INTERNAL_ADDR、短 TMPDIR。每门 df、开始结束、命令、输入 diff、清洁状态见 evidence/gates。未改测试标准或套件选择。

| 门 | rc | UTC 起止 |
|---|---:|---|
| source/build | 0 | 2026-12-02T07:45:53.365927+00:00 → 2026-12-02T07:55:54.579052+00:00 |
| source/helper-package | 0 | 2026-12-02T07:55:54.633181+00:00 → 2026-12-02T07:55:55.365057+00:00 |
| source/pg-full | 0 | 2026-12-02T07:55:55.418768+00:00 → 2026-12-02T08:10:30.157160+00:00 |
| source/browser-full | 0 | 2026-12-02T07:55:55.418810+00:00 → 2026-12-02T08:38:50.647456+00:00 |
| source/openspec | 0 | 2026-12-02T07:40:51.228780+00:00 → 2026-12-02T07:40:52.703800+00:00 |
| targeted/group-reply-locked-python | 0 | 2026-12-02T07:40:46.894137+00:00 → 2026-12-02T07:41:22.661635+00:00 |
| targeted/allowlist-and-version | 0 | 2026-12-02T07:40:47.869725+00:00 → 2026-12-02T07:40:51.175148+00:00 |

构建原始汇总：

```text
HELPER_INVENTORY_OK files=109
HELPER_GATE_START profiles=claude,codex python=/tmp/coder-0232-locked-venv/bin/python3
HELPER_GATE_PROFILE selected=claude actual_SH_DRIVER=claude
HELPER_EXPECTED_CASES=1485
HELPER_SUITE python=/tmp/coder-0232-locked-venv/bin/python3 version=3.12.3 driver=claude pattern=test_*.py
HELPER_SUITE_PROFILE selected=claude actual_SH_DRIVER=claude
HELPER_GATE_RESULT {"actual": 1485, "actual_SH_DRIVER": "claude", "expected": 1485, "files": 109, "groups": [1473, 12], "profile": "claude", "rc": 0}
HELPER_GATE_PROFILE selected=codex actual_SH_DRIVER=codex
HELPER_EXPECTED_CASES=1485
HELPER_SUITE python=/tmp/coder-0232-locked-venv/bin/python3 version=3.12.3 driver=codex pattern=test_*.py
HELPER_SUITE_PROFILE selected=codex actual_SH_DRIVER=codex
HELPER_GATE_RESULT {"actual": 1485, "actual_SH_DRIVER": "codex", "expected": 1485, "files": 109, "groups": [1473, 12], "profile": "codex", "rc": 0}
```

build.sh 前置完整 run-build-tests：helper 两 profile 各 1485/1485，通过2970、失败0、跳过0；额外 Python 27 文件共319例，通过319、失败0、跳过0；shell 2文件均通过。明细见 evidence/BUILD-OTHER-COUNTS.json 与原始 raw.log.gz。

PG 两包计数（顶层测试、子测试与包数分别计）：

```json
{
  "packages": {
    "pass": 2,
    "fail": 0,
    "skip": 0
  },
  "top_tests": {
    "pass": 1312,
    "fail": 0,
    "skip": 17
  },
  "subtests": {
    "pass": 936,
    "fail": 0,
    "skip": 15
  }
}
```

每个 SKIP 的原始原因见 [SKIPS.md](SKIPS.md)，未以 SKIP 代替 TestGroupReplyMCP。锁定 Python 的该测试先连续 3 次通过，并在整包门再次实际通过；DEF 旧红不再豁免。

全量浏览器 runner 无筛选、无加速，92/92 套件 rc0，双引擎 Chromium＋WebKit；receipt 的 commit_sha 为 SOURCE，原始 receipt 见 evidence/gates/source/browser-full/raw.log.gz 与 evidence/GATE-SUMMARY.json。OpenSpec 1.16.0 strict 92/0。

## 撤修

两把集成撤修在固定 SOURCE 上临时改工作树，均失败于业务断言，之后恢复并验证干净：

1. 撤掉 DEF 回执修复：TestGroupReplyMCP 红在 group_reply_test.go:119 actual MCP send failed。
2. 恢复 15 分钟生成逻辑：TestContactInviteConsoleOneHourAndRobotPG 红在 CCTTL_CONSOLE_EXACT_60。

保留 START/RUN、INPUT.diff、原始输出；预期撤修 rc1 不计作正常门失败。原件各自更多撤修由上述独立 PASS 记录覆盖。

## 制品与切换边界

四件由同一 SOURCE 的 build.sh 生成；go version -m 均为 go1.22.2。clean RUN 与 build.sh commit 输出固定 SOURCE，无 dirty 构建。workpulse/fcs 实际含 SOURCE；file-service/nodeagent 未引用 version.Commit，因此链接器不保留该字段，来源以构建链证据证明。初版本地元数据核验脚本误认为 go version -m 会打印链接参数，断言失败后已纠正，原错误与归因见 evidence/ARTIFACT-CHECK-NOTE.txt；产品与门未改。仅本机制包，未上传。

| 制品 | bytes | SHA256 |
|---|---:|---|
| workpulse | 44753048 | `070bb88edb1130d3f64dd59548277fd2b26f9aaf730dd800fb97ff61f5d2cd34` |
| fcs | 15634584 | `0f2364c789728b7c1c5973931db34eae6a2148f2d29873fd5754b40a8260385d` |
| file-service | 9420952 | `48ab19a1f2dadfd02998e192d26b6a43564a9fc314df1138886a41f129957ec5` |
| nodeagent | 6099096 | `5c109171a5e6ae90b3a78605e1742304643c5130a55dd03999fc379e91223479` |
| r701-helper-0.2.3.55-b8f440c3.tar.gz | 340572 | `2c34e50103935f8c929f0eff4e3a1abb576e7eb33a46d661b9a758873cd92d45` |

helper manifest commit/tree 与 SOURCE 完全一致，版本 .55，lock SHA `5ef8d5815239c3e165ae6ede14559fb545cce4f59cc144f49e20d8162453d2a0`；package_release.verify 已复核白名单、每文件哈希、路径排除，不含凭据/env/私态。Git 只提交复核证据（日志、元数据与本机取证脚本），不提交二进制或升级包。

View service 与 renderer 均与 r70 逐字节相同（evidence/VIEW-COMPAT.json），无需更换 View。Hub/helper .55 沿用 r70 接口与迁移；发布、helper 登记及升级另行由组长/运维授权。本候选不代替独立复核或 GO。

## 证据与冻结

原始日志为 gzip（mtime=0），解压即完整日志；每门保留真实返回码与 df。SHA256SUMS 覆盖本报告、SKIP 清单及证据。SOURCE 后仅允许文档证据尾提交，交件回信另报最终 tip 与 ls-remote 原行。分支交件后冻结，若复核返工只追加，不改写。

复现环境由 evidence/gate-runner.py 的显式 allowlist 给出（完整门实际使用版本）：HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0，锁定 Python 与官方 Go 路径，显式隔离 HOME/WP/TMPDIR；不继承生产凭据。full-pipeline.py 记录构建后启动两整门的顺序，integration-cuts.py 记录撤修与 finally 恢复。

证据文档提交 `7daacae4171749cd8b75d288f2c98eaaf9e21a82` 干净树再次 strict 92/0（evidence/gates/docs/openspec）。本地证据目录 source/build 命中 Git 忽略规则的六文件已显式 git add -f；最终逐文件核 Git blob 与 SHA 清单一致，不依赖本地未入库文件。

首轮完整证据已于 2026-12-02T08:42:15Z 推送并核远端 tip b20c61455b4dd44ab9890c2ac6abfbafe19a231f，一致原行见 evidence/FIRST-PUSH.json；其后只追加本冻结记录及可复跑的 evidence/final-verify.py。最终tip、tree和ls-remote原行以交件回执为准；SOURCE保持b8f440c3。
