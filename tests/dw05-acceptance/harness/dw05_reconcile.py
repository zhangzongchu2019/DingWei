#!/usr/bin/env python3
"""三段状态（DL-001-S08，唯一状态判定边界）：只看两件事实——是否存在至少一份
**可用**入队记录、是否存在最终交接凭据。皆无 → `accepted`；有入队无交接 →
`stored`；有交接 → `given`。设备在线与否、使用者是否注销、ACK 是否收到都
MUST NOT 改变三段归属；`failed` 只用于被明确判定失败的消息。

两种凭据：入队凭据（收件主体＋消息 ID＋设备，可有多份，只证明已入队）与
最终交接凭据（收件主体＋消息 ID，全局至多一份，才算交付）。

对账严格三分支（DL-003-S02/S20）：结果一权威查询不可达 → 保持未知、保留
当前那一段、不续投不补队列不改判；结果二查到最终交接凭据 → 判 given 只更
新状态；结果三确认未交 → 按**全体设备**取齐事实、按**优先级**选出**恰好
一支**。查询可达而确认未交 MUST NOT 算未知（S20）；单纯 ACK 丢失归 S19
凭据重取。

结果三的子支按优先级排（S02 结果三、S11、S18、S24、S25），**都挂在结果三
之下，不是第四种对账结果**：

  三之一 任一设备有可用入队记录 → 用那条原队列幂等交接（S18）
         outcome undelivered_queue_ok      action resumed_original_queue
         闸门拒绝那一种 → 具名结果 handoff_not_permitted（本 harness 不认其值，
         导出侧省略并一并清掉动作）
  三之二 无可用记录，但有**尚待按队列丢失失效、或已按该原因失效**的旧记录
         → 先失效旧入队记录、再按原 ID 原键补队列（S11）
         outcome undelivered_queue_lost    action invalidated_and_resupplied
  三之三 **三之一与三之二都不适用**，且有 confirmed 假、eligible 真的待投意图
         → 按原消息 ID 与原幂等键续做那一次**既有**意图（S24）
         outcome undelivered_pending_intent action resumed_pending_delivery
  三之四 **以上三支皆不适用的剩余补集** → 什么都不做，停 accepted（S25）
         本 harness **不认**这一支的取值：导出侧省略 outcome 并**一并清掉动作**、
         不伪造接收行；它的明确结果走对账自己的流水（undelivered_never_enqueued）。

划界 MUST NOT 写成「是否从未入队」——那会把三之三与三之四混起来。三之三既**不补
队列**，也**不产生最终交接凭据**。

动作与结果**一一绑死**：三个动作取值各自只许出现在它自己那个结果上；没有
结果取值却留着动作，也红（对应「省略结果时要一并清掉旧动作」）。

跨区唯一授予（S13–S16、S23）：check_grant_log(rows)。

退出码 0/1；--json 出报告。"""
import argparse
import json
import sys

EXPLAINABLE = {'accepted', 'stored', 'given'}
KEY_FIELDS = ('recipient', 'msg_id', 'device')
OUTCOMES = ('authority_unreachable', 'handoff_found', 'undelivered_queue_ok',
            'undelivered_queue_lost', 'undelivered_pending_intent')

# 每个结果只许它自己那一个动作（S02 结果三的三个有动作子支一一绑死）。
OUTCOME_ACTION = {
    'authority_unreachable': 'none',
    'handoff_found': 'none',
    'undelivered_queue_ok': 'resumed_original_queue',
    'undelivered_queue_lost': 'invalidated_and_resupplied',
    'undelivered_pending_intent': 'resumed_pending_delivery',
}
# 有实质动作的那三个取值。'none' 不在内：它是「没动作」，不是一个动作。
ACTIONS = frozenset(v for v in OUTCOME_ACTION.values() if v != 'none')
# 结果三那三个本 harness 认得的取值（S25 与闸门拒绝两支导出时省略取值）。
THIRD_RESULT_OUTCOMES = ('undelivered_queue_ok', 'undelivered_queue_lost',
                         'undelivered_pending_intent')


def load_ledger(path):
    with open(path, encoding='utf-8') as fh:
        return [json.loads(line) for line in fh if line.strip()]


def usable_enqueue(row):
    return [r for r in (row.get('enqueue_receipts') or [])
            if not r.get('invalidated')]


def queue_lost_records(row):
    """结果三之二（S11）的触发事实：尚待按「队列丢失」失效、或已按该原因失效。

    🔴 它**优先于**结果三之三（S24）。只要还有这样的记录，这条消息就该落在
    S11 上——哪怕同时还有一条 confirmed 假、eligible 真的待投意图。
    """
    out = []
    for r in row.get('enqueue_receipts') or []:
        if r.get('queue_lost'):
            out.append(r)
        elif r.get('invalidated') and r.get('invalidated_reason') == 'queue-lost':
            out.append(r)
    return out


def resumable_intents(row):
    """结果三之三（S24）要的那种待投意图：confirmed 假 且 eligible 真。"""
    return [p for p in (row.get('pending_deliveries') or [])
            if not p.get('confirmed') and p.get('eligible')]


def _good_and_lost_live(row):
    """取**选支那一刻**的「好队列设备」与「队列已丢但记录还没失效的设备」。

    🔴 有 branch_facts 就以它为准：补件之后账本上会多出「新补的那一次」凭据，
    拿补件后的账本去判「选支时有没有好队列」会把合法的 S11 误判成违例。
    没有快照时退回账本（那种行另有一条「没导出选支前事实」的红）。
    """
    devs = _fact_devices(row)
    if devs:
        good = [d.get('device') for d in devs if has_good_queue(d)]
        lost_live = [d.get('device') for d in devs
                     if d.get('queue_lost') and not d.get('enqueue_invalidated')]
        return good, lost_live
    good = [r.get('device') for r in usable_enqueue(row)
            if not r.get('queue_lost')]
    lost_live = [r.get('device') for r in usable_enqueue(row)
                 if r.get('queue_lost')]
    return good, lost_live


def three_stage(row):
    """DL-001-S08：两段事实定三段。"""
    if row.get('handoff_receipt') is not None:
        return 'given'
    if usable_enqueue(row):
        return 'stored'
    return 'accepted'


# ---- 选支证据：按全设备事实独立复算期望的那一支（S02 结果三） ----
#
# 🔴 光问「报了某一支却拿不出它的触发事实」是不够的：那问得出事实在不在，问不出
# 事实该导向哪一支。所以账本行要带**选支前那一刻**的全设备事实，本件据此按优先级
# 自己算出期望的那一支，再与实际报出的结果取值与动作比对。
#
# 事实快照取「**坏记录已失效之后、选支之前**」那一刻（S02：先显式失效坏记录，
# 再按同一份全设备事实选支），所以 as_of 必须写成下面这个字面量。
FACTS_AS_OF = 'post_invalidation_pre_selection'

# 三个词的定义与 DW05-DL-003-S02 一致，本件不另起一套。
QUEUE_LOST_REASON = 'queue-lost'


def _fact_devices(row):
    facts = row.get('branch_facts') or {}
    return facts.get('devices') or []


# ---- 入参校验：**非法值**／**业务上的未知**／**缺失的导出证据**／**语义矛盾**
# ---- 四类分开 ----
#
# 🔴 这四类不是一回事，混在一起判会同时造出假绿与假红：
#   业务上的未知  = 导出方明确说「此刻还不知道」（写字面量 'unknown'）。它是一条
#                   真实的事实，不是证据缺口；按定义它不构成「合资格意图」，
#                   所以带着它报 S25 是**合法对照**，MUST NOT 误红。
#   缺失的导出证据 = 这个键压根没给。它只在**会改变选支结论**时才红——否则
#                   「少给证据反而更容易绿」，方向就反了。
#   非法值        = 给了，但不是合法类型或取值（典型：拿数值 0/1 冒充布尔、
#                   拿布尔 True 冒充序号）。它**一律红**，与它会不会改变结论无关：
#                   一份连类型都不对的导出，后面按严格布尔逻辑算出来的任何结论
#                   都不作数。
#   语义矛盾      = 类型都对，业务事实却自相矛盾（典型：说没有入队记录却同时报出
#                   一条坏记录、同一台设备的闸门决定在两处相反、没有入队记录却
#                   带着失效次序）。它既不是未知也不是缺失，**一律红**。
#
# 🔴 「那处缺失会不会改变选支」MUST 从**全体事实**算（见 evidence_gap_matters），
#    MUST NOT 从报出来的结果倒推——倒推等于让被测件自己决定要不要被检查，并且会
#    造出反向误红：一台设备已明确合资格时，别台的未知／缺失改变不了 S24。
UNKNOWN_LITERAL = 'unknown'
VAL_OK, VAL_UNKNOWN, VAL_MISSING, VAL_ILLEGAL = (
    'ok', 'unknown', 'missing', 'illegal')


def classify_bool(container, key):
    """把一个三态字段分成 ok／unknown／missing／illegal。返回 (kind, value)。

    🔴 `isinstance(x, bool)` 之外的一切都算非法：Python 里 `0 == False` 且
    `1 == True`，用 `in (True, False)` 判会把数值 0/1 放进来，随后它们在严格
    布尔逻辑（`is False`／`is True`）下又都不成立，于是悄悄落进补集。
    """
    if key not in container:
        return VAL_MISSING, None
    v = container[key]
    if v is None:
        return VAL_MISSING, None
    if v == UNKNOWN_LITERAL:
        return VAL_UNKNOWN, None
    if isinstance(v, bool):
        return VAL_OK, v
    return VAL_ILLEGAL, v


# 第四类：**语义矛盾**——类型都对，但事实之间自相矛盾（例如说没有入队记录却
# 同时报一条坏记录、两份闸门决定相反）。它与前三类一样要能单独报出来，MUST NOT
# 被归进「非法值」里含糊过去。
VAL_CONFLICT = 'conflict'


def classify_round(container, key='round'):
    """轮次号：MUST 是**非布尔**的正整数。"""
    if key not in container or container[key] is None:
        return VAL_MISSING, None
    v = container[key]
    if isinstance(v, bool):
        return VAL_ILLEGAL, v
    if isinstance(v, int) and v >= 1:
        return VAL_OK, v
    return VAL_ILLEGAL, v


def nonempty_id(container, key='receipt_id'):
    """凭据 ID：MUST 是非空字符串。缺它就不许拿去做任何匹配。"""
    v = container.get(key)
    if v is None:
        return VAL_MISSING, None
    if not isinstance(v, str) or not v:
        return VAL_ILLEGAL, v
    return VAL_OK, v


def _reason_text(value):
    """失效原因排序用的键：None 与字符串混在一起 sorted() 会抛 TypeError。

    🔴 判据件里任何可预见的异常都要变成**具名的判据失败**，不许以异常形式冒出来
    ——异常会让整轮读数作废，而那正是最该有读数的时候。
    """
    return '（无原因）' if value is None else str(value)


def classify_seq(container, key):
    """失效次序：MUST 是**非布尔**的正整数。"""
    if key not in container or container[key] is None:
        return VAL_MISSING, None
    v = container[key]
    if isinstance(v, bool):
        return VAL_ILLEGAL, v      # True 在 Python 里就是 1，但它不是序号
    if isinstance(v, int) and v >= 1:
        return VAL_OK, v
    return VAL_ILLEGAL, v


def classify_reason(dev, key='enqueue_invalidated_reason'):
    """失效原因：缺失／非空字符串／非法（给了但不是非空字符串）。"""
    if key not in dev or dev[key] is None:
        return VAL_MISSING, None
    v = dev[key]
    if isinstance(v, str) and v:
        return VAL_OK, v
    return VAL_ILLEGAL, v


def _flag(dev, key):
    """只取**严格布尔真**；非法值与未知都不算真（非法值另有专门的红）。"""
    kind, val = classify_bool(dev, key)
    return kind == VAL_OK and val is True


def has_good_queue(dev):
    """好队列＝有入队记录、未失效、且物理队列未丢失。"""
    return _flag(dev, 'has_enqueue') and not _flag(dev, 'enqueue_invalidated') \
        and not _flag(dev, 'queue_lost')


def has_bad_record(dev):
    """坏记录＝尚待按「队列丢失」失效、或已按该原因失效。"""
    if _flag(dev, 'queue_lost'):
        return True
    return _flag(dev, 'enqueue_invalidated') and \
        dev.get('enqueue_invalidated_reason') == QUEUE_LOST_REASON


def has_eligible_intent(dev):
    """合资格意图＝confirmed **明确为假** 且 资格 **明确为真**。

    🔴 未知、缺失、非法值一律不算「有资格」。混合有资格与无资格意图时，只要
    有**一份**明确合资格就不能进 S25。
    """
    if not _flag(dev, 'has_pending'):
        return False
    ck, cv = classify_bool(dev, 'pending_confirmed')
    ek, ev = classify_bool(dev, 'device_eligible')
    return ck == VAL_OK and cv is False and ek == VAL_OK and ev is True


def gate_denied_on(dev):
    """好队列那一支的闸门被**明确**拒绝（在线资格或可信路由不成立）。"""
    kind, val = classify_bool(dev, 'handoff_gate_allowed')
    return kind == VAL_OK and val is False


def expected_branch(row):
    """按 S02 结果三的优先级独立算出期望的那一支。

    返回 (outcome, action, why)；没有任何一支适用时 outcome 与 action 皆为 None
    （即「省略取值并一并清掉动作」那一支）。
    """
    devs = _fact_devices(row)
    good = [d['device'] for d in devs if has_good_queue(d)]
    bad = [d['device'] for d in devs if has_bad_record(d)]
    intents = [d['device'] for d in devs if has_eligible_intent(d)]
    if good:
        # 🔴 好队列但闸门**明确**拒绝：那是结果三之一底下的具名结果
        # handoff_not_permitted，本 harness 不认它的取值，导出侧省略取值并清动作。
        # 这是**合法对照**，MUST NOT 被当成「该报 queue_ok 却省了」。
        denied = [d['device'] for d in devs
                  if has_good_queue(d) and gate_denied_on(d)]
        if len(denied) == len(good):
            return (None, None,
                    f'好队列在 {good} 上，但闸门明确拒绝（{denied}）——'
                    f'结果三之一的具名结果 handoff_not_permitted，导出时省略取值')
        return ('undelivered_queue_ok', 'resumed_original_queue',
                f'好队列在 {good} 上，好队列优先')
    if bad:
        return ('undelivered_queue_lost', 'invalidated_and_resupplied',
                f'无好队列，坏记录在 {bad} 上')
    if intents:
        return ('undelivered_pending_intent', 'resumed_pending_delivery',
                f'无好队列也无坏记录，合资格意图在 {intents} 上')
    return (None, None, '既无好队列、也无坏记录、更无合资格意图')


def check_branch_facts(row, mid, outcome=None):
    """核事实快照本身是否可用来复算。返回 [(criterion, detail)]。

    三类情形分开报：**非法值**一律红；**缺失的导出证据**只在会改变选支结论时红；
    **业务上的未知**不红（它是一条真实事实，不是证据缺口）。
    """
    out = []
    facts = row.get('branch_facts')
    if facts is None:
        return out
    if facts.get('as_of') != FACTS_AS_OF:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 选支事实快照的 as_of 为 {facts.get('as_of')!r}，"
                    f"应为 {FACTS_AS_OF!r}（坏记录已失效之后、选支之前那一刻）"))
    devs = facts.get('devices') or []
    if not devs:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 选支事实快照里一台设备都没有，复算不出任何一支"))
    # 设备唯一性：同一台设备在快照里只许出现一次，否则「全设备事实」这句话没意义。
    names = [d.get('device') for d in devs]
    dupes = sorted({n for n in names if names.count(n) > 1})
    if dupes:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 非法值：设备 {dupes} 在选支事实快照里出现多于一次"
                    f"（全设备事实要求设备唯一）"))
    if any(not isinstance(n, str) or not n for n in names):
        out.append(('reconcile_three_branches',
                    f"msg {mid} 非法值：选支事实快照里有设备名不是非空字符串"
                    f"（实为 {names!r}）"))
    seqs = []
    for d in devs:
        name = d.get('device')
        # —— 布尔字段一律严格校验：非法值无条件红 ——
        for key in ('has_enqueue', 'enqueue_invalidated', 'queue_lost',
                    'has_pending', 'pending_confirmed', 'device_eligible',
                    'handoff_gate_allowed'):
            kind, val = classify_bool(d, key)
            if kind == VAL_ILLEGAL:
                out.append(('reconcile_three_branches',
                            f"msg {mid} 非法值：设备 {name} 的 {key} 是 {val!r}"
                            f"（{type(val).__name__}），MUST 是严格布尔——"
                            f"数值 0/1 在 Python 里等于 False/True，但按严格布尔"
                            f"判又都不成立，会悄悄落进补集"))
        if _flag(d, 'has_pending'):
            ck, _cv = classify_bool(d, 'pending_confirmed')
            ek, _ev = classify_bool(d, 'device_eligible')
            if ck == VAL_MISSING and slot_matters(row, name,
                                                  'pending_confirmed'):
                out.append(('reconcile_three_branches',
                            f"msg {mid} [GAP-CONFIRMED] 缺失的导出证据：设备 "
                            f"{name} 有待投意图却没给 confirmed，而只翻这一位就会"
                            f"改变选支——缺了就复算不出来"))
            if ek == VAL_MISSING and slot_matters(row, name,
                                                  'device_eligible'):
                out.append(('reconcile_three_branches',
                            f"msg {mid} [GAP-ELIGIBLE] 缺失的导出证据：设备 "
                            f"{name} 有待投意图却没给接收资格，而只翻这一位就会"
                            f"改变选支"))
            # 🔴 业务上的未知**一律不红**：它是一条真实的事实，按定义不构成合资格
            # 意图。拿未知当「明确有资格」去报 S24 的那种，由独立复算直接逮住
            # （期望省略取值 ≠ 报出来的 S24），不必也不该在这里再加一条红——
            # 在这里加就会把「带着未知报 S25」这个合法对照一并误红。
        if has_bad_record(d):
            # 先失效再选支：快照里坏记录必须已经失效，且留下可查的失效次序。
            if not _flag(d, 'enqueue_invalidated'):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 设备 {name} 的坏记录在选支时还没被失效"
                            f"（S02：先显式失效坏记录，再选支）"))
            skind, sval = classify_seq(d, 'invalidation_seq')
            if skind == VAL_MISSING:
                out.append(('reconcile_three_branches',
                            f"msg {mid} [SEQ-MISSING] 设备 {name} 的坏记录"
                            f"没有可查的失效次序"))
            elif skind == VAL_ILLEGAL:
                out.append(('reconcile_three_branches',
                            f"msg {mid} 非法值：设备 {name} 的失效次序是 {sval!r}"
                            f"（{type(sval).__name__}），MUST 是非布尔的正整数"))
            else:
                seqs.append(sval)
        if _flag(d, 'queue_lost') and _flag(d, 'enqueue_invalidated') and \
                d.get('enqueue_invalidated_reason') != QUEUE_LOST_REASON:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 设备 {name} 物理队列已丢却按 "
                        f"{d.get('enqueue_invalidated_reason')!r} 失效（口径自相矛盾）"))
    if seqs and sorted(seqs) != list(range(1, len(seqs) + 1)):
        out.append(('reconcile_three_branches',
                    f"msg {mid} [SEQ-RUN] 逐设备失效次序不是 1..N 的一遍"
                    f"（实为 {sorted(seqs)}）"))
    # 快照与账本行 MUST NOT 各说各话。比的是**方向性**的一致，不是逐条相等——
    # 补过队列之后同一台设备会同时留着「失效的那一次」与「新补的那一次」两条凭据，
    # 而快照只是选支前那一刻，两者本来就不该逐条对上。
    by_name = {d.get('device'): d for d in devs}
    for rec in row.get('enqueue_receipts') or []:
        if rec.get('device') not in by_name:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 入队凭据上的设备 {rec.get('device')} 不在选支"
                        f"事实快照里（快照与账本行自相矛盾）"))
    pend_rows = row.get('pending_deliveries')
    for pend in pend_rows or []:
        if pend.get('device') not in by_name:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 待投意图上的设备 {pend.get('device')} 不在选支"
                        f"事实快照里（快照与账本行自相矛盾）"))
    for d in devs:
        name = d.get('device')
        # 快照说这台有坏记录 → 账本上必须真有一条「按队列丢失失效或物理队列已丢」
        # 的凭据。拿一条别的原因失效的记录（如撤绑）冒充坏记录，在这里露馅。
        if has_bad_record(d):
            backing = [r for r in (row.get('enqueue_receipts') or [])
                       if r.get('device') == name
                       and (r.get('queue_lost')
                            or r.get('invalidated_reason') == QUEUE_LOST_REASON)]
            if not backing:
                out.append(('reconcile_three_branches',
                            f"msg {mid} [J-FAKE-BAD] 快照说设备 {name} 有坏"
                            f"记录，账本上却没有任何一条按「队列丢失」失效或物理"
                            f"队列已丢的凭据（拿别的原因失效的记录冒充坏记录）"))
        # 快照说这台有合资格意图 → 账本的待投意图表里必须真有那一条
        if has_eligible_intent(d) and pend_rows is not None:
            backing = [pp for pp in pend_rows
                       if pp.get('device') == name and not pp.get('confirmed')]
            if not backing:
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照说设备 {name} 有合资格意图，账本的待投"
                            f"意图表里却没有那一条（快照与账本行自相矛盾）"))
    return out


# ---- 丙：事实来源要**独立**。快照与独立采集的前后状态／事件逐项对账 ----


def _facts_devs(row):
    return (row.get('branch_facts') or {}).get('devices') or []


# ---- 二之二：缺失的事实一律**纳入枚举**，不许以缺省悄悄偏向某一支 ----

GAP_BOOL_FIELDS = ('has_enqueue', 'enqueue_invalidated', 'queue_lost',
                   'has_pending', 'pending_confirmed', 'device_eligible',
                   'handoff_gate_allowed')
OTHER_REASON = 'binding-revoked'


def _branch_of_devices(devs):
    """按 S02 结果三的优先级，直接从一组设备事实算出那一支（枚举用）。"""
    good = [d for d in devs if has_good_queue(d)]
    if good:
        if all(gate_denied_on(d) for d in good):
            return None          # 好队列但全被闸门拒绝：省略取值那一支
        return 'undelivered_queue_ok'
    if any(has_bad_record(d) for d in devs):
        return 'undelivered_queue_lost'
    if any(has_eligible_intent(d) for d in devs):
        return 'undelivered_pending_intent'
    return None


def _explicit_good_queue(d):
    """这台设备**显式**就是好队列（三位都明确给了）。"""
    return (classify_bool(d, 'has_enqueue') == (VAL_OK, True)
            and classify_bool(d, 'enqueue_invalidated') == (VAL_OK, False)
            and classify_bool(d, 'queue_lost') == (VAL_OK, False))


def _cannot_have_good_queue(d):
    """这台设备**显式**不可能有好队列（任一位明确把它排除掉）。"""
    return (classify_bool(d, 'has_enqueue') == (VAL_OK, False)
            or classify_bool(d, 'enqueue_invalidated') == (VAL_OK, True)
            or classify_bool(d, 'queue_lost') == (VAL_OK, True))


def determined_branch(row):
    """只用**显式给出**的事实看这一支定没定下来；定不下来返回 None。

    定下来之后，底下那些缺失位就**不适用**了：它们再怎么取都翻不动结论。
    """
    devs = _facts_devs(row)
    for d in devs:
        if _explicit_good_queue(d) and \
                classify_bool(d, 'handoff_gate_allowed') == (VAL_OK, True):
            return 'undelivered_queue_ok'
    if devs and all(_cannot_have_good_queue(d) for d in devs):
        for d in devs:
            if has_bad_record(d) and \
                    classify_reason(d)[0] in (VAL_OK, VAL_MISSING) \
                    and _flag(d, 'queue_lost'):
                return 'undelivered_queue_lost'
    return None


def gap_slots(row):
    """列出**缺失**且可能改变选支的事实位，每位给出要试的两端取值。

    已经定下来的那一支底下，缺失位一律**排除**（不适用位不进判定）。
    """
    if determined_branch(row) is not None:
        return []
    slots = []
    for i, d in enumerate(_facts_devs(row)):
        for key, cands in _device_slots(d):
            slots.append((i, d.get('device'), key, cands))
    return slots


def _with_choice(devs, slots, pick):
    trial = [dict(d) for d in devs]
    for (i, _n, key, cands), which in zip(slots, pick):
        trial[i][key] = cands[which]
    return trial


def _device_slots(dev):
    """这一台设备自己的缺失位（只看它自己，组合数很小）。

    **上界重证**：布尔位共 7 个，原因位 1 个。原因位只在「失效位为真或缺」时出现；
    - 失效位**缺**时，它算在那 7 个里，再加原因位 → 至多 8 位；
    - 失效位**明确为真**时，7 位里至少那一位不缺 → 至多 6 个布尔位 ＋ 原因位 = 7 位；
    - 失效位明确为假时不展开原因 → 至多 6 位。
    所以每台设备至多 **8 位**、至多 2**7 × 2 ＝ 256 种取法（原因位取两值），
    穷举得起；跨设备仍不穷举。"""
    slots = []
    for key in GAP_BOOL_FIELDS:
        if classify_bool(dev, key)[0] == VAL_MISSING:
            slots.append((key, (False, True)))
    inval_kind, inval_val = classify_bool(dev, 'enqueue_invalidated')
    may_be_invalidated = (inval_kind == VAL_MISSING
                          or (inval_kind == VAL_OK and inval_val is True))
    if may_be_invalidated and classify_reason(dev)[0] == VAL_MISSING:
        slots.append(('enqueue_invalidated_reason',
                      (QUEUE_LOST_REASON, OTHER_REASON)))
    return slots


def device_roles(dev):
    """这一台设备**按业务语义可能处在**的那几种状态。

    返回 {(好队列, 闸门明确拒绝, 坏记录, 合资格意图)} 这样的元组集合——每个元组
    对应它自己那些缺失位的一种取法。它自己的位数很小（最多七位），穷举得起；
    跨设备则不穷举，由 reachable_branches() 按优先级做存在性判断。
    """
    slots = _device_slots(dev)
    roles = set()
    for mask in range(1 << len(slots)) if slots else (0,):
        trial = dict(dev)
        for bit, (key, cands) in enumerate(slots):
            trial[key] = cands[(mask >> bit) & 1]
        roles.add((has_good_queue(trial), gate_denied_on(trial),
                   has_bad_record(trial), has_eligible_intent(trial)))
    return roles


def reachable_branches(row, pins=()):
    """整条消息**可达**的那些支（精确，不是两条基线单翻那种近似）。

    pins 是 ((设备, 键, 取值), ...)：把某几位钉死再算，用来判断「这一位影响不影响」。"""
    devs = []
    for d in _facts_devs(row):
        fixed = dict(d)
        for name, key, val in pins:
            if d.get('device') == name:
                fixed[key] = val
        devs.append(fixed)
    if not devs:
        return {None}
    roles = [device_roles(d) for d in devs]
    out = set()
    # 三之一：只要有一台**能**好队列且闸门不是明确拒绝 → queue_ok 可达
    if any(any(g and not den for g, den, _b, _i in r) for r in roles):
        out.add('undelivered_queue_ok')
    # 省略取值那一支之一：有好队列但**全部**被闸门拒绝
    for i, r in enumerate(roles):
        if any(g and den for g, den, _b, _i in r) and \
                all(any((not g) or den for g, den, _b, _i in rr)
                    for j, rr in enumerate(roles) if j != i):
            out.add(None)
            break
    # 三之二：没有任何设备好队列、而有一台是坏记录
    no_good = [any(not g for g, _d, _b, _i in r) for r in roles]
    if all(no_good):
        if any(any((not g) and b for g, _d, b, _i in r) for r in roles):
            out.add('undelivered_queue_lost')
        # 三之三：没好队列、没坏记录、有合资格意图
        if all(any((not g) and (not b) for g, _d, b, _i in r) for r in roles) \
                and any(any((not g) and (not b) and i
                            for g, _d, b, i in r) for r in roles):
            out.add('undelivered_pending_intent')
        # 三之四（剩余补集）：每台都能同时做到「非好队列、非坏记录、非合资格意图」
        if all(any((not g) and (not b) and (not i)
                   for g, _d, b, i in r) for r in roles):
            out.add(None)
    return out or {None}


def slot_readings(row):
    """按位算：这一位**影响不影响**选支（其余位取值不受限，但两次比较同口径）。

    返回 (span, matters)：span 是**可达**的那些支；matters 是
    {(设备, 键): True/False}——True 表示把这一位钉成两端会得到不同的可达集合。
    """
    span = reachable_branches(row)
    slots = gap_slots(row)
    matters = {}
    for _i, name, key, cands in slots:
        lo = reachable_branches(row, pins=((name, key, cands[0]),))
        hi = reachable_branches(row, pins=((name, key, cands[1]),))
        matters[(name, key)] = lo != hi
    return span, matters


def branch_span(row):
    """算得出来的那些支（去重）。不止一支＝这一行的选支定不下来。"""
    return slot_readings(row)[0]


def slot_matters(row, device, key):
    """这一位是不是**只翻它**就能改变结论。不适用位一律 False。"""
    return bool(slot_readings(row)[1].get((device, key)))


def undecided_slots(row):
    """仍然定不下来时，点名是哪几位撑开了结论。

    🔴 有些构造里**没有哪一位单独**能定下结论（四台设备那种要同时翻两位才到得了
    唯一的 `S25`），那时仍 MUST 报证据不足，并把**全部**参与的缺失位点出来——
    MUST NOT 因为「单独翻谁都不变」就当作定得下来。
    """
    span, matters = slot_readings(row)
    if len(span) <= 1:
        return []
    named = sorted(f'{name}.{key}' for (name, key), hit in matters.items()
                   if hit)
    if named:
        return named
    return sorted(f'{name}.{key}' for (_i, name, key, _c) in gap_slots(row))


def expected_branch_under(row, assume_unknown_eligible):
    """在「把未知／缺失一律当作不合资格」与「一律当作合资格」两种读法下各算一次。

    🔴 「缺证据会不会影响选支」MUST 从**全体事实**判断，MUST NOT 从报出来的结果
    倒推——从结果倒推等于让被测件自己决定要不要被检查。两种读法算出同一支，就说明
    这个缺口改变不了结论、不该判红；算出不同支，才是真正影响选支的证据缺口。
    """
    devs = _facts_devs(row)
    if any(has_good_queue(d) for d in devs):
        good = [d for d in devs if has_good_queue(d)]
        if good and all(gate_denied_on(d) for d in good):
            return None
        return 'undelivered_queue_ok'
    if any(has_bad_record(d) for d in devs):
        return 'undelivered_queue_lost'
    for d in devs:
        if has_eligible_intent(d):
            return 'undelivered_pending_intent'
        if assume_unknown_eligible and _flag(d, 'has_pending'):
            ck, cv = classify_bool(d, 'pending_confirmed')
            ek, ev = classify_bool(d, 'device_eligible')
            # 🔴 只上调**缺失**，不上调业务未知：未知是一条真实事实（按定义不构成
            # 合资格意图），不是证据缺口，所以它不该让「缺证据影响选支」这条成立。
            soft_c = cv is False if ck == VAL_OK else ck == VAL_MISSING
            soft_e = ek in (VAL_OK, VAL_MISSING) and \
                (ev is not False if ek == VAL_OK else True)
            if soft_c and soft_e:
                return 'undelivered_pending_intent'
    return None


def evidence_gap_matters(row):
    """这些缺失的缺口会不会改变选支？按**全体事实穷举**算，不看报出来的结果。

    🔴 两件事都 MUST 成立：一、从**全体事实**算，MUST NOT 从报出来的结果倒推；
    二、**凡是可能改变选支的事实都要纳入**（见 gap_slots），MUST NOT 让某个键的
    缺省悄悄把那台设备判成好队列、可交接或没有待投意图。
    """
    return len(branch_span(row)) > 1


# ---- 二：三份账本按「轮次 ＋ 设备 ＋ 非空凭据 ID」**双向**核对全集与事件 ----


def _index_receipts(items, side, mid, out):
    """按非空凭据 ID 建索引，顺带报缺 ID、非法 ID 与重复 ID。"""
    idx = {}
    for r in items or []:
        kind, rid = nonempty_id(r)
        if kind == VAL_MISSING:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 缺失的导出证据：{side}上设备 "
                        f"{r.get('device')!r} 的凭据没有凭据 ID，不许拿它做匹配"
                        f"（缺 ID 时任意匹配正是上一版的漏洞）"))
            continue
        if kind == VAL_ILLEGAL:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 非法值：{side}上的凭据 ID 是 {rid!r}，"
                        f"MUST 是非空字符串"))
            continue
        if rid in idx:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 非法值：{side}上凭据 ID {rid!r} 出现多于一次"))
            continue
        idx[rid] = r
    return idx


def _receipt_semantics(r, side, mid, out):
    """单条凭据自身的语义矛盾（类型都对、事实对不上）。"""
    where = f"{side}凭据 {r.get('receipt_id')!r}"
    inval = _flag(r, 'invalidated')
    lost = _flag(r, 'queue_lost')
    reason = r.get('invalidated_reason')
    if lost and inval and reason != QUEUE_LOST_REASON:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 语义矛盾：{where} 物理队列已丢，却按 "
                    f"{_reason_text(reason)} 失效——撤绑配物理丢失为真这种组合"
                    f"MUST NOT 被当作「队列丢失」的坏记录"))
    if inval and reason is None:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 缺失的导出证据：{where} 标了已失效却没给失效原因"))
    skind, sval = classify_seq(r, 'invalidation_seq')
    if skind == VAL_ILLEGAL:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 非法值：{where} 的失效次序是 {sval!r}"
                    f"（{type(sval).__name__}），MUST 是非布尔的正整数"))
    if not inval and skind == VAL_OK:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 语义矛盾：{where} 没有失效，却带着失效次序 {sval!r}"))


def _index_by_device(items, side, label, mid, out):
    """按设备建索引，**不许尾条覆盖**：重复一律点名，不是悄悄留最后一条。

    🔴 直接写 {x['device']: x for x in items} 会让后一条盖掉前一条——同一台设备
    报两条互相矛盾的意图／闸门决定时，核的其实只是最后那一条，等于没核。
    """
    idx = {}
    for it in items or []:
        if not isinstance(it, dict):
            out.append(('reconcile_three_branches',
                        f"msg {mid} 非法值：{side}的{label}里有一条不是对象"
                        f"（{it!r}）"))
            continue
        name = it.get('device')
        if not isinstance(name, str) or not name:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 非法值：{side}的{label}里有一条的设备名不是"
                        f"非空字符串（{name!r}）"))
            continue
        if name in idx:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 非法值：{side}的{label}里设备 {name!r} 出现"
                        f"多于一次——同一台设备只许有一条，MUST NOT 由尾条覆盖"))
            continue
        idx[name] = it
    return idx


def same_strict(a, b):
    """两处同一事实 MUST **逐字段严格**相等：类型与取值都算。"""
    if isinstance(a, bool) != isinstance(b, bool):
        return False, (f'类型不同：{type(a).__name__} vs {type(b).__name__}'
                       f'——布尔位 MUST 是严格布尔，数值 0/1 不算')
    if type(a) is not type(b) and not (a is None and b is None):
        return False, f'类型不同：{type(a).__name__} vs {type(b).__name__}'
    return (a == b), ('' if a == b else '取值不同')


SNAPSHOT_RECEIPT_FIELDS = (
    ('enqueue_invalidated', 'invalidated'),
    ('enqueue_invalidated_reason', 'invalidated_reason'),
    ('queue_lost', 'queue_lost'),
    ('invalidation_seq', 'invalidation_seq'),
)


RECEIPT_JOIN_FIELDS = ('device', 'created_in_round', 'invalidated',
                       'invalidated_reason', 'queue_lost', 'invalidation_seq')


def check_evidence_join(row, mid):
    """三份账本双向对账：账本 ↔ 独立采集 ↔ 选支事实快照。"""
    out = []
    facts = row.get('branch_facts')
    obs = row.get('observed')
    if facts is None or obs is None:
        return out                      # 配对缺失另有一条专门的红

    # —— 轮次：两边都要是非布尔正整数 ——
    for side, blk in (('选支事实快照', facts), ('独立采集', obs)):
        kind, val = classify_round(blk)
        if kind == VAL_ILLEGAL:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 非法值：{side}的轮次号是 {val!r}"
                        f"（{type(val).__name__}），MUST 是非布尔的正整数"))
        elif kind == VAL_MISSING:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 缺失的导出证据：{side}没给轮次号"))

    # —— 设备名：两边都要非空且唯一 ——
    o_dev_list = obs.get('devices') or []
    dupes = sorted({n for n in o_dev_list if o_dev_list.count(n) > 1})
    if dupes:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 非法值：独立采集的设备全集里 {dupes} 出现多于一次"))
    if any(not isinstance(n, str) or not n for n in o_dev_list):
        out.append(('reconcile_three_branches',
                    f"msg {mid} 非法值：独立采集的设备全集里有名字不是非空字符串"
                    f"（{o_dev_list!r}）"))

    # —— 凭据 ID 索引（账本侧与独立采集侧各一份）——
    led_idx = _index_receipts(row.get('enqueue_receipts'), '账本', mid, out)
    obs_idx = _index_receipts(obs.get('receipts'), '独立采集', mid, out)
    for side, src_key, idx in (('账本', 'enqueue_receipts', led_idx),
                               ('独立采集', 'observed.receipts', obs_idx)):
        for rid, r in sorted(idx.items()):
            kind, val = classify_bool(r, 'created_in_round')
            if kind != VAL_OK:
                out.append(('reconcile_three_branches',
                            f"msg {mid} [J-ROUND-FLAG] {side}（来源键 "
                            f"{src_key}）上凭据 {rid!r} 的 created_in_round 是 "
                            f"{val!r}（{kind}），MUST 是**严格布尔**——两侧同缺或"
                            f"同为数值 0 时「本轮新增」与「选支前就在」分不开，"
                            f"旧凭据那一侧的反查就全落空"))
    for r in led_idx.values():
        _receipt_semantics(r, '账本', mid, out)
    for r in obs_idx.values():
        _receipt_semantics(r, '独立采集', mid, out)

    # —— 全集**双向**相等：一起隐去或一起虚构，在这里露馅 ——
    only_led = sorted(set(led_idx) - set(obs_idx))
    only_obs = sorted(set(obs_idx) - set(led_idx))
    if only_led:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 账本上有凭据 {only_led} 而独立采集里没有"
                    f"（两份证据一起隐去账本里的旧凭据，在全集双向核对下露馅）"))
    if only_obs:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 独立采集里有凭据 {only_obs} 而账本上没有"
                    f"（两份证据一起虚构一条没有账本依据的凭据）"))

    # —— 逐项事件相等 ——
    for rid in sorted(set(led_idx) & set(obs_idx)):
        a, b = led_idx[rid], obs_idx[rid]
        for key in RECEIPT_JOIN_FIELDS:
            same, why = same_strict(a.get(key), b.get(key))
            if not same:
                out.append(('reconcile_three_branches',
                            f"msg {mid} [J-TYPE] 凭据 {rid!r} 的 {key} 两处不一致"
                            f"（账本 {a.get(key)!r}／独立采集 {b.get(key)!r}；"
                            f"{why}）"))

    # —— 快照每一条声称都要落到一条**具体的**凭据上 ——
    joined = {rid: obs_idx[rid] for rid in set(led_idx) & set(obs_idx)}
    for d in facts.get('devices') or []:
        rid = d.get('receipt_id')
        if not isinstance(rid, str) or not rid:
            continue
        owner = (joined.get(rid) or led_idx.get(rid) or obs_idx.get(rid) or {})
        if owner and owner.get('device') != d.get('device'):
            out.append(('reconcile_three_branches',
                        f"msg {mid} [J-ALIEN-RECEIPT] 快照里设备 "
                        f"{d.get('device')!r} 引用了凭据 {rid!r}，而那条凭据属于"
                        f"设备 {owner.get('device')!r}——拿别台的凭据充数，"
                        f"与它自己有没有入队记录无关"))
    for d in facts.get('devices') or []:
        name = d.get('device')
        claims_enqueue = _flag(d, 'has_enqueue')
        bad = has_bad_record(d)
        if bad and not claims_enqueue:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 语义矛盾：设备 {name} 的 has_enqueue 为假，"
                        f"却同时报了一条坏记录"))
        if not claims_enqueue:
            for key in ('enqueue_invalidated', 'queue_lost'):
                if _flag(d, key):
                    out.append(('reconcile_three_branches',
                                f"msg {mid} 语义矛盾：设备 {name} 没有入队记录，"
                                f"却把 {key} 置为真"))
            if classify_seq(d, 'invalidation_seq')[0] == VAL_OK:
                out.append(('reconcile_three_branches',
                            f"msg {mid} 语义矛盾：设备 {name} 没有入队记录，"
                            f"却带着失效次序"))
            continue
        kind, rid = nonempty_id(d)
        if kind != VAL_OK:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 缺失的导出证据：快照说设备 {name} 有入队记录，"
                        f"却没给非空凭据 ID，无法落到一条具体的凭据上"
                        f"（缺 ID 时任意匹配正是上一版的漏洞）"))
            continue
        j = joined.get(rid)
        if j is None:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 快照引用的凭据 {rid!r} 不在账本与独立采集"
                        f"双向对齐后的全集里（杜撰好队列／冒充坏记录）"
                        f"[J-UNALIGNED]"))
            continue
        if j.get('device') != name:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 快照把设备 {name} 的事实挂在凭据 {rid!r} 上，"
                        f"而那条凭据属于设备 {j.get('device')!r}"))
            continue
        if bad:
            if _flag(j, 'created_in_round'):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照把**本轮新增**的凭据 {rid!r} 当成旧的"
                            f"坏记录——本轮新增的那一条是补件结果，不是选支前的事实"))
            if not (_flag(j, 'queue_lost')
                    or (_flag(j, 'invalidated')
                        and j.get('invalidated_reason') == QUEUE_LOST_REASON)):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照说凭据 {rid!r} 是坏记录，对齐后的事实"
                            f"里它既没有物理丢失、也不是按「队列丢失」失效"))
            if _flag(d, 'enqueue_invalidated') and not _flag(j, 'invalidated'):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照说凭据 {rid!r} 已失效，对齐后的事实里"
                            f"它**并未实际失效**"))
        if has_good_queue(d):
            if _flag(j, 'created_in_round'):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照把**本轮新增**的凭据 {rid!r} 当成选支前"
                            f"就在的好队列"))
            if _flag(j, 'invalidated') or _flag(j, 'queue_lost'):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照说凭据 {rid!r} 是好队列，对齐后的事实里"
                            f"它已失效或物理队列已丢"))

    # —— 账本里还活着的旧凭据，快照不许当它不存在（隐去好队列）——
    for rid, j in sorted(joined.items()):
        live = (not _flag(j, 'invalidated') and not _flag(j, 'queue_lost')
                and not _flag(j, 'created_in_round'))
        if not live:
            continue
        claimed = [d for d in (facts.get('devices') or [])
                   if d.get('receipt_id') == rid and has_good_queue(d)]
        if not claimed:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 对齐后的事实里凭据 {rid!r}（设备 "
                        f"{j.get('device')!r}）本轮之前就在、未失效未丢，快照却没有"
                        f"把它算作好队列（隐去好队列）"))

    for rid, j in sorted(joined.items()):
        if _flag(j, 'created_in_round'):
            continue
        claimed = [d for d in (facts.get('devices') or [])
                   if d.get('receipt_id') == rid]
        if not claimed:
            out.append(('reconcile_three_branches',
                        f"msg {mid} [J-HIDE-RECEIPT] 对齐后的事实里凭据 {rid!r}"
                        f"（设备 {j.get('device')!r}）本轮之前就在，快照却整个"
                        f"没有它——旧凭据一条都不许被隐去，撤绑那种也算"))
            continue
        d = claimed[0]
        if not _flag(d, 'has_enqueue'):
            out.append(('reconcile_three_branches',
                        f"msg {mid} [J-CLAIM-NOENQ] 快照引用了凭据 {rid!r}，"
                        f"却把 has_enqueue 记成 {d.get('has_enqueue')!r}"))
        for fkey, jkey in SNAPSHOT_RECEIPT_FIELDS:
            same, why = same_strict(d.get(fkey), j.get(jkey))
            if not same:
                out.append(('reconcile_three_branches',
                            f"msg {mid} [J-LOSS-FLIP] 凭据 {rid!r} 的 {jkey} 在"
                            f"快照与对齐后的事实两处不一致（快照 "
                            f"{d.get(fkey)!r}／事实 {j.get(jkey)!r}；{why}）"
                            f"——只改其中一位、别的位照留，同样是改口径"))

    for rid, j in sorted(joined.items()):
        if _flag(j, 'created_in_round'):
            continue
        aligned_bad = _flag(j, 'queue_lost') or (
            _flag(j, 'invalidated')
            and j.get('invalidated_reason') == QUEUE_LOST_REASON)
        if not aligned_bad:
            continue
        claimed = [d for d in (facts.get('devices') or [])
                   if d.get('receipt_id') == rid]
        if len(claimed) > 1:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 非法值：快照里凭据 {rid!r} 被多于一条设备事实"
                        f"引用，MUST NOT 由尾条覆盖"))
        if not claimed:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 对齐后的事实里凭据 {rid!r}（设备 "
                        f"{j.get('device')!r}）本轮之前就在、且是按「队列丢失」的"
                        f"坏记录，快照却整个没有它（隐去坏记录）"))
            continue
        d = claimed[0]
        if not has_bad_record(d):
            out.append(('reconcile_three_branches',
                        f"msg {mid} 对齐后的事实里凭据 {rid!r} 是按「队列丢失」的"
                        f"坏记录，快照却没把它算作坏记录"
                        f"（has_enqueue={d.get('has_enqueue')!r}／"
                        f"invalidated={d.get('enqueue_invalidated')!r}／"
                        f"reason={_reason_text(d.get('enqueue_invalidated_reason'))}"
                        f"／queue_lost={d.get('queue_lost')!r}）"
                        f"——改称撤绑或说成好队列都算漏过"))
        fr, jr = d.get('enqueue_invalidated_reason'), j.get('invalidated_reason')
        if _flag(j, 'invalidated') and fr != jr:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 凭据 {rid!r} 的失效原因两处不一致"
                        f"（快照 {_reason_text(fr)}／对齐后的事实 "
                        f"{_reason_text(jr)}）"))
        if d.get('invalidation_seq') != j.get('invalidation_seq'):
            out.append(('reconcile_three_branches',
                        f"msg {mid} 凭据 {rid!r} 的失效次序两处不一致"
                        f"（快照 {d.get('invalidation_seq')!r}／对齐后的事实 "
                        f"{j.get('invalidation_seq')!r}）"))

    # —— 设备全集：三份两两双向 ——
    f_devs = {d.get('device') for d in (facts.get('devices') or [])}
    o_devs = set(o_dev_list)
    led_devs = {r.get('device') for r in led_idx.values()} | \
        {p.get('device') for p in (row.get('pending_deliveries') or [])}
    for lhs, rhs, lname, rname in (
            (led_devs, o_devs, '账本', '独立采集'),
            (led_devs, f_devs, '账本', '选支事实快照')):
        miss = sorted(lhs - rhs)
        if miss:
            out.append(('reconcile_three_branches',
                        f"msg {mid} {lname}上的设备 {miss} 不在{rname}的全集里"))

    # —— 意图：账本与独立采集双向 ——
    led_int = _index_by_device(row.get('pending_deliveries'), '账本',
                               '待投意图', mid, out)
    obs_int = _index_by_device(obs.get('intents'), '独立采集',
                               '待投意图', mid, out)
    for side, idx in (('账本', led_int), ('独立采集', obs_int)):
        for name, it in sorted(idx.items()):
            for key in ('confirmed', 'eligible'):
                kind, val = classify_bool(it, key)
                if kind == VAL_ILLEGAL:
                    out.append(('reconcile_three_branches',
                                f"msg {mid} [J-INTENT-TYPE] 非法值：{side}上设备 "
                                f"{name} 的意图 "
                                f"{key} 是 {val!r}（{type(val).__name__}），"
                                f"MUST 是严格布尔"))
    for miss in sorted(set(led_int) - set(obs_int)):
        out.append(('reconcile_three_branches',
                    f"msg {mid} 账本上设备 {miss!r} 有待投意图，独立采集里没有"))
    for extra in sorted(set(obs_int) - set(led_int)):
        out.append(('reconcile_three_branches',
                    f"msg {mid} 独立采集里设备 {extra!r} 有待投意图，账本上没有"))
    for name in sorted(set(led_int) & set(obs_int)):
        for key in ('confirmed', 'eligible'):
            if classify_bool(led_int[name], key) != \
                    classify_bool(obs_int[name], key):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 设备 {name} 的 {key} 在账本与独立采集"
                            f"两处不一致"))

    for name in sorted(set(led_int) & set(obs_int)):
        claimed = [d for d in (facts.get('devices') or [])
                   if d.get('device') == name and _flag(d, 'has_pending')]
        if not claimed:
            out.append(('reconcile_three_branches',
                        f"msg {mid} [J-HIDE-INTENT] 账本与独立采集都显示设备 "
                        f"{name} 有待投意图，快照却把 has_pending 记成 "
                        f"{[d.get('has_pending') for d in (facts.get('devices') or []) if d.get('device') == name]!r}"
                        f"——不合资格的意图同样不许隐去"))
            continue
        d = claimed[0]
        for fkey, ikey in (('pending_confirmed', 'confirmed'),
                           ('device_eligible', 'eligible')):
            same, why = same_strict(d.get(fkey), led_int[name].get(ikey))
            if not same:
                out.append(('reconcile_three_branches',
                            f"msg {mid} [J-INTENT-FIELD] 设备 {name} 的 {ikey} "
                            f"在快照与账本两处不一致（快照 {d.get(fkey)!r}／"
                            f"账本 {led_int[name].get(ikey)!r}；{why}）"))

    for name in sorted(set(led_int) & set(obs_int)):
        both_eligible = all(
            classify_bool(src[name], 'confirmed') == (VAL_OK, False)
            and classify_bool(src[name], 'eligible') == (VAL_OK, True)
            for src in (led_int, obs_int))
        if not both_eligible:
            continue
        claimed = [d for d in (facts.get('devices') or [])
                   if d.get('device') == name and has_eligible_intent(d)]
        if not claimed:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 账本与独立采集都显示设备 {name} 有合资格意图"
                        f"（confirmed 明确为假、资格明确为真），快照却没把它算作"
                        f"合资格意图（隐去合资格意图）"))

    # —— 闸门：**双向**。快照说放行而独立采集说拒绝，同样是矛盾 ——
    obs_gate = _index_by_device(obs.get('gate_decisions'), '独立采集',
                                '闸门决定', mid, out)
    known_devs = {d.get('device') for d in (facts.get('devices') or [])} | \
        set(o_dev_list)
    for name in sorted(set(obs_gate) - known_devs):
        out.append(('reconcile_three_branches',
                    f"msg {mid} [J-GATE-ALIEN] 独立采集里有设备 {name!r} 的闸门"
                    f"决定，而这台设备不在任何一侧的设备全集里"))
    for name, g in sorted(obs_gate.items()):
        kind, val = classify_bool(g, 'allowed')
        if kind == VAL_ILLEGAL:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 非法值：独立采集上设备 {name} 的闸门 allowed "
                        f"是 {val!r}（{type(val).__name__}），MUST 是严格布尔"))
    for d in facts.get('devices') or []:
        name = d.get('device')
        fk, fv = classify_bool(d, 'handoff_gate_allowed')
        g = obs_gate.get(name)
        ok_, ov = classify_bool(g, 'allowed') if g else (VAL_MISSING, None)
        if fk == VAL_OK and ok_ == VAL_OK and fv != ov:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 语义矛盾：设备 {name} 的闸门决定两处相反"
                        f"（快照 allowed={fv!r}／独立采集 allowed={ov!r}）"))
        elif fk == VAL_OK and ok_ != VAL_OK:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 缺失的导出证据：快照给了设备 {name} 的闸门决定"
                        f"（allowed={fv!r}），独立采集里没有可比对的那一条"))
        elif ok_ == VAL_OK and ov is False and fk != VAL_OK:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 语义矛盾：独立采集里设备 {name} 的闸门被拒，"
                        f"快照却没有记下这件事"))
    return out


def _observed(row):
    return row.get('observed') or None


def check_facts_independence(row, mid):
    """按同一轮次、设备与凭据 ID，把快照与独立采集的事实逐项核对。"""
    out = []
    facts = row.get('branch_facts')
    obs = _observed(row)
    if facts is None and obs is None:
        return out
    if facts is not None and obs is None:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 只给了选支事实快照、没给**独立采集**的本轮前后"
                    f"状态／事件：快照由被测件自己产生，单凭它复算仍是自证"))
        return out
    if obs is not None and facts is None:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 给了独立采集的本轮事实却没给选支事实快照，"
                    f"两份证据缺一不可（省掉快照 MUST NOT 反而更容易绿）"))
        return out
    if facts is None or obs is None:
        return out                      # 两条配对检查之一被摘掉时干净退出
    # 一、同一轮次
    fr, orr = facts.get('round'), obs.get('round')
    if fr is None or orr is None:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 缺失的导出证据：快照或独立采集的事实没给轮次号"
                    f"（{fr!r}／{orr!r}），两份对不上号"))
        return out
    if fr != orr:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 快照轮次 {fr} 与独立采集的轮次 {orr} 不是同一轮"))
        return out
    # 二、设备全集必须**完全相同**：隐去一台或杜撰一台都在这里露馅
    f_devs = {d.get('device') for d in (facts.get('devices') or [])}
    o_devs = set(obs.get('devices') or [])
    if f_devs != o_devs:
        missing = sorted(o_devs - f_devs)
        extra = sorted(f_devs - o_devs)
        bits = []
        if missing:
            bits.append(f"快照**隐去**了 {missing}")
        if extra:
            bits.append(f"快照**杜撰**了 {extra}")
        out.append(('reconcile_three_branches',
                    f"msg {mid} 选支事实快照与独立采集的设备全集不一致："
                    f"{'；'.join(bits)}（轮次 {fr}）"))
    # 三、逐设备按凭据 ID 核
    o_recs = obs.get('receipts') or []
    by_dev = {}
    for r in o_recs:
        by_dev.setdefault(r.get('device'), []).append(r)
    for d in facts.get('devices') or []:
        name = d.get('device')
        live = [r for r in by_dev.get(name, [])
                if not r.get('invalidated') and not r.get('queue_lost')
                and not r.get('created_in_round')]
        if has_good_queue(d):
            rid = d.get('receipt_id')
            if rid is None:
                out.append(('reconcile_three_branches',
                            f"msg {mid} 缺失的导出证据：快照说设备 {name} 有好队列"
                            f"却没给凭据 ID，无法与独立采集的那一条对上"))
            elif not any(r.get('receipt_id') == rid for r in live):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照说设备 {name} 有好队列（凭据 {rid!r}），"
                            f"独立采集里却没有这样一条**本轮之前就在、且未失效未丢**"
                            f"的凭据（杜撰好队列）"))
        elif live:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 独立采集里设备 {name} 还有未失效未丢的旧凭据 "
                        f"{[r.get('receipt_id') for r in live]}，快照却说它没有好队列"
                        f"（隐去好队列）"))
        if has_bad_record(d):
            rid = d.get('receipt_id')
            backing = [r for r in by_dev.get(name, [])
                       if (rid is None or r.get('receipt_id') == rid)
                       and (r.get('queue_lost')
                            or (r.get('invalidated')
                                and r.get('invalidated_reason')
                                == QUEUE_LOST_REASON))]
            if not backing:
                reasons = sorted({_reason_text(r.get('invalidated_reason'))
                                  for r in by_dev.get(name, [])})
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照说设备 {name} 是坏记录（凭据 {rid!r}），"
                            f"独立采集里那台设备的失效原因是 {reasons}，不是"
                            f"「队列丢失」（拿别的原因的失效替代丢失记录）"))
            if backing:
                b = backing[0]
                if b.get('invalidated') and \
                        b.get('invalidation_seq') != d.get('invalidation_seq'):
                    out.append(('reconcile_three_branches',
                                f"msg {mid} 设备 {name} 的失效次序两处不一致"
                                f"（快照 {d.get('invalidation_seq')!r}／独立采集 "
                                f"{b.get('invalidation_seq')!r}）"))
                if b.get('invalidated') and not b.get('invalidated_in_round'):
                    out.append(('reconcile_three_branches',
                                f"msg {mid} 设备 {name} 的坏记录在独立采集里不是"
                                f"**本轮**失效的，它不该由本轮来处置"))
        # 四、意图的 confirmed 与资格两处必须一致
        if _flag(d, 'has_pending'):
            o_int = [i for i in (obs.get('intents') or [])
                     if i.get('device') == name]
            if not o_int:
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照说设备 {name} 有待投意图，独立采集里"
                            f"没有那一条"))
            else:
                for key, okey in (('pending_confirmed', 'confirmed'),
                                  ('device_eligible', 'eligible')):
                    fk, fv = classify_bool(d, key)
                    ok_, ov = classify_bool(o_int[0], okey)
                    if (fk, fv) != (ok_, ov):
                        out.append(('reconcile_three_branches',
                                    f"msg {mid} 设备 {name} 的 {okey} 两处不一致"
                                    f"（快照 {fk}/{fv!r}／独立采集 {ok_}/{ov!r}）"))
        # 五、闸门决定也要有独立读数
        if gate_denied_on(d):
            gates = [g for g in (obs.get('gate_decisions') or [])
                     if g.get('device') == name]
            if not gates or classify_bool(gates[0], 'allowed') != (VAL_OK, False):
                out.append(('reconcile_three_branches',
                            f"msg {mid} 快照说设备 {name} 的交接闸门被拒，独立采集"
                            f"里没有这条明确为假的闸门读数（{gates!r}）"))
    return out


def check_branch_facts_complete(row, mid):
    """选支相关的事实位 MUST **显式导出**，缺一位就报缺失并指出它跨了哪两支。"""
    out = []
    span, matters = slot_readings(row)
    straddle = '／'.join(sorted(
        (b or '（省略取值）') if isinstance(b, str) or b is None else str(b)
        for b in span))
    # 🔴 定不下来时**明确报证据不足**并点名是哪几位把结论撑开的，不拿位数阈值兜。
    undecided = sorted(f'{n}.{k}' for (n, k), hit in matters.items() if hit) \
        or sorted(f'{n}.{k}' for (_i, n, k, _c) in gap_slots(row))
    if len(span) > 1 and undecided:
        out.append(('reconcile_three_branches',
                    f"msg {mid} [GAP-UNDECIDED] 证据不足：按全体事实算，这一行的"
                    f"选支在 {straddle} 之间定不下来，撑开结论的是 {undecided}"
                    f"——MUST 先补齐这几位，MUST NOT 由缺省替它选一支"))
    for d in _facts_devs(row):
        name = d.get('device')
        need = ['has_enqueue', 'has_pending']
        if _flag(d, 'has_enqueue'):
            need += ['enqueue_invalidated', 'queue_lost']
        if has_good_queue(d):
            need += ['handoff_gate_allowed']
        for key in need:
            if classify_bool(d, key)[0] != VAL_MISSING:
                continue
            out.append(('reconcile_three_branches',
                        f"msg {mid} 缺失的导出证据：设备 {name} 没给 {key}，"
                        f"而这一位可能改变选支（穷举两端算得出的支：{straddle}）"
                        f"——缺省 MUST NOT 悄悄偏向其中某一支"))
        if _flag(d, 'enqueue_invalidated') and \
                classify_reason(d)[0] == VAL_MISSING:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 缺失的导出证据：设备 {name} 标了已失效却没给"
                        f"失效原因，而「按队列丢失失效」与「按别的原因失效」"
                        f"分落两支（穷举两端算得出的支：{straddle}）"))
    return out


def check_branch_selection(row, mid, outcome, action):
    """独立复算期望的那一支，再与报出来的结果取值与动作比对。"""
    out = []
    facts = row.get('branch_facts')
    if facts is None:
        if outcome in THIRD_RESULT_OUTCOMES:
            out.append(('reconcile_three_branches',
                        f"msg {mid} 报了结果三的 {outcome}，却没有导出选支前的"
                        f"全设备事实（无法独立复算该选哪一支）"))
        out += check_facts_independence(row, mid)
        return out
    out += check_branch_facts(row, mid, outcome)
    out += check_branch_facts_complete(row, mid)
    out += check_facts_independence(row, mid)
    out += check_evidence_join(row, mid)
    want_outcome, want_action, why = expected_branch(row)
    got_action = None if action in (None, 'none') else action
    if outcome != want_outcome:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 按选支前的全设备事实独立复算应落在 "
                    f"{want_outcome or '（省略取值）'}，实际报的是 "
                    f"{outcome or '（省略取值）'}（{why}）"))
    if got_action != want_action:
        out.append(('reconcile_three_branches',
                    f"msg {mid} 按独立复算应取动作 {want_action or '（无动作）'}，"
                    f"实际报的是 {got_action or '（无动作）'}（{why}）"))
    return out


def reconcile(sender_path, receiver_path):
    sender = load_ledger(sender_path)
    receiver = load_ledger(receiver_path)
    sender_by_id = {row['msg_id']: row for row in sender}
    findings = []

    def finding(criterion, detail):
        findings.append({'criterion': criterion, 'detail': detail})

    for row in receiver:
        mid = row['msg_id']
        srow = sender_by_id.get(mid)
        if srow is None:
            finding('no_ghost', f"msg {mid} 在对端出现但 sender 账本没有")
            continue
        state = srow['state']
        if state not in EXPLAINABLE:
            finding('explainable_states', f"msg {mid} 状态 {state} 越集")
            finding('no_loss', f"msg {mid} 状态 {state} 不可解释")
            continue
        for key in ('recipient', 'idem_key'):
            if row.get(key) != srow.get(key):
                finding('key_field_set',
                        f"msg {mid} {key} 两端不一致（疑似重发或错投）")
        enqueued = row.get('enqueue_receipts') or []
        attempts = row.get('handoff_attempts') or []
        handoff = row.get('handoff_receipt')
        registered = [a for a in attempts if a.get('outcome') == 'registered_new']

        if len(registered) > 1 or (handoff is None and registered):
            finding('exactly_once_handoff',
                    f"msg {mid} 登记新交接 {len(registered)} 次（S17/S18）")
        if handoff is not None:
            for field in ('device', 'agent', 't_handoff'):
                if handoff.get(field) in (None, ''):
                    finding('exactly_once_handoff',
                            f"msg {mid} 交接凭据缺 {field}")

        # DL-001-S08 三段：只凭两件事实，不看设备在线/注销/ACK。
        want_stage = three_stage(row)
        if state != want_stage:
            if state == 'given' and want_stage != 'given':
                finding('three_stage_state',
                        f"msg {mid} 无最终交接凭据却判 given"
                        f"（入队凭据不得当交付证明，S01）")
            elif want_stage == 'given':
                finding('three_stage_state',
                        f"msg {mid} 有最终交接凭据却显示 {state}（应 given）")
            elif want_stage == 'stored' and state == 'accepted':
                finding('three_stage_state',
                        f"msg {mid} 有可用入队记录却显示 accepted"
                        f"（注销/离线不得把 stored 退回 accepted，S22/S08）")
            elif want_stage == 'accepted':
                finding('three_stage_state',
                        f"msg {mid} 无可用入队记录却显示 {state}"
                        f"（失效记录不得撑 stored，S08/S11）")

        # DL-003-S02 对账三分支。
        outcome = row.get('reconcile_outcome')
        action = row.get('reconcile_action')
        if outcome is not None and outcome not in OUTCOMES:
            finding('reconcile_three_branches', f"msg {mid} 未知对账结果 {outcome}")
        if outcome is None and action not in (None, 'none'):
            finding('reconcile_three_branches',
                    f"msg {mid} 没有对账结果取值却留着动作 {action}"
                    f"（省略取值时须一并清掉动作，S25）")
        # 动作与结果一一绑死：三个动作各自只许出现在它自己那个结果上。
        if action in ACTIONS and OUTCOME_ACTION.get(outcome) != action:
            finding('reconcile_three_branches',
                    f"msg {mid} 动作 {action} 出现在结果 {outcome} 上"
                    f"（各动作与各结果一一绑死，S02 结果三）")
        # 🔴 期望「无动作」的结果带**任何**动作即红，含不在三个已知取值里的
        # 杜撰值。这一条与「有动作却没有结果取值即红」是一对：少了它，
        # handoff_found 配一个杜撰动作会全绿（结果二本身只查 state）。
        if OUTCOME_ACTION.get(outcome) == 'none' and \
                action not in (None, 'none'):
            finding('reconcile_three_branches',
                    f"msg {mid} 结果 {outcome} 本该不做任何动作，却带着动作 "
                    f"{action}（S02 结果一与结果二都只更新状态）")
        # 🔴 选支证据：按选支前的全设备事实独立复算期望的那一支再比对。
        for crit, detail in check_branch_selection(row, mid, outcome, action):
            finding(crit, detail)
        if outcome == 'authority_unreachable':
            if state != want_stage and handoff is None:
                pass  # 状态字段若被改，three_stage_state 已抓
            if action not in (None, 'none'):
                finding('reconcile_three_branches',
                        f"msg {mid} 权威不可达却执行了 {action}（S02 结果一）")
            if not row.get('display_unknown'):
                finding('reconcile_three_branches',
                        f"msg {mid} 权威不可达却未显示未知（S20）")
        elif outcome == 'handoff_found':
            if state != 'given':
                finding('reconcile_three_branches',
                        f"msg {mid} 查到交接凭据却未判 given（S02 结果二）")
        elif outcome in ('undelivered_queue_ok', 'undelivered_queue_lost',
                         'undelivered_pending_intent'):
            if row.get('display_unknown'):
                finding('reconcile_three_branches',
                        f"msg {mid} 查询可达且确认未交却判未知（S20 禁止）")
            if outcome == 'undelivered_pending_intent':
                # S24 结果三之三：续做那一次未确认的待投。
                if action != 'resumed_pending_delivery':
                    finding('reconcile_three_branches',
                            f"msg {mid} 有待投意图待续做却未续做那一次待投"
                            f"（{action}，S24）")
                elif row.get('resupply'):
                    finding('reconcile_three_branches',
                            f"msg {mid} 续做待投意图却补了队列"
                            f"（没有可失效的旧入队记录，S24 禁止）")
                # 🔴 优先级互斥：S11 先于 S24。
                lost = queue_lost_records(row)
                if lost:
                    finding('reconcile_three_branches',
                            f"msg {mid} 报 S24 续做待投，但同一条消息上还有 "
                            f"{len(lost)} 条尚待按队列丢失失效或已如此失效的"
                            f"入队记录（设备 "
                            f"{[r.get('device') for r in lost]}）——按 S02 的"
                            f"优先级它本该落在结果三之二（S11）上，两支不得同时成立")
                # 触发键必须真的成立：拿不出 confirmed 假且 eligible 真的意图即红。
                if not resumable_intents(row):
                    finding('reconcile_three_branches',
                            f"msg {mid} [S24-TRIGGER] 报 S24 却没有 confirmed 假"
                            f"且 eligible 真的待投意图（触发键不成立，S24）")
            elif outcome == 'undelivered_queue_lost':
                # S11 这一支反过来要拿得出那条触发事实，否则它也站不住。
                if not queue_lost_records(row):
                    finding('reconcile_three_branches',
                            f"msg {mid} 报 S11 队列已丢，却拿不出一条尚待按队列"
                            f"丢失失效或已如此失效的入队记录（S02 结果三之二）")
                good, _ = _good_and_lost_live(row)
                if good:
                    finding('reconcile_three_branches',
                            f"msg {mid} 报 S11 补件，但选支时设备 {good} 上还有"
                            f"好队列——好队列优先，S11 只在没有好队列时接手"
                            f"（S02 结果三之一先于三之二）")
            if outcome == 'undelivered_queue_ok':
                good, lost_but_live = _good_and_lost_live(row)
                if not good:
                    extra = (f"（设备 {lost_but_live} 上那条记录虽未失效，但物理"
                             f"队列已丢，按定义是坏记录不是好队列）"
                             if lost_but_live else "")
                    finding('reconcile_three_branches',
                            f"msg {mid} 报结果三之一队列可用，却一条好队列都没有"
                            f"{extra}（S02 结果三之一的触发事实不成立）")
                if action != 'resumed_original_queue':
                    finding('reconcile_three_branches',
                            f"msg {mid} 队列可用却未用原队列幂等交接（{action}）")
                elif row.get('resupply'):
                    finding('reconcile_three_branches',
                            f"msg {mid} 队列可用却补了队列（S02 结果三）")
            elif outcome == 'undelivered_queue_lost':
                resupply = row.get('resupply')
                if action != 'invalidated_and_resupplied' or not resupply:
                    finding('queue_loss_resupply',
                            f"msg {mid} 队列已丢却未走失效+补队列（{action}）")
                else:
                    if not any(r.get('invalidated') for r in enqueued):
                        finding('queue_loss_resupply',
                                f"msg {mid} 补队列前未失效旧入队记录（S11）")
                    if resupply.get('msg_id') != mid or \
                            resupply.get('idem_key') != row.get('idem_key'):
                        finding('queue_loss_resupply',
                                f"msg {mid} 补队列换了原消息 ID 或原幂等键（S11）")
                    if resupply.get('new_message_id'):
                        finding('queue_loss_resupply',
                                f"msg {mid} 补队列生成了新消息 ID（S11）")

        # 键字段集恰为三项；内容摘要绝不入键。
        for sub in row.get('submissions') or []:
            ek = sub.get('enqueue_key') or {}
            if set(ek.keys()) != set(KEY_FIELDS):
                finding('key_field_set',
                        f"msg {mid} 入队键字段集 {sorted(ek.keys())} ≠ "
                        f"{list(KEY_FIELDS)}（S01/S08/T-80）")
            if sub.get('content_hash') in (list(ek.values()) if ek else []):
                finding('key_field_set',
                        f"msg {mid} 内容摘要混进了键（T-80 禁止）")
        for rec in enqueued:
            if rec.get('device') in (None, '') or rec.get('t_enqueue') is None:
                finding('enqueue_receipt_marked',
                        f"msg {mid} 入队凭据缺设备或入队时刻（T-78）")
            if rec.get('proves') != 'enqueue_only':
                finding('enqueue_receipt_marked',
                        f"msg {mid} 入队凭据未标记只表示已入队（S01/T-78）")
        seen = {}
        for sub in row.get('submissions') or []:
            ek = sub.get('enqueue_key')
            h = sub.get('content_hash')
            k = json.dumps(ek, sort_keys=True) if ek else sub.get('idem_key')
            if k in seen and seen[k] != h and sub.get('accepted'):
                finding('same_key_conflict',
                        f"msg {mid} 同键异内容摘要被受理（S05 应拒）")
            seen.setdefault(k, h)

        for ev in row.get('late_events') or []:
            if state == 'given' and ev.get('type') in (
                    'ack', 'delivery_report', 'enqueue_report',
                    'receipt_refetch') and \
                    (ev.get('state_changed') or ev.get('redelivered')):
                finding('late_event_no_rollback',
                        f"msg {mid} 迟到 {ev.get('type')} 改状态或再交接")
        refetched = [a for a in attempts if a.get('outcome') == 'ack_refetched']
        if refetched and len(registered) > 1:
            finding('ack_recoverable',
                    f"msg {mid} ACK 重取后出现第二次交接（S19）")
        enqueue_times = [e['t_enqueue'] for e in enqueued
                         if e.get('t_enqueue') is not None]
        attempt_times = [a['t'] for a in attempts if a.get('t') is not None]
        if enqueue_times != sorted(enqueue_times) or \
                attempt_times != sorted(attempt_times):
            finding('clock_immune', f"msg {mid} 同一凭据流时刻倒序（S10）")

    receiver_ids = {r['msg_id'] for r in receiver}
    for row in sender:
        rrow = next((r for r in receiver if r['msg_id'] == row['msg_id']), None)
        has_any = rrow is not None and (
            rrow.get('handoff_receipt') is not None or
            (rrow.get('enqueue_receipts') or []))
        if row['msg_id'] not in receiver_ids and row['state'] not in EXPLAINABLE:
            finding('no_loss', f"msg {row['msg_id']} 状态 {row['state']} 不可解释")
        if not has_any and row['state'] == 'given':
            finding('no_loss',
                    f"msg {row['msg_id']} 判 given 但对端无任何凭据（可能丢失）")

    criteria = ['no_loss', 'exactly_once_handoff', 'three_stage_state',
                'reconcile_three_branches', 'queue_loss_resupply', 'no_ghost',
                'key_field_set', 'enqueue_receipt_marked', 'same_key_conflict',
                'late_event_no_rollback', 'ack_recoverable', 'clock_immune',
                'explainable_states']
    return {
        'verdict': 'PASS' if not findings else 'FAIL',
        'sender_rows': len(sender),
        'receiver_rows': len(receiver),
        'findings': findings,
        'criteria': {c: not any(f['criterion'] == c for f in findings)
                     for c in criteria},
    }


# ---- 跨区唯一授予（DL-003-S13–S16、S23） ----

def check_grant_log(rows):
    """授予日志核对。findings 空即 PASS。"""
    findings = []
    by_task = {}
    for row in rows:
        by_task.setdefault(row['task_key'], []).append(row)
    for task, events in by_task.items():
        grants = [e for e in events if e['outcome'] == 'granted']
        if len(grants) > 1:
            findings.append(f'task {task}: 授予成功 {len(grants)} 次（S13 须恰一方）')
        for e in events:
            if e['outcome'] == 'granted' and e.get('side') != 'primary-git':
                findings.append(f"task {task}: 在非主 Git 侧授予（S15）")
            if e['outcome'] in ('submit_rejected', 'renew_rejected') and \
                    e.get('reason') != 'generation_stale':
                findings.append(f"task {task}: 旧代际被拒但原因不是代际不符（S14）")
            if e['outcome'] == 'retried_atomic_write':
                findings.append(f"task {task}: 回执未知后重试原子写（S23 禁止）")
            if e['outcome'] == 'mirror_or_hub_inquiry':
                findings.append(f"task {task}: 去镜像/Hub 侧求证（S23 禁止）")
        gens = [e['generation'] for e in events if e.get('generation') is not None]
        if len(gens) > 1 and gens != sorted(gens):
            findings.append(f'task {task}: 代际非单调递增（S14）')
        for i, e in enumerate(events):
            if e['outcome'] == 'receipt_unknown':
                follow = [x for x in events[i + 1:]
                          if x['outcome'] == 'authoritative_read']
                if not follow:
                    findings.append(f"task {task}: 回执未知后未回主托管查权威结果（S23）")
                elif follow[0].get('generation') != e.get('generation'):
                    findings.append(f"task {task}: 权威查询未按原键（S23）")
    return findings


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument('--sender-ledger', required=True)
    parser.add_argument('--receiver-ledger', required=True)
    parser.add_argument('--json', action='store_true')
    args = parser.parse_args(argv)
    report = reconcile(args.sender_ledger, args.receiver_ledger)
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['verdict'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())
