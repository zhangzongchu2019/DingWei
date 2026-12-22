"""生成独立 Harness 覆盖层；不改用户原有 profile，不保存模型密钥。"""
import json
import os
from pathlib import Path
import sys


NATIVE_EVENTS = '''export const name = "dingwei-native-events";
export function apply(ctx) {
  ctx.on("session/event", (session, event) => {
    if (event.type !== "turn/start" && event.type !== "turn/end") return;
    process.stdout.write(JSON.stringify({type: "dingwei_native", sessionId: session.id,
      phase: event.type, seq: event.seq, time: event.time,
      turn: event.data.turn, reason: event.data.reason}) + "\\n");
  });
}
'''


def write_profile(state_dir, *, ipc_sock="", model="deepseek-flash"):
    state = Path(state_dir).resolve()
    state.mkdir(parents=True, exist_ok=True, mode=0o700)
    native = state / "deepseek-native-events.mjs"
    native.write_text(NATIVE_EVENTS)
    native.chmod(0o600)
    entries = [{"id": "dingwei-native-events", "name": str(native)}]
    if ipc_sock:
        entries.append({"id": "dingwei-mcp", "name": "@deepseek-ai/dsh-mcp-client", "config": {
            "serverName": "dingwei", "transport": "stdio", "command": sys.executable,
            "args": ["--mcp"] if getattr(sys, "frozen", False) else ["-m", "sessionhelper.mcp_shim"],
            "env": {"DINGWEI_MCP_IPC_SOCK": str(Path(ipc_sock).resolve()),
                    "PYTHONPATH": str(Path(__file__).resolve().parents[1])},
        }})
    patch = [{"id": "agent-default-model", "config": {"provider": "deepseek-official", "model": model}},
             {"insert": entries}]
    path = state / "deepseek-helper.patch.json"
    temporary = path.with_suffix(".new")
    fd = os.open(temporary, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, "w") as stream:
        json.dump(patch, stream, ensure_ascii=False, indent=2)
    temporary.replace(path)
    return str(path)
