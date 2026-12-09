#!/usr/bin/env python3
"""r73 closeout reconciliation: annotate checked tasks with evidence coords,
append handoff for un-archived changes, append TABLE.md rows for check_coords.py.
Additive only; no history rewritten. Modelled on r72 reconcile-r72.py."""
import json, re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
CH = ROOT / "openspec/changes"
REL = "913cc1bef69e009391f74e288fa167d29e5f74aa"
SRC = "091a9cc682f9a1da3856c4cde427aae5b55cf795"
PREV = "80787f2dedbc8cae33e6ece9a673a65a193f09cd"
RUL = "3133a7fc24893b3294178917d88e37d2865ebc83"
R73INT = f"docs/reviews/r73-integration-20261208/REPORT.md @ {REL}"

def coord(path, sha):
    return f"{path} @ {sha}"

ARCH = {
 "delivery-backlog-p2d": dict(
   delivery="docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md",
   sentence="P2d-c 已随 r73 发布（件1 b4c1b5ea，SOURCE 11ea3175），coder56 R2 复核 PASS 7bcd4ce2（坐标见 r73 集成报告第2节）；T-09～T-12 由 r72 交接的未勾转完成，F-P2DC-01 返工闭合。"),
 "ext-helper-lite-l05a": dict(
   delivery="docs/reviews/lite-l05a-whole-20261207/REPORT.md",
   sentence="L05a 整片随 r73 发布（件3 764fd05b，SOURCE e10a7dbb），k31 产品／安全独立复核 PASS 33e3f117；真实 C1/CLI/WAN/首次注入仍 BLOCKED（属 L04/P2f，非本片），伞变更 ext-helper-lite-impl 保持开放。"),
 "ext-helper-lite-l05b": dict(
   delivery="docs/reviews/lite-l05b-readonly-framework-20261206/REPORT.md",
   sentence="L05b 独立只读框架随 r73 发布（件3 764fd05b，SOURCE e10a7dbb），k31 独立复核 PASS 33e3f117；本片仅原本人页＋被动显示模型，不接生产帧/输入。"),
 "version-030": dict(
   delivery="docs/reviews/version-030-20261206/REPORT.md",
   sentence="S-VERSION-030 随 r73 发布（件4 db4f7559，SOURCE 62766239），coder56 复核 PASS 2a3aaf5f、组长补发确认 dw-dlv_7123d463；版本位 0.3.0.0 全树钉值核验零差。"),
 "view-failure-notice-toast": dict(
   delivery="docs/reviews/notice-toast-impl-20261206/REPORT.md",
   sentence="S-NOTICE-TOAST 项1～3/4/6 随 r73 发布（件5 bed8e234），k31 独立复核 PASS 14245c28；N-6 气泡化＋未确认投递边栏。"),
 "helper-null-ack-backfill": dict(
   delivery="docs/reviews/helper-null-ack-backfill-20261206/REPORT.md",
   sentence="S-HELPER-NULL-ACK-BACKFILL 随 r73 发布（件6 b0e3c5e8，SOURCE cd3e90f4），togpt60 R2 复核 PASS de5db78f；NULL provenance 行补 ACK 全链＋真实 Hub 回环。"),
 "view-delivery-terminal-reconciliation": dict(
   delivery="docs/reviews/notice-toast-impl-20261206/REPORT.md",
   sentence="S-NOTICE-TOAST 项5 随 r73 发布（件5 bed8e234），k31 独立复核 PASS 14245c28；Hub 加性三字段＋View 低频对账愈合。"),
}

HANDOFF = {
 "agent-http-mcp-gateway": "原交接所列真实飞书网页登录后续、标准 MCP 互操作与收件资源取舍缺口不因 r73 整体上线自动闭合。",
 "composer-bottom-fix": "T-07 业主现网桌面/手机目视验收仍 pending，热修运维门 PASS 不代替实际目视。",
 "console-hide-dissolved-rework": "T-05 业主验收未通过、编组条目仍显示，另案修复中；不以既有返工门结果代替该验收。",
 "console-safari-ux": "T-04 macOS 现场/部署另授权，不以 WPE 通过代替。",
 "default-rules-dist": "T-10 另单：独立复核、批准正文与策略后另定版本与逐席推行/回退，不凭本设计上线。",
 "ext-helper-lite-impl": "L01～L03 已随 r72 发布、L05a/L05b 已随 r73 发布（件3 764fd05b，k31 PASS 33e3f117）；伞变更仍开放 T-07～T-11（L04／L06～L08），由 coder56solzzc 按切片计划续做，L04 另等 P2f。",
 "external-mcp-target-reply": "T-05 真实窗口与独立复核另授权，不归档。",
 "external-send-result-b": "T-07（S-FIX-EXT-CAP-OUTAGE-RACE 仅测试夹具，k31 复核 PASS 62f4d113）已于 r72 勾选；T-06 真实飞书与三席升级授权窗口仍未完成，不因 T-07 勾选自动闭合。",
 "feishu-account-observation-b": "T-07 FB-LIVE-01/02/03 真实飞书授权窗口未完成。",
 "feishu-agent-sticky-default": "T-08/T-09 真实飞书矩阵与独立验收/GO 仍未完成；S-FIX-R14-FAKECLOCK-RACE 交接（k31 PASS 2414a5c5）已于 r72 记录，未新勾任务。",
 "feishu-image-slice1": "B1～B6 已随 r72 发布（3ef678d7，togpt60 增量复核 PASS 95f09525）；T-11 真飞书端到端业主验收未执行（现网开关默认关），保持未勾，待组长安排业主私聊测试图验收后回写。第二片 fc4c9c28 归 r73.1 单独发。",
 "feishu-pm-access": "T-05 业主真实租户双向收发与撤销验收未完成，由组长安排真实租户并收取业主确认。",
 "feishu-reply-route-a": "T-08 真实飞书 FR1-LIVE-01/02/03 授权窗口未完成。",
 "feishu-visible-return-address-a": "T-07 真实飞书私聊可见地址头与具名群聊实样格验收未完成。",
 "hub-graceful-shutdown": "T-11 HLC-S011 自动恢复 gap 未闭环，实现修复与预发/生产 GO 另授权。",
 "kb-phase1-impl": "B2＋B3 已随 r72 发布；B4 已随 r73 发布（件2 58a1c3d7，k31 R2 PASS 62026fca），T-05 已于 r72 据独立 PASS 勾选。仍未完成 T-06～T-09（B5 内容准入/正式审计、B6 部署与容量验收），B5 不并 r73，由 qwen38mvb4 按核准计划续做，dw123 部署另发 GO。",
 "mobile2": "T-10 业主真实 iPhone 目视验收未完成，不以 WebKit 替代。",
 "pwa-console-entry": "T-10 业主/授权真机 iOS Safari 与 Android Chrome 实际安装/冷启动验收未完成，记录 SKIP 不等于执行。",
 "r1-identify-high-risk-changes": "真实 GitHub/工蜂 ACL、提供方接口与凭据位置未核，实现与隔离 MR 双端验收未完成。",
 "r11-freeze-legacy-console-spec": "LCS-002 业主只读旧列表未实现，T-05/T-07/T-08 依赖其完成与预发授权。",
 "r5-render-openspec-readonly": "T-07/T-08 真实受控 Git 托管提供方全场景矩阵与预发授权未完成。",
 "r6-coordinate-review": "T-07/T-08 真实受控 Git 测试仓、独立权限主体全场景复核与预发授权未完成。",
 "r62-live-consent-targets": "Integration follow-up（去重实现组合 0116 预留）仍待合并源与独立复核，未完成。",
 "r7-confirm-immutable-version": "提供方事实未核，R7 核心实现、全场景验收与预发授权未完成。",
 "r8-evidence-driven-change-lifecycle": "真实提供方审批/委员会字段与 secret 位置未核，全场景独立 QA 与预发授权未完成。",
 "r9-pm-decision-request": "T-10 验收后预发/生产 GO 与切换就绪结论未完成。",
 "view-idle-stream": "T-04 macOS 现场确认与部署另授权，未完成。",
}

audit = {}
table_rows = []

def process(name):
    p = CH / name / "tasks.md"
    text = p.read_text(encoding="utf-8")
    before_u = len(re.findall(r"^\s*- \[ \]", text, re.M))
    before_c = len(re.findall(r"^\s*- \[x\]", text, re.M))
    is_arch = name in ARCH
    if is_arch:
        assert before_u == 0, f"{name} has {before_u} unchecked tasks; refuse to archive"
        spec = ARCH[name]
        coords = [coord(spec["delivery"], REL), R73INT]
        bracket = "【r73结项证据：" + "；".join(coords) + "。】"
        lines = text.splitlines(keepends=True)
        out = []
        for line in lines:
            if re.match(r"^\s*- \[x\] ", line) and "r73结项证据" not in line:
                nl = "\n" if line.endswith("\n") else ""
                line = line.rstrip("\n") + " " + bracket + nl
            out.append(line)
        text = "".join(out)
        closing = (
            f"\n## r73 结项清账（2026-12-09）\n\n"
            f"qwen38mvb4.zzc；r73 发布提交 {REL}（产品 SOURCE {SRC}），上一结项 {PREV}（r72）。"
            f"现网正式 PASS：ruling ㊿-补273 @ {RUL}（双件 READY 2026-12-09T20:42:59Z，0.3.0.0）。"
            f"完成：逐条核对全部任务已勾，补齐可 git cat-file 读取的证据坐标；{spec['sentence']}"
            f"阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。\n"
        )
        text += closing
        ids = re.findall(r"^\s*- \[x\] (T-\d+|\d+\.\d+)", text, re.M)
        for tid in ids:
            row_coords = [coord(spec["delivery"], REL), R73INT]
            if tid == ids[-1]:
                row_coords.append(f"ruling ㊿ @ {RUL}")
            table_rows.append(f"| `{name}` | {tid} | 甲 | " + " ; ".join(row_coords) + " |")
    else:
        remain = re.findall(r"^\s*- \[ \] (T-\d+|\d+\.\d+|[^\n]{0,40})", text, re.M)
        remain_s = "、".join(dict.fromkeys(remain)) if remain else "（见原交接）"
        if name == "kb-phase1-impl":
            drift = "r73 期间漂移已逐条核对：件2 B4（58a1c3d7）并入追加交接记录，T-05 已于 r72 据独立 PASS 勾选；既有完成与失败读数不改写。"
        else:
            drift = "原 tasks 及证据坐标零漂移（上一结项 r72 80787f2de 以来），既有完成与失败读数不改写。"
        handoff = (
            f"\n## r73 结项清账交接（2026-12-09）\n\n"
            f"qwen38mvb4.zzc；r73 发布提交 {REL}，上一结项 {PREV}（r72）。完成：与上一结项逐任务比较，{drift}"
            f"阻塞/保留：仍未完成 {remain_s}。{HANDOFF[name]}"
            f"下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r73 整体上线替代专项业务验收。\n"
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

table = ROOT / "docs/reviews/openspec-tasks-reconcile/TABLE.md"
tt = table.read_text(encoding="utf-8")
tt += ("\n## r73 结项清账（2026-12-09，发布提交 " + REL + "）\n\n"
       "| 变更 | 任务号 | 判定 | 证据坐标 / 交接 |\n|---|---|---|---|\n" +
       "\n".join(table_rows) + "\n")
table.write_text(tt, encoding="utf-8")

ev = ROOT / "docs/reviews/r73-closeout-20261209/evidence"
(ev / "TASK-AUDIT.json").write_text(json.dumps(audit, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
print(f"archivable={len(ARCH)} handoff={len(HANDOFF)} table_rows={len(table_rows)}")
print("unchecked-after:", {k: v["after"]["unchecked"] for k, v in audit.items() if v["archivable"]})
