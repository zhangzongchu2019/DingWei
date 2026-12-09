package version

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 本次携带 helper 发布，root/Go/helper 恢复同号；历史 Hub-only 锚单独审计。
const bundledHelperVersion = "0.3.0.1"

// A coherent rollback of all three version lines must not silently turn the
// approved release back into the prior release.
func TestR60ReleasePins(t *testing.T) {
	const release = "0.3.0.1"
	root, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	helper, err := os.ReadFile("../../tools/sessionhelper/sessionhelper/__init__.py")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`__version__\s*=\s*"([0-9.]+)"`).FindSubmatch(helper)
	if strings.TrimSpace(string(root)) != release || Version != release || len(m) != 2 || string(m[1]) != bundledHelperVersion || bundledHelperVersion != Version {
		t.Fatal("release requires approved identical root/Go/helper pins")
	}
	lock, err := os.ReadFile("../../tools/sessionhelper/requirements-runtime.lock")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(lock)) != "5ef8d5815239c3e165ae6ede14559fb545cce4f59cc144f49e20d8162453d2a0" {
		t.Fatal("runtime lock changed; r60 version bump cannot change dependencies")
	}
}

// r64c 的 Hub-only 承诺固定审计不可变交件锚；B 经授权改 helper，
// 不把历史冻结约束误施于新产品。当前 B 路径范围另有审计，不能环境跳过。
func TestHubOnlyHelperProductBlobsUnchanged(t *testing.T) {
	const baseline = "434e151837100ff262ccfa994677940f6bafb2da"
	const frozen = "5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7"
	exempt := map[string]bool{"tools/sessionhelper/tests/test_sessionhelper.py": true, "tools/sessionhelper/tests/test_setup.py": true}
	git := func(args ...string) []byte {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = "../.."
		out, e := c.CombinedOutput()
		if e != nil {
			t.Fatalf("helper blob audit git %v: %v: %s", args, e, out)
		}
		return out
	}
	expected := map[string]string{}
	for _, line := range strings.Split(string(git("ls-tree", "-rz", baseline, "--", "tools/sessionhelper")), "\x00") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			t.Fatal("malformed baseline tree")
		}
		if exempt[parts[1]] {
			continue
		}
		fields := strings.Fields(parts[0])
		if len(fields) != 3 || fields[1] != "blob" {
			t.Fatal("unexpected helper object")
		}
		expected[parts[1]] = fields[2]
	}
	actual := map[string]bool{}
	for _, line := range strings.Split(string(git("ls-tree", "-rz", frozen, "--", "tools/sessionhelper")), "\x00") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			t.Fatal("malformed frozen helper tree")
		}
		p := parts[1]
		if exempt[p] {
			continue
		}
		fields := strings.Fields(parts[0])
		if len(fields) != 3 || fields[1] != "blob" {
			t.Fatal("unexpected frozen helper object")
		}
		actual[p] = true
		want, ok := expected[p]
		if !ok || fields[2] != want {
			t.Fatalf("r64c immutable helper product drift %s", p)
		}
	}

	if len(expected) == 0 || len(actual) != len(expected) {
		t.Fatalf("helper product path set drift: actual=%d expected=%d", len(actual), len(expected))
	}
}

// B may change only the reviewed external-result implementation and its formal
// tests. Every other helper blob (including all driver/lifecycle code outside
// these modules and requirements-runtime.lock) must remain at the r64c anchor.
func TestExternalHelperPathsAndLockRemainBounded(t *testing.T) {
	const baseline = "5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7"
	allowed := map[string]bool{}
	for _, p := range []string{
		"sessionhelper/app.py", "sessionhelper/outbound_queue.py", "sessionhelper/outbound_recovery.py", "sessionhelper/outbound_receipt.py", "sessionhelper/send_dingwei.py", "sessionhelper/external_send.py",
		"tests/test_external_send_results.py", "tests/test_outbound_queue.py", "tests/test_outbound_receipt.py",
		"tests/test_sessionhelper.py", "tests/test_setup.py",
		// S-HELPER-STALE-ACK review PASS (review/qwen38mvb4/helper-stale-ack-review-20261130 4f48b700): test files only.
		"tests/test_ack_outbox.py", "tests/test_connection_claim_cancellation.py",
		// S-EXT-ADDR-FAST review PASS (fc7209cb): reviewed external-target-fast implementation and its formal test.
		"sessionhelper/external_target_fast.py", "tests/test_external_target_fast.py",
		// S-SELFHOST-SEND-SOCK ruling A: reviewed SOURCE c110c6a1, independent PASS b05c2d95
		// (review/togpt60lunazzc/selfhost-send-sock-review-20261201); exact five new scope entries.
		"sessionhelper/cli.py", "sessionhelper/ipc_discovery.py", "sessionhelper/ipc_listener.py",
		"tests/test_env_read_single_entry.py", "tests/test_selfhost_send_sock.py",
		// R70 reviewed SOURCE 5bfbe6bc, independent PASS c48ab354; exact paths only.
		"sessionhelper/claudeDriver.py",
		"sessionhelper/codexDriver.py",
		"sessionhelper/config.py",
		"sessionhelper/default_rules.py",
		"sessionhelper/default_rules_client.py",
		"sessionhelper/default_rules_native.py",
		"tests/test_default_rules.py",
		"tests/test_default_rules_client.py",
		"tests/test_default_rules_native.py",
		// R70 reviewed SOURCE 8c7f2607, independent PASS dc926a04; exact paths only.
		"sessionhelper/driver_adapter.py",
		"sessionhelper/helper_control.py",
		"tests/test_helper_control_commands.py",
		// R70 reviewed SOURCE b7ab38a0, independent PASS 46e66d5c; exact paths only.
		"sessionhelper/inbox.py",
		"sessionhelper/injection_safety.py",
		"tests/test_inject_safety.py",
		// R70 reviewed SOURCE 4b4f44bc, independent PASS a348eb1f; exact paths only.
		"sessionhelper/target_resolver.py",
		"tests/test_target_resolver.py",
		// R70 reviewed SOURCE 201afc5d, independent PASS 033fece5; exact paths only.
		"tests/test_claude_reader_frames.py",
		// R71 ruling A: test-only GUIDE-001 PASS 33d13765, GUIDE-002 PASS da6fc568; merged dbe172e2.
		// Exact reviewed test path; no product helper change, assertion or lock-digest relaxation.
		"tests/test_guide_staging.py",
		// R70.1 DEF-R691B-001 independent PASS: review/togpt60/def-r691b-001-20261201 a7b4323e.
		// r72 dedup fix (commit c96ff1ba, SOURCE 474c8313): coder56 independent PASS ba3cc9a3
		// (review/coder56solzzc/r72-p2-dedup-fix-20261205). All four changed paths
		// (ipc_listener.py / outbound_recovery.py / send_dingwei.py / this file) already allowed; no new entry.
		"tests/test_delivery_status.py",
		// 依据 S-HELPER-PROGRESS-CLOSE 派单（组长 bfaeebe6）。
		// 授权 d90a8c36：仅此三路径；r72 集成补 PASS 坐标：coder56 独立复核 535277b8
		// （投递积压 P2b+P2c+P2d-a+b，被审 commit c1b190ed 含本三路径）。
		"sessionhelper/inbox_lifecycle.py",
		"sessionhelper/inbox_progress.py",
		"tests/test_inbox_progress.py",
		// r72 集成补登记：P2d 新增 helper 测试（3184e6a1b），随被审 commit c1b190ed
		// 经 coder56 独立复核 PASS 535277b8；P2d 自身门只跑 store/m8，未及本包，集成席补坐标。
		"tests/test_delivery_withdraw.py",
		// S-VERSION-030: only the cross-minor comparator regression; the production
		// comparator itself is unchanged. __init__.py remains literal-only below.
		"tests/test_self_update_offer.py",
		// lite L01–L03 reviewed SOURCE 6a28dbda, independent PASS c2888284
		// (review/qwen38mvb4/lite-l01-l02-review-20261204, frozen tip 2995607f); exact paths only.
		// lite 亦修订 config.py（L02 profile 选择修复），该路径已列于上 R70 组，不重复登记。
		"install-lite.sh",
		"run-lite.sh",
		"package_release.py",
		"sessionhelper/launch.py",
		"sessionhelper/mcp_shim.py",
		"sessionhelper/lite_config.py",
		"sessionhelper/lite_identity.py",
		"sessionhelper/lite_install.py",
		"sessionhelper/lite_ipc.py",
		"sessionhelper/lite_launch.py",
		"sessionhelper/lite_oauth.py",
		"sessionhelper/lite_shim.py",
		"sessionhelper/lite_transport.py",
		"tests/_lite_oauth_fixture.py",
		"tests/_lite_test_fixture.py",
		"tests/lite_oauth_browser_fixture.py",
		"tests/test_lite_identity.py",
		"tests/test_lite_install.py",
		"tests/test_lite_oauth.py",
		"tests/test_lite_package.py",
		"tests/test_lite_profile.py",
		// S-FEISHU-IMAGE-SLICE1 B1-B6: togpt60 whole-slice review b8ea94b3 (F1/F2 rework)
		// + B6 incremental PASS 95f09525 (review/togpt60lunazzc/feishu-image-slice1-review-20261204);
		// frozen commit 3ef678d7 (lead release dw-dlv_b3ec7097d7db8654bfd8bd0d8865cb30).
		// Exact reviewed-slice helper paths only; requirements-runtime.lock untouched.
		// package_release.py 已列于上 lite 块，不重复登记。
		"sessionhelper/feishu_media.py",
		"sessionhelper/hub_meta.py",
		"sessionhelper/unified_queue.py",
		"tests/test_driver_failure_faces.py",
		"tests/test_feishu_image_fullchain.py",
		"tests/test_feishu_media.py",
		"tests/test_feishu_media_input.py",
		// r73 集成补登记：件3 lite L05a 新增路径（SOURCE e10a7dbb；k31 33e3f117 PASS；
		// 冻结 764fd05b，合并 e5a9ea52e）。仅精确已审路径，不放宽断言。
		"sessionhelper/lite_terminal.py",
		"tests/test_lite_terminal.py",
		// r73 集成补登记：件6 S-HELPER-NULL-ACK-BACKFILL 新增路径（SOURCE cd3e90f4；
		// togpt60 R2 PASS de5db78f；冻结 b0e3c5e8，合并 e2028ed07）。仅精确已审路径。
		"tests/null_ack_backfill_hub_client.py",
		"tests/test_null_ack_backfill.py",
		// r73.1 集成补登记：飞书图片第二片新增 helper 测试路径（实现冻结 fc4c9c28，
		// 设计冻结 f36ccd2b；togpt60 整片复核 PASS 759c3589，合并 b5b54234f）。
		// 仅精确已审路径，不放宽断言。
		"tests/test_feishu_media_post_v2.py",
	} {
		allowed["tools/sessionhelper/"+p] = true
	}
	git := func(args ...string) []byte {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = "../.."
		b, e := c.CombinedOutput()
		if e != nil {
			t.Fatalf("helper scope git failed: %v", e)
		}
		return b
	}
	expected := map[string]string{}
	for _, line := range strings.Split(string(git("ls-tree", "-rz", baseline, "--", "tools/sessionhelper")), "\x00") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			t.Fatal("malformed helper baseline")
		}
		fields := strings.Fields(parts[0])
		if len(fields) != 3 {
			t.Fatal("malformed helper blob")
		}
		expected[parts[1]] = fields[2]
	}
	seen := map[string]bool{}
	for _, p := range strings.Split(string(git("ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "tools/sessionhelper")), "\x00") {
		if p == "" {
			continue
		}
		seen[p] = true
		if _, e := os.Lstat(filepath.Join("../..", p)); e != nil {
			t.Fatalf("missing B helper path %s", p)
		}
		if p == "tools/sessionhelper/sessionhelper/__init__.py" {
			// The release may change the version literal only; all other bytes remain pinned.
			want := strings.ReplaceAll(string(git("show", baseline+":"+p)), "0.2.3.45", Version)
			got, e := os.ReadFile(filepath.Join("../..", p))
			if e != nil || string(got) != want {
				t.Fatal("helper version file changed beyond approved version literal")
			}
			continue
		}
		if allowed[p] {
			continue
		}
		want, ok := expected[p]
		if !ok {
			t.Fatalf("unexpected helper path %s", p)
		}
		if strings.TrimSpace(string(git("hash-object", "--no-filters", p))) != want {
			t.Fatalf("out-of-scope helper blob changed %s", p)
		}
	}
	for p := range expected {
		if !seen[p] {
			t.Fatalf("removed helper path %s", p)
		}
	}
}
