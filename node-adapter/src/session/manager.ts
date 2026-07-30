import { EventEmitter } from "node:events";
import { ClaudeProcess } from "../claude/process.js";
import type { RelayClient } from "../relay/client.js";
import type { RelayMessage } from "../relay/protocol.js";
import { randomUUID } from "node:crypto";

interface ActiveSession {
  id: string;
  claude: ClaudeProcess;
  startedAt: Date;
}

export interface SessionManagerEvents {
  "session:created": [string];
  "session:ended": [string, number | null];
  "session:error": [string, Error];
}

/**
 * Bridges relay messages to Claude CLI processes.
 * Each session maps to one Claude CLI subprocess.
 */
export class SessionManager extends EventEmitter<SessionManagerEvents> {
  private sessions = new Map<string, ActiveSession>();
  private relay: RelayClient;

  constructor(relay: RelayClient) {
    super();
    this.relay = relay;
  }

  /** Handle an inbound message from the relay. */
  handleMessage(msg: RelayMessage): void {
    switch (msg.type) {
      case "session.create":
        this.handleCreateSession(msg);
        break;
      case "prompt.send":
        this.handleSendPrompt(msg);
        break;
      case "session.cancel":
        this.handleCancel(msg);
        break;
      default:
        console.warn(`[session] unknown message type: ${msg.type}`);
    }
  }

  /** Stop all running Claude processes. */
  shutdown(): void {
    for (const [id, session] of this.sessions) {
      console.log(`[session] shutting down ${id}`);
      session.claude.kill();
    }
    this.sessions.clear();
  }

  get activeCount(): number {
    return this.sessions.size;
  }

  private handleCreateSession(msg: RelayMessage): void {
    const sessionId = randomUUID();
    this.relay.send({
      type: "session.created",
      session_id: sessionId,
    });
    this.emit("session:created", sessionId);
    console.log(`[session] created ${sessionId}`);
  }

  private handleSendPrompt(msg: RelayMessage): void {
    const sessionId = msg.session_id;
    if (!sessionId) {
      this.sendError("missing session_id");
      return;
    }

    const payload = msg.payload as { prompt?: string; resume_session_id?: string } | undefined;
    const prompt = payload?.prompt;
    if (!prompt) {
      this.sendError(sessionId, "missing prompt in payload");
      return;
    }

    // If there's an existing process for this session, kill it first
    const existing = this.sessions.get(sessionId);
    if (existing) {
      existing.claude.kill();
    }

    const claude = new ClaudeProcess(prompt, payload?.resume_session_id);
    const session: ActiveSession = {
      id: sessionId,
      claude,
      startedAt: new Date(),
    };
    this.sessions.set(sessionId, session);

    // Notify: stream started
    this.relay.send({ type: "stream.start", session_id: sessionId });

    claude.on("stdout", (line) => {
      this.relay.send({
        type: "stream.chunk",
        session_id: sessionId,
        content: line,
      });
    });

    claude.on("stderr", (line) => {
      this.relay.send({
        type: "stream.chunk",
        session_id: sessionId,
        content: `[stderr] ${line}`,
      });
    });

    claude.on("exit", (code) => {
      this.relay.send({
        type: "stream.end",
        session_id: sessionId,
        exit_code: code ?? -1,
      });
      this.sessions.delete(sessionId);
      this.emit("session:ended", sessionId, code);
      console.log(`[session] ${sessionId} exited with code ${code}`);
    });

    claude.on("error", (err) => {
      this.sendError(sessionId, err.message);
      this.sessions.delete(sessionId);
      this.emit("session:error", sessionId, err);
    });

    claude.start();
  }

  private handleCancel(msg: RelayMessage): void {
    const sessionId = msg.session_id;
    if (!sessionId) return;

    const session = this.sessions.get(sessionId);
    if (!session) {
      this.sendError(sessionId, "session not found");
      return;
    }

    session.claude.kill();
    this.sessions.delete(sessionId);
    this.relay.send({
      type: "stream.end",
      session_id: sessionId,
      exit_code: -1,
    });
    console.log(`[session] ${sessionId} cancelled`);
  }

  private sendError(sessionIdOrError: string, error?: string): void {
    if (error) {
      this.relay.send({ type: "error", session_id: sessionIdOrError, error });
    } else {
      this.relay.send({ type: "error", error: sessionIdOrError });
    }
  }
}
