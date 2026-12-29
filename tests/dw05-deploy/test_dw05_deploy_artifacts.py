"""0.5 容器部署制件的构建闸入口（DW05-CT-001 至 DW05-CT-007）。

判据本体在 deploy/dw05/checks/ 下的十一个脚本里，本文件只负责「把它们跑起来并断言结论」，
不在这里重复实现判据——两处实现同一条判据就会漂。"""
import os
import pathlib
import shutil
import subprocess
import sys
import threading
import time
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "tests/dw05-acceptance"))
import skips  # noqa: E402
READINGS = pathlib.Path(os.environ.get("DW05_READINGS_DIR", ROOT))
CHECKS = ROOT / "deploy/dw05/checks"


def run(args, env=None, cwd=ROOT):
    # errors="replace"：被测脚本的输出里混着中文判据文本，个别 shell 工具在
    # C locale 下可能切出半个 UTF-8 字符；解码失败不应该表现成测试崩溃。
    return subprocess.run(
        [str(a) for a in args], cwd=str(cwd), capture_output=True,
        text=True, errors="replace", env=env,
    )


class ArtifactInventoryTest(unittest.TestCase):
    """判什么见断言。"""

    REQUIRED = [
        "deploy/dw05/Dockerfile",
        "deploy/dw05/build-hub.sh",
        "deploy/dw05/build-image.sh",
        "deploy/dw05/base-images.env",
        "deploy/dw05/host-layout.tsv",
        "deploy/dw05/dingwei-dw05-hub.service",
        "deploy/dw05/dingwei-dw05-backup.service",
        "deploy/dw05/dingwei-dw05-backup.timer",
        "deploy/dw05/nginx-dw05-include.conf",
        "deploy/dw05/existing-cookie-names.example.txt",
        "deploy/dw05/expected-set-cookie.txt",
        "deploy/dw05/checks/check-build-definition.sh",
        "deploy/dw05/checks/check-image-contents.sh",
        "deploy/dw05/checks/check-host-layout.sh",
        "deploy/dw05/checks/check-unit-contract.sh",
        "deploy/dw05/checks/check-loopback-only.sh",
        "deploy/dw05/checks/check-nginx-include.sh",
        "deploy/dw05/checks/check-prelaunch-checklist.py",
        "deploy/dw05/checks/check-backup-units.sh",
        "deploy/dw05/checks/check-rollback-runbook.sh",
        "deploy/dw05/dw05-docker-network.service",
        "deploy/dw05/checks/check-session-cookie.py",
        "deploy/dw05/checks/check-authz-not-cookie-only.py",
        "deploy/dw05/checks/run-all-checks.sh",
        "scripts/dw05/dw05-backup.sh",
        "scripts/dw05/dw05-restore-drill.sh",
        "cmd/dw05hub/README.md",
    ]

    def test_all_artifacts_present_and_executable(self):
        for rel in self.REQUIRED:
            path = ROOT / rel
            self.assertTrue(path.is_file(), f"缺制件：{rel}")
            if rel.endswith((".sh", ".py")) and "/checks/" in rel or rel.startswith("scripts/dw05/"):
                self.assertTrue(path.stat().st_mode & 0o100, f"{rel} 没有可执行位")


class SelfTestGateTest(unittest.TestCase):
    """十一条判据的自测 ＋ 恢复演练的正例与两条变异，一次全跑。"""

    def test_run_all_checks_self_test(self):
        baseline = run(["git", "status", "--porcelain"]).stdout
        samples = {"n": 0, "bad": []}
        stop = threading.Event()

        def poll():
            while not stop.is_set():
                cur = run(["git", "status", "--porcelain"]).stdout
                samples["n"] += 1
                if cur != baseline:
                    samples["bad"].append(cur)
                time.sleep(0.05)

        watcher = threading.Thread(target=poll, daemon=True)
        watcher.start()
        try:
            proc = run(["sh", CHECKS / "run-all-checks.sh", "--self-test"])
        finally:
            stop.set()
            watcher.join(timeout=5)
        self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
        self.assertIn("RUN_ALL_CHECKS_OK", proc.stdout)
        # 每条判据的变异都必须真的红过一次；一条 SELFTEST_FAIL 都不许有。
        self.assertNotIn("SELFTEST_FAIL", proc.stdout + proc.stderr)
        self.assertGreater(samples["n"], 10, "轮询采样太少，这条判据等于没判")
        self.assertEqual(
            samples["bad"], [],
            f"自测期间工作树变过（采样 {samples['n']} 次，偏离 {len(samples['bad'])} 次）："
            f"{samples['bad'][:2]}",
        )
        # 🔴 本测试跑在**全仓共用**的构建闸里，不能因为某台机器少装一个命令就把闸拖红。
        #    依赖宿主命令的两条（ss 的运行期回环判据、sqlite3 的恢复演练）在缺命令时
        #    由 run-all-checks.sh 具名跳过，这里据此调整下限，并把跳过照实断言出来。
        full = shutil.which("ss") and shutil.which("sqlite3")
        self.assertGreaterEqual(
            proc.stdout.count("SELFTEST_OK"), 25 if full else 15,
            "变异读数条数偏少，疑似有自测被静默跳过",
        )
        if not shutil.which("ss"):
            self.assertIn("SKIP check-loopback-only [SK-06]", proc.stdout)
        if not shutil.which("sqlite3"):
            self.assertIn("SKIP restore-drill [SK-07]", proc.stdout)
        # 自测自己要报跑过与跳过各多少，这里原样印出来，绿也印。
        audit = proc.stdout[proc.stdout.index("SKIP_AUDIT "):]
        print("\n" + audit)
        self.assertNotIn("不许跳", audit)

    def test_self_test_scripts_never_write_into_the_repo(self):
        """静态一半：判据脚本里不许出现「往仓内受跟踪文件写」的形状。

        与上面那条动态判据互补——动态那条只能证明「这一次没写」，
        这条拦的是「下次又有人把就地替换写回来」。
        """
        import re
        offenders = []
        for path in sorted((ROOT / "deploy/dw05/checks").iterdir()):
            if path.suffix not in (".sh", ".py"):
                continue
            for i, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
                stripped = line.strip()
                if stripped.startswith("#"):
                    continue
                # 判的是**写入目标**在不在仓里，不是「这一行里出现过 $ROOT」——
                # `cp "$ROOT/x" y`（从仓里拷**出去**）是合法的，`cp y "$ROOT/x"` 才是违规。
                if re.search(r'>\s*"\$ROOT/', stripped):
                    offenders.append(f"{path.name}:{i}: 重定向写进仓里 -> {stripped[:90]}")
                    continue
                m = re.match(r'(?:if\s+)?(cp|mv|install|tee|sed -i|chmod|chown)\s+(.*)$', stripped)
                if not m:
                    continue
                args = m.group(2).split()
                if not args:
                    continue
                dest = args[-1]
                if dest.startswith('"$ROOT/') or dest.startswith("$ROOT/"):
                    offenders.append(f"{path.name}:{i}: 写入目标在仓里 -> {stripped[:90]}")
        self.assertEqual(offenders, [],
                         "判据脚本里出现了往仓内写的形状（自测不得改工作树）：" + str(offenders))


class BuildHubGateTest(unittest.TestCase):
    """build-hub.sh 的三道拒绝：缺来源、来源不合法、0.5 的 cmd 包不存在。"""

    def test_rejects_missing_source_commit(self):
        proc = run(["sh", "deploy/dw05/build-hub.sh", "/tmp/dw05-should-not-exist"],
                   env={"PATH": "/usr/bin:/bin"})
        self.assertNotEqual(proc.returncode, 0)
        self.assertIn("SOURCE_COMMIT", proc.stderr)

    def test_rejects_malformed_source_commit(self):
        proc = run(["sh", "deploy/dw05/build-hub.sh", "/tmp/dw05-should-not-exist"],
                   env={"PATH": "/usr/bin:/bin", "SOURCE_COMMIT": "not-a-sha"})
        self.assertNotEqual(proc.returncode, 0)
        self.assertIn("40 位小写十六进制", proc.stderr)

    def test_rejects_absent_hub_package(self):
        """rc=3 的**第一条**分支：目录压根不存在（`[ ! -d "$HUB_PKG" ]`）。

        夹具是一个保证不存在的路径，与 `./cmd/dw05hub` 现在是什么状态无关。
        """
        head = run(["git", "rev-parse", "HEAD"]).stdout.strip()
        proc = run(["sh", "deploy/dw05/build-hub.sh", "/tmp/dw05-should-not-exist"],
                   env={"PATH": "/usr/bin:/bin", "SOURCE_COMMIT": head,
                        "DW05_SKIP_TREE_CHECK": "1", "HOME": "/tmp",
                        "DW05_HUB_PKG": "./cmd/dw05hub-this-path-must-not-exist"})
        self.assertEqual(proc.returncode, 3, proc.stdout + proc.stderr)
        self.assertIn("目录不存在", proc.stderr)
        # 判到的必须是「目录不存在」那一支，不能是下面那一支
        self.assertNotIn("不是一个可执行的 main 包", proc.stderr)


class HubInterfaceContractTest(unittest.TestCase):
    """看得见＝两处：① `cmd/dw05hub/README.md`（实现者建 main.go 时的必经之地）；
    ② `build-hub.sh` 的 rc=3 拒绝信息里直接列出来并指向那份 README
    （不读文档的人也会撞上这条拒绝）。"""

    REQUIRED_KEYS = ["-version", "internal/version.Commit", "DW05_HUB_ADDR",
                     "DW05_DB_PATH", "DW05_STATE_DIR"]
    PREFIX_KEYS = ["/dw05/login/", "proxy_pass"]

    def test_readme_carries_all_five_requirements(self):
        text = (ROOT / "cmd/dw05hub/README.md").read_text(encoding="utf-8")
        for key in self.REQUIRED_KEYS:
            self.assertIn(key, text, f"cmd/dw05hub/README.md 缺接口要求：{key}")
        self.assertIn("0.0.0.0", text, "README 必须写明容器内绑 0.0.0.0 是要求的形状")
        self.assertNotIn("ssl_certificate", text)
        for key in self.PREFIX_KEYS:
            self.assertIn(key, text, f"cmd/dw05hub/README.md 缺第六条接口要求的关键词：{key}")
        self.assertIn("HandleFunc", text,
                      "README 必须把「路由要按 /dw05/... 注册」写成实现者看得懂的那一句")

    REQ7_KEYS = ["0600", "不依赖 umask", "hub.db-wal", "hub.db-shm", "Umask", "0022"]

    def test_readme_carries_the_seventh_requirement_on_db_mode(self):
        """第七条独占的判据：README 必须写死「首次建库时三件是 0600、按绝对值判」。"""
        text = (ROOT / "cmd/dw05hub/README.md").read_text(encoding="utf-8")
        self.assertTrue("### ⑦" in text, "README 里没有第⑦条接口要求那一节")
        self.assertTrue("七条接口要求" in text, "README 标题还写着旧的条数")
        seg = text.split("### ⑦", 1)[1].split("## ", 1)[0]
        missing = [k for k in self.REQ7_KEYS if k not in seg]
        self.assertEqual(
            missing, [],
            f"第⑦条那一节缺这些要点：{missing}（要写明三件都是 0600、按绝对值判不依赖 umask，"
            f"以及根因是容器 Umask 0022）")
        self.assertTrue(
            "七条接口要求" in (ROOT / "deploy/dw05/build-hub.sh").read_text(encoding="utf-8"),
            "build-hub.sh 的 rc=3 拒绝信息还写着旧的条数")

    def test_build_hub_rejection_points_at_the_readme(self):
        text = (ROOT / "deploy/dw05/build-hub.sh").read_text(encoding="utf-8")
        self.assertIn("cmd/dw05hub/README.md", text)
        for key in self.REQUIRED_KEYS:
            self.assertIn(key, text, f"build-hub.sh 的拒绝信息里缺：{key}")

    # 两个夹具各打 rc=3 第二条分支里的一个子条件（`Name != main || GoFiles == 0`）：
    #   not-main   → Name=dw05hub、GoFiles=1，命中 Name != main 那一半；
    #   no-go-files→ Name 空、GoFiles=0，命中 GoFiles == 0 那一半。
    # 拆掉 build-hub.sh 那道 main 包判定之后，只有前者会转红——它才是那道判定的鉴别刀。
    PKG_NOT_MAIN = "./tests/dw05-deploy/testdata/hub-pkg-not-main"
    PKG_NO_GO_FILES = "./tests/dw05-deploy/testdata/hub-pkg-no-go-files"

    def _reject(self, pkg):
        head = run(["git", "rev-parse", "HEAD"]).stdout.strip()
        return run(["sh", "deploy/dw05/build-hub.sh", "/tmp/dw05-should-not-exist"],
                   env={"PATH": "/usr/bin:/bin:" + os.environ.get("PATH", ""),
                        "SOURCE_COMMIT": head, "DW05_SKIP_TREE_CHECK": "1",
                        "HOME": "/tmp", "DW05_HUB_PKG": pkg})

    def test_rejection_keys_on_a_non_main_package(self):
        """rc=3 第二条分支的 `Name != main` 那一半：目录在、有非测试 .go 文件、但不是 main 包。

        原名 test_rejection_keys_on_a_dir_without_go_files，原先拿真实的 ./cmd/dw05hub 当夹具，
        而那时它只有 README —— 也就是说它当时命中的其实是 `GoFiles == 0` 那一半，
        与上面那条落在同一支上，`Name != main` 这一半**从来没被覆盖过**。
        """
        proc = self._reject(self.PKG_NOT_MAIN)
        self.assertEqual(proc.returncode, 3, proc.stdout + proc.stderr)
        self.assertIn("不是一个可执行的 main 包", proc.stderr)
        self.assertIn("Name=dw05hub", proc.stderr)      # 读到了包名，所以不是「没有 .go」那一半
        self.assertIn("GoFiles=1", proc.stderr)
        self.assertIn("cmd/dw05hub/README.md", proc.stderr)

    def test_rejection_keys_on_a_dir_without_go_files(self):
        """rc=3 第二条分支的 `GoFiles == 0` 那一半：目录在，但一个 .go 文件都没有。"""
        proc = self._reject(self.PKG_NO_GO_FILES)
        self.assertEqual(proc.returncode, 3, proc.stdout + proc.stderr)
        self.assertIn("不是一个可执行的 main 包", proc.stderr)
        self.assertIn("GoFiles=0", proc.stderr)
        self.assertIn("cmd/dw05hub/README.md", proc.stderr)


class HostLayoutSourceOfTruthTest(unittest.TestCase):
    """判什么见断言。"""

    def test_print_install_derives_from_layout(self):
        proc = run(["sh", CHECKS / "check-host-layout.sh", "--print-install"])
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertIn("useradd --uid 2005", proc.stdout)
        self.assertIn("install -d -m 0700 -o dingwei-dw05 -g dingwei-dw05 /data/dingwei-dw05/db", proc.stdout)
        for line in proc.stdout.splitlines():
            if line.startswith("install -d"):
                self.assertRegex(line, r"install -d -m 0[0-7]{3} ",
                                 "建目录命令必须显式给 mode，不得依赖 umask")

    def test_every_data_path_is_under_data_mount(self):
        text = (ROOT / "deploy/dw05/host-layout.tsv").read_text(encoding="utf-8")
        for raw in text.splitlines():
            if raw.startswith("#") or not raw.strip():
                continue
            path = raw.split("\t")[0]
            allowed = path.startswith(("/data/", "/etc/dingwei-dw05", "/opt/dingwei/dw05")) or path == "/opt/dingwei"
            self.assertTrue(
                allowed,
                f"落点 {path} 既不在 /data 下，也不是 /etc/dingwei-dw05、/opt/dingwei 或 /opt/dingwei/dw05：/ 上不放数据",
            )


class EvidenceChecksumLedgerTest(unittest.TestCase):
    """🔴 「先生成清单、再改证据件」这件事要由闸拦，不靠自觉。

    输入路径可用 env 覆盖，变异时把一份改过的清单喂进来即可；
    清单里的路径一律相对仓根，所以把清单换到 /tmp 也照样解析得到真文件。"""

    def setUp(self):
        skips.skip_if_allowed(self, "SK-04")

    LEDGER = pathlib.Path(os.environ.get(
        "DW05_SUMS_LEDGER", READINGS / "evidence/dw05-container-deploy/sha256sums.txt"))
    EVIDENCE_DIR = READINGS / "evidence/dw05-container-deploy"

    def entries(self):
        rows = {}
        for line in self.LEDGER.read_text(encoding="utf-8").splitlines():
            if line.startswith("#") or not line.strip():
                continue
            digest, _, rel = line.partition("  ")
            rows[rel.strip()] = digest.strip()
        return rows

    @staticmethod
    def sha256_of(path):
        import hashlib
        h = hashlib.sha256()
        h.update(path.read_bytes())
        return h.hexdigest()

    def test_every_ledger_entry_matches_the_current_file(self):
        bad = []
        for rel, digest in self.entries().items():
            target = (READINGS if rel.startswith("evidence/") else ROOT) / rel
            if not target.is_file():
                bad.append(f"{rel}：清单里有这一条，文件却不在")
                continue
            actual = self.sha256_of(target)
            if actual != digest:
                bad.append(f"{rel}：清单写 {digest[:12]}…，当前文件是 {actual[:12]}…")
        self.assertEqual(
            bad, [],
            "sha256sums.txt 与当前文件对不上——多半是「改完证据件忘了重算清单」。"
            "重算办法：把清单里那三行表头留着，其余按同一份路径清单重跑 sha256sum。"
            f"对不上的有 {len(bad)} 条：" + "；".join(bad[:6]))

    def test_ledger_covers_every_evidence_file(self):
        listed = set(self.entries())
        actual = {
            p.relative_to(READINGS).as_posix()
            for p in self.EVIDENCE_DIR.rglob("*")
            if p.is_file() and p.name != "sha256sums.txt"
        }
        missing = sorted(actual - listed)
        self.assertEqual(
            missing, [],
            f"这些证据件没被登记进 sha256sums.txt（漏登记等于没清单）：{missing}")

    # 判的是「清单里不得出现那条**规范路径**」，而不是「不得出现 LEDGER 自己解析出来的路径」：
    # 后者在把清单换到 /tmp 做变异时会整条判定失效（路径不在仓内，判据自己跳过去了）。
    CANONICAL_LEDGER_REL = "evidence/dw05-container-deploy/sha256sums.txt"

    def test_ledger_does_not_list_itself(self):
        # 用 assertFalse 而不是 assertNotIn：后者失败时会把整份清单（几十条）打进报错里，
        # 而这条判据要说的只有一句话。失败读数要一行可读，不是一屏。
        self.assertFalse(
            self.CANONICAL_LEDGER_REL in self.entries(),
            f"清单自列了 {self.CANONICAL_LEDGER_REL}：自己的 sha256 写进自己里，写完那一刻就对不上了")


if __name__ == "__main__":
    unittest.main()
