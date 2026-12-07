/**
 * OpenCode v1.19.6+ local plugin template: read-only DingWei /api/external/check probe.
 *
 * Place in `.opencode/plugins/dingwei-inbox.ts` or `~/.config/opencode/plugins/dingwei-inbox.ts`.
 * - Calls ONLY POST /api/external/check (read-only, no lease, no body, no auto-ACK).
 * - Reads Bearer token into memory from a 0600 file outside the repo (never in config/logs).
 * - Hard HTTP timeout <= 3000ms; fails open silently on network/auth errors.
 * - Injects ONLY count + metadata summary into chat.message parts; zero output when count == 0.
 *
 * Status: authored from anomalyco/opencode v1.19.6 docs/source (not runtime-tested locally).
 */

import fs from "node:fs";
import os from "node:os";
import path from "node:path";

const DEFAULT_BASE_URL = process.env.DW_PUBLIC_ORIGIN?.trim() || "";
const DEFAULT_TOKEN_FILE = path.join(os.homedir(), ".config", "dingwei-mcp", "token");
const MAX_TIMEOUT_MS = 3000;
const MAX_SUMMARY_ITEMS = 5;

interface CheckSummaryItem {
  delivery_id?: string;
  from?: string;
  created_at?: string;
  body_bytes?: number;
}

interface CheckResponse {
  count?: number;
  messages?: CheckSummaryItem[];
}

function isAllowedBaseUrl(baseUrl: string): boolean {
  try {
    const u = new URL(baseUrl);
    if (u.protocol === "https:") return true;
    if (u.protocol === "http:" && ["127.0.0.1", "::1", "localhost"].includes(u.hostname)) {
      return true;
    }
    return false;
  } catch {
    return false;
  }
}

function loadTokenFrom0600File(filePath: string): string | null {
  try {
    const st = fs.lstatSync(filePath);
    if (!st.isFile()) return null;
    if (typeof process.getuid === "function" && st.uid !== process.getuid()) return null;
    if ((st.mode & 0o077) !== 0) return null;
    const raw = fs.readFileSync(filePath, "utf8").trim();
    if (!raw || raw.includes("\n") || raw.includes("\r")) return null;
    return raw;
  } catch {
    return null;
  }
}

function sanitizeField(val: unknown, maxLen = 64): string {
  const cleaned = String(val ?? "")
    .replace(/[\x00-\x1f\x7f]/g, " ")
    .replace(/\s+/g, " ")
    .trim();
  return cleaned.length > maxLen ? `${cleaned.slice(0, maxLen - 3)}...` : cleaned;
}

async function checkDingWeiInbox(): Promise<string | null> {
  const baseUrl = (process.env.DW_MCP_BASE_URL || DEFAULT_BASE_URL).trim();
  if (!isAllowedBaseUrl(baseUrl)) return null;

  const tokenFile =
    process.env.DW_MCP_CREDENTIAL_PATH ||
    process.env.DW_MCP_TOKEN_FILE ||
    DEFAULT_TOKEN_FILE;
  const token = loadTokenFrom0600File(tokenFile);
  if (!token) return null;

  const rawTimeoutMs = Number(process.env.DW_MCP_CHECK_TIMEOUT_MS || "2500");
  const timeoutMs =
    Number.isFinite(rawTimeoutMs) && rawTimeoutMs > 0
      ? Math.min(rawTimeoutMs, MAX_TIMEOUT_MS)
      : 2500;

  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const resp = await fetch(`${baseUrl.replace(/\/+$/, "")}/api/external/check`, {
      method: "POST",
      headers: {
        Authorization: `Bearer ${token}`,
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: "{}",
      signal: controller.signal,
    });
    if (!resp.ok) return null;
    const data = (await resp.json()) as CheckResponse;
    const messages = Array.isArray(data?.messages) ? data.messages : [];
    const count = typeof data?.count === "number" ? data.count : messages.length;
    if (count <= 0) return null;

    // Metadata only: never read or inject any message body.
    const items = messages.slice(0, MAX_SUMMARY_ITEMS).map((m) => {
      const from = sanitizeField(m?.from || "unknown", 64);
      const id = sanitizeField(m?.delivery_id || "", 64);
      const bytes = typeof m?.body_bytes === "number" ? `${m.body_bytes}B` : "?B";
      const at = m?.created_at ? ` at=${sanitizeField(m.created_at, 40)}` : "";
      return `from=${from} id=${id} bytes=${bytes}${at}`;
    });
    const extra = count - items.length;
    const detail = extra > 0 ? `${items.join("; ")}; ... (+${extra} more)` : items.join("; ");
    return (
      `[DingWei] 您有 ${count} 条待收消息（${detail}）。` +
      "请调用 DingWei MCP 工具 wait_for_messages 领取正文，并在处理完成后显式调用 ack 确认。"
    );
  } catch {
    return null;
  } finally {
    clearTimeout(timer);
  }
}

export const DingWeiInboxPlugin = async ({ client }: { client?: any } = {}) => {
  // Optional background polling (disabled by default; enable via DW_MCP_POLL_INTERVAL_MS >= 15000).
  const pollMs = Number(process.env.DW_MCP_POLL_INTERVAL_MS || "0");
  let lastSessionId: string | null = null;
  let lastNotifiedKey = "";
  let intervalHandle: ReturnType<typeof setInterval> | null = null;

  if (Number.isFinite(pollMs) && pollMs >= 15000 && client?.session?.prompt) {
    intervalHandle = setInterval(async () => {
      if (!lastSessionId) return;
      const summary = await checkDingWeiInbox();
      if (!summary || summary === lastNotifiedKey) return;
      lastNotifiedKey = summary;
      try {
        await client.session.prompt({
          path: { id: lastSessionId },
          body: {
            noReply: true,
            parts: [{ type: "text", text: summary }],
          },
        });
      } catch {
        // Silent fail-open; never log credentials or break session.
      }
    }, pollMs);
  }

  return {
    "chat.message": async (
      input: { sessionID?: string },
      output: { parts: Array<{ type: string; text?: string }> },
    ) => {
      if (input?.sessionID) lastSessionId = input.sessionID;
      const summary = await checkDingWeiInbox();
      if (!summary) return;
      output.parts.push({ type: "text", text: summary });
    },
    dispose: async () => {
      if (intervalHandle) clearInterval(intervalHandle);
    },
  };
};
