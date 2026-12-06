#!/usr/bin/env python3
"""r72 closeout reconciliation: annotate checked tasks with evidence coords,
flip tasks with verified independent PASS, append handoff for un-archived changes,
append TABLE.md rows for check_coords.py. Additive only; no history rewritten."""
import json, re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
CH = ROOT / "openspec/changes"
REL = "5fec7fa5335bbe4102f62d6ae7b31f7502422e29"
SRC = "a73d2715c010f4ae8b0df18314b7e9773056bfa1"
PREV = "c3423c47eb96ea5a8cce83d4105c3cddf7793b6c"
RUL = "e8bb0157d6ba9daa1f52b0553235e3c746c2ae07"
R72INT = f"docs/reviews/r72-integration-20261205/REPORT.md @ {REL}"
LITE_REV = ("docs/reviews/lite-l01-l02-review-20261204/REVIEW.md", "c2888284cc25794846cbc40085e264091f2524b0")
K1_REV = ("docs/reviews/kb-k1-review-20261126/REVIEW.md", "4b22472bab9bb08e65bf0339e8f88213992de679")
K2_REV = ("docs/reviews/kb-poc-k2-review-20261129/REPORT.md", "d47646ca15a69271c133ac8a150306c8c2e1fe11")
K3_REV = ("docs/reviews/kb-k3-review-20261202/REPORT.md", "c8f01b49058138f04b8cc33f8f0085c6f24e649f")
K4_REV = ("docs/reviews/kb-k4-review-20261202/REPORT.md", "c2ff69825fe32f7261ceebef645b5c8b5e89e883")
B4_SRC = "58a1c3d7e9c78e91616c932711f869a07445ed96"
B4_REV = ("docs/reviews/kb-phase1-b4-r2-independent-k31t2075-20261205/REPORT.md", "62026fcab69e81501678f76bcffec7e39ba3c1d4")

def coord(path, sha):
    return f"{path} @ {sha}"

# archivable: delivery report path (in release tree), optional review (path, sha),
# flips {task_id: extra_note}, closing review sentence
ARCH = {
 "delivery-backlog-p2bc": dict(
   delivery="docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md", review=None, flips={},
   sentence="P2b＋P2c 独立复核 k31t2075 PASS 3ab20473；P2d-a＋b 组合 coder56solzzc PASS 535277b8；r72 去重修复 c96ff1ba 复核 PASS ba3cc9a3（坐标均见 r72 集成报告第1节）。"),
 "ext-helper-lite-l01": dict(
   delivery="docs/reviews/lite-helper-l01-20261204/REPORT.md", review=LITE_REV, flips={},
   sentence="L01～L03 合并独立复核（qwen38mvb4）PASS c2888284；F-L02-EVID-01 补件在 2995607f 增量核闭合。"),
 "ext-helper-lite-l02": dict(
   delivery="docs/reviews/lite-helper-l02-20261204/REPORT.md", review=LITE_REV, flips={},
   sentence="L01～L03 合并独立复核（qwen38mvb4）PASS c2888284；F-L02-EVID-01 补件在 2995607f 增量核闭合。"),
 "ext-helper-lite-l03": dict(
   delivery="docs/reviews/lite-helper-l03-20261204/REPORT.md", review=LITE_REV, flips={},
   sentence="L01～L03 合并独立复核（qwen38mvb4）PASS c2888284；race 原红 a/b/c 分类按组长口径核路径，产品 SOURCE 6a28dbda。"),
 "helper-progress-close": dict(
   delivery="docs/reviews/helper-progress-close-r3-20261204/REPORT.md", review=None, flips={},
   sentence="P2BC-R3 与 main 合并门见 docs/reviews/p2bc-r3-main-merge-20261204/REPORT.md；随 r72 集成门与现网验收放行。"),
 "kb-poc-k1": dict(
   delivery="docs/reviews/kb-poc-k1-complete-20261126/REPORT.md", review=K1_REV,
   flips={"T-09": "独立复核（qwen38mvb4）PASS，无阻断项"},
   sentence="独立复核（qwen38mvb4）PASS 4b22472b；K4 报告独立证据表同录（evidence/independent/K1-REPORT.md）。"),
 "kb-poc-k2": dict(
   delivery="docs/reviews/kb-poc-k2-20261128/REPORT.md", review=K2_REV,
   flips={"T-06": "别席独立复核（togpt60lunazzc）派单更正后重判 PASS"},
   sentence="独立复核（togpt60lunazzc）原 FAIL 经 2026-11-29 派单更正后重判 PASS d47646ca；原 FAIL 与探针原文保留不删。"),
 "kb-poc-k3": dict(
   delivery="docs/reviews/kb-poc-k3-20261202/REPORT.md", review=K3_REV,
   flips={"T-07": "独立复核（qwen38mvb4）PASS 6/6"},
   sentence="独立复核（qwen38mvb4）PASS 6/6 c8f01b49，附具名预存红 O-1 非 K3 引入。"),
 "kb-poc-k4": dict(
   delivery="docs/reviews/kb-poc-k4-20261202/REPORT.md", review=K4_REV, flips={},
   sentence="独立复核（qwen38mvb4）PASS c2ff69825；正式一期清单经复核 PASS 作为 KB 一期立项输入（业主 ㊿-补248 批准）。"),
 "p2bc-pwa-toolbar-fix": dict(
   delivery="docs/reviews/helper-progress-close-r2-safari-attribution-20261204/REPORT.md", review=None, flips={},
   sentence="修复与上游 S-R71-PWA-ANCHOR-FIX 3b8bd09f 两 Go 文件逐字节相同；Safari/PWA 三格归属基线既有、r71 已修；r72 集成复跑布局绿。"),
 "view-file-tree-b": dict(
   delivery="docs/reviews/view-file-tree-b-p3-c-r71-20261204/REPORT.md", review=None, flips={},
   sentence="P3 独立复核 coder56solzzc PASS 49cd1d33（坐标见 r72 集成报告第1节）；P1/P2 历史复核与返工见原报告目录。"),
}

# non-archivable: handoff specifics. flips with coords handled separately.
HANDOFF = {
 "agent-http-mcp-gateway": "原交接所列真实飞书网页登录后续、标准 MCP 互操作与收件资源取舍缺口不因 r72 整体上线自动闭合。",
 "composer-bottom-fix": "T-07 业主现网桌面/手机目视验收仍 pending，热修运维门 PASS 不代替实际目视。",
 "console-hide-dissolved-rework": "T-05 业主验收未通过、编组条目仍显示，另案修复中；不以既有返工门结果代替该验收。",
 "console-safari-ux": "T-04 macOS 现场/部署另授权，不以 WPE 通过代替。",
 "default-rules-dist": "T-10 另单：独立复核、批准正文与策略后另定版本与逐席推行/回退，不凭本设计上线。",
 "delivery-backlog-p2d": "P2d-a＋b 已随 r72 发布（c1b190ed，coder56 复核 PASS 535277b8）；P2d-c（分支 tip f9f4de80）有阻断返工未进 r72。仍未完成 T-09/T-10/T-11：统一呈现差异表、lite L04/P2f 合同草案与最终整门，由 k31t2075 按返工令续做。",
 "ext-helper-lite-impl": "L01～L03 已随 r72 发布并通过合并独立复核（PASS c2888284），本次据证据补勾 T-04/T-05/T-06；伞变更仍开放 T-07～T-11（L04～L08），由 coder56solzzc 按切片计划续做，L04 另等 P2f。",
 "external-mcp-target-reply": "T-05 真实窗口与独立复核另授权，不归档。",
 "external-send-result-b": "r72 新增勾选 T-07（S-FIX-EXT-CAP-OUTAGE-RACE 仅测试夹具，1a57e593，k31 复核 PASS 62f4d113，证据 docs/reviews/fix-ext-cap-outage-race-20261204/REPORT.md）；T-06 真实飞书与三席升级授权窗口仍未完成，不因 T-07 勾选自动闭合。",
 "feishu-account-observation-b": "T-07 FB-LIVE-01/02/03 真实飞书授权窗口未完成。",
 "feishu-agent-sticky-default": "r72 期间追加 S-FIX-R14-FAKECLOCK-RACE 交接记录（a4e7c548，k31 复核 PASS 2414a5c5，证据 docs/reviews/fix-r14-fakeclock-race-20261204/REPORT.md），未新勾任务；T-08/T-09 真实飞书矩阵与独立验收/GO 仍未完成。",
 "feishu-image-slice1": "B1～B6 已随 r72 发布（3ef678d7，togpt60 增量复核 PASS 95f09525）；T-11 为外部复合项：独立复核、scope 只读取证（prodops 9e98baf1）、Claude 看图（组长代测 PASS）、版本位（0.2.3.57）已具备，真飞书端到端业主验收未执行（现网开关默认关），保持未勾，待组长安排业主私聊测试图验收后回写。",
 "feishu-pm-access": "T-05 业主真实租户双向收发与撤销验收未完成，由组长安排真实租户并收取业主确认。",
 "feishu-reply-route-a": "T-08 真实飞书 FR1-LIVE-01/02/03 授权窗口未完成。",
 "feishu-visible-return-address-a": "T-07 真实飞书私聊可见地址头与具名群聊实样格验收未完成。",
 "hub-graceful-shutdown": "T-11 HLC-S011 自动恢复 gap 未闭环，实现修复与预发/生产 GO 另授权。",
 "kb-phase1-impl": "B2＋B3 已随 r72 发布（f70b1914，k31 复核 PASS f031c3ed；kbpocdemo v3 修复 8f4afe0b 复核 PASS de7242d8）；B4 已冻结于 SOURCE 58a1c3d7（k31 REVIEW-KB-B4-R2 PASS 62026fca），不进 r72、随 r73 集成，本次据证据补勾 T-05。仍未完成 T-06～T-09（B5 内容准入/正式审计、B6 部署与容量验收），由 qwen38mvb4 按核准计划续做，dw123 部署另发 GO。",
 "mobile2": "T-10 业主真实 iPhone 目视验收未完成，不以 WebKit 替代。",
 "pwa-console-entry": "T-10 业主/授权真机 iOS Safari 与 Android Chrome 实际安装/冷启动验收未完成，记录 SKIP 不等于执行。",
 "r1-identify-high-risk-changes": "真实 GitHub/工蜂 ACL、提供方接口与凭据位置未核，实现与隔离 MR 双端验收未完成。",
 "r11-freeze-legacy-console-spec": "LCS-002 业主只读旧列表未实现，T-05/T-07/T-08 依赖其完成与预发授权。",
 "r5-render-openspec-readonly": "T-07/T-08 真实受控 Git 托管提供方全场景矩阵与预发授权未完成。",
 "r6-coordinate-review": "T-07/T-08 真实受控 Git 测试仓、独立权限主体全场景复核与预发授权未完成。",
 "r62-live-consent-targets": "Integration follow-up（去重实现组合 0116 预留）仍待 r63 后合并源与独立复核，未完成。",
 "r7-confirm-immutable-version": "提供方事实未核，R7 核心实现、全场景验收与预发授权未完成。",
 "r8-evidence-driven-change-lifecycle": "真实提供方审批/委员会字段与 secret 位置未核，全场景独立 QA 与预发授权未完成。",
 "r9-pm-decision-request": "T-10 验收后预发/生产 GO 与切换就绪结论未完成。",
 "view-idle-stream": "T-04 macOS 现场确认与部署另授权，未完成。",
}

FLIP_COORDS = {
 ("ext-helper-lite-impl", "T-04"): [coord("docs/reviews/lite-helper-l01-20261204/REPORT.md", REL), coord(*LITE_REV), R72INT],
 ("ext-helper-lite-impl", "T-05"): [coord("docs/reviews/lite-helper-l02-20261204/REPORT.md", REL), coord(*LITE_REV), R72INT],
 ("ext-helper-lite-impl", "T-06"): [coord("docs/reviews/lite-helper-l03-20261204/REPORT.md", REL), coord(*LITE_REV), R72INT],
 ("kb-phase1-impl", "T-05"): [coord("docs/reviews/kb-phase1-b4-20261205/REPORT.md", B4_SRC), coord(*B4_REV), "B4 冻结不进 r72、随 r73 集成（组长裁定）"],
}

audit = {}
table_rows = []

def task_ids(text):
    return re.findall(r"^\s*- \[[ x]\] (T-\d+|[A-Za-z][^\s]*)", text, re.M)

def process(name):
    p = CH / name / "tasks.md"
    text = p.read_text(encoding="utf-8")
    before_u = len(re.findall(r"^\s*- \[ \]", text, re.M))
    before_c = len(re.findall(r"^\s*- \[x\]", text, re.M))
    is_arch = name in ARCH
    if is_arch:
        spec = ARCH[name]
        coords = [coord(spec["delivery"], REL)]
        if spec["review"]:
            coords.append(coord(*spec["review"]))
        else:
            coords.append(R72INT)
        bracket = "【r72结项证据：" + "；".join(coords) + "。】"
        for tid, note in spec["flips"].items():
            pat = re.compile(r"^(\s*)- \[ \] (" + tid + r" [^\n]*)$", re.M)
            m = pat.search(text)
            assert m, f"{name} {tid} not found unchecked"
            text = pat.sub(lambda m: f"{m.group(1)}- [x] {m.group(2)}（{note}）", text, count=1)
        lines = text.splitlines(keepends=True)
        out = []
        for line in lines:
            if re.match(r"^\s*- \[x\] ", line) and "r72结项证据" not in line:
                nl = "\n" if line.endswith("\n") else ""
                line = line.rstrip("\n") + " " + bracket + nl
            out.append(line)
        text = "".join(out)
        closing = (
            f"\n## r72 结项清账（2026-12-06）\n\n"
            f"qwen38mvb4.zzc；r72 发布提交 {REL}（产品 SOURCE {SRC}），上一结项 {PREV}。"
            f"现网正式 PASS：ruling ㊿-补265 @ {RUL}（SWITCH_PASS 2026-12-06T10:35:12Z）。"
            f"完成：逐条核对全部任务，补齐可 git cat-file 读取的证据坐标；{spec['sentence']}"
            f"阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。\n"
        )
        text += closing
        ids = re.findall(r"^\s*- \[x\] (T-\d+)", text, re.M)
        for tid in ids:
            row_coords = [coord(spec["delivery"], REL)]
            if spec["review"]:
                row_coords.append(coord(*spec["review"]))
            row_coords.append(R72INT)
            if tid == ids[-1]:
                row_coords.append(f"ruling ㊿ @ {RUL}")
            table_rows.append(f"| `{name}` | {tid} | 甲 | " + " ; ".join(row_coords) + " |")
    else:
        flips = {tid: cs for (cn, tid), cs in FLIP_COORDS.items() if cn == name}
        for tid, cs in flips.items():
            pat = re.compile(r"^(\s*)- \[ \] (" + tid + r" [^\n]*)$", re.M)
            m = pat.search(text)
            assert m, f"{name} {tid} not found unchecked"
            bracket = "【r72结项证据：" + "；".join(cs) + "。】"
            text = pat.sub(lambda m: f"{m.group(1)}- [x] {m.group(2)} " + bracket, text, count=1)
            table_rows.append(f"| `{name}` | {tid} | 甲 | " + " ; ".join(cs) + " |")
        remain = re.findall(r"^\s*- \[ \] (T-\d+|[^\n]{0,40})", text, re.M)
        remain_s = "、".join(dict.fromkeys(remain)) if remain else "（见原交接）"
        if name in ("delivery-backlog-p2d", "ext-helper-lite-impl",
                    "feishu-image-slice1", "kb-phase1-impl"):
            drift = "本变更为 r72 新增（上一结项 c3423c47 无此目录），逐任务按现 tasks 与不可变证据核对。"
        elif name in ("external-send-result-b", "feishu-agent-sticky-default"):
            drift = "r72 期间漂移已逐条核对（见下），既有完成与失败读数不改写。"
        else:
            drift = "原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。"
        handoff = (
            f"\n## r72 结项清账交接（2026-12-06）\n\n"
            f"qwen38mvb4.zzc；r72 发布提交 {REL}，上一结项 {PREV}。完成：与上一结项逐任务比较，{drift}"
            f"阻塞/保留：仍未完成 {remain_s}。{HANDOFF[name]}"
            f"下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r72 整体上线替代专项业务验收。\n"
        )
        text += handoff
    p.write_text(text, encoding="utf-8")
    after_u = len(re.findall(r"^\s*- \[ \]", text, re.M))
    after_c = len(re.findall(r"^\s*- \[x\]", text, re.M))
    audit[name] = dict(archivable=is_arch, before=dict(checked=before_c, unchecked=before_u),
                       after=dict(checked=after_c, unchecked=after_u))

for name in sorted(ARCH):
    process(name)
for name in sorted(HANDOFF):
    process(name)

# extra TABLE row: external-send-result-b T-07 already checked by owner in r72
table_rows.append("| `external-send-result-b` | T-07 | 甲 | " +
                  " ; ".join([coord("docs/reviews/fix-ext-cap-outage-race-20261204/REPORT.md", REL), R72INT]) + " |")

table = ROOT / "docs/reviews/openspec-tasks-reconcile/TABLE.md"
tt = table.read_text(encoding="utf-8")
tt += ("\n## r72 结项清账（2026-12-06，发布提交 " + REL + "）\n\n"
       "| 变更 | 任务号 | 判定 | 证据坐标 / 交接 |\n|---|---|---|---|\n" +
       "\n".join(table_rows) + "\n")
table.write_text(tt, encoding="utf-8")

ev = ROOT / "docs/reviews/r72-closeout-20261206/evidence"
(ev / "TASK-AUDIT.json").write_text(json.dumps(audit, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
print(f"archivable={len(ARCH)} handoff={len(HANDOFF)} table_rows={len(table_rows)}")
print("flips:", {k: v["before"]["unchecked"] - v["after"]["unchecked"] for k, v in audit.items() if v["before"]["unchecked"] != v["after"]["unchecked"]})
