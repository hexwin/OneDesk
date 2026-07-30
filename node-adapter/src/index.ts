import { WebSocketServer, WebSocket } from "ws";
import { randomUUID } from "node:crypto";
import { existsSync, statSync, readFileSync } from "node:fs";
import { resolve, relative, join } from "node:path";
import { ClaudeProcess } from "./claude/process.js";

// Load .hidden.cfg if exists
loadHiddenCfg();

const FILES_ROOT = process.env.FS_FILES_DIR || process.cwd();

function loadHiddenCfg() {
  const candidates = [
    join(process.cwd(), ".hidden.cfg"),
    join(process.cwd(), "..", ".hidden.cfg"),
  ];
  for (const path of candidates) {
    if (existsSync(path)) {
      readCfgFile(path);
      return;
    }
  }
}

function readCfgFile(path: string) {
  try {
    const content = readFileSync(path, "utf-8");
    for (const line of content.split("\n")) {
      const trimmed = line.trim();
      if (!trimmed || trimmed.startsWith("#")) continue;
      const eqIdx = trimmed.indexOf("=");
      if (eqIdx < 0) continue;
      const key = trimmed.slice(0, eqIdx).trim();
      const val = trimmed.slice(eqIdx + 1).trim().replace(/^["']|["']$/g, "");
      if (key && !process.env[key]) {
        process.env[key] = val;
      }
    }
  } catch {}
}

interface PendingResponse {
  chunks: string[];
  claudeSessionId?: string;
  completed: boolean;
}

interface SessionState {
  cwd: string;
  processing: boolean;
  queue: Array<{ ws: WebSocket; msg: any }>;
  lastResponse?: PendingResponse;
}

const sessions = new Map<string, SessionState>();

/**
 * Extract user-visible text from a Claude CLI stream-json line.
 */
function extractVisibleText(line: string): string | null {
  let msg: any;
  try {
    msg = JSON.parse(line);
  } catch {
    return null;
  }
  if (msg.type === "system") return null;
  if (msg.type === "user") return null;
  if (msg.type === "assistant" && msg.message?.content) {
    const parts: string[] = [];
    for (const block of msg.message.content) {
      if (block.type === "text" && block.text) {
        parts.push(block.text);
      }
    }
    return parts.length > 0 ? parts.join("") : null;
  }
  return null;
}

/**
 * Validate that a path is inside FILES_ROOT and exists as a directory.
 */
function validateDir(dir: string): string | null {
  const abs = resolve(FILES_ROOT, dir);
  const rel = relative(FILES_ROOT, abs);
  if (rel.startsWith("..") || rel === "") {
    // Allow root itself
    if (abs === resolve(FILES_ROOT)) return abs;
    return null;
  }
  if (!existsSync(abs) || !statSync(abs).isDirectory()) {
    return null;
  }
  return abs;
}

async function main(): Promise<void> {
  const port = parseInt(process.env.ADAPTER_PORT || "9200", 10);
  console.log(`[adapter] files root: ${FILES_ROOT}`);

  const wss = new WebSocketServer({ port });

  wss.on("connection", (ws) => {
    console.log(`[adapter] client connected`);

    // Check for existing session with pending response
    let sessionId = "";
    let existingSession: SessionState | undefined;

    // Find session with pending response or create new
    for (const [id, state] of sessions) {
      if (state.lastResponse && !state.lastResponse.completed) {
        sessionId = id;
        existingSession = state;
        break;
      }
    }

    if (!sessionId) {
      sessionId = randomUUID();
      sessions.set(sessionId, { cwd: resolve(FILES_ROOT), processing: false, queue: [] });
    }

    ws.send(JSON.stringify({
      type: "session.created",
      session_id: sessionId,
      cwd: existingSession?.cwd || resolve(FILES_ROOT),
    }));

    // Replay pending response if exists
    if (existingSession?.lastResponse) {
      const resp = existingSession.lastResponse;
      ws.send(JSON.stringify({ type: "stream.start", session_id: sessionId }));
      for (const chunk of resp.chunks) {
        ws.send(JSON.stringify({
          type: "stream.chunk",
          session_id: sessionId,
          content: chunk,
        }));
      }
      if (resp.completed) {
        ws.send(JSON.stringify({
          type: "stream.end",
          session_id: sessionId,
          exit_code: 0,
          claude_session_id: resp.claudeSessionId || null,
        }));
        existingSession.lastResponse = undefined;
      }
    }

    ws.on("message", (data) => {
      let msg: any;
      try {
        msg = JSON.parse(data.toString());
      } catch {
        return;
      }

      if (msg.type === "prompt.send") {
        handlePrompt(ws, msg, sessionId);
      } else if (msg.type === "cd") {
        handleCd(ws, msg, sessionId);
      }
    });

    ws.on("close", () => {
      // Don't delete session - keep for reconnection
      console.log(`[adapter] client disconnected (session ${sessionId.slice(0, 8)} preserved)`);
    });
  });

  function handleCd(ws: WebSocket, msg: any, sessionId: string) {
    const state = sessions.get(sessionId);
    if (!state) {
      ws.send(JSON.stringify({ type: "error", error: "no session" }));
      return;
    }

    const target = msg.path || "";
    const newDir = target ? validateDir(target) : resolve(FILES_ROOT);
    if (!newDir) {
      ws.send(JSON.stringify({
        type: "error",
        error: `invalid directory: ${target}`,
      }));
      return;
    }

    state.cwd = newDir;
    const relCwd = relative(FILES_ROOT, newDir) || ".";
    ws.send(JSON.stringify({
      type: "cd.ok",
      session_id: sessionId,
      cwd: newDir,
      display: relCwd,
    }));
    console.log(`[adapter] session ${sessionId.slice(0, 8)} cd -> ${relCwd}`);
  }

  function handlePrompt(ws: WebSocket, msg: any, sessionId: string) {
    const prompt = msg.payload?.prompt;
    if (!prompt) {
      ws.send(JSON.stringify({ type: "error", error: "missing prompt" }));
      return;
    }

    // Handle /cd command inline (no queue needed)
    if (prompt.startsWith("/cd ")) {
      const target = prompt.slice(4).trim();
      handleCd(ws, { path: target }, sessionId);
      return;
    }
    if (prompt === "/cd") {
      handleCd(ws, { path: "" }, sessionId);
      return;
    }
    if (prompt === "/pwd") {
      const state = sessions.get(sessionId);
      const relCwd = state ? relative(FILES_ROOT, state.cwd) || "." : ".";
      ws.send(JSON.stringify({
        type: "stream.chunk",
        session_id: sessionId,
        content: `Working directory: ${relCwd}`,
      }));
      ws.send(JSON.stringify({
        type: "stream.end",
        session_id: sessionId,
        exit_code: 0,
      }));
      return;
    }

    const state = sessions.get(sessionId);
    if (!state) {
      ws.send(JSON.stringify({ type: "error", error: "no session" }));
      return;
    }

    // Queue if already processing
    if (state.processing) {
      state.queue.push({ ws, msg });
      ws.send(JSON.stringify({
        type: "queued",
        session_id: sessionId,
        position: state.queue.length,
      }));
      console.log(`[adapter] message queued (position: ${state.queue.length})`);
      return;
    }

    // Mark as processing and execute
    state.processing = true;
    executePrompt(state, ws, msg, sessionId);
  }

  function executePrompt(state: SessionState, ws: WebSocket, msg: any, sessionId: string) {
    const prompt = msg.payload?.prompt;
    const cwd = state.cwd;

    // Initialize pending response storage
    state.lastResponse = { chunks: [], completed: false };

    const claude = new ClaudeProcess(prompt, msg.payload?.resume_session_id, { cwd });

    ws.send(JSON.stringify({ type: "stream.start", session_id: sessionId }));

    claude.on("stdout", (line: string) => {
      const text = extractVisibleText(line);
      if (text) {
        // Store chunk for replay
        state.lastResponse!.chunks.push(text);
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({
            type: "stream.chunk",
            session_id: sessionId,
            content: text,
          }));
        }
      }
    });

    claude.on("stderr", (line: string) => {
      const trimmed = line.trim();
      if (trimmed && !trimmed.startsWith("[")) {
        const errText = `[stderr] ${trimmed}`;
        state.lastResponse!.chunks.push(errText);
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({
            type: "stream.chunk",
            session_id: sessionId,
            content: errText,
          }));
        }
      }
    });

    claude.on("exit", (code: number | null) => {
      // Mark response as completed and store session ID
      state.lastResponse!.completed = true;
      state.lastResponse!.claudeSessionId = claude.sessionId;

      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({
          type: "stream.end",
          session_id: sessionId,
          exit_code: code ?? -1,
          claude_session_id: claude.sessionId || null,
        }));
      }

      // Process next queued message
      state.processing = false;
      processQueue(state, sessionId);
    });

    claude.on("error", (err: Error) => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({
          type: "error",
          session_id: sessionId,
          error: err.message,
        }));
      }

      // Process next queued message even on error
      state.processing = false;
      processQueue(state, sessionId);
    });

    claude.start();
  }

  function processQueue(state: SessionState, sessionId: string) {
    if (state.queue.length === 0) return;

    const next = state.queue.shift();
    if (!next) return;

    console.log(`[adapter] processing queued message (${state.queue.length} remaining)`);
    state.processing = true;
    executePrompt(state, next.ws, next.msg, sessionId);
  }

  console.log(`[adapter] WebSocket server on ws://localhost:${port}`);
}

main().catch((err) => {
  console.error("[adapter] fatal:", err);
  process.exit(1);
});
