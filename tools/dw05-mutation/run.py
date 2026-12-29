#!/usr/bin/env python3
"""DW05 第一批的变异读数跑法：删掉被测的那道保护，必须转红在该判据上。"""
from __future__ import annotations

import argparse
import hashlib
import json
from collections import Counter
import os
import re
import pathlib
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
PKG = "github.com/zhangzongchu2019/dingwei/internal/dw05"

# 判定分类。
TARGET_ASSERTION_FAILED = "TARGET_ASSERTION_FAILED"
COMPILE_ERROR = "COMPILE_ERROR"
OTHER_FAILURE = "OTHER_FAILURE"
NOT_RED = "NOT_RED"
# 目标测试红了，但红的不是带断言码的那一句（夹具、超时、环境，或红在别的断言）。
WRONG_ASSERTION = "WRONG_ASSERTION"
# 红的是别的测试，目标测试本身没红。
WRONG_TEST = "WRONG_TEST"
# 打补丁**之前**目标测试就不是绿的：-run 选不中它、它本来就红、或者它的某个叶
# 压根没跑（父测试在子测试全 skip 时照样算 pass）。
BASELINE_NOT_GREEN = "BASELINE_NOT_GREEN"
# 事件流不完整：目标叶没有收尾动作，或者 go test -json 压根没给出事件。
INCOMPLETE_EVENTS = "INCOMPLETE_EVENTS"
# 事件来自别的包：跑错包也算不得数。
WRONG_PACKAGE = "WRONG_PACKAGE"
# 变异表里出现了重复的断言码：码不唯一，判定就无从绑定。
DUPLICATE_CODE = "DUPLICATE_CODE"
# 同一个码出现在源码里的**多处断言**上：一处断言一个码，否则咬住的是哪一句说不清。
CODE_NOT_UNIQUE_IN_SOURCE = "CODE_NOT_UNIQUE_IN_SOURCE"
# 目标叶里混着别的失败：分不清这次红是不是那条判据红的。
MIXED_FAILURES = "MIXED_FAILURES"
# 变异表自己的声明不成立（fails 里登记的叶／断言码在源码里找不到，
# 或者压根没登记本变异那一条）。这是**配置失败**，不是被测代码的读数。
DECLARATION_BAD = "DECLARATION_BAD"
# 复原没核过：原件摘要对不上、或者还原之后那组叶不一致。
RESTORE_UNVERIFIED = "RESTORE_UNVERIFIED"


def code_of(mid):
    """一条变异对应的**唯一断言码**。

    它被写在目标断言那一句的文案开头（源码里就能 grep 到），
    形如 [DW05-MUT-T-73]。这是本工具判「红在判据上」的唯一依据。
    """
    return f"[DW05-MUT-{mid}]"


def M(mid, task, title, file, find, replace, pkg, test, expect, extra=(),
      fails=()):
    """一条变异。"""
    patches = [(file, find, replace)] + [tuple(e) for e in extra]
    return {
        "id": mid, "task": task, "title": title, "file": file,
        "find": find, "replace": replace, "pkg": pkg, "test": test,
        "expect": expect, "code": code_of(mid), "patches": patches,
        "want_pkg": f"{PKG}/{pkg}",
        # fails 是这条变异预期弄红的**全部**失败调用，逐条登记
        # (完整叶路径, 断言码或 文件:行)。
        #
        # 不登记（空）表示最严的默认：只许**一片叶、一处失败调用**，
        # 而且那一处带着本变异的码。
        "fails": tuple(fails),
    }


MUTATIONS = [
    # ——— 投递状态机与只交一次 ———
    M("T-25a", "T-25", "把 ACK 改成写入即回（入队即判 given）",
      "internal/dw05/ledger/state.go",
      "\tcase len(availableDevices) > 0:\n\t\treturn Stored",
      "\tcase len(availableDevices) > 0:\n\t\treturn Given",
      "ledger", "TestDL001_S01_S02_AckIsGivenWriteIsOnlyStored",
      "写入目标机被误判为 given"),
    M("T-25b", "T-25", "让设备离线参与三段判定",
      "internal/dw05/ledger/ledger.go",
      "\tseg := Segment{\n\t\tHasHandoffReceipt:       hasHandoff,",
      "\tvar onlineCount int\n"
      "\tif row := q.QueryRow(ctx,\n"
      "\t\t`SELECT count(*) FROM dw05_device_sessions WHERE principal = ? AND logged_in = 1`,\n"
      "\t\trecipient); row != nil {\n"
      "\t\t_ = row.Scan(&onlineCount)\n\t}\n"
      "\tif onlineCount == 0 {\n\t\tavailable = nil\n\t}\n"
      "\tseg := Segment{\n\t\tHasHandoffReceipt:       hasHandoff,",
      "ledger", "TestDL001_S08_OnlineStateDoesNotChangeSegment",
      "注销改变了三段归属"),
    M("T-26", "T-26", "把 answered 放回状态集合",
      "internal/dw05/ledger/state.go",
      "func AllStates() []State { return []State{Accepted, Stored, Given, Failed} }",
      'func AllStates() []State { return []State{Accepted, Stored, Given, Failed, State("answered")} }',
      "ledger", "TestDL001_S03_AnsweredIsDerivedOnly",
      "状态集合里不得出现 answered"),
    M("T-77a", "T-77", "在投递路径里加一个读 answered 的分支（静态扫描面）",
      "internal/dw05/ledger/state.go",
      "func classify(hasHandoff bool, availableDevices []string) State {",
      "type answeredProbe struct{ answered bool }\n\n"
      "func classify(hasHandoff bool, availableDevices []string) State {\n"
      "\tvar probe answeredProbe\n\tif probe.answered {\n\t\treturn Given\n\t}",
      "dwcheck", "TestDL001_S04_DeliveryPathDoesNotReadAnswered",
      "里出现了读取 answered 或等待回信的代码"),
    M("T-77b", "T-77", "让三段判定真的去看有没有回信（行为面）",
      "internal/dw05/ledger/ledger.go",
      "\tseg.State = classify(hasHandoff, available)",
      "\tvar replies int\n"
      "\tif row := q.QueryRow(ctx,\n"
      "\t\t`SELECT count(*) FROM dw05_messages WHERE in_reply_to = ?`, msgID); row != nil {\n"
      "\t\t_ = row.Scan(&replies)\n\t}\n"
      "\tif replies > 0 {\n\t\tseg.State = Given\n\t\treturn seg, nil\n\t}\n"
      "\tseg.State = classify(hasHandoff, available)",
      "ledger", "TestR6_DL001_S04_AnsweredDoesNotAffectDelivery",
      "有没有回信改变了"),
    M("T-27", "T-27", "给账本加一个阻塞等待方法",
      "internal/dw05/ledger/ledger.go",
      "// Body 取一条消息的原件正文。",
      "// WaitForReply 是变异株：协议层不得有阻塞等待。\n"
      "func (l *Ledger) WaitForReply(ctx context.Context, msgID string) error { return nil }\n\n"
      "// Body 取一条消息的原件正文。",
      "ledger", "TestDL001_S05_S06_NoBlockingWaitInProtocol",
      "账本导出了等待／催办类方法"),
    M("T-78", "T-78", "把去重登记从受理的原子提交里拆出去**单独先提交**",
      "internal/dw05/ledger/ledger.go",
      "\tvar (\n\t\tout         PendingDelivery\n\t\tdeliverable bool\n\t)\n"
      "\terr := l.db.InTx(ctx, store.Full, func(tx store.Tx) error {",
      "\tvar (\n\t\tout         PendingDelivery\n\t\tdeliverable bool\n\t)\n"
      "\tif e := l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {\n"
      "\t\treturn dedup.MarkSeenTx(ctx, tx, p.SignatureKey, nowMS)\n"
      "\t}); e != nil {\n"
      "\t\tif errors.Is(e, dedup.ErrReplay) {\n"
      "\t\t\treturn PendingDelivery{}, fmt.Errorf(\"%w: %v\", ErrReplay, e)\n"
      "\t\t}\n"
      "\t\treturn PendingDelivery{}, e\n"
      "\t}\n"
      "\terr := l.db.InTx(ctx, store.Full, func(tx store.Tx) error {",
      "pipeline", "TestR6_P02_AdmissionIsAtomic",
      "去重记录却留下了",
      extra=[(
          "internal/dw05/ledger/ledger.go",
          "\t\t// 一、去重登记。这才是重放那道闸。\n"
          "\t\tif err := dedup.MarkSeenTx(ctx, tx, p.SignatureKey, nowMS); err != nil {\n"
          "\t\t\tif errors.Is(err, dedup.ErrReplay) {\n"
          "\t\t\t\treturn fmt.Errorf(\"%w: %v\", ErrReplay, err)\n"
          "\t\t\t}\n"
          "\t\t\treturn err\n"
          "\t\t}\n",
          "",
      )],
      fails=(
          ("TestR6_P02_AdmissionIsAtomic/受理在原子提交内部失败时去重也不留", "T-78"),
          ("TestR6_P02_AdmissionIsAtomic/受理失败时去重记录也不留", "T-78b"),
      )),
    M("T-79", "T-79", "把「查到入队凭据即判已交」接回去",
      "internal/dw05/ledger/state.go",
      "\tcase len(availableDevices) > 0:\n\t\treturn Stored",
      "\tcase len(availableDevices) > 0:\n\t\treturn Given",
      "ledger", "TestDL003_S01_EnqueueReceiptProvesOnlyEnqueued",
      "只有入队凭据时必须是 stored"),
    M("T-80", "T-80", "把内容摘要掺进入队幂等键",
      "internal/dw05/dedup/dedup.go",
      'var EnqueueKeyFields = [3]string{"recipient_principal", "msg_id", "device_id"}',
      'var EnqueueKeyFields = [3]string{"recipient_principal", "msg_id", "content_digest"}',
      "pipeline", "TestR6_P16_KeysHaveIndependentExpectations",
      "键的字段集里混进了摘要"),
    M("T-80b", "T-80", "把设备从入队键的**实际计算**里拿掉（行为面）",
      "internal/dw05/dedup/dedup.go",
      "\th.Write([]byte(msgID))\n\th.Write([]byte(keySep))\n\th.Write([]byte(device))",
      "\th.Write([]byte(msgID))\n\t_ = device",
      "pipeline", "TestR6_P16_KeysHaveIndependentExpectations",
      "的实际键与独立预期不符"),
    M("T-81", "T-81", "让迟到的交接尝试回退状态",
      "internal/dw05/ledger/ledger.go",
      "\t\tcase scanErr == nil:\n\t\t\trec = HandoffReceipt{Recipient: recipient, MessageID: msgID,\n"
      "\t\t\t\tDeviceID: dev, AgentID: ag, HandedAt: dwtime.FromMillis(ms), Proof: pf}\n"
      "\t\t\texisted = true\n\t\t\treturn nil",
      "\t\tcase scanErr == nil:\n\t\t\tif _, e := tx.Exec(ctx,\n"
      "\t\t\t\t`DELETE FROM dw05_handoff_receipts WHERE recipient_principal = ? AND msg_id = ?`,\n"
      "\t\t\t\trecipient, msgID); e != nil {\n\t\t\t\treturn e\n\t\t\t}\n"
      "\t\t\trec = HandoffReceipt{Recipient: recipient, MessageID: msgID,\n"
      "\t\t\t\tDeviceID: dev, AgentID: ag, HandedAt: dwtime.FromMillis(ms), Proof: pf}\n"
      "\t\t\texisted = true\n\t\t\treturn nil",
      "ledger", "TestDL003_S06_LateAckDoesNotRegress",
      "状态不得回退"),
    M("T-29", "T-29", "对账里跳过「先显式失效」直接补队列",
      "internal/dw05/ledger/reconcile.go",
      "\t\tif _, err := l.InvalidateEnqueue(ctx, recipient, msgID, dev, ReasonQueueLost); err != nil {\n"
      "\t\t\treturn ReconcileResult{}, err\n\t\t}\n\t\tinvalidated = append(invalidated, dev)",
      "\t\tinvalidated = append(invalidated, dev)",
      "ledger", "TestDL003_S02_ReconcileThreeOutcomes",
      "拒绝补队列",
      fails=(("TestDL003_S02_ReconcileThreeOutcomes/结果三之二_确认未交接且队列已丢", "T-29"),)),
    M("T-82", "T-82", "失效入队记录时丢掉设备过滤（撤一台就全失效）",
      "internal/dw05/ledger/ledger.go",
      "            UPDATE dw05_enqueue_receipts SET invalidated = 1, invalidated_reason = ?\n"
      "             WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?\n"
      "               AND invalidated = 0`,",
      "            UPDATE dw05_enqueue_receipts SET invalidated = 1, invalidated_reason = ?\n"
      "             WHERE recipient_principal = ? AND msg_id = ? AND (device_id = ? OR 1=1)\n"
      "               AND invalidated = 0`,",
      "ledger", "TestDL003_S08_RevokedBindingRecomputesOverAllDevices",
      "乙机队列完好时必须仍是 stored",
      fails=(("TestDL003_S08_RevokedBindingRecomputesOverAllDevices/甲机绑定被撤而乙机队列完好_仍是stored", "T-82"),)),
    M("T-89", "T-89", "把最终交接凭据的键（连同查询）加上设备",
      "internal/dw05/ledger/ledger.go",
      "            SELECT device_id, agent_id, handed_at_ms, proof FROM dw05_handoff_receipts\n"
      "             WHERE recipient_principal = ? AND msg_id = ?`, recipient, msgID).\n"
      "\t\t\tScan(&dev, &ag, &ms, &pf)",
      "            SELECT device_id, agent_id, handed_at_ms, proof FROM dw05_handoff_receipts\n"
      "             WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?`,\n"
      "\t\t\trecipient, msgID, device).Scan(&dev, &ag, &ms, &pf)",
      "ledger", "TestDL003_S04_S17_S18_S21_IdempotentHandoff",
      "第二次交接必须返回已存在的那一份"),
    M("T-89b", "T-89", "把最终交接凭据的**主键**加上设备（只改主键）",
      "internal/dw05/store/schema.go",
      "    proof               TEXT NOT NULL,\n"
      "    PRIMARY KEY (recipient_principal, msg_id)\n);",
      "    proof               TEXT NOT NULL,\n"
      "    PRIMARY KEY (recipient_principal, msg_id, device_id)\n);",
      "ledger", "TestR8_HandoffReceiptIsUniqueAtTheDatabaseLevel",
      "同一条消息上第二份交接凭据被库接受了"),
    M("T-89c", "T-89", "把交接认领去掉（并发下两台都投，只有下游计数露馅）",
      "internal/dw05/ledger/ledger.go",
      "\t\tnowMS := dwtime.Millis(l.clk.Now())\n"
      "\t\tres, e := tx.Exec(ctx, `\n"
      "            INSERT OR IGNORE INTO dw05_handoff_claims(recipient_principal, msg_id,\n"
      "                device_id, claim_token, claimed_ms, expires_ms)\n"
      "            VALUES (?, ?, ?, ?, ?, ?)`,\n"
      "\t\t\trecipient, msgID, device, token, nowMS,\n"
      "\t\t\tnowMS+l.ClaimExpiry().Milliseconds())\n"
      "\t\tif e != nil {\n"
      "\t\t\treturn e\n"
      "\t\t}\n"
      "\t\tn, e := res.RowsAffected()\n"
      "\t\tif e != nil {\n"
      "\t\t\treturn e\n"
      "\t\t}\n",
      "\t\tn := int64(1)\n",
      "ledger", "TestR8_ConcurrentHandoffCallsDownstreamOnce",
      "下游实际被投了"),
    M("T-29d", "T-29", "撤掉那个部分唯一索引（**单补丁**，独立咬库级硬保）",
      "internal/dw05/store/schema.go",
      "CREATE UNIQUE INDEX IF NOT EXISTS dw05_enqueue_idem_key_live\n"
      "    ON dw05_enqueue_receipts(idem_key) WHERE invalidated = 0;",
      "CREATE INDEX IF NOT EXISTS dw05_enqueue_idem_key_live\n"
      "    ON dw05_enqueue_receipts(idem_key) WHERE invalidated = 0;",
      "ledger", "TestR10_SameKeyAcrossAttemptsIsEnforcedByTheIndex",
      "被库接受了"),
    M("T-79b", "T-79", "把「查到入队凭据即判已交」接回去（对账那一支）",
      "internal/dw05/ledger/state.go",
      "\tcase len(availableDevices) > 0:\n\t\treturn Stored",
      "\tcase len(availableDevices) > 0:\n\t\treturn Given",
      "ledger", "TestDL003_S02_ReconcileThreeOutcomes",
      "对账之前只有入队凭据",
      fails=(("TestDL003_S02_ReconcileThreeOutcomes/结果三之一_确认未交接且原队列可用", "T-79b"),)),
    M("T-29b", "T-29", "补件时顺手把旧记录也改回可用（末态留下两条可用记录）",
      "internal/dw05/ledger/ledger.go",
      "\t\t// 🔴 状态版本在**这个事务里**递增。\n"
      "\t\treturn bumpStateVersionTx(ctx, tx, recipient, msgID, dwtime.Millis(now))\n"
      "\t})",
      "\t\tif _, e := tx.Exec(ctx,\n"
      "\t\t\t`UPDATE dw05_enqueue_receipts SET invalidated = 0\n"
      "              WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?\n"
      "                AND attempt = ?`,\n"
      "\t\t\trecipient, msgID, device, before.Attempt); e != nil {\n"
      "\t\t\treturn e\n\t\t}\n"
      "\t\treturn bumpStateVersionTx(ctx, tx, recipient, msgID, dwtime.Millis(now))\n"
      "\t})",
      "ledger", "TestDL003_S02_ReconcileThreeOutcomes",
      "补件之后可用记录应恰好一条",
      extra=[(
          "internal/dw05/store/schema.go",
          "CREATE UNIQUE INDEX IF NOT EXISTS dw05_enqueue_idem_key_live\n"
          "    ON dw05_enqueue_receipts(idem_key) WHERE invalidated = 0;",
          "CREATE INDEX IF NOT EXISTS dw05_enqueue_idem_key_live\n"
          "    ON dw05_enqueue_receipts(idem_key) WHERE invalidated = 0;",
      )],
      fails=(("TestDL003_S02_ReconcileThreeOutcomes/结果三之二_确认未交接且队列已丢", "T-29b"),)),
    M("T-29c", "T-29", "补件之后把那条失效记录删掉（末态看不出失效过）",
      "internal/dw05/ledger/ledger.go",
      "\t\tif _, e := tx.Exec(ctx, `\n"
      "            INSERT INTO dw05_enqueue_receipts(recipient_principal, msg_id, device_id,\n"
      "                attempt, idem_key, content_digest, enqueued_at_ms,\n"
      "                invalidated, invalidated_reason)\n"
      "            VALUES (?, ?, ?, ?, ?, ?, ?, 0, '')`,\n"
      "\t\t\trecipient, msgID, device, before.Attempt+1, before.IdemKey,\n"
      "\t\t\tbefore.ContentDigest, dwtime.Millis(now)); e != nil {\n"
      "\t\t\treturn e\n\t\t}",
      "\t\tif _, e := tx.Exec(ctx, `\n"
      "            INSERT INTO dw05_enqueue_receipts(recipient_principal, msg_id, device_id,\n"
      "                attempt, idem_key, content_digest, enqueued_at_ms,\n"
      "                invalidated, invalidated_reason)\n"
      "            VALUES (?, ?, ?, ?, ?, ?, ?, 0, '')`,\n"
      "\t\t\trecipient, msgID, device, before.Attempt+1, before.IdemKey,\n"
      "\t\t\tbefore.ContentDigest, dwtime.Millis(now)); e != nil {\n"
      "\t\t\treturn e\n\t\t}\n"
      "\t\tif _, e := tx.Exec(ctx,\n"
      "\t\t\t`DELETE FROM dw05_enqueue_receipts\n"
      "              WHERE recipient_principal = ? AND msg_id = ? AND device_id = ?\n"
      "                AND invalidated = 1`,\n"
      "\t\t\trecipient, msgID, device); e != nil {\n"
      "\t\t\treturn e\n\t\t}",
      "ledger", "TestDL003_S02_ReconcileThreeOutcomes",
      "末态里看不出失效过",
      fails=(("TestDL003_S02_ReconcileThreeOutcomes/结果三之二_确认未交接且队列已丢", "T-29c"),)),
    M("T-78b", "T-78", "受理失败时把去重记录留下（过期绑定那一支）",
      "internal/dw05/ledger/ledger.go",
      "\tvar (\n\t\tout         PendingDelivery\n\t\tdeliverable bool\n\t)\n"
      "\terr := l.db.InTx(ctx, store.Full, func(tx store.Tx) error {",
      "\tvar (\n\t\tout         PendingDelivery\n\t\tdeliverable bool\n\t)\n"
      "\tif e := l.db.InTx(ctx, store.Normal, func(tx store.Tx) error {\n"
      "\t\treturn dedup.MarkSeenTx(ctx, tx, p.SignatureKey, nowMS)\n"
      "\t}); e != nil {\n"
      "\t\tif errors.Is(e, dedup.ErrReplay) {\n"
      "\t\t\treturn PendingDelivery{}, fmt.Errorf(\"%w: %v\", ErrReplay, e)\n"
      "\t\t}\n"
      "\t\treturn PendingDelivery{}, e\n"
      "\t}\n"
      "\terr := l.db.InTx(ctx, store.Full, func(tx store.Tx) error {",
      "pipeline", "TestR6_P02_AdmissionIsAtomic/受理失败时去重记录也不留",
      "受理失败了，去重记录却留下了",
      extra=[(
          "internal/dw05/ledger/ledger.go",
          "\t\t// 一、去重登记。这才是重放那道闸。\n"
          "\t\tif err := dedup.MarkSeenTx(ctx, tx, p.SignatureKey, nowMS); err != nil {\n"
          "\t\t\tif errors.Is(err, dedup.ErrReplay) {\n"
          "\t\t\t\treturn fmt.Errorf(\"%w: %v\", ErrReplay, err)\n"
          "\t\t\t}\n"
          "\t\t\treturn err\n"
          "\t\t}\n",
          "",
      )]),
    M("T-94", "T-94", "让判定面以外的包 import 展示子包（取自述原值的口子）",
      "internal/dw05/dedup/dedup.go",
      "// Package dedup 管两件去重",
      "// 变异株：把取自述原值的口子 import 进一个判定包。\n"
      "// Package dedup 管两件去重",
      "pipeline", "TestR8_S18_OnlyRenderMayImportTheDisplayPass",
      "import 了展示子包",
      extra=[(
          "internal/dw05/dedup/dedup.go",
          '\t"github.com/zhangzongchu2019/dingwei/internal/dw05/store"\n)',
          '\t"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated/display"\n'
          '\t"github.com/zhangzongchu2019/dingwei/internal/dw05/store"\n)\n\n'
          "// 变异株：拿到那个能力凭据的类型。\n"
          "var _ = display.Pass{}",
      )]),
    M("T-97", "T-97", "在公开入口里多加一次**事务外**的读",
      "internal/dw05/ledger/events.go",
      "func (l *Ledger) SnapshotOf(ctx context.Context, recipient, msgID string) (State, int64, error) {",
      "func (l *Ledger) SnapshotOf(ctx context.Context, recipient, msgID string) (State, int64, error) {\n"
      "\tif v, e := l.StateVersion(ctx, recipient, msgID); e == nil {\n\t\t_ = v\n\t}",
      "ledger", "TestR9_SnapshotThroughPublicEntryUsesExactlyOneTransaction",
      "一次取快照开了"),
    M("T-98", "T-98", "闭包里经**助手**间接调一个公开读面（一层扫描看不见）",
      "internal/dw05/ledger/ledger.go",
      "func (l *Ledger) SegmentWith(ctx context.Context, q store.Queryer, recipient, msgID string) (Segment, error) {",
      "func (l *Ledger) segmentHelperProbe(ctx context.Context, recipient, msgID string) {\n"
      "\t_, _ = l.Unknown(ctx, recipient, msgID)\n"
      "}\n\n"
      "func (l *Ledger) SegmentWith(ctx context.Context, q store.Queryer, recipient, msgID string) (Segment, error) {\n"
      "\tl.segmentHelperProbe(ctx, recipient, msgID)",
      "ledger", "TestR9_ReadTxClosureAndItsHelpersOnlyUseTheQueryer",
      "只读事务闭包经助手走到了"),
    M("T-99", "T-99", "只读事务的闭包里写一次库",
      "internal/dw05/ledger/events.go",
      "func (l *Ledger) SnapshotWith(ctx context.Context, q store.Queryer, recipient, msgID string) (State, int64, error) {",
      "func (l *Ledger) SnapshotWith(ctx context.Context, q store.Queryer, recipient, msgID string) (State, int64, error) {\n"
      "\t_ = l.db.InTx(ctx, store.Full, func(tx store.Tx) error { return nil })",
      "ledger", "TestR9_SnapshotThroughPublicEntryUsesExactlyOneTransaction",
      "里开了"),
    M("T-94b", "T-94", "把展示面的能力凭据**转出去**（绕过那条结构判据）",
      "internal/dw05/render/render.go",
      "// RedactOpenID 把一个 open_id 脱敏成「前六位加省略号」。",
      "// DisplayPass 是变异株：把能力凭据转出去，谁都能拿。\n"
      "func DisplayPass() display.Pass { return display.Pass{} }\n\n"
      "// RedactOpenID 把一个 open_id 脱敏成「前六位加省略号」。",
      "pipeline", "TestR9_S18_NobodyReExportsTheCapability",
      "返回**了**展示面的能力凭据"),
    M("T-90", "T-90", "去掉「权威恢复后退出未知」那一步",
      "internal/dw05/ledger/reconcile.go",
      "\t\t\t} else if e := clearUnknownTx(ctx, tx, recipient, msgID); e != nil {\n"
      "\t\t\t\treturn e\n\t\t\t}",
      "\t\t\t}",
      "ledger", "TestDL002_S04_UnknownOnlyFromUnreachableAuthority",
      "权威恢复后未知标记必须退出"),
    M("T-91a", "T-91", "没有可用入队记录也准交接",
      "internal/dw05/ledger/ledger.go",
      "\t\tif live == 0 {\n\t\t\treturn fmt.Errorf(\"%w: 收件主体 %s 消息 %s 设备 %s\",\n"
      "\t\t\t\tErrNoUsableQueue, recipient, msgID, device)\n\t\t}",
      "\t\t_ = live",
      "ledger", "TestR6_P01_HandoffRequiresUsableQueue",
      "没有可用入队记录时必须拒绝交接"),
    M("T-91b", "T-91", "掐掉 Fail 的前置终态检查（只掐一段）",
      "internal/dw05/ledger/ledger.go",
      "\t\tif handed > 0 {\n\t\t\treturn fmt.Errorf(\"%w: 消息 %s 已有最终交接凭据\", ErrTerminalGiven, msgID)\n\t\t}",
      "\t\t_ = handed",
      "ledger", "TestR6_P01_FailCannotOverrideGiven",
      "已 given 的消息必须拒绝被判失败"),
    M("T-91c", "T-91", "把终态守卫**两段一起**掐掉（前置检查 + SQL 的 WHERE）",
      "internal/dw05/ledger/ledger.go",
      "\t\tif handed > 0 {\n\t\t\treturn fmt.Errorf(\"%w: 消息 %s 已有最终交接凭据\", ErrTerminalGiven, msgID)\n\t\t}",
      "\t\t_ = handed",
      "ledger", "TestR6_P01_FailCannotOverrideGiven",
      "已 given 的消息被改成了",
      extra=[(
          "internal/dw05/ledger/ledger.go",
          "`UPDATE dw05_messages SET failed = 1, fail_reason = ?\n"
          "              WHERE msg_id = ?\n"
          "                AND NOT EXISTS (SELECT 1 FROM dw05_handoff_receipts\n"
          "                                 WHERE msg_id = dw05_messages.msg_id\n"
          "                                   AND recipient_principal = dw05_messages.recipient_principal)`",
          "`UPDATE dw05_messages SET failed = 1, fail_reason = ? WHERE msg_id = ?`",
      )]),
    # ——— 寻址与信封 ———
    M("T-17", "T-17", "删掉首投拦截（没有规则时也猜一个落点）",
      "internal/dw05/routing/routing.go",
      "\tcase 0:\n\t\treturn Outcome{ToInbox: true, Reason: ReasonNoRule}, nil",
      '\tcase 0:\n\t\treturn Outcome{TargetBot: "agent-1", Reason: ReasonResolved}, nil',
      "routing", "TestAD001_S01_FirstDeliveryGoesToInbox",
      "首投必须回收件箱"),
    M("T-70", "T-70", "去掉路由选择的可信人会话绑定（整段）",
      "internal/dw05/routing/routing.go",
      "\tif actor.SessionID == \"\" {\n"
      "\t\treturn fmt.Errorf(\"%w: 这次选择没有带会话\", ErrNoTrustedSession)\n"
      "\t}\n"
      "\trow, err := t.db.QueryRow(ctx, `\n"
      "        SELECT principal, human_verified, expires_at_ms\n"
      "          FROM dw05_local_sessions WHERE machine_id = ? AND session_id = ?`,\n"
      "\t\tk.MachineID, actor.SessionID)\n"
      "\tif err != nil {\n"
      "\t\treturn err\n"
      "\t}\n"
      "\tvar (\n"
      "\t\tsessPrincipal string\n"
      "\t\thuman         int\n"
      "\t\texpires       int64\n"
      "\t)\n"
      "\tif err := row.Scan(&sessPrincipal, &human, &expires); err != nil {\n"
      "\t\tif errors.Is(err, sql.ErrNoRows) {\n"
      "\t\t\treturn fmt.Errorf(\"%w: 本机册上没有会话 %q\", ErrNoTrustedSession, actor.SessionID)\n"
      "\t\t}\n"
      "\t\treturn err\n"
      "\t}\n"
      "\tif human == 0 {\n"
      "\t\treturn fmt.Errorf(\"%w: 会话 %q 未验证为自然人\", ErrNoTrustedSession, actor.SessionID)\n"
      "\t}\n"
      "\tif dwtime.Millis(t.clk.Now()) >= expires {\n"
      "\t\treturn fmt.Errorf(\"%w: 会话 %q 已过期\", ErrNoTrustedSession, actor.SessionID)\n"
      "\t}\n"
      "\tif sessPrincipal != actor.Principal {\n"
      "\t\treturn fmt.Errorf(\"%w: 会话主体是 %q，调用方自称 %q\",\n"
      "\t\t\tErrNoTrustedSession, sessPrincipal, actor.Principal)\n"
      "\t}\n"
      "\tif sessPrincipal != k.Recipient {\n"
      "\t\treturn fmt.Errorf(\"%w: 会话主体 %q，规则键里的收件主体 %q\",\n"
      "\t\t\tErrActorNotRecipient, sessPrincipal, k.Recipient)\n"
      "\t}\n",
      "\t_ = actor\n",
      "routing", "TestR6_P15_ChooseRequiresTrustedHumanSession",
      "必须被拒",
      fails=tuple(
          (f"TestR6_P15_ChooseRequiresTrustedHumanSession/{leaf}", "T-70")
          for leaf in ("不带会话", "会话不在本机册上", "会话未验证为自然人",
                       "会话已过期", "自称的主体与会话主体不符",
                       "选择者不是该规则的收件主体")
      )),
    M("T-20", "T-20", "把内容摘要移出签名覆盖面",
      "internal/dw05/envelope/envelope.go",
      "\twrite(v.ContentDigest)\n\twrite(v.InReplyTo)",
      "\twrite(v.InReplyTo)",
      "envelope", "TestAD002_SigningCoverageIsFourItems",
      "之后签名必须验不过",
      fails=(
          ("TestAD002_SigningCoverageIsFourItems/改正文内容摘要", "T-20"),
          # 同一条判据的静态形态：覆盖面自检也必须红（父测试自己那一处）。
          ("TestAD002_SigningCoverageIsFourItems", "T-20s"),
      )),
    M("T-73", "T-73", "只留「签名能验过」，去掉四者一致的后三项",
      "internal/dw05/envelope/envelope.go",
      "\trec, err := vf.reg.CheckUsable(ctx, v.Sender, v.DeviceID, nowMS)\n"
      "\tif err != nil {\n\t\treturn Result{}, err\n\t}",
      "\trec, err := vf.reg.Get(ctx, v.Sender, v.DeviceID)\n"
      "\tif err != nil {\n\t\treturn Result{}, err\n\t}\n\t_ = nowMS",
      "envelope", "TestAD002_S01_FourWayConsistency",
      "必须拒",
      fails=(
          ("TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际", "T-73"),
          ("TestAD002_S01_FourWayConsistency/绑定已过期", "T-73e"),
          ("TestAD002_S01_FourWayConsistency/绑定已撤销", "T-73r"),
      )),
    M("T-75", "T-75", "把签名去重记录改回进程内内存",
      "internal/dw05/dedup/dedup.go",
      "func MarkSeenTx(ctx context.Context, tx store.Tx, sigKey string, nowMS int64) error {",
      "var memSeen = map[string]bool{}\n\n"
      "func MarkSeenTx(ctx context.Context, tx store.Tx, sigKey string, nowMS int64) error {\n"
      "\tif memSeen[sigKey] {\n\t\treturn fmt.Errorf(\"%w: %s\", ErrReplay, sigKey)\n\t}\n"
      "\tmemSeen[sigKey] = true\n\treturn nil\n}\n\n"
      "func markSeenTxPersistent(ctx context.Context, tx store.Tx, sigKey string, nowMS int64) error {",
      "envelope", "TestAD002_S05_ReplayRejectedAcrossRestart",
      "原样重放必须被判为重放"),
    M("T-22", "T-22", "把自述文本接进落账的授权来源记录",
      "internal/dw05/pipeline/pipeline.go",
      "\t\t\tRef:        res.Binding.Fingerprint(),",
      "\t\t\tRef: res.Binding.Fingerprint() + func() string {\n"
      "\t\t\t\tfor _, kv := range block.LogFields(nil) {\n"
      "\t\t\t\t\tif kv[0] == \"peer_project\" {\n"
      "\t\t\t\t\t\treturn kv[1]\n"
      "\t\t\t\t\t}\n"
      "\t\t\t\t}\n"
      "\t\t\t\treturn \"\"\n"
      "\t\t\t}(),",
      "pipeline", "TestR6_P16_LedgerLinkIsReadBackFromTheDatabase",
      "自述文本改变了落账的关联"),
    M("T-76", "T-76", "让授权判定包直接 import 自述块的类型",
      "internal/dw05/authz/authz.go",
      '\t"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"\n)',
      '\t"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"\n'
      '\t"github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated"\n)\n\n'
      "// 变异株：把自述块的类型拉进判定包。\n"
      "var _ = selfstated.FieldIntent",
      "pipeline", "TestAD002_S18_DecisionPackagesDoNotImportSelfStated",
      "import 了自述块的类型"),
    M("T-76b", "T-76", "让自述文本经旁路进到判定**结果**里（行为面）",
      "internal/dw05/pipeline/pipeline.go",
      "\tout.Authz = decision\n",
      "\tout.Authz = decision\n"
      "\tif kv := block.LogFields(nil); len(kv) > 0 {\n"
      "\t\tout.Authz.Scopes = append(append([]string{}, out.Authz.Scopes...), kv[0][1])\n"
      "\t}\n",
      "pipeline", "TestAD002_S07_ConflictTextDoesNotChangeAuthz",
      "自述块里的冲突文本改变了授权判定"),
    M("T-88", "T-88", "掐掉日志出口上的全部转义（含通用控制字符分支）",
      "internal/dw05/selfstated/selfstated.go",
      "func logEscape(r rune) (string, bool) {",
      "func logEscape(r rune) (string, bool) {\n\tif true {\n\t\treturn \"\", false\n\t}",
      "pipeline", "TestR6_P16_LogSinkEscapesAndRedacts",
      "一次受理恰好两条完整记录（依据一条、受理一条）"),
    M("T-R14L7", "", "放行依据写两遍（咬 R7 那条记录完整性与条数）",
      "internal/dw05/pipeline/log.go",
      "\t_, _ = n.LogSink.Write([]byte(\n"
      "\t\tn.LocalBasisLogLine(principal, device, msgID, phase, basis, evidenceMS) + \"\\n\"))",
      "\tfor i := 0; i < 2; i++ {\n"
      "\t\t_, _ = n.LogSink.Write([]byte(\n"
      "\t\t\tn.LocalBasisLogLine(principal, device, msgID, phase, basis, evidenceMS) +\n"
      "\t\t\t\t\"\\n\"))\n"
      "\t}",
      "pipeline", "TestR7_P15_DeclaredIdentitiesAreRedactedBeforeEscaping",
      "重复记录必须被拒"),
    M("T-R14L8", "", "掐掉转义（咬 R8 那条记录完整性）",
      "internal/dw05/selfstated/selfstated.go",
      "func logEscape(r rune) (string, bool) {",
      "func logEscape(r rune) (string, bool) {\n\tif true {\n\t\treturn \"\", false\n\t}",
      "pipeline", "TestR8_P03_EveryDeclaredFieldIsMaskedInTheRealSink",
      "受理那一条记录必须整条写出来"),
    M("T-R14L9", "", "掐掉转义（咬 R9 那条记录完整性）",
      "internal/dw05/selfstated/selfstated.go",
      "func logEscape(r rune) (string, bool) {",
      "func logEscape(r rune) (string, bool) {\n\tif true {\n\t\treturn \"\", false\n\t}",
      "pipeline", "TestR9_P01_IdentityFieldsAreStructurallyEncoded",
      "受理那一条记录必须整条写出来"),
    M("T-24", "T-24", "把 adapter 钉的 schemaVersion 改一位",
      "internal/dw05/orcadapter/orcadapter.go",
      "const PinnedSchemaVersion = 1",
      "const PinnedSchemaVersion = 2",
      "orcadapter", "TestAD001_S08_S10_AgainstRealOrcaCLI",
      "对真实 CLI 的契约核对失败"),
    # ——— ViewPage 与事件流 ———
    M("T-35", "T-35", "忽略 resume 位置（每次都从头读）",
      "internal/dw05/viewstream/viewstream.go",
      "\tevs, err := s.since(ctx, sessionID, seq, limit)",
      "\tevs, err := s.since(ctx, sessionID, 0, limit)",
      "viewstream", "TestVP001_S02_ResumeNoReplayNoGap",
      "应续读 4 条"),
    M("T-37", "T-37", "把一条「已读」文案放进导出的状态文案里",
      "internal/dw05/render/render.go",
      '\tLabelStored    = "已存到目标机"',
      '\tLabelStored    = "对方已读"',
      "render", "TestVP001_S04_NoReadWordingAnywhere",
      "文案里出现了禁用字样"),
    M("T-39", "T-39", "让 ACK 能确认到还没发出的位置",
      "internal/dw05/viewstream/viewstream.go",
      "\t\tif seq > delivered {\n"
      "\t\t\treturn fmt.Errorf(\"%w: 客户端 %s 在会话 %s 上实际收到的是第 %d 条，却确认到 %d\",\n"
      "\t\t\t\tErrAckBeyondStream, clientID, sessionID, delivered, seq)\n\t\t}",
      "\t\t_ = delivered",
      "viewstream", "TestR6RegressP15AckBeyondStream",
      "空流上确认到 5 竟被接受"),
    M("T-P15b", "P1-5", "把 ACK 的上界改回整条流的长度（不看这个客户端收没收到）",
      "internal/dw05/viewstream/viewstream.go",
      "\t\tvar deliveredSeq sql.NullInt64\n"
      "\t\tif err := tx.QueryRow(ctx, `\n"
      "            SELECT delivered_seq FROM dw05_stream_delivered\n"
      "             WHERE session_id = ? AND client_id = ?`,\n"
      "\t\t\tsessionID, clientID).Scan(&deliveredSeq); err != nil &&\n"
      "\t\t\t!errors.Is(err, sql.ErrNoRows) {\n"
      "\t\t\treturn err\n"
      "\t\t}",
      "\t\tvar deliveredSeq sql.NullInt64\n"
      "\t\tif err := tx.QueryRow(ctx,\n"
      "\t\t\t`SELECT max(seq) FROM dw05_stream_events WHERE session_id = ?`,\n"
      "\t\t\tsessionID).Scan(&deliveredSeq); err != nil &&\n"
      "\t\t\t!errors.Is(err, sql.ErrNoRows) {\n"
      "\t\t\treturn err\n"
      "\t\t}",
      "viewstream", "TestR7_P15_AckBoundedByWhatThisClientReceived",
      "客户端确认到了它从未收到的第 3 条"),
    # ——— 跨区唯一授予 ———
    M("T-31", "T-31", "允许主端不可达时在本地代授",
      "internal/dw05/grant/grant.go",
      "\tcase errors.Is(err, ErrAlreadyGranted), errors.Is(err, ErrStaleVersion):\n"
      "\t\treturn Record{}, ErrAlreadyGranted\n"
      "\tdefault:\n"
      "\t\treturn Record{}, fmt.Errorf(\"%w: %v\", ErrNotGrantable, err)\n"
      "\t}",
      "\tcase errors.Is(err, ErrAlreadyGranted), errors.Is(err, ErrStaleVersion):\n"
      "\t\treturn Record{}, ErrAlreadyGranted\n"
      "\tdefault:\n"
      "\t\treturn next, nil\n"
      "\t}",
      "grant", "TestDL003_S15_MirrorReadOnlyAndNoFallbackGrant",
      "主端不可达必须回"),
    M("T-92", "T-92", "回执未知时重试一次原子写",
      "internal/dw05/grant/grant.go",
      "\tcur, ver, err := b.cas.Read(ctx, k.Ref())\n\tswitch {\n\tcase err == nil:\n"
      "\t\treturn UnknownReceipt{Granted: cur.Holder == self, Record: cur, Version: ver}, nil",
      "\tif e := b.cas.CompareAndSwap(ctx, k.Ref(), NoVersion,\n"
      "\t\tRecord{Holder: self, Generation: 1}); e == nil {\n"
      "\t\treturn UnknownReceipt{Granted: true}, nil\n\t}\n"
      "\tcur, ver, err := b.cas.Read(ctx, k.Ref())\n\tswitch {\n\tcase err == nil:\n"
      "\t\treturn UnknownReceipt{Granted: cur.Holder == self, Record: cur, Version: ver}, nil",
      "grant", "TestR6P92UnknownReceiptPerformsZeroWrites",
      "查证路径上发生了"),
    M("T-P03", "P0-3", "把原子写的版本条件换回「当前最新 OID」",
      "internal/dw05/grant/gitcas.go",
      "\toldOID := zeroOID\n\tif expected != NoVersion {\n\t\toldOID = string(expected)\n\t}",
      "\toldOID := zeroOID\n\tif expected != NoVersion {\n"
      "\t\tcur, _ := g.git(ctx, \"\", \"rev-parse\", \"--verify\", \"--quiet\", ref)\n"
      "\t\toldOID = strings.TrimSpace(cur)\n\t}",
      "grant", "TestR6RegressP03StaleWriteOverwrites",
      "陈旧写成功了"),
    M("T-P02", "P0-2", "去掉受理时的正文一致性门",
      "internal/dw05/pipeline/pipeline.go",
      "\tif actual != m.Verified.ContentDigest {",
      "\tif false && actual != m.Verified.ContentDigest {",
      "pipeline", "TestR6_P02_BodyDigestGate",
      "正文与信封摘要对不上必须拒",
      fails=(
          ("TestR6_P02_BodyDigestGate/正文被换掉即拒", "T-P02"),
          ("TestR6_P02_BodyDigestGate/正文被截短即拒", "T-P02t"),
      )),
    M("T-R13L", "", "去掉写收件箱那一笔的放行依据留痕",
      "internal/dw05/pipeline/pipeline.go",
      "\tn.logLocalBasisBestEffort(recipient, device, msgID, PhaseWriteInbox, basis,\n"
      "\t\tevidenceMS)",
      "\t_, _ = basis, evidenceMS",
      "pipeline", "TestR13_LocalBasisIsLogged",
      "放行依据必须进日志",
      fails=(
          ("TestR13_LocalBasisIsLogged/凭册行放行要写_basis=registry", "T-R13L"),
          ("TestR13_LocalBasisIsLogged/事务里按历史凭据自愈：自愈与依据各一条",
           "T-R13L2"),
      )),
    M("T-R13L2", "", "去掉事务里那一笔自愈的留痕",
      "internal/dw05/pipeline/pipeline.go",
      "\tif selfHealed {\n"
      "\t\tn.logSelfHealBestEffort(recipient, device, msgID, PhaseWriteInbox, evidenceMS)\n"
      "\t}\n",
      "\t_ = selfHealed\n",
      "pipeline", "TestR13_LocalBasisIsLogged",
      "事务里那一笔自愈必须留痕",
      fails=(
          ("TestR13_LocalBasisIsLogged/事务里按历史凭据自愈：自愈与依据各一条",
           "T-R13L2"),
      )),
    M("T-R13R", "", "把自愈留痕挪到登记之前（闸门那一支）",
      "internal/dw05/pipeline/pipeline.go",
      "\t\tinserted, regErr := g.n.registerLocalDeviceWith(ctx, recipient, device,\n"
      "\t\t\tLocalBasisHistory, when)\n"
      "\t\tif regErr != nil {\n"
      "\t\t\treturn \"\", false, \"\", regErr\n"
      "\t\t}\n",
      "\t\tg.n.logSelfHealBestEffort(recipient, device, msgID, PhaseHandoffGate, when)\n"
      "\t\tinserted, regErr := g.n.registerLocalDeviceWith(ctx, recipient, device,\n"
      "\t\t\tLocalBasisHistory, when)\n"
      "\t\tif regErr != nil {\n"
      "\t\t\treturn \"\", false, \"\", regErr\n"
      "\t\t}\n",
      "pipeline", "TestR14_SelfHealIsReportedOnlyAfterRegistration",
      "登记成功之后才许报自愈",
      # 这条补丁只**加**一处留痕、不删原来那处，于是成功那一路会多出一条自愈——
      # 两片叶都红，逐条登记。
      fails=(
          ("TestR14_SelfHealIsReportedOnlyAfterRegistration/登记失败：一条自愈都不许留",
           "T-R13R"),
          ("TestR14_SelfHealIsReportedOnlyAfterRegistration/登记成功：恰好一条自愈、阶段是闸门",
           "T-R14G"),
      )),
    M("T-R14O", "", "登记时不记放行来历（ops 查不到该清谁）",
      "internal/dw05/pipeline/pipeline.go",
      "\t\t\tn.MachineID, principal, device, LocalBasisHistory, last,\n"
      "\t\t\tdwtime.Millis(n.Clock.Now()))",
      "\t\t\tn.MachineID, principal, device, \"\", 0,\n"
      "\t\t\tdwtime.Millis(n.Clock.Now()))",
      "pipeline", "TestR14_OpsCanListLocalDevicesWithProvenance",
      "册上必须记下放行来历"),
    M("T-R14B", "", "把留痕挪进事务里（收件箱回滚之后痕迹还在）",
      "internal/dw05/pipeline/pipeline.go",
      "\t\tbasis, evidenceMS, selfHealed = b, ev, healed\n",
      "\t\tbasis, evidenceMS, selfHealed = b, ev, healed\n"
      "\t\tif healed {\n"
      "\t\t\tn.logSelfHealBestEffort(recipient, device, msgID, PhaseWriteInbox, ev)\n"
      "\t\t}\n"
      "\t\tn.logLocalBasisBestEffort(recipient, device, msgID, PhaseWriteInbox, b, ev)\n",
      "pipeline", "TestR13_LocalBasisIsLogged",
      "回滚掉的那一笔不许留痕",
      extra=[(
          "internal/dw05/pipeline/pipeline.go",
          "\tif selfHealed {\n"
          "\t\tn.logSelfHealBestEffort(recipient, device, msgID, PhaseWriteInbox, evidenceMS)\n"
          "\t}\n"
          "\tn.logLocalBasisBestEffort(recipient, device, msgID, PhaseWriteInbox, basis,\n"
          "\t\tevidenceMS)\n",
          "\t_, _, _ = basis, evidenceMS, selfHealed\n",
      )],
      fails=((
          "TestR13_LocalBasisIsLogged/收件箱回滚：一条痕迹都不留", "T-R14B"),)),
    M("T-R14H", "", "在归属校验**之前**就报自愈（校验失败也留痕）",
      "internal/dw05/pipeline/pipeline.go",
      "\t\tb, ev, healed, err := n.ensureLocalTx(ctx, tx, recipient, device, cutoffMS)\n",
      "\t\tn.logSelfHealBestEffort(recipient, device, msgID, PhaseWriteInbox, 0)\n"
      "\t\tb, ev, healed, err := n.ensureLocalTx(ctx, tx, recipient, device, cutoffMS)\n",
      "pipeline", "TestR13_LocalBasisIsLogged",
      "登记不成功就不许报自愈",
      fails=(
          ("TestR13_LocalBasisIsLogged/凭册行放行要写_basis=registry", "T-R13L"),
          ("TestR13_LocalBasisIsLogged/事务里按历史凭据自愈：自愈与依据各一条", "T-R13L2"),
          ("TestR13_LocalBasisIsLogged/登记失败：整笔回滚、一条痕迹都不留", "T-R14H"),
          ("TestR13_LocalBasisIsLogged/收件箱回滚：一条痕迹都不留", "T-R14B"),
      )),
    M("T-R14G", "", "去掉闸门那一支的自愈留痕",
      "internal/dw05/pipeline/pipeline.go",
      "\t\tg.n.logSelfHealBestEffort(recipient, device, msgID, PhaseHandoffGate, when)",
      "",
      "pipeline", "TestR14_SelfHealIsReportedOnlyAfterRegistration",
      "闸门自愈必须留痕",
      fails=((
          "TestR14_SelfHealIsReportedOnlyAfterRegistration/登记成功：恰好一条自愈、阶段是闸门",
          "T-R14G"),)),
    M("T-R15C", "", "把自愈的截止时刻放宽到「含同毫秒」",
      "internal/dw05/pipeline/pipeline.go",
      "         WHERE recipient_principal = ? AND device_id = ? AND written_ms < ?`,\n"
      "\t\tprincipal, device, cutoffMS).Scan(&served, &last); err != nil {",
      "         WHERE recipient_principal = ? AND device_id = ? AND written_ms <= ?`,\n"
      "\t\tprincipal, device, cutoffMS).Scan(&served, &last); err != nil {",
      "pipeline", "TestR15_SameMillisecondEvidenceDoesNotSelfHeal",
      "同毫秒的证据不算数"),
    M("T-R15I", "", "把插入冲突也报成「插进去了」",
      "internal/dw05/pipeline/pipeline.go",
      "\tinserted, aerr := res.RowsAffected()\n"
      "\tif aerr != nil {\n"
      "\t\treturn false, aerr\n"
      "\t}\n"
      "\treturn inserted > 0, nil",
      "\tinserted, aerr := res.RowsAffected()\n"
      "\tif aerr != nil {\n"
      "\t\treturn false, aerr\n"
      "\t}\n"
      "\t_ = inserted\n"
      "\treturn true, nil",
      "pipeline", "TestR15_InsertConflictIsNotCountedAsSelfHeal",
      "冲突不算插入"),
    M("T-R15R", "", "把事务内那一笔自愈挪到事务外（回滚也留册行）",
      "internal/dw05/pipeline/pipeline.go",
      "\t\tres, err := tx.Exec(ctx, `\n"
      "            INSERT INTO dw05_local_devices(machine_id, principal, device_id,\n",
      "\t\tres, err := n.Bridge.Exec(ctx, `\n"
      "            INSERT INTO dw05_local_devices(machine_id, principal, device_id,\n",
      "pipeline", "TestR15_SelfHealedThenInboxFailsLeavesNothing",
      "回滚之后册行不许留下"),
    M("T-R15M", "（缺口 15）", "迁移只认「版本号为 0 的库」（中断的半库不补）",
      "internal/dw05/store/schema.go",
      "\t\tif current >= m.version {\n\t\t\tcontinue\n\t\t}",
      "\t\tif current > 0 {\n\t\t\tcontinue\n\t\t}",
      "store", "TestR15_InterruptedMigrationRecoversOnReopen",
      "中断之后重开要补完"),
    M("T-R15V", "（缺口 17）", "v3 那批补列只补第一列（半库补不齐）",
      "internal/dw05/store/schema.go",
      '\t\t\t{"dw05_local_devices", "evidence_ms", "INTEGER NOT NULL DEFAULT 0"},\n'
      '\t\t\t{"dw05_local_devices", "registered_ms", "INTEGER NOT NULL DEFAULT 0"},\n',
      "",
      "store", "TestR15_HalfAppliedV3DatabaseIsCompleted",
      "半库重开要补齐"),
    M("T-R15N", "（缺口 16）", "后到的那一次登记改写册上的来历",
      "internal/dw05/pipeline/pipeline.go",
      "        ON CONFLICT(machine_id, principal, device_id) DO NOTHING`,\n"
      "\t\tn.MachineID, principal, device, basis, evidenceMS,\n"
      "\t\tdwtime.Millis(n.Clock.Now()))",
      "        ON CONFLICT(machine_id, principal, device_id) DO UPDATE SET\n"
      "            basis = excluded.basis, evidence_ms = excluded.evidence_ms`,\n"
      "\t\tn.MachineID, principal, device, basis, evidenceMS,\n"
      "\t\tdwtime.Millis(n.Clock.Now()))",
      "pipeline", "TestR15_ConcurrentLoginAndSelfHealKeepFirstBasis",
      "册上记先到那一条的来历",
      fails=(
          ("TestR15_ConcurrentLoginAndSelfHealKeepFirstBasis/登录先到", "T-R15N"),
          ("TestR15_ConcurrentLoginAndSelfHealKeepFirstBasis/自愈先到", "T-R15N"),
      )),
    M("T-R16G", "", "闸门不消费插入冲突（零插入也记自愈）",
      "internal/dw05/pipeline/pipeline.go",
      "\t\tif inserted {\n"
      "\t\t\tg.n.logSelfHealBestEffort(recipient, device, msgID, PhaseHandoffGate, when)\n"
      "\t\t} else {",
      "\t\t_ = inserted\n"
      "\t\tif true {\n"
      "\t\t\tg.n.logSelfHealBestEffort(recipient, device, msgID, PhaseHandoffGate, when)\n"
      "\t\t} else if false {",
      "pipeline", "TestR16_GateConsumesInsertConflict",
      "闸门零插入时不得记自愈"),
    M("T-R16W", "", "写入侧不消费插入冲突（零插入也当自愈）",
      "internal/dw05/pipeline/pipeline.go",
      "\t\tif inserted == 0 {\n"
      "\t\t\treturn n.rereadBasisTx(ctx, tx, principal, device)\n"
      "\t\t}",
      "\t\t_ = inserted",
      "pipeline", "TestR16_WriteSideConsumesInsertConflict",
      "写入侧零插入时要重读归属",
      fails=(
          ("TestR16_WriteSideConsumesInsertConflict", "T-R16W"),
      )),
    M("T-R16Z", "", "零插入且册上没有那一行时仍按自愈放行",
      "internal/dw05/pipeline/pipeline.go",
      "\tif registered > 0 {\n"
      "\t\treturn LocalBasisRegistry, 0, false, nil\n"
      "\t}\n"
      "\treturn \"\", 0, false, fmt.Errorf(\"%w（主体 %s 设备 %s 机器 %s）：插入冲突之后\"+",
      "\tif registered >= 0 {\n"
      "\t\treturn LocalBasisRegistry, 0, false, nil\n"
      "\t}\n"
      "\treturn \"\", 0, false, fmt.Errorf(\"%w（主体 %s 设备 %s 机器 %s）：插入冲突之后\"+",
      "pipeline", "TestR16_ZeroInsertWithoutRowIsRefusedOnBothSides",
      "零插入且无册行必须拒",
      fails=(
          ("TestR16_ZeroInsertWithoutRowIsRefusedOnBothSides/写入侧", "T-R16Z"),
      )),
    M("T-R16S", "", "闸门那一侧的截止时刻含同毫秒",
      "internal/dw05/pipeline/pipeline.go",
      "         WHERE recipient_principal = ? AND device_id = ? AND written_ms < ?`,\n"
      "\t\tprincipal, device, cutoff)",
      "         WHERE recipient_principal = ? AND device_id = ? AND written_ms <= ?`,\n"
      "\t\tprincipal, device, cutoff)",
      "pipeline", "TestR16_GateRejectsSameMillisecondEvidence",
      "闸门侧同毫秒也不算"),
    M("T-R16E", "", "依据那一条记错证据时刻（差一毫秒）",
      "internal/dw05/pipeline/log.go",
      "\tif evidenceMS > 0 {\n"
      "\t\tfmt.Fprintf(&sb, \" evidence_ms=%d\", evidenceMS)\n"
      "\t}",
      "\tif evidenceMS > 0 {\n"
      "\t\tif event == EventLocalBasis {\n"
      "\t\t\tevidenceMS++\n"
      "\t\t}\n"
      "\t\tfmt.Fprintf(&sb, \" evidence_ms=%d\", evidenceMS)\n"
      "\t}",
      "pipeline", "TestR13_LocalBasisIsLogged",
      "两条 history 记录都要指向同一条确切的证据",
      fails=(
          ("TestR13_LocalBasisIsLogged/事务里按历史凭据自愈：自愈与依据各一条",
           "T-R16E"),
      )),
    M("T-R16X", "", "把读数专用的口子写回普通包",
      "internal/dw05/pipeline/pipeline.go",
      "// LocalDeviceRecord 是册上一行",
      "// RegisterSomethingForTest 是写回普通包的读数口子（变异用）。\n"
      "func (n *Node) RegisterSomethingForTest() {}\n\n"
      "// LocalDeviceRecord 是册上一行",
      "dwcheck", "TestR16_NoForTestSymbolsInNormalBuild",
      "普通构建里不许有读数专用的导出符号"),
    M("T-R18G", "", "重读到有效册行之后改成拒绝交接",
      "internal/dw05/pipeline/pipeline.go",
      "\t\t\tif !local {\n"
      "\t\t\t\treturn \"\", false, \"设备 \" + device + \" 不归本机（\" + g.n.MachineID +\n"
      "\t\t\t\t\t\"）管，跨机交接不在第一批范围内\", nil\n"
      "\t\t\t}",
      "\t\t\tif local || !local {\n"
      "\t\t\t\treturn \"\", false, \"设备 \" + device + \" 不归本机（\" + g.n.MachineID +\n"
      "\t\t\t\t\t\"）管，跨机交接不在第一批范围内\", nil\n"
      "\t\t\t}",
      "pipeline", "TestR16_GateConsumesInsertConflict",
      "重读到有效册行之后要照常交接"),
    M("T-R18Fp", "", "把截止取数故障折回「未知」继续往下走",
      "internal/dw05/pipeline/pipeline.go",
      "\tcutoffMS, cutoffKnown, cerr := n.acceptCutoffMS(ctx, msgID)\n"
      "\tif cerr != nil {\n",
      "\tcutoffMS, cutoffKnown, cerr := n.acceptCutoffMS(ctx, msgID)\n"
      "\tif cerr != nil {\n"
      "\t\tcutoffMS, cutoffKnown, cerr = 0, false, nil\n"
      "\t}\n"
      "\tif cerr != nil {\n",
      "pipeline", "TestR18_CutoffQueryFailureKeepsPendingAndLeavesNoSideEffect",
      "取数故障不许折成「未知」"),
    M("T-R18P", "", "闸门侧另写一遍取受理时刻（两侧不再共用）",
      "internal/dw05/pipeline/pipeline.go",
      "\tcutoff, known, err := n.acceptCutoffMS(ctx, msgID)\n"
      "\tif err != nil {\n"
      "\t\treturn false, 0, err\n"
      "\t}\n"
      "\tif !known {\n"
      "\t\treturn false, 0, nil\n"
      "\t}\n",
      "\t_, acceptedAt, gerr := n.Ledger.Get(ctx, msgID)\n"
      "\tif gerr != nil {\n"
      "\t\treturn false, 0, nil\n"
      "\t}\n"
      "\tcutoff := dwtime.Millis(acceptedAt)\n",
      "pipeline", "TestR18_BothSidesShareOneCutoffAndKeepFailures",
      "两侧必须共用同一套截止逻辑",
      fails=((
          "TestR18_BothSidesShareOneCutoffAndKeepFailures/两侧共用同一套截止逻辑（结构）",
          "T-R18P"),)),
    M("T-R19G", "", "闸门把取数故障吞掉（直接调 MayHandoff 才看得见）",
      "internal/dw05/pipeline/pipeline.go",
      "\tcutoff, known, err := n.acceptCutoffMS(ctx, msgID)\n"
      "\tif err != nil {\n"
      "\t\treturn false, 0, err\n"
      "\t}\n",
      "\tcutoff, known, err := n.acceptCutoffMS(ctx, msgID)\n"
      "\tif err != nil {\n"
      "\t\treturn false, 0, nil\n"
      "\t}\n",
      "pipeline", "TestR19_GateReturnsTheScanErrorDirectly",
      "闸门必须把取数故障回出来"),
    M("T-R19E", "", "把原 Scan 错误换成一个无关错误",
      "internal/dw05/pipeline/pipeline.go",
      "\t\treturn ledger.BridgeReceipt{}, fmt.Errorf(\"dw05/pipeline: 取受理时刻: %w\", cerr)",
      "\t\treturn ledger.BridgeReceipt{}, fmt.Errorf(\"dw05/pipeline: 取受理时刻: %w\",\n"
      "\t\t\terrors.New(\"某个无关的错误\"))",
      "pipeline", "TestR18_CutoffQueryFailureKeepsPendingAndLeavesNoSideEffect",
      "回出来的必须是原 Scan 错误"),
    M("T-R21T", "", "取不到随机数时回退到确定值（带毫秒）",
      "internal/dw05/ledger/ledger.go",
      "\tif _, err := randRead(b[:]); err != nil {\n"
      "\t\t// 🔴 **不给回退**：回退到带毫秒的确定值理论上会跨机撞令牌，而令牌一撞，\n"
      "\t\t// 两台都会以为自己持有——那比「这一次拿不到令牌」严重得多。\n"
      "\t\treturn \"\", fmt.Errorf(\"dw05/ledger: 取认领令牌的随机数失败: %w\", err)\n"
      "\t}",
      "\tif _, err := randRead(b[:]); err != nil {\n"
      "\t\t_ = err\n"
      "\t\treturn hex.EncodeToString([]byte(\"fallback-token\")), nil\n"
      "\t}",
      "ledger", "TestR8_ClaimTokenHasNoFallback",
      "取不到随机数必须失败、不给回退"),
    M("T-R22S", "（变体）", "把 randRead 这个包私有接缝改成导出符号",
      "internal/dw05/ledger/ledger.go",
      "var randRead = rand.Read",
      "var RandRead = rand.Read\n\nvar randRead = RandRead",
      "dwcheck", "TestR22_ExportedAPISurfaceIsReviewed",
      "导出面长出东西必须被逮住"),
    M("T-P02b", "P0-2", "去掉明确授权门（只看有没有报错）",
      "internal/dw05/pipeline/pipeline.go",
      "\tif !decision.Allow {",
      "\tif false && !decision.Allow {",
      "pipeline", "TestR6_P02_AuthzAllowGate",
      "判定不放行时必须拒"),
    M("T-P14", "P1-4", "只对活跃行校验摘要（去掉冻结）",
      "internal/dw05/ledger/ledger.go",
      '\tif frozen != "" && frozen != digest {',
      '\tif false && frozen != "" && frozen != digest {',
      "ledger", "TestR6_P14_DigestFreezeBothReadings",
      "失效之后同键异内容仍必须被拒",
      fails=(("TestR6_P14_DigestFreezeBothReadings/失效后同键异内容_必须被拒", "T-P14"),)),
    M("T-P15", "P1-5", "把展示面的迟到判定改回按方向比较",
      "internal/dw05/render/render.go",
      "\tif incoming.Version > current.Version {\n\t\treturn incoming\n\t}\n\treturn current",
      "\torder := map[ledger.State]int{ledger.Accepted: 1, ledger.Stored: 2,\n"
      "\t\tledger.Given: 3, ledger.Failed: 3}\n"
      "\tif order[incoming.State] > order[current.State] {\n\t\treturn incoming\n\t}\n\treturn current",
      "render", "TestR6RegressP15AdvanceBlocksAuthoritativeDowngrade",
      "被方向比较挡掉了"),
]


def run(cmd, cwd=None, env=None):
    if cwd is None:
        cwd = ROOT
    e = dict(os.environ)
    if env:
        e.update(env)
    return subprocess.run(cmd, cwd=cwd, env=e, capture_output=True, text=True)


def parse_json_tests(stdout, want_pkg=""):
    """把 go test -json 解析成 {完整测试路径: 记录}。

    pkg_mismatch 记下不属于 want_pkg 的那些事件：跑错包也算不得数。"""
    tests = {}
    pkg_output = []
    pkg_mismatch = set()
    saw_any = False
    for line in stdout.splitlines():
        line = line.strip()
        if not line or not line.startswith("{"):
            continue
        try:
            ev = json.loads(line)
        except json.JSONDecodeError:
            continue
        saw_any = True
        pkg = ev.get("Package", "")
        if want_pkg and pkg and pkg != want_pkg:
            pkg_mismatch.add(pkg)
            continue
        name = ev.get("Test")
        if not name:
            if ev.get("Output"):
                pkg_output.append(ev["Output"])
            continue
        rec = tests.setdefault(name, {"action": "", "output": [], "pkg": pkg})
        if ev.get("Output"):
            rec["output"].append(ev["Output"])
        if ev.get("Action") in ("pass", "fail", "skip"):
            rec["action"] = ev["Action"]
    return tests, "".join(pkg_output), pkg_mismatch, saw_any


def leaves_under(tests, name):
    """目标测试自己与它的全部子测试里，**没有再往下分**的那些（叶）。"""
    scope = [k for k in tests if k == name or k.startswith(name + "/")]
    return [k for k in scope
            if not any(o != k and o.startswith(k + "/") for o in scope)]


# Go 把一次失败打成「    文件_test.go:行号: 文案」。t.Logf 打出来的长相一样，
# 所以不能只看长相；下面那个函数靠位置区分：t.Fatalf 之后测试就停了，
# 于是**失败叶里最后一条**位置行就是那次失败本身。
_POS_LINE = re.compile(r"^\s+(\w+_test\.go):(\d+): (.*)$")


def failing_assertion(rec, code):
    """从一个**失败**测试自己的输出里，找带着 code 的那条位置行。

    返回 (文件, 行号, 文案, 其余位置行条数)；找不到带码的返回 None。"""
    hits = []
    for chunk in rec["output"]:
        for line in chunk.splitlines():
            m = _POS_LINE.match(line)
            if m:
                hits.append((m.group(1), int(m.group(2)), m.group(3)))
    coded = [h for h in hits if code in h[2]]
    if not coded:
        return None
    if len(coded) > 1:
        # 同一个叶里出现了多行带同一个码：源码那一侧已经拒了，这里再兜一次。
        return None
    h = coded[0]
    return h[0], h[1], h[2], len(hits) - 1


# SCAN_ROOT 是**唯一的扫描根**。
SCAN_ROOT = [ROOT]


def assertscan(file_path, line, code, want_all=False):
    """调 go 那边的类型化扫描器核断言。返回 (结果字典, 说明)。"""
    args = ["go", "run", "./tools/dw05-mutation/assertscan",
            "-file", file_path, "-code", code]
    if want_all:
        args.append("-all")
    else:
        args += ["-line", str(line)]
    proc = run(args, cwd=SCAN_ROOT[0])
    if proc.returncode != 0:
        return None, f"AST 扫描失败：{proc.stdout.strip()} {proc.stderr.strip()}"
    try:
        return json.loads(proc.stdout.strip().splitlines()[-1]), ""
    except (json.JSONDecodeError, IndexError) as e:
        return None, f"AST 扫描输出读不了：{e}"


def verify_failure_call(file, line, code, pkg):
    """按 **AST** 核那一行：它必须是一次专用失败调用，而且这个码在整个文件里
    只出现在它这一处。

    🔴 目标包里没有这个文件就直接拒，**不回退到别的包**：同名 _test.go 在好几个
    包里都有，回退等于核到另一个包的同名文件上去。"""
    if not pkg:
        return False, "这条变异没有写目标包，无从定位源码"
    rel = f"internal/dw05/{pkg}/{file}"
    if not (SCAN_ROOT[0] / rel).exists():
        return False, f"目标包 {pkg} 里没有 {file}（不回退到别的包）"
    info, why = assertscan(rel, line, code)
    if info is None:
        return False, why
    at = info.get("at_line") or []
    if not at:
        return False, f"{rel}:{line} 不是一次专用失败调用（t.Logf 之类不算）"
    if len(at) > 1:
        return False, f"{rel}:{line} 上有 {len(at)} 次失败调用，位置不唯一"
    if not at[0].get("has_code"):
        return False, f"{rel}:{line} 的失败调用实参里没有 {code}"
    withcode = info.get("with_code") or []
    if len(withcode) != 1:
        return False, (f"断言码 {code} 在 {rel} 里出现在 "
                       f"{[h['line'] for h in withcode]} 这些失败调用上，不唯一")
    return True, ""


def code_occurrences(code):
    """数这个码在**源码**里出现在几处断言上。"""
    n = []
    base = SCAN_ROOT[0] / "internal/dw05"
    for sub in sorted(os.listdir(base)):
        d = base / sub
        if not d.is_dir():
            continue
        for f in sorted(os.listdir(d)):
            if not f.endswith("_test.go"):
                continue
            path = d / f
            for i, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
                if code in line:
                    n.append(f"{sub}/{f}:{i}")
    return n


def render_log(tests, pkg_out, phase):
    """把解析结果还原成人读的日志，并标明是哪一轮（基线／变异／还原）。"""
    lines = [f"## 轮次 {phase}\n"]
    for name in sorted(tests):
        rec = tests[name]
        lines.append(f'=== {name} [{rec["action"] or "running"}]\n')
        lines.extend(rec["output"])
    if pkg_out:
        lines.append("=== (package level)\n")
        lines.append(pkg_out)
    return "".join(lines)


def leaf_verdict(tests, name, phase):
    """基线与还原这两轮的判法：目标**每一个叶**都要真的跑到并且通过。"""
    scope = leaves_under(tests, name)
    if not scope:
        return False, f"{phase}：-run 没有选中 {name} 的任何叶"
    bad = []
    for leaf in scope:
        act = tests[leaf]["action"]
        if act != "pass":
            bad.append(f"{leaf}={act or '未收尾'}")
    if bad:
        return False, f"{phase}：这些叶没有跑到并通过 {bad}"
    return True, ""


def failure_calls_in(pkg, file, code=""):
    """列出某个测试文件里**全部**真实失败调用（Fatal／Fatalf／Error／Errorf，
    接收者按类型绑到 *testing.T／B／F 上）的行区间。结果缓存。

    返回 [(起行, 止行, 是否带 code)]；文件不在目标包里或类型解不出来返回 None。"""
    key = (pkg, file, code)
    if key in _FAIL_CALL_CACHE:
        return _FAIL_CALL_CACHE[key]
    rel = f"internal/dw05/{pkg}/{file}"
    if not (SCAN_ROOT[0] / rel).exists():
        _FAIL_CALL_CACHE[key] = None
        return None
    info, _ = assertscan(rel, 0, code, want_all=True)
    spans = None
    if info is not None:
        spans = [(h["line"], h.get("end_line") or h["line"], bool(h.get("has_code")))
                 for h in (info.get("all") or [])]
    _FAIL_CALL_CACHE[key] = spans
    return spans


_FAIL_CALL_CACHE = {}


def real_failure_calls(pkg, rec, code=""):
    """从一个测试**自己**的输出里，取出落在真实失败调用上的那些 AST 调用点。

    返回 (多重集, 说明)。多重集的元素是 (文件, 调用起行)；说明非空表示核不了。
    t.Logf 打出来的位置行不在失败调用区间里，所以不计。
    """
    hits = []
    for chunk in rec["output"]:
        for line in chunk.splitlines():
            m = _POS_LINE.match(line)
            if m:
                hits.append((m.group(1), int(m.group(2))))
    out = []
    for file, ln in hits:
        spans = failure_calls_in(pkg, file, code)
        if spans is None:
            return None, f"{file} 核不了（不在目标包里，或类型解不出来）"
        for lo, hi, _ in spans:
            if lo <= ln <= hi:
                out.append((file, lo))
                break
    return out, ""


_LOC_FORM = re.compile(r"^(\w+_test\.go):(\d+)$")


def resolve_declared_site(pkg, where):
    """把一条声明里的「断言码」或「文件:行」解成 (文件, AST 调用起行)。

    返回 (位置, 说明)；说明非空表示解不了。
    """
    m = _LOC_FORM.match(where)
    if m:
        file, ln = m.group(1), int(m.group(2))
        spans = failure_calls_in(pkg, file)
        if spans is None:
            return None, f"{file} 不在包 {pkg} 里，或类型解不出来"
        for lo, hi, _ in spans:
            if lo <= ln <= hi:
                return (file, lo), ""
        return None, f"{file}:{ln} 不落在任何一次真实失败调用上"
    code = code_of(where)
    occ = code_occurrences(code)
    if len(occ) != 1:
        return None, f"断言码 {code} 在源码里出现在 {len(occ)} 处：{occ}"
    file = occ[0].split("/")[-1].split(":")[0]
    ln = int(occ[0].rsplit(":", 1)[1])
    spans = failure_calls_in(pkg, file, code)
    if spans is None:
        return None, f"{file} 不在包 {pkg} 里，或类型解不出来"
    for lo, hi, has in spans:
        if lo <= ln <= hi:
            if not has:
                return None, f"{file}:{lo} 那一次失败调用的实参里没有 {code}"
            return (file, lo), ""
    return None, f"{code} 所在的 {file}:{ln} 不落在任何一次真实失败调用上"


def classify(build, proc, mut, baseline_ok, baseline_why, baseline_leaves=None):
    """变异那一轮算 RED_OK，要同时满足：

      1. 编译过；
      2. 补丁前基线那一轮，目标的**每一个叶**都真的跑到并通过；
      3. JSON 事件完整（目标叶有收尾动作）、且都来自**指定的那个包**；
      4. 目标自己或它的某个叶 fail；
      5. 那个失败叶**自己**的输出里，最后那条失败位置行带着这一条变异的
         **专属**断言码。"""
    if build.returncode != 0:
        return COMPILE_ERROR, (build.stdout + build.stderr)
    if not baseline_ok:
        return BASELINE_NOT_GREEN, (
            baseline_why + "\n\n" + proc.stdout + proc.stderr)
    tests, pkg_out, mismatch, saw_any = parse_json_tests(proc.stdout, mut["want_pkg"])
    log = render_log(tests, pkg_out, "变异") or (proc.stdout + proc.stderr)
    if not saw_any:
        return INCOMPLETE_EVENTS, log + "\n# go test -json 没有给出任何事件\n"
    if mismatch:
        return WRONG_PACKAGE, log + f"\n# 事件来自别的包 {sorted(mismatch)}\n"
    name = mut["test"]
    scope = leaves_under(tests, name)
    if not scope:
        return WRONG_TEST, log + f"\n# -run 没有选中 {name} 的任何叶\n"
    unfinished = [k for k in scope if tests[k]["action"] == ""]
    if unfinished:
        return INCOMPLETE_EVENTS, log + f"\n# 这些叶没有收尾动作 {unfinished}\n"
    if baseline_leaves is not None:
        gone = sorted(set(baseline_leaves) - set(scope))
        extra = sorted(set(scope) - set(baseline_leaves))
        if gone or extra:
            return WRONG_TEST, log + (
                f"\n# 叶的集合与基线不一致：少了 {gone}、多了 {extra}——"
                f"变异把被测用例的形状改了，这一轮读数比的不是同一组判据\n")
    skipped = sorted(k for k in scope if tests[k]["action"] == "skip")
    if skipped:
        return WRONG_TEST, log + (
            f"\n# 这些叶在变异那一轮被 skip 了 {skipped}——基线里它们是跑到并通过的，"
            f"skip 掉等于这一片判据这一轮没跑\n")
    if baseline_leaves is not None and len(baseline_leaves) > 1 and not mut["fails"]:
        # 顺带把实际的失败调用点列出来，作者照着登记即可（少一轮来回）。
        seen = []
        for leaf in sorted(k for k in scope if tests[k]["action"] == "fail"):
            calls, _ = real_failure_calls(mut["pkg"], tests[leaf], mut["code"])
            for file, line in (calls or []):
                seen.append((leaf, file, line))
        return DECLARATION_BAD, log + (
            f"\n# 基线有 {len(baseline_leaves)} 片叶却没有登记 fails："
            f"{sorted(baseline_leaves)}——要固定叶身份的变异一律显式登记；"
            f"实际失败调用 {seen}\n")
    strangers, selfFailing = [], []
    for k, rec in tests.items():
        if rec["action"] != "fail" or k in scope:
            continue
        # k 与目标的关系有三种：目标自己／目标的祖先／目标的后代（非叶）。
        # 这三种都可能只是**纯传播**（因为底下某个叶红了才跟着红）。
        related = k == name or name.startswith(k + "/") or k.startswith(name + "/")
        if related:
            calls, _ = real_failure_calls(mut["pkg"], rec, mut["code"])
            if calls:
                selfFailing.append(k)
            continue
        strangers.append(k)
    if strangers:
        return MIXED_FAILURES, log + f"\n# 目标叶之外还有失败的叶 {strangers}\n"
    # 自己也有失败输出的祖先／后代算进「其他失败」那一笔，按声明比对（见下）。
    failed = [k for k in scope if tests[k]["action"] == "fail"]
    if not failed:
        other = [k for k, rec in tests.items() if rec["action"] == "fail"]
        if other:
            return WRONG_TEST, log + f"\n# 红的是 {other}，不是 {name}\n"
        return NOT_RED, log
    code = mut["code"]
    # 🔴 一处断言一个码：源码里同一个码出现在多处断言上时，「咬住的是哪一句」
    # 就说不清了。这属于**配置失败**，单独报，不混进目标红的计数里。
    occ = code_occurrences(code)
    if len(occ) != 1:
        return CODE_NOT_UNIQUE_IN_SOURCE, log + (
            f'\n# 断言码 {code} 在源码里出现在 {len(occ)} 处：{occ}\n')
    # 原来的判法在第一片带码的叶上就 return 了，后面的叶压根没核——于是
    # 「第二片叶夹带一条无关 Errorf」能过，而「把同一条错误挪到第一片叶」反被拒。
    # 现在：把**每一片失败的叶**（含自身也有失败输出的祖先／后代）里的真实失败
    # 调用全都取出来，按 (叶路径, 文件, AST 调用起行) 组成多重集，与声明逐项比。
    want, bad = [], []
    if mut["fails"]:
        for leaf, where in mut["fails"]:
            site, why = resolve_declared_site(mut["pkg"], where)
            if site is None:
                bad.append(f"{leaf} ← {where}：{why}")
            else:
                want.append((leaf, site[0], site[1]))
        if bad:
            return DECLARATION_BAD, log + f"\n# 声明解不开：{bad}\n"
        own_site, why = resolve_declared_site(mut["pkg"], mut["id"])
        if own_site is None:
            return DECLARATION_BAD, log + f"\n# 本变异自己的断言码解不开：{why}\n"
        if not any(w[1:] == own_site for w in want):
            return DECLARATION_BAD, log + (
                f"\n# 声明里没有一条指向本变异的断言码 {code}"
                f"（{own_site[0]}:{own_site[1]}）——那这次红咬的就不是这条判据\n")
    else:
        own_site, why = resolve_declared_site(mut["pkg"], mut["id"])
        if own_site is None:
            return DECLARATION_BAD, log + f"\n# 本变异自己的断言码解不开：{why}\n"
        if len(failed) != 1:
            # 顺带把实际的失败调用点列出来，作者照着登记即可（少一轮来回）。
            seen = []
            for leaf in sorted(failed):
                calls, _ = real_failure_calls(mut["pkg"], tests[leaf], code)
                for file, line in (calls or []):
                    seen.append((leaf, file, line))
            return MIXED_FAILURES, log + (
                f"\n# 没有登记 fails 时只许一片叶红，实际红了 {sorted(failed)}——"
                f"多片就要逐条登记完整路径，不许用一个码代表好几片；"
                f"实际失败调用 {seen}\n")
        want = [(failed[0], own_site[0], own_site[1])]

    got = []
    for leaf in sorted(set(failed) | set(selfFailing)):
        calls, why = real_failure_calls(mut["pkg"], tests[leaf], code)
        if calls is None:
            return WRONG_ASSERTION, log + f"\n# {leaf} 的失败位置核不了：{why}\n"
        if not calls:
            # 这一片 fail 了却没有任何真实失败调用：要么是纯传播（祖先），
            # 要么是 panic／超时之类。前者 selfFailing 不该收它，后者不算目标红。
            if leaf in failed and leaf not in selfFailing:
                return OTHER_FAILURE, log + (
                    f"\n# {leaf} 红了，但它自己没有任何真实失败调用"
                    f"（panic、超时或框架层失败）\n")
            continue
        for file, line in calls:
            got.append((leaf, file, line))

    cw, cg = Counter(want), Counter(got)
    if not any(g[1:] == own_site for g in got):
        # 带码那一处压根没红：这次红咬的不是这条判据，单独报，不与「夹带」混。
        return WRONG_ASSERTION, log + (
            f"\n# 没有一处失败落在带码那一句上（{own_site[0]}:{own_site[1]}，{code}）；"
            f"实际失败调用 {sorted(cg.elements())}\n")
    if cw != cg:
        missing = sorted((cw - cg).elements())
        extra = sorted((cg - cw).elements())
        return MIXED_FAILURES, log + (
            f"\n# 失败调用的多重集与声明对不上："
            f"声明 {sorted(cw.elements())}、实际 {sorted(cg.elements())}；"
            f"缺失 {missing}、额外 {extra}——"
            f"缺失说明那一处悄悄不红了，额外说明另有失败夹带进来\n")

    # 多重集对上了，再按 AST 核带码那一处本身：它必须是一次真实失败调用，
    # 而且这个码在整个文件里只出现在它那一处。
    ok, why = verify_failure_call(own_site[0], own_site[1], code, mut["pkg"])
    if not ok:
        return WRONG_ASSERTION, log + f"\n# 带码那一处核不过：{why}\n"
    hit_leaves = sorted({w[0] for w in want if w[1:] == own_site})
    return TARGET_ASSERTION_FAILED, log + (
        f"\n# 咬住的是 {own_site[0]}:{own_site[1]}（{code}），"
        f"红在 {hit_leaves}；全部失败调用 {sorted(cg.elements())}\n")


def snapshot_manifest(root):
    """把一棵树的**每一个文件**算成 (相对路径, sha256)，并给出整棵树的根摘要。"""
    files = {}
    for path in sorted(root.rglob("*")):
        if path.is_dir() or path.is_symlink():
            continue
        rel = str(path.relative_to(root))
        files[rel] = hashlib.sha256(path.read_bytes()).hexdigest()
    joined = "\n".join(f"{k} {v}" for k, v in sorted(files.items()))
    return {"root_digest": hashlib.sha256(joined.encode()).hexdigest(),
            "file_count": len(files), "files": files}


TOOL_DIR = "tools/dw05-mutation"


def tool_digest(root):
    """工具自身（run.py 与 assertscan，变异表就在 run.py 里）的字节摘要。

    读数留档（`*.md`）不算在内：它是**跑出来的结果**，不是判法的一部分；
    把它算进去的话，每补一次读数留档都会判成「工具漂移」。
    """
    base = Path(root) / TOOL_DIR
    parts = []
    for path in sorted(base.rglob("*")):
        if path.is_dir() or path.is_symlink() or path.suffix in (".pyc", ".md"):
            continue
        parts.append(f"{path.relative_to(base)} "
                     f"{hashlib.sha256(path.read_bytes()).hexdigest()}")
    return hashlib.sha256("\n".join(parts).encode()).hexdigest(), len(parts)


def make_worktree(dest, commit=None, src_root=None):
    """把当前工作树整份拷到 dest，并回出那棵树的根。

    用 git 来拷：只带版本控制里的内容，省掉 .git 与各种缓存。"""
    src = Path(src_root) if src_root else ROOT
    dest.mkdir(parents=True, exist_ok=True)
    if commit:
        proc = subprocess.run(["git", "-C", str(src), "archive", "--format=tar", commit],
                              capture_output=True)
        if proc.returncode != 0:
            raise RuntimeError(f"取干净快照失败：{proc.stderr.decode(errors='replace')}")
        tar = subprocess.run(["tar", "-x", "-C", str(dest)], input=proc.stdout,
                             capture_output=True)
        if tar.returncode != 0:
            raise RuntimeError(f"展开干净快照失败：{tar.stderr.decode(errors='replace')}")
        return dest
    # 🔴 **工作树的当下状态**，不是「版本控制里那一份」：这一轮还没提交的改动
    # 与新增文件必须一起拷过去，否则跑的是上一个提交，读数对不上手里的代码。
    files = []
    for args in (["ls-files", "-z"],
                 ["ls-files", "--others", "--exclude-standard", "-z"]):
        proc = subprocess.run(["git", "-C", str(src)] + args,
                              capture_output=True, check=True)
        files.extend(f for f in proc.stdout.split(b"\x00") if f)
    for rel in files:
        relp = rel.decode()
        srcf = src / relp
        if not srcf.exists():
            continue
        out = dest / relp
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_bytes(srcf.read_bytes())
    # go.work／vendor 之类未入库但编译要用的东西：有就一并带上。
    for extra in ("go.sum", "go.mod"):
        srcf = src / extra
        if srcf.exists():
            (dest / extra).write_bytes(srcf.read_bytes())
    return dest


def repo_fingerprint():
    """原仓的指纹：git status 的输出，**加上**全部受影响文件的字节摘要。"""
    proc = subprocess.run(["git", "-C", str(ROOT), "status", "--porcelain"],
                          capture_output=True, text=True)
    digests = []
    for sub in ("internal/dw05", "tools/dw05-mutation"):
        base = ROOT / sub
        if not base.exists():
            continue
        for path in sorted(base.rglob("*")):
            if path.is_dir() or path.is_symlink():
                continue
            digests.append(f"{path.relative_to(ROOT)} "
                           f"{hashlib.sha256(path.read_bytes()).hexdigest()}")
    return proc.stdout + "\n".join(digests)


def restore_from_backup(backups, root=None):
    """从一次性副本把原件按字节拷回，并把副本删掉。

    🔴 副本是**第二份证据**：内存里那一份与盘上那一份都要能把文件还原成同一个
    摘要。两者对不上就说明这一轮已经不可信了。
    """
    for f in list(backups):
        path = (root or ROOT) / f
        copy = path.with_suffix(path.suffix + ".dw05-mut-backup")
        if copy.exists():
            path.write_bytes(copy.read_bytes())
            copy.unlink()
        else:
            path.write_bytes(backups[f][0])


def file_digest(path):
    """原件摘要，用来核「复原之后与补丁之前逐字节相同」。"""
    return hashlib.sha256(path.read_bytes()).hexdigest()


# 原先用 path.write_text(..., encoding="utf-8") 回写：Python 的文本模式会按
def _crlf_variant(b):
    """把 LF 锚点换成 CRLF 形态，用来在 CRLF 文件里找跨行锚点。"""
    return b.replace(b"\r\n", b"\n").replace(b"\n", b"\r\n")


def patch_bytes(path, find, replace):
    """在原始字节上做一次替换。返回 (ok, 说明)。"""
    raw = path.read_bytes()
    fb, rb = find.encode("utf-8"), replace.encode("utf-8")
    if fb in raw:
        path.write_bytes(raw.replace(fb, rb, 1))
        return True, ""
    fb2, rb2 = _crlf_variant(fb), _crlf_variant(rb)
    if fb2 in raw:
        path.write_bytes(raw.replace(fb2, rb2, 1))
        return True, ""
    return False, "锚点找不到（按 LF 与 CRLF 两种行尾都找过）"


def apply_patch(mut, backups, root=None):
    """按顺序打上这条变异的全部补丁。

    一条变异允许改**多处**：有些保护是分两段写的（比如终态守卫同时写在
    Go 的前置检查和那句 SQL 的 WHERE 里），只掐掉一段的话，行为不变、
    只有错误类型变了——那种红咬不到判据本身。

    返回 (ok, 说明)。锚点找不到是工具问题，不是变异结果。
    """
    for file, find, replace in mut["patches"]:
        path = (root or ROOT) / file
        if file not in backups:
            raw, digest = path.read_bytes(), file_digest(path)
            copy = path.with_suffix(path.suffix + ".dw05-mut-backup")
            copy.write_bytes(raw)
            backups[file] = (raw, digest)
        ok, why = patch_bytes(path, find, replace)
        if not ok:
            return False, f"{why}：{file}（补丁已过期）"
    return True, ""


# —— 工具自测：判定能不能被糊弄 ——
_PKG_ENV = PKG + "/envelope"

_L_CODE = 119      # [DW05-MUT-T-73] 那一句 Fatalf
_L_OTHER = 90      # 另一处真实失败（Fatal）
_L_SECOND = 139    # 第二片叶那一处真实失败（Fatalf）
_L_LOG = 82        # 不是失败调用的行：日志才落在这里


def _ev(action, test=None, output=None):
    e = {"Action": action, "Package": _PKG_ENV}
    if test:
        e["Test"] = test
    if output:
        e["Output"] = output
    return e


_FOOL_LOOSE_WORDING = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:90: 夹具准备失败：临时目录不可写，"
        "这类环境问题必须拒绝当成判据红点\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

_FOOL_PASSING_SIBLING = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("run", "TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际"),
    _ev("output", "TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际",
        "    envelope_test.go:119: [DW05-MUT-T-73] 这一例是辅助日志，它通过了\n"),
    _ev("pass", "TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际"),
    _ev("run", "TestAD002_S01_FourWayConsistency/夹具"),
    _ev("output", "TestAD002_S01_FourWayConsistency/夹具",
        "    envelope_test.go:90: 临时目录不可写\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency/夹具"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

_FOOL_LOG_THEN_FAIL = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:82: [DW05-MUT-T-73] 这一行是普通日志\n"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:90: 夹具准备失败：临时目录不可写\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

# 真·目标断言失败：码出现在失败叶自己那条**最后的**位置行上。
_HONEST_CASE = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("run", "TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际"),
    _ev("output", "TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际",
        "    envelope_test.go:119: [DW05-MUT-T-73] 绑定代际过期必须拒；实为 <nil>\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

_FOOL_ERRORF_THEN_LOG = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:90: 夹具准备失败：临时目录不可写\n"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:82: [DW05-MUT-T-73] 这一行是普通日志，不是失败\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

_FOOL_FATAL_THEN_CLEANUP = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:90: 夹具准备失败\n"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:82: [DW05-MUT-T-73] 收尾时打的一行\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

_FOOL_TWO_ERRORFS_A = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:119: [DW05-MUT-T-73] 绑定代际过期必须拒；实为 <nil>\n"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:90: 另一处无关失败\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]
_FOOL_TWO_ERRORFS_B = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:90: 另一处无关失败\n"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:119: [DW05-MUT-T-73] 绑定代际过期必须拒；实为 <nil>\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]


# 构造八：两个失败子叶，只有一个带码。另一条判据也红了，说不清是哪一条咬的。
_FOOL_TWO_FAILING_LEAVES = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("run", "TestAD002_S01_FourWayConsistency/甲"),
    _ev("output", "TestAD002_S01_FourWayConsistency/甲",
        "    envelope_test.go:119: [DW05-MUT-T-73] 绑定代际过期必须拒；实为 <nil>\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency/甲"),
    _ev("run", "TestAD002_S01_FourWayConsistency/乙"),
    _ev("output", "TestAD002_S01_FourWayConsistency/乙",
        "    envelope_test.go:139: 另一条判据也红了\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency/乙"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

# 构造九：父自己 Errorf，外加目标子叶失败。父不是纯传播。
_FOOL_PARENT_SELF_FAIL = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        "    envelope_test.go:90: 父自己这一处也红了\n"),
    _ev("run", "TestAD002_S01_FourWayConsistency/甲"),
    _ev("output", "TestAD002_S01_FourWayConsistency/甲",
        "    envelope_test.go:119: [DW05-MUT-T-73] 绑定代际过期必须拒；实为 <nil>\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency/甲"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

# 构造十：三层、单叶、**纯传播**——两级父测试都只是跟着红。这一种必须被接受。
_HONEST_THREE_LEVEL = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("run", "TestAD002_S01_FourWayConsistency/甲"),
    _ev("run", "TestAD002_S01_FourWayConsistency/甲/乙"),
    _ev("output", "TestAD002_S01_FourWayConsistency/甲/乙",
        "    envelope_test.go:119: [DW05-MUT-T-73] 绑定代际过期必须拒；实为 <nil>\n"),
    _ev("fail", "TestAD002_S01_FourWayConsistency/甲/乙"),
    _ev("fail", "TestAD002_S01_FourWayConsistency/甲"),
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]

_FOOL_SUBSTITUTED_LEAF = [
    _ev("run", "TestR6_P02_AdmissionIsAtomic"),
    _ev("run", "TestR6_P02_AdmissionIsAtomic/受理在原子提交内部失败时去重也不留"),
    _ev("output", "TestR6_P02_AdmissionIsAtomic/受理在原子提交内部失败时去重也不留",
        "    r6_admit_test.go:189: [DW05-MUT-T-78] 受理在事务里回滚了，去重记录却留下了\n"),
    _ev("fail", "TestR6_P02_AdmissionIsAtomic/受理在原子提交内部失败时去重也不留"),
    # 声明里那一片**变绿了**（本该红）。
    _ev("run", "TestR6_P02_AdmissionIsAtomic/受理失败时去重记录也不留"),
    _ev("pass", "TestR6_P02_AdmissionIsAtomic/受理失败时去重记录也不留"),
    # 却另有一个**无关**的夹具叶红了。
    _ev("run", "TestR6_P02_AdmissionIsAtomic/注销夹具"),
    _ev("output", "TestR6_P02_AdmissionIsAtomic/注销夹具",
        "    r6_admit_test.go:250: 注销夹具准备失败\n"),
    _ev("fail", "TestR6_P02_AdmissionIsAtomic/注销夹具"),
    _ev("fail", "TestR6_P02_AdmissionIsAtomic"),
]

# 共同前提：这条变异**声明**会弄红两片叶——甲（带码那一处 119）与乙（139）。
_T73_TWO = (
    ("TestAD002_S01_FourWayConsistency/甲", "T-73"),
    ("TestAD002_S01_FourWayConsistency/乙", f"envelope_test.go:{_L_SECOND}"),
)


def _leaf(name, lines):
    """造一片叶：按给定的 (行号, 文案) 逐条打出位置行，然后 fail。"""
    out = [_ev("run", name)]
    for ln, text in lines:
        out.append(_ev("output", name, f"    envelope_test.go:{ln}: {text}\n"))
    out.append(_ev("fail", name))
    return out


_CODE_TEXT = "[DW05-MUT-T-73] 绑定代际过期必须拒；实为 <nil>"
_SECOND_TEXT = "同一条判据的第二面也红了"
_STRAY_TEXT = "另一处无关失败（夹带的 Errorf）"

# 构造十二：**后叶夹杂**。甲照声明红在 119，乙也照声明红在 139，
# 但乙里**多夹了一条无关的 Errorf**。
#
# 🔴 这就是被用上的那个口子：旧判法在甲那一片咬住之后就 return 了，
# 后面的叶压根没核，于是这条夹带照样过。
_FOOL_TRAILING_CONTAMINATION = (
    [_ev("run", "TestAD002_S01_FourWayConsistency")]
    + _leaf("TestAD002_S01_FourWayConsistency/甲", [(_L_CODE, _CODE_TEXT)])
    + _leaf("TestAD002_S01_FourWayConsistency/乙",
            [(_L_SECOND, _SECOND_TEXT), (_L_OTHER, _STRAY_TEXT)])
    + [_ev("fail", "TestAD002_S01_FourWayConsistency")]
)

# 构造十三：**反序**。同样的内容，乙在前、甲在后——结论必须与顺序无关。
_FOOL_TRAILING_CONTAMINATION_REVERSED = (
    [_ev("run", "TestAD002_S01_FourWayConsistency")]
    + _leaf("TestAD002_S01_FourWayConsistency/乙",
            [(_L_SECOND, _SECOND_TEXT), (_L_OTHER, _STRAY_TEXT)])
    + _leaf("TestAD002_S01_FourWayConsistency/甲", [(_L_CODE, _CODE_TEXT)])
    + [_ev("fail", "TestAD002_S01_FourWayConsistency")]
)

# 老实的两片叶：甲 119、乙 139，各一处，顺序两种都必须**接受**。
_HONEST_TWO_LEAVES = (
    [_ev("run", "TestAD002_S01_FourWayConsistency")]
    + _leaf("TestAD002_S01_FourWayConsistency/甲", [(_L_CODE, _CODE_TEXT)])
    + _leaf("TestAD002_S01_FourWayConsistency/乙", [(_L_SECOND, _SECOND_TEXT)])
    + [_ev("fail", "TestAD002_S01_FourWayConsistency")]
)
_HONEST_TWO_LEAVES_REVERSED = (
    [_ev("run", "TestAD002_S01_FourWayConsistency")]
    + _leaf("TestAD002_S01_FourWayConsistency/乙", [(_L_SECOND, _SECOND_TEXT)])
    + _leaf("TestAD002_S01_FourWayConsistency/甲", [(_L_CODE, _CODE_TEXT)])
    + [_ev("fail", "TestAD002_S01_FourWayConsistency")]
)

# 构造十四：**同路径换原因**。叶路径一模一样、数量也一样，
# 但乙红在另一处失败调用上（90，不是声明的 139）。
_FOOL_SAME_PATH_OTHER_CAUSE = (
    [_ev("run", "TestAD002_S01_FourWayConsistency")]
    + _leaf("TestAD002_S01_FourWayConsistency/甲", [(_L_CODE, _CODE_TEXT)])
    + _leaf("TestAD002_S01_FourWayConsistency/乙", [(_L_OTHER, "换了个原因红的")])
    + [_ev("fail", "TestAD002_S01_FourWayConsistency")]
)

# 构造十五：**祖先仅日志**。父只打了一条日志（82 行不是失败调用），
# 目标叶照常红在 119。这一种必须**接受**。
#
# 🔴 旧判法按「打出过位置行」判自身失败，于是父打一行日志就被算成另一处失败，
# 一次本来干净的读数被无端拒掉。
_HONEST_ANCESTOR_LOG_ONLY = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("output", "TestAD002_S01_FourWayConsistency",
        f"    envelope_test.go:{_L_LOG}: 夹具就绪，开始逐例\n"),
] + _leaf("TestAD002_S01_FourWayConsistency/甲", [(_L_CODE, _CODE_TEXT)]) + [
    _ev("fail", "TestAD002_S01_FourWayConsistency"),
]


# 构造十一那一组事件属于 pipeline 包：包名要跟着对上，否则判定先在「事件来自别的包」
# 那一关就拦下了，核不到它本来要核的那件事。
_FOOL_SUBSTITUTED_LEAF = [
    {**e, "Package": PKG + "/pipeline"} for e in _FOOL_SUBSTITUTED_LEAF
]


_FOOL_SHRUNK_TO_ONE_LEAF = (
    [_ev("run", "TestAD002_S01_FourWayConsistency")]
    + _leaf("TestAD002_S01_FourWayConsistency/甲", [(_L_CODE, _CODE_TEXT)])
    + [_ev("fail", "TestAD002_S01_FourWayConsistency")]
)

_FOOL_SIBLING_SKIPPED = (
    [_ev("run", "TestAD002_S01_FourWayConsistency")]
    + _leaf("TestAD002_S01_FourWayConsistency/甲", [(_L_CODE, _CODE_TEXT)])
    + [_ev("run", "TestAD002_S01_FourWayConsistency/乙"),
       _ev("skip", "TestAD002_S01_FourWayConsistency/乙"),
       _ev("fail", "TestAD002_S01_FourWayConsistency")]
)


_FOOL_TWO_LEAVES_UNDECLARED = _HONEST_TWO_LEAVES


# 基线那一轮：父通过、目标叶 skip。旧判法只看顶层 pass，于是记成绿。
_FOOL_SKIPPED_LEAF = [
    _ev("run", "TestAD002_S01_FourWayConsistency"),
    _ev("run", "TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际"),
    _ev("skip", "TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际"),
    _ev("pass", "TestAD002_S01_FourWayConsistency"),
]


def _legacy_verdict(out, expect):
    """旧判法：退出非零 ＋ 整段输出里含那句人话。"""
    return TARGET_ASSERTION_FAILED if expect in out else OTHER_FAILURE


def _legacy_code_verdict(out, code):
    """判什么见断言。"""
    return TARGET_ASSERTION_FAILED if code in out else WRONG_ASSERTION


def _legacy_last_pos_verdict(out, code):
    """判什么见断言。"""
    hits = [l for l in out.splitlines() if _POS_LINE.match(l)]
    if not hits:
        return WRONG_ASSERTION
    return TARGET_ASSERTION_FAILED if code in hits[-1] else WRONG_ASSERTION


def _stdout(events):
    return "".join(json.dumps(e, ensure_ascii=False) + "\n" for e in events)


def crlf_selftest():
    """CRLF 那条构造的固定读数：补丁与复原都不得改动行尾。"""
    import tempfile
    ok = True
    with tempfile.TemporaryDirectory() as d:
        path = pathlib.Path(d) / "crlf_probe.go"
        original = b"package probe\r\n\r\nconst Anchor = \"before\"\r\n"
        path.write_bytes(original)
        before = hashlib.sha256(path.read_bytes()).hexdigest()

        patched_ok, why = patch_bytes(path, 'const Anchor = "before"',
                                      'const Anchor = "after"')
        after_raw = path.read_bytes()
        crlf_kept = after_raw.count(b"\r\n") == original.count(b"\r\n")
        changed = b'"after"' in after_raw
        print(f'{"OK  " if patched_ok and crlf_kept and changed else "BAD "}'
              f'打补丁：命中={patched_ok} 行尾保持 CRLF={crlf_kept} 内容已改={changed}'
              f'（{why}）')
        if not (patched_ok and crlf_kept and changed):
            ok = False

        # 复原：写回原始字节，按摘要核到逐字节相同。
        path.write_bytes(original)
        restored = hashlib.sha256(path.read_bytes()).hexdigest()
        same = restored == before
        print(f'{"OK  " if same else "BAD "}复原：与原件逐字节相同={same}')
        if not same:
            ok = False

        path.write_bytes(b"package probe\r\n\r\nfunc f() {\r\n\tx := 1\r\n\t_ = x\r\n}\r\n")
        multi_ok, multi_why = patch_bytes(path, "\tx := 1\n\t_ = x", "\tx := 2\n\t_ = x")
        after_multi = path.read_bytes()
        multi_crlf = b"\n" not in after_multi.replace(b"\r\n", b"")
        print(f'{"OK  " if multi_ok and multi_crlf else "BAD "}'
              f'跨行锚点（锚点按 LF、文件是 CRLF）：命中={multi_ok} '
              f'行尾仍全是 CRLF={multi_crlf}（{multi_why}）')
        if not (multi_ok and multi_crlf):
            ok = False

        # 对照：文本模式回写会把 CRLF 吃掉——这就是原先那个毛病。
        path.write_bytes(original)
        path.write_bytes(original)
        text = path.read_text(encoding="utf-8")
        path.write_text(text.replace('"before"', '"after"'), encoding="utf-8")
        lost = path.read_bytes().count(b"\r\n") != original.count(b"\r\n")
        print(f'{"OK  " if lost else "BAD "}对照（文本模式回写）：行尾被改掉={lost}'
              f' ← 这正是')
        if not lost:
            ok = False
    print("DW05_MUTATION_CRLF_SELFTEST " + ("PASS" if ok else "FAIL"))
    return 0 if ok else 2


def snapshot_selftest():
    """快照那条的固定读数：扫描与执行同一个根、快照可重放、原仓只读。"""
    ok = True
    rel = "internal/dw05/envelope/envelope_test.go"
    code = code_of("T-73")
    before = hashlib.sha256((ROOT / rel).read_bytes()).hexdigest()
    before_fp = repo_fingerprint()
    stage = pathlib.Path(tempfile.mkdtemp(prefix="dw05-snap-"))
    try:
        tree = make_worktree(stage / "tree")
        # 1. 把副本里那个码往下挪 7 行，再问「这个码在哪一行」。
        src = (tree / rel).read_bytes()
        (tree / rel).write_bytes(b"package envelope_test\n" + b"\n" * 7
                                 + src.split(b"package envelope_test\n", 1)[1])
        orig_where = code_occurrences(code)
        SCAN_ROOT[0] = tree
        _FAIL_CALL_CACHE.clear()
        moved_where = code_occurrences(code)
        SCAN_ROOT[0] = ROOT
        _FAIL_CALL_CACHE.clear()
        same_root = (len(orig_where) == 1 and len(moved_where) == 1
                     and orig_where[0] != moved_where[0])
        print(f'{"OK  " if same_root else "BAD "}扫描跟着执行走：原仓 {orig_where}、'
              f'副本 {moved_where}（扫描根一换，定位就跟着换）')
        ok = ok and same_root

        # 2. 原仓一个字节都没动（单文件摘要 ＋ 全量指纹两道）。
        after = hashlib.sha256((ROOT / rel).read_bytes()).hexdigest()
        fp_same = repo_fingerprint() == before_fp
        print(f'{"OK  " if after == before and fp_same else "BAD "}原仓只读：'
              f'{rel} 摘要不变={after == before}、全量指纹不变={fp_same}'
              f'（这一条自测**不在原仓写任何文件**）')
        ok = ok and after == before and fp_same

        # 3. 干净快照不带未入库的文件——在一次性临时 Git 夹具里取。
        fixture = stage / "fixture"
        (fixture / "pkg").mkdir(parents=True)
        (fixture / "pkg" / "tracked.txt").write_bytes(b"tracked\n")
        for cmd in (["init", "-q"],
                    ["-c", "user.email=probe@local", "-c", "user.name=probe",
                     "add", "."],
                    ["-c", "user.email=probe@local", "-c", "user.name=probe",
                     "commit", "-q", "-m", "probe"]):
            r = subprocess.run(["git", "-C", str(fixture)] + cmd,
                               capture_output=True)
            if r.returncode != 0:
                print(f'BAD 夹具仓建不起来：{r.stderr.decode(errors="replace")}')
                ok = False
                break
        else:
            (fixture / "untracked.txt").write_bytes(b"untracked\n")
            dirty = make_worktree(stage / "fx-dirty", src_root=fixture)
            clean = make_worktree(stage / "fx-clean", "HEAD", src_root=fixture)
            in_dirty = (dirty / "untracked.txt").exists()
            in_clean = (clean / "untracked.txt").exists()
            tracked_ok = (clean / "pkg" / "tracked.txt").exists()
            good = in_dirty and not in_clean and tracked_ok
            print(f'{"OK  " if good else "BAD "}干净快照（临时夹具仓）：'
                  f'未入库文件在工作树副本里={in_dirty}、在 --from-commit 快照里='
                  f'{in_clean}、入库文件在快照里={tracked_ok}')
            ok = ok and good

        # 4. 根摘要对一个字节敏感。基线要**现取**：上面第 1 条已经动过这棵树了。
        snap = snapshot_manifest(tree)
        probe = tree / rel
        raw = probe.read_bytes()
        probe.write_bytes(raw + b"\n")
        snap2 = snapshot_manifest(tree)
        probe.write_bytes(raw)
        snap3 = snapshot_manifest(tree)
        sensitive = (snap2["root_digest"] != snap["root_digest"]
                     and snap3["root_digest"] == snap["root_digest"])
        print(f'{"OK  " if sensitive else "BAD "}清单可对账：改一个字节根摘要就变='
              f'{snap2["root_digest"] != snap["root_digest"]}、'
              f'改回去又一致={snap3["root_digest"] == snap["root_digest"]}'
              f'（{snap["file_count"]} 个文件）')
        ok = ok and sensitive

        # 5. 工具与固定头对齐那一道：同一份字节算出来的摘要必须相等，
        #    改一个字节就不等。
        d1, _ = tool_digest(ROOT)
        d2, _ = tool_digest(tree)
        tool_probe = tree / TOOL_DIR / "run.py"
        tr = tool_probe.read_bytes()
        tool_probe.write_bytes(tr + b"# drift\n")
        d3, _ = tool_digest(tree)
        tool_probe.write_bytes(tr)
        drift_caught = d1 == d2 and d3 != d1
        print(f'{"OK  " if drift_caught else "BAD "}工具对齐：同一份字节摘要相等='
              f'{d1 == d2}、改一个字节就不等={d3 != d1}')
        ok = ok and drift_caught
    finally:
        SCAN_ROOT[0] = ROOT
        _FAIL_CALL_CACHE.clear()
        shutil.rmtree(stage, ignore_errors=True)
    print("DW05_MUTATION_SNAPSHOT_SELFTEST " + ("PASS" if ok else "FAIL"))
    return 0 if ok else 2


def _probe_mut(mid, test, code_id, pkg="envelope", fails=()):
    """造一条**只给自测用**的变异描述符，预期独立声明。"""
    return {
        "id": mid, "test": test, "code": code_of(code_id),
        "want_pkg": f"{PKG}/{pkg}", "pkg": pkg,
        "expect": "必须拒", "fails": tuple(fails),
    }


def selftest():
    ok = True
    cases = [
        ("构造一 措辞不唯一（夹具失败里含「必须拒」）", _FOOL_LOOSE_WORDING, WRONG_ASSERTION),
        ("构造二 通过的子例打出断言码、红的是别的子例", _FOOL_PASSING_SIBLING,
         WRONG_ASSERTION,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=(("TestAD002_S01_FourWayConsistency/绑定代际早于主体当前代际",
                            "T-73"),))),
        ("构造三 同一叶里普通日志带码、随后因无关原因失败", _FOOL_LOG_THEN_FAIL,
         WRONG_ASSERTION),
        ("构造五 无关 Errorf 在前、带码的 Logf 在后", _FOOL_ERRORF_THEN_LOG,
         WRONG_ASSERTION),
        ("构造六 Fatal 在前、Cleanup 里再打一条带码的", _FOOL_FATAL_THEN_CLEANUP,
         WRONG_ASSERTION),
        ("构造七甲 两条 Errorf（带码的在前）", _FOOL_TWO_ERRORFS_A, MIXED_FAILURES),
        ("构造七乙 两条 Errorf（带码的在后）", _FOOL_TWO_ERRORFS_B, MIXED_FAILURES),
        ("构造八 两个失败子叶、只有一个带码", _FOOL_TWO_FAILING_LEAVES, MIXED_FAILURES,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=(("TestAD002_S01_FourWayConsistency/甲", "T-73"),))),
        ("构造九 父自己 Errorf 加目标子叶失败", _FOOL_PARENT_SELF_FAIL, MIXED_FAILURES),
        ("构造十 三层单叶**纯传播**（必须接受）", _HONEST_THREE_LEVEL, TARGET_ASSERTION_FAILED),
        ("构造十一 声明那一片变绿、另有无关夹具失败（数量仍对得上）",
         _FOOL_SUBSTITUTED_LEAF, MIXED_FAILURES,
         _probe_mut("T-78", "TestR6_P02_AdmissionIsAtomic", "T-78", pkg="pipeline",
                    fails=(
                        ("TestR6_P02_AdmissionIsAtomic/受理在原子提交内部失败时去重也不留",
                         "T-78"),
                        ("TestR6_P02_AdmissionIsAtomic/受理失败时去重记录也不留",
                         "r6_admit_test.go:225"),
                    ))),
        ("构造十二 后叶夹杂（第二叶照声明红、却多夹一条无关 Errorf）",
         _FOOL_TRAILING_CONTAMINATION, MIXED_FAILURES,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=_T73_TWO)),
        ("构造十三 同样的夹杂**反序**（乙在前、甲在后）",
         _FOOL_TRAILING_CONTAMINATION_REVERSED, MIXED_FAILURES,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=_T73_TWO)),
        ("老实的两片叶（甲在前）必须接受", _HONEST_TWO_LEAVES,
         TARGET_ASSERTION_FAILED,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=_T73_TWO)),
        ("老实的两片叶**反序**（乙在前）也必须接受", _HONEST_TWO_LEAVES_REVERSED,
         TARGET_ASSERTION_FAILED,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=_T73_TWO)),
        ("构造十四 同路径换原因（乙红在 90、声明是 139）",
         _FOOL_SAME_PATH_OTHER_CAUSE, MIXED_FAILURES,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=_T73_TWO)),
        ("构造十五 祖先仅打日志（必须接受）", _HONEST_ANCESTOR_LOG_ONLY,
         TARGET_ASSERTION_FAILED,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=(("TestAD002_S01_FourWayConsistency/甲", "T-73"),))),
        ("构造十六 预期与实际一起缩成单叶（基线两片、只剩一片跑）",
         _FOOL_SHRUNK_TO_ONE_LEAF, WRONG_TEST,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=(("TestAD002_S01_FourWayConsistency/甲", "T-73"),)),
         ["TestAD002_S01_FourWayConsistency/甲", "TestAD002_S01_FourWayConsistency/乙"]),
        ("构造十七 基线有两片叶却一条都没登记",
         _FOOL_TWO_LEAVES_UNDECLARED, DECLARATION_BAD,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73")),
        ("构造十八 同名兄弟被改成 SKIP（叶名还在、判据没跑）",
         _FOOL_SIBLING_SKIPPED, WRONG_TEST,
         _probe_mut("T-73", "TestAD002_S01_FourWayConsistency", "T-73",
                    fails=_T73_TWO)),
        ("真·目标断言失败（码在失败叶那条失败行上）", _HONEST_CASE, TARGET_ASSERTION_FAILED),
    ]
    for case in cases:
        name, events, want = case[0], case[1], case[2]
        mut = case[3] if len(case) > 3 else _probe_mut(
            "T-73", "TestAD002_S01_FourWayConsistency", "T-73")
        proc = subprocess.CompletedProcess([], 1, _stdout(events), "")
        build = subprocess.CompletedProcess([], 0, "", "")
        # 基线那一轮的叶集合：不另外给就按这组事件自己的叶算
        # （即「基线与变异跑的是同一组子例」）。
        if len(case) > 4:
            base_leaves = case[4]
        else:
            btests, _, _, _ = parse_json_tests(_stdout(events), mut["want_pkg"])
            base_leaves = leaves_under(btests, mut["test"])
        got, why = classify(build, proc, mut, True, "", base_leaves)
        raw = "".join(e.get("Output", "") for e in events)
        legacy = _legacy_verdict(raw, mut["expect"])
        legacy7 = _legacy_code_verdict(raw, mut["code"])
        legacy8 = _legacy_last_pos_verdict(raw, mut["code"])
        flag = "OK" if got == want else "BAD"
        if got != want:
            ok = False
        reason = ""
        for line in why.splitlines():
            if line.startswith("# "):
                reason = line[2:]
        print(f'{flag:4} {name}\n     {legacy}\n'
              f'     {legacy7}\n     {legacy8}\n'
              f'     现判法 {got}（期望 {want}）\n     拒绝原因 {reason[:90]}')

    # 基线那一轮：父通过、目标叶 skip，必须判成不绿。
    tests, _, _, _ = parse_json_tests(_stdout(_FOOL_SKIPPED_LEAF), _PKG_ENV)
    leaf_ok, why = leaf_verdict(tests, "TestAD002_S01_FourWayConsistency", "基线")
    legacy_leaf = tests.get("TestAD002_S01_FourWayConsistency", {}).get("action") == "pass"
    flag = "OK" if not leaf_ok else "BAD"
    if leaf_ok:
        ok = False
    print(f'{flag:4} 构造四 父通过但目标叶 skip\n'
          f'     旧判法 只看顶层 pass → {legacy_leaf}\n'
          f'     现判法 逐叶核 → 绿={leaf_ok}（{why}）')

    print("DW05_MUTATION_SELFTEST " + ("PASS" if ok else "FAIL"))
    return 0 if ok else 2


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("ids", nargs="*", help="只跑这几条（默认全部）")
    ap.add_argument("--list", action="store_true")
    ap.add_argument("--selftest", action="store_true",
                    help="只跑判定自测（对抗构造能不能糊弄过去）")
    ap.add_argument("--crlf-selftest", action="store_true",
                    help="只跑补丁与复原的字节保真自测（CRLF 那条）")
    ap.add_argument("--snapshot-selftest", action="store_true",
                    help="只跑快照自测（扫描与执行同一个根、快照可重放）")
    ap.add_argument("--outdir", default="")
    ap.add_argument("--from-commit", default="",
                    help="从这个提交取**干净快照**（固定提交的验收用这个；"
                         "不给则拷当前工作树，供本地排错）")
    ap.add_argument("--allow-tool-drift", action="store_true",
                    help="允许跑着的工具与固定提交里的工具不一致（默认拒；"
                         "用了就会在读数里写明）")
    args = ap.parse_args(argv)

    if args.crlf_selftest:
        return crlf_selftest()

    if args.snapshot_selftest:
        return snapshot_selftest()

    if args.selftest:
        return selftest()

    if args.list:
        for m in MUTATIONS:
            print(f'{m["id"]:8} {m["task"]:6} {m["title"]}')
        return 0

    if shutil.which("go") is None:
        print("ENVIRONMENT_UNAVAILABLE: PATH 里没有 go", file=sys.stderr)
        return 3
    if not (ROOT / "go.mod").exists():
        print(f"ENVIRONMENT_UNAVAILABLE: {ROOT} 不是仓根", file=sys.stderr)
        return 3

    outdir = Path(args.outdir) if args.outdir else None
    if outdir:
        outdir.mkdir(parents=True, exist_ok=True)

    selected = [m for m in MUTATIONS if not args.ids or m["id"] in args.ids]
    unknown = set(args.ids) - {m["id"] for m in MUTATIONS}
    if unknown:
        print(f"未知的变异编号: {sorted(unknown)}", file=sys.stderr)
        return 3

    # 🔴 断言码必须唯一：码一重复，「红在哪一条判据上」就无从绑定。
    seen_codes = {}
    dupes = []
    for m in MUTATIONS:
        if m["code"] in seen_codes:
            dupes.append((m["code"], seen_codes[m["code"]], m["id"]))
        seen_codes[m["code"]] = m["id"]
    if dupes:
        for code, first, second in dupes:
            print(f"{DUPLICATE_CODE}: {code} 同时属于 {first} 与 {second}",
                  file=sys.stderr)
        return 3

    stage = pathlib.Path(tempfile.mkdtemp(prefix="dw05-mut-"))
    worktree = make_worktree(stage / "tree", args.from_commit or None)
    SCAN_ROOT[0] = worktree
    _FAIL_CALL_CACHE.clear()
    # 🔴 补丁不许落在 _test.go 上：判据的字节在整批里不变，扫描才与执行同构。
    test_patches = sorted({f for m in selected for f, _, _ in m["patches"]
                           if f.endswith("_test.go")})
    if test_patches:
        print(f"{DECLARATION_BAD}: 变异不许改测试文件 {test_patches}", file=sys.stderr)
        return 3
    snap = snapshot_manifest(worktree)
    here_digest, here_n = tool_digest(ROOT)
    pinned_digest, pinned_n = tool_digest(worktree)
    aligned = here_digest == pinned_digest
    print(f"# 工具与变异表：本地 {here_digest[:16]}（{here_n} 个文件）、"
          f"快照 {pinned_digest[:16]}（{pinned_n} 个文件）、对齐={aligned}")
    if not aligned and not args.allow_tool_drift:
        print("TOOL_DRIFT: 跑着的 run.py／变异表与快照里的不是同一份字节——"
              "固定提交的验收必须用那个提交里的工具（要强行跑加 --allow-tool-drift）",
              file=sys.stderr)
        shutil.rmtree(stage, ignore_errors=True)
        return 3
    if not aligned:
        print("# 注意：本轮用了 --allow-tool-drift，判法与快照里的工具**不一致**")
    mode = f"干净快照 {args.from_commit}" if args.from_commit else "当前工作树"
    print(f"# 变异在临时树里跑，原仓只读：{worktree}")
    print(f"# 快照来源：{mode}；文件 {snap['file_count']} 个；"
          f"根摘要 {snap['root_digest']}")
    snap["tool_digest_local"] = here_digest
    snap["tool_digest_snapshot"] = pinned_digest
    snap["tool_aligned"] = aligned
    run_meta = {
        "from_commit": args.from_commit,
        "snapshot_root_digest": snap["root_digest"],
        "tool_digest_local": here_digest,
        "tool_digest_snapshot": pinned_digest,
        "tool_aligned": aligned,
        "allow_tool_drift": bool(args.allow_tool_drift),
        # 固定提交的验收要求 tool_aligned=true；不满足就不算验收。
        "is_acceptance": bool(args.from_commit) and aligned,
    }
    if outdir:
        (outdir / "snapshot.json").write_text(
            json.dumps(snap, ensure_ascii=False, indent=1, sort_keys=True),
            encoding="utf-8")
    repo_before = repo_fingerprint()

    results = []
    for m in selected:
        target = f'{PKG}/{m["pkg"]}'
        # 🔴 打补丁**之前**先跑一次：目标的**每一个叶**都必须真的跑到并通过。
        # 只核顶层 pass 是不够的——父测试在子测试全 skip 时照样算 pass，
        # 于是一个压根没跑的判据会被记成绿。
        base = run(["go", "test", "-json", "-count=1", "-run", m["test"], target],
                   cwd=worktree)
        btests, _, bmis, bany = parse_json_tests(base.stdout, m["want_pkg"])
        baseline_ok, baseline_why = leaf_verdict(btests, m["test"], "基线")
        if baseline_ok and base.returncode != 0:
            baseline_ok, baseline_why = False, "基线：go test 退出码非零"
        if baseline_ok and not bany:
            baseline_ok, baseline_why = False, "基线：go test -json 没有给出任何事件"
        if baseline_ok and bmis:
            baseline_ok, baseline_why = False, f"基线：事件来自别的包 {sorted(bmis)}"

        backups = {}
        try:
            ok, why = apply_patch(m, backups, worktree)
        except OSError as e:
            # 🔴 打补丁本身出异常时也要复原：半打上去的补丁会污染后面每一条。
            ok, why = False, f"打补丁时出错：{e}"
        if not ok:
            restore_from_backup(backups, worktree)
            results.append({**{k: m[k] for k in ("id", "task", "title")},
                            "verdict": "PATCH_STALE", "detail": why,
                            "tool_aligned": aligned,
                            "is_acceptance": run_meta["is_acceptance"]})
            print(f'{m["id"]:8} PATCH_STALE  {why}')
            continue
        try:
            build = run(["go", "vet", target], cwd=worktree)
            test = run(["go", "test", "-json", "-count=1", "-run", m["test"], target],
                       cwd=worktree) \
                if build.returncode == 0 else subprocess.CompletedProcess([], 1, "", "")
            verdict, log = classify(build, test, m, baseline_ok, baseline_why,
                                    leaves_under(btests, m["test"]))
        finally:
            restore_from_backup(backups, worktree)

        # 🔴 复原要核到**逐字节相同**：补丁留了残痕的话，后面每一条都不算数。
        restore_ok, restore_why = True, ""
        for f, (_, digest) in backups.items():
            if file_digest(worktree / f) != digest:
                restore_ok = False
                restore_why = f"复原之后 {f} 与原件不是逐字节相同"
                break

        restored = run(["go", "test", "-json", "-count=1", "-run", m["test"], target],
                       cwd=worktree)
        rtests, _, rmis, rany = parse_json_tests(restored.stdout, m["want_pkg"])
        green, green_why = leaf_verdict(rtests, m["test"], "还原")
        if green and (restored.returncode != 0 or not rany or rmis):
            green, green_why = False, "还原：退出码非零／事件不全／包不对"
        # 🔴 还原之后那组叶要与基线**同一组**：少一片或多一片都说明这一轮不可比。
        if green:
            if sorted(leaves_under(btests, m["test"])) != sorted(leaves_under(rtests, m["test"])):
                green, green_why = False, "还原：叶的集合与基线那一轮不一致"
        if not restore_ok:
            green, green_why = False, restore_why
        # 🔴 复原没核过就不许报 RED_OK——哪怕变异那一轮确实咬住了。
        if verdict == TARGET_ASSERTION_FAILED and not restore_ok:
            verdict = RESTORE_UNVERIFIED

        rec = {**{k: m[k] for k in ("id", "task", "title", "file", "pkg", "test",
                                    "expect", "code")},
               "verdict": verdict, "restored_green": green,
               "restored_why": green_why,
               "baseline_ran_and_passed": baseline_ok,
               "baseline_why": baseline_why,
               "tool_aligned": aligned,
               "is_acceptance": run_meta["is_acceptance"]}
        results.append(rec)
        if outdir:
            (outdir / f'{m["id"]}.log').write_text(
                f'# {m["id"]} {m["task"]} {m["title"]}\n'
                f'# 文件 {m["file"]}\n# 用例 {m["pkg"]}:{m["test"]}\n'
                f'# 断言码 {m["code"]}（判定只认它，不认人话片段）\n'
                f'# 提示语（不参与判定）: {m["expect"]}\n'
                f'# 工具与固定头对齐 {aligned}'
                f'（算不算验收 {run_meta["is_acceptance"]}）\n'
                f'# 补丁前基线逐叶跑到并通过 {baseline_ok} {baseline_why}\n'
                f'# 判定 {verdict}  还原后逐叶复绿 {green} {green_why}\n\n{log}',
                encoding="utf-8")
        succeeded = verdict == TARGET_ASSERTION_FAILED and green and restore_ok
        mark = "RED_OK" if succeeded else verdict
        print(f'{m["id"]:8} {mark:24} 还原后{"绿" if green else "仍红"}  {m["title"]}')

    red_ok = [r for r in results if r.get("verdict") == TARGET_ASSERTION_FAILED
              and r.get("restored_green")]  # 与上面那一行的 succeeded 同一组条件
    def n(v):
        return sum(1 for r in results if r.get("verdict") == v)
    print(f"\nDW05_MUTATIONS total={len(results)} red_ok={len(red_ok)} "
          f"compile_error={n(COMPILE_ERROR)} other_failure={n(OTHER_FAILURE)} "
          f"wrong_assertion={n(WRONG_ASSERTION)} wrong_test={n(WRONG_TEST)} "
          f"baseline_not_green={n(BASELINE_NOT_GREEN)} "
          f"code_not_unique={n(CODE_NOT_UNIQUE_IN_SOURCE)} "
          f"mixed_failures={n(MIXED_FAILURES)} "
          f"restore_unverified={n(RESTORE_UNVERIFIED)} "
          f"incomplete_events={n(INCOMPLETE_EVENTS)} "
          f"wrong_package={n(WRONG_PACKAGE)} "
          f"declaration_bad={n(DECLARATION_BAD)} "
          f"not_red={n(NOT_RED)} patch_stale={n('PATCH_STALE')}")
    # 🔴 收尾核一次：原仓的工作树状态必须与开跑前**一模一样**。
    repo_after = repo_fingerprint()
    if repo_after != repo_before:
        print("REPO_TOUCHED: 原仓在变异期间被改动了——这一批读数不算数",
              file=sys.stderr)
        print(f"# 开跑前\n{repo_before}\n# 跑完后\n{repo_after}", file=sys.stderr)
        shutil.rmtree(stage, ignore_errors=True)
        return 3
    print("# 原仓只读核过：工作树状态与**全部文件的字节摘要**都与开跑前一致"
          f"（指纹 {hashlib.sha256(repo_before.encode()).hexdigest()[:16]}）")
    shutil.rmtree(stage, ignore_errors=True)

    if outdir:
        (outdir / "summary.json").write_text(
            json.dumps({"run": run_meta, "results": results},
                       ensure_ascii=False, indent=2), encoding="utf-8")
    if not aligned:
        print("# 注意：这一批**不算验收**——跑着的工具与固定头不是同一份字节"
              f"（本地 {here_digest[:16]}、快照 {pinned_digest[:16]}）")
    if args.from_commit and not aligned:
        print("NOT_AN_ACCEPTANCE: 固定提交的验收要求 tool_aligned=true", file=sys.stderr)
        return 4
    return 0 if len(red_ok) == len(results) else 2


if __name__ == "__main__":
    sys.exit(main())
