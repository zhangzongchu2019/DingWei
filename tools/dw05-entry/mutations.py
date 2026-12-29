#!/usr/bin/env python3
"""0.5 Hub 入口六条接口要求的变异表 —— 每条一把**只红它**的刀。

用法（仓根执行，普通用户）：
    python3 tools/dw05-entry/mutations.py            跑全表
    python3 tools/dw05-entry/mutations.py M3         只跑某一条

它做的事：先取一遍基线（必须全绿），再对每条变异按**字节**改源码、跑
`go test ./internal/dw05hub/... ./cmd/dw05hub/...`、记下哪些用例转红，
然后按字节复原并核 sha256 与改前一致。

🔴 判「只红它」而不是「红了」：一把能把六条一起带红的刀证明不了任何单条判据
   （共用一把刀 == 那条判据没有自己的读数）。所以每条变异都记**完整的红点集合**，
   集合不等于那一条时照实记成「无专属变异」。

🔴 本脚本不写结论、不写「论证成立」，只打印读数。件里的数字一律从这里的输出抄。
"""

import hashlib
import os
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
ENTRY = "internal/dw05hub/entry.go"
MAIN = "cmd/dw05hub/main.go"
PKGS = ["./internal/dw05hub/...", "./cmd/dw05hub/..."]

# 每条变异：编号、针对的要求、文件、被替换的原文、替换成什么、期望**唯一**转红的用例。
MUTATIONS = [
    {
        "id": "M1",
        "req": "R1 入口包 ./cmd/dw05hub、产物名 dw05hub、package main",
        "file": MAIN,
        "old": "package main\n",
        "new": "package dw05hubmain\n",
        "expect": {"TestR1_EntryPackageIsExecutableMain"},
        "note": "改掉包名之后 cmd/dw05hub 变成一个库包，仍编得过；"
                "go build 产出的是 ar archive 而不是可执行件。",
    },
    {
        "id": "M2",
        "req": "R2 -version 不依赖任何外部依赖就能跑完退出",
        "file": ENTRY,
        "old": "\tif *showVersion {\n\t\tif _, err := fmt.Fprintln(stdout, VersionLine()); err != nil {\n",
        "new": ("\tif *showVersion {\n"
                "\t\tif err := deps.PrepareStateDir(LoadConfig(getenv).StateDir); err != nil {\n"
                "\t\t\tfmt.Fprintf(stderr, \"dw05hub: %v\\n\", err)\n"
                "\t\t\treturn 1\n"
                "\t\t}\n"
                "\t\tif _, err := fmt.Fprintln(stdout, VersionLine()); err != nil {\n"),
        "expect": {"TestR2_VersionFlagPrintsCommitAndTouchesNoDependency"},
        "note": "把 -version 挪到一处外部依赖之后：构建层里那三样都没有。",
    },
    {
        "id": "M3",
        "req": "R3 版本常量取 internal/version.Commit",
        "file": ENTRY,
        "old": "\treturn fmt.Sprintf(\"dw05hub %s %s\", version.Version, version.Commit)\n",
        "new": ("\tconst commit = \"0000000000000000000000000000000000000000\"\n"
                "\treturn fmt.Sprintf(\"dw05hub %s %s\", version.Version, commit)\n"),
        "expect": {"TestR3_VersionStringTracksInternalVersionCommit"},
        "note": "另立一份版本常量：输出里照样有 40 位十六进制，但它不再跟着注入点走。",
    },
    {
        "id": "M4",
        "req": "R4 监听取 DW05_HUB_ADDR，默认值与镜像一致",
        "file": ENTRY,
        "old": "\tDefaultAddr = \"0.0.0.0:8905\"\n",
        "new": "\tDefaultAddr = \"127.0.0.1:8905\"\n",
        "expect": {"TestR4_ConfigReadsThreeEnvNamesWithImageDefaults"},
        "note": "容器内改成 127.0.0.1 会让 docker 的端口转发连不上它，等于把服务关死。",
    },
    {
        "id": "M5",
        "req": "R5 不读任何 TLS 证书文件",
        "file": ENTRY,
        "old": "// Run 是 cmd/dw05hub/main.go 的唯一调用点：产品依赖 ＋ 真实环境。\n",
        "new": ("func loadCertForMutation() (tls.Certificate, error) {\n"
                "\treturn tls.LoadX509KeyPair(\"/etc/ssl/dw05.crt\", \"/etc/ssl/dw05.key\")\n"
                "}\n\n"
                "// Run 是 cmd/dw05hub/main.go 的唯一调用点：产品依赖 ＋ 真实环境。\n"),
        "extra": [(ENTRY, "import (\n\t\"context\"\n", "import (\n\t\"context\"\n\t\"crypto/tls\"\n")],
        "expect": {"TestR5_EntryReadsNoTLSCertificate"},
        "note": "R5 那把刀是**源码扫描**，所以变异也落在源码上：加一个读证书的函数。"
                "改用在途的 srv.ServeTLS 也能让 R5 转红，但那会一并带红"
                "TestServeShutsDownGracefullyOnStop ⇒ 拿不到专属读数，故取这一式。",
    },
    {
        "id": "M6",
        "req": "R6 路由按完整的 /dw05/ 前缀注册",
        "file": ENTRY,
        "old": "\tPathLogin = PathPrefix + \"login/\"\n",
        "new": "\tPathLogin = \"/login/\"\n",
        "expect": {"TestR6_RoutesAreRegisteredUnderFullDW05Prefix"},
        "note": "写成剥掉前缀的路径会让整条入口 404，没有任何静态判据能提前发现。",
    },
    {
        "id": "M7",
        "req": "R7 首次建库时 hub.db 与 -wal、-shm 必须是 0600",
        "file": ENTRY,
        "old": "const CreateUmask = 0o077\n",
        "new": "const CreateUmask = 0o022\n",
        "expect": {"TestR7_FirstRunCreatesDatabaseFilesAt0600"},
        "note": "把 umask 改回常见的继承值 0022，首次建库就落成 0644"
                "（首次建库的三件都会受影响）。"
                "其余用例都用桩库、不建真文件，所以一条都不受影响。",
    },
]


def sha256(path):
    return hashlib.sha256((ROOT / path).read_bytes()).hexdigest()


def run_tests():
    """跑一遍测试，返回 (rc, 转红的用例名集合)。"""
    proc = subprocess.run(
        ["go", "test", "-count=1", "-v", *PKGS],
        cwd=ROOT, capture_output=True, text=True,
        env={**os.environ, "GOFLAGS": "-mod=readonly"},
    )
    failed = set()
    for line in (proc.stdout + proc.stderr).splitlines():
        line = line.strip()
        if line.startswith("--- FAIL:"):
            failed.add(line.split()[2])
        # 编不过时 go test 不打 --- FAIL，单独记一个合成名，免得「编不过」被读成「全绿」。
        if line.startswith("# ") or "build failed" in line or "[build failed]" in line:
            failed.add("BUILD_FAILED")
    return proc.returncode, failed


def apply_patch(edits):
    """按字节替换；返回 (改前的原文映射, 每个文件改前的 sha256)。"""
    before_bytes, before_sha = {}, {}
    for path, old, new in edits:
        full = ROOT / path
        data = full.read_text(encoding="utf-8")
        if path not in before_bytes:
            before_bytes[path] = data
            before_sha[path] = sha256(path)
        if data.count(old) != 1:
            raise SystemExit(
                f"变异点在 {path} 里出现 {data.count(old)} 次（要求恰好 1 次）；"
                f"源码改过之后变异表必须同步更新，不许靠模糊匹配凑。\n原文：{old!r}")
        full.write_text(data.replace(old, new, 1), encoding="utf-8")
    return before_bytes, before_sha


def restore(before_bytes, before_sha):
    for path, data in before_bytes.items():
        (ROOT / path).write_text(data, encoding="utf-8")
    bad = [p for p in before_sha if sha256(p) != before_sha[p]]
    if bad:
        raise SystemExit(f"复原后 sha256 对不上：{bad}")


def reading(when):
    """印出这份读数是哪一版源码跑出来的。"""
    subprocess.run([sys.executable, "-B", str(ROOT / "tools/dw05-readings/source_digest.py"),
                    "entry", when], check=True)


def main():
    only = set(sys.argv[1:])
    reading("start")
    print("== 基线 ==", flush=True)
    rc, failed = run_tests()
    print(f"baseline_rc={rc} baseline_failed={sorted(failed) or '[]'}")
    if rc != 0 or failed:
        raise SystemExit("基线不绿，变异读数无意义 —— 先把基线修绿")

    rows, exclusive = [], 0
    for m in MUTATIONS:
        if only and m["id"] not in only:
            continue
        edits = [(m["file"], m["old"], m["new"])] + list(m.get("extra", []))
        before_bytes, before_sha = apply_patch(edits)
        try:
            mrc, mfailed = run_tests()
        finally:
            restore(before_bytes, before_sha)
        verdict = "RED_OK_EXCLUSIVE" if mfailed == m["expect"] else (
            "RED_BUT_SHARED" if m["expect"] <= mfailed else "NOT_RED")
        if verdict == "RED_OK_EXCLUSIVE":
            exclusive += 1
        rows.append((m["id"], m["req"], mrc, sorted(mfailed), verdict, m["note"]))
        print(f"\n== {m['id']} =={m['req']}"
              f"\n  files={[p for p, _, _ in edits]}"
              f"\n  sha256_before={ {p: before_sha[p] for p in before_sha} }"
              f"\n  rc={mrc} failed={sorted(mfailed)}"
              f"\n  expect={sorted(m['expect'])}"
              f"\n  verdict={verdict}"
              f"\n  note={m['note']}")

    print("\n== 汇总（逐条列举，不写「无」）==")
    for mid, req, mrc, mfailed, verdict, _ in rows:
        print(f"{mid}\t{verdict}\trc={mrc}\tred={','.join(mfailed)}\t{req}")
    print(f"mutations_run={len(rows)} exclusive_red={exclusive} "
          f"non_exclusive={len(rows) - exclusive}")

    print("\n== 复原核对 ==")
    for path in (ENTRY, MAIN):
        print(f"{path}\tsha256={sha256(path)}")
    rc, failed = run_tests()
    sys.stdout.flush()
    reading("end")
    print(f"recheck_rc={rc} recheck_failed={sorted(failed) or '[]'}")
    if rc != 0 or failed:
        raise SystemExit("复原之后不绿 —— 有变异没复原干净")


if __name__ == "__main__":
    main()
