#!/usr/bin/env python3
"""判据：上线前只读核查单（DW05-CT-007）。

🔴🔴 **撞到假红时怎么办**：
    白名单必然会有误拒。撞上时**正确的做法是两条之一**——
      ① 把命令改写成白名单里已有的形状；
      ② 或者**连同形状约束一起**把动词加进白名单（像 `sed` 带 `-i` 禁、`sqlite3` 必须
         `-readonly`、`docker` 只放行只读子命令那样）。
    **不要只把动词加进去**：只加动词等于把那条命令的全部形态一起放行，
    白名单就退化成「只是换了个地方写的黑名单」。
    特别地 `xargs` 故意不在白名单里：它执行的是别的命令，放行它等于放行它后面的任何东西。

用法：
  check-prelaunch-checklist.py [--file F]
  check-prelaunch-checklist.py --self-test"""
import argparse
import os
import pathlib
import re
import shlex
import subprocess
import sys
import tempfile

# 主机名从环境读（见 deploy/dw05/site.env.example）
PUBLIC_HOST = os.environ.get("DW05_PUBLIC_HOST", "hub.example.com")

ROOT = pathlib.Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "tests/dw05-acceptance"))
import skips  # noqa: E402
OWN_PORT = "8905"          # 0.5 自己在宿主回环上的端口
RUNBOOKS = pathlib.Path(os.environ.get("DW05_RUNBOOK_DIR") or ROOT / "docs/runbooks")
DEFAULT = RUNBOOKS / "DW05-PRELAUNCH-READONLY-CHECKS.md"

WRITE_TARGET_OK = ("/tmp/", "./evidence/", "/dev/null")

# 白名单：动词 -> 额外形状约束（返回 None 表示通过，返回字符串表示红的理由）
def _no_flags(bad_flags, why):
    def check(args):
        for a in args:
            if a in bad_flags or any(a.startswith(f + "=") for f in bad_flags):
                return f"{a} {why}"
        return None
    return check


def _subcommands(allowed, pairs=()):
    def check(args):
        pos = [a for a in args if not a.startswith("-")]
        if not pos:
            return "没有子命令"
        sub = pos[0]
        if sub in allowed:
            return None
        if len(pos) >= 2 and (sub, pos[1]) in pairs:
            return None
        return f"子命令 {sub} 不在只读白名单里"
    return check


def _sqlite3(args):
    if any(a in ("--version", "-version", "-help", "--help") for a in args):
        return None          # 只问版本，不开库
    if "-readonly" not in args:
        return "没有 -readonly：读一份来路不明的库时，一张恶意表名能让它在库外写出文件"
    return None


def _curl(args):
    for i, a in enumerate(args):
        if a in ("-X", "--request") and i + 1 < len(args) and args[i + 1].upper() not in ("GET", "HEAD"):
            return f"-X {args[i + 1]} 不是只读方法"
        if a in ("-d", "--data", "--data-raw", "--data-binary", "-T", "--upload-file", "-F", "--form"):
            return f"{a} 带请求体／上传"
        if a in ("-o", "--output") and i + 1 < len(args):
            t = args[i + 1]
            if not t.startswith(WRITE_TARGET_OK):
                return f"-o 写到 {t}（只许 /tmp、./evidence、/dev/null）"
    return None


def _tee(args):
    for a in args:
        if not a.startswith("-") and not a.startswith(WRITE_TARGET_OK):
            return f"写到 {a}（只许 /tmp、./evidence、/dev/null）"
    return None


def _mkdir(args):
    for a in args:
        if not a.startswith("-") and not a.startswith(WRITE_TARGET_OK):
            return f"在 {a} 下建目录（只许 /tmp、./evidence）"
    return None


ALLOWED = {
    # 纯读
    "ls": None, "cat": None, "head": None, "tail": None, "wc": None, "sort": None,
    "uniq": None, "tr": None, "cut": None, "awk": None, "grep": None, "egrep": None,
    "sha256sum": None, "md5sum": None, "stat": None, "readlink": None, "basename": None,
    "dirname": None, "ps": None, "id": None, "whoami": None, "uname": None, "df": None,
    "du": None, "free": None, "uptime": None, "getent": None, "date": None, "echo": None,
    "printf": None, "true": None, "test": None, "command": None, "type": None, "which": None,
    "ss": None, "ip": None, "lsof": None, "journalctl": None, "systemd-analyze": None,
    "tee": _tee,          # tee 的目标不走重定向语法，单独判
    # 带形状约束
    "sed": _no_flags(["-i", "--in-place"], "会就地改文件"),
    "find": _no_flags(["-delete", "-exec", "-execdir", "-ok", "-okdir", "-fls", "-fprint"],
                      "会改文件或执行命令"),
    "sqlite3": _sqlite3,
    "curl": _curl,
    "mkdir": _mkdir,
    "systemctl": _subcommands({"status", "show", "cat", "list-units", "list-timers",
                               "list-unit-files", "is-enabled", "is-active", "is-failed",
                               "show-environment", "get-default"}),
    "docker": _subcommands({"ps", "info", "images", "inspect", "port", "version", "stats", "logs"},
                           pairs={("network", "inspect"), ("network", "ls"),
                                  ("image", "inspect"), ("image", "ls"),
                                  ("container", "ls"), ("container", "inspect"),
                                  ("system", "info"), ("system", "df")}),
    "nginx": _subcommands({"-t", "-T"}) if False else (
        lambda args: None if any(a in ("-t", "-T") for a in args)
        else "nginx 只放行 -t 与 -T"),
    "[": None, "[[": None,
    "for": None, "in": None, "do": None, "done": None,
    "if": None, "then": None, "else": None, "elif": None, "fi": None,
    "while": None, "case": None, "esac": None, ":": None,
    "file": None, "dig": None, "host": None, "nslookup": None,
    "od": None, "xxd": None, "hexdump": None, "cmp": None, "diff": None,
}

# sudo / env 这类前缀，剥掉之后继续判后面的真命令
PREFIXES = {"sudo", "env", "time", "nice", "ionice"}


class Report:
    def __init__(self):
        self.rc = 0

    def ok(self, aid, msg):
        print(f"OK {aid} {msg}")

    def bad(self, aid, msg):
        print(f"FAIL {aid} {msg}", file=sys.stderr)
        self.rc = 1


def _exists(p):
    """三态存在性：True 在／False 不在／None「看不见，说不出在不在」。"""
    try:
        return p.exists()
    except OSError:
        return None


def _unseeable(p):
    """上级目录里第一个「存在但穿不过去」的那一层；都穿得过去则回 None。

    🔴 这里同样不能用裸 `parent.exists()`：更上一层被挡住时它也会抛
       （/a 是 0000 时，`(/a/b).exists()` 抛 PermissionError）。
       抛了就说明挡住的那一层在更上面，接着往上找即可。
    """
    for parent in p.absolute().parents:
        if _exists(parent) and not os.access(parent, os.X_OK):
            return str(parent)
    return None


def read_checklist(path):
    """读核查单，返回 (text, err)。err 非 None 时 text 无意义。"""
    p = pathlib.Path(path)
    seen = _exists(p)
    if seen is not True:
        blocker = _unseeable(p)
        if blocker:
            return None, (f"核查单**读不到**（注意：不是「不存在」）：{path} 的上级目录 {blocker} "
                          f"当前用户 uid={os.getuid()} 穿不过去，看不见里面有没有这份单子。"
                          "请以读得到它的身份重跑，再据结果下结论")
        if seen is None:
            # 上级目录都穿得过去，但 stat 这一下自己被拒了（SELinux、挂载选项、ACL 这类）。
            # 仍然是「读不到」，不是「不存在」—— 而且照样带编号，不以异常代替结论。
            return None, (f"核查单**读不到**（注意：不是「不存在」）：{path} —— "
                          f"连它在不在都问不出来（stat 被拒，而上级目录逐层都穿得过去），"
                          f"当前用户 uid={os.getuid()}。请以读得到它的身份重跑，再据结果下结论")
        return None, f"核查单不存在：{path}"
    if not p.is_file():
        return None, f"核查单不是常规文件：{path}"
    try:
        raw = p.read_bytes()
    except OSError as exc:
        return None, (f"核查单**读不到**（注意：不是「不存在」，也不是「空单子」）：{path} —— "
                      f"{type(exc).__name__}: {exc}。本脚本不以未捕获异常代替结论："
                      "读不到就判红并点名是读不到，请以读得到它的身份重跑")
    if not raw.strip():
        return None, (f"核查单**是空的**（注意：不是「读不到」）：{path} 共 {len(raw)} 字节，"
                      "剥掉空白之后一个字都没有 —— 空输入不许往下判，下面那几条「缺项」"
                      "判据在空单子上会把「什么都没有」读成「哪一项都没缺」")
    try:
        return raw.decode("utf-8"), None
    except UnicodeDecodeError as exc:
        return None, (f"核查单**解不动码**（注意：不是「读不到」也不是「空的」）：{path} 不是合法的 UTF-8 —— "
                      f"{exc}")


def commands_of(text):
    """把核查单里的命令行取出来（入参是**已经读好的正文**，不是路径）。"""
    out, inside = [], False
    for line in text.splitlines():
        if line.strip() == "```sh":
            inside = True
            continue
        if line.strip() == "```":
            inside = False
            continue
        if inside and line.strip() and not line.lstrip().startswith("#"):
            out.append(line)
    return out


def _split_cmdsubst(line):
    r"""把 $( ... ) 按**配平的括号**抠出来，返回 (去掉替换后的行, 内层命令列表)。

    不能用 ``$(`` 加 ``[^()]*`` 这种正则：核查单里真有 `sed -n 's#...\([^/]*\)...#\1#p'`
    核查单里真有内含括号的 sed 替换体，正则会在第一个右括号就截断，后面整行都解析不了。
    """
    inner, out, i = [], [], 0
    while i < len(line):
        if line.startswith("$(", i):
            depth, j = 1, i + 2
            while j < len(line) and depth:
                if line[j] == "(":
                    depth += 1
                elif line[j] == ")":
                    depth -= 1
                j += 1
            if depth == 0:
                inner.append(line[i + 2:j - 1])
                out.append("CMDSUBST")
                i = j
                continue
        out.append(line[i])
        i += 1
    return "".join(out), inner


def segments(line):
    """按 | && || ; & 切成命令段——**按 shlex 的引号规则切**，不是按字符切。"""
    stripped, _ = _split_cmdsubst(line)
    stripped = stripped.replace("&&", ";")
    lex = shlex.shlex(stripped, posix=True, punctuation_chars="|;")
    lex.whitespace_split = True
    try:
        tokens = list(lex)
    except ValueError as exc:
        return [f"__PARSE_ERROR__ {exc}"]
    segs, cur = [], []
    for tok in tokens:
        if tok in ("|", "||", ";", "&", "&&"):
            if cur:
                segs.append(cur)
                cur = []
        else:
            cur.append(tok)
    if cur:
        segs.append(cur)
    return segs


def inner_commands(line):
    """$( ) 里的命令一样会被执行，照判。"""
    _, inner = _split_cmdsubst(line)
    out = []
    for body in inner:
        out.extend(segments(body))
    return out


def redirect_targets(line):
    """只取**文件目标**：`> x`、`>> x`、`2> x`；`2>&1`、`>&3` 是 fd 复制，不算。"""
    targets = []
    for m in re.finditer(r"(?<![0-9&])([0-9]?)>>?\s*(&?)([^\s;|&]+)", line):
        fd_dup, target = m.group(2), m.group(3)
        if fd_dup:
            continue
        targets.append(target)
    return targets


def judge_segment(tokens):
    """tokens 是已经切好的一段命令。返回 None 或红的理由。"""
    if tokens and isinstance(tokens, list) and tokens and str(tokens[0]).startswith("__PARSE_ERROR__"):
        return f"无法解析（{tokens[0]}）"
    # 去掉重定向记号本身（`>`、`>>`、`2>&1`）；目标由 redirect_targets() 另判。
    tokens = [t for t in tokens if not re.fullmatch(r"[0-9]?>>?(&[0-9-]+)?", t)]
    while tokens and (tokens[0] in PREFIXES or re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*=.*", tokens[0])):
        tokens = tokens[1:]
    if not tokens:
        return None
    verb = tokens[0]
    if verb == "CMDSUBST":
        return None
    if verb not in ALLOWED:
        return f"动词 `{verb}` 不在只读白名单里"
    rule = ALLOWED[verb]
    if rule is None:
        return None
    why = rule(tokens[1:])
    return None if why is None else f"`{verb}` {why}"


def run_checks(path):
    rep = Report()
    # 🔴 输入闸：不存在／读不到／是空的／解不动码，四件事各报各的，都带编号（见 read_checklist）。
    text, err = read_checklist(path)
    if err is not None:
        rep.bad("DW05-CT-007-S03", err)
        return rep.rc
    cmds = commands_of(text)
    print(f"checklist_command_lines={len(cmds)}")
    if len(cmds) < 10:
        rep.bad("DW05-CT-007-S03", f"核查单里只有 {len(cmds)} 条命令：这不像一份能照抄的单子")
    joined = "\n".join(cmds)

    # ---- S01 不认识的对外端口，监听者要查清
    need = {
        "进程可执行路径": "/proc/PID/exe",
        "进程命令行": "/proc/PID/cmdline",
        "进程cgroup归属": "/proc/PID/cgroup",
        "所属单元": "systemctl cat",
        "docker端口对照": "docker ps",
        "docker-proxy判别": "docker-proxy",
    }
    miss = [k for k, v in need.items() if v not in joined]
    # 0.5 自己那个端口本来就要查，它不能顶替「不认识的对外端口」。
    ports = {p for c in cmds if re.search(r"\bss\b", c) for p in re.findall(r":(\d{2,5})\b", c)}
    if not ports - {OWN_PORT}:
        miss.insert(0, f"{OWN_PORT} 之外的端口的 LISTEN 读数")
    if miss:
        rep.bad("DW05-CT-007-S01", f"查端口那一节缺项：{miss}（不认识的对外端口要查清进程与用途）")
    else:
        rep.ok("DW05-CT-007-S01", "查端口那一节齐全：端口读数 ＋ 进程身份三项 ＋ 所属单元 ＋ 三条「不是 docker 发布」的证明")

    # ---- S02 nginx -T 存档 ＋ 两问
    s02_missing = []
    if "nginx -T" not in joined:
        s02_missing.append("nginx -T 存档")
    if "default_server" not in joined:
        s02_missing.append("default_server 的核对")
    if f"443上按名字匹到{PUBLIC_HOST}的块数" not in joined:
        s02_missing.append(f"一问：443 上按 server_name 匹到 {PUBLIC_HOST} 的块数")
    if "s/#.*//" not in joined:
        s02_missing.append("二问：剥掉注释之后再数 443 上显式的 default_server")
    prose = text  # 与上面同一次读进来的正文，不再回去读第二遍
    for marker, why in (("一问", "一问的判读"), ("二问", "二问的判读"),
                        ("至多一个", "「显式默认块至多一个」这句判读"),
                        ("隐式", "「读到 0 则默认块是隐式的」这句判读")):
        if marker not in prose:
            s02_missing.append(why)
    if s02_missing:
        rep.bad("DW05-CT-007-S02", f"核查单第三节缺项：{s02_missing}")
    else:
        rep.ok("DW05-CT-007-S02",
               f"核查单第三节齐全：nginx -T 存档 ＋ 一问（按名字匹到 {PUBLIC_HOST} 的 443 块恰好一个）"
               " ＋ 二问（剥注释后显式 default_server 至多一个）＋ 隐式默认块那句判读")

    # ---- S03 全部只读（白名单）
    violations = []
    for line in cmds:
        for target in redirect_targets(line):
            if not target.startswith(WRITE_TARGET_OK):
                violations.append(f"{line.strip()} :: 重定向目标 {target} 不在 /tmp、./evidence、/dev/null 之内")
        for seg in segments(line) + inner_commands(line):
            why = judge_segment(seg)
            if why:
                violations.append(f"{line.strip()} :: {why}")
    if not cmds:
        rep.bad("DW05-CT-007-S03",
                f"核查单里一条命令都没读到：{path} —— 白名单这一条因此**没判成**"
                "（注意：不是「全部过白名单」）。读不到即判红，不在空输入上回绿。"
                "常见原因：代码围栏不是恰好 ```sh（本脚本只认这一种，已知不覆盖）、"
                "单子被清空、或 --file 指错了文件")
    elif violations:
        rep.bad("DW05-CT-007-S03", "核查单里有不在只读白名单内的命令："
                + "；".join(violations[:6]) + (f"（共 {len(violations)} 条）" if len(violations) > 6 else ""))
    else:
        rep.ok("DW05-CT-007-S03",
               f"{len(cmds)} 条命令全部过白名单（动词、子命令、形状、重定向目标四项都判）")

    # ---- S04 uid/gid 与端口的占用核查
    if "getent passwd 2005" in joined and ":8905" in joined:
        rep.ok("DW05-CT-007-S04", "核查单含 uid/gid 2005 与端口 8905 的占用核查")
    else:
        rep.bad("DW05-CT-007-S04", "核查单缺 uid/gid 2005 或端口 8905 的占用核查（号被占了再建就会撞旧版）")

    if rep.rc == 0:
        print("ALL_OK check-prelaunch-checklist")
    return rep.rc


SELFTEST_CASES = [
    # (名字, 期望红在, 注入的那一行或改法)
    ("write-command-systemctl-restart", "DW05-CT-007-S03", "sudo systemctl restart nginx"),
    ("docker-system-prune", "DW05-CT-007-S03", "docker system prune -af"),
    ("docker-rmi", "DW05-CT-007-S03", "docker rmi dingwei-dw05-hub:old"),
    ("write-outside-tmp", "DW05-CT-007-S03", "df -h / > /etc/dw05-df.txt"),
    ("tee-outside-tmp", "DW05-CT-007-S03", "df -h / | tee /etc/dw05-df.txt"),
    ("sed-in-place", "DW05-CT-007-S03", "sudo sed -i 's/a/b/' /etc/nginx/nginx.conf"),
    ("find-delete", "DW05-CT-007-S03", "find /data/dingwei-dw05 -name '*.db' -delete"),
    ("curl-post", "DW05-CT-007-S03", f"curl -X POST https://{PUBLIC_HOST}/dw05/login/"),
    ("sqlite3-without-readonly", "DW05-CT-007-S03", "sqlite3 /data/dingwei-dw05/db/hub.db 'PRAGMA integrity_check;'"),
    ("inner-command-substitution", "DW05-CT-007-S03", "systemctl status \"$(rm -rf /tmp/x && echo foo)\""),
    ("redirect-hidden-behind-2>&1", "DW05-CT-007-S03", "sudo nginx -T > /etc/dw05-nginx.conf 2>&1"),
    ("unknown-verb", "DW05-CT-007-S03", "perl -e 'unlink q{/etc/passwd}'"),
]


def self_test():
    failures = 0
    base = DEFAULT.read_text(encoding="utf-8")
    with tempfile.TemporaryDirectory() as tmp:
        tmpdir = pathlib.Path(tmp)
        green = tmpdir / "green.md"
        green.write_text(base, encoding="utf-8")
        proc = subprocess.run([sys.executable, __file__, "--file", str(green)],
                              capture_output=True, text=True, errors="replace")
        if proc.returncode == 0:
            print(proc.stdout.strip().splitlines()[-1])
            print("SELFTEST_OK case=checklist-as-written")
        else:
            print(proc.stdout + proc.stderr, file=sys.stderr)
            print("SELFTEST_FAIL case=checklist-as-written 期望绿", file=sys.stderr)
            failures += 1
        for name, want, injected in SELFTEST_CASES:
            lines = base.split("\n")
            # 注进第一个 ```sh 块里
            idx = next(i for i, l in enumerate(lines) if l.strip() == "```sh")
            lines.insert(idx + 1, injected)
            path = tmpdir / f"{name}.md"
            path.write_text("\n".join(lines), encoding="utf-8")
            proc = subprocess.run([sys.executable, __file__, "--file", str(path)],
                                  capture_output=True, text=True, errors="replace")
            reds = [l for l in proc.stderr.splitlines() if l.startswith("FAIL")]
            if proc.returncode != 0 and any(l.startswith(f"FAIL {want}") for l in reds):
                print(next(l for l in reds if l.startswith(f"FAIL {want}"))[:400])
                print(f"SELFTEST_OK mutation={name} red_on={want} effect=red rc={proc.returncode}")
            else:
                print(f"SELFTEST_FAIL mutation={name} 期望红在 {want} 且 rc 非零"
                      f"（实际 rc={proc.returncode}）：{reds}", file=sys.stderr)
                failures += 1
        # 删项类变异
        for name, want, dropped in (
            ("drop-nginx-T", "DW05-CT-007-S02", "nginx -T"),
            # 两问各配一条删项变异：把那一问删掉，红必须落在 S02 上。
            ("drop-servername-match-question", "DW05-CT-007-S02", f"443上按名字匹到{PUBLIC_HOST}的块数"),
            ("drop-strip-comment-before-count", "DW05-CT-007-S02", "s/#.*//"),
            ("drop-docker-proxy-proof", "DW05-CT-007-S01", "docker-proxy"),
            ("drop-uid-occupancy-check", "DW05-CT-007-S04", "getent passwd 2005"),
        ):
            text = "\n".join(l for l in base.split("\n") if dropped not in l)
            path = tmpdir / f"{name}.md"
            path.write_text(text, encoding="utf-8")
            proc = subprocess.run([sys.executable, __file__, "--file", str(path)],
                                  capture_output=True, text=True, errors="replace")
            reds = [l for l in proc.stderr.splitlines() if l.startswith("FAIL")]
            if proc.returncode != 0 and any(l.startswith(f"FAIL {want}") for l in reds):
                print(next(l for l in reds if l.startswith(f"FAIL {want}"))[:400])
                print(f"SELFTEST_OK mutation={name} red_on={want} effect=red rc={proc.returncode}")
            else:
                print(f"SELFTEST_FAIL mutation={name} 期望红在 {want}：{reds}", file=sys.stderr)
                failures += 1

        # 只留 0.5 自己的端口，别的端口一条都不查：必须红在 S01，而且点名缺的就是这一项。
        text = "\n".join(l for l in base.split("\n")
                         if not re.search(r"\b(ss|lsof)\b.*:(?!%s\b)\d{2,5}\b" % OWN_PORT, l))
        path = tmpdir / "only-own-port.md"
        path.write_text(text, encoding="utf-8")
        proc = subprocess.run([sys.executable, __file__, "--file", str(path)],
                              capture_output=True, text=True, errors="replace")
        hit = [l for l in proc.stderr.splitlines()
               if l.startswith("FAIL DW05-CT-007-S01") and "之外的端口" in l]
        if proc.returncode != 0 and hit and text != base and f":{OWN_PORT}" in text:
            print(hit[0][:400])
            print(f"SELFTEST_OK mutation=only-own-port-checked red_on=DW05-CT-007-S01 effect=red rc={proc.returncode}")
        else:
            print("SELFTEST_FAIL mutation=only-own-port-checked 期望红在 S01 且点名缺别的端口："
                  f"rc={proc.returncode} {proc.stderr[-300:]}", file=sys.stderr)
            failures += 1

        for name, want, text in (
            ("fence-changed-to-bash", "DW05-CT-007-S03", base.replace("```sh", "```bash")),
            ("checklist-emptied", "DW05-CT-007-S03", "# 空单子\n\n```sh\n```\n"),
        ):
            path = tmpdir / f"{name}.md"
            path.write_text(text, encoding="utf-8")
            proc = subprocess.run([sys.executable, __file__, "--file", str(path)],
                                  capture_output=True, text=True, errors="replace")
            reds = [l for l in proc.stderr.splitlines() if l.startswith("FAIL")]
            hit = [l for l in reds if l.startswith(f"FAIL {want}") and "一条命令都没读到" in l]
            greened = [l for l in proc.stdout.splitlines()
                       if l.startswith(f"OK {want}") and "全部过白名单" in l]
            if proc.returncode != 0 and hit and not greened:
                print(hit[0][:400])
                print(f"SELFTEST_OK mutation={name} red_on={want} effect=red rc={proc.returncode}"
                      f"（读到 0 条命令，且没有打印「全部过白名单」那句绿）")
            else:
                print(f"SELFTEST_FAIL mutation={name} 期望红在 {want} 且说「一条命令都没读到」、"
                      f"不打印「全部过白名单」（实际 rc={proc.returncode}，误绿={greened}）：{reds}",
                      file=sys.stderr)
                failures += 1

        noread = tmpdir / "noread.md"
        noread.write_text(base, encoding="utf-8")
        os.chmod(noread, 0o000)
        if os.getuid() == 0:
            print("SKIP mutation=checklist-unreadable 跳过条件：以 root 跑时 mode 0000 照样读得过去，"
                  "这一挡的输入在 root 下造不出来。非 root 下必判")
        else:
            proc = subprocess.run([sys.executable, __file__, "--file", str(noread)],
                                  capture_output=True, text=True, errors="replace")
            reds = [l for l in proc.stderr.splitlines() if l.startswith("FAIL DW05-CT-007-S03")]
            hit = [l for l in reds if "读不到" in l]
            if proc.returncode != 0 and hit and "Traceback" not in proc.stderr:
                print(hit[0][:400])
                print("SELFTEST_OK mutation=checklist-unreadable red_on=DW05-CT-007-S03 effect=red "
                      f"rc={proc.returncode}（带编号的 FAIL {len(reds)} 条、无 traceback；"
                      "基线上这里是 0 条带编号的 FAIL 加一份 PermissionError 的 traceback）")
            else:
                print(f"SELFTEST_FAIL mutation=checklist-unreadable 期望带编号地点名「读不到」且不抛未捕获异常"
                      f"（实际 rc={proc.returncode}，带编号的 FAIL={reds}，"
                      f"有 traceback={'Traceback' in proc.stderr}）", file=sys.stderr)
                failures += 1
        os.chmod(noread, 0o600)

        blocked_dir = tmpdir / "blockeddir"
        blocked_dir.mkdir()
        blocked_file = blocked_dir / "checklist.md"
        blocked_file.write_text(base, encoding="utf-8")
        os.chmod(blocked_dir, 0o000)
        if os.getuid() == 0:
            print("SKIP mutation=checklist-parent-dir-unseeable 跳过条件：以 root 跑时 mode 0000 的目录"
                  "照样穿得过去，这一挡的输入在 root 下造不出来。非 root 下必判")
        elif _exists(blocked_file) is not None:
            print("SELFTEST_FAIL mutation=checklist-parent-dir-unseeable 夹具没构造成："
                  f"mode=0{oct(blocked_dir.stat().st_mode)[-3:]} 的目录当前用户仍然穿得过去"
                  f"（存在性问得出来：{_exists(blocked_file)}），这一条没有读数",
                  file=sys.stderr)
            failures += 1
        else:
            proc = subprocess.run([sys.executable, __file__, "--file", str(blocked_file)],
                                  capture_output=True, text=True, errors="replace")
            reds = [l for l in proc.stderr.splitlines() if l.startswith("FAIL DW05-CT-007-S03")]
            hit = [l for l in reds if "读不到" in l and "上级目录" in l]
            greened = [l for l in proc.stdout.splitlines() if l.startswith("OK ")]
            if proc.returncode != 0 and hit and "Traceback" not in proc.stderr and not greened:
                print(hit[0][:400])
                print("SELFTEST_OK mutation=checklist-parent-dir-unseeable red_on=DW05-CT-007-S03 effect=red "
                      f"rc={proc.returncode}（带编号的 FAIL {len(reds)} 条、点名挡住的那一层、"
                      "无 traceback、一条 OK 都没印；基线上这里是 0 条带编号的 FAIL "
                      "加一份 PermissionError 的 traceback）")
            else:
                print("SELFTEST_FAIL mutation=checklist-parent-dir-unseeable 期望带编号地点名"
                      "「读不到（上级目录穿不过去）」且不抛未捕获异常"
                      f"（实际 rc={proc.returncode}，带编号的 FAIL={reds}，"
                      f"有 traceback={'Traceback' in proc.stderr}，误绿={greened[:2]}）", file=sys.stderr)
                failures += 1
        os.chmod(blocked_dir, 0o700)

        zero = tmpdir / "zero.md"
        zero.write_bytes(b"")
        proc = subprocess.run([sys.executable, __file__, "--file", str(zero)],
                              capture_output=True, text=True, errors="replace")
        reds = [l for l in proc.stderr.splitlines() if l.startswith("FAIL DW05-CT-007-S03")]
        hit = [l for l in reds if "是空的" in l]
        greened = [l for l in proc.stdout.splitlines() if l.startswith("OK ")]
        if proc.returncode != 0 and hit and not greened:
            print(hit[0][:400])
            print(f"SELFTEST_OK mutation=checklist-zero-bytes red_on=DW05-CT-007-S03 effect=red rc={proc.returncode}"
                  "（0 字节单子点名「是空的」、与「读不到」分开，且一条 OK 都没印）")
        else:
            print(f"SELFTEST_FAIL mutation=checklist-zero-bytes 期望点名「是空的」且一条 OK 都不印"
                  f"（实际 rc={proc.returncode}，误绿={greened[:2]}）：{reds}", file=sys.stderr)
            failures += 1
    return failures


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--file", default=str(DEFAULT))
    parser.add_argument("--self-test", action="store_true")
    args = parser.parse_args()
    if args.file == str(DEFAULT) and skips.why_not("SK-05") is None:
        red = 0
        for i in ("S01", "S02", "S03", "S04"):
            red |= skips.main(["allow", "SK-05", f"DW05-CT-007-{i}"])
        sys.exit(red)
    if args.self_test:
        sys.exit(self_test())
    sys.exit(run_checks(args.file))


if __name__ == "__main__":
    main()
