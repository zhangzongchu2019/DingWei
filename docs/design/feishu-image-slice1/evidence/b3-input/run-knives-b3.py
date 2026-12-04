"""B3 knives K6a/K6b/K7: mutate -> red on business assertion -> restore -> green.

K6a: codexDriver drops localImage inputs while the success placeholder stays.
K6b: claudeDriver drops base64 image blocks while the success placeholder stays.
K7: codexDriver lets an unknown (dispatch-pending) redelivery start a 2nd turn.
"""
import os
import subprocess
import sys
import tempfile
from pathlib import Path

REPO = Path("/home/is3/dw-imgslice1")
SH = REPO / "tools" / "sessionhelper"
PY = "/tmp/qwen-defguide-venv/bin/python"
LOG = Path(__file__).parent / "knives.log"

KNIVES = [
    {
        "id": "K6a",
        "file": SH / "sessionhelper" / "codexDriver.py",
        "old": '                    params["input"].extend(image_inputs)',
        "new": '                    pass  # KNIFE-K6a: localImage inputs dropped',
        "tests": [
            "tests.test_feishu_media_input.CodexTypedInputTest.test_local_image_input_ordered_after_text",
            "tests.test_feishu_media_input.FullChainFakeCodexTest.test_full_chain_local_image_delivered",
        ],
        "business": "input items must contain the localImage entry after the text",
    },
    {
        "id": "K6b",
        "file": SH / "sessionhelper" / "claudeDriver.py",
        "old": '"message": {"role": "user", "content": [{"type": "text", "text": body}] + image_blocks},',
        "new": '"message": {"role": "user", "content": [{"type": "text", "text": body}]},  # KNIFE-K6b',
        "tests": [
            "tests.test_feishu_media_input.ClaudeTypedInputTest.test_image_block_ordered_after_text",
        ],
        "business": "frame content must contain the base64 image block after the text",
    },
    {
        "id": "K7",
        "file": SH / "sessionhelper" / "codexDriver.py",
        "old": '            if existing is not None and (existing.state != "failed" or existing.turn_id',
        "new": '            if existing is not None and (existing.state not in ("failed", "unknown") or existing.turn_id',
        "tests": [
            "tests.test_feishu_media_input.CodexTypedInputTest.test_unknown_redelivery_never_second_turn",
        ],
        "business": "unknown dispatch-pending redelivery must never start a second turn",
    },
]


def run_tests(tests, home, tmp):
    env = {"PATH": "/usr/local/bin:/usr/bin:/bin", "HOME": home, "TMPDIR": tmp,
           "SH_PROVISION_NO_EXIT": "1"}
    proc = subprocess.run([PY, "-m", "unittest", "-v", *tests], cwd=str(SH),
                          env=env, capture_output=True, text=True, timeout=300)
    return proc.returncode, proc.stdout + proc.stderr


def main():
    lines = []
    ok = True
    for knife in KNIVES:
        target = knife["file"]
        original = target.read_bytes()
        text = original.decode()
        assert knife["old"] in text, f"{knife['id']}: anchor not found"
        home = tempfile.mkdtemp(prefix="qw", dir="/tmp")
        tmp = tempfile.mkdtemp(prefix="qw", dir="/tmp")
        try:
            target.write_text(text.replace(knife["old"], knife["new"], 1))
            rc_red, out_red = run_tests(knife["tests"], home, tmp)
            lines.append(f"=== {knife['id']} MUTATED rc={rc_red} (expect nonzero) ===")
            lines.append(out_red)
            if rc_red == 0:
                ok = False
                lines.append(f"!!! {knife['id']} did NOT go red")
        finally:
            target.write_bytes(original)
        rc_green, out_green = run_tests(knife["tests"], home, tmp)
        lines.append(f"=== {knife['id']} RESTORED rc={rc_green} (expect 0) ===")
        lines.append(out_green)
        if rc_green != 0:
            ok = False
            lines.append(f"!!! {knife['id']} did NOT restore green")
        lines.append(f"=== {knife['id']} business criterion: {knife['business']} ===")
    LOG.write_text("\n".join(lines) + "\n")
    print("KNIVES-OK" if ok else "KNIVES-FAILED")
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
