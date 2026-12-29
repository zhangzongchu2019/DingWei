#!/usr/bin/env python3
"""判据：一份备份三件套到底好不好（DW05-CT-004-S02／S06）。

    不用 shell 判数：`[` 比不动大数，前导零在 `[` 与 `$(( ))` 里是两个值，
    命令替换会把 stderr 并进数里。

    本件的三条铁律：
      · **所有计数走 Python 的整数**：`int()` 失败就抛，子进程失败就抛，
        **不存在「失败被读成一个值」这条路**；
      · **不经 shell、不经命令替换**：库用 `sqlite3` 模块只读打开，摘要用 `hashlib` 自己算；
      · **任何未捕获异常一律非零退出并点名哪一步**，绝不把异常折成「这一条通过」。

    与备份脚本之间**只有三件套这一条界面**：脚本产出，本件判定，两边不共享任何判断代码。

用法：
  deploy/dw05/checks/check-backup-snapshot.py --snapshot F [--meta F] [--sha256 F]
                                              [--source DB] [--require-source-match]
  deploy/dw05/checks/check-backup-snapshot.py --self-test

退出码：
  0  这份快照过了全部判据（下面每条各印一行 OK）
  1  至少一条判据没过（各印一行 FAIL，点名哪一条）
  2  用法错（参数不认、该给的件没给）
  3  **校验器自己没跑成**（未捕获异常）—— 与「这份备份不好」分开报，绝不混成同一条"""

import argparse
import hashlib
import os
import pathlib
import re
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import traceback

CODE_S02 = "DW05-CT-004-S02"
CODE_S06 = "DW05-CT-004-S06"

SHA256_LINE_RE = re.compile(rb"^([0-9a-f]{64})  (.+)$")


class Verdicts:
    """收每一条判据的读数。OK 与 FAIL 都落在这里，最后一起印。"""

    def __init__(self):
        self.rows = []

    def ok(self, code, text):
        self.rows.append(("OK", code, text))

    def bad(self, code, text):
        self.rows.append(("FAIL", code, text))

    def fact(self, text):
        self.rows.append(("FACT", "", text))

    @property
    def failed(self):
        return any(kind == "FAIL" for kind, _, _ in self.rows)

    def emit(self, out=sys.stdout, err=sys.stderr):
        for kind, code, text in self.rows:
            if kind == "FAIL":
                print(f"FAIL {code} {text}", file=err)
            elif kind == "FACT":
                print(text, file=out)
            else:
                print(f"OK {code} {text}", file=out)


def ro_uri(path):
    """只读 URI。🔴 只读打开的用意不是礼貌，是**不许校验器自己动被判的件**。"""
    return "file:" + pathlib.Path(path).resolve().as_uri()[len("file://"):] + "?mode=ro"


def open_ro(path):
    conn = sqlite3.connect(ro_uri(path), uri=True)
    # 🔴 表名可能不是合法 UTF-8（SQLite 的标识符是字节串）。默认的 str 工厂会在
    #    取名字时抛 `Could not decode`，于是一份**完全正常**的库被判成坏备份
    #    （shell 那一版的同类假红：UTF-8 locale 下表名含非 UTF-8 字节 → 判「两路对不上」）。
    #    这里按字节取，显示时再 surrogateescape，判定与显示分开。
    conn.text_factory = bytes
    return conn


def show(raw):
    """把字节串的表名变成可读形式，不改变判定依据。"""
    if isinstance(raw, bytes):
        return raw.decode("utf-8", "surrogateescape")
    return str(raw)


def quote_ident(raw_name):
    """SQLite 标识符引用：双引号内把 `"` 加倍。名字按字节串拼，不经任何 shell。"""
    if isinstance(raw_name, bytes):
        name = raw_name.decode("utf-8", "surrogateescape")
    else:
        name = raw_name
    return '"' + name.replace('"', '""') + '"'


def business_tables(conn):
    """业务表（排除 sqlite_ 系统表）。

    🔴 排除**在 Python 里做**，不写 `NOT LIKE 'sqlite_%'`（`_` 是通配符，会滤掉合法的
       `sqliteXdemo`），也不写 `NOT GLOB 'sqlite_*'`（要再推一遍大小写）。
       `name.lower().startswith("sqlite_")` 一句话，没有通配符语义可踩。
    """
    cur = conn.execute("SELECT name FROM sqlite_master WHERE type='table'")
    names = []
    for (raw,) in cur.fetchall():
        low = show(raw).lower()
        if low.startswith("sqlite_"):
            continue
        names.append(raw)
    names.sort(key=lambda b: show(b))
    return names


class NoReading(Exception):
    """这张表的行数**取不到**（不是 0，也不是失败）—— 照实记，不伪造。"""


def table_rows(conn, raw_name):
    """一张表的行数。🔴 `int()` 自己判：取回来不是整数就抛，不折成 0。"""
    try:
        ident = quote_ident(raw_name)
    except Exception as exc:  # pragma: no cover - 走不到：quote_ident 不会抛
        raise NoReading(str(exc)) from exc
    try:
        cur = conn.execute(f"SELECT count(*) FROM {ident}")
    except UnicodeEncodeError as exc:
        raise NoReading(
            "表名不是合法 UTF-8，Python 的 sqlite3 模块送不进这样的标识符："
            f"{raw_name!r}（{exc}）") from exc
    row = cur.fetchone()
    if row is None:
        raise RuntimeError(f"数 {show(raw_name)} 的行数时一行读数都没回来")
    return int(row[0])


def sha256_of(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def parse_meta(path):
    """meta 是 `key=value` 行。重复键取最后一次（与 systemd 取生效值同一条口径）。"""
    out = {}
    with open(path, "rb") as fh:
        for line in fh.read().split(b"\n"):
            if not line.strip() or line.lstrip().startswith(b"#"):
                continue
            key, sep, val = line.partition(b"=")
            if not sep:
                continue
            out[key.strip().decode("utf-8", "surrogateescape")] = val.strip().decode(
                "utf-8", "surrogateescape"
            )
    return out


# ---------------------------------------------------------------- 判据本体
def judge(snapshot, meta_path, sha_path, source, require_source_match, v):
    snap = pathlib.Path(snapshot)

    # ---- ① 三件套齐备且非空
    missing = []
    for label, p in (("快照件", snap), (".sha256 件", pathlib.Path(sha_path)),
                     ("meta 件", pathlib.Path(meta_path))):
        if not p.is_file():
            missing.append(f"{label} 不在（{p}）")
        elif p.stat().st_size == 0:  # KNIFE:triple-size
            missing.append(f"{label} 是 0 字节（{p}）")
    if missing:  # KNIFE:triple
        v.bad(CODE_S02, "三件套没齐：" + "；".join(missing)
              + " —— 读到一份 hub-*.db 不等于那次备份成功了（SIGKILL／掉电会留 1～5 件半成品）")
        return
    v.ok(CODE_S02, f"三件套齐备且都非空：{snap.name}／{pathlib.Path(sha_path).name}／{pathlib.Path(meta_path).name}")

    try:
        sha_raw = pathlib.Path(sha_path).read_bytes()
    except OSError as exc:
        v.bad(CODE_S02, f".sha256 件读不出来：{sha_path} —— {type(exc).__name__}: {exc}")
        return
    sha_lines = [ln for ln in sha_raw.split(b"\n") if ln.strip()]
    recorded = None
    if len(sha_lines) != 1:  # KNIFE:sha-shape
        v.bad(CODE_S02, f".sha256 件不是恰好一行（非空行 {len(sha_lines)} 行）：原文 "
                        f"{show(sha_raw)!r} —— 多行里可能混着别的件，拿它去比对是在比一个说不清是谁的摘要")
    else:
        m = SHA256_LINE_RE.match(sha_lines[0])
        if m is None:  # KNIFE:sha-shape
            v.bad(CODE_S02, f".sha256 件那一行不是「64 位小写十六进制＋两个空格＋件名」：原文 "
                            f"{show(sha_lines[0])!r}")
        elif show(m.group(2)) != snap.name:  # KNIFE:sha-name
            v.bad(CODE_S02, f".sha256 件里记的件名是 {show(m.group(2))!r}，不是本次的 {snap.name!r} —— "
                            f"件里记 basename 正是为了换目录也能比对，记错了名字就比对不到这一份")
        else:
            recorded = m.group(1).decode()
            v.ok(CODE_S02, f".sha256 件形状对：恰好一行，记的是 {snap.name}")

    # ---- ③ 摘要对得上（Python 自己重算，不跑 sha256sum）
    actual = sha256_of(snap)
    v.fact(f"snapshot_sha256_recomputed={actual}")
    if recorded is None:
        v.bad(CODE_S02, "摘要**没法比对**（注意：不是「比对不上」）：上一条说的 .sha256 件形状就不对，"
                        "拿不出一个确定的记录值 —— 没有读数就不写读数")
    elif recorded != actual:  # KNIFE:digest
        v.bad(CODE_S02, f"摘要**对不上**：件里记 {recorded}，Python 重算是 {actual} —— "
                        f"异地副本拿这份 .sha256 去比对会把一份不一致的备份读成一致")
    else:
        v.ok(CODE_S02, "摘要对得上（件里记的 ＝ 重算的 64 位 sha256）")

    # ---- ④ meta 里的事实与落地件对得上
    try:
        meta = parse_meta(meta_path)
    except OSError as exc:
        v.bad(CODE_S02, f"meta 件读不出来：{meta_path} —— {type(exc).__name__}: {exc}")
        return
    v.fact("meta_keys=" + ",".join(sorted(meta)))
    meta_bad = []
    if meta.get("snapshot_file") != snap.name:
        meta_bad.append(f"snapshot_file={meta.get('snapshot_file')!r}，实际件名 {snap.name!r}")
    if meta.get("sha256_file") != pathlib.Path(sha_path).name:
        meta_bad.append(f"sha256_file={meta.get('sha256_file')!r}，实际 {pathlib.Path(sha_path).name!r}")
    real_bytes = snap.stat().st_size
    try:
        meta_bytes = int(meta.get("snapshot_bytes", "").strip())
    except (TypeError, ValueError):
        meta_bad.append(f"snapshot_bytes={meta.get('snapshot_bytes')!r} 不是一个整数")
    else:
        if meta_bytes != real_bytes:
            meta_bad.append(f"snapshot_bytes={meta_bytes}，实际 {real_bytes} 字节")
    stamp = meta.get("backup_utc", "")
    if not stamp or stamp not in snap.name:
        meta_bad.append(f"backup_utc={stamp!r} 与件名 {snap.name!r} 对不上")
    if meta_bad:  # KNIFE:meta
        v.bad(CODE_S02, "meta 记的事实与落地件**对不上**：" + "；".join(meta_bad)
              + " —— 恢复那天按 meta 找件、按 meta 对账，对不上就会对到错的那一份上")
    else:
        v.ok(CODE_S02, f"meta 记的事实与落地件对得上（件名、.sha256 件名、{real_bytes} 字节、时间戳 {stamp}）")

    for banned in ("snapshot_tables", "snapshot_rows_total", "elapsed_seconds"):
        if banned in meta:  # KNIFE:meta-no-conclusions
            v.bad(CODE_S02, f"meta 里出现了 {banned}= —— 备份脚本不该再往 meta 里写由它自己算出来的结论"
                            f"（脚本自己算的数可以在 rc=0 时写成 0 表、0 行、0 秒）")
            break

    try:
        conn = open_ro(str(snap))
    except sqlite3.Error as exc:
        v.bad(CODE_S06, f"快照**打不开**：SQLite 自己就拒绝了它 —— {type(exc).__name__}: {exc}")
        return
    try:
        try:
            integ = [show(r[0]) for r in conn.execute("PRAGMA integrity_check").fetchall()]
        except sqlite3.DatabaseError as exc:
            integ = [f"<SQLite 抛了 {type(exc).__name__}: {exc}>"]
        v.fact("snapshot_integrity_check=" + "|".join(integ))
        if integ != ["ok"]:  # KNIFE:integrity
            v.bad(CODE_S06, "快照 PRAGMA integrity_check 不是 ok：" + "|".join(integ))
        else:
            v.ok(CODE_S06, "快照 integrity_check=ok（必要条件，不是充分条件：丢了全部数据的库在格式上也合法，"
                           "所以下面还要数表、数行）")

        # ---- ⑥ 至少一张业务表（旧 rc=6 那一档搬到这里，因为它要数表）
        try:
            tables = business_tables(conn)
        except sqlite3.DatabaseError as exc:
            v.bad(CODE_S02, f"数快照里的表那一步 **SQLite 拒绝了这份库**（注意：这是备份坏了，"
                            f"不是校验器没跑成）—— {type(exc).__name__}: {exc}")
            return
        v.fact("snapshot_tables=" + str(len(tables)))
        v.fact("snapshot_table_names=" + ",".join(show(t) for t in tables))
        if len(tables) < 1:  # KNIFE:zero-table
            v.bad(CODE_S02, "快照里**一张业务表都没有**：这正是新机首建库那一刻的形状 —— "
                            "台账上会多一条「备了个零表库」的记录。要在首建窗口里豁免这一档，"
                            "由调用方显式容忍本判据的红，本件不替它悄悄放行")
        else:
            v.ok(CODE_S02, f"快照里有 {len(tables)} 张业务表（排除 sqlite_ 系统表；排除在 Python 里做，"
                           f"不经 LIKE／GLOB 的通配符语义）")

        # ---- ⑦ 逐表行数：每一张都要数得出来，计数是 Python 的 int
        rows = {}
        no_reading = {}
        for raw in tables:
            try:
                rows[show(raw)] = table_rows(conn, raw)
            except NoReading as exc:
                no_reading[show(raw)] = str(exc)
            except sqlite3.DatabaseError as exc:
                v.bad(CODE_S02, f"数 {show(raw)} 的行数时 **SQLite 拒绝了这份库**（注意：这是备份坏了，"
                                f"不是校验器没跑成）—— {type(exc).__name__}: {exc}")
                return
        total = sum(rows.values())
        for name in sorted(rows):
            v.fact(f"snapshot_rows[{name}]={rows[name]}")
        for name in sorted(no_reading):
            v.fact(f"snapshot_rows[{name}]=没有读数（{no_reading[name]}）")
        v.fact(f"snapshot_rows_total={total}"
               + (f"（不含 {len(no_reading)} 张没有读数的表）" if no_reading else ""))
        if no_reading:
            v.ok(CODE_S02, f"逐表行数：{len(rows)} 张数得出来（合计 {total} 行）、"
                           f"{len(no_reading)} 张**没有读数**并已逐张点名原因 —— "
                           f"没有读数就写没有读数，既不判红（那是假红：这种表名完全合法），"
                           f"也不悄悄跳过（那是把「没数」读成「数过了」）")
        else:
            v.ok(CODE_S02, f"逐表行数全数得出来（{len(rows)} 张表、合计 {total} 行）—— "
                           f"计数走 Python 的整数，数不出来会抛异常并以 rc=3 报「校验器自己没跑成」，"
                           f"不会折成 0")
    finally:
        conn.close()

    # ---- ⑧ 与源库对比（opt-in）
    if source is None:
        return
    sconn = open_ro(source)
    try:
        s_tables = business_tables(sconn)
        s_rows = {}
        for raw in s_tables:
            try:
                s_rows[show(raw)] = table_rows(sconn, raw)
            except NoReading:
                pass
    finally:
        sconn.close()
    v.fact("source_tables=" + str(len(s_tables)))
    for name in sorted(s_rows):
        v.fact(f"source_rows[{name}]={s_rows[name]}")
    same = s_rows == rows
    v.fact("source_vs_snapshot=" + ("SAME" if same else "DIFF"))
    if require_source_match:
        if not same:  # KNIFE:source-match
            v.bad(CODE_S02, f"快照与源库**对不上**（调用方要求一致）：源库 {s_rows}、快照 {rows} —— "
                            f"在线备份接口本该产出一致快照")
        else:
            v.ok(CODE_S02, "快照与源库逐表行数一致（调用方声明期间无写入）")
    else:
        v.ok(CODE_S02, "快照与源库的读数已并排记下（source_vs_snapshot="
                       + ("SAME" if same else "DIFF")
                       + "）；本件**不**据此判好坏 —— 它不知道备份期间有没有人写库，"
                         "要断言一致请显式给 --require-source-match")


# ---------------------------------------------------------------- 自测
def _fixture(dirpath, tables=("t",), rows=1, journal_wal=True):
    """造一份三件套。返回 (snapshot, sha256, meta)。"""
    d = pathlib.Path(dirpath)
    d.mkdir(parents=True, exist_ok=True)
    src = d / "hub.db"
    conn = sqlite3.connect(str(src))
    if journal_wal:
        conn.execute("PRAGMA journal_mode=WAL")
    for t in tables:
        conn.execute(f'CREATE TABLE {quote_ident(t)}(x)')
        for i in range(rows):
            conn.execute(f'INSERT INTO {quote_ident(t)} VALUES(?)', (i,))
    conn.commit()
    conn.close()
    stamp = "20261227T000000Z"
    snap = d / f"hub-{stamp}.db"
    conn = sqlite3.connect(str(src))
    conn.execute("VACUUM INTO ?", (str(snap),))
    conn.close()
    digest = sha256_of(snap)
    (d / f"hub-{stamp}.db.sha256").write_text(f"{digest}  {snap.name}\n")
    (d / f"hub-{stamp}.meta").write_text(
        f"backup_utc={stamp}\nsource_db={src}\nsource_bytes={src.stat().st_size}\n"
        f"snapshot={snap}\nsnapshot_file={snap.name}\nsnapshot_bytes={snap.stat().st_size}\n"
        f"sha256_file={snap.name}.sha256\nmethod=sqlite3 .backup (online backup API)\n"
    )
    return str(snap), str(d / f"hub-{stamp}.db.sha256"), str(d / f"hub-{stamp}.meta"), str(src)


def knife_passes(a, b, c):
    ok = True
    if not a: ok = False  # ASSERT:A
    if not b: ok = False  # ASSERT:B
    if not c: ok = False  # ASSERT:C
    return ok


def _run(script, args):
    p = subprocess.run([sys.executable, "-I", script] + args,
                       capture_output=True, text=True, errors="backslashreplace")
    return p.returncode, p.stdout + p.stderr


def _mutant(dst, knife):
    """把带 `# KNIFE:<name>` 标记的那几行**整行删掉**，别处一字不动。

    🔴 这就是「专属刀」：它摘掉的是**哪一条判据**写在标记里，一看便知，
       不是「改了点什么然后红了」。
    """
    src = pathlib.Path(__file__).read_text(encoding="utf-8")
    keep, removed = [], 0
    for line in src.split("\n"):
        if line.rstrip().endswith(f"# KNIFE:{knife}"):
            removed += 1
            # 被摘的是 `if ...:` 那一行，删掉会让下面的块悬空 —— 换成一个永不成立的条件，
            # 这样「这一条判据不再报红」而脚本仍跑得起来（删到语法错＝刀空转）。
            indent = line[: len(line) - len(line.lstrip())]
            keep.append(f"{indent}if False:  # 这一条判据已被变异摘掉")
            continue
        keep.append(line)
    pathlib.Path(dst).write_text("\n".join(keep), encoding="utf-8")
    return removed


def _cut_assert(dst, tag):
    """把 `# ASSERT:<tag>` 那一行**整行删掉**（别处一字不动），落到 dst。回删掉的行数。"""
    src = pathlib.Path(__file__).read_text(encoding="utf-8")
    keep, removed = [], 0
    for line in src.split("\n"):
        if line.rstrip().endswith(f"# ASSERT:{tag}"):
            removed += 1
            continue
        keep.append(line)
    pathlib.Path(dst).write_text("\n".join(keep), encoding="utf-8")
    return removed


# 刀表：名字 → (摘哪条判据, 造什么夹具, 期望的判词正则, 摘掉之后期望副本怎么表现)
#   green      副本在同一个夹具上整条转绿（rc=0 且一条 FAIL 都没有）
#   no-verdict 副本不再印那句判词，但**仍然跑得动**（rc≠3，即没把校验器摘崩）——
#              有几条判据摘掉之后，后面那几步会在同一份坏件上另报一条红，
#              所以它到不了「整条绿」；这一列把那件事明写出来，不拿「反正红了」蒙混过去。
def _knives():
    return [
        ("triple-missing-meta", "triple", "no_meta", r"^FAIL DW05-CT-004-S02 三件套没齐", "no-verdict"),
        ("triple-zero-byte-meta", "triple-size", "empty_meta", r"^FAIL DW05-CT-004-S02 三件套没齐", "no-verdict"),
        ("sha256-two-lines", "sha-shape", "sha_two_lines", r"^FAIL DW05-CT-004-S02 \.sha256 件不是恰好一行", "no-verdict"),
        ("sha256-wrong-name", "sha-name", "sha_wrong_name", r"^FAIL DW05-CT-004-S02 \.sha256 件里记的件名是", "no-verdict"),
        ("digest-mismatch", "digest", "digest_mismatch", r"^FAIL DW05-CT-004-S02 摘要\*\*对不上\*\*", "green"),
        ("meta-bytes-wrong", "meta", "meta_bytes_wrong", r"^FAIL DW05-CT-004-S02 meta 记的事实与落地件\*\*对不上\*\*", "green"),
        ("meta-has-conclusions", "meta-no-conclusions", "meta_conclusions", r"^FAIL DW05-CT-004-S02 meta 里出现了 snapshot_tables=", "green"),
        ("snapshot-corrupt", "integrity", "corrupt", r"^FAIL DW05-CT-004-S06 快照 PRAGMA integrity_check 不是 ok", "no-verdict"),
        ("zero-table-snapshot", "zero-table", "zero_table", r"^FAIL DW05-CT-004-S02 快照里\*\*一张业务表都没有\*\*", "green"),
        ("source-mismatch", "source-match", "source_mismatch", r"^FAIL DW05-CT-004-S02 快照与源库\*\*对不上\*\*", "green"),
    ]


def _build(kind, base):
    """按名字造夹具，回 (argv, 说明)。每个夹具只触发它那一条判据。"""
    d = pathlib.Path(base) / kind
    snap, sha, meta, src = _fixture(d / "good")
    if kind == "no_meta":
        os.remove(meta)
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta], "meta 件被删掉"
    if kind == "empty_meta":
        open(meta, "wb").close()
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta], "meta 件是 0 字节"
    if kind == "sha_two_lines":
        with open(sha, "a") as fh:
            fh.write(f"{'0' * 64}  hub-另一件.db\n")
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta], ".sha256 件多出一行别的件"
    if kind == "sha_wrong_name":
        digest = sha256_of(snap)
        pathlib.Path(sha).write_text(f"{digest}  hub-别人家的.db\n")
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta], ".sha256 件里记成了别的件名"
    if kind == "digest_mismatch":
        pathlib.Path(sha).write_text(f"{'0' * 64}  {pathlib.Path(snap).name}\n")
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta], "摘要是 64 位十六进制但值不对"
    if kind == "meta_bytes_wrong":
        body = pathlib.Path(meta).read_text()
        pathlib.Path(meta).write_text(re.sub(r"snapshot_bytes=\d+", "snapshot_bytes=1", body))
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta], "meta 里的尺寸与落地件对不上"
    if kind == "meta_conclusions":
        with open(meta, "a") as fh:
            fh.write("snapshot_tables=1\n")
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta], "meta 里混进了算出来的结论"
    if kind == "corrupt":
        with open(snap, "r+b") as fh:
            fh.seek(4096)
            fh.write(b"\x00" * 512)
        digest = sha256_of(snap)
        pathlib.Path(sha).write_text(f"{digest}  {pathlib.Path(snap).name}\n")
        body = pathlib.Path(meta).read_text()
        pathlib.Path(meta).write_text(
            re.sub(r"snapshot_bytes=\d+", f"snapshot_bytes={pathlib.Path(snap).stat().st_size}", body))
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta], "快照里有一页被写坏（摘要与尺寸都已跟着重算，所以只有 integrity_check 这一条该红）"
    if kind == "zero_table":
        snap2, sha2, meta2, _ = _fixture(d / "zero", tables=())
        return ["--snapshot", snap2, "--sha256", sha2, "--meta", meta2], "快照里一张业务表都没有"
    if kind == "source_mismatch":
        conn = sqlite3.connect(src)
        conn.execute("INSERT INTO t VALUES(99)")
        conn.commit()
        conn.close()
        return ["--snapshot", snap, "--sha256", sha, "--meta", meta,
                "--source", src, "--require-source-match"], "备份之后源库又被写了一行，而调用方声明期间无写入"
    raise RuntimeError(f"不认识的夹具：{kind}")


def _positives(base):
    """判什么见断言。"""
    out = []
    d = pathlib.Path(base) / "pos"
    odd = ["p|q", "nl\nname", "a-b", "a.b", "hex_612D62", "sqliteXdemo"]
    snap, sha, meta, src = _fixture(d / "odd", tables=odd, rows=2)
    out.append(("odd-table-names", ["--snapshot", snap, "--sha256", sha, "--meta", meta],
                "表名带 |／换行／-／.／hex_ 前缀／sqlite 前缀，六张都必须数得出来且分得开"))
    dn = d / "nonutf8"
    dn.mkdir(parents=True, exist_ok=True)
    src2 = dn / "hub.db"
    bad_name = b"bad\xff\xfename"
    stamp = "20261227T000000Z"
    snap2 = dn / f"hub-{stamp}.db"
    sql = (b'CREATE TABLE "' + bad_name + b'"(x); INSERT INTO "' + bad_name + b'" VALUES(1);'
           + b" VACUUM INTO '" + str(snap2).encode() + b"';")
    proc = subprocess.run([b"sqlite3", str(src2).encode(), sql], capture_output=True)
    if proc.returncode != 0:
        raise RuntimeError("造非 UTF-8 表名那份夹具没成：sqlite3 rc=%d %r"
                           % (proc.returncode, proc.stderr[:200]))
    digest = sha256_of(snap2)
    (dn / f"hub-{stamp}.db.sha256").write_text(f"{digest}  {snap2.name}\n")
    (dn / f"hub-{stamp}.meta").write_text(
        f"backup_utc={stamp}\nsource_db={src2}\nsnapshot={snap2}\nsnapshot_file={snap2.name}\n"
        f"snapshot_bytes={snap2.stat().st_size}\nsha256_file={snap2.name}.sha256\n")
    out.append(("non-utf8-table-name",
                ["--snapshot", str(snap2), "--sha256", str(dn / f"hub-{stamp}.db.sha256"),
                 "--meta", str(dn / f"hub-{stamp}.meta")],
                "表名里有非 UTF-8 字节（合法的 SQLite 标识符）—— 必须绿，不许判成坏备份"))
    # 源库比对但**不**要求一致：读数并排记下，不判好坏
    snap3, sha3, meta3, src3 = _fixture(d / "ddl")
    conn = sqlite3.connect(src3)
    conn.execute("CREATE TABLE added_mid(z)")
    conn.commit()
    conn.close()
    out.append(("concurrent-ddl-not-judged",
                ["--snapshot", snap3, "--sha256", sha3, "--meta", meta3, "--source", src3],
                "备份之后源库又建了一张表，而调用方没有声明期间无写入 —— 必须绿，并把两边读数并排记下"))
    return out


def self_test():
    me = str(pathlib.Path(__file__).resolve())
    fails = 0
    oks = 0
    base = tempfile.mkdtemp(prefix="dw05snapst.")
    try:
        # ---------- 正例 ----------
        print("== 正例：这些输入必须绿 ==")
        for name, argv, why in _positives(base):
            rc, out = _run(me, argv)
            if rc == 0 and "FAIL " not in out:
                print(f"SELFTEST_OK positive={name}（{why}；rc={rc}）")
                oks += 1
            else:
                print(f"SELFTEST_FAIL positive={name} 期望绿（{why}），实际 rc={rc}："
                      f"{' | '.join(l for l in out.splitlines() if l.startswith('FAIL'))[:400]}",
                      file=sys.stderr)
                fails += 1

        # ---------- 刀 ----------
        # 每把刀三条断言，缺一不可：
        #   A 原件在这个夹具上必须红，且判词就是它自己那一句；
        #   B 把那一条判据整行摘掉的副本，在**同一个夹具**上必须绿（＝那条判据是承重的）；
        #   C 空刀（什么都不摘的副本）在同一个夹具上必须照样红（＝这把刀认的不是「副本跑不动」）。
        print("== 刀：每把各摘一条判据，带对照组 ==")
        noop = str(pathlib.Path(base) / "noop.py")
        shutil.copyfile(me, noop)
        recorded = {}
        for name, knife, kind, want, mutant_expect in _knives():
            argv, why = _build(kind, base)
            mut = str(pathlib.Path(base) / f"mut-{name}.py")
            removed = _mutant(mut, knife)
            rc_p, out_p = _run(me, argv)
            rc_m, out_m = _run(mut, argv)
            rc_n, out_n = _run(noop, argv)
            a = rc_p != 0 and re.search(want, out_p, re.M) is not None
            if mutant_expect == "green":
                b = rc_m == 0 and "FAIL " not in out_m
            else:
                # 摘掉之后那句判词必须消失，而且副本**仍然跑得动**（rc≠3）——
                # 摘到语法错／摘崩了也会「判词消失」，那是刀空转，不算数。
                b = re.search(want, out_m, re.M) is None and rc_m != 3 and out_m.strip() != ""
            c = rc_n != 0 and re.search(want, out_n, re.M) is not None
            recorded[name] = (a, b, c)
            if removed >= 1 and knife_passes(a, b, c):
                print(next(l for l in out_p.splitlines() if re.search(want, l)))
                print(f"SELFTEST_OK knife={name} red_on={re.search('DW05-CT-[0-9]+-S[0-9]+', want).group(0)} effect=load-bearing（摘掉 # KNIFE:{knife} 那 {removed} 行；"
                      f"夹具＝{why}；原件 rc={rc_p} 并红在它自己那句判词、摘掉之后 rc={rc_m} "
                      f"{'整条转绿' if mutant_expect == 'green' else '不再印那句判词且仍跑得动'}、"
                      f"空刀副本 rc={rc_n} 照样红）")
                oks += 1
            else:
                print(f"SELFTEST_FAIL knife={name} 摘到 {removed} 行、A（原件红在该判词）={a}、"
                      f"B（摘掉之后 {mutant_expect}）={b}、C（空刀照样红）={c}；夹具＝{why}", file=sys.stderr)
                for tag, rc_x, out_x in (("原件", rc_p, out_p), ("摘掉后", rc_m, out_m), ("空刀", rc_n, out_n)):
                    print(f"  {tag} rc={rc_x}: "
                          f"{' | '.join(l for l in out_x.splitlines() if l.startswith('FAIL'))[:300]}",
                          file=sys.stderr)
                fails += 1

        # ---------- 元测一：空刀元测 ----------
        # 一把什么都没摘的刀，**任何一把刀的断言都不许认它为通过**。
        # 上面每把刀的 C 已经逐条钉了这件事；这里再把它作为一条独立读数报出来，
        # 免得日后有人把 C 从断言里拿掉而没人发现。
        print("== 元测一：空刀元测 ==")
        if all(c for (_, _, c) in recorded.values()) and recorded:
            print(f"SELFTEST_OK meta=empty-knife-rejected（{len(recorded)} 把刀的 C 条断言全部成立："
                  f"什么都不摘的副本在每个夹具上照样红，所以没有一把刀会把空刀认成通过）")
            oks += 1
        else:
            bad = [n for n, (_, _, c) in recorded.items() if not c]
            print(f"SELFTEST_FAIL meta=empty-knife-rejected 这几把刀的空刀对照没立住：{bad}", file=sys.stderr)
            fails += 1

        print("== 元测二：删行元测 ==")
        meta2_bad = []
        for idx, tag in ((0, "A"), (1, "B"), (2, "C")):
            triple = ["1", "1", "1"]
            triple[idx] = "0"
            cut = str(pathlib.Path(base) / f"cut-{tag}.py")
            n_cut = _cut_assert(cut, tag)
            rc_keep, out_keep = _run(me, ["--eval-clauses", ",".join(triple)])
            rc_cut, out_cut = _run(cut, ["--eval-clauses", ",".join(triple)])
            keep_verdict = out_keep.strip().splitlines()[-1] if out_keep.strip() else ""
            cut_verdict = out_cut.strip().splitlines()[-1] if out_cut.strip() else ""
            if n_cut == 1 and keep_verdict == "clauses_verdict=FAIL" and cut_verdict == "clauses_verdict=PASS":
                print(f"SELFTEST_OK meta=assertion-line-load-bearing[{tag}]"
                      f"（把 `# ASSERT:{tag}` 那一行整行删掉：同一个读数 {','.join(triple)} 在原件上判 FAIL、"
                      f"在删掉之后判 PASS —— 这一行承重）")
                oks += 1
            else:
                meta2_bad.append(f"{tag}（删掉 {n_cut} 行、原件={keep_verdict or 'rc=' + str(rc_keep)}、"
                                 f"删后={cut_verdict or 'rc=' + str(rc_cut)}）")
        if meta2_bad:
            print(f"SELFTEST_FAIL meta=assertion-line-load-bearing 这几条断言整行删掉之后判定没翻面（＝恒真）："
                  f"{meta2_bad}", file=sys.stderr)
            fails += 1
    finally:
        shutil.rmtree(base, ignore_errors=True)
    print(f"SELFTEST_TOTAL ok={oks} fail={fails}")
    return 1 if fails else 0


def main(argv):
    ap = argparse.ArgumentParser(add_help=True)
    ap.add_argument("--snapshot")
    ap.add_argument("--meta")
    ap.add_argument("--sha256", dest="sha256_file")
    ap.add_argument("--source")
    ap.add_argument("--require-source-match", action="store_true")
    ap.add_argument("--self-test", action="store_true")
    # 只给删行元测用：把三条断言的读数喂进 knife_passes，把它的判定印出来。
    ap.add_argument("--eval-clauses")
    args = ap.parse_args(argv)
    if args.eval_clauses:
        vals = [x.strip() == "1" for x in args.eval_clauses.split(",")]
        if len(vals) != 3:
            print("FAIL 用法：--eval-clauses 要三个值，形如 1,0,1", file=sys.stderr)
            return 2
        print("clauses_verdict=" + ("PASS" if knife_passes(*vals) else "FAIL"))
        return 0
    if args.self_test:
        return self_test()
    if not args.snapshot:
        print("FAIL 用法：必须给 --snapshot（或 --self-test）", file=sys.stderr)
        return 2
    meta_path = args.meta or (args.snapshot.rsplit(".db", 1)[0] + ".meta")
    sha_path = args.sha256_file or (args.snapshot + ".sha256")
    v = Verdicts()
    judge(args.snapshot, meta_path, sha_path, args.source, args.require_source_match, v)
    v.emit()
    if v.failed:
        return 1
    print("ALL_OK check-backup-snapshot snapshot=" + args.snapshot)
    return 0


if __name__ == "__main__":
    # 🔴 表名可能带非 UTF-8 字节（合法的 SQLite 标识符）。打印它不许把本件打挂：
    #    用 backslashreplace 原样可读地印出来 —— 判定依据是字节串，显示是显示。
    for _stream in (sys.stdout, sys.stderr):
        try:
            _stream.reconfigure(errors="backslashreplace")
        except (AttributeError, ValueError):
            pass
    try:
        sys.exit(main(sys.argv[1:]))
    except SystemExit:
        raise
    except BaseException:
        # 🔴 **校验器自己没跑成**与「这份备份不好」分开报：混成同一条，
        #    一个 import 失败就会被读成「备份有问题」，而更坏的反面是被读成「判过了」。
        print("FAIL DW05-CT-004-S02 校验器自己没跑成（未捕获异常，注意：这**不是**「这份备份不好」）"
              "—— 原始 traceback 在下面，照它去修校验器，不要照它去处置备份", file=sys.stderr)
        traceback.print_exc()
        sys.exit(3)
